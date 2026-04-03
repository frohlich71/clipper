-- name: CreateVideo :one
INSERT INTO videos (id, original_filename, storage_path, status)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetVideoByID :one
SELECT * FROM videos WHERE id = $1;

-- name: UpdateVideoStatus :exec
UPDATE videos SET status = $2, updated_at = now() WHERE id = $1;

-- name: UpdateVideoDuration :exec
UPDATE videos SET duration_seconds = $2, updated_at = now() WHERE id = $1;
