package layout

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleBarSpan says which edges of the window a title bar reaches, and so
// which window-control insets it reserves. Start and end follow the layout
// direction.
type TitleBarSpan uint8

const (
	// SpanWindow reaches both edges: the bar of a window without a
	// full-height pane.
	SpanWindow TitleBarSpan = iota
	// SpanStart reaches the start edge only: the band of a full-height
	// start pane.
	SpanStart
	// SpanEnd reaches the end edge only: the bar beside a docked start pane.
	SpanEnd
)

// TitleBarOptions configures a window's title bar. Leading and Trailing
// build controls that keep their width; Center fills the room between them
// and aligns its own content. Title is shown there when Center is nil, and
// truncates. The bar is the window's banner landmark, named by Label, else
// Title, else the locale's TitleBar.
//
// MinHeight is the native band the window was created with
// (mygo.WindowOptions.TitleBarHeight), in window DIPs: the bar covers at
// least it and the band the window reports. Borderless drops the hairline
// under the bar.
type TitleBarOptions struct {
	Leading    func()
	Center     func()
	Trailing   func()
	Title      string
	Label      string
	Span       TitleBarSpan
	MinHeight  float32
	Borderless bool
}

// barMeasure holds the reactive sizes of the bar and its leading and trailing groups.
type barMeasure struct {
	width       ui.Reader[ui.Size]
	leading     ui.Reader[ui.Size]
	trailing    ui.Reader[ui.Size]
	attached    *ui.Signal[bool]
	needsNotify bool
}

// barGeometry is a bar's height for one frame. A stacked bar holds its
// content below the native band, top down from the window edge.
type barGeometry struct {
	height, top float32
	stacked     bool
}

// TitleBar builds a draggable title band. It reserves the insets the
// window reports for its controls on the edges Span reaches, is at least as
// tall as the native band and as its controls at the current text scale,
// and moves its content below the band when Leading and Trailing no longer
// fit between the window controls.
//
// The bar's own surface moves the window; controls inside it take their
// presses and are ordinary Tab stops.
func TitleBar(o TitleBarOptions) ui.Element {
	c := ui.Current()
	root := ui.Row()
	m := &barMeasure{}
	spanFn := func() TitleBarSpan { return o.Span }
	g := resolveBar(c, o, spanFn, m)
	return fillBar(root, o, spanFn, g, m, nil, nil)
}

// barInsets returns the window-control insets on the physical left and
// right edges the span reaches.
func barInsets(c *ui.Context, span TitleBarSpan) (left, right float32) {
	bar := c.TitleBar().Get()
	left, right = bar.Left, bar.Right
	startIsLeft := c.Direction() != ui.RightToLeft
	switch span {
	case SpanStart:
		if startIsLeft {
			right = 0
		} else {
			left = 0
		}
	case SpanEnd:
		if startIsLeft {
			left = 0
		} else {
			right = 0
		}
	}
	return left, right
}

func barPaddingFor(c *ui.Context) float32 { return theme.ScaleFor(c, theme.Space(3)) }

// resolveBar returns a memo computing a bar's geometry reactively from the
// window insets, zoom, text scale, and measured control widths.
func resolveBar(c *ui.Context, o TitleBarOptions, span func() TitleBarSpan, m *barMeasure) *ui.Memo[barGeometry] {
	winSize := c.Size()
	titleBar := c.TitleBar()
	return ui.NewMemo(func() barGeometry {
		band := max(o.MinHeight/c.Zoom(), titleBar.Get().Height)
		control := theme.ScaleFor(c, theme.HeightButtonSM) + 2*theme.ScaleFor(c, theme.Space(2))
		g := barGeometry{height: max(band, control)}
		left, right := barInsets(c, span())
		if left+right == 0 {
			// Below the band the content would have the same room.
			return g
		}
		var width, leading, trailing float32
		if m != nil && m.width != nil {
			width = m.width.Get().Width
		} else if m != nil && m.attached != nil {
			m.needsNotify = true
			_ = m.attached.Get()
		}
		if width == 0 {
			width = winSize.Get().Width
		}
		if m != nil && m.leading != nil {
			leading = m.leading.Get().Width
		}
		if m != nil && m.trailing != nil {
			trailing = m.trailing.Get().Width
		}
		need := leading + trailing
		if leading > 0 {
			need += theme.Space(2)
		}
		if trailing > 0 {
			need += theme.Space(2)
		}
		if need > width-left-right-2*barPaddingFor(c) {
			g.stacked, g.top = true, band
			g.height = band + control - theme.ScaleFor(c, theme.Space(2))
		}
		return g
	})
}

// fillBar builds a title bar on root with reactive geometry g, clear of the
// window controls on the edges span reaches. If m is non-nil and m.width is nil,
// it records the bar's own sizes into m. Otherwise (as for Scaffold's StartBar)
// it follows g without overwriting m.
func fillBar(root ui.Element, o TitleBarOptions, span func() TitleBarSpan, g *ui.Memo[barGeometry], m *barMeasure, extraStart, extraEnd func() float32) ui.Element {
	c := ui.Current()
	label := o.Label
	if label == "" {
		label = o.Title
	}
	if label == "" {
		label = locale.M().TitleBar
	}

	var leadEl, trailEl ui.Element
	root.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(theme.Space(2)),
		s.Dynamic(func() s.Attr {
			pad := theme.ScaleFor(c, theme.Space(3))
			geo := g.Get()
			left, right := barInsets(c, span())
			if extraStart != nil || extraEnd != nil {
				if c.Direction() == ui.RightToLeft {
					if extraStart != nil {
						right = extraStart()
					}
					if extraEnd != nil {
						left = extraEnd()
					}
				} else {
					if extraStart != nil {
						left = extraStart()
					}
					if extraEnd != nil {
						right = extraEnd()
					}
				}
			}
			if geo.stacked {
				left, right = 0, 0
			}
			attrs := []s.Attr{
				s.Height(geo.height),
				s.Padding(geo.top, right+pad, 0, left+pad),
			}
			if !o.Borderless {
				attrs = append(attrs, s.BorderWidth(0, 0, theme.Hairline, 0), s.BorderColor(theme.ColorsFor(c).Border))
			}
			return s.Of(attrs...)
		}),
	).DragWindow().Role(ui.RoleBanner).Label(label)

	root.Children(func() {
		if o.Leading != nil {
			leadEl = ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space(2)))
			leadEl.Children(o.Leading)
		}
		center := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center))
		center.Children(func() {
			switch {
			case o.Center != nil:
				o.Center()
			case o.Title != "":
				ts := theme.SM()
				ts.Weight = theme.WeightMedium
				style.Text(ui.Text(o.Title), ts).Style(s.SingleLine(true), s.MinWidth(0))
			}
		})
		if o.Trailing != nil {
			trailEl = ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.Space(2)))
			trailEl.Children(o.Trailing)
		}
	})

	if m != nil && m.width == nil {
		m.width = root.Size()
		if leadEl.Valid() {
			m.leading = leadEl.Size()
		}
		if trailEl.Valid() {
			m.trailing = trailEl.Size()
		}
		if m.needsNotify && m.attached != nil {
			c.Post(func() { m.attached.Set(true) })
		}
	}
	return root
}
