package main

import (
	"adshh/internal/audio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

func systemDLL(name string) *syscall.LazyDLL {
	var path [32768]uint16
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
	if n == 0 || n >= uintptr(len(path)) {
		panic("GetSystemDirectoryW failed")
	}
	return syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(path[:n]), name))
}

var (
	user32                    = systemDLL("user32.dll")
	shell32                   = systemDLL("shell32.dll")
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	ole32                     = systemDLL("ole32.dll")
	advapi32                  = systemDLL("advapi32.dll")
	gdi32                     = systemDLL("gdi32.dll")
	pEnumWindows              = user32.NewProc("EnumWindows")
	pIsWindowVisible          = user32.NewProc("IsWindowVisible")
	pGetWindowTextLength      = user32.NewProc("GetWindowTextLengthW")
	pGetWindowText            = user32.NewProc("GetWindowTextW")
	pGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	pCreateSnapshot           = kernel32.NewProc("CreateToolhelp32Snapshot")
	pProcessFirst             = kernel32.NewProc("Process32FirstW")
	pProcessNext              = kernel32.NewProc("Process32NextW")
	pCloseHandle              = kernel32.NewProc("CloseHandle")
	pCoInitializeEx           = ole32.NewProc("CoInitializeEx")
	pCoUninitialize           = ole32.NewProc("CoUninitialize")
	pCoCreateInstance         = ole32.NewProc("CoCreateInstance")
	pCoTaskMemFree            = ole32.NewProc("CoTaskMemFree")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

func g(a uint32, b, c uint16, d [8]byte) guid { return guid{a, b, c, d} }

var (
	clsidDevice         = g(0xBCDE0395, 0xE52F, 0x467C, [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E})
	iidDeviceEnumerator = g(0xA95664D2, 0x9614, 0x4F35, [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6})
	iidManager2         = g(0x77AA99A0, 0x1BD6, 0x484F, [8]byte{0x8B, 0xC7, 0x2C, 0x65, 0x4C, 0x9A, 0x9B, 0x6F})
	iidControl2         = g(0xBFB7FF88, 0x7239, 0x4FC9, [8]byte{0x8F, 0xA2, 0x07, 0xC9, 0x50, 0xBE, 0x9C, 0x6D})
	iidVolume           = g(0x87CE5498, 0x68D6, 0x44E5, [8]byte{0x92, 0x15, 0x6D, 0xA4, 0x7E, 0xF8, 0x83, 0xD8})
)

func utf16(s string) *uint16 { return syscall.StringToUTF16Ptr(s) }
func ptrString(p uintptr) string {
	if p == 0 {
		return ""
	}
	x := (*uint16)(unsafe.Pointer(p))
	data := make([]uint16, 0, 200)
	for j := uintptr(0); j < 16384; j++ {
		ch := *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(x)) + j*2))
		if ch == 0 {
			break
		}
		data = append(data, ch)
	}
	return syscall.UTF16ToString(data)
}
func comCall(ptr uintptr, index uintptr, args ...uintptr) (uintptr, bool) {
	if ptr == 0 {
		return 0, false
	}
	vt := *(*uintptr)(unsafe.Pointer(ptr))
	fn := *(*uintptr)(unsafe.Pointer(vt + index*unsafe.Sizeof(uintptr(0))))
	vals := append([]uintptr{ptr}, args...)
	r, _, _ := syscall.SyscallN(fn, vals...)
	return r, int32(r) >= 0
}
func release(ptr uintptr) {
	if ptr != 0 {
		comCall(ptr, 2)
	}
}
func coInit() bool { r, _, _ := pCoInitializeEx.Call(0, 0); return int32(r) >= 0 }
func coUninit()    { pCoUninitialize.Call() }

type processEntry struct {
	Size        uint32
	Usage       uint32
	ProcessID   uint32
	DefaultHeap uintptr
	ModuleID    uint32
	Threads     uint32
	ParentID    uint32
	Priority    int32
	Flags       uint32
	ExeFile     [260]uint16
}

