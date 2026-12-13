package mygoui

import (
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollShadowOrientation selects the scroll axis; vertical is the default.
type ScrollShadowOrientation uint8

const (
	ScrollShadowVertical ScrollShadowOrientation = iota
	ScrollShadowHorizontal
)

// ScrollShadowOptions describes an opaque scrolling surface. The edge fade
// is painted in Surface, which should be the actual opaque background.
// ScrollArea with MaskFade instead fades content to transparency.
type ScrollShadowOptions struct {
	Orientation ScrollShadowOrientation
	Surface     style.Color
	Size        float32
	Height      float32
	Label       string
}

// ScrollShadow wraps caller-owned content in a native scroll viewport and
// fades both edges in proportion to the remaining scroll distance.
func ScrollShadow(s *ui.ScrollState, o ScrollShadowOptions, body func()) ui.Element {
	if s == nil {
		panic("mygoui.ScrollShadow: nil scroll state")
	}
	surface := o.Surface
	if surface.A == 0 {
		surface = theme.Colors().Background
	}
	depth := o.Size
	if depth <= 0 {
		depth = theme.Effects().FadeEdge
	}
	attrs := []style.Attr{style.MinHeight(0), style.Background(surface)}
	if o.Height > 0 {
		attrs = append(attrs, style.Height(o.Height))
	}
	var e ui.Element
	edges, scrollX := FadeTop|FadeBottom, false
	if o.Orientation == ScrollShadowHorizontal {
		e = ui.ScrollView().Style(append([]style.Attr{style.Direction(style.Horizontal), style.Overflow(style.ScrollX)}, attrs...)...).TrackScroll(s)
		edges, scrollX = FadeLeft|FadeRight, true
	} else {
		e = ui.ScrollView().Style(attrs...).TrackScroll(s)
	}
	e = e.Label(o.Label)
	e.Children(body)
	return scrollFadeWithMask(e, s, ScrollFadeOptions{Mode: SurfaceFade, Edges: edges, Surface: surface, Size: depth}, false, scrollX)
}
