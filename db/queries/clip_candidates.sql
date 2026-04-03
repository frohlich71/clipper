-- name: CreateClipCandidate :one
INSERT INTO clip_candidates (id, video_id, start_seconds, end_seconds, score, reason, transcript_excerpt)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListClipCandidatesByVideoID :many
SELECT * FROM clip_candidates WHERE video_id = $1 ORDER BY score DESC;
