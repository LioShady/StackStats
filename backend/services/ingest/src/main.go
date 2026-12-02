package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"StackStats/pkg/logger"
	"StackStats/services/ingest/internal/ingest"
	"StackStats/services/ingest/internal/queue"
	"StackStats/services/ingest/internal/sample"
	"StackStats/services/ingest/internal/stats"
)

func main() {
	logg, file, err := logger.New("ingest.log")
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()

	cfg, err := ingest.LoadConfig(
		os.Getenv("DUMP_PATH"),
		envOr("DUMP_ID", "posts"),
		envInt("BATCH_QUESTIONS", 2000),
		int64(envInt("BATCH_BYTES", 8<<20)),
	)
	cfg.SampleSize = envInt("SAMPLE_SIZE", sample.DefaultSize)
	cfg.BodyMaxRunes = envInt("BODY_MAX_RUNES", sample.DefaultBodyRunes)
	if err != nil {
		logg.Error("config failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := stats.Dial(envOr("STATS_GRPC_ADDR", "localhost:50052"))
	if err != nil {
		logg.Error("stats dial failed", "err", err)
		os.Exit(1)
	}
	defer client.Close()

	var ready error
	for attempt := 1; attempt <= 30; attempt++ {
		_, ready = client.Checkpoint(ctx, cfg.DumpID)
		if ready == nil {
			break
		}
		logg.Warn("stats is not ready", "attempt", attempt, "err", ready)
		select {
		case <-ctx.Done():
			logg.Info("ingest stopped")
			return
		case <-time.After(2 * time.Second):
		}
	}
	if ready != nil {
		logg.Error("stats checkpoint failed", "err", ready)
		os.Exit(1)
	}

	stream, err := client.Open(ctx)
	if err != nil {
		logg.Error("ingest stream failed", "err", err)
		os.Exit(1)
	}
	defer stream.Close()

	var sampling *ingest.Sampling
	if cfg.SampleSize > 0 {
		sampling = &ingest.Sampling{Store: client}
		if url := os.Getenv("RABBIT_URL"); url != "" {
			sampling.Publish = func(ctx context.Context, items []sample.Item) error {
				return queue.Publish(ctx, url, items)
			}
		}
	}

	err = ingest.Run(ctx, logg, cfg, struct {
		*stats.Client
		*stats.Stream
	}{client, stream}, sampling)
	if err != nil && !errors.Is(err, context.Canceled) {
		logg.Error("ingest failed", "err", err)
		os.Exit(1)
	}
	if errors.Is(err, context.Canceled) {
		logg.Info("ingest stopped")
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
