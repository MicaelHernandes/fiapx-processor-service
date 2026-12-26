package ffmpeg

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"fiapx/processor-service/internal/domain"
)

type Extractor struct {
	binary          string
	intervalSeconds int
}

func NewExtractor(binary string, intervalSeconds int) *Extractor {
	return &Extractor{binary: binary, intervalSeconds: intervalSeconds}
}

func (e *Extractor) Extract(ctx context.Context, videoPath, outputDir string) ([]string, error) {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, e.binary,
		"-hide_banner", "-loglevel", "error",
		"-i", videoPath,
		"-vf", fmt.Sprintf("fps=1/%d", e.intervalSeconds),
		filepath.Join(outputDir, "frame_%04d.png"),
	)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrCorruptedVideo, strings.TrimSpace(lastLine(stderr.String())))
	}

	frames, err := filepath.Glob(filepath.Join(outputDir, "frame_*.png"))
	if err != nil {
		return nil, err
	}
	sort.Strings(frames)
	return frames, nil
}

func lastLine(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	return lines[len(lines)-1]
}
