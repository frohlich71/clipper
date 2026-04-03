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

type TranscriptRepo struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewTranscriptRepo(pool *pgxpool.Pool) *TranscriptRepo {
	return &TranscriptRepo{
		pool: pool,
		q:    sqlc.New(pool),
	}
}

func (r *TranscriptRepo) Create(ctx context.Context, t *domain.Transcript) error {
	row, err := r.q.CreateTranscript(ctx, sqlc.CreateTranscriptParams{
		ID:              toPgUUID(t.ID),
		VideoID:         toPgUUID(t.VideoID),
		FullText:        t.FullText,
		Language:        t.Language,
		RawSegmentsJson: []byte(t.RawSegmentsJSON),
	})
	if err != nil {
		return err
	}
	t.CreatedAt = row.CreatedAt.Time
	return nil
}

func (r *TranscriptRepo) GetByVideoID(ctx context.Context, videoID uuid.UUID) (*domain.Transcript, error) {
	row, err := r.q.GetTranscriptByVideoID(ctx, toPgUUID(videoID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &domain.Transcript{
		ID:              fromPgUUID(row.ID),
		VideoID:         fromPgUUID(row.VideoID),
		FullText:        row.FullText,
		Language:        row.Language,
		RawSegmentsJSON: string(row.RawSegmentsJson),
		CreatedAt:       row.CreatedAt.Time,
	}, nil
}
