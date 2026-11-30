package storage

import (
	"os"
	"path/filepath"
)

func ReplaceFile(p string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(p), "settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = f.Write(b); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), p)
}
