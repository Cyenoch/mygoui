package iconmatch

type Point struct{ X, Y int }

type gesture uint8

const (
	idle gesture = iota
	drawing
)

// Board keeps a fixed-size raster per edit, independent of pointer frequency.
type Board struct {
	Pixels    Raster
	history   []*Raster
	state     gesture
	last, pen Point
	radius    int
	ink       byte
}

func (b *Board) Drawing() bool { return b.state == drawing }

func (b *Board) save() {
	if len(b.history) == 128 {
		b.history = b.history[1:]
	}
	snapshot := b.Pixels
	b.history = append(b.history, &snapshot)
}

func (b *Board) Import(base Raster) {
	b.Cancel()
	b.save()
	b.Pixels = base
}

func (b *Board) Clear() { b.Import(Raster{}) }

func (b *Board) Undo() {
	b.state = idle
	if n := len(b.history); n > 0 {
		b.Pixels = *b.history[n-1]
		b.history = b.history[:n-1]
	}
}

func (b *Board) Cancel() {
	if b.state == drawing {
		b.Undo()
	}
}

func (b *Board) Begin(p Point, radius int, erase bool) {
	b.Cancel()
	b.save()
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
