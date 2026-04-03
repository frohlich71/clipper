package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/internal/domain"
	"github.com/victorfrohlich/clipper/internal/storage"
)

// Pipeline executes the full processing pipeline for a single job.
type Pipeline struct {
	videoRepo     domain.VideoRepository
	jobRepo       domain.JobRepository
	transcriptRepo domain.TranscriptRepository
	candidateRepo domain.ClipCandidateRepository
	clipRepo      domain.GeneratedClipRepository
	media         domain.MediaProcessor
	transcriber   domain.TranscriptionProvider
	scorer        domain.ScoringStrategy
	storage       *storage.Local
	maxClips      int
	logger        *zap.Logger
}

func NewPipeline(
	videoRepo domain.VideoRepository,
	jobRepo domain.JobRepository,
	transcriptRepo domain.TranscriptRepository,
	candidateRepo domain.ClipCandidateRepository,
	clipRepo domain.GeneratedClipRepository,
	media domain.MediaProcessor,
	transcriber domain.TranscriptionProvider,
	scorer domain.ScoringStrategy,
	store *storage.Local,
	maxClips int,
	logger *zap.Logger,
) *Pipeline {
	return &Pipeline{
		videoRepo:      videoRepo,
		jobRepo:        jobRepo,
		transcriptRepo: transcriptRepo,
		candidateRepo:  candidateRepo,
		clipRepo:       clipRepo,
		media:          media,
		transcriber:    transcriber,
		scorer:         scorer,
		storage:        store,
		maxClips:       maxClips,
		logger:         logger,
	}
}

