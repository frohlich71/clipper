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

type VideoRepo struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewVideoRepo(pool *pgxpool.Pool) *VideoRepo {
	return &VideoRepo{
		pool: pool,
		q:    sqlc.New(pool),
	}
}

func (r *VideoRepo) Create(ctx context.Context, video *domain.Video) error {
	row, err := r.q.CreateVideo(ctx, sqlc.CreateVideoParams{
		ID:               toPgUUID(video.ID),
		OriginalFilename: video.OriginalFilename,
		StoragePath:      video.StoragePath,
		Status:           video.Status,
	})
	if err != nil {
		return err
	}
	video.CreatedAt = row.CreatedAt.Time
	video.UpdatedAt = row.UpdatedAt.Time
	return nil
}

func (r *VideoRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Video, error) {
	row, err := r.q.GetVideoByID(ctx, toPgUUID(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &domain.Video{
		ID:               fromPgUUID(row.ID),
		OriginalFilename: row.OriginalFilename,
		StoragePath:      row.StoragePath,
		Status:           row.Status,
		DurationSeconds:  fromPgFloat8(row.DurationSeconds),
		CreatedAt:        row.CreatedAt.Time,
		UpdatedAt:        row.UpdatedAt.Time,
	}, nil
}

func (r *VideoRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.q.UpdateVideoStatus(ctx, sqlc.UpdateVideoStatusParams{
		ID:     toPgUUID(id),
		Status: status,
	})
}

func (r *VideoRepo) UpdateDuration(ctx context.Context, id uuid.UUID, durationSeconds float64) error {
	return r.q.UpdateVideoDuration(ctx, sqlc.UpdateVideoDurationParams{
		ID:              toPgUUID(id),
		DurationSeconds: toPgFloat8(&durationSeconds),
	})
}
