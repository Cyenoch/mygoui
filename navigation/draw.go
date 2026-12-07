package navigation

import (
	"math"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drawChevron paints a two-segment chevron pointing right at angle degrees,
// clockwise, around the center of r. It strokes a ui.Path: ui.Painter.Line
// paints only horizontal and vertical strokes, so a diagonal one came out as
// a bar across the indicator. path holds the strokes between paints, so a
// repainting frame rebuilds no command slice.
func drawChevron(p *ui.Painter, path *ui.Path, r ui.Rect, angle float32, width float32, color style.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	d := min(r.W, r.H) / 4
	sin, cos := sinCos(angle)
	path.Reset().
		MoveTo(cx-d*cos+2*d*sin, cy-d*sin-2*d*cos).
		LineTo(cx+d*cos, cy+d*sin).
		LineTo(cx-d*cos-2*d*sin, cy-d*sin+2*d*cos)
	p.StrokePath(path, width, color)
}

// drawChevronDown paints a chevron pointing down, turned clockwise by angle
// degrees. It reuses path as drawChevron does.
func drawChevronDown(p *ui.Painter, path *ui.Path, r ui.Rect, angle float32, width float32, color style.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	d := min(r.W, r.H) / 4
	sin, cos := sinCos(angle)
	path.Reset().
		MoveTo(cx-d*cos+d/2*sin, cy-d*sin-d/2*cos).
		LineTo(cx-d/2*sin, cy+d/2*cos).
		LineTo(cx+d*cos+d/2*sin, cy+d*sin-d/2*cos)
	p.StrokePath(path, width, color)
}

// drawCheck paints a checkmark in r. While on it draws in up to progress of
// its length; while off it fades out with progress, never drawing backwards.
func drawCheck(p *ui.Painter, path *ui.Path, r ui.Rect, progress float32, on bool, width float32, color style.Color) {
	if progress <= 0 {
		return
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	s := min(r.W, r.H)
	path.Reset().
		MoveTo(cx-s*0.30, cy).
		LineTo(cx-s*0.08, cy+s*0.22).
		LineTo(cx+s*0.32, cy-s*0.24)
	strokeMark(p, path, progress, on, width, color)
}

// drawCross paints an X in r with the same rules as drawCheck.
func drawCross(p *ui.Painter, path *ui.Path, r ui.Rect, progress float32, on bool, width float32, color style.Color) {
	if progress <= 0 {
		return
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	d := min(r.W, r.H) * 0.28
	path.Reset().
		MoveTo(cx-d, cy-d).LineTo(cx+d, cy+d).
		MoveTo(cx+d, cy-d).LineTo(cx-d, cy+d)
	strokeMark(p, path, progress, on, width, color)
}

func strokeMark(p *ui.Painter, path *ui.Path, progress float32, on bool, width float32, color style.Color) {
	switch {
	case !on:
		color = color.Alpha(progress)
	case progress < 1:
		path.Trim(0, progress)
	}
	p.StrokePath(path, width, color)
}

// fadedShadows returns shadows at progress of their strength, so a surface
// gains or loses its shadow by fading.
func fadedShadows(shadows []theme.Shadow, progress float32) []style.BoxShadow {
	if progress <= 0 || len(shadows) == 0 {
		return nil
	}
	out := make([]style.BoxShadow, len(shadows))
	for i, sh := range shadows {
		out[i] = style.BoxShadow{
			X: sh.X, Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread,
			Color: sh.Color.Alpha(progress), Inset: sh.Inset,
		}
	}
	return out
}

// sinCos returns the sine and cosine of angle degrees, for the rotated
// points of the glyphs.
func sinCos(angle float32) (sin, cos float32) {
	s, c := math.Sincos(float64(angle) * math.Pi / 180)
	return float32(s), float32(c)
}

// scale applies the host's text scale to a DIP metric.
func scale(dip float32) float32 { return theme.Scale(dip) }

func layoutChanged(a, b ui.Rect) bool {
	for _, delta := range [...]float32{a.X - b.X, a.Y - b.Y, a.W - b.W, a.H - b.H} {
		if delta < -0.5 || delta > 0.5 {
			return true
		}
	}
	return false
}

// hairline is one device-independent pixel.
const hairline = theme.Hairline