func spotifyPIDs() map[uint32]bool {
	pids, _ := scanSpotifyPIDs()
	return pids
}
func scanSpotifyPIDs() (map[uint32]bool, bool) {
	out := map[uint32]bool{}
	snap, _, _ := pCreateSnapshot.Call(2, 0)
	if snap == ^uintptr(0) || snap == 0 {
		return out, false
	}
	defer pCloseHandle.Call(snap)
	var e processEntry
	e.Size = uint32(unsafe.Sizeof(e))
	r, _, err := pProcessFirst.Call(snap, uintptr(unsafe.Pointer(&e)))
	if r == 0 {
		return out, false
	}
	for r != 0 {
		if strings.EqualFold(syscall.UTF16ToString(e.ExeFile[:]), "Spotify.exe") {
			out[e.ProcessID] = true
		}
		r, _, err = pProcessNext.Call(snap, uintptr(unsafe.Pointer(&e)))
	}
	return out, err == syscall.Errno(18) // ERROR_NO_MORE_FILES
}

var windowTitlePids map[uint32]bool
var windowTitles, hiddenWindowTitles []string
var windowCallback = syscall.NewCallback(func(hwnd, unused uintptr) uintptr {
	vis, _, _ := pIsWindowVisible.Call(hwnd)
	var pid uint32
	pGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if !windowTitlePids[pid] {
		return 1
	}
	n, _, _ := pGetWindowTextLength.Call(hwnd)
	if n < 1 || n > 2000 {
		return 1
	}
	buff := make([]uint16, n+1)
	pGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buff[0])), uintptr(len(buff)))
	t := strings.TrimSpace(syscall.UTF16ToString(buff))
	if t != "" {
		if vis != 0 {
			windowTitles = append(windowTitles, t)
		} else {
			hiddenWindowTitles = append(hiddenWindowTitles, t)
		}
	}
	return 1
})

func spotifyTitle(pids map[uint32]bool) string {
	if len(pids) == 0 {
		return ""
	}
	// One registered native callback for app lifetime; otherwise Go's callback table fills up.
	windowTitlePids = pids
	windowTitles = windowTitles[:0]
	hiddenWindowTitles = hiddenWindowTitles[:0]
	pEnumWindows.Call(windowCallback, 0)
	return chooseWindowSignal(windowTitles, hiddenWindowTitles)
}

type audioSession struct {
	key    string
	pid    uint32
	vol    uintptr
	muted  bool
	active bool
}

func (s audioSession) setMute(m bool) bool {
	v := uintptr(0)
	if m {
		v = 1
	}
	_, ok := comCall(s.vol, 5, v, 0)
	return ok
}
func (s audioSession) getMute() (bool, bool) {
	var value int32
	_, ok := comCall(s.vol, 6, uintptr(unsafe.Pointer(&value)))
	return value != 0, ok
}
func (s audioSession) close() { release(s.vol) }

func createAudioEnumerator() uintptr {
	var enum uintptr
	hr, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidDevice)), 0, 23, uintptr(unsafe.Pointer(&iidDeviceEnumerator)), uintptr(unsafe.Pointer(&enum)))
	if int32(hr) < 0 {
		return 0
	}
	return enum
}

