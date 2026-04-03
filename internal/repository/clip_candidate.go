package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/victorfrohlich/clipper/db/sqlc"
	"github.com/victorfrohlich/clipper/internal/domain"
)

type ClipCandidateRepo struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

func NewClipCandidateRepo(pool *pgxpool.Pool) *ClipCandidateRepo {
	return &ClipCandidateRepo{
		pool: pool,
		q:    sqlc.New(pool),
	}
}

func (r *ClipCandidateRepo) CreateBatch(ctx context.Context, candidates []domain.ClipCandidate) error {
	for i := range candidates {
		_, err := r.q.CreateClipCandidate(ctx, sqlc.CreateClipCandidateParams{
			ID:                toPgUUID(candidates[i].ID),
			VideoID:           toPgUUID(candidates[i].VideoID),
			StartSeconds:      candidates[i].StartSeconds,
			EndSeconds:        candidates[i].EndSeconds,
			Score:             candidates[i].Score,
			Reason:            candidates[i].Reason,
			TranscriptExcerpt: candidates[i].TranscriptExcerpt,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *ClipCandidateRepo) ListByVideoID(ctx context.Context, videoID uuid.UUID) ([]domain.ClipCandidate, error) {
	rows, err := r.q.ListClipCandidatesByVideoID(ctx, toPgUUID(videoID))
	if err != nil {
		return nil, err
	}
	result := make([]domain.ClipCandidate, len(rows))
	for i, row := range rows {
		result[i] = domain.ClipCandidate{
			ID:                fromPgUUID(row.ID),
			VideoID:           fromPgUUID(row.VideoID),
			StartSeconds:      row.StartSeconds,
			EndSeconds:        row.EndSeconds,
			Score:             row.Score,
			Reason:            row.Reason,
			TranscriptExcerpt: row.TranscriptExcerpt,
			CreatedAt:         row.CreatedAt.Time,
		}
	}
	return result, nil
}
