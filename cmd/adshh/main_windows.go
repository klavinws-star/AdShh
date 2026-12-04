package main

import (
	"adshh/internal/audio"
	recoverycore "adshh/internal/recovery"
	"adshh/internal/storage"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	WM_DESTROY           = 0x0002
	WM_PAINT             = 0x000F
	WM_CLOSE             = 0x0010
	WM_COMMAND           = 0x0111
	WM_LBUTTONUP         = 0x0202
	WM_RBUTTONUP         = 0x0205
	WM_LBUTTONDBLCLK     = 0x0203
	WM_APP               = 0x8000
	WM_USER_UPDATE       = WM_APP + 11
	WM_USER_TRAY         = WM_APP + 12
	WM_USER_SHOW         = WM_APP + 13
	WM_RELEASE_AVAILABLE = WM_APP + 14
	WM_TIMER             = 0x0113
	WM_POWERBROADCAST    = 0x0218
	SW_HIDE              = 0
	SW_SHOW              = 5
	SW_SHOWNORMAL        = 1
	NIM_ADD              = 0
	NIM_MODIFY           = 1
	NIM_DELETE           = 2
	NIF_MESSAGE          = 1
	NIF_ICON             = 2
	NIF_TIP              = 4
	MF_STRING            = 0
	MF_SEPARATOR         = 0x800
	MF_CHECKED           = 8
	MF_GRAYED            = 1
	TPM_RIGHTBUTTON      = 2
	TPM_BOTTOMALIGN      = 0x20
	DT_SINGLELINE        = 0x20
	DT_VCENTER           = 4
	DT_LEFT              = 0
	DT_RIGHT             = 2
	WS_OVERLAPPED        = 0
	WS_CAPTION           = 0xC00000
	WS_SYSMENU           = 0x80000
	WS_MINIMIZEBOX       = 0x20000
	WS_VISIBLE           = 0x10000000
	COLOR_BACKGROUND     = 0x000C0F11
)

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	LPrivate       uint32
}
type wndClassEx struct {
	Size                               uint32
	Style                              uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}
type paintStruct struct {
	Hdc                uintptr
	Erase              int32
	Paint              rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type notifyIcon struct {
	Size             uint32
	Hwnd             uintptr
	ID               uint32
	Flags            uint32
	Callback         uint32
	Icon             uintptr
	Tip              [128]uint16
	State, StateMask uint32
	Info             [256]uint16
	Timeout          uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	Guid             guid
	BalloonIcon      uintptr
}

type appState struct {
	trace           traceHistory
	mu              sync.Mutex
	cfg             options
	running         atomic.Bool
	status          string
	musicSeen       bool
	spotifyFound    bool
	muted           bool
	settingsError   bool
	settingsSource  string
	lastMode        string
	windowSignal    string
	mediaSignal     string
	activeSessions  int
	heldSessions    int
	sessionCount    int
	maxScanMS       uint64
	muteFailures    uint64
	restoreFailures uint64
	recoveryEntries int
	recoveryError   bool
	lastMuteMS      int64
	maxMuteMS       int64
	recoveryStatus  string
	hwnd            uintptr
	icon            uintptr
	trayIcon        uintptr
}

var app = &appState{cfg: options{Enabled: true}, status: "Ожидание Spotify"}
var taskbarMsg uint32
var saveMu sync.Mutex
var saveWake = make(chan struct{}, 1)
var saveStop = make(chan struct{})
var saveDone = make(chan struct{})
var saveStopOnce sync.Once
var rescan atomic.Bool
var recoveryRequested atomic.Bool
var startupError string // UI thread only
var trayReady bool      // UI thread only
var audioWorkerDone = make(chan struct{})
var className = utf16("AdShhNativeWindow")

func cfgPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "AdShh", "settings.json")
}
func loadConfig() {
	c, source := readSettings(cfgPath())
	app.cfg = migrateDetectionMode(c)
	app.settingsSource = source
	if c.Language == "ru" || c.Language == "en" {
		language.Store(c.Language)
	}
}

// Request persistence without blocking the title hook or audio worker.
func saveConfig() {
	select {
	case saveWake <- struct{}{}:
	default:
	}
}
func settingsWorker() {
	defer close(saveDone)
	storage.RunSaveWorker(saveWake, saveStop, 250*time.Millisecond, persistConfig)
}

// End-session and orderly exit share a single final flush.
func stopSettingsWorker(timeout time.Duration) {
	saveStopOnce.Do(func() { close(saveStop) })
	select {
	case <-saveDone:
	case <-time.After(timeout):
	}
}
func persistConfig() {
	saveMu.Lock()
	defer saveMu.Unlock()
	app.mu.Lock()
	c := app.cfg
	app.mu.Unlock()
	err := writeSettings(cfgPath(), c)
	app.mu.Lock()
	app.settingsError = err != nil
	app.mu.Unlock()
}
func setStatus(s string, found, muted bool) {
	app.mu.Lock()
	changed := app.status != s || app.spotifyFound != found || app.muted != muted
	app.status = s
	app.spotifyFound = found
	app.muted = muted
	hwnd := app.hwnd
	app.mu.Unlock()
	if changed && hwnd != 0 {
		user32.NewProc("PostMessageW").Call(hwnd, WM_USER_UPDATE, 0, 0)
	}
}
func getEnabled() bool { app.mu.Lock(); defer app.mu.Unlock(); return app.cfg.Enabled }
func toggleEnabled() {
	app.mu.Lock()
	app.cfg.Enabled = !app.cfg.Enabled
	app.mu.Unlock()
	wakeAudio()
	saveConfig()
	repaint()
}
func repaint() {
	if app.hwnd != 0 {
		user32.NewProc("InvalidateRect").Call(app.hwnd, 0, 0, 1)
	}
}

