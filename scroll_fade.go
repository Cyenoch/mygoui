package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/fx"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollFadeMode selects a native edge treatment.
type ScrollFadeMode uint8

const (
	ShadowFade ScrollFadeMode = iota
	SurfaceFade
	// MaskFade fades the viewport and its descendants to transparency.
	MaskFade
)

// ScrollFadeEdges selects physical viewport edges; zero enables every edge.
type ScrollFadeEdges uint8

const (
	FadeTop ScrollFadeEdges = 1 << iota
	FadeRight
	FadeBottom
	FadeLeft
)

// ScrollFadeOptions customizes an edge fade independently of scrolling.
// SurfaceFade requires the actual opaque surface: SurfaceFunc takes precedence
// over Surface when non-nil, and every returned color must have alpha 255.
// Color customizes a shadow. MaskFade uses a subtree effect and needs neither
// Surface nor Color.
type ScrollFadeOptions struct {
	Mode        ScrollFadeMode
	Edges       ScrollFadeEdges
	Size        float32
	Surface     s.Color
	SurfaceFunc func() s.Color
	Color       s.Color
}

// ScrollFade decorates any native viewport tracking state, including existing
// application scroll views. It preserves native hit testing and adds no timer.
// MaskFade uses an effect on the viewport, replacing any existing effect.
// Without a GPU, or for a viewport above MyGo's 8192-pixel effect layer, the
// shadow stands in for the mask. Embedded web views do not show through it.
func ScrollFade(viewport ui.Element, state *ui.ScrollState, o ScrollFadeOptions) ui.Element {
	return scrollFadeWithMask(viewport, state, o, false, true)
}

func scrollFadeWithMask(viewport ui.Element, state *ui.ScrollState, o ScrollFadeOptions, forced, scrollX bool) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("mygoui.ScrollFade: nil scroll state")
	}
	if o.Mode != ShadowFade && o.Mode != SurfaceFade && o.Mode != MaskFade {
		panic("mygoui.ScrollFade: unsupported mode")
	}
	depth := o.Size
	if depth <= 0 {
		depth = theme.Effects().FadeEdge
	}
	edges := o.Edges
	if edges == 0 {
		edges = FadeTop | FadeRight | FadeBottom | FadeLeft
	}
	surfaceOf := func() s.Color {
		col := o.Surface
		if o.SurfaceFunc != nil {
			col = o.SurfaceFunc()
		}
		if o.Mode == SurfaceFade && col.A != 255 {
			panic("mygoui.ScrollFade: SurfaceFade requires an opaque surface")
		}
		return col
	}
	if o.Mode == SurfaceFade {
		_ = surfaceOf()
	}

	var snap scrollSnapshot
	updateSnap := func() {
		x, y, maxX, maxY := state.X(), state.Y(), state.MaxX(), state.MaxY()
		rtl := c.Direction() == ui.RightToLeft
		ink := o.Color
		switch {
		case o.Mode == SurfaceFade:
			ink = surfaceOf()
		case ink.A == 0 || o.Mode == MaskFade:
			ink = theme.ColorsFor(c).Foreground.Alpha(0.18)
		}
		snap = scrollSnapshot{x: x, y: y, maxX: maxX, maxY: maxY, scrollX: scrollX, rtl: rtl, ink: ink}
	}

	if o.Mode == MaskFade {
		mask := &scrollMask{snap: &snap, depth: depth, edges: edges, forced: forced}
		layer := scrollEdgeLayer(viewport, c, state, scrollX, func(p *ui.Painter, r ui.Rect) {
			if !mask.runs(p, r) {
				paintScrollEdges(p, r, &snap, depth, edges)
			}
		})
		ui.Effect(func() {
			updateSnap()
			viewport.Repaint()
			layer.Repaint()
		})
		return viewport.Effect(mask)
	}

	layer := scrollEdgeLayer(viewport, c, state, scrollX, func(p *ui.Painter, r ui.Rect) {
		paintScrollEdges(p, r, &snap, depth, edges)
	})
	ui.Effect(func() {
		updateSnap()
		layer.Repaint()
	})
	return viewport
}

// scrollEdgeLayer draws over the viewport's content inside its clip, before its
// border and native scrollbars, tracking the scroll offset so it stays pinned
// to the viewport box.
func scrollEdgeLayer(viewport ui.Element, c *ui.Context, state *ui.ScrollState, scrollX bool, draw func(*ui.Painter, ui.Rect)) ui.Element {
	var layer ui.Element
	viewport.Children(func() {
		layer = ui.Box().Key(scrollFadeLayerKey{}).Style(
			s.Position(s.Absolute),
			s.Width(s.Percent(100)),
			s.Height(s.Percent(100)),
			s.Dynamic(func() s.Attr {
				x, y := scrollOffsets(&scrollSnapshot{
					x: state.X(), y: state.Y(), maxX: state.MaxX(), maxY: state.MaxY(),
					scrollX: scrollX, rtl: c.Direction() == ui.RightToLeft,
				})
				return s.Of(s.Left(x), s.Top(y))
			}),
		).PassThrough(true).Role(ui.RoleNone).Draw(draw)
	})
	return layer
}

type scrollSnapshot struct {
	x, y, maxX, maxY float32
	scrollX, rtl     bool
	ink              s.Color
}

