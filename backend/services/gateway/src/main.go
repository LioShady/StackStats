package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"StackStats/pkg/logger"
	"StackStats/services/gateway/internal/clients/data"
	"StackStats/services/gateway/internal/config"
	"StackStats/services/gateway/internal/handler"
)

func main() {

	// Создаём логгер
	logg, file, err := logger.New("gateway.log")
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()

	// Загружаем переменные из .env
	if err := godotenv.Load("services/gateway/.env"); err != nil {
		logg.Warn("no .env file found, using defaults")
	}

	// Читаем конфиг
	cfg, err := config.New()
	if err != nil {
		logg.Error("config load failed", "err", err)
		os.Exit(1)
	}

	// Создаём gRPC-клиент к Data Access
	dataClient, err := data.New(logg, cfg.DataGRPCAddr)
	if err != nil {
		logg.Error("data client failed", "err", err)
		os.Exit(1)
	}
	defer dataClient.Close()

	// Создаём хендлеры для HTTP-эндпоинтов
	h := handler.New(logg, dataClient)

	// Регистрируем маршруты
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.Health)
	mux.HandleFunc("GET /api/analytics/activity", h.Activity)
	mux.HandleFunc("GET /api/analytics/technology-popularity", h.TechnologyPopularity)
	mux.HandleFunc("GET /api/analytics/resolved-questions", h.ResolvedQuestions)
	mux.HandleFunc("GET /api/analytics/topic-mix", h.TopicMix)
	mux.HandleFunc("GET /api/analytics/intent", h.Intent)
	mux.HandleFunc("GET /api/analytics/tone", h.Tone)
	mux.HandleFunc("GET /api/analytics/error-resolution", h.ErrorResolution)
	mux.HandleFunc("GET /api/analytics/tag-catalog", h.TagCatalog)
	mux.HandleFunc("GET /api/analytics/yearly-tags", h.YearlyTags)
	mux.HandleFunc("GET /api/analytics/year-ledger", h.YearLedger)
	mux.HandleFunc("GET /api/analytics/resolved-by-year", h.ResolvedByYear)

	// Настраиваем HTTP-сервер
	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Запускаем сервер в фоне
	go func() {
		logg.Info("gateway started", "port", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logg.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	// Ждём сигнал остановки (Ctrl+C или SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	logg.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}
