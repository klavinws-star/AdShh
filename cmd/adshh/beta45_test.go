package main

import (
	"bytes"
	"encoding/binary"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func browserFrame(s string) *bytes.Buffer {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, uint32(len(s)))
	b.WriteString(s)
	return &b
}
func TestBrowserNativeReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "browser-status.json")
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	var out bytes.Buffer
	if err := runNativeStatus(browserFrame(`{"version":1,"enabled":true,"tabs":2,"muted":1}`), &out, path, func() time.Time { return now }); err != nil {
		t.Fatal(err)
	}
	if out.Len() < 4 || string(out.Bytes()[4:]) != `{"ok":true}` {
		t.Fatal("invalid reply")
	}
	if s := browserSummaryAt(path, now); !strings.Contains(s, "Spotify tabs=2; owned mutes=1") {
		t.Fatal(s)
	}
	if s := browserSummaryAt(path, now.Add(91*time.Second)); !strings.Contains(s, "not connected") {
		t.Fatal(s)
	}
	if s := browserSummaryAt(path, now.Add(-time.Second)); !strings.Contains(s, "not connected") {
		t.Fatal(s)
	}
}
func TestBrowserNativeRejectsInvalidReports(t *testing.T) {
	for _, s := range []string{
		`{"version":2,"enabled":true,"tabs":1,"muted":1}`,
		`{"version":1,"enabled":true,"tabs":1,"muted":2}`,
		`{"version":1,"enabled":true,"tabs":-1,"muted":0}`,
		`{"version":1,"enabled":true,"tabs":1,"muted":0,"title":"track"}`,
		`{"version":1,"enabled":null,"tabs":1,"muted":0}`,
		`{"version":1,"enabled":true,"tabs":1}`,
		strings.Repeat("x", nativeMaxMessage+1),
	} {
		if _, err := nativeRead(browserFrame(s)); err == nil {
			t.Fatalf("accepted invalid message: %.100s", s)
		}
	}
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, uint32(100))
	b.WriteString("{}")
	if _, err := nativeRead(&b); err == nil {
		t.Fatal("accepted truncated frame")
	}
}
