package mygoui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// ScrollOrientation selects which axes ScrollArea scrolls along.
type ScrollOrientation uint8

const (
	ScrollVertical ScrollOrientation = iota
	ScrollHorizontal
	ScrollBoth
)

// ScrollAreaEdges reports which edges currently have additional scrolled content beyond them.
type ScrollAreaEdges struct {
	Top, Bottom, Left, Right bool
}

// ScrollAreaOptions configures ScrollArea.
type ScrollAreaOptions struct {
	Label       string
	Orientation ScrollOrientation
	FadeEdges   bool
	FadeSize    float32
	// FadeColor selects a GPU gradient overlay without an offscreen layer when
	// it resolves to the opaque color behind the view. Leave it unset for
	// images or gradients. Unset and translucent colors use a GPU ColorEffect
	// that fades the content itself, revealing the background underneath.
	FadeColor s.Color
	// FadeColorFunc dynamically supplies the opaque background color behind the
	// view when a static s.Palette.* token is insufficient. When set, it takes
	// precedence over FadeColor.
	FadeColorFunc  func() s.Color
	FollowEnd      bool
	HideScrollbars bool
	State          *ui.ScrollState
	OnEdgeChange   func(ScrollAreaEdges)
	Style          []s.Attr
}

const defaultScrollFadeSize float32 = 28

var scrollAreaFace = s.Of(
	s.MinWidth(0), s.MinHeight(0),
)

func scrollOverflowFor(orientation ScrollOrientation) (overflow s.OverflowMode, vertical, horizontal bool) {
	switch orientation {
	case ScrollHorizontal:
		return s.ScrollX, false, true
	case ScrollBoth:
		return s.ScrollBoth, true, true
	default:
		return s.Scroll, true, false
	}
}

func fadeStops(color s.Color) []ui.GradientStop {
	stops := make([]ui.GradientStop, 9)
	for i := range stops {
		t := float32(i) / 8
		stops[i] = ui.GradientStop{At: t, Color: color.Alpha(1 - t*t*(3-2*t))}
	}
	return stops
}

func drawScrollFade(p *ui.Painter, r ui.Rect, depths [4]float32, stops []ui.GradientStop) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	// Size publishes after paint. DrawOver already sees the resized box.
	depths[0], depths[1] = min(depths[0], r.H/2), min(depths[1], r.H/2)
	depths[2], depths[3] = min(depths[2], r.W/2), min(depths[3], r.W/2)
	bands := [4]ui.Rect{
		{X: r.X, Y: r.Y, W: r.W, H: depths[0]},
		{X: r.X, Y: r.Y + r.H - depths[1], W: r.W, H: depths[1]},
		{X: r.X, Y: r.Y, W: depths[2], H: r.H},
		{X: r.X + r.W - depths[3], Y: r.Y, W: depths[3], H: r.H},
	}
	for i, angle := range [...]float32{180, 0, 90, 270} {
		if depths[i] > 0 {
			p.FillGradient(bands[i], ui.LinearGradient{Angle: angle, Stops: stops}, 0)
		}
	}
}

var fadeShader = shader.MustCompile(`package main
var Depth vec4
func ramp(distance float, depth float) float {
	if depth <= 0.0 { return 1.0 }
	return smoothstep(0.0, depth, distance)
}
func ColorEffect(pos vec2, color vec4) vec4 {
	size := rectSize()
	d := min(Depth, size.yyxx * 0.5)
	a := ramp(pos.y, d.x) * ramp(size.y-pos.y, d.y) *
		ramp(pos.x, d.z) * ramp(size.x-pos.x, d.w)
	return color * a
}`)

var fadeUniform = fadeShader.Uniform("Depth")

func scrollFade(el ui.Element, background func() s.Color, measure func() [4]float32) {
	theme := currentTheme()
	type fade struct {
		color  s.Color
		depths [4]float32
	}
	var depths [4]float32
	var values *shader.Values
	ui.Watch(func() fade {
		color := theme().Resolve(background())
		if color.A < 255 {
			color = s.Transparent
		}
		return fade{color, measure()}
	}, func(next, prev fade) {
		depths = next.depths
		if next.color != prev.color {
			if next.color.A == 255 {
				stops := fadeStops(next.color)
				el.DrawOver(func(p *ui.Painter, r ui.Rect) { drawScrollFade(p, r, depths, stops) })
			} else if prev.color.A == 255 {
				el.DrawOver(nil)
			}
		}
		if next.color.A < 255 && depths != [4]float32{} {
			if values == nil {
				values = fadeShader.NewValues()
				el.Effect(fadeShader.Effect(shader.Options{Values: values}))
			}
			values.Vec4(fadeUniform, depths[0], depths[1], depths[2], depths[3])
		} else if values != nil {
			el.Effect(nil)
			values = nil
		}
		el.Repaint()
	})
}

