package main

import (
	"adshh/internal/artwork"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Read-only WinRT ABI, in a separate process. Interface order verified against
// microsoft/windows-rs Media/Control/mod.rs and WinRT IAsyncInfo/IAsyncOperation.
var (
	coverCombase        = systemDLL("combase.dll")
	coverRoInit         = coverCombase.NewProc("RoInitialize")
	coverRoUninit       = coverCombase.NewProc("RoUninitialize")
	coverCreateString   = coverCombase.NewProc("WindowsCreateString")
	coverDeleteString   = coverCombase.NewProc("WindowsDeleteString")
	coverRawString      = coverCombase.NewProc("WindowsGetStringRawBuffer")
	coverFactory        = coverCombase.NewProc("RoGetActivationFactory")
	coverStreamWrap     = systemDLL("shcore.dll").NewProc("CreateStreamOverRandomAccessStream")
	coverManagerStatics = g(0x2050c4ee, 0x11a0, 0x57de, [8]byte{0xae, 0xd7, 0xc9, 0x7c, 0x70, 0x33, 0x82, 0x45})
	coverAsyncInfo      = g(0x00000036, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46})
	coverIStream        = g(0x0000000c, 0, 0, [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46})
)

func coverHRESULT(hr uintptr) string { return fmt.Sprintf("0x%08x", uint32(hr)) }

// Keep Go pointers passed to the COM ABI alive and heap-stable across calls.
//
//go:uintptrescapes
func coverCall(p uintptr, slot uintptr, args ...uintptr) (uintptr, bool) {
	if p == 0 {
		return 0, false
	}
	vt := *(*uintptr)(unsafe.Pointer(p))
	fn := *(*uintptr)(unsafe.Pointer(vt + slot*unsafe.Sizeof(uintptr(0))))
	vals := append([]uintptr{p}, args...)
	hr, _, _ := syscall.SyscallN(fn, vals...)
	return hr, int32(hr) >= 0
}
func coverPtr(p uintptr, slot uintptr, args ...uintptr) (uintptr, error) {
	var result uintptr
	var hr uintptr
	var ok bool
	switch len(args) {
	case 0:
		hr, ok = coverCall(p, slot, uintptr(unsafe.Pointer(&result)))
	case 1:
		hr, ok = coverCall(p, slot, args[0], uintptr(unsafe.Pointer(&result)))
	default:
		return 0, errors.New("unsupported ABI arguments")
	}
	if !ok {
		return 0, fmt.Errorf("HRESULT %s", coverHRESULT(hr))
	}
	return result, nil
}
func coverString(p uintptr, slot uintptr) (string, error) {
	h, e := coverPtr(p, slot)
	if e != nil {
		return "", e
	}
	if h == 0 {
		return "", nil
	}
	defer coverDeleteString.Call(h)
	var n uint32
	b, _, _ := coverRawString.Call(h, uintptr(unsafe.Pointer(&n)))
	if n > 32768 || (b == 0 && n != 0) {
		return "", errors.New("invalid HSTRING")
	}
	if n == 0 {
		return "", nil
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(b)), int(n))), nil
}
func coverAwait(op uintptr) (uintptr, error) {
	if op == 0 {
		return 0, errors.New("null async operation")
	}
	defer release(op)
	info, e := coverPtr(op, 0, uintptr(unsafe.Pointer(&coverAsyncInfo)))
	if e != nil || info == 0 {
		return 0, errors.New("IAsyncInfo unavailable")
	}
	defer release(info)
	deadline := time.Now().Add(3 * time.Second)
	for {
		var status int32
		hr, ok := coverCall(info, 7, uintptr(unsafe.Pointer(&status)))
		if !ok {
			return 0, fmt.Errorf("status %s", coverHRESULT(hr))
		}
		switch status {
		case 1:
			return coverPtr(op, 8) // Completed; IAsyncOperation::GetResults
		case 2:
			return 0, errors.New("async canceled")
		case 3:
			var code int32
			coverCall(info, 8, uintptr(unsafe.Pointer(&code)))
			return 0, fmt.Errorf("async error 0x%08x", uint32(code))
		case 0:
			if time.Now().After(deadline) {
				coverCall(info, 9)
				return 0, errors.New("async timeout")
			}
			time.Sleep(20 * time.Millisecond)
		default:
			return 0, errors.New("invalid async status")
		}
	}
}
func coverAsync(p, slot uintptr) (uintptr, error) {
	op, e := coverPtr(p, slot)
	if e != nil {
		return 0, e
	}
	return coverAwait(op)
}

type comCoverReader struct{ stream uintptr }

