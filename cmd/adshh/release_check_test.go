package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReleaseVersion(t *testing.T) {
	for _, s := range []string{"v2.10.0", "2.1.0", "0.0.0"} {
		if _, err := parseStableVersion(s); err != nil {
			t.Fatal(s, err)
		}
	}
	for _, s := range []string{"v2.1.0-rc.1", "v02.1.0", "v2.1", "v2.1.0/evil", "v100000.1.0", "v2.1.0\n"} {
		if _, err := parseStableVersion(s); err == nil {
			t.Fatal("accepted", s)
		}
	}
	a, _ := parseStableVersion("2.10.0")
	b, _ := parseStableVersion("2.9.9")
	if !a.newerThan(b) || b.newerThan(a) || a.newerThan(a) {
		t.Fatal("ordering")
	}
}
func TestReleaseCheck(t *testing.T) {
	cases := []struct {
		name, body      string
		status          int
		available, fail bool
	}{
		{"newer", `{"tag_name":"v2.1.0","draft":false,"prerelease":false,"html_url":"https://evil.invalid"}`, 200, true, false},
		{"same", `{"tag_name":"v2.0.0"}`, 200, false, false},
		{"older", `{"tag_name":"v1.9.0"}`, 200, false, false},
		{"preview", `{"tag_name":"v2.2.0","prerelease":true}`, 200, false, true},
		{"draft", `{"tag_name":"v2.2.0","draft":true}`, 200, false, true},
		{"badtag", `{"tag_name":"v2.2.0/evil"}`, 200, false, true},
		{"rate limit", "{}", 403, false, true},
		{"malformed", "{", 200, false, true},
		{"oversize", strings.Repeat("x", 1024*1024+1), 200, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			got, err := checkLatestRelease(context.Background(), srv.Client(), srv.URL, "2.0.0")
			if (err != nil) != tc.fail {
				t.Fatalf("err=%v", err)
			}
			if !tc.fail && (got.Available != tc.available || !strings.HasPrefix(got.URL, releasePage)) {
				t.Fatalf("%+v", got)
			}
		})
	}
}