// ScrollArea builds a scroll container with overlay scrollbars and optional
// edge fades proportional to the remaining scroll distance. FadeEdges defaults
// to 28 DIPs. A positive FadeSize also enables fading on its own.
func ScrollArea(options ScrollAreaOptions, content func()) ui.Element {
	bg := options.FadeColorFunc
	if bg == nil {
		bg = func() s.Color { return options.FadeColor }
	}
	return scrollArea(options, bg, content)
}

func scrollArea(options ScrollAreaOptions, background func() s.Color, content func()) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()
	overflow, vertical, horizontal := scrollOverflowFor(options.Orientation)

	el := ui.ScrollView().BaseStyle(scrollAreaFace, s.Overflow(overflow)).Style(options.Style...)
	if options.Label != "" {
		el.Label(options.Label)
	}
	if options.FollowEnd {
		el.FollowEnd()
	}
	if options.HideScrollbars {
		el.Scrollbars(false)
	} else {
		el.ScrollbarAxes(horizontal, vertical)
		ui.Effect(func() {
			window.Theme()
			t := tokens()
			el.ScrollbarStyle(ui.ScrollbarStyle{
				TrackWidth: 11,
				ThumbWidth: 5,
				Radius:     999,
				MinLength:  28,
				Thumb:      t.Foreground.Alpha(.28),
				Hover:      t.Foreground.Alpha(.48),
				Active:     t.Foreground.Alpha(.62),
			})
		})
	}

	fadeDepth := options.FadeSize
	if fadeDepth <= 0 && options.FadeEdges {
		fadeDepth = defaultScrollFadeSize
	}

	state := options.State
	if state == nil && (fadeDepth > 0 || options.OnEdgeChange != nil) {
		state = ui.NewScrollState()
	}
	if state != nil {
		el.TrackScroll(state)
	}

	if options.OnEdgeChange != nil {
		ui.Watch(func() ScrollAreaEdges {
			x, y := state.X(), state.Y()
			return ScrollAreaEdges{
				Top: vertical && y > 0.5, Bottom: vertical && state.MaxY()-y > 0.5,
				Left: horizontal && x > 0.5, Right: horizontal && state.MaxX()-x > 0.5,
			}
		}, func(edges, _ ScrollAreaEdges) { options.OnEdgeChange(edges) })
	}
	if fadeDepth > 0 {
		// DrawOver runs after the thumbs. Keep their ends clear of the
		// strongest part of the fade without changing the content box.
		if !options.HideScrollbars {
			inset := min(float32(10), fadeDepth/2)
			switch options.Orientation {
			case ScrollHorizontal:
				el.ScrollbarInsets(s.Pad(0, inset))
			case ScrollVertical:
				el.ScrollbarInsets(s.Pad(inset, 0))
			case ScrollBoth:
				el.ScrollbarInsets(s.Pad(inset))
			}
		}
		scrollFade(el, background, scrollFadeDepths(el, state, fadeDepth, vertical, horizontal))
	}

	if content != nil {
		el.Children(content)
	}
	return el
}

func scrollFadeDepths(el ui.Element, state *ui.ScrollState, fadeDepth float32, vertical, horizontal bool) func() [4]float32 {
	size := el.Size()
	depth := func(distance, span float32) float32 {
		d := min(fadeDepth, span/2, float32(math.Round(float64(distance)*2))/2)
		if d <= 0.5 {
			return 0
		}
		return d
	}
	return func() [4]float32 {
		b := size.Get()
		var d [4]float32
		if vertical {
			y := state.Y()
			d[0], d[1] = depth(y, b.Height), depth(state.MaxY()-y, b.Height)
		}
		if horizontal {
			x := state.X()
			d[2], d[3] = depth(x, b.Width), depth(state.MaxX()-x, b.Width)
		}
		return d
	}
}

// FadeScrollEdges adds ScrollArea's vertical overlay to a self-scrolling
// viewport such as a GridView or List. The background must be opaque.
// It owns the element's scroll tracking and DrawOver slot.
func FadeScrollEdges(el ui.Element, background func() s.Color) {
	state := ui.NewScrollState()
	el.TrackScroll(state).ScrollbarInsets(s.Pad(10, 0))
	scrollFade(el, background, scrollFadeDepths(el, state, defaultScrollFadeSize, true, false))
}
