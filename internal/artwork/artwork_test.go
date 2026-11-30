package artwork

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/png"
	"io"
	"testing"
)

func TestNativeCoverReadsShortChunksUntilEOF(t *testing.T) {
	r := &chunkReader{data: []byte("album bytes"), step: 2}
	got, err := ReadBytes(r, 64)
	if err != nil || string(got) != "album bytes" {
		t.Fatalf("got %q, %v", got, err)
	}
}
func TestNativeCoverRejectsOversize(t *testing.T) {
	if _, err := ReadBytes(bytes.NewReader([]byte("12345")), 4); !errors.Is(err, ErrLimit) {
		t.Fatalf("oversize: %v", err)
	}
	if got, err := ReadBytes(bytes.NewReader([]byte("1234")), 4); err != nil || string(got) != "1234" {
		t.Fatalf("boundary %q %v", got, err)
	}
}
func TestNativeCoverRejectsEmptyOrBrokenStream(t *testing.T) {
	if _, err := ReadBytes(bytes.NewReader(nil), 4); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty: %v", err)
	}
	if _, err := ReadBytes(errorReader{}, 4); err == nil {
		t.Fatal("accepted broken stream")
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

type chunkReader struct {
	data []byte
	step int
}

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.data[:min(r.step, len(r.data))])
	r.data = r.data[n:]
	return n, nil
}

func TestNormalizeNativeBitmap(t *testing.T) {
	// 2x1 bottom-up 24-bit BMP: red then blue, with two padding bytes.
	b := make([]byte, 62)
	copy(b, "BM")
	binary.LittleEndian.PutUint32(b[2:], 62)
	binary.LittleEndian.PutUint32(b[10:], 54)
	binary.LittleEndian.PutUint32(b[14:], 40)
	binary.LittleEndian.PutUint32(b[18:], 2)
	binary.LittleEndian.PutUint32(b[22:], 1)
	binary.LittleEndian.PutUint16(b[26:], 1)
	binary.LittleEndian.PutUint16(b[28:], 24)
	copy(b[54:], []byte{0, 0, 255, 255, 0, 0, 0, 0})
	pngBytes, err := Normalize(b)
	if err != nil {
		t.Fatal(err)
	}
	im, _, err := image.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatal(err)
	}
	if im.Bounds().Dx() != 2 || im.Bounds().Dy() != 1 {
		t.Fatal(im.Bounds())
	}
	r, _, bb, _ := im.At(0, 0).RGBA()
	if r != 65535 || bb != 0 {
		t.Fatal("wrong red pixel")
	}
	r, _, bb, _ = im.At(1, 0).RGBA()
	if r != 0 || bb != 65535 {
		t.Fatal("wrong blue pixel")
	}
	if _, err := Normalize(b[:57]); err == nil {
		t.Fatal("accepted truncated bitmap")
	}
}
func TestNormalizeLargeArtworkKeepsAspect(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 512, 256))
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	got, err := Normalize(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(got))
	if err != nil || cfg.Width != 256 || cfg.Height != 128 {
		t.Fatalf("%+v %v", cfg, err)
	}
}
