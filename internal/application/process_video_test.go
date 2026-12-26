package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"fiapx/processor-service/internal/application"
	"fiapx/processor-service/internal/domain"
	"fiapx/processor-service/internal/testdoubles"
)

const objectKey = "uploads/u1/v1/clip.mp4"

type fixture struct {
	storage   *testdoubles.ObjectStorage
	publisher *testdoubles.EventPublisher
	metrics   *testdoubles.Metrics
	extractor testdoubles.FrameExtractor
	archiver  testdoubles.Archiver
}

func newFixture() *fixture {
	storage := testdoubles.NewObjectStorage()
	storage.Objects[objectKey] = []byte("video")
	return &fixture{
		storage:   storage,
		publisher: &testdoubles.EventPublisher{},
		metrics:   &testdoubles.Metrics{},
		extractor: testdoubles.FrameExtractor{Frames: 5},
	}
}

func (f *fixture) handle(t *testing.T, payload []byte) error {
	t.Helper()
	uc := application.NewProcessVideo(application.Dependencies{
		Storage:   f.storage,
		Extractor: f.extractor,
		Archiver:  f.archiver,
		Publisher: f.publisher,
		Metrics:   f.metrics,
		IDs:       testdoubles.StaticIDs{},
		Clock:     testdoubles.FixedClock{At: time.Now()},
		WorkDir:   t.TempDir(),
	})
	return uc.Handle(context.Background(), application.RoutingVideoUploaded, payload)
}

func uploadedEvent(t *testing.T) []byte {
	t.Helper()
	body, err := json.Marshal(application.VideoUploaded{
		VideoID: "v1", UserID: "u1", UserEmail: "u1@fiapx.local", OriginalName: "clip.mp4", ObjectKey: objectKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func lastEvent(t *testing.T, p *testdoubles.EventPublisher) application.VideoStatusChanged {
	t.Helper()
	var event application.VideoStatusChanged
	if err := json.Unmarshal(p.Messages[len(p.Messages)-1].Payload, &event); err != nil {
		t.Fatal(err)
	}
	return event
}

func TestProcessVideoSuccess(t *testing.T) {
	f := newFixture()

	if err := f.handle(t, uploadedEvent(t)); err != nil {
		t.Fatal(err)
	}

	want := []string{application.RoutingVideoProcessing, application.RoutingVideoProcessed}
	if got := f.publisher.RoutingKeys(); !reflect.DeepEqual(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}
	event := lastEvent(t, f.publisher)
	if event.ZipKey != "zips/u1/v1.zip" || event.FrameCount != 5 || event.UserEmail != "u1@fiapx.local" {
		t.Errorf("processed event = %+v", event)
	}
	if string(f.storage.Objects["zips/u1/v1.zip"]) != "zip:5" {
		t.Error("zip not uploaded")
	}
	if !reflect.DeepEqual(f.metrics.Results, []string{"done"}) {
		t.Errorf("metrics = %v", f.metrics.Results)
	}
}

func TestProcessVideoFailuresPublishCompensation(t *testing.T) {
	cases := map[string]struct {
		arrange func(*fixture)
		reason  string
	}{
		"download fails":  {func(f *fixture) { f.storage.DownloadErr = testdoubles.ErrBoom }, "download video: boom"},
		"corrupted video": {func(f *fixture) { f.extractor.Err = domain.ErrCorruptedVideo }, domain.ErrCorruptedVideo.Error()},
		"no frames":       {func(f *fixture) { f.extractor.Frames = 0 }, domain.ErrNoFrames.Error()},
		"archive fails":   {func(f *fixture) { f.archiver.Err = testdoubles.ErrBoom }, "archive frames: boom"},
		"upload fails":    {func(f *fixture) { f.storage.UploadErr = testdoubles.ErrBoom }, "upload zip: boom"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			tc.arrange(f)

			if err := f.handle(t, uploadedEvent(t)); err != nil {
				t.Fatalf("failure should be handled, got %v", err)
			}

			want := []string{application.RoutingVideoProcessing, application.RoutingVideoFailed}
			if got := f.publisher.RoutingKeys(); !reflect.DeepEqual(got, want) {
				t.Errorf("events = %v", got)
			}
			if reason := lastEvent(t, f.publisher).Reason; reason != tc.reason {
				t.Errorf("reason = %q, want %q", reason, tc.reason)
			}
			if len(f.storage.Deleted) != 1 || f.storage.Deleted[0] != "zips/u1/v1.zip" {
				t.Errorf("partial zip should be deleted, deleted = %v", f.storage.Deleted)
			}
			if !reflect.DeepEqual(f.metrics.Results, []string{"failed"}) {
				t.Errorf("metrics = %v", f.metrics.Results)
			}
		})
	}
}

func TestProcessVideoRejectsInvalidMessages(t *testing.T) {
	f := newFixture()

	if err := f.handle(t, []byte("not json")); err == nil {
		t.Error("invalid json should return error")
	}
	if err := f.handle(t, []byte(`{"video_id":"v1"}`)); !errors.Is(err, domain.ErrInvalidJob) {
		t.Errorf("invalid job err = %v", err)
	}
	if len(f.publisher.Messages) != 0 {
		t.Error("no events expected")
	}
}

func TestProcessVideoReturnsErrorWhenBrokerUnavailable(t *testing.T) {
	for _, key := range []string{application.RoutingVideoProcessing, application.RoutingVideoProcessed} {
		f := newFixture()
		f.publisher.FailOn = key

		if err := f.handle(t, uploadedEvent(t)); !errors.Is(err, testdoubles.ErrBoom) {
			t.Errorf("fail on %s: err = %v", key, err)
		}
	}
}
