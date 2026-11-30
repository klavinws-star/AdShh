package main

import (
	"adshh/internal/storage"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const browserOrigin = "chrome-extension://bkjjeakceligknaepnllflokglejcjgh/"
const nativeMaxMessage = 4096

type browserReport struct {
	Version int  `json:"version"`
	Enabled bool `json:"enabled"`
	Tabs    int  `json:"tabs"`
	Muted   int  `json:"muted"`
}
type browserStatus struct {
	browserReport
	At time.Time `json:"at"`
}

func browserStatusPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "AdShh", "browser-status.json")
}
func nativeRead(r io.Reader) (browserReport, error) {
	var n uint32
	if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
		return browserReport{}, err
	}
	if n == 0 || n > nativeMaxMessage {
		return browserReport{}, errors.New("invalid message size")
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return browserReport{}, err
	}
	var v browserReport
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return v, err
	}
	if len(raw) != 4 {
		return v, errors.New("invalid fields")
	}
	for _, k := range []string{"version", "enabled", "tabs", "muted"} {
		if val, ok := raw[k]; !ok || string(val) == "null" {
			return v, errors.New("missing field")
		}
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return v, err
	}
	if v.Version != 1 || v.Tabs < 0 || v.Tabs > 10000 || v.Muted < 0 || v.Muted > v.Tabs {
		return v, errors.New("invalid status")
	}
	return v, nil
}
func nativeReply(w io.Writer, ok bool) error {
	b, _ := json.Marshal(struct {
		OK bool `json:"ok"`
	}{ok})
	if err := binary.Write(w, binary.LittleEndian, uint32(len(b))); err != nil {
		return err
	}
	_, err := w.Write(b)
	return err
}
func saveBrowserReport(path string, v browserReport, now time.Time) error {
	if path == "" {
		return errors.New("no status path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.Marshal(browserStatus{v, now.UTC()})
	if err != nil {
		return err
	}
	return storage.ReplaceFile(path, b)
}
func runNativeStatus(r io.Reader, w io.Writer, path string, now func() time.Time) error {
	// A single bounded report per process; no commands, file names or track information.
	v, err := nativeRead(r)
	if err != nil {
		return err
	}
	err = saveBrowserReport(path, v, now())
	if e := nativeReply(w, err == nil); e != nil {
		return e
	}
	return err
}
func maybeBrowserNativeHost() bool {
	if len(os.Args) < 2 || os.Args[1] != browserOrigin {
		return false
	}
	_ = runNativeStatus(os.Stdin, os.Stdout, browserStatusPath(), time.Now)
	return true
}
func browserSummaryAt(path string, now time.Time) string {
	if path == "" {
		return "not connected"
	}
	f, err := os.Open(path)
	if err != nil {
		return "not connected"
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, nativeMaxMessage+1))
	if err != nil || len(b) > nativeMaxMessage {
		return "not connected"
	}
	var s browserStatus
	if json.Unmarshal(b, &s) != nil || s.Version != 1 || s.Tabs < 0 || s.Tabs > 10000 || s.Muted < 0 || s.Muted > s.Tabs {
		return "not connected"
	}
	age := now.Sub(s.At)
	if age < 0 || age > 90*time.Second {
		return "not connected (no recent report)"
	}
	return fmt.Sprintf("last browser report: enabled=%t; Spotify tabs=%d; owned mutes=%d", s.Enabled, s.Tabs, s.Muted)
}
func browserSummary() string { return browserSummaryAt(browserStatusPath(), time.Now()) }
