package main

import "testing"

func TestStartupApprovalDisabled(t *testing.T) {
	for _, c := range []struct {
		name string
		data []byte
		want bool
	}{
		{"enabled", []byte{2, 0, 0, 0}, false},
		{"disabled", []byte{3, 0, 0, 0, 1, 2, 3, 4}, true},
		{"alternate enabled", []byte{6, 0, 0, 0}, false},
		{"alternate disabled", []byte{7, 0, 0, 0}, true},
		{"missing", nil, false},
		{"truncated", []byte{3}, false},
		{"unknown", []byte{3, 1, 0, 0}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if startupApprovalDisabled(c.data) != c.want {
				t.Fatal(c.data)
			}
		})
	}
}
