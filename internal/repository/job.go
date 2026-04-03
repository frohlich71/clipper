package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/victorfrohlich/clipper/db/sqlc"
	"github.com/victorfrohlich/clipper/internal/domain"
)

type JobRepo struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewJobRepo(pool *pgxpool.Pool) *JobRepo {
	return &JobRepo{
		pool: pool,
		q:    sqlc.New(pool),
	}
}

func (r *JobRepo) Create(ctx context.Context, job *domain.ProcessingJob) error {
	row, err := r.q.CreateJob(ctx, sqlc.CreateJobParams{
		ID:      toPgUUID(job.ID),
		VideoID: toPgUUID(job.VideoID),
		Status:  job.Status,
		Step:    job.Step,
	})
	if err != nil {
		return err
	}
	job.CreatedAt = row.CreatedAt.Time
	job.UpdatedAt = row.UpdatedAt.Time
	return nil
}

func (r *JobRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.ProcessingJob, error) {
	row, err := r.q.GetJobByID(ctx, toPgUUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return jobRowToDomain(row), nil
}

func (r *JobRepo) GetByVideoID(ctx context.Context, videoID uuid.UUID) (*domain.ProcessingJob, error) {
	row, err := r.q.GetJobByVideoID(ctx, toPgUUID(videoID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return jobRowToDomain(row), nil
}

func (r *JobRepo) ClaimNextPending(ctx context.Context) (*domain.ProcessingJob, error) {
	row, err := r.q.ClaimNextPendingJob(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // no pending jobs
		}
		return nil, err
	}
	return jobRowToDomain(row), nil
}

func (r *JobRepo) UpdateStep(ctx context.Context, id uuid.UUID, step string) error {
	return r.q.UpdateJobStep(ctx, sqlc.UpdateJobStepParams{
		ID:   toPgUUID(id),
		Step: step,
	})
}

func (r *JobRepo) MarkProcessing(ctx context.Context, id uuid.UUID) error {
	// ClaimNextPendingJob already does this atomically.
	return nil
}

func (r *JobRepo) MarkCompleted(ctx context.Context, id uuid.UUID) error {
	return r.q.MarkJobCompleted(ctx, toPgUUID(id))
}

func (r *JobRepo) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	return r.q.MarkJobFailed(ctx, sqlc.MarkJobFailedParams{
		ID:           toPgUUID(id),
		ErrorMessage: toPgText(&errMsg),
	})
}

func jobRowToDomain(row sqlc.ProcessingJob) *domain.ProcessingJob {
	job := &domain.ProcessingJob{
		ID:           fromPgUUID(row.ID),
		VideoID:      fromPgUUID(row.VideoID),
		Status:       row.Status,
		Step:         row.Step,
		ErrorMessage: fromPgText(row.ErrorMessage),
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
		StartedAt:    fromPgTimestamptzPtr(row.StartedAt),
		FinishedAt:   fromPgTimestamptzPtr(row.FinishedAt),
	}
	return job
}