// COM calls run on one permanently locked OS thread.
func listSpotifySessions(pids map[uint32]bool, cache *audio.EnumeratorCache) []audioSession {
	if len(pids) == 0 {
		cache.Reset(release)
		return nil
	}
	enum := cache.Get(createAudioEnumerator)
	if enum == 0 {
		return nil
	}
	var endpoints uintptr
	_, ok := comCall(enum, 3, 0, 1, uintptr(unsafe.Pointer(&endpoints))) // render, DEVICE_STATE_ACTIVE
	if !ok || endpoints == 0 {
		cache.Reset(release)
		return nil
	}
	defer release(endpoints)
	var count uint32
	if _, ok = comCall(endpoints, 3, uintptr(unsafe.Pointer(&count))); !ok {
		cache.Reset(release)
		return nil
	}
	result := make([]audioSession, 0, 4)
	for j := uint32(0); j < count; j++ {
		var dev uintptr
		if _, ok = comCall(endpoints, 4, uintptr(j), uintptr(unsafe.Pointer(&dev))); !ok || dev == 0 {
			continue
		}
		var idPtr uintptr
		comCall(dev, 5, uintptr(unsafe.Pointer(&idPtr)))
		endpointID := ptrString(idPtr)
		if idPtr != 0 {
			pCoTaskMemFree.Call(idPtr)
		}
		var manager uintptr
		_, ok = comCall(dev, 3, uintptr(unsafe.Pointer(&iidManager2)), 23, 0, uintptr(unsafe.Pointer(&manager)))
		release(dev)
		if !ok || manager == 0 {
			continue
		}
		var sessEnum uintptr
		_, ok = comCall(manager, 5, uintptr(unsafe.Pointer(&sessEnum)))
		release(manager)
		if !ok || sessEnum == 0 {
			continue
		}
		var n int32
		_, ok = comCall(sessEnum, 3, uintptr(unsafe.Pointer(&n)))
		if ok && n > 0 && n < 10000 {
			for i := int32(0); i < n; i++ {
				var ctl uintptr
				_, ok = comCall(sessEnum, 4, uintptr(i), uintptr(unsafe.Pointer(&ctl)))
				if !ok || ctl == 0 {
					continue
				}
				var ctl2 uintptr
				_, ok = comCall(ctl, 0, uintptr(unsafe.Pointer(&iidControl2)), uintptr(unsafe.Pointer(&ctl2)))
				if !ok || ctl2 == 0 {
					release(ctl)
					continue
				}
				var pid uint32
				_, ok = comCall(ctl2, 14, uintptr(unsafe.Pointer(&pid)))
				if !ok || !pids[pid] {
					release(ctl2)
					release(ctl)
					continue
				}
				var strptr uintptr
				comCall(ctl2, 13, uintptr(unsafe.Pointer(&strptr)))
				identity := ptrString(strptr)
				if strptr != 0 {
					pCoTaskMemFree.Call(strptr)
				}
				if identity == "" || endpointID == "" {
					// Never use a mutable session index as an ownership identifier.
					release(ctl2)
					release(ctl)
					continue
				}
				var act uint32
				if _, valid := comCall(ctl, 3, uintptr(unsafe.Pointer(&act))); !valid || act == 2 {
					release(ctl2)
					release(ctl)
					continue
				}
				var volume uintptr
				_, ok = comCall(ctl, 0, uintptr(unsafe.Pointer(&iidVolume)), uintptr(unsafe.Pointer(&volume)))
				release(ctl2)
				release(ctl)
				if !ok || volume == 0 {
					continue
				}
				var muted int32
				_, ok = comCall(volume, 6, uintptr(unsafe.Pointer(&muted)))
				if !ok {
					release(volume)
					continue
				}
				result = append(result, audioSession{key: endpointID + "/" + identity, pid: pid, vol: volume, muted: muted != 0, active: act == 1})
			}
		}
		release(sessEnum)
	}
	return result
}

const hkeyCurrentUser = ^uintptr(0x7ffffffe) // sign-extended predefined Windows HKEY

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func autoStartCommand() string {
	var k uintptr
	r, _, _ := advapi32.NewProc("RegOpenKeyExW").Call(hkeyCurrentUser, uintptr(unsafe.Pointer(utf16(runKey))), 0, 0x20019, uintptr(unsafe.Pointer(&k)))
	if r != 0 {
		return ""
	}
	defer advapi32.NewProc("RegCloseKey").Call(k)
	var typ uint32
	var data [2048]uint16
	size := uint32(len(data) * 2)
	r, _, _ = advapi32.NewProc("RegQueryValueExW").Call(k, uintptr(unsafe.Pointer(utf16("AdShh"))), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 || typ != 1 {
		return ""
	}
	return syscall.UTF16ToString(data[:])
}

const startupApprovedKey = "Software\\Microsoft\\Windows\\CurrentVersion\\Explorer\\StartupApproved\\Run"

func startupBlocked() bool {
	var k uintptr
	r, _, _ := advapi32.NewProc("RegOpenKeyExW").Call(hkeyCurrentUser, uintptr(unsafe.Pointer(utf16(startupApprovedKey))), 0, 0x20019, uintptr(unsafe.Pointer(&k)))
	if r != 0 {
		return false
	}
	defer advapi32.NewProc("RegCloseKey").Call(k)
	var typ uint32
	var data [32]byte
	size := uint32(len(data))
	r, _, _ = advapi32.NewProc("RegQueryValueExW").Call(k, uintptr(unsafe.Pointer(utf16("AdShh"))), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&size)))
	return r == 0 && typ == 3 && size <= uint32(len(data)) && startupApprovalDisabled(data[:size])
}
func regAutoIsOn() bool {
	target, err := startupPath()
	if err != nil || !sameAutoStartCommand(autoStartCommand(), target) || startupBlocked() {
		return false
	}
	st, err := os.Stat(target)
	return err == nil && st.Mode().IsRegular()
}

