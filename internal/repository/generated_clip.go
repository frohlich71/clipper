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

type GeneratedClipRepo struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewGeneratedClipRepo(pool *pgxpool.Pool) *GeneratedClipRepo {
	return &GeneratedClipRepo{
		pool: pool,
		q:    sqlc.New(pool),
	}
}

func (r *GeneratedClipRepo) Create(ctx context.Context, clip *domain.GeneratedClip) error {
	row, err := r.q.CreateGeneratedClip(ctx, sqlc.CreateGeneratedClipParams{
		ID:              toPgUUID(clip.ID),
		VideoID:         toPgUUID(clip.VideoID),
		ClipCandidateID: toPgUUID(clip.ClipCandidateID),
		FilePath:        clip.FilePath,
		DurationSeconds: clip.DurationSeconds,
		Title:           clip.Title,
		Status:          clip.Status,
	})
	if err != nil {
		return err
	}
	clip.CreatedAt = row.CreatedAt.Time
	return nil
}

func (r *GeneratedClipRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.GeneratedClip, error) {
	const query = `
		SELECT id, video_id, clip_candidate_id, file_path, duration_seconds, title, status, created_at
		FROM generated_clips
		WHERE id = $1
	`

	var row sqlc.GeneratedClip
	if err := r.pool.QueryRow(ctx, query, toPgUUID(id)).Scan(
		&row.ID,
		&row.VideoID,
		&row.ClipCandidateID,
		&row.FilePath,
		&row.DurationSeconds,
		&row.Title,
		&row.Status,
		&row.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	clip := &domain.GeneratedClip{
		ID:              fromPgUUID(row.ID),
		VideoID:         fromPgUUID(row.VideoID),
		ClipCandidateID: fromPgUUID(row.ClipCandidateID),
		FilePath:        row.FilePath,
		DurationSeconds: row.DurationSeconds,
		Title:           row.Title,
		Status:          row.Status,
		CreatedAt:       row.CreatedAt.Time,
	}
	return clip, nil
}

func (r *GeneratedClipRepo) ListByVideoID(ctx context.Context, videoID uuid.UUID) ([]domain.GeneratedClip, error) {
	rows, err := r.q.ListGeneratedClipsByVideoID(ctx, toPgUUID(videoID))
	if err != nil {
		return nil, err
	}
	result := make([]domain.GeneratedClip, len(rows))
	for i, row := range rows {
		result[i] = domain.GeneratedClip{
			ID:              fromPgUUID(row.ID),
			VideoID:         fromPgUUID(row.VideoID),
			ClipCandidateID: fromPgUUID(row.ClipCandidateID),
			FilePath:        row.FilePath,
			DurationSeconds: row.DurationSeconds,
			Title:           row.Title,
			Status:          row.Status,
			CreatedAt:       row.CreatedAt.Time,
		}
	}
	return result, nil
}

func (r *GeneratedClipRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.q.UpdateGeneratedClipStatus(ctx, sqlc.UpdateGeneratedClipStatusParams{
		ID:     toPgUUID(id),
		Status: status,
	})
}
