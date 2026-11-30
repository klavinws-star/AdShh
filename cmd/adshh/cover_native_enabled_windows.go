//go:build nativecover

package main

import _ "embed"

//go:embed nativecover/AdShhCover.exe
var nativeCoverBinary []byte