// Only called when enabling startup explicitly, or refreshing an already enabled entry.
func clearStartupBlock() error {
	if !startupBlocked() {
		return nil
	}
	var k uintptr
	r, _, _ := advapi32.NewProc("RegOpenKeyExW").Call(hkeyCurrentUser, uintptr(unsafe.Pointer(utf16(startupApprovedKey))), 0, 0x20006, uintptr(unsafe.Pointer(&k)))
	if r != 0 {
		return fmt.Errorf("StartupApproved open: %d", r)
	}
	defer advapi32.NewProc("RegCloseKey").Call(k)
	r, _, _ = advapi32.NewProc("RegDeleteValueW").Call(k, uintptr(unsafe.Pointer(utf16("AdShh"))))
	if r != 0 && r != 2 {
		return fmt.Errorf("StartupApproved reset: %d", r)
	}
	return nil
}

func startupPath() (string, error) {
	d, err := os.UserCacheDir() // Windows: %LOCALAPPDATA%.
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "AdShh", "AdShh.exe"), nil
}

func setAutoStart(on bool) error {
	var k uintptr
	keyname := utf16(runKey)
	if on {
		r, _, _ := advapi32.NewProc("RegCreateKeyExW").Call(hkeyCurrentUser, uintptr(unsafe.Pointer(keyname)), 0, 0, 0, 0x20006, 0, uintptr(unsafe.Pointer(&k)), 0)
		if r != 0 {
			return fmt.Errorf("RegCreateKey: %d", r)
		}
		defer advapi32.NewProc("RegCloseKey").Call(k)
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		target, err := startupPath()
		if err != nil {
			return err
		}
		if err = ensureStartupCopy(exe, target); err != nil {
			return fmt.Errorf("startup copy: %w", err)
		}
		val, err := syscall.UTF16FromString(`"` + target + `" --background`)
		if err != nil {
			return err
		}
		r, _, _ = advapi32.NewProc("RegSetValueExW").Call(k, uintptr(unsafe.Pointer(utf16("AdShh"))), 0, 1, uintptr(unsafe.Pointer(&val[0])), uintptr(len(val)*2))
		if r != 0 {
			return fmt.Errorf("RegSetValueEx: %d", r)
		}
		return clearStartupBlock()
	}
	r, _, _ := advapi32.NewProc("RegOpenKeyExW").Call(hkeyCurrentUser, uintptr(unsafe.Pointer(keyname)), 0, 0x20006, uintptr(unsafe.Pointer(&k)))
	if r == 2 {
		return nil
	}
	if r != 0 {
		return fmt.Errorf("RegOpenKey: %d", r)
	}
	defer advapi32.NewProc("RegCloseKey").Call(k)
	r, _, _ = advapi32.NewProc("RegDeleteValueW").Call(k, uintptr(unsafe.Pointer(utf16("AdShh"))))
	if r != 0 && r != 2 {
		return fmt.Errorf("RegDeleteValue: %d", r)
	}
	return nil
}
func startCOMThread(run func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !coInit() {
		setStatus("Нет доступа к Windows Audio", false, false)
		return
	}
	defer coUninit()
	run()
}

func startupSummary() string {
	command := autoStartCommand()
	if command == "" {
		return "off or unavailable"
	}
	target, err := startupPath()
	if err != nil {
		return "directory unavailable"
	}
	if !sameAutoStartCommand(command, target) {
		return "legacy or unexpected target"
	}
	if st, err := os.Stat(target); err != nil || !st.Mode().IsRegular() {
		return "target missing"
	}
	if startupBlocked() {
		return "disabled by Windows Startup settings"
	}
	return "stable executable registered"
}