// Native title notifications wake the audio thread, but never call COM from the UI thread.
var audioWake = make(chan struct{}, 1)
var hookPIDs atomic.Value // immutable map[uint32]bool
func wakeAudio() {
	select {
	case audioWake <- struct{}{}:
	default:
	}
}

var titleEventCallback = syscall.NewCallback(func(hook, event, hwnd, objectID, childID, threadID, eventTime uintptr) uintptr {
	if hwnd == 0 || int32(objectID) != 0 || int32(childID) != 0 {
		return 0
	}
	var pid uint32
	pGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pids, ok := hookPIDs.Load().(map[uint32]bool); ok && pids[pid] {
		wakeAudio()
	}
	return 0
})

func monitorAudio() {
	defer close(audioWorkerDone)
	startCOMThread(func() {
		var gate muteGate
		var pids map[uint32]bool
		var sessions []audioSession
		var nextProcess, nextSession, nextVolume time.Time
		var quiet quietMeter
		var lastCheckpoint time.Time
		var lastKind string
		var adActive bool
		var adObservedAt time.Time
		var journalPath string
		if p := cfgPath(); p != "" {
			journalPath = filepath.Join(filepath.Dir(p), "mute-recovery.json")
		}
		journal, journalErr := recoverycore.ReadJournal(journalPath)
		app.mu.Lock()
		app.recoveryEntries = len(journal.Entries)
		app.recoveryError = journalErr != nil
		app.mu.Unlock()
		var nextJournalRetry time.Time
		var recovery recoverycore.Retry
		flushJournal := func() {
			if !journal.Dirty() || time.Now().Before(nextJournalRetry) {
				return
			}
			err := journal.Flush(journalPath)
			if err != nil {
				nextJournalRetry = time.Now().Add(time.Second)
			}
			app.mu.Lock()
			app.recoveryEntries = len(journal.Entries)
			app.recoveryError = err != nil
			app.mu.Unlock()
		}
		// Keep an independent COM reference for every session we actually change.
		// Refreshing enumeration or switching output devices must not lose ownership.
		held := map[string]audioSession{}
		finishQuiet := func() {
			quiet.observe(time.Now(), false)
			saveConfig()
		}
		restore := func(force bool) {
			for k, s := range held {
				restored := audio.RestoreOwnedMute(s.getMute, s.setMute)
				if !restored { // Retry via a fresh interface, if the endpoint was re-enumerated.
					for _, current := range sessions {
						if current.key == k && current.pid == s.pid && audio.RestoreOwnedMute(current.getMute, current.setMute) {
							restored = true
							break
						}
					}
				}
				if !restored {
					app.mu.Lock()
					app.restoreFailures++
					app.mu.Unlock()
				}
				if restored {
					journal.Forget(s.key, s.pid)
				}
				if restored || force || !pids[s.pid] {
					s.close()
					delete(held, k)
				}
			}
		}
		var enumerator audio.EnumeratorCache
		defer enumerator.Reset(release)
		refreshSessions := func() {
			fresh := listSpotifySessions(pids, &enumerator)
			for _, s := range sessions {
				s.close()
			}
			sessions = fresh
			for _, s := range sessions {
				if _, owned := held[s.key]; !owned && journal.Matches(s.key, s.pid) {
					muted, known := s.getMute()
					journal.ObserveUnmuted(s.key, s.pid, muted, known, false)
				}
			}
			delay := sessionInterval
			if len(pids) == 0 {
				delay = processInterval
			} else if !getEnabled() {
				delay = 250 * time.Millisecond
			}
			nextSession = time.Now().Add(delay)
		}
		defer func() {
			if r := recover(); r != nil {
				setStatus("Ошибка аудио: перезапустите AdShh", true, false)
			}
			restore(true)
			nextJournalRetry = time.Time{}
			flushJournal()
			finishQuiet()
			for _, s := range sessions {
				s.close()
			}
		}()
		timer := time.NewTimer(time.Hour)
		if !timer.Stop() {
			<-timer.C
		}
		defer timer.Stop()
		for app.running.Load() {
			now := time.Now()
			if rescan.Swap(false) {
				enumerator.Reset(release)
				nextProcess, nextSession = time.Time{}, time.Time{}
				gate = muteGate{}
				lastKind = ""
			}
			if !now.Before(nextProcess) {
				freshPIDs, complete := scanSpotifyPIDs()
				if !complete {
					freshPIDs = pids
				} else {
					journal.PruneGone(freshPIDs, true)
				}
				if !samePIDs(pids, freshPIDs) {
					nextSession = time.Time{}
					if !overlapPIDs(pids, freshPIDs) {
						restore(false)
						finishQuiet()
						adActive = false
						gate = muteGate{}
						lastKind = ""
						app.mu.Lock()
						app.musicSeen = false
						app.mu.Unlock()
					}
				}
				pids = freshPIDs
				hookPIDs.Store(pids)
				nextProcess = now.Add(processInterval)
			}
			// Read detection before periodic COM enumeration so an existing session
			// can be muted before a slow endpoint scan.
			refreshDue := !now.Before(nextSession)
			title := spotifyTitle(pids)
			app.mu.Lock()
			if len(pids) == 0 {
				app.musicSeen = false
			}
			seen := app.musicSeen
			compatibility := app.cfg.Compatibility
			app.mu.Unlock()
			m := currentMedia()
			observedAt := time.Now()
			windowSignal := classifyWithMode(title, seen, compatibility)
			mediaKind := mediaSignal(m, observedAt)
			title, kind := detectionSignal(title, seen, compatibility, m, observedAt)
			if len(pids) == 0 {
				kind = "unknown"
			}
			cached, cachedActive := false, false
			for _, s := range sessions {
				if pids[s.pid] {
					cached = true
					cachedActive = cachedActive || s.active
				}
			}
			enabled := getEnabled()
			if enabled {
				recoveryRequested.Store(false)
				recovery = recoverycore.Retry{}
			}
			beforeScan, afterScan := audio.ScanPlan(kind, explicitAd(title), cached, cachedActive, refreshDue, lastKind != "ad", enabled, len(held) > 0)
			if beforeScan {
				refreshSessions()
			}
			refreshDue = afterScan

			if kind == "ad" && lastKind != "ad" {
				adObservedAt = observedAt
			}
			if kind == "music" {
				adObservedAt = time.Time{}
			}
			lastKind = kind
			activeCount := 0
			for _, s := range sessions {
				if pids[s.pid] && s.active {
					activeCount++
				}
			}
			active := activeCount > 0
			gate.classic = compatibility
			wantMute := gate.update(time.Now(), title, kind, enabled, len(pids) > 0, active)
			muteFailed := false
			activeOwned := false
			var firstConfirmed time.Time
			activeKnown, activeMuted := 0, 0
			if wantMute {
				muteSessions := func() {
					for _, s := range sessions {
						// Query current state at the instant of muting, not at cache refresh.
						if !pids[s.pid] {
							continue
						}
						_, exists := held[s.key]
						changed, confirmed := audio.MuteAndConfirm(s.getMute, s.setMute)
						if confirmed && s.active {
							activeKnown++
							activeMuted++
						}
						if changed && !exists {
							comCall(s.vol, 1)
							held[s.key] = s
							journal.Record(s.key, s.pid)
							exists = true
						}
						if !confirmed {
							app.mu.Lock()
							app.muteFailures++
							app.mu.Unlock()
							muteFailed = true
						} else if exists && s.active {
							activeOwned = true
							if firstConfirmed.IsZero() {
								firstConfirmed = time.Now()
							}
						}
					}
				}
				muteSessions()
				flushJournal() // Persist ownership before potentially slow endpoint scans.
				if refreshDue {
					refreshSessions()
					activeOwned = false
					activeKnown, activeMuted = 0, 0
					muteSessions()
					flushJournal()
					activeCount = 0
					for _, s := range sessions {
						if pids[s.pid] && s.active {
							activeCount++
						}
					}
				}
				if !adActive && activeOwned && !muteFailed {
					adActive = true
					app.mu.Lock()
					if app.cfg.Count < ^uint64(0) {
						app.cfg.Count++
					}
					recordDailyBlock(&app.cfg, time.Now())
					if !adObservedAt.IsZero() {
						ms := firstConfirmed.Sub(adObservedAt).Milliseconds()
						app.lastMuteMS = ms
						if ms > app.maxMuteMS {
							app.maxMuteMS = ms
						}
					}
					cue := !app.cfg.AdCueOff
					app.mu.Unlock()
					if cue {
						queueAdCue()
					}
					saveConfig()
				}
			} else {
				audio.RestoreBeforeScan(refreshDue, func() { restore(false) }, refreshSessions, func() bool { return len(held) > 0 })
				if refreshDue {
					activeCount = 0
					for _, s := range sessions {
						if pids[s.pid] && s.active {
							activeCount++
						}
					}
				}
				flushJournal()
				if recoveryRequested.Swap(false) && !enabled {
					recovery.Start(time.Now())
				}
				if !enabled && recovery.Due(time.Now()) && len(journal.Entries) > 0 {
					refreshSessions()
					recovered := 0
					for _, s := range sessions {
						if !getEnabled() && journal.Matches(s.key, s.pid) && audio.RestoreOwnedMute(s.getMute, s.setMute) {
							journal.Forget(s.key, s.pid)
							recovered++
						}
					}
					recovery.Attempted(time.Now(), recovered)
					flushJournal()
				}
				if recovery.Done(time.Now(), getEnabled(), len(journal.Entries)) {
					app.mu.Lock()
					app.recoveryStatus = fmt.Sprintf("restored: %d; remaining records: %d", recovery.Restored(), len(journal.Entries))
					app.mu.Unlock()
					recovery = recoverycore.Retry{}
				}
				if adActive {
					finishQuiet()
					adActive = false
				}
			}
			if !wantMute {
				for _, s := range sessions {
					if pids[s.pid] && s.active {
						if value, ok := s.getMute(); ok {
							activeKnown++
							if value {
								activeMuted++
							}
						}
					}
				}
			}
			externallyMuted := externalMute(activeCount, activeKnown, activeMuted, len(held))
			externalMuteFlag.Store(externallyMuted)
			// Measure only intervals where an active Spotify session is owned and
			// muting succeeded; stale references, sleep and failures cannot add hours.
			measuredAt := time.Now()
			elapsedQuiet := quiet.observe(measuredAt, wantMute && activeOwned && !muteFailed)
			app.mu.Lock()
			addQuietDuration(&app.cfg, elapsedQuiet)
			recordDailyQuiet(&app.cfg, measuredAt, elapsedQuiet)
			if elapsedQuiet > 0 && measuredAt.Sub(lastCheckpoint) >= 10*time.Second {
				lastCheckpoint = measuredAt
				saveConfig()
			}
			app.trace.add(time.Now(), traceState{Window: windowSignal, Media: mediaKind, Result: kind, Sessions: len(sessions), Active: activeCount, Held: len(held), Enabled: enabled, Compatibility: compatibility, WantMute: wantMute, MuteFailed: muteFailed})
			app.lastMode = kind
			app.windowSignal = windowSignal
			app.mediaSignal = mediaKind
			app.activeSessions = activeCount
			app.heldSessions = len(held)
			app.sessionCount = len(sessions)
			if elapsed := uint64(time.Since(now).Milliseconds()); elapsed > app.maxScanMS {
				app.maxScanMS = elapsed
			}
			if kind == "music" {
				app.musicSeen = true
			}
			app.mu.Unlock()
			switch {
			case len(held) > 0 && !wantMute:
				setStatus("Восстанавливаем звук", len(pids) > 0, true)
			case !enabled:
				setStatus("Защита выключена", len(pids) > 0, false)
			case len(pids) == 0:
				setStatus("Spotify не запущен", false, false)
			case wantMute && muteFailed:
				setStatus("Не удалось заглушить звук", true, false)
			case activeOwned && wantMute:
				setStatus("Реклама заглушена", true, true)
			case externallyMuted:
				setStatus(externalMuteStatus, true, false)
			case wantMute && len(sessions) == 0:
				setStatus("Нет аудиосессии Spotify", true, false)
			case wantMute:
				setStatus("Реклама обнаружена", true, false)
			case kind == "music":
				setStatus("Музыка играет", true, false)
			default:
				setStatus("Слушаем Spotify", true, false)
			}
			flushJournal()
			updateVolume(sessions, pids, !now.Before(nextVolume))
			if !now.Before(nextVolume) {
				nextVolume = now.Add(500 * time.Millisecond)
			}
			timer.Reset(nextPoll(len(pids) > 0, enabled, len(held) > 0 && !wantMute))
			select {
			case <-timer.C:
			case <-audioWake:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
			}
		}
	})
}

