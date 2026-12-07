package mygoui

import (
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PanelSide selects the edge of a ResizablePanel that carries its handle.
// Start and end follow the layout direction.
type PanelSide uint8

const (
	PanelEnd PanelSide = iota
	PanelStart
	PanelTop
	PanelBottom
)

// ResizablePanelOptions configures a panel resized from one edge. Size, Min
// and Max are DIPs along the resized axis before the text scale; Size is
// always shown within [Min, Max], and a nonpositive Max sets no upper bound.
// A nil Size is kept by the panel. A non-nil Collapsed makes the panel
// collapsible. Label names the handle and defaults to the locale's Resize.
//
// Shown, when set, tracks the panel's animated pixel size along the resized
// axis (after text scale), for layout beside the panel that follows the motion.
type ResizablePanelOptions struct {
	Label            string
	Side             PanelSide
	Size             *ui.Signal[float32]
	Min, Max         float32
	MaxFunc          func() float32
	Collapsed        *ui.Signal[bool]
	OnResize         func(size float32)
	OnCollapseChange func(collapsed bool)
	Shown            *ui.Signal[float32]
	// Border colours the hairline on the edge at rest; zero uses the
	// theme's Border.
	Border     s.Color
	BorderFunc func() s.Color
}

const (
	resizablePanelHit  = 8
	resizablePanelStep = 16
	resizablePanelPage = 4 * resizablePanelStep
)

// resizablePanel resolves the panel options and reactive state.
type resizablePanel struct {
	o        ResizablePanelOptions
	size     *ui.Signal[float32]
	dragging *ui.Signal[bool]
	held     bool
	start    float32
	raw      float32
	lastWin  ui.Point
}

func (p *resizablePanel) maxBound() float32 {
	if p.o.MaxFunc != nil {
		return p.o.MaxFunc()
	}
	return p.o.Max
}

func (p *resizablePanel) clamp(v float32) float32 {
	v = max(v, p.o.Min)
	if m := p.maxBound(); m > 0 {
		v = min(v, max(m, p.o.Min))
	}
	return v
}

func (p *resizablePanel) collapsed() bool {
	return p.o.Collapsed != nil && p.o.Collapsed.Get()
}

func (p *resizablePanel) collapsedPeek() bool {
	return p.o.Collapsed != nil && p.o.Collapsed.Peek()
}

func (p *resizablePanel) resize(v float32) {
	v = p.clamp(v)
	if v == p.size.Peek() {
		return
	}
	p.size.Set(v)
	if p.o.OnResize != nil {
		p.o.OnResize(v)
	}
}

func (p *resizablePanel) collapse(collapsed bool) {
	if p.o.Collapsed == nil || p.o.Collapsed.Peek() == collapsed {
		return
	}
	p.o.Collapsed.Set(collapsed)
	if p.o.OnCollapseChange != nil {
		p.o.OnCollapseChange(collapsed)
	}
}

// step moves the edge from the keyboard; growing a collapsed panel expands it.
func (p *resizablePanel) step(delta float32) {
	if p.collapsedPeek() {
		if delta > 0 {
			p.collapse(false)
		}
		return
	}
	p.resize(p.clamp(p.size.Peek()) + delta)
}

// drag follows the pointer by delta. Below half of Min a collapsible panel
// collapses and keeps the size it had before the drag.
func (p *resizablePanel) drag(delta float32) {
	if !p.held {
		return
	}
	if !p.dragging.Peek() {
		shown := p.clamp(p.size.Peek())
		p.dragging.Set(true)
		p.start, p.raw = shown, shown
		if p.collapsedPeek() {
			p.raw = 0
		}
	}
	if delta == 0 {
		return
	}
	p.raw += delta
	if p.o.Collapsed != nil && p.raw < p.o.Min/2 {
		p.collapse(true)
		p.resize(p.start)
		return
	}
	p.collapse(false)
	p.resize(p.raw)
}

// ResizablePanel sizes body along one axis and lets the user move the edge
// on Side by pointer or keyboard: arrows step 16 DIPs, PageUp and PageDown
// 64, Home goes to Min and End to Max, if there is one; on a collapsible
// panel Enter or a double click toggles it. The cross axis stretches to the
// parent.
func ResizablePanel(o ResizablePanelOptions, body func()) ui.Element {
	c := ui.Current()
	size := o.Size
	if size == nil {
		size = ui.NewSignal[float32](0)
	}
	dragging := ui.NewSignal(false)
	p := &resizablePanel{o: o, size: size, dragging: dragging}

	vertical := o.Side == PanelTop || o.Side == PanelBottom
	isFar := func() bool {
		if vertical {
			return o.Side == PanelBottom
		}
		return (o.Side == PanelEnd) != (c.Direction() == ui.RightToLeft)
	}
	leading := o.Side == PanelStart || o.Side == PanelTop

	m := theme.Motion()
	anim := ui.Animation{Duration: m.Reveal, Ease: m.Ease}
	initial := theme.Scale(p.clamp(size.Peek()))
	if p.collapsedPeek() {
		initial = 0
	}
	shown := ui.NewAnimated(initial, anim)
	type panelTarget struct {
		size float32
		drag bool
	}
	first := true
	ui.Watch(func() panelTarget {
		sz := size.Get()
		col := p.collapsed()
		drag := dragging.Get()
		_ = p.maxBound()
		target := theme.Scale(p.clamp(sz))
		if col {
			target = 0
		}
		return panelTarget{size: target, drag: drag}
	}, func(next, _ panelTarget) {
		if first {
			first = false
			shown.Jump(next.size)
			return
		}
		if next.drag {
			shown.Jump(next.size)
		} else {
			shown.Animate(next.size, anim)
		}
	})
	if o.Shown != nil {
		ui.Watch(shown.Get, func(next, _ float32) { o.Shown.Set(next) })
	}

	attrs := []s.Attr{s.NoShrink(true), s.AlignSelf(s.Stretch), s.ZIndex(1)}
	if leading && !vertical {
		attrs = append(attrs, s.Direction(s.Horizontal))
	}
	if vertical {
		attrs = append(attrs, s.Height(shown.Get))
	} else {
		attrs = append(attrs, s.Width(shown.Get))
	}
	root := ui.Box().Style(attrs...)

	root.Children(func() {
		if leading {
			p.handle(vertical, isFar, true)
		}
		content := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip))
		content.Children(func() {
			ui.Show(func() bool { return !p.collapsed() || shown.Get() > 0 }, body)
		})
		if !leading {
			p.handle(vertical, isFar, false)
		}
	})
	return root
}

