package iconmatch

import (
	"github.com/Cyenoch/mygostack/history"
	"github.com/egoist/mygo/ui"
)

type Point struct{ X, Y int }

type gesture uint8

const (
	idle gesture = iota
	drawing
)

// Board draws into a mutable preview and commits only completed edits.
type Board struct {
	Pixels    Raster
	edits     *history.Stack[*Raster]
	state     gesture
	last, pen Point
	radius    int
	ink       byte
}

func (b *Board) Drawing() bool { return b.state == drawing }

func (b *Board) timeline() *history.Stack[*Raster] {
	if b.edits == nil {
		// Copy pixels at the stack boundary, so growing the timeline moves only pointers.
		b.edits = history.WithClone(func(src *Raster) *Raster {
			snapshot := *src
			return &snapshot
		}).NewStack(&b.Pixels, history.WithLimit(128))
	}
	return b.edits
}

func (b *Board) CanUndoSignal() ui.Reader[bool] { return b.timeline().CanUndoSignal() }
func (b *Board) CanRedoSignal() ui.Reader[bool] { return b.timeline().CanRedoSignal() }

func (b *Board) Import(base Raster) {
	b.timeline()
	b.state = idle
	b.Pixels = base
	b.edits.Push(&b.Pixels)
}

func (b *Board) Clear() { b.Import(Raster{}) }

func (b *Board) restore() {
	b.state = idle
	// Copy the read-only snapshot directly into the preview, avoiding an intermediate clone.
	b.Pixels = *b.edits.StateSignal().Peek()
}

func (b *Board) Undo() {
	if b.Drawing() || b.timeline().Undo() {
		b.restore()
	}
}

func (b *Board) Redo() {
	if b.timeline().Redo() {
		b.restore()
	}
}

func (b *Board) Cancel() {
	if b.Drawing() {
		b.restore()
	}
}

func (b *Board) Begin(p Point, radius int, erase bool) {
	b.Cancel()
	b.timeline()
	b.state = drawing
	b.radius, b.ink = radius, 255
	if erase {
		b.ink = 0
	}
	b.pen, b.last = p, p
	b.line(p)
}

func (b *Board) Move(p Point) bool {
	if b.state != drawing || p == b.last {
		return false
	}
	// Smooth dense samples, keeping the corners of sparse polylines.
	if max(abs(p.X-b.last.X), abs(p.Y-b.last.Y)) > b.radius {
		b.line(b.last)
	}
	b.line(Point{(p.X + b.last.X) / 2, (p.Y + b.last.Y) / 2})
	b.last = p
	return true
}

func (b *Board) End(p Point) {
	if b.state == drawing {
		b.line(b.last)
		b.line(p)
		b.state = idle
		b.edits.Push(&b.Pixels)
	}
}

func abs(n int) int { return max(n, -n) }

func (b *Board) line(p Point) {
	dx, dy := p.X-b.pen.X, p.Y-b.pen.Y
	steps := max(1, abs(dx), abs(dy))
	r := b.radius
	for k := 1; k <= steps; k++ {
		x, y := b.pen.X+dx*k/steps, b.pen.Y+dy*k/steps
		for j := max(0, y-r); j <= min(Side-1, y+r); j++ {
			for i := max(0, x-r); i <= min(Side-1, x+r); i++ {
				if (i-x)*(i-x)+(j-y)*(j-y) <= r*r {
					b.Pixels[j*Side+i] = b.ink
				}
			}
		}
	}
	b.pen = p
}
