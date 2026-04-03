package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	Redis         RedisConfig
	Storage       StorageConfig
	Worker        WorkerConfig
	Transcription TranscriptionConfig
}

type ServerConfig struct {
	Port           string
	MaxUploadBytes int64
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

type RedisConfig struct {
	Addr     string
	Password string
}

type StorageConfig struct {
	BasePath string
}

type WorkerConfig struct {
	PollInterval time.Duration
	MaxClips     int
}

type TranscriptionConfig struct {
	Provider     string // mock, whisper
	OpenAIAPIKey string
	WhisperModel string
}

func Load() (*Config, error) {
	pollInterval, err := time.ParseDuration(getEnv("WORKER_POLL_INTERVAL", "5s"))
	if err != nil {
		return nil, fmt.Errorf("invalid WORKER_POLL_INTERVAL: %w", err)
	}

	maxUploadMB, err := strconv.ParseInt(getEnv("SERVER_MAX_UPLOAD_MB", "500"), 10, 64)
	if err != nil || maxUploadMB <= 0 {
		return nil, fmt.Errorf("invalid SERVER_MAX_UPLOAD_MB: must be a positive integer")
	}

	maxClips := 3
	if v := os.Getenv("WORKER_MAX_CLIPS"); v != "" {
		fmt.Sscanf(v, "%d", &maxClips)
	}

	return &Config{
		Server: ServerConfig{
			Port:           getEnv("SERVER_PORT", "8080"),
			MaxUploadBytes: maxUploadMB << 20, // MB to bytes
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "clipper"),
			Password: getEnv("DB_PASSWORD", "clipper_secret"),
			Name:     getEnv("DB_NAME", "clipper"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
		},
		Storage: StorageConfig{
			BasePath: getEnv("STORAGE_BASE_PATH", "./uploads"),
		},
		Worker: WorkerConfig{
			PollInterval: pollInterval,
			MaxClips:     maxClips,
		},
		Transcription: TranscriptionConfig{
			Provider:     getEnv("TRANSCRIPTION_PROVIDER", "mock"),
			OpenAIAPIKey: strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
			WhisperModel: getEnv("WHISPER_MODEL", "whisper-1"),
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
