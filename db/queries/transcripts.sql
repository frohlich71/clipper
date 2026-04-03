-- name: CreateTranscript :one
INSERT INTO transcripts (id, video_id, full_text, language, raw_segments_json)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetTranscriptByVideoID :one
SELECT * FROM transcripts WHERE video_id = $1;