// paintScrollEdges overlays an ink gradient on each selected edge that still
// has content scrolled beyond it.
func paintScrollEdges(p *ui.Painter, r ui.Rect, snap *scrollSnapshot, depth float32, edges ScrollFadeEdges) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	x, y := scrollOffsets(snap)
	w, h := min(depth, r.W/2), min(depth, r.H/2)
	strength := func(edge ScrollFadeEdges, remaining, length float32) float32 {
		if edges&edge == 0 || remaining <= 0 {
			return 0
		}
		return min(1, remaining/length)
	}
	fx.PaintEdges(p, r, [4]float32{fx.Top: h, fx.Right: w, fx.Bottom: h, fx.Left: w}, [4]float32{
		fx.Top: strength(FadeTop, y, h), fx.Right: strength(FadeRight, snap.maxX-x, w),
		fx.Bottom: strength(FadeBottom, snap.maxY-y, h), fx.Left: strength(FadeLeft, x, w),
	}, snap.ink)
}

// scrollOffsets returns the clamped physical offsets from the left and top.
func scrollOffsets(snap *scrollSnapshot) (x, y float32) {
	y = max(0, min(snap.y, snap.maxY))
	if !snap.scrollX {
		return 0, y
	}
	x = max(0, min(snap.x, snap.maxX))
	if snap.rtl {
		x = snap.maxX - x
	}
	return x, y
}

type scrollFadeLayerKey struct{}

type scrollMask struct {
	snap   *scrollSnapshot
	shader fx.Mask
	depth  float32
	edges  ScrollFadeEdges
	// forced makes a headless frame run the shader, for tests.
	forced bool
}

// gpu reports whether the frame runs shaders: without a GPU MyGo would
// interpret the mask per pixel.
func (m *scrollMask) gpu(p *ui.Painter) bool { return m.forced || p.Accelerated() }

// runs reports whether the mask shader draws the viewport box in this
// frame. Above the layer limit MyGo paints the viewport without its effect.
func (m *scrollMask) runs(p *ui.Painter, box ui.Rect) bool {
	return m.gpu(p) && fx.Fits(box, p.Scale())
}

func (m *scrollMask) EffectMargin() ui.Point { return ui.Point{} }

// PaintEffect runs the shader only where it can change something: the
// content otherwise holds ScrollFade's shadow layer and is drawn as it is.
func (m *scrollMask) PaintEffect(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point) {
	x, y := scrollOffsets(m.snap)
	length := func(edge ScrollFadeEdges, remaining float32) float32 {
		if m.edges&edge == 0 {
			return 0
		}
		return max(0, min(m.depth, remaining))
	}
	top, right := length(FadeTop, y), length(FadeRight, m.snap.maxX-x)
	bottom, left := length(FadeBottom, m.snap.maxY-y), length(FadeLeft, x)
	faded := top > 0 || right > 0 || bottom > 0 || left > 0
	if faded && m.gpu(p) {
		m.paintMask(p, box, content, inset, top, right, bottom, left)
		return
	}
	fx.Plain(p, box, content, inset)
}

func (m *scrollMask) paintMask(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point, top, right, bottom, left float32) {
	m.shader.Paint(p, box, content, inset, [4]float32{fx.Top: top, fx.Right: right, fx.Bottom: bottom, fx.Left: left})
}

// ScrollAxis selects the axes of a native scroll area.
type ScrollAxis uint8

const (
	ScrollVertical ScrollAxis = iota
	ScrollHorizontal
	ScrollBoth
)

// ScrollAreaOptions configures a scroll viewport with native scrollbars.
type ScrollAreaOptions struct {
	Axis   ScrollAxis
	Height float32
	Label  string
	Fade   *ScrollFadeOptions
}

// ScrollArea retains native scrolling, focus, wheel and scrollbar behavior.
func ScrollArea(state *ui.ScrollState, o ScrollAreaOptions, body func()) ui.Element {
	if state == nil {
		panic("mygoui.ScrollArea: nil scroll state")
	}
	attrs := []s.Attr{s.MinWidth(0), s.MinHeight(0)}
	if o.Height > 0 {
		attrs = append(attrs, s.Height(o.Height))
	}
	var e ui.Element
	switch o.Axis {
	case ScrollHorizontal:
		e = ui.ScrollView().Style(append([]s.Attr{s.Direction(s.Horizontal), s.Overflow(s.ScrollX)}, attrs...)...)
	case ScrollBoth:
		e = ui.ScrollView().Style(append([]s.Attr{s.Overflow(s.ScrollBoth)}, attrs...)...)
	case ScrollVertical:
		e = ui.ScrollView().Style(attrs...)
	default:
		panic("mygoui.ScrollArea: unsupported scroll axis")
	}
	e = e.TrackScroll(state).Label(o.Label).FocusRing(true)
	e.Children(body)
	if o.Fade != nil {
		fade := *o.Fade
		if fade.Edges == 0 {
			switch o.Axis {
			case ScrollVertical:
				fade.Edges = FadeTop | FadeBottom
			case ScrollHorizontal:
				fade.Edges = FadeLeft | FadeRight
			}
		}
		e = scrollFadeWithMask(e, state, fade, false, o.Axis != ScrollVertical)
	}
	return e
}
