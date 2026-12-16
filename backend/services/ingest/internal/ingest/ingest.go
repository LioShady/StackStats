package ingest

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"StackStats/services/ingest/internal/posts"
	"StackStats/services/ingest/internal/sample"
)

type Question struct {
	ID          int64
	Year        int32
	OwnerUserID int64
	Accepted    bool
	Tags        []string
}

type Batch struct {
	File        string
	StartOffset int64
	EndOffset   int64
	Questions   []Question
}

type Store interface {
	Checkpoint(context.Context, string) (int64, error)
	Apply(context.Context, Batch) error
}

// SampleStore persists the question sample. It does not affect structural counts.
type SampleStore interface {
	Load(context.Context, string) (sample.Snap, error)
	Save(context.Context, string, sample.Snap) error
	MarkPublished(context.Context, string) error
	LabeledIDs(context.Context) (map[int64]struct{}, error)
}

// Sampling selects a fixed question sample while the dump is scanned.
// Publish may be nil when the queue is not configured.
type Sampling struct {
	Store   SampleStore
	Publish func(context.Context, []sample.Item) error
}

type Config struct {
	DumpPath       string
	DumpID         string
	BatchQuestions int
	BatchBytes     int64
	SampleSize     int
	BodyMaxRunes   int
}

func Run(ctx context.Context, log *slog.Logger, cfg Config, store Store, sampling *Sampling) error {
	if cfg.BatchQuestions <= 0 {
		cfg.BatchQuestions = 2000
	}
	if cfg.BatchBytes <= 0 {
		cfg.BatchBytes = 8 << 20
	}
	if cfg.BodyMaxRunes <= 0 {
		cfg.BodyMaxRunes = sample.DefaultBodyRunes
	}
	f, err := os.Open(cfg.DumpPath)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	size := info.Size()

	offset, err := store.Checkpoint(ctx, cfg.DumpID)
	if err != nil {
		return err
	}

	var set *sample.Set
	var snap sample.Snap
	if cfg.SampleSize > 0 && sampling != nil && sampling.Store != nil {
		set = sample.New(cfg.SampleSize)
		snap, err = sampling.Store.Load(ctx, cfg.DumpID)
		if err != nil {
			return err
		}
		set.Restore(snap.Items)
		if snap.Size < cfg.SampleSize && snap.Through > 0 {
			log.Info("sample target grew, rereading previous rows", "stored", snap.Size, "target", cfg.SampleSize)
			snap.Through = 0
			snap.Published = false
		}
		snap.Size = cfg.SampleSize
		log.Info("question sample", "size", cfg.SampleSize, "kept", set.Len(), "through", snap.Through)
	}

	if offset >= size {
		if set == nil || snap.Published {
			log.Info("ingest already complete", "file", cfg.DumpID, "bytes", size)
			return nil
		}
		if _, err := catchUp(ctx, f, set, cfg, snap.Through, size); err != nil {
			return err
		}
		snap.Through = size
		snap.Items = set.Items()
		if err := sampling.Store.Save(ctx, cfg.DumpID, snap); err != nil {
			return err
		}
		return publishSample(ctx, log, cfg.DumpID, sampling, set, &snap)
	}

	if set != nil && snap.Through < offset {
		log.Info("sampling rows already ingested", "from", snap.Through, "to", offset)
		reached, err := catchUp(ctx, f, set, cfg, snap.Through, offset)
		if err != nil {
			return err
		}
		snap.Through = reached
		snap.Items = set.Items()
		if err := sampling.Store.Save(ctx, cfg.DumpID, snap); err != nil {
			return err
		}
	}

	scanner, err := posts.NewScanner(f, offset)
	if err != nil {
		return err
	}
	if set != nil {
		scanner.CaptureText(func(row *posts.Row) bool {
			return row.PostTypeID == 1 && row.HasYear && set.WouldAdmit(row.ID)
		}, cfg.BodyMaxRunes)
	}
	log.Info("ingest started", "file", cfg.DumpID, "bytes", size, "offset", offset)

	batchStart := offset
	lastEnd := offset
	questions := make([]Question, 0, cfg.BatchQuestions)
	flush := func() error {
		if lastEnd <= batchStart {
			return nil
		}
		batch := Batch{
			File:        cfg.DumpID,
			StartOffset: batchStart,
			EndOffset:   lastEnd,
			Questions:   questions,
		}
		if err := store.Apply(ctx, batch); err != nil {
			return err
		}
		if set != nil {
			snap.Through = lastEnd
			snap.Items = set.Items()
			if err := sampling.Store.Save(ctx, cfg.DumpID, snap); err != nil {
				return err
			}
		}
		log.Info("batch applied",
			"offset", lastEnd,
			"questions", len(questions),
			"sample", sampleLen(set),
			"percent", float64(lastEnd)/float64(size)*100,
		)
		batchStart = lastEnd
		questions = questions[:0]
		return nil
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		row, end, err := scanner.Next()
		if err == io.EOF {
			if err := flush(); err != nil {
				return err
			}
			if batchStart < size {
				lastEnd = size
				if err := flush(); err != nil {
					return err
				}
			}
			log.Info("ingest finished", "file", cfg.DumpID, "bytes", size)
			if set == nil {
				return nil
			}
			return publishSample(ctx, log, cfg.DumpID, sampling, set, &snap)
		}
		if err != nil {
			return err
		}
		lastEnd = end
		if row.PostTypeID == 1 && row.HasYear {
			questions = append(questions, Question{
				ID:          row.ID,
				Year:        row.Year,
				OwnerUserID: row.OwnerUserID,
				Accepted:    row.Accepted,
				Tags:        append([]string(nil), row.Tags...),
			})
			admit(set, row, cfg.BodyMaxRunes)
		}
		if len(questions) >= cfg.BatchQuestions || lastEnd-batchStart >= cfg.BatchBytes {
			if err := flush(); err != nil {
				return err
			}
		}
	}
}

