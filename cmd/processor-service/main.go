package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"

	"fiapx/processor-service/internal/application"
	"fiapx/processor-service/internal/config"
	"fiapx/processor-service/internal/infrastructure/archive"
	"fiapx/processor-service/internal/infrastructure/ffmpeg"
	"fiapx/processor-service/internal/infrastructure/messaging"
	"fiapx/processor-service/internal/infrastructure/storage"
	"fiapx/processor-service/internal/interfaces/metrics"
)

const uploadedQueue = "processor.video-uploaded"

type uuidGenerator struct{}

func (uuidGenerator) NewID() string { return uuid.NewString() }

type utcClock struct{}

func (utcClock) Now() time.Time { return time.Now().UTC() }

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("processor-service stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	objectStorage, err := storage.NewS3Storage(ctx, storage.Config{
		Endpoint: cfg.StorageEndpoint, AccessKey: cfg.StorageAccess, SecretKey: cfg.StorageSecret, Bucket: cfg.StorageBucket,
	})
	if err != nil {
		return err
	}

	broker := messaging.NewBroker(cfg.RabbitURL)
	defer broker.Close()
	if err := broker.DeclareTopology(messaging.QueueSpec{Name: uploadedQueue, RoutingKeys: []string{application.RoutingVideoUploaded}}); err != nil {
		return err
	}

	registry := prometheus.NewRegistry()
	registry.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	promMetrics := metrics.NewPrometheus(registry)

	processVideo := application.NewProcessVideo(application.Dependencies{
		Storage:   objectStorage,
		Extractor: ffmpeg.NewExtractor(cfg.FFmpegBinary, cfg.FrameInterval),
		Archiver:  archive.ZipArchiver{},
		Publisher: broker,
		Metrics:   promMetrics,
		IDs:       uuidGenerator{},
		Clock:     utcClock{},
		WorkDir:   cfg.WorkDir,
	})

	server := &http.Server{Addr: cfg.MetricsAddr, Handler: metrics.Handler(registry), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("metrics server failed", "error", err)
		}
	}()
	defer func() { _ = server.Shutdown(context.Background()) }()

	slog.Info("processor-service consuming", "queue", uploadedQueue, "concurrency", cfg.Concurrency)
	broker.Consume(ctx, uploadedQueue, cfg.Concurrency, func(ctx context.Context, routingKey string, body []byte) error {
		return promMetrics.Track(func() error { return processVideo.Handle(ctx, routingKey, body) })
	})
	return nil
}
