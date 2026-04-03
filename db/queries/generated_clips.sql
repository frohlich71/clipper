-- name: CreateGeneratedClip :one
INSERT INTO generated_clips (id, video_id, clip_candidate_id, file_path, duration_seconds, title, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListGeneratedClipsByVideoID :many
SELECT * FROM generated_clips WHERE video_id = $1 ORDER BY created_at ASC;

-- name: UpdateGeneratedClipStatus :exec
UPDATE generated_clips SET status = $2 WHERE id = $1;
