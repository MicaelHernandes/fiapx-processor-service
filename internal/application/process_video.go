package application

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"fiapx/processor-service/internal/domain"
)

type ProcessVideo struct {
	storage   ObjectStorage
	extractor FrameExtractor
	archiver  Archiver
	publisher EventPublisher
	metrics   Metrics
	ids       IDGenerator
	clock     Clock
	workDir   string
}

type Dependencies struct {
	Storage   ObjectStorage
	Extractor FrameExtractor
	Archiver  Archiver
	Publisher EventPublisher
	Metrics   Metrics
	IDs       IDGenerator
	Clock     Clock
	WorkDir   string
}

func NewProcessVideo(deps Dependencies) *ProcessVideo {
	return &ProcessVideo{
		storage:   deps.Storage,
		extractor: deps.Extractor,
		archiver:  deps.Archiver,
		publisher: deps.Publisher,
		metrics:   deps.Metrics,
		ids:       deps.IDs,
		clock:     deps.Clock,
		workDir:   deps.WorkDir,
	}
}

func (uc *ProcessVideo) Handle(ctx context.Context, _ string, payload []byte) error {
	var event VideoUploaded
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("decode video.uploaded: %w", err)
	}
	job := event.Job()
	if err := job.Validate(); err != nil {
		return err
	}

	if err := uc.publish(ctx, RoutingVideoProcessing, job, domain.Result{}, ""); err != nil {
		return err
	}

	started := uc.clock.Now()
	result, err := uc.process(ctx, job)
	if err != nil {
		slog.Error("video processing failed", "video_id", job.VideoID, "error", err)
		uc.metrics.ObserveProcessing("failed", uc.clock.Now().Sub(started))
		_ = uc.storage.Delete(ctx, job.ZipKey())
		return uc.publish(ctx, RoutingVideoFailed, job, domain.Result{}, err.Error())
	}

	uc.metrics.ObserveProcessing("done", uc.clock.Now().Sub(started))
	slog.Info("video processed", "video_id", job.VideoID, "frames", result.FrameCount)
	return uc.publish(ctx, RoutingVideoProcessed, job, result, "")
}

func (uc *ProcessVideo) process(ctx context.Context, job domain.Job) (domain.Result, error) {
	dir, err := os.MkdirTemp(uc.workDir, "job-"+job.VideoID+"-")
	if err != nil {
		return domain.Result{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	videoPath := filepath.Join(dir, job.LocalVideoName())
	if err := uc.storage.Download(ctx, job.ObjectKey, videoPath); err != nil {
		return domain.Result{}, fmt.Errorf("download video: %w", err)
	}

	framesDir := filepath.Join(dir, "frames")
	if err := os.Mkdir(framesDir, 0o750); err != nil {
		return domain.Result{}, err
	}
	frames, err := uc.extractor.Extract(ctx, videoPath, framesDir)
	if err != nil {
		return domain.Result{}, err
	}
	if len(frames) == 0 {
		return domain.Result{}, domain.ErrNoFrames
	}

	zipPath := filepath.Join(dir, "frames.zip")
	if err := uc.archiver.Archive(frames, zipPath); err != nil {
		return domain.Result{}, fmt.Errorf("archive frames: %w", err)
	}
	if err := uc.storage.Upload(ctx, job.ZipKey(), zipPath, "application/zip"); err != nil {
		return domain.Result{}, fmt.Errorf("upload zip: %w", err)
	}
	return domain.Result{ZipKey: job.ZipKey(), FrameCount: len(frames)}, nil
}

func (uc *ProcessVideo) publish(ctx context.Context, routingKey string, job domain.Job, result domain.Result, reason string) error {
	body, err := json.Marshal(VideoStatusChanged{
		EventID:      uc.ids.NewID(),
		VideoID:      job.VideoID,
		UserID:       job.UserID,
		UserEmail:    job.UserEmail,
		OriginalName: job.OriginalName,
		ZipKey:       result.ZipKey,
		FrameCount:   result.FrameCount,
		Reason:       reason,
		OccurredAt:   uc.clock.Now(),
	})
	if err != nil {
		return err
	}
	return uc.publisher.Publish(ctx, routingKey, body)
}
