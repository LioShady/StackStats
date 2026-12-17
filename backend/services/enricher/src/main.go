package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"StackStats/pkg/logger"
	"StackStats/services/enricher/internal/consume"
	"StackStats/services/enricher/internal/ollama"
	"StackStats/services/enricher/internal/stats"
)

func main() {
	logg, file, err := logger.New("enricher.log")
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()

	rabbitURL := os.Getenv("RABBIT_URL")
	if rabbitURL == "" {
		logg.Error("RABBIT_URL is required")
		os.Exit(1)
	}
	ollamaURL := envOr("OLLAMA_URL", "http://127.0.0.1:11434")
	model := envOr("OLLAMA_MODEL", "llama3.2")
	statsAddr := envOr("STATS_GRPC_ADDR", "localhost:50052")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := stats.Dial(statsAddr)
	if err != nil {
		logg.Error("stats dial failed", "err", err)
		os.Exit(1)
	}
	defer client.Close()

	logg.Info("enricher starting", "model", model)
	var runErr error
	for attempt := 1; attempt <= 30; attempt++ {
		runErr = consume.Run(ctx, logg, rabbitURL, ollama.New(ollamaURL, model), client)
		if runErr == nil || ctx.Err() != nil {
			break
		}
		logg.Warn("queue is not ready", "attempt", attempt, "err", runErr)
		select {
		case <-ctx.Done():
			os.Exit(0)
		case <-time.After(2 * time.Second):
		}
	}
	if ctx.Err() != nil {
		logg.Info("enricher stopped")
		return
	}
	if runErr != nil {
		logg.Error("enricher failed", "err", runErr)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
