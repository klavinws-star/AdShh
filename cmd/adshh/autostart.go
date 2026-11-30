package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// sameAutoStartCommand compares the current portable executable with the
// Windows Run entry that will start it hidden in the notification area.
func sameAutoStartCommand(registryValue, exePath string) bool {
	want := `"` + exePath + `" --background`
	return strings.EqualFold(strings.TrimSpace(registryValue), want)
}

// Copy only the user's currently launched binary. A fixed per-user path keeps
// startup working when the downloaded package is moved or deleted.
func ensureStartupCopy(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	si, err := in.Stat()
	if err != nil {
		return err
	}
	if !si.Mode().IsRegular() {
		return fmt.Errorf("startup source is not a regular file")
	}
	if st, err := os.Stat(dst); err == nil {
		if os.SameFile(si, st) {
			return nil
		}
		if st.Size() == si.Size() {
			old, e := os.Open(dst)
			if e == nil {
				h1, h2 := sha256.New(), sha256.New()
				_, e1 := io.Copy(h1, in)
				_, e2 := io.Copy(h2, old)
				old.Close()
				if e1 == nil && e2 == nil && string(h1.Sum(nil)) == string(h2.Sum(nil)) {
					return nil
				}
				if _, e := in.Seek(0, io.SeekStart); e != nil {
					return e
				}
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(dst), "adshh-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	if err = out.Sync(); err != nil {
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	return os.Rename(out.Name(), dst)
}

// Windows StartupApproved records can disable a registered Run entry.
func startupApprovalDisabled(data []byte) bool {
	return len(data) >= 4 && (data[0] == 3 || data[0] == 7) && data[1] == 0 && data[2] == 0 && data[3] == 0
}