func makeIcon() uintptr {
	if len(iconData) == 0 {
		return 0
	}
	p := uintptr(unsafe.Pointer(&iconData[0]))
	// iconData is a DIB-formatted RT_ICON, supplied as a Go byte array.
	h, _, _ := user32.NewProc("CreateIconFromResourceEx").Call(p, uintptr(len(iconData)), 1, 0x00030000, 48, 48, 0)
	return h
}
func makeTrayIcon() uintptr {
	if len(trayIconData) == 0 {
		return 0
	}
	h, _, _ := user32.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&trayIconData[0])), uintptr(len(trayIconData)), 1, 0x00030000, 16, 16, 0)
	return h
}
func notify(cmd uintptr) bool {
	var d notifyIcon
	d.Size = uint32(unsafe.Sizeof(d))
	d.Hwnd = app.hwnd
	d.ID = 1
	d.Flags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	d.Callback = WM_USER_TRAY
	d.Icon = app.trayIcon
	if d.Icon == 0 {
		d.Icon = app.icon
	}
	app.mu.Lock()
	brand := "AdShh"
	if liteEdition {
		brand = "AdShh Lite"
	}
	label := brand + " · " + tr(app.status)
	app.mu.Unlock()
	copy(d.Tip[:], syscall.StringToUTF16(label))
	ok, _, _ := shell32.NewProc("Shell_NotifyIconW").Call(cmd, uintptr(unsafe.Pointer(&d)))
	if cmd == NIM_ADD || cmd == NIM_MODIFY {
		trayReady = ok != 0
	}
	if cmd == NIM_DELETE {
		trayReady = false
	}
	return ok != 0
}