func catchUp(ctx context.Context, f *os.File, set *sample.Set, cfg Config, from, until int64) (int64, error) {
	if from >= until {
		return until, nil
	}
	scanner, err := posts.NewScanner(f, from)
	if err != nil {
		return from, err
	}
	scanner.CaptureText(func(row *posts.Row) bool {
		return row.PostTypeID == 1 && row.HasYear && set.WouldAdmit(row.ID)
	}, cfg.BodyMaxRunes)
	reached := from
	for {
		if err := ctx.Err(); err != nil {
			return reached, err
		}
		row, end, err := scanner.Next()
		if err == io.EOF {
			return until, nil
		}
		if err != nil {
			return reached, err
		}
		if end > until {
			return reached, nil
		}
		admit(set, row, cfg.BodyMaxRunes)
		reached = end
	}
}

func admit(set *sample.Set, row posts.Row, maxRunes int) {
	if set == nil || row.PostTypeID != 1 || !row.HasYear {
		return
	}
	tag := ""
	for _, item := range row.Tags {
		if item != "" {
			tag = item
			break
		}
	}
	if tag == "" {
		return
	}
	text := posts.Clip(row.Title, row.Text, maxRunes)
	if !sample.EnoughText(text) {
		return
	}
	set.Admit(sample.Item{
		ID: row.ID, Tag: tag, Text: text, Year: row.Year, Accepted: row.Accepted,
	})
}

func publishSample(ctx context.Context, log *slog.Logger, file string, sampling *Sampling, set *sample.Set, snap *sample.Snap) error {
	if snap.Published {
		log.Info("sample already published", "questions", set.Len())
		return nil
	}
	items := set.Items()
	if sampling.Publish == nil {
		log.Info("sample stored", "questions", len(items), "queue", "disabled")
		return nil
	}
	labeled, err := sampling.Store.LabeledIDs(ctx)
	if err != nil {
		return err
	}
	fresh := items
	if len(labeled) > 0 {
		fresh = make([]sample.Item, 0, len(items))
		for _, item := range items {
			if _, seen := labeled[item.ID]; seen {
				continue
			}
			fresh = append(fresh, item)
		}
	}
	var pubErr error
	for attempt := 1; attempt <= 5; attempt++ {
		pubErr = sampling.Publish(ctx, fresh)
		if pubErr == nil {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		log.Warn("sample publish failed", "attempt", attempt, "err", pubErr)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
	if pubErr != nil {
		log.Error("sample left unpublished; next start will retry", "err", pubErr)
		return nil
	}
	if err := sampling.Store.MarkPublished(ctx, file); err != nil {
		return err
	}
	snap.Published = true
	log.Info("sample published", "questions", len(fresh), "already labeled", len(items)-len(fresh))
	return nil
}

func sampleLen(set *sample.Set) int {
	if set == nil {
		return 0
	}
	return set.Len()
}

func LoadConfig(dumpPath, dumpID string, batchQuestions int, batchBytes int64) (Config, error) {
	if dumpPath == "" {
		return Config{}, fmt.Errorf("DUMP_PATH is required")
	}
	if dumpID == "" {
		dumpID = "posts"
	}
	return Config{
		DumpPath:       dumpPath,
		DumpID:         dumpID,
		BatchQuestions: batchQuestions,
		BatchBytes:     batchBytes,
	}, nil
}
