package main

import (
	"context"
	"fmt"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var checkingRelease atomic.Bool
var releaseWake = make(chan struct{}, 1)
var pendingRelease atomic.Value

func checkReleaseFromMenu() {
	if !checkingRelease.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer checkingRelease.Store(false)
		info, err := fetchLatestRelease(context.Background(), version)
		title := tr("AdShh · Обновление")
		message := tr("Не удалось проверить обновления. Попробуйте позже.")
		flags := uintptr(0x40)
		if err == nil {
			if info.Available {
				message = fmt.Sprintf(tr("Доступна версия %s. Сейчас установлена %s.\n\nОткрыть официальный релиз GitHub? Установка выполняется вручную."), info.Version, version)
				flags = 0x24
			} else {
				message = fmt.Sprintf(tr("Установлена актуальная версия AdShh (%s)."), version)
			}
		}
		answer, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(utf16(message))), uintptr(unsafe.Pointer(utf16(title))), flags|0x10000)
		if err == nil && info.Available && answer == 6 {
			shell32.NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(utf16(info.URL))), 0, 0, SW_SHOWNORMAL)
		}
	}()
}

func signalReleaseCheck() {
	select {
	case releaseWake <- struct{}{}:
	default:
	}
}
func autoReleaseEnabled() bool { app.mu.Lock(); defer app.mu.Unlock(); return app.cfg.AutoUpdateCheck }
func releaseCheckWorker(ctx context.Context, hwnd uintptr) {
	timer := time.NewTimer(45 * time.Second)
	defer timer.Stop()
	var lastChecked time.Time
	var lastNotified string
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-releaseWake:
		}
		if autoReleaseEnabled() && (lastChecked.IsZero() || time.Since(lastChecked) >= 24*time.Hour) {
			if checkingRelease.CompareAndSwap(false, true) {
				info, err := fetchLatestRelease(ctx, version)
				checkingRelease.Store(false)
				lastChecked = time.Now()
				if err == nil && info.Available && info.Version != lastNotified && ctx.Err() == nil && autoReleaseEnabled() {
					lastNotified = info.Version
					pendingRelease.Store(info.Version)
					user32.NewProc("PostMessageW").Call(hwnd, WM_RELEASE_AVAILABLE, 0, 0)
				}
			}
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(time.Minute)
	}
}
func showReleaseNotification(hwnd uintptr) {
	if !trayReady || !autoReleaseEnabled() {
		return
	}
	value, ok := pendingRelease.Load().(string)
	if !ok || value == "" {
		return
	}
	var d notifyIcon
	d.Size = uint32(unsafe.Sizeof(d))
	d.Hwnd = hwnd
	d.ID = 1
	d.Flags = 0x10
	d.InfoFlags = 1
	copy(d.InfoTitle[:], syscall.StringToUTF16(tr("AdShh · Обновление")))
	copy(d.Info[:], syscall.StringToUTF16(fmt.Sprintf(tr("Доступно обновление AdShh %s. Откройте меню и выберите проверку обновлений."), value)))
	shell32.NewProc("Shell_NotifyIconW").Call(NIM_MODIFY, uintptr(unsafe.Pointer(&d)))
}
