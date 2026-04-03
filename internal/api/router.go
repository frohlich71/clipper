package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/internal/service"
)

func NewRouter(videoService *service.VideoService, logger *zap.Logger, maxUploadBytes int64) http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(RequestLogger(logger))

	h := NewHandler(videoService, logger, maxUploadBytes)

	// Simple test page for manual uploads.
	r.Get("/", h.UploadPage)
	r.Get("/upload", h.UploadPage)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Video routes
	r.Route("/videos", func(r chi.Router) {
		r.Post("/", h.UploadVideo)
		r.Get("/{id}", h.GetVideo)
		r.Get("/{id}/job", h.GetVideoJob)
		r.Get("/{id}/candidates", h.GetVideoCandidates)
		r.Get("/{id}/clips", h.GetVideoClips)
	})

	// Clip routes
	r.Route("/clips", func(r chi.Router) {
		r.Get("/{id}/download", h.DownloadClip)
	})

	return r
}
