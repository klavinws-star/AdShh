package main

import (
	"math"
	"unsafe"
)

type vectorPoint struct{ X, Y float32 }

var (
	pathLinesF   = gdip.NewProc("GdipAddPathLine2")
	pathBeziersF = gdip.NewProc("GdipAddPathBeziers")
	pathStartF   = gdip.NewProc("GdipStartPathFigure")
	penCreate    = gdip.NewProc("GdipCreatePen1")
	penDelete    = gdip.NewProc("GdipDeletePen")
	penStartCap  = gdip.NewProc("GdipSetPenStartCap")
	penEndCap    = gdip.NewProc("GdipSetPenEndCap")
	penJoin      = gdip.NewProc("GdipSetPenLineJoin")
	pathDraw     = gdip.NewProc("GdipDrawPath")
)

type vectorPath struct {
	h            uintptr
	x, y, sx, sy float32
	last         vectorPoint
}

func newVectorPath(x, y, sx, sy float32) *vectorPath {
	v := &vectorPath{x: x, y: y, sx: sx, sy: sy}
	if s, _, _ := gdipCreatePath.Call(0, uintptr(unsafe.Pointer(&v.h))); s != 0 {
		v.h = 0
	}
	return v
}
func (v *vectorPath) close() {
	if v.h != 0 {
		gdipDeletePath.Call(v.h)
	}
}
func (v *vectorPath) pt(x, y float32) vectorPoint { return vectorPoint{v.x + x*v.sx, v.y + y*v.sy} }
func (v *vectorPath) move(x, y float32)           { pathStartF.Call(v.h); v.last = v.pt(x, y) }
func (v *vectorPath) line(x, y float32) {
	p := v.pt(x, y)
	a := [2]vectorPoint{v.last, p}
	pathLinesF.Call(v.h, uintptr(unsafe.Pointer(&a[0])), 2)
	v.last = p
}
func (v *vectorPath) curve(a, b, c, d, e, f float32) {
	p := v.pt(e, f)
	q := [4]vectorPoint{v.last, v.pt(a, b), v.pt(c, d), p}
	pathBeziersF.Call(v.h, uintptr(unsafe.Pointer(&q[0])), 4)
	v.last = p
}
func (v *vectorPath) end() { gdipPathClose.Call(v.h) }
func (v *vectorPath) poly(coords ...float32) {
	if len(coords) < 4 {
		return
	}
	v.move(coords[0], coords[1])
	for i := 2; i+1 < len(coords); i += 2 {
		v.line(coords[i], coords[i+1])
	}
}
func (v *vectorPath) rounded(x, y, w, h, r float32) {
	if w <= 0 || h <= 0 {
		return
	}
	r = min(r, w/2, h/2)
	k := r * 0.55228475
	v.move(x+r, y)
	v.line(x+w-r, y)
	v.curve(x+w-r+k, y, x+w, y+r-k, x+w, y+r)
	v.line(x+w, y+h-r)
	v.curve(x+w, y+h-r+k, x+w-r+k, y+h, x+w-r, y+h)
	v.line(x+r, y+h)
	v.curve(x+r-k, y+h, x, y+h-r+k, x, y+h-r)
	v.line(x, y+r)
	v.curve(x, y+r-k, x+r-k, y, x+r, y)
	v.end()
}
func (v *vectorPath) disk(x, y, r float32) { v.rounded(x-r, y-r, 2*r, 2*r, r) }
func (v *vectorPath) fill(p *gfx, brush uintptr) {
	if v.h != 0 && brush != 0 {
		gdipFillPath.Call(p.g, brush, v.h)
	}
}
func (v *vectorPath) stroke(p *gfx, color uint32, width float32) bool {
	var pen uintptr
	if v.h == 0 {
		return false
	}
	if s, _, _ := penCreate.Call(uintptr(color), uintptr(math.Float32bits(width)), 2, uintptr(unsafe.Pointer(&pen))); s != 0 || pen == 0 {
		return false
	}
	defer penDelete.Call(pen)
	penStartCap.Call(pen, 2)
	penEndCap.Call(pen, 2)
	penJoin.Call(pen, 2)
	s, _, _ := pathDraw.Call(p.g, pen, v.h)
	return s == 0
}

