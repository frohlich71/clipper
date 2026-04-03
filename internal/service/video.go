package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/internal/domain"
	"github.com/victorfrohlich/clipper/internal/storage"
)

type VideoService struct {
	videoRepo     domain.VideoRepository
	jobRepo       domain.JobRepository
	candidateRepo domain.ClipCandidateRepository
	clipRepo      domain.GeneratedClipRepository
	queue         domain.Queue
	storage       *storage.Local
	logger        *zap.Logger
}

func NewVideoService(
	videoRepo domain.VideoRepository,
	jobRepo domain.JobRepository,
	candidateRepo domain.ClipCandidateRepository,
	clipRepo domain.GeneratedClipRepository,
	queue domain.Queue,
	storage *storage.Local,
	logger *zap.Logger,
) *VideoService {
	return &VideoService{
		videoRepo:     videoRepo,
		jobRepo:       jobRepo,
		candidateRepo: candidateRepo,
		clipRepo:      clipRepo,
		queue:         queue,
		storage:       storage,
		logger:        logger,
	}
}

type UploadResult struct {
	Video *domain.Video         `json:"video"`
	Job   *domain.ProcessingJob `json:"job"`
}

func (s *VideoService) Upload(ctx context.Context, filename string, file io.Reader) (*UploadResult, error) {
	if filename == "" {
		return nil, domain.ErrNoFile
	}

	// Validate file extension.
	ext := filepath.Ext(filename)
	if !isVideoExtension(ext) {
		return nil, fmt.Errorf("%w: unsupported file type %s", domain.ErrInvalidFormat, ext)
	}

	videoID := uuid.New()
	relativePath := filepath.Join("videos", videoID.String()+ext)

	// Save file to storage.
	fullPath, err := s.storage.SaveFile(relativePath, file)
	if err != nil {
		return nil, fmt.Errorf("saving file: %w", err)
	}

	s.logger.Info("video file saved",
		zap.String("video_id", videoID.String()),
		zap.String("path", fullPath),
	)

	// Create video record.
	video := &domain.Video{
		ID:               videoID,
		OriginalFilename: filename,
		StoragePath:      relativePath,
		Status:           domain.VideoStatusPending,
	}
	if err := s.videoRepo.Create(ctx, video); err != nil {
		return nil, fmt.Errorf("creating video record: %w", err)
	}

	// Create processing job.
	job := &domain.ProcessingJob{
		ID:      uuid.New(),
		VideoID: videoID,
		Status:  domain.JobStatusPending,
		Step:    domain.JobStepQueued,
	}
	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("creating job: %w", err)
	}

	// Enqueue job for the worker.
	if err := s.queue.Enqueue(ctx, job.ID); err != nil {
		s.logger.Error("failed to enqueue job, will be picked up by polling",
			zap.Error(err),
			zap.String("job_id", job.ID.String()),
		)
		// Non-fatal: the worker also polls the DB for pending jobs as fallback.
	}

	return &UploadResult{Video: video, Job: job}, nil
}

func (s *VideoService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Video, error) {
	return s.videoRepo.GetByID(ctx, id)
}

func (s *VideoService) GetJob(ctx context.Context, videoID uuid.UUID) (*domain.ProcessingJob, error) {
	return s.jobRepo.GetByVideoID(ctx, videoID)
}

func (s *VideoService) GetCandidates(ctx context.Context, videoID uuid.UUID) ([]domain.ClipCandidate, error) {
	if _, err := s.videoRepo.GetByID(ctx, videoID); err != nil {
		return nil, err
	}
	return s.candidateRepo.ListByVideoID(ctx, videoID)
}

func (s *VideoService) GetClips(ctx context.Context, videoID uuid.UUID) ([]domain.GeneratedClip, error) {
	if _, err := s.videoRepo.GetByID(ctx, videoID); err != nil {
		return nil, err
	}
	return s.clipRepo.ListByVideoID(ctx, videoID)
}

func (s *VideoService) GetClipDownloadByID(ctx context.Context, clipID uuid.UUID) (*domain.GeneratedClip, string, error) {
	clip, err := s.clipRepo.GetByID(ctx, clipID)
	if err != nil {
		return nil, "", err
	}

	fullPath := s.storage.FullPath(clip.FilePath)
	if _, err := os.Stat(fullPath); err != nil {
		if os.IsNotExist(err) {
			return nil, "", domain.ErrNotFound
		}
		return nil, "", fmt.Errorf("checking clip file: %w", err)
	}

	return clip, fullPath, nil
}

func isVideoExtension(ext string) bool {
	allowed := map[string]bool{
		".mp4":  true,
		".mov":  true,
		".avi":  true,
		".mkv":  true,
		".webm": true,
		".flv":  true,
		".wmv":  true,
	}
	return allowed[ext]
}
