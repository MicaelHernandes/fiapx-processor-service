package testdoubles

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var ErrBoom = errors.New("boom")

type ObjectStorage struct {
	mu          sync.Mutex
	Objects     map[string][]byte
	Deleted     []string
	DownloadErr error
	UploadErr   error
}

func NewObjectStorage() *ObjectStorage {
	return &ObjectStorage{Objects: map[string][]byte{}}
}

func (s *ObjectStorage) Download(_ context.Context, key, destination string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.DownloadErr != nil {
		return s.DownloadErr
	}
	data, ok := s.Objects[key]
	if !ok {
		return fmt.Errorf("object %s not found", key)
	}
	return os.WriteFile(destination, data, 0o600)
}

func (s *ObjectStorage) Upload(_ context.Context, key, source, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.UploadErr != nil {
		return s.UploadErr
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	s.Objects[key] = data
	return nil
}

func (s *ObjectStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Objects, key)
	s.Deleted = append(s.Deleted, key)
	return nil
}

type FrameExtractor struct {
	Frames int
	Err    error
}

func (e FrameExtractor) Extract(_ context.Context, _, outputDir string) ([]string, error) {
	if e.Err != nil {
		return nil, e.Err
	}
	files := make([]string, 0, e.Frames)
	for i := 1; i <= e.Frames; i++ {
		path := filepath.Join(outputDir, fmt.Sprintf("frame_%04d.png", i))
		if err := os.WriteFile(path, []byte("png"), 0o600); err != nil {
			return nil, err
		}
		files = append(files, path)
	}
	return files, nil
}

type Archiver struct {
	Err error
}

func (a Archiver) Archive(files []string, destination string) error {
	if a.Err != nil {
		return a.Err
	}
	return os.WriteFile(destination, []byte(fmt.Sprintf("zip:%d", len(files))), 0o600)
}

type PublishedMessage struct {
	RoutingKey string
	Payload    []byte
}

type EventPublisher struct {
	mu       sync.Mutex
	Messages []PublishedMessage
	FailOn   string
}

func (p *EventPublisher) Publish(_ context.Context, routingKey string, payload []byte) error {
	if routingKey == p.FailOn {
		return ErrBoom
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Messages = append(p.Messages, PublishedMessage{RoutingKey: routingKey, Payload: payload})
	return nil
}

func (p *EventPublisher) RoutingKeys() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	keys := make([]string, 0, len(p.Messages))
	for _, m := range p.Messages {
		keys = append(keys, m.RoutingKey)
	}
	return keys
}

type Metrics struct {
	mu      sync.Mutex
	Results []string
}

func (m *Metrics) ObserveProcessing(result string, _ time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Results = append(m.Results, result)
}

type StaticIDs struct{}

func (StaticIDs) NewID() string { return "event-id" }

type FixedClock struct{ At time.Time }

func (c FixedClock) Now() time.Time { return c.At }
