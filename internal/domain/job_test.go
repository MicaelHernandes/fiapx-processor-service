package domain

import (
	"errors"
	"testing"
)

func TestJobValidate(t *testing.T) {
	valid := Job{VideoID: "v1", UserID: "u1", ObjectKey: "uploads/u1/v1/a.mp4"}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid job: %v", err)
	}

	for name, job := range map[string]Job{
		"missing video":  {UserID: "u1", ObjectKey: "k"},
		"missing user":   {VideoID: "v1", ObjectKey: "k"},
		"missing object": {VideoID: "v1", UserID: "u1"},
	} {
		if err := job.Validate(); !errors.Is(err, ErrInvalidJob) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestJobPaths(t *testing.T) {
	job := Job{VideoID: "v1", UserID: "u1", ObjectKey: "uploads/u1/v1/clip.mov"}

	if job.ZipKey() != "zips/u1/v1.zip" {
		t.Errorf("zip key = %s", job.ZipKey())
	}
	if job.LocalVideoName() != "input.mov" {
		t.Errorf("local name = %s", job.LocalVideoName())
	}
}
