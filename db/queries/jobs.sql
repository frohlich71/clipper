-- name: CreateJob :one
INSERT INTO processing_jobs (id, video_id, status, step)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetJobByID :one
SELECT * FROM processing_jobs WHERE id = $1;

-- name: GetJobByVideoID :one
SELECT * FROM processing_jobs WHERE video_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: ClaimNextPendingJob :one
UPDATE processing_jobs
SET status = 'processing', started_at = now(), updated_at = now()
WHERE id = (
    SELECT id FROM processing_jobs
    WHERE status = 'pending'
    ORDER BY created_at ASC
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: UpdateJobStep :exec
UPDATE processing_jobs SET step = $2, updated_at = now() WHERE id = $1;

-- name: MarkJobCompleted :exec
UPDATE processing_jobs
SET status = 'completed', step = 'done', finished_at = now(), updated_at = now()
WHERE id = $1;

-- name: MarkJobFailed :exec
UPDATE processing_jobs
SET status = 'failed', error_message = $2, finished_at = now(), updated_at = now()
WHERE id = $1;
