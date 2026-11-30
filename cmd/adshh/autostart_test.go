package main

import "testing"

func TestSameAutoStartCommand(t *testing.T) {
	exe := `C:\Apps\AdShh\AdShh.exe`
	for _, tc := range []struct {
		old  string
		want bool
	}{
		{`"C:\Apps\AdShh\AdShh.exe" --background`, true},
		{`"c:\apps\adshh\adshh.exe" --background`, true},
		{`  "C:\Apps\AdShh\AdShh.exe" --background  `, true},
		{`"C:\Apps\AdShhOLD\AdShh.exe" --background`, false},
		{`"C:\Apps\AdShh\AdShh.exe"`, false},
		{`"C:\Temp\AdShh.exe" --background`, false},
		{``, false},
	} {
		if got := sameAutoStartCommand(tc.old, exe); got != tc.want {
			t.Errorf("sameAutoStartCommand(%q) = %v, want %v", tc.old, got, tc.want)
		}
	}
}
