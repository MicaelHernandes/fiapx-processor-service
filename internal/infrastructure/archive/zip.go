package archive

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
)

type ZipArchiver struct{}

func (ZipArchiver) Archive(files []string, destination string) (err error) {
	out, err := os.Create(destination)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
	}()

	writer := zip.NewWriter(out)
	for _, file := range files {
		if err := addFile(writer, file); err != nil {
			return err
		}
	}
	return writer.Close()
}

func addFile(writer *zip.Writer, path string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	entry, err := writer.Create(filepath.Base(path))
	if err != nil {
		return err
	}
	_, err = io.Copy(entry, in)
	return err
}
