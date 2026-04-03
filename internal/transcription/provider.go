package transcription

import (
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/internal/domain"
	"github.com/victorfrohlich/clipper/internal/media"
)

// NewProvider creates a TranscriptionProvider based on the provider name.
func NewProvider(name, openAIAPIKey, whisperModel string, ffmpeg *media.FFmpeg, logger *zap.Logger) (domain.TranscriptionProvider, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "mock":
		return NewMockProvider(logger), nil
	case "whisper":
		if strings.TrimSpace(openAIAPIKey) == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY is required when TRANSCRIPTION_PROVIDER=whisper")
		}
		return NewWhisperProvider(openAIAPIKey, whisperModel, ffmpeg, logger), nil
	default:
		return nil, fmt.Errorf("unknown transcription provider: %s (supported: mock, whisper)", name)
	}
}
