package transcription

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"

	"github.com/victorfrohlich/clipper/internal/domain"
	"github.com/victorfrohlich/clipper/internal/media"
)

const (
	whisperAPIURL       = "https://api.openai.com/v1/audio/transcriptions"
	whisperDefaultModel = "whisper-1"
	// OpenAI Whisper API has a 25MB file size limit.
	whisperMaxFileSize = 25 * 1024 * 1024

	// chunkDurationSecs is the duration of each audio chunk when splitting large files.
	chunkDurationSecs = 3600.0 // 60 minutes
	// chunkOverlapSecs is the overlap between adjacent chunks to avoid cutting mid-word.
	chunkOverlapSecs = 30.0
)

// whisperResponse is the verbose_json response from the OpenAI Whisper API.
type whisperResponse struct {
	Text     string           `json:"text"`
	Language string           `json:"language"`
	Duration float64          `json:"duration"`
	Segments []whisperSegment `json:"segments"`
}

// whisperSegment is a single segment from the Whisper verbose_json response.
type whisperSegment struct {
	ID               int     `json:"id"`
	Seek             int     `json:"seek"`
	Start            float64 `json:"start"`
	End              float64 `json:"end"`
	Text             string  `json:"text"`
	Tokens           []int   `json:"tokens"`
	Temperature      float64 `json:"temperature"`
	AvgLogprob       float64 `json:"avg_logprob"`
	CompressionRatio float64 `json:"compression_ratio"`
	NoSpeechProb     float64 `json:"no_speech_prob"`
}

// whisperErrorResponse represents an error returned by the OpenAI API.
type whisperErrorResponse struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

// WhisperProvider transcribes audio using the OpenAI Whisper API.
type WhisperProvider struct {
	apiKey     string
	model      string
	httpClient *http.Client
	logger     *zap.Logger
	splitter   *media.FFmpeg // used when audio exceeds whisperMaxFileSize
}

// NewWhisperProvider creates a new WhisperProvider with the given API key and model.
func NewWhisperProvider(apiKey, model string, ffmpeg *media.FFmpeg, logger *zap.Logger) *WhisperProvider {
	if strings.TrimSpace(model) == "" {
		model = whisperDefaultModel
	}

	return &WhisperProvider{
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{},
		logger:     logger,
		splitter:   ffmpeg,
	}
}

// Transcribe sends the audio file to the OpenAI Whisper API and returns
// a TranscriptionResult with segment timestamps. If the audio file exceeds
// the 25MB API limit it is automatically split into chunks and merged.
func (w *WhisperProvider) Transcribe(ctx context.Context, audioPath string) (*domain.TranscriptionResult, error) {
	log := w.logger.With(zap.String("audio_path", audioPath))
	log.Info("starting whisper transcription")

	fileInfo, err := os.Stat(audioPath)
	if err != nil {
		return nil, fmt.Errorf("whisper: audio file not found: %w", err)
	}

	if fileInfo.Size() <= whisperMaxFileSize {
		return w.transcribeSingle(ctx, audioPath)
	}

	log.Info("audio exceeds size limit, chunking",
		zap.Int64("size_bytes", fileInfo.Size()),
		zap.Int64("limit_bytes", whisperMaxFileSize),
	)
	chunkDir := filepath.Join(filepath.Dir(audioPath), "chunks", filepath.Base(audioPath))
	return w.chunkAndTranscribe(ctx, audioPath, chunkDir)
}

