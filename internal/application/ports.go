package application

import (
	"context"
	"time"
)

type ObjectStorage interface {
	Download(ctx context.Context, key, destination string) error
	Upload(ctx context.Context, key, source, contentType string) error
	Delete(ctx context.Context, key string) error
}

type FrameExtractor interface {
	Extract(ctx context.Context, videoPath, outputDir string) ([]string, error)
}

type Archiver interface {
	Archive(files []string, destination string) error
}

type EventPublisher interface {
	Publish(ctx context.Context, routingKey string, payload []byte) error
}

type Metrics interface {
	ObserveProcessing(result string, duration time.Duration)
}

type IDGenerator interface {
	NewID() string
}

type Clock interface {
	Now() time.Time
}
