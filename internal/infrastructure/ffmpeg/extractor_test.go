package ffmpeg

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"fiapx/processor-service/internal/domain"
)

func requireFFmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
}

func TestExtractFramesFromGeneratedVideo(t *testing.T) {
	requireFFmpeg(t)
	dir := t.TempDir()
	video := filepath.Join(dir, "sample.mp4")
	generate := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=duration=3:size=160x120:rate=10", video)
	if out, err := generate.CombinedOutput(); err != nil {
		t.Fatalf("generate sample: %v %s", err, out)
	}
	frames := filepath.Join(dir, "frames")
	_ = os.Mkdir(frames, 0o750)

	files, err := NewExtractor("ffmpeg", 1).Extract(context.Background(), video, frames)

	if err != nil || len(files) < 3 {
		t.Errorf("files = %d, err = %v", len(files), err)
	}
}

func TestExtractFailsForCorruptedVideo(t *testing.T) {
	requireFFmpeg(t)
	dir := t.TempDir()
	video := filepath.Join(dir, "broken.mp4")
	_ = os.WriteFile(video, []byte("not a video"), 0o600)

	_, err := NewExtractor("ffmpeg", 1).Extract(context.Background(), video, dir)

	if !errors.Is(err, domain.ErrCorruptedVideo) {
		t.Errorf("err = %v", err)
	}
}

func TestExtractFailsWhenBinaryMissing(t *testing.T) {
	_, err := NewExtractor("ffmpeg-does-not-exist", 1).Extract(context.Background(), "in.mp4", t.TempDir())
	if !errors.Is(err, domain.ErrCorruptedVideo) {
		t.Errorf("err = %v", err)
	}
}