func showDashboard() {
	if liteEdition {
		popupMenu()
		return
	}
	openFlyout(false)
}
func onCommand(id uint16) {
	oldModal := popupMenuActive
	popupMenuActive = true
	defer func() { popupMenuActive = oldModal }()
	switch id {
	case 101:
		showDashboard()
	case 102:
		toggleEnabled()
	case 103:
		startupError = ""
		if err := setAutoStart(!regAutoIsOn()); err != nil {
			startupError = err.Error()
			user32.NewProc("MessageBoxW").Call(app.hwnd, uintptr(unsafe.Pointer(utf16(err.Error()))), uintptr(unsafe.Pointer(utf16("AdShh"))), 0x10)
		}
		repaint()
	case 104:
		app.running.Store(false)
		wakeAudio()
		notify(NIM_DELETE)
		user32.NewProc("DestroyWindow").Call(app.hwnd)
	case 107:
		app.mu.Lock()
		if !app.cfg.Compatibility {
			app.mu.Unlock()
			answer, _, _ := user32.NewProc("MessageBoxW").Call(app.hwnd, uintptr(unsafe.Pointer(utf16(tr("Режим совместимости может ошибочно заглушить музыку. Включить?")))), uintptr(unsafe.Pointer(utf16("AdShh"))), 0x24)
			if answer != 6 {
				return
			}
			app.mu.Lock()
		}
		app.cfg.Compatibility = !app.cfg.Compatibility
		app.mu.Unlock()
		wakeAudio()
		saveConfig()
		repaint()
	case 110:
		app.mu.Lock()
		app.cfg.MascotOff = !app.cfg.MascotOff
		app.mu.Unlock()
		visible, _, _ := pIsWindowVisible.Call(app.hwnd)
		lastMascotFrame = observeMascot(visible != 0)
		panelFrameValid = false
		releaseMascotArt()
		saveConfig()
		repaint()
	case 109:
		app.mu.Lock()
		app.cfg.AdCueOff = !app.cfg.AdCueOff
		app.mu.Unlock()
		saveConfig()
		repaint()
	case 108:
		lang := "ru"
		if language.Load() == "ru" {
			lang = "en"
		}
		language.Store(lang)
		app.mu.Lock()
		app.cfg.Language = lang
		app.mu.Unlock()
		saveConfig()
		repaint()
		notify(NIM_MODIFY)
	case 113:
		checkReleaseFromMenu()
	case 114:
		app.mu.Lock()
		app.cfg.AutoUpdateCheck = !app.cfg.AutoUpdateCheck
		app.mu.Unlock()
		saveConfig()
		signalReleaseCheck()
	case 111:
		app.mu.Lock()
		c := app.cfg
		app.mu.Unlock()
		now := time.Now()
		message := fmt.Sprintf("%s: %d · %s\n%s: %d · %s\n%s: %d · %s\n\n%s: %d · %s\n\n%s", tr("Сегодня"), periodStats(c, now, 1).Blocks, timeLabel(periodStats(c, now, 1).Millis/1000), tr("Последние 7 дней"), periodStats(c, now, 7).Blocks, timeLabel(periodStats(c, now, 7).Millis/1000), tr("Последние 30 дней"), periodStats(c, now, 30).Blocks, timeLabel(periodStats(c, now, 30).Millis/1000), tr("За всё время"), c.Count, timeLabel(c.QuietSeconds), tr("История по дням начинается с Beta 31. Старые итоги сохранены."))
		user32.NewProc("MessageBoxW").Call(app.hwnd, uintptr(unsafe.Pointer(utf16(message))), uintptr(unsafe.Pointer(utf16(tr("Статистика")))), 0x40)
	case 112:
		answer, _, _ := user32.NewProc("MessageBoxW").Call(app.hwnd, uintptr(unsafe.Pointer(utf16(tr("Отключить защиту и восстановить звук в ранее заглушённых AdShh аудиосессиях?")))), uintptr(unsafe.Pointer(utf16(tr("Восстановление звука")))), 0x24)
		if answer == 6 {
			app.mu.Lock()
			app.cfg.Enabled = false
			app.mu.Unlock()
			recoveryRequested.Store(true)
			wakeAudio()
			saveConfig()
			repaint()
		}
	case 106:
		app.mu.Lock()
		kind := app.lastMode
		cnt := app.sessionCount
		windowSignal, mediaKind := app.windowSignal, app.mediaSignal
		activeCount, heldCount := app.activeSessions, app.heldSessions
		status := app.status
		compat := app.cfg.Compatibility
		mascotOn := !app.cfg.MascotOff
		settingsError := app.settingsError
		settingsSource := app.settingsSource
		maxScan, muteFailures, restoreFailures := app.maxScanMS, app.muteFailures, app.restoreFailures
		trace := app.trace.report()
		recoveryEntries, recoveryError, recoveryStatus, lastMuteMS, maxMuteMS := app.recoveryEntries, app.recoveryError, app.recoveryStatus, app.lastMuteMS, app.maxMuteMS
		app.mu.Unlock()
		msg := fmt.Sprintf("AdShh %s (%s)\n%s: %s\n%s: %s\n%s: %d\n%s: %t\n%s: %t\n\n%s", version, runtime.GOARCH, tr("Состояние"), tr(status), tr("Распознавание"), kind, tr("Аудиосессий"), cnt, tr("Режим совместимости"), compat, tr("Ошибка сохранения настроек"), settingsError, tr("Без названий треков. Ctrl+C копирует отчёт."))
		msg += fmt.Sprintf("\nWindow signal: %s\nMedia signal: %s\nActive audio sessions: %d\nMuted by AdShh: %d", windowSignal, mediaKind, activeCount, heldCount)
		msg += "\nStatistics: confirmed active mute intervals; count = ad blocks (legacy totals preserved)"
		msg += "\nSettings load: " + settingsSource
		msg += fmt.Sprintf("\nRecovery records: %d; error: %t; result: %s\nObserved signal to confirmed mute: last %d ms; max %d ms (not audio onset)", recoveryEntries, recoveryError, recoveryStatus, lastMuteMS, maxMuteMS)
		msg += "\nSave track: " + saveTrackDiagnostic()
		msg += fmt.Sprintf("\nMascot animation enabled: %t\nMascot render: %s", mascotOn, mascotRenderStatus)
		msg += "\nStartup registry: " + startupSummary()
		msg += "\nBrowser: " + browserSummary()
		if startupError != "" {
			msg += "\nStartup error: " + startupError
		}
		m := currentMedia()
		msg += fmt.Sprintf("\nMedia session: %t / %s\nArtwork: %s\nSeek supported: %t\nSeek result: %s", m.fresh(), m.Status, artworkStatus(m), m.can("seek"), m.SeekResult)
		msg += fmt.Sprintf("\nArtwork backend: %s\nArtwork attempts: %d", coverBackendStatus(), coverAttempts.Load())
		msg += fmt.Sprintf("\nArtwork direct: %s", coverStageStatus(&coverDirectState))
		msg += fmt.Sprintf("\nArtwork raw: %s\nArtwork imaging: %s\nArtwork render: %s", coverStageStatus(&coverRawState), coverStageStatus(&coverImagingState), coverStageStatus(&coverRenderState))
		msg += fmt.Sprintf("\nMedia bridge: %s\nMedia errors: %d\nMedia timeouts: %d\nMedia queue drops: %d", bridgeStatus(), bridgeErrors.Load(), bridgeTimeouts.Load(), bridgeDropped.Load())
		msg += fmt.Sprintf("\n%s: %d ms\n%s: %d\n%s: %d", tr("Макс. время цикла"), maxScan, tr("Ошибки заглушения"), muteFailures, tr("Ошибки восстановления"), restoreFailures)
		if p := cfgPath(); p != "" {
			path := filepath.Join(filepath.Dir(p), "diagnostics.txt")
			if err := os.MkdirAll(filepath.Dir(p), 0700); err == nil {
				if err = os.WriteFile(path, []byte(msg+"\n\nRecent detection transitions (no track names):\n"+trace), 0600); err == nil {
					msg += "\n\nReport saved: " + path
				} else {
					msg += "\nReport write failed"
				}
			}
		}
		user32.NewProc("MessageBoxW").Call(app.hwnd, uintptr(unsafe.Pointer(utf16(msg))), uintptr(unsafe.Pointer(utf16(tr("AdShh · Диагностика")))), 0x40)
	case 105: // Pause monitoring briefly and force restore by toggling off.
		app.mu.Lock()
		app.cfg.Enabled = false
		app.mu.Unlock()
		wakeAudio()
		saveConfig()
		repaint()
	}
}

