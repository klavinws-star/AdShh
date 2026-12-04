package main

type atelierMenuRow struct {
	id                           uint16
	label, icon                  string
	checked, disabled, separator bool
}

func atelierMenuRows(enabled, auto, compat bool, status, count string, cue ...bool) []atelierMenuRow {
	label := "Автозаглушение: выкл"
	if enabled {
		label = "Автозаглушение: вкл"
	}
	rows := []atelierMenuRow{
		{102, label, "power", enabled, false, false}, {103, "Запуск с Windows", "windows", auto, false, false},
		{201, "", "", false, true, true}, {202, status, "brand", false, true, false}, {203, count, "mute", false, true, false}, {204, "", "", false, true, true},
		{101, "Открыть AdShh", "brand", false, false, false}, {105, "Отключить защиту и вернуть звук", "volume-high", false, false, false},
		{106, "Диагностика", "settings", false, false, false}, {107, "Режим совместимости", "check", compat, false, false}, {108, "English / Русский", "more", false, false, false}, {113, "Проверить обновления", "clock", false, false, false},
		{205, "", "", false, true, true}, {104, "Выход", "power", false, false, false},
	}
	if len(cue) > 0 {
		rows = append(rows[:len(rows)-2], atelierMenuRow{109, "Сигнал начала рекламы", "volume-high", cue[0], false, false}, rows[len(rows)-2], rows[len(rows)-1])
	}
	if len(cue) > 1 {
		rows = append(rows[:len(rows)-2], atelierMenuRow{110, "Анимация котика", "check", cue[1], false, false}, atelierMenuRow{111, "Статистика", "clock", false, false, false}, atelierMenuRow{112, "Восстановление звука", "volume-high", false, false, false}, rows[len(rows)-2], rows[len(rows)-1])
	}
	if len(cue) > 2 {
		rows = append(rows[:len(rows)-2], atelierMenuRow{114, "Проверять обновления автоматически", "check", cue[2], false, false}, rows[len(rows)-2], rows[len(rows)-1])
	}
	return rows
}
func menuScale(n int32, dpi uintptr) int32 {
	if dpi == 0 {
		dpi = 96
	}
	return int32((int64(n)*int64(dpi) + 48) / 96)
}

// A custom popup shares the dashboard's coordinate space and palette.
const menuWidth int32 = 278
const menuHeight int32 = 377
const menuHeader int32 = 38

func menuLayout(rows []atelierMenuRow) []box {
	y := menuHeader
	out := make([]box, 0, len(rows))
	for _, r := range rows {
		h := int32(28)
		if r.separator {
			h = 7
		}
		out = append(out, box{8, y, menuWidth - 8, y + h})
		y += h
	}
	return out
}
func menuHit(rows []atelierMenuRow, x, y int32) uint16 {
	for i, b := range menuLayout(rows) {
		if x >= b.L && x < b.R && y >= b.T && y < b.B && !rows[i].disabled && !rows[i].separator {
			return rows[i].id
		}
	}
	return 0
}
func menuStep(rows []atelierMenuRow, id uint16, dir int) uint16 {
	var ids []uint16
	idx := -1
	for _, r := range rows {
		if !r.disabled && !r.separator {
			if r.id == id {
				idx = len(ids)
			}
			ids = append(ids, r.id)
		}
	}
	if len(ids) == 0 {
		return 0
	}
	if idx < 0 {
		if dir < 0 {
			return ids[len(ids)-1]
		}
		return ids[0]
	}
	return ids[(idx+dir+len(ids))%len(ids)]
}
func menuPlacement(work, anchor box, w, h, gap int32, side bool) box {
	b := flyoutPlacement(work, anchor, w, h, gap)
	w = b.R - b.L
	h = b.B - b.T
	if side {
		x := anchor.L - gap - w
		if x < work.L+gap {
			x = anchor.R + gap
		}
		if x >= work.L+gap && x+w <= work.R-gap {
			y := anchor.T
			if y+h > work.B-gap {
				y = work.B - gap - h
			}
			if y < work.T+gap {
				y = work.T + gap
			}
			return box{x, y, x + w, y + h}
		}
	}
	return b
}

// Whether this row displays a switch in the custom settings popup.
func (r atelierMenuRow) hasToggle() bool {
	return r.id == 102 || r.id == 103 || r.id == 107 || r.id == 109 || r.id == 110 || r.id == 114
}