// Paths use a shared 24-DIP grid. Never scale a small PNG for these controls.
func (p *gfx) vectorSymbol(name string, x, y, w int32, state string) bool {
	color := cWhite
	switch state {
	case "disabled":
		color = cDim
	case "accent":
		color = cGreen
	case "dark":
		color = cBg
	}
	s := float32(w) / 24
	v := newVectorPath(float32(x)*float32(p.sx), float32(y)*float32(p.sy), s*float32(p.sx), s*float32(p.sy))
	if v.h == 0 {
		return false
	}
	defer v.close()
	filled := false
	switch name {
	case "brand":
		for i, h := range []float32{4, 10, 18, 10, 4} {
			a := 3 + float32(i)*4.5
			v.poly(a, 12-h/2, a, 12+h/2)
		}
	case "power":
		v.poly(12, 3, 12, 11)
		v.move(7, 5.5)
		v.curve(1, 10, 3, 20, 12, 21)
		v.curve(21, 20, 23, 10, 17, 5.5)
	case "clock":
		v.disk(12, 12, 9)
		v.poly(12, 6.5, 12, 12, 15.7, 14.6)
	case "mute", "volume-low", "volume-high":
		v.poly(3, 9, 7, 9, 12, 5, 12, 19, 7, 15, 3, 15)
		v.end()
		if name == "mute" {
			v.poly(16, 9, 21, 15)
			v.poly(21, 9, 16, 15)
		} else {
			v.move(15.7, 8.5)
			v.curve(17.7, 10.5, 17.7, 13.5, 15.7, 15.5)
			if name == "volume-high" {
				v.move(18.6, 5.4)
				v.curve(22.5, 9, 22.5, 15, 18.6, 18.6)
			}
		}
	case "device":
		v.rounded(3, 4.5, 18, 12.5, 1.6)
		v.poly(12, 17, 12, 20)
		v.poly(8, 20, 16, 20)
	case "shuffle":
		v.move(3, 6)
		v.line(5, 6)
		v.curve(8.2, 6, 10.3, 9.5, 12, 12.2)
		v.curve(14.1, 15.4, 15.8, 18, 19, 18)
		v.line(21, 18)
		v.poly(18, 15, 21, 18, 18, 21)
		v.move(3, 18)
		v.line(5, 18)
		v.curve(7.2, 18, 8.7, 16.3, 10, 14.4)
		v.move(14, 9.6)
		v.curve(15.3, 7.7, 16.8, 6, 19, 6)
		v.line(21, 6)
		v.poly(18, 3, 21, 6, 18, 9)
	case "repeat":
		v.poly(19, 4, 22, 7, 19, 10)
		v.move(22, 7)
		v.line(7, 7)
		v.curve(4.8, 7, 3, 8.8, 3, 11)
		v.poly(5, 20, 2, 17, 5, 14)
		v.move(2, 17)
		v.line(17, 17)
		v.curve(19.2, 17, 21, 15.2, 21, 13)
	case "previous", "next":
		if name == "previous" {
			v.poly(5, 5.5, 5, 18.5)
		} else {
			v.poly(19, 5.5, 19, 18.5)
		}
		if !v.stroke(p, color, 2*s*float32(p.sx)) {
			return false
		}
		q := newVectorPath(v.x, v.y, v.sx, v.sy)
		defer q.close()
		if name == "previous" {
			q.poly(18.6, 5.5, 8, 12, 18.6, 18.5)
		} else {
			q.poly(5.4, 5.5, 16, 12, 5.4, 18.5)
		}
		q.end()
		q.fill(p, p.brush(color))
		return true
	case "play":
		v.poly(8, 4.8, 20, 12, 8, 19.2)
		v.end()
		filled = true
	case "pause":
		v.rounded(6, 4.5, 4.3, 15, 1.2)
		v.rounded(13.7, 4.5, 4.3, 15, 1.2)
		filled = true
	case "more":
		for _, cx := range []float32{5, 12, 19} {
			v.disk(cx, 12, 1.5)
		}
		filled = true
	case "check":
		v.poly(5, 12, 9.5, 16.5, 19, 7)
	case "chevron":
		v.poly(6, 9, 12, 15, 18, 9)
	case "windows":
		for _, a := range []float32{4, 13} {
			for _, b := range []float32{4, 13} {
				v.rounded(a, b, 7, 7, .5)
			}
		}
		filled = true
	case "plus-circle", "check-circle":
		v.disk(12, 12, 10)
		if name == "plus-circle" {
			v.poly(7, 12, 17, 12)
			v.poly(12, 7, 12, 17)
		} else {
			v.poly(6.7, 12, 10, 15.3, 17.4, 8.5)
		}
	case "settings":
		// Rounded joins retain an even silhouette across small physical sizes.
		for i := 0; i < 32; i++ {
			radius := float64(8)
			if i%4 == 1 || i%4 == 2 {
				radius = 10
			}
			a := float64(i) * math.Pi / 16
			xx, yy := float32(12+radius*math.Cos(a)), float32(12+radius*math.Sin(a))
			if i == 0 {
				v.move(xx, yy)
			} else {
				v.line(xx, yy)
			}
		}
		v.end()
		v.disk(12, 12, 3)
	case "heart":
		v.move(12, 20)
		v.line(4.8, 13)
		v.curve(-1, 7, 7, 1, 12, 7)
		v.curve(17, 1, 25, 7, 19.2, 13)
		v.line(12, 20)
		v.end()
	default:
		return false
	}
	if filled {
		v.fill(p, p.brush(color))
		return true
	}
	return v.stroke(p, color, 1.85*s*float32(p.sx))
}
