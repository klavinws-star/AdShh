package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/gif"
	"image/png"
	"testing"
)

func TestCoverDecodingBeta3(t *testing.T) {
	for _, encode := range []func(*bytes.Buffer) error{
		func(b *bytes.Buffer) error { return png.Encode(b, image.NewRGBA(image.Rect(0, 0, 12, 12))) },
		func(b *bytes.Buffer) error { return gif.Encode(b, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil) },
	} {
		var b bytes.Buffer
		if err := encode(&b); err != nil {
			t.Fatal(err)
		}
		im, state := decodeCover(base64.StdEncoding.EncodeToString(b.Bytes()))
		if im == nil || state != "ready" {
			t.Fatal(state)
		}
	}
	for _, c := range []struct{ input, want string }{{"", "empty"}, {"not base64!", "invalid-base64"}, {"YWJj", "unsupported-image"}} {
		im, state := decodeCover(c.input)
		if im != nil || state != c.want {
			t.Fatal(c, state)
		}
	}
}

func TestArtworkStatusBeta3(t *testing.T) {
	for _, c := range []struct {
		m    mediaSnapshot
		want string
	}{
		{mediaSnapshot{}, "not-requested"},
		{mediaSnapshot{ArtState: "no-thumbnail"}, "no-thumbnail"},
		{mediaSnapshot{ArtState: "stream-error"}, "stream-error"},
		{mediaSnapshot{Art: "YWJj", ArtState: "ready"}, "unsupported-image"},
		{mediaSnapshot{ArtState: "unexpected"}, "unknown"},
	} {
		if got := artworkStatus(c.m); got != c.want {
			t.Fatal(got, c.want)
		}
	}
}