// handle builds the splitter straddling the panel's edge and applies its
// pointer and keyboard input. A leading handle is in the flow before the
// content, taking no room and painting above it; another is absolute.
func (p *resizablePanel) handle(vertical bool, isFar func() bool, leading bool) {
	c := ui.Current()
	label := p.o.Label
	if label == "" {
		label = locale.M().Resize
	}
	const out = -resizablePanelHit / 2
	hovered := ui.NewSignal(false)

	h := ui.Box().Focusable().FocusRing(false).
		Role(ui.RoleSplitter).Label(label).
		Range(float64(p.o.Min), float64(max(p.maxBound(), p.size.Peek())), func() float64 { return float64(p.size.Get()) }).
		Step(resizablePanelStep)
	if p.o.MaxFunc != nil {
		ui.Effect(func() {
			m := p.o.MaxFunc()
			h.Range(float64(p.o.Min), float64(max(m, p.size.Get())), func() float64 { return float64(p.size.Get()) })
		})
	}

	var base []s.Attr
	if vertical {
		h.Orientation(ui.Horizontal)
		base = append(base, s.Height(resizablePanelHit), s.Cursor(s.CursorResizeNS))
	} else {
		h.Orientation(ui.Vertical)
		base = append(base, s.Width(resizablePanelHit), s.Cursor(s.CursorResizeEW))
	}
	switch {
	case leading && vertical:
		base = append(base, s.Position(s.Sticky), s.NoShrink(true), s.Width(s.Fill), s.Margin(out, 0))
	case leading:
		base = append(base, s.Position(s.Sticky), s.NoShrink(true), s.AlignSelf(s.Stretch), s.Margin(0, out))
	case vertical:
		base = append(base, s.Dynamic(func() s.Attr {
			if isFar() {
				return s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(out))
			}
			return s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(out))
		}))
	default:
		base = append(base, s.Dynamic(func() s.Attr {
			if isFar() {
				return s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(out))
			}
			return s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(out))
		}))
	}
	h = h.Style(base...)

	if p.o.Collapsed != nil {
		h.Expanded(func() bool { return !p.collapsed() })
	}

	h.OnHover(func(in bool) { hovered.Set(in) })
	h.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			if ev.Clicks == 2 && p.o.Collapsed != nil {
				p.collapse(!p.collapsedPeek())
				p.held = false
				p.dragging.Set(false)
				return
			}
			p.held = true
			p.lastWin = ev.Window
			shown := p.clamp(p.size.Peek())
			p.dragging.Set(true)
			p.start, p.raw = shown, shown
			if p.collapsedPeek() {
				p.raw = 0
			}
		case ui.PointerMove:
			if !p.held {
				return
			}
			delta := ev.Window.X - p.lastWin.X
			if vertical {
				delta = ev.Window.Y - p.lastWin.Y
			}
			p.lastWin = ev.Window
			if !isFar() {
				delta = -delta
			}
			p.drag(delta / theme.TextScaleFor(c))
		case ui.PointerRelease, ui.PointerCancel:
			p.held = false
			p.dragging.Set(false)
		}
	})

	stepForKey := func(positive bool) {
		d := float32(resizablePanelStep)
		if !positive {
			d = -d
		}
		if !isFar() {
			d = -d
		}
		p.step(d)
	}
	if vertical {
		h.OnShortcut(0, ui.KeyDown, func() { stepForKey(true) })
		h.OnShortcut(0, ui.KeyUp, func() { stepForKey(false) })
	} else {
		h.OnShortcut(0, ui.KeyRight, func() { stepForKey(true) })
		h.OnShortcut(0, ui.KeyLeft, func() { stepForKey(false) })
	}
	h.OnShortcut(0, ui.KeyPageUp, func() { p.step(resizablePanelPage) })
	h.OnShortcut(0, ui.KeyPageDown, func() { p.step(-resizablePanelPage) })
	h.OnShortcut(0, ui.KeyHome, func() { p.step(p.o.Min - p.size.Peek()) })
	h.OnShortcut(0, ui.KeyEnd, func() {
		if m := p.maxBound(); m > 0 {
			p.step(m - p.size.Peek())
		}
	})
	if p.o.Collapsed != nil {
		h.OnShortcut(0, ui.KeyEnter, func() { p.collapse(!p.collapsedPeek()) })
	}

	lineColor := ui.AnimateColorTo(func() s.Color {
		t := theme.ColorsFor(c)
		rest := p.o.Border
		if p.o.BorderFunc != nil {
			rest = p.o.BorderFunc()
		}
		if rest.A == 0 {
			rest = t.Border
		}
		if hovered.Get() || p.dragging.Get() || h.FocusVisible() {
			return t.Ring
		}
		return rest
	}, ui.Animation{Duration: theme.Motion().State, Ease: theme.Motion().Ease})

	ui.Effect(func() {
		_ = lineColor.Get()
		_ = isFar()
		_ = hovered.Get()
		_ = p.dragging.Get()
		_ = h.FocusVisible()
		h.Repaint()
	})

	h.Draw(func(pt *ui.Painter, r ui.Rect) {
		pointer := p.dragging.Peek() || hovered.Peek()
		focusVis := h.FocusVisible()
		color := lineColor.Peek()
		thick, at := float32(theme.Hairline), float32(0)
		switch {
		case pointer || focusVis:
			thick, at = 2, -1
			if pointer {
				// Show ring at once for active pointer feedback.
				t := theme.ColorsFor(c)
				color = t.Ring
			}
		case isFar():
			at = -theme.Hairline
		}
		if vertical {
			pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H/2 + at, W: r.W, H: thick}, color, 0)
			return
		}
		pt.Fill(ui.Rect{X: r.X + r.W/2 + at, Y: r.Y, W: thick, H: r.H}, color, 0)
	})
}
