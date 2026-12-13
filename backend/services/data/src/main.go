package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	analyticsv1 "StackStats/gen/go/proto/analytics/v1"
	ingestv1 "StackStats/gen/go/proto/ingest/v1"
	questionv1 "StackStats/gen/go/proto/question/v1"
	semanticv1 "StackStats/gen/go/proto/semantic/v1"
	"StackStats/pkg/logger"
	"StackStats/services/data/internal/config"
	"StackStats/services/data/internal/handler"
	"StackStats/services/data/internal/repository"
)

func main() {
	logg, file, err := logger.New("app.logg")
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()

	if err = godotenv.Load("services/data/.env"); err != nil {
		logg.Warn("no .env file found")
	}
	cfg, err := config.New()
	if err != nil {
		logg.Error("config load failed", "err", err)
		os.Exit(1)
	}

	connectCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	client, err := mongo.Connect(connectCtx, options.Client().ApplyURI(cfg.DBURI).SetServerSelectionTimeout(20*time.Second))
	if err != nil {
		cancel()
		logg.Error("mongo connect", "err", err)
		os.Exit(1)
	}
	if err = client.Ping(connectCtx, nil); err != nil {
		cancel()
		logg.Error("mongo ping", "err", err)
		os.Exit(1)
	}
	cancel()
	defer client.Disconnect(context.Background())

	db := client.Database("stack")
	repo := repository.NewQuestionRepo(db.Collection("questions"), logg)
	questions := handler.NewQuestionHandler(repo)
	statsRepo := repository.NewStats(db)
	indexCtx, indexCancel := context.WithTimeout(context.Background(), 30*time.Second)
	err = statsRepo.EnsureIndexes(indexCtx)
	indexCancel()
	if err != nil {
		logg.Error("indexes failed", "err", err)
		os.Exit(1)
	}
	analytics := handler.NewAnalyticsHandler(statsRepo)
	ingest := handler.NewIngestHandler(statsRepo)
	semantic := handler.NewSemanticHandler(statsRepo)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		logg.Error("listen failed", "err", err)
		os.Exit(1)
	}

	srv := grpc.NewServer(
		grpc.MaxRecvMsgSize(64<<20),
		grpc.MaxSendMsgSize(64<<20),
		grpc.ChainUnaryInterceptor(
			logging.UnaryServerInterceptor(logger.InterceptorLogger(logg)),
		),
	)
	questionv1.RegisterQuestionServiceServer(srv, questions)
	analyticsv1.RegisterAnalyticsServiceServer(srv, analytics)
	ingestv1.RegisterIngestServiceServer(srv, ingest)
	semanticv1.RegisterSemanticServiceServer(srv, semantic)
	reflection.Register(srv)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		logg.Info("shutting down")
		srv.GracefulStop()
	}()

	logg.Info("stats listening", "addr", cfg.GRPCAddr)
	if err := srv.Serve(lis); err != nil {
		logg.Error("serve failed", "err", err)
		os.Exit(1)
	}
}
