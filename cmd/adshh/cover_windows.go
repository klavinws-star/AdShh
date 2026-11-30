package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

//go:embed cover_bridge.ps1
var coverScript string

//go:embed cover_raw.ps1
var coverRawScript string
var coverRawState, coverImagingState, coverDirectState atomic.Value
var coverBackend atomic.Value
var coverAttempts atomic.Uint64

func coverStageStatus(v *atomic.Value) string {
	if s := v.Load(); s != nil {
		return s.(string)
	}
	return "not-attempted"
}

func coverBackendStatus() string {
	if v := coverBackend.Load(); v != nil {
		return v.(string)
	}
	return "idle"
}

type boundedCoverOutput struct{ buf bytes.Buffer }

func (b *boundedCoverOutput) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > 2<<20 {
		return 0, errors.New("cover output limit")
	}
	return b.buf.Write(p)
}
func runCoverProcess(ctx context.Context, path string, args ...string) coverReply {
	c, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, path, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	var out boundedCoverOutput
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		if c.Err() != nil {
			return coverReply{ArtState: "worker-timeout"}
		}
		return coverReply{ArtState: "worker-error"}
	}
	var r coverReply
	if err := json.Unmarshal(out.buf.Bytes(), &r); err != nil {
		return coverReply{ArtState: "worker-output-error"}
	}
	return validateCoverReply(r)
}
func artworkWorker(ctx context.Context, hwnd uintptr) {
	nativePath := ""
	if len(nativeCoverBinary) > 0 {
		if dir, err := os.MkdirTemp("", "AdShh-cover-"); err == nil {
			defer os.RemoveAll(dir)
			path := filepath.Join(dir, "AdShhCover.exe")
			if os.WriteFile(path, nativeCoverBinary, 0700) == nil {
				nativePath = path
			}
		}
	}
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()
	var last mediaSnapshot
	var retry time.Time
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		vis, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd)
		if vis == 0 {
			continue
		}
		m := currentMedia()
		now := time.Now()
		if !m.freshAt(now) || m.Title == "" || m.Art != "" {
			continue
		}
		if !sameCoverTrack(last, m) {
			retry = time.Time{}
			failures = 0
			last = m
		}
		if now.Before(retry) {
			continue
		}
		coverAttempts.Add(1)
		r := coverReply{ArtState: "worker-error"}
		if exe, err := os.Executable(); err == nil {
			coverBackend.Store("direct-winrt")
			r = runCoverProcess(ctx, exe, "--cover-worker")
			coverDirectState.Store(r.ArtState + " / " + r.Detail)
		}
		if nativePath != "" && shouldTryCoverFallback(m, r) {
			coverBackend.Store("native-winrt")
			r = preferCoverReply(m, r, runCoverProcess(ctx, nativePath))
		}
		coverRawState.Store("not-attempted")
		coverImagingState.Store("not-attempted")
		if shouldTryCoverFallback(m, r) && ctx.Err() == nil {
			if path := powershellPath(); path != "" {
				coverBackend.Store("winrt-raw")
				raw := runCoverProcess(ctx, path, "-NoProfile", "-NonInteractive", "-NoLogo", "-EncodedCommand", encodedPS(coverRawScript))
				coverRawState.Store(artworkStatus(mediaSnapshot{ArtState: raw.ArtState}))
				r = preferCoverReply(m, r, raw)
				if shouldTryCoverFallback(m, r) && ctx.Err() == nil && sameCoverTrack(currentMedia(), m) {
					coverBackend.Store("winrt-imaging")
					normalized := runCoverProcess(ctx, path, "-NoProfile", "-NonInteractive", "-NoLogo", "-EncodedCommand", encodedPS(coverScript))
					coverImagingState.Store(artworkStatus(mediaSnapshot{ArtState: normalized.ArtState}))
					r = preferCoverReply(m, r, normalized)
				}
			}
		}
		if ctx.Err() != nil {
			return
		}
		// Failures without an identity may annotate only the exact requested track.
		if r.Source == "" && r.Art == "" {
			r.Source, r.Title, r.Artist, r.Album = m.Source, m.Title, m.Artist, m.Album
		}
		mediaMu.Lock()
		if sameCoverTrack(mediaCurrent, m) {
			if next, ok := applyValidatedCover(mediaCurrent, r, time.Now()); ok {
				mediaCurrent = next
			} else if mediaCurrent.fresh() {
				mediaCurrent.ArtState = "track-changed"
			}
		}
		mediaMu.Unlock()
		failures++
		delay := time.Duration(5*failures) * time.Second
		if delay > 30*time.Second {
			delay = 30 * time.Second
		}
		retry = time.Now().Add(delay)
	}
}
