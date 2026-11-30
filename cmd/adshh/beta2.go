package main

// The dashboard already displays status, count and its own Open command.
// Keep those items in the independent tray menu only.
func dashboardMenuRows(rows []atelierMenuRow) []atelierMenuRow {
	out := make([]atelierMenuRow, 0, len(rows))
	for _, r := range rows {
		switch r.id {
		case 101, 202, 203, 204:
			continue
		}
		out = append(out, r)
	}
	return out
}
func menuHeightFor(rows []atelierMenuRow) int32 {
	layout := menuLayout(rows)
	if len(layout) == 0 {
		return menuHeader + 10
	}
	return layout[len(layout)-1].B + 10
}