func (r comCoverReader) Read(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	var n uint32
	hr, ok := coverCall(r.stream, 3, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&n)))
	runtime.KeepAlive(b)
	if n > uint32(len(b)) {
		return 0, errors.New("invalid stream count")
	}
	if !ok {
		return int(n), fmt.Errorf("read %s", coverHRESULT(hr))
	}
	if n == 0 || uint32(hr) == 1 {
		return int(n), io.EOF
	}
	return int(n), nil
}
func directCover() (r coverReply) {
	r.ArtState = "session-error"
	r.Detail = "initializing"
	fail := func(stage string, e error) {
		r.ArtState = stage
		if e != nil {
			r.Detail += ": " + e.Error()
		}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coverRoInit.Call(1)
	if int32(hr) < 0 {
		fail("session-error", fmt.Errorf("RoInitialize %s", coverHRESULT(hr)))
		return
	}
	defer coverRoUninit.Call()
	name := syscall.StringToUTF16("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager")
	var hs, factory uintptr
	hr, _, _ = coverCreateString.Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)-1), uintptr(unsafe.Pointer(&hs)))
	runtime.KeepAlive(name)
	if int32(hr) < 0 {
		fail("session-error", fmt.Errorf("HSTRING %s", coverHRESULT(hr)))
		return
	}
	defer coverDeleteString.Call(hs)
	hr, _, _ = coverFactory.Call(hs, uintptr(unsafe.Pointer(&coverManagerStatics)), uintptr(unsafe.Pointer(&factory)))
	if int32(hr) < 0 || factory == 0 {
		fail("session-error", fmt.Errorf("factory %s", coverHRESULT(hr)))
		return
	}
	defer release(factory)
	r.Detail = "manager request"
	mgr, e := coverAsync(factory, 6)
	if e != nil || mgr == 0 {
		fail("session-error", e)
		return
	}
	defer release(mgr)
	vec, e := coverPtr(mgr, 7)
	if e != nil || vec == 0 {
		fail("session-error", e)
		return
	}
	defer release(vec)
	var count uint32
	hr, ok := coverCall(vec, 7, uintptr(unsafe.Pointer(&count)))
	if !ok || count > 256 {
		fail("session-error", fmt.Errorf("sessions %s", coverHRESULT(hr)))
		return
	}
	var session uintptr
	defer func() { release(session) }()
	for i := uint32(0); i < count; i++ {
		s, e := coverPtr(vec, 6, uintptr(i))
		if e != nil || s == 0 {
			fail("session-error", e)
			return
		}
		id, e := coverString(s, 6)
		if e != nil {
			release(s)
			fail("session-error", e)
			return
		}
		if !spotifySource(id) {
			release(s)
			continue
		}
		if session != 0 {
			release(s)
			r.ArtState = "multiple-sessions"
			return
		}
		session = s
		r.Source = id
	}
	if session == 0 {
		r.ArtState = "no-session"
		return
	}
	r.Detail = "media properties"
	props, e := coverAsync(session, 7)
	if e != nil || props == 0 {
		fail("session-error", e)
		return
	}
	defer release(props)
	if r.Title, e = coverString(props, 6); e != nil {
		fail("session-error", e)
		return
	}
	if r.Artist, e = coverString(props, 9); e != nil {
		fail("session-error", e)
		return
	}
	if r.Album, e = coverString(props, 10); e != nil {
		fail("session-error", e)
		return
	}
	r.Detail = "thumbnail property"
	thumb, e := coverPtr(props, 15)
	if e != nil {
		fail("open-error", e)
		return
	}
	if thumb == 0 {
		r.ArtState = "no-thumbnail"
		return
	}
	defer release(thumb)
	r.Detail = "thumbnail OpenReadAsync"
	stream, e := coverAsync(thumb, 6)
	if e != nil || stream == 0 {
		fail("open-error", e)
		return
	}
	defer release(stream)
	r.Detail = "IStream wrapper"
	var stm uintptr
	hr, _, _ = coverStreamWrap.Call(stream, uintptr(unsafe.Pointer(&coverIStream)), uintptr(unsafe.Pointer(&stm)))
	if int32(hr) < 0 || stm == 0 {
		fail("read-error", fmt.Errorf("IStream %s", coverHRESULT(hr)))
		return
	}
	defer release(stm)
	r.Detail = "IStream.Read"
	b, e := artwork.ReadBytes(comCoverReader{stm}, 8<<20)
	if e != nil {
		state := "read-error"
		if errors.Is(e, artwork.ErrLimit) {
			state = "too-large"
		} else if errors.Is(e, artwork.ErrEmpty) {
			state = "empty-stream"
		}
		fail(state, e)
		return
	}
	r.Detail = fmt.Sprintf("%d source bytes", len(b))
	img, e := artwork.Normalize(b)
	if e != nil {
		fail("unsupported-image", e)
		return
	}
	r.Art = base64.StdEncoding.EncodeToString(img)
	r.ArtState = "ready"
	r.Detail = fmt.Sprintf("%d source bytes / %d PNG bytes", len(b), len(img))
	return
}

// Executed before the normal app startup/mutex/audio engine, with a pipe for
// stdout and a hard timeout in the parent. Never launches UI or changes audio.
func maybeDirectCoverWorker() bool {
	if len(os.Args) != 2 || os.Args[1] != "--cover-worker" {
		return false
	}
	r := directCover()
	_ = json.NewEncoder(os.Stdout).Encode(r)
	return true
}