func (p *Pipeline) Execute(ctx context.Context, job *domain.ProcessingJob) error {
	log := p.logger.With(
		zap.String("job_id", job.ID.String()),
		zap.String("video_id", job.VideoID.String()),
	)

	log.Info("starting pipeline")

	// Get video record.
	video, err := p.videoRepo.GetByID(ctx, job.VideoID)
	if err != nil {
		return p.fail(ctx, job, fmt.Errorf("fetching video: %w", err))
	}

	// Update video status to processing.
	if err := p.videoRepo.UpdateStatus(ctx, video.ID, domain.VideoStatusProcessing); err != nil {
		return p.fail(ctx, job, fmt.Errorf("updating video status: %w", err))
	}

	videoFullPath := p.storage.FullPath(video.StoragePath)

	// Step 1: Get video duration.
	duration, err := p.media.GetDuration(ctx, videoFullPath)
	if err != nil {
		return p.fail(ctx, job, fmt.Errorf("getting duration: %w", err))
	}
	if err := p.videoRepo.UpdateDuration(ctx, video.ID, duration); err != nil {
		return p.fail(ctx, job, fmt.Errorf("updating duration: %w", err))
	}
	log.Info("video duration", zap.Float64("seconds", duration))

	// Step 2: Extract audio.
	if err := p.jobRepo.UpdateStep(ctx, job.ID, domain.JobStepExtractAudio); err != nil {
		return p.fail(ctx, job, err)
	}

	audioRelPath := filepath.Join("audio", video.ID.String()+".mp3")
	audioFullPath := p.storage.FullPath(audioRelPath)

	if err := p.media.ExtractAudio(ctx, videoFullPath, audioFullPath); err != nil {
		return p.fail(ctx, job, fmt.Errorf("extracting audio: %w", err))
	}
	log.Info("audio extracted", zap.String("path", audioRelPath))

	// Step 3: Transcribe.
	if err := p.jobRepo.UpdateStep(ctx, job.ID, domain.JobStepTranscribe); err != nil {
		return p.fail(ctx, job, err)
	}

	result, err := p.transcriber.Transcribe(ctx, audioFullPath)
	if err != nil {
		return p.fail(ctx, job, fmt.Errorf("transcribing: %w", err))
	}

	segmentsJSON, err := json.Marshal(result.Segments)
	if err != nil {
		return p.fail(ctx, job, fmt.Errorf("marshaling segments: %w", err))
	}

	transcript := &domain.Transcript{
		ID:              uuid.New(),
		VideoID:         video.ID,
		FullText:        result.FullText,
		Language:        result.Language,
		RawSegmentsJSON: string(segmentsJSON),
	}
	if err := p.transcriptRepo.Create(ctx, transcript); err != nil {
		return p.fail(ctx, job, fmt.Errorf("saving transcript: %w", err))
	}
	log.Info("transcript saved", zap.Int("segments", len(result.Segments)))

	// Step 4: Score and select clip candidates.
	if err := p.jobRepo.UpdateStep(ctx, job.ID, domain.JobStepScore); err != nil {
		return p.fail(ctx, job, err)
	}

	candidates := p.scorer.Score(result.Segments, p.maxClips)
	for i := range candidates {
		candidates[i].VideoID = video.ID
	}

	if err := p.candidateRepo.CreateBatch(ctx, candidates); err != nil {
		return p.fail(ctx, job, fmt.Errorf("saving candidates: %w", err))
	}
	log.Info("clip candidates scored", zap.Int("count", len(candidates)))

	// Step 5: Generate clips.
	if err := p.jobRepo.UpdateStep(ctx, job.ID, domain.JobStepGenerateClips); err != nil {
		return p.fail(ctx, job, err)
	}

	for i, candidate := range candidates {
		clipID := uuid.New()
		clipRelPath := filepath.Join("clips", fmt.Sprintf("%s_%d.mp4", video.ID.String(), i+1))
		clipFullPath := p.storage.FullPath(clipRelPath)

		if err := p.media.CutClip(ctx, videoFullPath, clipFullPath, candidate.StartSeconds, candidate.EndSeconds); err != nil {
			log.Error("cutting clip failed",
				zap.Int("clip_index", i),
				zap.Error(err),
			)
			// Save the clip record as failed but continue with others.
			clip := &domain.GeneratedClip{
				ID:              clipID,
				VideoID:         video.ID,
				ClipCandidateID: candidate.ID,
				FilePath:        clipRelPath,
				DurationSeconds: candidate.EndSeconds - candidate.StartSeconds,
				Title:           fmt.Sprintf("Clip %d", i+1),
				Status:          domain.ClipStatusFailed,
			}
			p.clipRepo.Create(ctx, clip)
			continue
		}

		clip := &domain.GeneratedClip{
			ID:              clipID,
			VideoID:         video.ID,
			ClipCandidateID: candidate.ID,
			FilePath:        clipRelPath,
			DurationSeconds: candidate.EndSeconds - candidate.StartSeconds,
			Title:           fmt.Sprintf("Clip %d", i+1),
			Status:          domain.ClipStatusReady,
		}
		if err := p.clipRepo.Create(ctx, clip); err != nil {
			log.Error("saving clip record failed", zap.Error(err))
		}

		log.Info("clip generated",
			zap.Int("clip_index", i+1),
			zap.Float64("start", candidate.StartSeconds),
			zap.Float64("end", candidate.EndSeconds),
			zap.String("path", clipRelPath),
		)
	}

	// Mark job completed.
	if err := p.jobRepo.MarkCompleted(ctx, job.ID); err != nil {
		return fmt.Errorf("marking job completed: %w", err)
	}
	if err := p.videoRepo.UpdateStatus(ctx, video.ID, domain.VideoStatusCompleted); err != nil {
		return fmt.Errorf("updating video status: %w", err)
	}

	log.Info("pipeline completed successfully")
	return nil
}

func (p *Pipeline) fail(ctx context.Context, job *domain.ProcessingJob, err error) error {
	p.logger.Error("pipeline failed",
		zap.String("job_id", job.ID.String()),
		zap.Error(err),
	)
	if markErr := p.jobRepo.MarkFailed(ctx, job.ID, err.Error()); markErr != nil {
		p.logger.Error("failed to mark job as failed", zap.Error(markErr))
	}
	if markErr := p.videoRepo.UpdateStatus(ctx, job.VideoID, domain.VideoStatusFailed); markErr != nil {
		p.logger.Error("failed to update video status", zap.Error(markErr))
	}
	return err
}
