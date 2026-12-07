package form

import (
	"math"
	"strconv"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RateOptions configures a star rating. Count defaults to five stars.
// AllowHalf steps by half a star; AllowClear lets a click on the current
// rating clear it. ReadOnly shows the rating without taking input.
type RateOptions struct {
	AriaLabel  string
	Count      int
	AllowHalf  bool
	AllowClear bool
	ReadOnly   bool
	Disabled   bool
	OnChange   func()
}

const (
	rateStarSize = 20
	rateStarGap  = 4
)

// Rate is a star rating of value out of Count. The pointer previews and a
// click sets the rating; the arrows step it, Page Up and Page Down move it a
// whole star, and Home and End take it to none and all.
func Rate(value *ui.Signal[float64], o RateOptions) ui.Element {
	c := ui.Current()
	count := o.Count
	if count <= 0 {
		count = 5
	}
	step := 1.0
	if o.AllowHalf {
		step = 0.5
	}
	disabled := o.Disabled || value == nil
	if value == nil {
		value = ui.NewSignal(0.0)
	}
	rtl := func() bool { return c.Direction() == ui.RightToLeft }
	size, gap := theme.Scale(rateStarSize), theme.Scale(rateStarGap)
	width := float32(count)*(size+gap) - gap

	var root ui.Element
	if o.ReadOnly {
		root = ui.Box()
	} else {
		root = ui.ButtonBase().FocusRing(false).Style(mygostyle.Cursor(mygostyle.CursorPointer))
	}
	root = style.Disabled(
		root.Style(mygostyle.Width(width), mygostyle.Height(size), mygostyle.Shrink(0)).
			Role(ui.RoleSlider).Label(o.AriaLabel),
		disabled,
	)

	hoverX := ui.NewSignal(float32(-1))
	preview := func() (float64, bool) {
		x := hoverX.Get()
		if x < 0 {
			return 0, false
		}
		return rateAt(x, size, gap, count, o.AllowHalf), true
	}

	if !o.ReadOnly && !disabled {
		set := func(v float64) {
			v = math.Min(math.Max(v, 0), float64(count))
			if v == value.Peek() {
				return
			}
			value.Set(v)
			if o.OnChange != nil {
				o.OnChange()
			}
		}
		root.OnPointerMove(func(x, _ float32) {
			if rtl() {
				x = width - x
			}
			hoverX.Set(x)
		})
		root.OnHover(func(in bool) {
			if !in {
				hoverX.Set(-1)
			}
		})
		root.OnClick(func() {
			p, ok := preview()
			switch {
			case !ok: // Enter and Space click too, without a star to choose.
			case o.AllowClear && p == value.Peek():
				set(0)
			default:
				set(p)
			}
		})
		// Snap a value off the grid before stepping from it.
		at := func() float64 { return math.Round(value.Peek()/step) * step }
		root.OnShortcut(0, ui.KeyRight, func() {
			if rtl() {
				set(at() - step)
			} else {
				set(at() + step)
			}
		})
		root.OnShortcut(0, ui.KeyUp, func() { set(at() + step) })
		root.OnShortcut(0, ui.KeyLeft, func() {
			if rtl() {
				set(at() + step)
			} else {
				set(at() - step)
			}
		})
		root.OnShortcut(0, ui.KeyDown, func() { set(at() - step) })
		root.OnShortcut(0, ui.KeyPageUp, func() { set(at() + 1) })
		root.OnShortcut(0, ui.KeyPageDown, func() { set(at() - 1) })
		root.OnShortcut(0, ui.KeyHome, func() { set(0) })
		root.OnShortcut(0, ui.KeyEnd, func() { set(float64(count)) })
		// Enter and Space would click the star under a resting pointer.
		root.OnShortcut(0, ui.KeyEnter, func() {})
		root.OnShortcut(0, ui.KeySpace, func() {})
	}

	root.Range(0, float64(count), value.Get).Step(step).
		Value(func() string {
			return strconv.FormatFloat(value.Get(), 'f', -1, 64) + " / " + strconv.Itoa(count)
		})

	stars := &rateStars{}
	anim := ui.Animation{Duration: theme.Motion().State, Ease: theme.Motion().Ease}
	starFills := make([]*ui.Animated, count)
	starTarget := func(i int) (float32, bool) {
		shown := value.Get()
		p, previewing := preview()
		if previewing {
			shown = p
		}
		shown = math.Min(math.Max(shown, 0), float64(count))
		return float32(math.Min(math.Max(shown-float64(i), 0), 1)), previewing
	}
	for i := range count {
		initFill, _ := starTarget(i)
		starFills[i] = ui.NewAnimated(initFill, anim)
		type targetKey struct {
			fill       float32
			previewing bool
		}
		ui.Watch(func() targetKey {
			f, p := starTarget(i)
			return targetKey{f, p}
		}, func(next, _ targetKey) {
			if next.previewing {
				starFills[i].Jump(next.fill)
				return
			}
			starFills[i].Animate(next.fill, anim)
		})
	}
	ui.Effect(func() {
		for _, a := range starFills {
			_ = a.Get()
		}
		_ = c.Direction()
		_ = root.FocusVisible()
		_ = theme.ColorsFor(c)
		root.Repaint()
	})
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		isRTL := rtl()
		paths := stars.at(r, count, size, gap, isRTL)
		for i := range count {
			box := paths[i].box
			star := paths[i].path
			fill := starFills[i].Peek()
			if fill < 1 {
				rateFillStar(p, star, t.Input)
			}
			if fill > 0 {
				part := box
				part.W = size * fill
				if isRTL {
					part.X = box.X + size - part.W
				}
				p.Clip(part, 0, func() { rateFillStar(p, star, t.Warning) })
			}
		}
		if root.FocusVisible() {
			p.FocusRing(r, theme.RadiusScale().SM)
		}
	})
	return root
}

