package ingest

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"StackStats/services/ingest/internal/sample"
)

const postsXML = `<?xml version="1.0" encoding="utf-8"?>
<posts>
  <row Id="1" PostTypeId="1" CreationDate="2008-08-01T17:13:08.933" Body="&lt;p&gt;hi&lt;/p&gt;" OwnerUserId="87" AcceptedAnswerId="9" Tags="&lt;go&gt;&lt;sql&gt;" />
  <row Id="2" PostTypeId="2" CreationDate="2008-08-01T18:00:00.000" Body="answer" OwnerUserId="10" />
  <row Id="3" PostTypeId="1" CreationDate="2009-01-02T00:00:00.000" Body="x" Tags="&lt;go&gt;" />
</posts>
`

type memStore struct {
	offset  int64
	batches []Batch
}

func (m *memStore) Checkpoint(context.Context, string) (int64, error) {
	return m.offset, nil
}

func (m *memStore) Apply(_ context.Context, batch Batch) error {
	if batch.StartOffset != m.offset {
		return os.ErrInvalid
	}
	m.offset = batch.EndOffset
	copied := batch
	copied.Questions = append([]Question(nil), batch.Questions...)
	m.batches = append(m.batches, copied)
	return nil
}

func TestRunReadsQuestionsAndResumes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Posts.xml")
	if err := os.WriteFile(path, []byte(postsXML), 0o644); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := Config{DumpPath: path, DumpID: "posts", BatchQuestions: 1, BatchBytes: 1 << 20}
	store := &memStore{}
	if err := Run(context.Background(), log, cfg, store, nil); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, batch := range store.batches {
		for _, q := range batch.Questions {
			ids = append(ids, q.ID)
		}
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 3 {
		t.Fatalf("question ids: %v", ids)
	}
	if store.offset != int64(len(postsXML)) {
		t.Fatalf("checkpoint %d, file %d", store.offset, len(postsXML))
	}

	before := len(store.batches)
	if err := Run(context.Background(), log, cfg, store, nil); err != nil {
		t.Fatal(err)
	}
	if len(store.batches) != before {
		t.Fatalf("resume reapplied batches: %d to %d", before, len(store.batches))
	}
}

func TestRunStopsWhenCanceled(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Posts.xml")
	if err := os.WriteFile(path, []byte(postsXML), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Run(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), Config{DumpPath: path, DumpID: "posts"}, &memStore{}, nil)
	if err == nil {
		t.Fatal("expected cancel")
	}
}

func TestSampleCoversQuestionsAndPublishesOnce(t *testing.T) {
	const dump = `<?xml version="1.0" encoding="utf-8"?>
<posts>
  <row Id="1" PostTypeId="1" CreationDate="2008-08-01T17:13:08.933" Title="Reverse a linked list" Body="&lt;p&gt;How do I reverse a linked list without using extra memory?&lt;/p&gt;" Tags="&lt;go&gt;&lt;sql&gt;" />
  <row Id="2" PostTypeId="2" CreationDate="2008-08-01T18:00:00.000" Body="This answer is long enough to be a question but it is not one." />
  <row Id="4" PostTypeId="1" CreationDate="2016-05-01T00:00:00.000" Title="Parse JSON" Body="&lt;p&gt;How do I parse a nested JSON object in this language?&lt;/p&gt;" Tags="&lt;json&gt;" />
</posts>
`
	dir := t.TempDir()
	path := filepath.Join(dir, "Posts.xml")
	if err := os.WriteFile(path, []byte(dump), 0o644); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := &memStore{}
	samples := &memSamples{}
	var published []sample.Item
	sampling := &Sampling{
		Store: samples,
		Publish: func(_ context.Context, items []sample.Item) error {
			published = append([]sample.Item(nil), items...)
			return nil
		},
	}
	cfg := Config{DumpPath: path, DumpID: "posts", SampleSize: 1, BodyMaxRunes: 200}
	if err := Run(context.Background(), log, cfg, store, sampling); err != nil {
		t.Fatal(err)
	}
	if len(published) != 1 {
		t.Fatalf("published %d items", len(published))
	}
	if published[0].ID != 1 && published[0].ID != 4 {
		t.Fatalf("published answer or unknown id %d", published[0].ID)
	}
	if published[0].Tag == "" || len(published[0].Text) < sample.MinRunes {
		t.Fatalf("published item: %+v", published[0])
	}
	if samples.snap.Published != true || samples.marks != 1 {
		t.Fatalf("published flag %+v marks %d", samples.snap, samples.marks)
	}
	published = nil
	if err := Run(context.Background(), log, cfg, store, sampling); err != nil {
		t.Fatal(err)
	}
	if len(published) != 0 || samples.marks != 1 {
		t.Fatalf("republish items %d marks %d", len(published), samples.marks)
	}
}