// Only accessed by the Win32 UI thread.
var lastPanelFrame panelFrame
var panelFrameValid bool
var panelTimeline smoothTimeline
var panelMotionState panelMotion
var lastMotionFrame motionFrame
var mascotState mascotMotion
var lastMascotFrame mascotFrame

// Observe state at low frequency while hidden; do not decode or paint a frame.
func observeMascot(visible bool) mascotFrame {
	now := time.Now()
	app.mu.Lock()
	on, ad := !app.cfg.MascotOff, app.muted && app.cfg.Enabled
	app.mu.Unlock()
	m := currentMedia()
	fresh := m.freshAt(now)
	return mascotState.sampleApprovedPresentation(on, ad, fresh && m.Status == "Playing", fresh && m.Status == "Paused", visible, now)
}

func refreshPanelFrame(hwnd uintptr) {
	if visible, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd); visible == 0 {
		return
	}
	now := time.Now()
	app.mu.Lock()
	count := app.cfg.Count
	enabled := app.cfg.Enabled
	mascotOn, ad := !app.cfg.MascotOff, app.muted && enabled
	quiet := app.cfg.QuietSeconds
	app.mu.Unlock()
	v, ok := volumeState()
	m := currentMedia()
	frame := panelFramePosition(m, now, panelTimeline.position(m, now), count, quiet, v, ok)
	frame.LikeState = saveTrackState(m)
	art := ""
	if m.freshAt(now) {
		art = m.Art
	}
	motion := panelMotionState.sample(enabled, art, now)
	mascot := mascotState.sampleApprovedPresentation(mascotOn, ad, m.freshAt(now) && m.Status == "Playing", m.freshAt(now) && m.Status == "Paused", true, now)
	if !panelFrameValid || frame != lastPanelFrame || motion != lastMotionFrame || mascot != lastMascotFrame {
		lastMascotFrame = mascot
		lastMotionFrame = motion
		lastPanelFrame, panelFrameValid = frame, true
		repaint()
	}
}

