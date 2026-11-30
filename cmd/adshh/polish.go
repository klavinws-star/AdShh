package main

import (
	"fmt"
	"math"
)

func iconAssetPath(name, state string, size int) string {
	if size < 12 {
		size = 12
	}
	if size > 28 {
		for _, n := range []int{30, 32, 36, 40, 44, 48, 56, 64, 96} {
			if size <= n {
				size = n
				break
			}
		}
		if size > 96 {
			size = 96
		}
	}
	return fmt.Sprintf("assets/atelier/icons/%s-%s-%d.png", name, state, size)
}
func sliderLength(width int32, fraction float64) int32 {
	if math.IsNaN(fraction) || fraction <= 0 || width <= 0 {
		return 0
	}
	if fraction >= 1 {
		return width
	}
	return int32(math.Round(float64(width) * fraction))
}
