package application

import (
	"time"

	"fiapx/processor-service/internal/domain"
)

const (
	RoutingVideoUploaded   = "video.uploaded"
	RoutingVideoProcessing = "video.processing"
	RoutingVideoProcessed  = "video.processed"
	RoutingVideoFailed     = "video.failed"
)

type VideoUploaded struct {
	EventID      string    `json:"event_id"`
	VideoID      string    `json:"video_id"`
	UserID       string    `json:"user_id"`
	UserEmail    string    `json:"user_email"`
	OriginalName string    `json:"original_name"`
	ObjectKey    string    `json:"object_key"`
	OccurredAt   time.Time `json:"occurred_at"`
}

func (e VideoUploaded) Job() domain.Job {
	return domain.Job{
		VideoID:      e.VideoID,
		UserID:       e.UserID,
		UserEmail:    e.UserEmail,
		OriginalName: e.OriginalName,
		ObjectKey:    e.ObjectKey,
	}
}

type VideoStatusChanged struct {
	EventID      string    `json:"event_id"`
	VideoID      string    `json:"video_id"`
	UserID       string    `json:"user_id"`
	UserEmail    string    `json:"user_email"`
	OriginalName string    `json:"original_name"`
	ZipKey       string    `json:"zip_key,omitempty"`
	FrameCount   int       `json:"frame_count,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	OccurredAt   time.Time `json:"occurred_at"`
}
