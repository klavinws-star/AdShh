package main

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// The bridge limits thumbnails to 1 MiB. Validate both encoded and decoded
// size before allocating a full image, and do not log track metadata.
func decodeCover(encoded string) (image.Image, string) {
	if encoded == "" {
		return nil, "empty"
	}
	if len(encoded) > base64.StdEncoding.EncodedLen(1<<20) {
		return nil, "too-large"
	}
	b, e := base64.StdEncoding.DecodeString(encoded)
	if e != nil {
		return nil, "invalid-base64"
	}
	if len(b) > 1<<20 {
		return nil, "too-large"
	}
	cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil {
		return nil, "unsupported-image"
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 2048 || cfg.Height > 2048 {
		return nil, "invalid-size"
	}
	im, _, e := image.Decode(bytes.NewReader(b))
	if e != nil {
		return nil, "decode-error"
	}
	return im, "ready"
}
func artworkStatus(m mediaSnapshot) string {
	if m.Art != "" {
		_, state := decodeCover(m.Art)
		return state
	}
	switch m.ArtState {
	case "":
		return "not-requested"
	case "not-requested", "no-thumbnail", "stream-error", "too-large", "empty-stream", "partial-read", "retry-pending", "open-error", "read-error", "close-error", "decode-error", "unsupported-image", "invalid-base64", "invalid-size", "no-session", "multiple-sessions", "session-error", "codec-error", "encode-error", "worker-error", "worker-timeout", "worker-output-error", "track-changed", "loading":
		return m.ArtState
	default:
		return "unknown"
	}
}