type rateStars struct {
	r     ui.Rect
	rtl   bool
	paths []rateStar
}

type rateStar struct {
	box  ui.Rect
	path *ui.Path
}

// at returns the stars laid out in r, building them again only when the
// layout changed.
func (s *rateStars) at(r ui.Rect, count int, size, gap float32, rtl bool) []rateStar {
	if r == s.r && rtl == s.rtl && len(s.paths) == count {
		return s.paths
	}
	s.r, s.rtl, s.paths = r, rtl, s.paths[:0]
	for i := range count {
		box := ui.Rect{X: r.X + float32(i)*(size+gap), Y: r.Y, W: size, H: size}
		if rtl {
			box.X = r.X + r.W - size - float32(i)*(size+gap)
		}
		s.paths = append(s.paths, rateStar{box, rateStarPath(box)})
	}
	return s.paths
}

// rateAt maps a pointer offset from the first star's leading edge to the
// rating it points at.
func rateAt(x, size, gap float32, count int, half bool) float64 {
	i := min(max(int(x/(size+gap)), 0), count-1)
	if half && x-float32(i)*(size+gap) < size/2 {
		return float64(i) + 0.5
	}
	return float64(i + 1)
}

// rateFillStar fills a star and strokes it for rounded points.
func rateFillStar(p *ui.Painter, star *ui.Path, ink mygostyle.Color) {
	p.FillPath(star, ink)
	p.StrokePath(star, 1.5, ink)
}

// rateStarPath is a five-pointed star inset in box for its stroke.
func rateStarPath(box ui.Rect) *ui.Path {
	const inner = 0.47
	cx, cy := box.X+box.W/2, box.Y+box.H/2+box.H*0.04
	outer := box.W/2 - 1.5
	var p ui.Path
	for i := range 10 {
		radius := outer
		if i%2 == 1 {
			radius = outer * inner
		}
		angle := -math.Pi/2 + float64(i)*math.Pi/5
		x, y := cx+radius*float32(math.Cos(angle)), cy+radius*float32(math.Sin(angle))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}
