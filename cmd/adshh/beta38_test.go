package main

import (
	"adshh/internal/audio"
	"reflect"
	"testing"
)

func TestBeta38ScanPriority(t *testing.T) {
	cases := []struct {
		name, kind                                                          string
		explicit, cached, active, due, onset, enabled, owned, before, after bool
	}{
		{"music with owned mute", "music", false, true, true, true, false, true, true, false, true},
		{"disabled with owned mute", "ad", true, true, true, true, false, false, true, false, true},
		{"music without ownership", "music", false, true, true, true, false, true, false, true, false},
		{"new ad with active cached session", "ad", true, true, true, false, true, true, false, false, true},
		{"new ambiguous ad active cache", "ad", false, true, true, false, true, true, false, false, true},
		{"ad without cached session", "ad", true, false, false, false, true, true, false, true, false},
		{"owned music no scan due", "music", false, true, true, false, false, true, true, false, false},
		{"steady ad no scan due", "ad", true, true, true, false, false, true, true, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, a := audio.ScanPlan(c.kind, c.explicit, c.cached, c.active, c.due, c.onset, c.enabled, c.owned)
			if b != c.before || a != c.after {
				t.Fatalf("got %v,%v", b, a)
			}
		})
	}
}
func TestBeta38RestorationOrder(t *testing.T) {
	for _, c := range []struct {
		name         string
		due, pending bool
		want         []string
	}{
		{"retry after refresh", true, true, []string{"restore", "scan", "restore"}},
		{"already restored", true, false, []string{"restore", "scan"}},
		{"no scan due", false, true, []string{"restore"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			audio.RestoreBeforeScan(c.due, func() { got = append(got, "restore") }, func() { got = append(got, "scan") }, func() bool { return c.pending })
			if !reflect.DeepEqual(got, c.want) {
				t.Fatal(got)
			}
		})
	}
}
