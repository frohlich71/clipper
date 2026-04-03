package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/config"
	"github.com/victorfrohlich/clipper/internal/media"
	"github.com/victorfrohlich/clipper/internal/queue"
	"github.com/victorfrohlich/clipper/internal/repository"
	"github.com/victorfrohlich/clipper/internal/scoring"
	"github.com/victorfrohlich/clipper/internal/storage"
	"github.com/victorfrohlich/clipper/internal/transcription"
	"github.com/victorfrohlich/clipper/internal/worker"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database
	pool, err := pgxpool.New(ctx, cfg.Database.DSN())
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatal("failed to ping database", zap.Error(err))
	}
	logger.Info("connected to database")

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Fatal("failed to connect to redis", zap.Error(err))
	}
	logger.Info("connected to redis")

	// Storage
	store := storage.NewLocal(cfg.Storage.BasePath)
	if err := store.EnsureDirs(); err != nil {
		logger.Fatal("failed to create storage dirs", zap.Error(err))
	}

	// Repositories
	videoRepo := repository.NewVideoRepo(pool)
	jobRepo := repository.NewJobRepo(pool)
	transcriptRepo := repository.NewTranscriptRepo(pool)
	candidateRepo := repository.NewClipCandidateRepo(pool)
	clipRepo := repository.NewGeneratedClipRepo(pool)

	// Queue
	q := queue.NewRedisQueue(rdb)

	// Media processor
	mediaProc := media.NewFFmpeg(logger)

	// Transcription provider
	transcriber, err := transcription.NewProvider(
		cfg.Transcription.Provider,
		cfg.Transcription.OpenAIAPIKey,
		cfg.Transcription.WhisperModel,
		mediaProc,
		logger,
	)
	if err != nil {
		logger.Fatal("failed to create transcription provider", zap.Error(err))
	}

	// Scoring strategy
	scorer := scoring.NewHeuristicStrategy()

	// Pipeline
	pipeline := worker.NewPipeline(
		videoRepo, jobRepo, transcriptRepo, candidateRepo, clipRepo,
		mediaProc, transcriber, scorer, store, cfg.Worker.MaxClips, logger,
	)

	// Worker
	w := worker.NewWorker(jobRepo, q, pipeline, cfg.Worker.PollInterval, logger)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		logger.Info("shutting down worker")
		cancel()
	}()

	logger.Info("worker starting")
	if err := w.Run(ctx); err != nil && err != context.Canceled {
		logger.Fatal("worker error", zap.Error(err))
	}
}
