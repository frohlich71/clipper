package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Local implements file storage on the local filesystem.
// Designed with an interface-compatible shape so we can swap to S3 later.
type Local struct {
	basePath string
}

func NewLocal(basePath string) *Local {
	return &Local{basePath: basePath}
}

func (s *Local) BasePath() string {
	return s.basePath
}

func (s *Local) VideoDir() string {
	return filepath.Join(s.basePath, "videos")
}

func (s *Local) AudioDir() string {
	return filepath.Join(s.basePath, "audio")
}

func (s *Local) ClipDir() string {
	return filepath.Join(s.basePath, "clips")
}

// EnsureDirs creates all required subdirectories.
func (s *Local) EnsureDirs() error {
	dirs := []string{s.VideoDir(), s.AudioDir(), s.ClipDir()}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", dir, err)
		}
	}
	return nil
}

// SaveFile writes the reader content to the given relative path under basePath.
func (s *Local) SaveFile(relativePath string, r io.Reader) (string, error) {
	fullPath := filepath.Join(s.basePath, relativePath)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("creating directory: %w", err)
	}

	f, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("creating file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, r); err != nil {
		return "", fmt.Errorf("writing file: %w", err)
	}
	return fullPath, nil
}

// FullPath returns the absolute path for a relative storage path.
func (s *Local) FullPath(relativePath string) string {
	return filepath.Join(s.basePath, relativePath)
}
