package navigation

import (
	"github.com/Cyenoch/mygoui/internal/style"
	s "github.com/egoist/mygo/style"
)

// minTextContrast is the contrast WCAG asks of text.
const minTextContrast = style.MinTextContrast

// legibleInk returns ink, drawn toward strong just far enough to read at
// minTextContrast on face, which is opaque. The theme's muted ink alone falls
// short on its own muted face in the dark appearance.
func legibleInk(ink, strong, face s.Color) s.Color {
	return style.LegibleInk(ink, strong, face)
}

// contrastRatio is the WCAG contrast of two opaque colors.
func contrastRatio(a, b s.Color) float64 {
	return style.ContrastRatio(a, b)
}

// readableOn is white or black, whichever reads better on the opaque face of a
// solid status color, whose own foreground is made for its soft tint.
func readableOn(face s.Color) s.Color {
	if white := s.RGB(255, 255, 255); contrastRatio(white, face) >= minTextContrast {
		return white
	}
	return s.RGB(0, 0, 0)
}
