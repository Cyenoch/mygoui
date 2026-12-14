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
	FadeColor      s.Color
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
	a := ramp(pos.y, Depth.x) * ramp(size.y-pos.y, Depth.y) *
		ramp(pos.x, Depth.z) * ramp(size.x-pos.x, Depth.w)
	return color * a
}`)

var fadeUniform = fadeShader.Uniform("Depth")

func scrollFade(el ui.Element, background func() s.Color, measure func() [4]float32) {
	window := ui.Current()
	var depths [4]float32
	var values *shader.Values
	ui.Watch(func() s.Color {
		color := background()
		if window.Theme().Resolve(color).A < 255 {
			return s.Transparent
		}
		// Keep palette references in the stops so the painter resolves them
		// in the current local ThemeScope, including after a scope change.
		return color
	}, func(color, prev s.Color) {
		if color.A == 255 {
			if values != nil {
				el.Effect(nil)
				values = nil
			}
			stops := fadeStops(color)
			el.DrawOver(func(p *ui.Painter, r ui.Rect) { drawScrollFade(p, r, depths, stops) })
			return
		}
		if prev.A == 255 {
			el.DrawOver(nil)
		}
		values = fadeShader.NewValues()
		values.Vec4(fadeUniform, depths[0], depths[1], depths[2], depths[3])
		el.Effect(fadeShader.Effect(shader.Options{Values: values}))
	})
	ui.Watch(measure, func(d, _ [4]float32) {
		depths = d
		if values != nil {
			values.Vec4(fadeUniform, d[0], d[1], d[2], d[3])
		}
		el.Repaint()
	})
}

// ScrollArea builds a scroll container with overlay scrollbars and optional
// edge fades proportional to the remaining scroll distance. FadeEdges defaults
// to 28 DIPs. A positive FadeSize also enables fading on its own.
func ScrollArea(options ScrollAreaOptions, content func()) ui.Element {
	return scrollArea(options, func() s.Color { return options.FadeColor }, content)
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
		size := el.Size()
		depth := func(distance, span float32) float32 {
			d := min(fadeDepth, span/2, float32(math.Round(float64(distance)*2))/2)
			if d <= 0.5 {
				return 0
			}
			return d
		}
		scrollFade(el, background, func() [4]float32 {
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
		})
	}

	if content != nil {
		el.Children(content)
	}
	return el
}
