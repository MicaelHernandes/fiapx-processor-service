package archive

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveWritesAllFiles(t *testing.T) {
	dir := t.TempDir()
	var files []string
	for _, name := range []string{"frame_0001.png", "frame_0002.png"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}
	destination := filepath.Join(dir, "out.zip")

	if err := (ZipArchiver{}).Archive(files, destination); err != nil {
		t.Fatal(err)
	}

	reader, err := zip.OpenReader(destination)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Close() }()
	if len(reader.File) != 2 || reader.File[0].Name != "frame_0001.png" {
		t.Errorf("zip entries = %v", reader.File)
	}
}

func TestArchiveFailsForMissingFile(t *testing.T) {
	dir := t.TempDir()
	if err := (ZipArchiver{}).Archive([]string{filepath.Join(dir, "missing.png")}, filepath.Join(dir, "out.zip")); err == nil {
		t.Error("expected error")
	}
}

func TestArchiveFailsForInvalidDestination(t *testing.T) {
	if err := (ZipArchiver{}).Archive(nil, filepath.Join(t.TempDir(), "no", "dir.zip")); err == nil {
		t.Error("expected error")
	}
}
