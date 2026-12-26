package domain

import (
	"errors"
	"path"
)

var (
	ErrInvalidJob     = errors.New("invalid processing job")
	ErrNoFrames       = errors.New("no frames could be extracted from the video")
	ErrCorruptedVideo = errors.New("video could not be decoded")
)

type Job struct {
	VideoID      string
	UserID       string
	UserEmail    string
	OriginalName string
	ObjectKey    string
}

func (j Job) Validate() error {
	if j.VideoID == "" || j.UserID == "" || j.ObjectKey == "" {
		return ErrInvalidJob
	}
	return nil
}

func (j Job) ZipKey() string {
	return "zips/" + j.UserID + "/" + j.VideoID + ".zip"
}

func (j Job) LocalVideoName() string {
	return "input" + path.Ext(j.ObjectKey)
}

type Result struct {
	ZipKey     string
	FrameCount int
}
