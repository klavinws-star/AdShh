package artwork

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
)

var errCoverFormat = errors.New("unsupported or corrupt thumbnail")

// Some media providers return DIB/BMP rather than JPEG or PNG. Support the
// common uncompressed BGR and BGRX layouts without another Windows projection.
func decodeCoverBMP(b []byte) (image.Image, error) {
	if len(b) < 54 || string(b[:2]) != "BM" {
		return nil, errCoverFormat
	}
	u32 := func(i int) uint32 { return binary.LittleEndian.Uint32(b[i:]) }
	u16 := func(i int) uint16 { return binary.LittleEndian.Uint16(b[i:]) }
	offset, header := int64(u32(10)), int64(u32(14))
	w, h := int64(int32(u32(18))), int64(int32(u32(22)))
	bits := int64(u16(28))
	if header < 40 || offset < 14+header || offset > int64(len(b)) || w < 1 || w > 4096 || h == 0 || h < -4096 || h > 4096 || u16(26) != 1 || (bits != 24 && bits != 32) || u32(30) != 0 {
		return nil, errCoverFormat
	}
	topDown := h < 0
	if topDown {
		h = -h
	}
	stride := ((w*bits + 31) / 32) * 4
	if offset+stride*h > int64(len(b)) {
		return nil, errCoverFormat
	}
	dst := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	for y := 0; y < int(h); y++ {
		sy := y
		if !topDown {
			sy = int(h) - 1 - y
		}
		base := offset + int64(sy)*stride
		for x := 0; x < int(w); x++ {
			i := base + int64(x)*bits/8
			dst.SetNRGBA(x, y, color.NRGBA{R: b[i+2], G: b[i+1], B: b[i], A: 255})
		}
	}
	return dst, nil
}
func Normalize(b []byte) ([]byte, error) {
	if len(b) == 0 || len(b) > 8<<20 {
		return nil, errCoverFormat
	}
	var src image.Image
	var err error
	if len(b) >= 2 && string(b[:2]) == "BM" {
		src, err = decodeCoverBMP(b)
	} else {
		cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
		if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
			return nil, errCoverFormat
		}
		src, _, err = image.Decode(bytes.NewReader(b))
	}
	if err != nil || src == nil {
		return nil, errCoverFormat
	}
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w < 1 || h < 1 {
		return nil, errCoverFormat
	}
	tw, th := w, h
	if m := max(w, h); m > 256 {
		tw = max(1, (w*256+m/2)/m)
		th = max(1, (h*256+m/2)/m)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, tw, th))
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			dst.Set(x, y, src.At(bounds.Min.X+(2*x+1)*w/(2*tw), bounds.Min.Y+(2*y+1)*h/(2*th)))
		}
	}
	var out bytes.Buffer
	if e := png.Encode(&out, dst); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
