package main

type box struct{ L, T, R, B int32 }

// Place the popup on the work-area side of the tray icon. All coordinates
// are physical pixels, including negative coordinates on secondary displays.
func flyoutPlacement(work, anchor box, w, h, gap int32) box {
	if w > work.R-work.L-2*gap {
		w = work.R - work.L - 2*gap
	}
	if h > work.B-work.T-2*gap {
		h = work.B - work.T - 2*gap
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	x, y := anchor.L+(anchor.R-anchor.L-w)/2, anchor.T-h-gap
	switch {
	case anchor.L >= work.R:
		x = anchor.L - w - gap
		y = anchor.T + (anchor.B-anchor.T-h)/2
	case anchor.R <= work.L:
		x = anchor.R + gap
		y = anchor.T + (anchor.B-anchor.T-h)/2
	case anchor.B <= work.T:
		y = anchor.B + gap
	case y < work.T+gap && anchor.B+gap+h <= work.B-gap:
		y = anchor.B + gap
	}
	clamp := func(v, lo, hi int32) int32 {
		if hi < lo {
			return lo
		}
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	x = clamp(x, work.L+gap, work.R-gap-w)
	y = clamp(y, work.T+gap, work.B-gap-h)
	return box{x, y, x + w, y + h}
}

// UI-thread-only dismissal state. A tray-opened flyout may never receive
// WM_ACTIVATE if Windows denies foreground activation. Remember the initial
// foreground window and dismiss on a subsequent change or outside press.
type flyoutDismiss struct {
	initial           uintptr
	sawOwn, mouseDown bool
}

func (d *flyoutDismiss) open(foreground uintptr, down bool) {
	*d = flyoutDismiss{initial: foreground, mouseDown: down}
}

func (d *flyoutDismiss) sample(foreground uintptr, own, down, outside, dragging, modal bool) bool {
	press := down && !d.mouseDown
	d.mouseDown = down
	if own {
		d.sawOwn = true
	}
	if dragging || modal {
		return false
	}
	if press && outside {
		return true
	}
	return !own && foreground != 0 && (d.sawOwn || foreground != d.initial)
}