func wndProc(hwnd uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0x002C: // WM_MEASUREITEM
		if measureAtelierMenu(l) {
			return 1
		}
	case 0x002B: // WM_DRAWITEM
		if drawAtelierMenu(l) {
			return 1
		}
	case 0x0006: // WM_ACTIVATE: dismiss when focus leaves the flyout.
		if w&0xffff == 0 && trayReady && !popupMenuActive {
			cancelPanelPointer(hwnd)
			user32.NewProc("ShowWindow").Call(hwnd, SW_HIDE)
		}
	case WM_CLOSE:
		cancelPanelPointer(hwnd)
		closeAtelierPopup(false)
		if !trayReady {
			onCommand(104)
			return 0
		}
		user32.NewProc("ShowWindow").Call(hwnd, SW_HIDE)
		return 0
	case 0x0011: // WM_QUERYENDSESSION: do not prevent Windows shutdown.
		return 1
	case 0x0016: // WM_ENDSESSION
		if w != 0 {
			app.running.Store(false)
			wakeAudio()
			select {
			case <-audioWorkerDone:
			case <-time.After(2 * time.Second):
			}
			stopSettingsWorker(time.Second)
		}
		return 0
	case 0x0018: // WM_SHOWWINDOW: sample visible presentation only.
		panelFrameValid = false
		lastPanelFrame = panelFrame{}
		panelTimeline = smoothTimeline{}
		panelMotionState = panelMotion{}
		lastMotionFrame = motionFrame{}
		lastMascotFrame = observeMascot(w != 0)
		releaseMascotArt()
		if w != 0 {
			user32.NewProc("SetTimer").Call(hwnd, 2, 33, 0)
		} else {
			user32.NewProc("KillTimer").Call(hwnd, 2)
			releaseDashboardBuffer()
			keyboardFocus = ""
			hoverAction = ""
		}
	case WM_TIMER:
		if w == 2 {
			if checkFlyoutDismiss(hwnd) {
				return 0
			}
			refreshPanelFrame(hwnd)
			return 0
		}
		if w == 1 {
			if visible, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd); visible == 0 {
				observeMascot(false)
			}
			if !trayReady {
				notify(NIM_ADD)
			}
		}
		return 0
	case WM_POWERBROADCAST:
		if w == 0x7 || w == 0x12 {
			rescan.Store(true)
			wakeAudio()
		}
		return 1
	case 0x0100: // WM_KEYDOWN: basic keyboard access to the custom-drawn UI.
		switch w {
		case 0x09:
			_, volumeOK := volumeState()
			keyboardFocus = availableFocus(keyboardFocus, keyDown(0x10), currentMedia(), volumeOK)
			repaint()
			return 0
		case 0x0D:
			if keyboardFocus != "" {
				if keyboardFocus != "volume" && keyboardFocus != "seek" {
					activateAtelier(keyboardFocus, 0)
				}
				return 0
			}
		case 0x20:
			if keyboardFocus != "" {
				if keyboardFocus != "volume" && keyboardFocus != "seek" {
					activateAtelier(keyboardFocus, 0)
				}
			} else {
				toggleEnabled()
			}
			return 0 // Space
		case 0x25, 0x27:
			delta := 0.05
			if w == 0x25 {
				delta = -delta
			}
			if keyboardFocus == "volume" {
				v, ok := volumeState()
				if ok {
					requestVolume(v + delta)
					repaint()
				}
				return 0
			}
			if keyboardFocus == "seek" {
				m := currentMedia()
				requestMedia("seek", m.fraction()+delta)
				return 0
			}
		case 0x1B:
			user32.NewProc("PostMessageW").Call(hwnd, WM_CLOSE, 0, 0)
			return 0 // Esc
		case 0x71:
			onCommand(111)
			return 0
		case 0x70:
			onCommand(106)
			return 0 // F1
		}
	case 0x007B: // WM_CONTEXTMENU: keyboard or right-click access even without tray.
		popupMenu()
		return 0
	case WM_DESTROY:
		releaseDashboardBuffer()
		closeAtelierPopup(false)
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	case 0x0014: // WM_ERASEBKGND: everything is painted into a backbuffer.
		return 1
	case WM_PAINT:
		paintDashboard(hwnd)
		return 0
	case WM_RELEASE_AVAILABLE:
		showReleaseNotification(hwnd)
		return 0
	case WM_USER_SHOW:
		showDashboard()
		return 0
	case WM_USER_UPDATE:
		if visible, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd); visible != 0 {
			repaint()
		} else {
			observeMascot(false)
		}
		if trayReady {
			notify(NIM_MODIFY)
		} else {
			notify(NIM_ADD)
		}
		return 0
	case WM_USER_TRAY:
		if l == WM_LBUTTONUP {
			closeAtelierPopup(false)
			if liteEdition {
				popupMenu()
			} else {
				openFlyout(true)
			}
		} else if l == WM_RBUTTONUP || l == 0x007B {
			popupMenu()
		}
		return 0
	case WM_COMMAND:
		onCommand(uint16(w & 0xffff))
		return 0
	case 0x0200:
		trackDashboardMouse(hwnd, l)
		return 0
	case 0x02A3:
		hoverAction = ""
		trackingMouse = false
		repaint()
		return 0
	case 0x0201: // WM_LBUTTONDOWN
		x, y := panelCoordinates(hwnd, l)
		_, ok := volumeState()
		m := currentMedia()
		keyboardFocus = ""
		pointer.begin(x, y, panelAvailable(atelierHit(x, y), m, ok), m)
		if pointer.action != "" {
			user32.NewProc("SetCapture").Call(hwnd)
		}
		repaint()
		return 0
	case WM_LBUTTONUP:
		x, y := panelCoordinates(hwnd, l)
		a, f := pointer.finish(x, y, currentMedia())
		user32.NewProc("ReleaseCapture").Call()
		_, ok := volumeState()
		if panelAvailable(a, currentMedia(), ok) {
			activateAtelier(a, f)
		}
		repaint()
		return 0
	case 0x0215: // WM_CAPTURECHANGED
		pointer.cancel()
		repaint()
		return 0
	case 0x001f: // WM_CANCELMODE
		cancelPanelPointer(hwnd)
		return 0
	case 0x02E0: // Keep the tray anchor while adapting to the new monitor DPI.
		if hasPopupAnchor && !popupPositioning {
			positionFlyout(popupAnchor, w&0xffff)
		}
		repaint()
		return 0
	}
	if m == taskbarMsg && taskbarMsg != 0 {
		trayReady = false
		if !notify(NIM_ADD) {
			showDashboard()
		}
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, uintptr(m), w, l)
	return r
}

