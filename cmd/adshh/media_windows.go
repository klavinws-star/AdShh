package main

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	utf16pkg "unicode/utf16"
	"unsafe"
)

//go:embed media_bridge.ps1
var mediaScript string
var mediaMu sync.Mutex
var mediaCurrent mediaSnapshot
var mediaCommands = make(chan mediaRequest, 4)
var bridgeState atomic.Value // only fixed diagnostic codes, never track names
var bridgeTimeouts, bridgeErrors, bridgeDropped atomic.Uint64

func bridgeStatus() string {
	if s := bridgeState.Load(); s != nil {
		return s.(string)
	}
	return "not-started"
}

func currentMedia() mediaSnapshot { mediaMu.Lock(); defer mediaMu.Unlock(); return mediaCurrent }
func publishBridgeMedia(incoming mediaSnapshot) {
	mediaMu.Lock()
	old := mediaCurrent
	m := mergeBridgeSnapshot(old, incoming, time.Now())
	mediaCurrent = m
	mediaMu.Unlock()
	if mediaDetectionChanged(old, m, time.Now()) {
		wakeAudio()
	}
}
func publishMedia(m mediaSnapshot) {
	mediaMu.Lock()
	old := mediaCurrent
	mediaCurrent = m
	mediaMu.Unlock()
	if mediaDetectionChanged(old, m, time.Now()) {
		wakeAudio()
	}
	// The visible UI samples a presentation key on its own timer.
}
func requestMedia(action string, fraction float64) {
	m := currentMedia()
	if !m.can(action) {
		return
	}
	select {
	case mediaCommands <- newMediaRequest(m, action, fraction, time.Now()):
	default:
		bridgeDropped.Add(1)
	}
}
func encodedPS(s string) string {
	u := utf16pkg.Encode([]rune(s))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	return base64.StdEncoding.EncodeToString(b)
}
func powershellPath() string {
	var b [32768]uint16
	n, _, _ := kernel32.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if n == 0 || n >= uintptr(len(b)) {
		return ""
	}
	return filepath.Join(syscall.UTF16ToString(b[:n]), "WindowsPowerShell", "v1.0", "powershell.exe")
}
func bridgeNeeded(visible bool) bool {
	app.mu.Lock()
	defer app.mu.Unlock()
	return mediaNeededForWork(visible, app.cfg.Enabled, app.spotifyFound, len(mediaCommands))
}
func mediaWorker(ctx context.Context, hwnd uintptr) {
	for app.running.Load() && ctx.Err() == nil {
		visible, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd)
		if !bridgeNeeded(visible != 0) {
			bridgeState.Store("idle")
			time.Sleep(300 * time.Millisecond)
			continue
		}
		runMediaBridge(ctx, hwnd)
		publishMedia(mediaSnapshot{})
		for len(mediaCommands) > 0 {
			<-mediaCommands
		}
		time.Sleep(1500 * time.Millisecond)
	}
}
func runMediaBridge(parent context.Context, hwnd uintptr) {
	path := powershellPath()
	if path == "" {
		bridgeState.Store("powershell-not-found")
		return
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-NoProfile", "-NonInteractive", "-NoLogo", "-EncodedCommand", encodedPS(mediaScript))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Stderr = io.Discard
	in, e := cmd.StdinPipe()
	if e != nil {
		bridgeState.Store("stdin-error")
		return
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		bridgeState.Store("stdout-error")
		return
	}
	if cmd.Start() != nil {
		bridgeState.Store("start-error")
		return
	}
	bridgeState.Store("starting")
	defer func() { in.Close(); cancel(); cmd.Wait() }()
	replies := make(chan mediaSnapshot, 1)
	done := make(chan struct{})
	go func() {
		defer close(replies)
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 4096), 2<<20)
		for sc.Scan() {
			var m mediaSnapshot
			if json.Unmarshal(sc.Bytes(), &m) != nil {
				bridgeErrors.Add(1)
				continue
			}
			select {
			case replies <- m:
			case <-done:
				return
			}
		}
	}()
	defer close(done)
	idle := time.Now()
	for app.running.Load() && ctx.Err() == nil {
		vis, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd)
		if !bridgeNeeded(vis != 0) {
			publishMedia(mediaSnapshot{})
			if time.Since(idle) > 2*time.Second {
				return
			}
			time.Sleep(200 * time.Millisecond)
			continue
		}
		idle = time.Now()
		q := pollMediaRequest()
		select {
		case q = <-mediaCommands:
			if !mediaCommandFresh(q.Action, q.Issued, time.Now()) {
				q = pollMediaRequest()
			}
		default:
		}
		q.IncludeArt = false
		queryStart := time.Now()
		b, _ := json.Marshal(q)
		b = append(b, '\n')
		if _, e = in.Write(b); e != nil {
			bridgeState.Store("write-error")
			return
		}
		select {
		case m, ok := <-replies:
			if !ok {
				bridgeState.Store("process-ended")
				return
			}
			if m.BridgeError {
				bridgeState.Store("query-error")
				bridgeErrors.Add(1)
			} else if spotifySource(m.Source) {
				bridgeState.Store("ready")
			} else {
				bridgeState.Store("no-session")
			}
			publishBridgeMedia(m)
		case <-ctx.Done():
			return
		case <-time.After(7 * time.Second):
			bridgeState.Store("timeout")
			bridgeTimeouts.Add(1)
			return
		}
		time.Sleep(bridgePollDelay(getEnabled(), time.Since(queryStart)))
	}
}
