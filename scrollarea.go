package mygoui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	Label          string
	Orientation    ScrollOrientation
	FadeEdges      bool
	FadeSize       float32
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

func edgeMaskLayer(angle, startFade, endFade, span float32) (ui.Mask, bool) {
	if span <= 0 || (startFade <= 0.5 && endFade <= 0.5) {
		return ui.Mask{}, false
	}
	black := s.RGB(0, 0, 0)
	sAt := min(max(startFade/span, 0), 0.5)
	eAt := min(max(1-endFade/span, 0.5), 1)
	if sAt > eAt {
		mid := (sAt + eAt) / 2
		sAt, eAt = mid, mid
	}
	stops := make([]ui.GradientStop, 0, 4)
	if startFade > 0.5 {
		stops = append(stops,
			ui.GradientStop{Color: s.Transparent, At: 0},
			ui.GradientStop{Color: black, At: sAt},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: black, At: 0})
	}
	if endFade > 0.5 {
		stops = append(stops,
			ui.GradientStop{Color: black, At: eAt},
			ui.GradientStop{Color: s.Transparent, At: 1},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: black, At: 1})
	}
	return ui.Mask{Image: ui.LinearGradient{Angle: angle, Stops: stops}}, true
}

// ScrollArea builds a scroll container aligned with uiarc/scroll-area and v0.3.1 ScrollFade:
// vertical/horizontal/both scrolling, thin pill overlay scrollbars, dynamic edge-fade
// masks proportional to remaining scroll distance, and beta.13 FollowEnd support.
func ScrollArea(options ScrollAreaOptions, content func()) ui.Element {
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

	if state != nil && (fadeDepth > 0 || options.OnEdgeChange != nil) {
		type maskCacheKey struct {
			top, bot, left, right, w, h int
		}
		var lastEdges ScrollAreaEdges
		var lastMask maskCacheKey
		hasLast, hasMask := false, false
		quant := func(v float32) int { return int(math.Round(float64(v) * 2)) }

		ui.Effect(func() {
			x, y, maxX, maxY := state.X(), state.Y(), state.MaxX(), state.MaxY()
			edges := ScrollAreaEdges{
				Top:    vertical && y > 0.5,
				Bottom: vertical && maxY-y > 0.5,
				Left:   horizontal && x > 0.5,
				Right:  horizontal && maxX-x > 0.5,
			}
			if !hasLast || edges != lastEdges {
				lastEdges = edges
				hasLast = true
				if options.OnEdgeChange != nil {
					options.OnEdgeChange(edges)
				}
			}
			if fadeDepth > 0 {
				b := el.Bounds()
				var topFade, botFade, leftFade, rightFade float32
				if vertical {
					topFade = min(fadeDepth, max(0, y))
					botFade = min(fadeDepth, max(0, maxY-y))
				}
				if horizontal {
					leftFade = min(fadeDepth, max(0, x))
					rightFade = min(fadeDepth, max(0, maxX-x))
				}
				key := maskCacheKey{
					top:   quant(topFade),
					bot:   quant(botFade),
					left:  quant(leftFade),
					right: quant(rightFade),
					w:     quant(b.W),
					h:     quant(b.H),
				}
				if hasMask && key == lastMask {
					return
				}
				lastMask = key
				hasMask = true

				var layers []ui.Mask
				if vertical {
					if m, ok := edgeMaskLayer(180, topFade, botFade, b.H); ok {
						layers = append(layers, m)
					}
				}
				if horizontal {
					if m, ok := edgeMaskLayer(90, leftFade, rightFade, b.W); ok {
						layers = append(layers, m)
					}
				}
				if len(layers) == 2 {
					layers[0].Composite = ui.MaskIntersect
				}
				el.Mask(layers...)
			}
		})
	}

	if content != nil {
		el.Children(content)
	}
	return el
}
