package domain

import (
	"context"

	"github.com/google/uuid"
)

// VideoRepository defines data access for videos.
type VideoRepository interface {
	Create(ctx context.Context, video *Video) error
	GetByID(ctx context.Context, id uuid.UUID) (*Video, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	UpdateDuration(ctx context.Context, id uuid.UUID, durationSeconds float64) error
}

// JobRepository defines data access for processing jobs.
type JobRepository interface {
	Create(ctx context.Context, job *ProcessingJob) error
	GetByID(ctx context.Context, id uuid.UUID) (*ProcessingJob, error)
	GetByVideoID(ctx context.Context, videoID uuid.UUID) (*ProcessingJob, error)
	ClaimNextPending(ctx context.Context) (*ProcessingJob, error)
	UpdateStep(ctx context.Context, id uuid.UUID, step string) error
	MarkProcessing(ctx context.Context, id uuid.UUID) error
	MarkCompleted(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error
}

// TranscriptRepository defines data access for transcripts.
type TranscriptRepository interface {
	Create(ctx context.Context, transcript *Transcript) error
	GetByVideoID(ctx context.Context, videoID uuid.UUID) (*Transcript, error)
}

// ClipCandidateRepository defines data access for clip candidates.
type ClipCandidateRepository interface {
	CreateBatch(ctx context.Context, candidates []ClipCandidate) error
	ListByVideoID(ctx context.Context, videoID uuid.UUID) ([]ClipCandidate, error)
}

// GeneratedClipRepository defines data access for generated clips.
type GeneratedClipRepository interface {
	Create(ctx context.Context, clip *GeneratedClip) error
	GetByID(ctx context.Context, id uuid.UUID) (*GeneratedClip, error)
	ListByVideoID(ctx context.Context, videoID uuid.UUID) ([]GeneratedClip, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
}

// MediaProcessor handles ffmpeg operations.
type MediaProcessor interface {
	ExtractAudio(ctx context.Context, videoPath, audioPath string) error
	CutClip(ctx context.Context, videoPath, outputPath string, startSec, endSec float64) error
	GetDuration(ctx context.Context, filePath string) (float64, error)
}

// TranscriptionProvider abstracts audio transcription.
type TranscriptionProvider interface {
	Transcribe(ctx context.Context, audioPath string) (*TranscriptionResult, error)
}

// TranscriptionResult is the output of a transcription provider.
type TranscriptionResult struct {
	FullText string
	Language string
	Segments []TranscriptSegment
}

// ScoringStrategy selects the best clip candidates from segments.
type ScoringStrategy interface {
	Score(segments []TranscriptSegment, maxClips int) []ClipCandidate
}

// Queue abstracts job queue operations.
type Queue interface {
	Enqueue(ctx context.Context, jobID uuid.UUID) error
	Dequeue(ctx context.Context) (*uuid.UUID, error)
}