func TestFinishedDumpStillBuildsSample(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Posts.xml")
	body := "How do I reverse a linked list without using extra memory at all?"
	dump := `<?xml version="1.0" encoding="utf-8"?>
<posts>
  <row Id="8" PostTypeId="1" CreationDate="2011-02-02T00:00:00.000" Title="Lists" Body="` + body + `" Tags="&lt;go&gt;" />
</posts>
`
	if err := os.WriteFile(path, []byte(dump), 0o644); err != nil {
		t.Fatal(err)
	}
	store := &memStore{offset: int64(len(dump))}
	samples := &memSamples{}
	var published []sample.Item
	err := Run(context.Background(), slog.New(slog.NewTextHandler(io.Discard, nil)), Config{
		DumpPath: path, DumpID: "posts", SampleSize: 1,
	}, store, &Sampling{
		Store: samples,
		Publish: func(_ context.Context, items []sample.Item) error {
			published = items
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.batches) != 0 {
		t.Fatalf("structural batches on a finished file: %d", len(store.batches))
	}
	if len(published) != 1 || published[0].ID != 8 || published[0].Tag != "go" {
		t.Fatalf("sample: %+v", published)
	}
}

func TestPublishSkipsLabeledQuestions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Posts.xml")
	body := "How do I reverse a linked list without using extra memory at all?"
	dump := `<?xml version="1.0" encoding="utf-8"?>
<posts>
  <row Id="8" PostTypeId="1" CreationDate="2011-02-02T00:00:00.000" Title="Lists" Body="` + body + `" Tags="&lt;go&gt;" />
  <row Id="9" PostTypeId="1" CreationDate="2012-03-03T00:00:00.000" Title="Maps" Body="` + body + `" Tags="&lt;go&gt;" />
</posts>
`
	if err := os.WriteFile(path, []byte(dump), 0o644); err != nil {
		t.Fatal(err)
	}
	var published []sample.Item
	err := Run(context.Background(), slog.New(slog.NewTextHandler(io.Discard, nil)), Config{
		DumpPath: path, DumpID: "posts", SampleSize: 2,
	}, &memStore{offset: int64(len(dump))}, &Sampling{
		Store: &memSamples{labeled: map[int64]struct{}{8: {}}},
		Publish: func(_ context.Context, items []sample.Item) error {
			published = items
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(published) != 1 || published[0].ID != 9 {
		t.Fatalf("published: %+v", published)
	}
}

type memSamples struct {
	snap    sample.Snap
	marks   int
	labeled map[int64]struct{}
}

func (m *memSamples) Load(context.Context, string) (sample.Snap, error) {
	copied := m.snap
	copied.Items = append([]sample.Item(nil), m.snap.Items...)
	return copied, nil
}

func (m *memSamples) Save(_ context.Context, _ string, snap sample.Snap) error {
	published := m.snap.Published
	m.snap = snap
	m.snap.Items = append([]sample.Item(nil), snap.Items...)
	m.snap.Published = published || snap.Published
	return nil
}

func (m *memSamples) MarkPublished(context.Context, string) error {
	m.snap.Published = true
	m.marks++
	return nil
}

func (m *memSamples) LabeledIDs(context.Context) (map[int64]struct{}, error) {
	if m.labeled == nil {
		return map[int64]struct{}{}, nil
	}
	return m.labeled, nil
}
