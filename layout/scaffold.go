package layout

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScaffoldOptions configures a window's shell. TitleBar is the bar over the
// content. Start is a full-height pane on the start edge, such as a
// sidebar; StartBar is its share of the title band, where an application
// name goes. End is a pane beside the content under the title bar, such as
// an inspector. StatusBar builds a strip under everything, such as a
// navigation.StatusBar. ContentMin and Compact are a SplitView's.
//
// The scaffold sets the Span of both bars and gives them one height;
// StartBar is borderless.
type ScaffoldOptions struct {
	TitleBar   TitleBarOptions
	Start      *PaneOptions
	StartBar   TitleBarOptions
	End        *PaneOptions
	Content    func()
	StatusBar  func()
	ContentMin float32
	Compact    CompactMode
}

// Scaffold builds the standard window shell on the window's background: a
// full-height start pane on the sidebar surface whose top band shares the
// title band, the title bar over the content, an end pane beside the
// content and a strip across the bottom. The start band reserves the start
// window controls; the title bar reserves the end ones, and the start ones
// too whenever the start pane is not docked beside it. Panes behave as a
// SplitView's, the start pane's sheet holding its band as well.
func Scaffold(o ScaffoldOptions) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Background(func() s.Color { return theme.ColorsFor(c).Background }),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
	)
	m := &barMeasure{attached: ui.NewSignal(false)}
	compact := func() bool { return compactFor(c, o.Compact) }
	// The span decides the bar's height: where the start pane will be, not
	// where its motion has it now.
	barSpan := func() TitleBarSpan {
		if o.Start != nil && !compact() && (o.Start.Collapsed == nil || !o.Start.Collapsed.Get()) {
			return SpanEnd
		}
		return SpanWindow
	}
	bar := o.TitleBar
	g := resolveBar(c, bar, barSpan, m)

	own := func(po *PaneOptions) *PaneOptions {
		if po == nil || po.Size != nil {
			return po
		}
		p := *po
		p.Size = ui.NewSignal[float32](0)
		return &p
	}
	start, end := own(o.Start), own(o.End)
	if start != nil {
		p, band := *start, o.StartBar
		band.Span, band.Borderless = SpanStart, true
		resolved := resolvePane(start, false)
		p.Body = func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
				s.Background(func() s.Color { return theme.ColorsFor(c).Sidebar }),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).SidebarForeground }),
			).Children(func() {
				bandInsets := func() (float32, float32) {
					left, right := barInsets(c, SpanStart)
					if compact() {
						// A sheet as wide as the window reaches the end controls.
						l, r := barInsets(c, SpanWindow)
						width := theme.ScaleFor(c, resolved.width())
						beyond := max(0, winSize.Get().Width-width)
						left, right = max(left, l-beyond), max(right, r-beyond)
					}
					return left, right
				}
				startInset := func() float32 {
					l, r := bandInsets()
					if c.Direction() == ui.RightToLeft {
						return r
					}
					return l
				}
				endInset := func() float32 {
					l, r := bandInsets()
					if c.Direction() == ui.RightToLeft {
						return l
					}
					return r
				}
				// A window has one banner: the title bar.
				startGeo := ui.NewMemo(func() barGeometry { return barGeometry{height: g.Get().height} })
				fillBar(ui.Row(), band, func() TitleBarSpan { return SpanStart }, startGeo, nil, startInset, endInset).Role(ui.RoleGroup)
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0)).Children(o.Start.Body)
			})
		}
		start = &p
	}

	contentMin := o.ContentMin
	if contentMin <= 0 {
		contentMin = contentMinimum
	}
	endPane := resolvePane(end, true)
	beside := func() float32 {
		b := contentMin
		if !compact() && endPane != nil {
			b += endPane.docked()
		}
		return b
	}
	sidebar := &startDock{}
	root.Children(func() {
		splitView(SplitViewOptions{
			Start:      start,
			ContentMin: contentMin,
			Compact:    o.Compact,
			Content: func() {
				// The bar clears what the start pane leaves of the start
				// window controls, in every frame of the pane's motion.
				startInset := func() float32 {
					l, r := barInsets(c, SpanWindow)
					inset := l
					if c.Direction() == ui.RightToLeft {
						inset = r
					}
					if sidebar.shown != nil {
						inset = max(0, inset-sidebar.shown())
					}
					return inset
				}
				endInset := func() float32 {
					l, r := barInsets(c, SpanWindow)
					if c.Direction() == ui.RightToLeft {
						return l
					}
					return r
				}
				fillBar(ui.Row(), bar, barSpan, g, m, startInset, endInset)
				splitView(SplitViewOptions{
					End:        end,
					Content:    o.Content,
					ContentMin: contentMin,
					Compact:    o.Compact,
				}, nil, nil).Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinWidth(0))
			},
		}, sidebar, beside).Style(s.Width(s.Fill), s.Grow(1), s.Basis(0))
		if o.StatusBar != nil {
			o.StatusBar()
		}
	})
	return root
}
