package media

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"go.uber.org/zap"
)

// FFmpeg implements domain.MediaProcessor using the ffmpeg CLI.
type FFmpeg struct {
	logger *zap.Logger
}

func NewFFmpeg(logger *zap.Logger) *FFmpeg {
	return &FFmpeg{logger: logger}
}

// ExtractAudio extracts audio from a video file to MP3 format optimised for speech recognition.
// 32kbps mono MP3 produces ~14MB/hour vs ~115MB/hour for WAV 16kHz PCM.
func (f *FFmpeg) ExtractAudio(ctx context.Context, videoPath, audioPath string) error {
	if err := validatePath(videoPath); err != nil {
		return fmt.Errorf("invalid video path: %w", err)
	}

	args := []string{
		"-i", videoPath,
		"-vn",
		"-acodec", "libmp3lame",
		"-ab", "32k",
		"-ac", "1",
		"-y",
		audioPath,
	}

	return f.run(ctx, args)
}

// AudioChunk is one piece of a split audio file with its temporal offset in the original.
type AudioChunk struct {
	Path        string
	StartOffset float64 // seconds into the original audio where this chunk begins
}

// SplitAudio splits an audio file into fixed-duration chunks with overlap.
// chunkSecs is the chunk duration; overlapSecs is the trailing overlap shared with the next chunk.
// outputDir must already exist. Returns the list of chunks with their start offsets.
func (f *FFmpeg) SplitAudio(ctx context.Context, audioPath string, chunkSecs, overlapSecs float64, outputDir string) ([]AudioChunk, error) {
	if err := validatePath(audioPath); err != nil {
		return nil, fmt.Errorf("invalid audio path: %w", err)
	}

	totalDuration, err := f.GetDuration(ctx, audioPath)
	if err != nil {
		return nil, fmt.Errorf("getting audio duration: %w", err)
	}

	step := chunkSecs - overlapSecs
	var chunks []AudioChunk
	n := 0

	for start := 0.0; start < totalDuration; start += step {
		outPath := fmt.Sprintf("%s/chunk_%d.mp3", outputDir, n)
		args := []string{
			"-ss", fmt.Sprintf("%.3f", start),
			"-i", audioPath,
			"-t", fmt.Sprintf("%.3f", chunkSecs),
			"-acodec", "copy",
			"-y",
			outPath,
		}
		if err := f.run(ctx, args); err != nil {
			return nil, fmt.Errorf("splitting chunk %d (start=%.1fs): %w", n, start, err)
		}
		chunks = append(chunks, AudioChunk{Path: outPath, StartOffset: start})
		n++
	}

	return chunks, nil
}

// CutClip cuts a segment from a video file.
func (f *FFmpeg) CutClip(ctx context.Context, videoPath, outputPath string, startSec, endSec float64) error {
	if err := validatePath(videoPath); err != nil {
		return fmt.Errorf("invalid video path: %w", err)
	}
	if endSec <= startSec {
		return fmt.Errorf("end time (%.2f) must be after start time (%.2f)", endSec, startSec)
	}

	duration := endSec - startSec
	args := []string{
		"-i", videoPath,
		"-ss", fmt.Sprintf("%.3f", startSec),
		"-t", fmt.Sprintf("%.3f", duration),
		"-c", "copy", // fast copy without re-encoding
		"-y",
		outputPath,
	}

	return f.run(ctx, args)
}

// GetDuration returns the duration of a media file in seconds.
func (f *FFmpeg) GetDuration(ctx context.Context, filePath string) (float64, error) {
	if err := validatePath(filePath); err != nil {
		return 0, fmt.Errorf("invalid file path: %w", err)
	}

	args := []string{
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		filePath,
	}

	f.logger.Debug("running ffprobe", zap.Strings("args", args))

	cmd := exec.CommandContext(ctx, "ffprobe", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		f.logger.Error("ffprobe failed",
			zap.String("stderr", stderr.String()),
			zap.Error(err),
		)
		return 0, fmt.Errorf("ffprobe failed: %s: %w", stderr.String(), err)
	}

	durationStr := strings.TrimSpace(stdout.String())
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing duration %q: %w", durationStr, err)
	}

	return duration, nil
}

func (f *FFmpeg) run(ctx context.Context, args []string) error {
	f.logger.Debug("running ffmpeg", zap.Strings("args", args))

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		f.logger.Error("ffmpeg failed",
			zap.String("stderr", stderr.String()),
			zap.Error(err),
		)
		return fmt.Errorf("ffmpeg failed: %s: %w", stderr.String(), err)
	}

	return nil
}

func validatePath(p string) error {
	if p == "" {
		return fmt.Errorf("path is empty")
	}
	if _, err := os.Stat(p); err != nil {
		return fmt.Errorf("path does not exist: %w", err)
	}
	return nil
}
