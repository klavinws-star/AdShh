package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed save_track.ps1
var saveTrackScript string
var saveState struct {
	sync.Mutex
	track     mediaSnapshot
	result    string
	running   bool
	completed time.Time
}

func saveTrackState(m mediaSnapshot) string {
	saveState.Lock()
	defer saveState.Unlock()
	if !saveResultVisible(m, saveState.track, saveState.result, saveState.completed, time.Now()) {
		return ""
	}
	switch saveState.result {
	case "pending":
		return "Добавляем трек…"
	case "saved":
		return "В любимых треках"
	case "unconfirmed":
		return "Проверьте в Spotify"
	case "unavailable", "focus-failed":
		return "Откройте окно Spotify"
	case "manual":
		return "Не удалось добавить"
	case "not-saved":
		return "Лайк не подтверждён"
	case "cancelled":
		return ""
	case "track-changed":
		return "Трек изменился"
	case "error":
		return "Не удалось добавить"
	}
	return ""
}
func saveTrackDiagnostic() string {
	saveState.Lock()
	defer saveState.Unlock()
	return saveState.result
}
func requestSaveTrack() {
	m := currentMedia()
	app.mu.Lock()
	ad := app.muted || app.lastMode == "ad"
	app.mu.Unlock()
	if ad {
		return
	}
	if !canSaveTrack(m, time.Now()) {
		return
	}
	saveState.Lock()
	if saveState.running {
		saveState.Unlock()
		return
	}
	saveState.track = m
	saveState.track.Art = ""
	saveState.result = "pending"
	saveState.completed = time.Time{}
	saveState.running = true
	saveState.Unlock()
	repaint()
	go func() {
		result := func() string {
			var cleanup func()
			defer func() {
				if cleanup != nil {
					cleanup()
				}
			}()
			return saveTrackFlow(func() bool { return stillLikeTrack(m) }, func() string { return runLikeUIA(m, false) }, func() string { var status string; status, cleanup = prepareLikeWindow(m); return status })
		}()
		saveState.Lock()
		saveState.result = result
		saveState.completed = time.Now()
		saveState.running = false
		saveState.Unlock()
		repaint()
	}()
}

// A failed script execution could have invoked a button. It is not safe to toggle again.
func runLikeUIA(m mediaSnapshot, readOnly bool) string {
	return runLikeUIAMode(m, readOnly, false)
}
func runLikeUIAMode(m mediaSnapshot, readOnly, contextMenu bool) string {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	path := powershellPath()
	if path == "" {
		return "fallback"
	}
	q, _ := json.Marshal(struct {
		Title, Artist         string
		ReadOnly, ContextMenu bool
	}{m.Title, m.Artist, readOnly, contextMenu})
	cmd := exec.CommandContext(ctx, path, "-NoProfile", "-NonInteractive", "-NoLogo", "-EncodedCommand", encodedPS(saveTrackScript))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Stdin = strings.NewReader(string(q) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		return "fallback"
	}
	if err := cmd.Wait(); err != nil {
		return "unconfirmed"
	}
	switch v := strings.TrimSpace(out.String()); v {
	case "fallback", "saved", "not-saved", "track-changed", "unconfirmed":
		return v
	}
	return "unconfirmed"
}
func stillLikeTrack(m mediaSnapshot) bool {
	app.mu.Lock()
	ad := app.muted || app.lastMode == "ad"
	app.mu.Unlock()
	return likeTargetCurrent(m, currentMedia(), time.Now(), ad)
}

var likeFind struct {
	pids    map[uint32]bool
	track   mediaSnapshot
	matches []uintptr
}

func likeTitle(hwnd uintptr) string {
	n, _, _ := pGetWindowTextLength.Call(hwnd)
	if n == 0 || n > 2000 {
		return ""
	}
	b := make([]uint16, n+1)
	pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func likePID(hwnd uintptr) uint32 {
	var pid uint32
	pGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

var likeWindowCallback = syscall.NewCallback(func(hwnd, unused uintptr) uintptr {
	visible, _, _ := pIsWindowVisible.Call(hwnd)
	if visible != 0 && likeFind.pids[likePID(hwnd)] && likeWindowTitle(likeTitle(hwnd), likeFind.track) {
		likeFind.matches = append(likeFind.matches, hwnd)
	}
	return 1
})

func lastLikeInput() (uint32, bool) {
	info := struct{ Size, Time uint32 }{Size: 8}
	ok, _, _ := user32.NewProc("GetLastInputInfo").Call(uintptr(unsafe.Pointer(&info)))
	return info.Time, ok != 0
}

// Restore a minimized Spotify window without taking focus; UIA may briefly
// activate it. Restore the original state only when no new user input occurred.
func prepareLikeWindow(m mediaSnapshot) (string, func()) {
	if !stillLikeTrack(m) {
		return "track-changed", nil
	}
	likeFind.pids = spotifyPIDs()
	likeFind.track = m
	likeFind.matches = nil
	pEnumWindows.Call(likeWindowCallback, 0)
	if len(likeFind.matches) != 1 {
		return "unavailable", nil
	}
	hwnd := likeFind.matches[0]
	pid := likePID(hwnd)
	fg := user32.NewProc("GetForegroundWindow")
	previous, _, _ := fg.Call()
	previousPID := likePID(previous)
	stamp, stampOK := lastLikeInput()
	iconic := user32.NewProc("IsIconic")
	show := user32.NewProc("ShowWindowAsync")
	wasMin, _, _ := iconic.Call(hwnd)
	var cleanup func()
	if wasMin != 0 {
		cleanup = func() {
			if likePID(hwnd) != pid {
				return
			}
			now, ok := lastLikeInput()
			if !stampOK || !ok || now != stamp {
				return
			}
			h, _, _ := fg.Call()
			show.Call(hwnd, 7)
			if h == hwnd && previous != 0 && previous != hwnd && previousPID != 0 && likePID(previous) == previousPID {
				visible, _, _ := pIsWindowVisible.Call(previous)
				if visible != 0 {
					user32.NewProc("SetForegroundWindow").Call(previous)
				}
			}
		}
		show.Call(hwnd, 4)
		for i := 0; i < 20; i++ {
			v, _, _ := iconic.Call(hwnd)
			if v == 0 {
				break
			}
			time.Sleep(25 * time.Millisecond)
		}
		h, _, _ := fg.Call()
		if h != hwnd {
			user32.NewProc("SetWindowPos").Call(hwnd, 1, 0, 0, 0, 0, 0x13)
		}
	}
	time.Sleep(300 * time.Millisecond)
	if !stillLikeTrack(m) || likePID(hwnd) != pid || !spotifyPIDs()[pid] || !likeWindowTitle(likeTitle(hwnd), m) {
		return "track-changed", cleanup
	}
	if v, _, _ := iconic.Call(hwnd); v != 0 {
		return "unavailable", cleanup
	}
	return "ready", cleanup
}

func (p *gfx) drawLike(m mediaSnapshot) {
	r := likeRegion
	color := cDim
	if canSaveTrack(m, time.Now()) {
		color = cWhite
	}
	state := saveTrackState(m)
	if state == "В любимых треках" {
		color = cGreen
	}
	if hoverAction == "like" || pointer.action == "like" {
		p.round(r.x, r.y, r.w, r.h, 11, cAuto)
	}
	name, tone := "plus-circle", "normal"
	if color == cDim {
		tone = "disabled"
	}
	if state == "В любимых треках" {
		name, tone = "check-circle", "accent"
	}
	p.vectorSymbol(name, r.x+r.w/2-12, r.y+r.h/2-12, 24, tone)
}
