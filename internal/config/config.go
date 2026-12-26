package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	MetricsAddr     string
	RabbitURL       string
	Concurrency     int
	FFmpegBinary    string
	FrameInterval   int
	WorkDir         string
	StorageEndpoint string
	StorageAccess   string
	StorageSecret   string
	StorageBucket   string
}

func Load() (Config, error) {
	cfg := Config{
		MetricsAddr:     env("METRICS_ADDR", ":8081"),
		RabbitURL:       os.Getenv("RABBITMQ_URL"),
		Concurrency:     envInt("WORKER_CONCURRENCY", 2),
		FFmpegBinary:    env("FFMPEG_BINARY", "ffmpeg"),
		FrameInterval:   envInt("FRAME_INTERVAL_SECONDS", 1),
		WorkDir:         env("WORK_DIR", os.TempDir()),
		StorageEndpoint: env("STORAGE_ENDPOINT", "localhost:9000"),
		StorageAccess:   os.Getenv("STORAGE_ACCESS_KEY"),
		StorageSecret:   os.Getenv("STORAGE_SECRET_KEY"),
		StorageBucket:   env("STORAGE_BUCKET", "fiapx-frames"),
	}
	for name, value := range map[string]string{
		"RABBITMQ_URL": cfg.RabbitURL, "STORAGE_ACCESS_KEY": cfg.StorageAccess, "STORAGE_SECRET_KEY": cfg.StorageSecret,
	} {
		if value == "" {
			return Config{}, fmt.Errorf("%s is required", name)
		}
	}
	if cfg.Concurrency < 1 || cfg.FrameInterval < 1 {
		return Config{}, fmt.Errorf("WORKER_CONCURRENCY and FRAME_INTERVAL_SECONDS must be positive")
	}
	return cfg, nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return fallback
	}
	return value
}