func launch() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	initLanguage()
	dpiAwareness := user32.NewProc("SetProcessDpiAwarenessContext")
	if dpiAwareness.Find() == nil {
		dpiAwareness.Call(^uintptr(3))
	}
	app.running.Store(true)
	graphicsToken, graphicsErr := startGraphics()
	if graphicsErr != nil {
		user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(utf16(tr("Ошибка графического модуля Windows: ")+graphicsErr.Error()))), uintptr(unsafe.Pointer(utf16("AdShh"))), 0x10)
		return
	}
	defer gdipStop.Call(graphicsToken)
	initAtelierArt()
	defer closeAtelierArt()
	loadConfig()
	loadEdition()
	// Acquire the single-instance lock before changing any startup settings.
	// In particular, launching an update while an older copy is running must
	// never redirect the registered startup command prematurely.
	handle, _, createErr := kernel32.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(utf16("Local\\AdShhSingleInstanceV1"))))
	if createErr == syscall.Errno(183) {
		if containsBackgroundArg() {
			if handle != 0 {
				pCloseHandle.Call(handle)
			}
			return
		}
		// Never silently display an old instance when a user launches the new
		// binary. This would make a failed upgrade look like a successful one.
		other, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(className)), 0)
		if other != 0 && showRequested() {
			user32.NewProc("PostMessageW").Call(other, WM_USER_SHOW, 0, 0)
			if handle != 0 {
				pCloseHandle.Call(handle)
			}
			return
		}
		if other != 0 {
			user32.NewProc("MessageBoxW").Call(other,
				uintptr(unsafe.Pointer(utf16(tr("AdShh уже запущен. Закрой предыдущую версию через значок возле часов Windows и запусти этот файл снова.")))),
				uintptr(unsafe.Pointer(utf16(tr("AdShh · Обновление")))), 0x40)
		} else {
			user32.NewProc("MessageBoxW").Call(0,
				uintptr(unsafe.Pointer(utf16(tr("AdShh уже запущен. Закрой программу через значок возле часов, затем запусти её снова.")))),
				uintptr(unsafe.Pointer(utf16("AdShh"))), 0x40)
		}
		if handle != 0 {
			pCloseHandle.Call(handle)
		}
		return
	}
	if handle == 0 {
		user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(utf16(tr("Не удалось получить блокировку запуска")))), uintptr(unsafe.Pointer(utf16("AdShh"))), 0x10)
		return
	}
	defer func() {
		if handle != 0 {
			pCloseHandle.Call(handle)
		}
	}()
	// Refresh the stable startup copy only when the user has enabled startup.
	if regAutoIsOn() {
		if err := setAutoStart(true); err != nil {
			startupError = err.Error()
		}
	}
	// Window message loop lives on the main OS thread.
	inst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	app.icon = makeIcon()
	ownedIcon := app.icon != 0
	app.trayIcon = makeTrayIcon()
	if app.trayIcon != 0 {
		defer user32.NewProc("DestroyIcon").Call(app.trayIcon)
	}
	if app.icon == 0 {
		app.icon, _, _ = user32.NewProc("LoadIconW").Call(0, 32512)
	}
	if app.icon != 0 {
		if app.icon != 0 && ownedIcon {
			defer user32.NewProc("DestroyIcon").Call(app.icon)
		}
	}
	var wc wndClassEx
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.WndProc = syscall.NewCallback(wndProc)
	wc.Instance = inst
	wc.ClassName = className
	wc.Icon = app.icon
	wc.IconSm = app.trayIcon
	wc.Cursor, _, _ = user32.NewProc("LoadCursorW").Call(0, 32512)
	user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	style := uintptr(0x80000000)   // WS_POPUP, no caption or taskbar button
	exStyle := uintptr(0x80 | 0x8) // WS_EX_TOOLWINDOW | WS_EX_TOPMOST
	dpi := uintptr(96)
	dpiProc := user32.NewProc("GetDpiForSystem")
	if dpiProc.Find() == nil {
		dpi, _, _ = dpiProc.Call()
	}
	if dpi < 96 {
		dpi = 96
	}
	desired := rect{0, 0, int32(baseW * dpi / 96), int32(baseH * dpi / 96)}
	windowRect := desired
	aw := user32.NewProc("AdjustWindowRectExForDpi")
	r := uintptr(0)
	if aw.Find() == nil {
		r, _, _ = aw.Call(uintptr(unsafe.Pointer(&windowRect)), style, 0, 0, dpi)
	}
	if r == 0 {
		user32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&windowRect)), style, 0, 0)
	}
	winW := windowRect.R - windowRect.L
	winH := windowRect.B - windowRect.T
	var work rect
	if ok, _, _ := user32.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0); ok != 0 {
		maxW, maxH := work.R-work.L-20, work.B-work.T-20
		if maxW > 0 && maxH > 0 {
			if winW > maxW {
				winH = winH * maxW / winW
				winW = maxW
			}
			if winH > maxH {
				winW = winW * maxH / winH
				winH = maxH
			}
		}
	}
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(exStyle, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf16("AdShh"))), style, 0x80000000, 0x80000000, uintptr(winW), uintptr(winH), 0, 0, inst, 0)
	if hwnd == 0 {
		user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(utf16(tr("Не удалось открыть приложение")))), uintptr(unsafe.Pointer(utf16("AdShh"))), 0)
		return
	}
	app.hwnd = hwnd
	// Windows 11 native dark caption, familiar rounded window corners.
	dwm := systemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	dark := int32(1)
	rounded := int32(2)
	dwm.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	dwm.Call(hwnd, 33, uintptr(unsafe.Pointer(&rounded)), 4)
	border := uint32(0x003c423c) // native COLORREF, single outer outline
	dwm.Call(hwnd, 34, uintptr(unsafe.Pointer(&border)), 4)
	taskbar, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(utf16("TaskbarCreated"))))
	taskbarMsg = uint32(taskbar)
	go settingsWorker()
	defer stopSettingsWorker(2 * time.Second)
	// Persist the migrated detection mode even for a background launch.
	saveConfig()
	added := notify(NIM_ADD)
	user32.NewProc("SetTimer").Call(hwnd, 1, 2000, 0)
	if !added || !containsBackgroundArg() {
		showDashboard()
		app.mu.Lock()
		app.cfg.FirstRunDone = true
		app.mu.Unlock()
		saveConfig()
	}
	// EVENT_OBJECT_NAMECHANGE, WINEVENT_OUTOFCONTEXT | WINEVENT_SKIPOWNPROCESS.
	hook, _, _ := user32.NewProc("SetWinEventHook").Call(0x800c, 0x800c, 0, titleEventCallback, 0, 0, 2)
	if hook != 0 {
		defer user32.NewProc("UnhookWinEvent").Call(hook)
	}
	go monitorAudio()
	mediaCtx, mediaCancel := context.WithCancel(context.Background())
	defer mediaCancel()
	go mediaWorker(mediaCtx, hwnd)
	go releaseCheckWorker(mediaCtx, hwnd)
	if !liteEdition {
		go artworkWorker(mediaCtx, hwnd)
	}
	var m msg
	for {
		r, _, _ := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
	app.running.Store(false)
	mediaCancel()
	wakeAudio()
	select {
	case <-audioWorkerDone:
	case <-time.After(4 * time.Second):
	}
	notify(NIM_DELETE)
}
func containsBackgroundArg() bool {
	for _, arg := range os.Args[1:] {
		if arg == "--background" {
			return true
		}
	}
	return false
}
func main() {
	if !maybeBrowserNativeHost() && !maybeDirectCoverWorker() {
		launch()
	}
}