// transcribeSingle sends a single audio file directly to the Whisper API without size validation.
func (w *WhisperProvider) transcribeSingle(ctx context.Context, audioPath string) (*domain.TranscriptionResult, error) {
	log := w.logger.With(zap.String("audio_path", audioPath))

	fileInfo, err := os.Stat(audioPath)
	if err != nil {
		return nil, fmt.Errorf("whisper: audio file not found: %w", err)
	}

	log.Info("audio file validated",
		zap.Int64("size_bytes", fileInfo.Size()),
		zap.String("filename", filepath.Base(audioPath)),
	)

	// Build multipart form body.
	body, contentType, err := w.buildMultipartBody(audioPath)
	if err != nil {
		return nil, fmt.Errorf("whisper: building request body: %w", err)
	}

	// Create HTTP request.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, whisperAPIURL, body)
	if err != nil {
		return nil, fmt.Errorf("whisper: creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+w.apiKey)
	req.Header.Set("Content-Type", contentType)

	log.Info("sending request to OpenAI Whisper API",
		zap.String("model", w.model),
		zap.String("response_format", "verbose_json"),
	)

	// Execute request.
	resp, err := w.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("whisper: API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("whisper: reading response body: %w", err)
	}

	// Handle non-200 responses.
	if resp.StatusCode != http.StatusOK {
		var apiErr whisperErrorResponse
		if jsonErr := json.Unmarshal(respBody, &apiErr); jsonErr == nil && apiErr.Error.Message != "" {
			log.Error("whisper API error",
				zap.Int("status_code", resp.StatusCode),
				zap.String("error_type", apiErr.Error.Type),
				zap.String("error_message", apiErr.Error.Message),
			)
			return nil, fmt.Errorf("whisper: API error (HTTP %d): %s", resp.StatusCode, apiErr.Error.Message)
		}
		return nil, fmt.Errorf("whisper: API error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	// Parse successful response.
	var whisperResp whisperResponse
	if err := json.Unmarshal(respBody, &whisperResp); err != nil {
		return nil, fmt.Errorf("whisper: parsing response: %w", err)
	}

	log.Info("whisper transcription completed",
		zap.String("language", whisperResp.Language),
		zap.Float64("duration_seconds", whisperResp.Duration),
		zap.Int("segment_count", len(whisperResp.Segments)),
	)

	// Map Whisper segments to domain segments.
	segments := make([]domain.TranscriptSegment, 0, len(whisperResp.Segments))
	for _, seg := range whisperResp.Segments {
		segments = append(segments, domain.TranscriptSegment{
			Start: seg.Start,
			End:   seg.End,
			Text:  strings.TrimSpace(seg.Text),
		})
	}

	return &domain.TranscriptionResult{
		FullText: strings.TrimSpace(whisperResp.Text),
		Language: whisperResp.Language,
		Segments: segments,
	}, nil
}

// chunkAndTranscribe splits a large audio file into chunks, transcribes each,
// and merges the results with corrected absolute timestamps.
func (w *WhisperProvider) chunkAndTranscribe(ctx context.Context, audioPath, chunkDir string) (*domain.TranscriptionResult, error) {
	log := w.logger.With(zap.String("audio_path", audioPath))

	if err := os.MkdirAll(chunkDir, 0755); err != nil {
		return nil, fmt.Errorf("whisper: creating chunk dir: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(chunkDir); err != nil {
			log.Warn("failed to remove chunk directory", zap.String("dir", chunkDir), zap.Error(err))
		}
	}()

	chunks, err := w.splitter.SplitAudio(ctx, audioPath, chunkDurationSecs, chunkOverlapSecs, chunkDir)
	if err != nil {
		return nil, fmt.Errorf("whisper: splitting audio: %w", err)
	}
	log.Info("audio split into chunks", zap.Int("chunk_count", len(chunks)))

	var allSegments []domain.TranscriptSegment
	var fullText strings.Builder
	var language string

	for i, chunk := range chunks {
		log.Info("transcribing chunk",
			zap.Int("chunk", i),
			zap.Float64("start_offset", chunk.StartOffset),
		)

		res, err := w.transcribeSingle(ctx, chunk.Path)
		if err != nil {
			return nil, fmt.Errorf("whisper: transcribing chunk %d: %w", i, err)
		}

		if i == 0 {
			language = res.Language
		}

		for _, seg := range res.Segments {
			// Skip the overlap zone on chunks after the first to avoid duplicate segments.
			// The first chunk has no overlap to skip.
			if i > 0 && seg.Start < chunkOverlapSecs {
				continue
			}
			allSegments = append(allSegments, domain.TranscriptSegment{
				Start: seg.Start + chunk.StartOffset,
				End:   seg.End + chunk.StartOffset,
				Text:  seg.Text,
			})
		}

		if fullText.Len() > 0 {
			fullText.WriteString(" ")
		}
		fullText.WriteString(res.FullText)
	}

	log.Info("chunks merged",
		zap.Int("total_segments", len(allSegments)),
		zap.String("language", language),
	)

	return &domain.TranscriptionResult{
		FullText: strings.TrimSpace(fullText.String()),
		Language: language,
		Segments: allSegments,
	}, nil
}

// buildMultipartBody constructs the multipart form data for the Whisper API request.
func (w *WhisperProvider) buildMultipartBody(audioPath string) (*bytes.Buffer, string, error) {
	file, err := os.Open(audioPath)
	if err != nil {
		return nil, "", fmt.Errorf("opening audio file: %w", err)
	}
	defer file.Close()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add the audio file.
	part, err := writer.CreateFormFile("file", filepath.Base(audioPath))
	if err != nil {
		return nil, "", fmt.Errorf("creating form file: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, "", fmt.Errorf("copying file data: %w", err)
	}

	// Add model field.
	if err := writer.WriteField("model", w.model); err != nil {
		return nil, "", fmt.Errorf("writing model field: %w", err)
	}

	// Request verbose_json to get segment-level timestamps.
	if err := writer.WriteField("response_format", "verbose_json"); err != nil {
		return nil, "", fmt.Errorf("writing response_format field: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("closing multipart writer: %w", err)
	}

	return &buf, writer.FormDataContentType(), nil
}
