package worker

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/internal/domain"
)

// Worker polls for pending jobs and runs the processing pipeline.
type Worker struct {
	jobRepo      domain.JobRepository
	queue        domain.Queue
	pipeline     *Pipeline
	pollInterval time.Duration
	logger       *zap.Logger
}

func NewWorker(
	jobRepo domain.JobRepository,
	queue domain.Queue,
	pipeline *Pipeline,
	pollInterval time.Duration,
	logger *zap.Logger,
) *Worker {
	return &Worker{
		jobRepo:      jobRepo,
		queue:        queue,
		pipeline:     pipeline,
		pollInterval: pollInterval,
		logger:       logger,
	}
}

// Run starts the worker loop. It blocks until the context is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	w.logger.Info("worker started", zap.Duration("poll_interval", w.pollInterval))

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("worker shutting down")
			return ctx.Err()
		case <-ticker.C:
			w.processNext(ctx)
		}
	}
}

func (w *Worker) processNext(ctx context.Context) {
	// Try Redis queue first for fast pickup.
	jobID, err := w.queue.Dequeue(ctx)
	if err != nil {
		w.logger.Warn("queue dequeue failed, falling back to DB polling", zap.Error(err))
	}

	var job *domain.ProcessingJob

	if jobID != nil {
		// We got a job ID from the queue; claim it in the DB.
		job, err = w.jobRepo.GetByID(ctx, *jobID)
		if err != nil {
			w.logger.Error("failed to get job from DB", zap.Error(err), zap.String("job_id", jobID.String()))
			return
		}
		// Mark as processing in the DB.
		if err := w.jobRepo.MarkProcessing(ctx, job.ID); err != nil {
			w.logger.Error("failed to mark job processing", zap.Error(err))
			return
		}
		job.Status = domain.JobStatusProcessing
	} else {
		// Fallback: claim next pending job directly from DB.
		// Uses SELECT ... FOR UPDATE SKIP LOCKED for safety.
		job, err = w.jobRepo.ClaimNextPending(ctx)
		if err != nil {
			w.logger.Error("failed to claim pending job", zap.Error(err))
			return
		}
	}

	if job == nil {
		return // nothing to do
	}

	w.logger.Info("processing job",
		zap.String("job_id", job.ID.String()),
		zap.String("video_id", job.VideoID.String()),
	)

	if err := w.pipeline.Execute(ctx, job); err != nil {
		w.logger.Error("pipeline execution failed",
			zap.String("job_id", job.ID.String()),
			zap.Error(err),
		)
	}
}
