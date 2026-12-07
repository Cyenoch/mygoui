package style

import (
	"math"

	s "github.com/egoist/mygo/style"
)

// MinTextContrast is the contrast WCAG asks of body text.
const MinTextContrast = 4.5

// LegibleInk returns ink, drawn toward strong just far enough to read at
// MinTextContrast on face, which is opaque.
func LegibleInk(ink, strong, face s.Color) s.Color {
	for t := float32(0); t < 1; t += 0.1 {
		if mixed := ink.Mix(strong, t); ContrastRatio(mixed, face) >= MinTextContrast {
			return mixed
		}
	}
	return strong
}

// ContrastRatio returns the WCAG contrast ratio of two opaque colors.
func ContrastRatio(a, b s.Color) float64 {
	la, lb := Luminance(a), Luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Luminance returns the WCAG relative luminance of c in [0, 1].
func Luminance(c s.Color) float64 {
	channel := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}
