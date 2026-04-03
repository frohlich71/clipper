package api

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/internal/domain"
	"github.com/victorfrohlich/clipper/internal/service"
)

type Handler struct {
	videoService   *service.VideoService
	logger         *zap.Logger
	maxUploadBytes int64
}

const defaultMaxUploadBytes int64 = 500 << 20

func NewHandler(videoService *service.VideoService, logger *zap.Logger, maxUploadBytes int64) *Handler {
	if maxUploadBytes <= 0 {
		maxUploadBytes = defaultMaxUploadBytes
	}

	return &Handler{
		videoService:   videoService,
		logger:         logger,
		maxUploadBytes: maxUploadBytes,
	}
}

// UploadVideo handles POST /videos
func (h *Handler) UploadVideo(w http.ResponseWriter, r *http.Request) {
	// Limit upload size to a configured max (in bytes).
	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes)

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			limitMB := h.maxUploadBytes >> 20
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("file exceeds upload limit (%dMB)", limitMB))
			return
		}
		writeError(w, http.StatusBadRequest, "failed to parse form: "+err.Error())
		return
	}

	file, header, err := r.FormFile("video")
	if err != nil {
		writeError(w, http.StatusBadRequest, "no video file provided")
		return
	}
	defer file.Close()

	result, err := h.videoService.Upload(r.Context(), header.Filename, file)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidFormat) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.logger.Error("upload failed", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "upload failed")
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

// GetVideo handles GET /videos/{id}
func (h *Handler) GetVideo(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid video ID")
		return
	}

	video, err := h.videoService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "video not found")
			return
		}
		h.logger.Error("get video failed", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, video)
}

// GetVideoJob handles GET /videos/{id}/job
func (h *Handler) GetVideoJob(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid video ID")
		return
	}

	job, err := h.videoService.GetJob(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "job not found")
			return
		}
		h.logger.Error("get job failed", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, job)
}

// GetVideoCandidates handles GET /videos/{id}/candidates
func (h *Handler) GetVideoCandidates(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid video ID")
		return
	}

	candidates, err := h.videoService.GetCandidates(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "video not found")
			return
		}
		h.logger.Error("get candidates failed", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, candidates)
}

// GetVideoClips handles GET /videos/{id}/clips
func (h *Handler) GetVideoClips(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid video ID")
		return
	}

	clips, err := h.videoService.GetClips(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "video not found")
			return
		}
		h.logger.Error("get clips failed", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, clips)
}

// DownloadClip handles GET /clips/{id}/download
func (h *Handler) DownloadClip(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid clip ID")
		return
	}

	clip, fullPath, err := h.videoService.GetClipDownloadByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "clip not found")
			return
		}
		h.logger.Error("download clip failed", zap.Error(err), zap.String("clip_id", id.String()))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	filename := filepath.Base(clip.FilePath)
	if filepath.Ext(filename) == "" {
		filename = filename + ".mp4"
	}

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	http.ServeFile(w, r, fullPath)
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
