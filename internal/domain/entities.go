package domain

import (
	"time"

	"github.com/google/uuid"
)

// Video statuses
const (
	VideoStatusPending    = "pending"
	VideoStatusProcessing = "processing"
	VideoStatusCompleted  = "completed"
	VideoStatusFailed     = "failed"
)

// Job statuses
const (
	JobStatusPending    = "pending"
	JobStatusProcessing = "processing"
	JobStatusCompleted  = "completed"
	JobStatusFailed     = "failed"
)

// Job steps
const (
	JobStepQueued        = "queued"
	JobStepExtractAudio  = "extract_audio"
	JobStepTranscribe    = "transcribe"
	JobStepScore         = "score"
	JobStepGenerateClips = "generate_clips"
	JobStepDone          = "done"
)

// Clip statuses
const (
	ClipStatusPending   = "pending"
	ClipStatusReady     = "ready"
	ClipStatusFailed    = "failed"
)

type Video struct {
	ID               uuid.UUID  `json:"id"`
	OriginalFilename string     `json:"original_filename"`
	StoragePath      string     `json:"storage_path"`
	Status           string     `json:"status"`
	DurationSeconds  *float64   `json:"duration_seconds,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type ProcessingJob struct {
	ID           uuid.UUID  `json:"id"`
	VideoID      uuid.UUID  `json:"video_id"`
	Status       string     `json:"status"`
	Step         string     `json:"step"`
	ErrorMessage *string    `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
}

type Transcript struct {
	ID              uuid.UUID `json:"id"`
	VideoID         uuid.UUID `json:"video_id"`
	FullText        string    `json:"full_text"`
	Language        string    `json:"language"`
	RawSegmentsJSON string    `json:"raw_segments_json"`
	CreatedAt       time.Time `json:"created_at"`
}

type TranscriptSegment struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

type ClipCandidate struct {
	ID                uuid.UUID `json:"id"`
	VideoID           uuid.UUID `json:"video_id"`
	StartSeconds      float64   `json:"start_seconds"`
	EndSeconds        float64   `json:"end_seconds"`
	Score             float64   `json:"score"`
	Reason            string    `json:"reason"`
	TranscriptExcerpt string    `json:"transcript_excerpt"`
	CreatedAt         time.Time `json:"created_at"`
}

type GeneratedClip struct {
	ID              uuid.UUID  `json:"id"`
	VideoID         uuid.UUID  `json:"video_id"`
	ClipCandidateID uuid.UUID  `json:"clip_candidate_id"`
	FilePath        string     `json:"file_path"`
	DurationSeconds float64    `json:"duration_seconds"`
	Title           string     `json:"title"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
}
