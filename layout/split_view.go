package layout

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompactWidth is the window width, in DIPs before the text scale, below
// which CompactAuto is compact.
const CompactWidth = 760

// CompactMode selects when a view shows its side panes over the content
// instead of beside it.
type CompactMode uint8

const (
	// CompactAuto is compact while the window is narrower than CompactWidth
	// scaled with the text size.
	CompactAuto CompactMode = iota
	// CompactNever always docks the panes.
	CompactNever
	// CompactAlways always shows the panes over the content.
	CompactAlways
)

// Compact reports whether mode is compact in the current window. Content that
// adapts with a SplitView or Scaffold reads the same decision here.
func Compact(mode CompactMode) bool {
	return compactFor(ui.Current(), mode)
}

func compactFor(c *ui.Context, mode CompactMode) bool {
	switch mode {
	case CompactNever:
		return false
	case CompactAlways:
		return true
	}
	return c.Size().Get().Width < theme.ScaleFor(c, CompactWidth)
}

// PaneOptions configures a side pane. Label names the pane and its divider
// for assistive technology. Body builds its content in a column that fills
// the pane.
//
// Width, Min and Max are DIPs before the text scale; nonpositive values use
// 256 and 160, and no maximum. Size is the caller-owned width signal: zero
// shows Width. A nil Size is kept by the view. Fixed keeps the pane at Width
// behind a hairline, with no divider.
//
// Collapsed hides the docked pane while true; nil makes it permanent. Open
// shows the pane over the content while the view is compact; with a nil
// Open a compact view has no way to show it. The view clears Open whenever
// it is not compact.
type PaneOptions struct {
	Label     string
	Body      func()
	Size      *ui.Signal[float32]
	Width     float32
	Min, Max  float32
	Fixed     bool
	Collapsed *ui.Signal[bool]
	Open      *ui.Signal[bool]
}

// SplitViewOptions configures a split view. Start and End are the side
// panes in layout direction, either of which may be nil; Content is what
// they sit beside. ContentMin is the width, in DIPs before the text scale,
// the content keeps while a divider moves; nonpositive uses 240.
type SplitViewOptions struct {
	Start      *PaneOptions
	End        *PaneOptions
	Content    func()
	ContentMin float32
	Compact    CompactMode
}

const (
	paneWidth      = 256
	paneMin        = 160
	contentMinimum = 240
)

// pane is one side pane resolved for a split view.
type pane struct {
	o          *PaneOptions
	end        bool
	size       *ui.Signal[float32]
	min, max   float32
	maxLimit   func() float32
	borderFunc func() s.Color
	shownOut   *ui.Signal[float32]
}

// startDock is what a scaffold needs of its start pane: the sidebar's own
// hairline, and a reader returning the width the pane is currently docked at.
type startDock struct {
	shown func() float32
}

func (p pane) collapsed() bool { return p.o.Collapsed != nil && p.o.Collapsed.Get() }

// requested is the caller-requested pane width before clamping, in DIPs.
func (p pane) requested() float32 {
	w := p.size.Get()
	if w <= 0 || p.o.Fixed {
		w = p.o.Width
		if w <= 0 {
			w = paneWidth
		}
	}
	return w
}

// width is the size the pane shows at, before the text scale.
func (p pane) width() float32 {
	w := p.requested()
	if p.o.Fixed {
		return w
	}
	w = max(w, p.min)
	if mx := p.effectiveMax(); mx > 0 {
		w = min(w, max(mx, p.min))
	}
	return w
}

func (p pane) effectiveMax() float32 {
	if p.maxLimit != nil {
		return p.maxLimit()
	}
	return p.max
}

// docked is the room the pane takes in the row, before the text scale.
func (p *pane) docked() float32 {
	if p == nil || p.collapsed() {
		return 0
	}
	return p.width()
}

// SplitView arranges a start pane, the content and an end pane in a row
// that fills its parent. A pane's divider is a splitter the user drags or
// moves with the arrow keys within Min and Max, leaving the content its
// minimum while the view has the room; Home and End go to the bounds, and
// Enter, a double click or a drag below half of Min collapses a pane that
// has a Collapsed flag. The divider stays a Tab stop while its pane is
// collapsed.
//
// A compact view shows the content alone and each pane with an Open flag as
// a modal sheet from the pane's edge while the flag is set.
func SplitView(o SplitViewOptions) ui.Element {
	return splitView(o, nil, nil).Style(s.Width(s.Fill), s.Height(s.Fill))
}

func splitView(o SplitViewOptions, sidebar *startDock, contentMinFunc func() float32) ui.Element {
	c := ui.Current()
	root := ui.Row().Style(s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch))
	rootSize := root.Size()
	compact := func() bool { return compactFor(c, o.Compact) }
	start, end := resolvePane(o.Start, false), resolvePane(o.End, true)
	fitPanes(c, rootSize, o, start, end, contentMinFunc)

	var dockShown *ui.Signal[float32]
	var startFold *ui.Animated
	if start != nil && start.o.Fixed {
		m := theme.Motion()
		startFold = ui.AnimateTo(func() float32 {
			if start.collapsed() {
				return 1
			}
			return 0
		}, ui.Animation{Duration: m.Reveal, Ease: m.Ease})
	}
	if sidebar != nil && start != nil {
		start.borderFunc = func() s.Color { return theme.ColorsFor(c).SidebarBorder }
		if start.o.Fixed {
			fixedShown := ui.NewMemo(func() float32 {
				if compact() {
					return 0
				}
				return theme.ScaleFor(c, start.width()) * (1 - startFold.Get())
			})
			sidebar.shown = fixedShown.Get
			start.shownOut = nil
		} else {
			dockShown = ui.NewSignal[float32](0)
			start.shownOut = dockShown
			sidebar.shown = func() float32 {
				if compact() {
					return 0
				}
				return dockShown.Get()
			}
		}
	}

	root.Children(func() {
		if start != nil {
			ui.Show(func() bool { return !compact() }, func() {
				start.dock(startFold)
			})
		}
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill)).Children(o.Content)
		if end != nil {
			ui.Show(func() bool { return !compact() }, func() {
				end.dock(nil)
			})
		}
	})
	start.overlay(compact)
	end.overlay(compact)
	return root
}

func resolvePane(o *PaneOptions, end bool) *pane {
	if o == nil {
		return nil
	}
	c := ui.Current()
	size := o.Size
	if size == nil {
		size = ui.NewSignal[float32](0)
	}
	p := &pane{
		o:          o,
		end:        end,
		size:       size,
		min:        o.Min,
		max:        o.Max,
		borderFunc: func() s.Color { return theme.ColorsFor(c).Border },
	}
	if p.min <= 0 {
		p.min = paneMin
	}
	return p
}

// fitPanes binds reactive maxima for each resizable pane so the content keeps
// its minimum in the view's width (or the window's before its first layout).
func fitPanes(c *ui.Context, rootSize ui.Reader[ui.Size], o SplitViewOptions, start, end *pane, contentMinFunc func() float32) {
	winSize := c.Size()
	roomOf := func() float32 {
		width := rootSize.Get().Width
		if width <= 0 {
			width = winSize.Get().Width
		}
		width /= theme.TextScaleFor(c)
		if width <= 0 {
			return 0
		}
		cmin := o.ContentMin
		if contentMinFunc != nil {
			cmin = contentMinFunc()
		} else if cmin <= 0 {
			cmin = contentMinimum
		}
		return width - cmin
	}
	clampLimit := func(p *pane, avail func() float32) {
		if p == nil || p.o.Fixed {
			return
		}
		p.maxLimit = func() float32 {
			room := avail()
			if room <= 0 {
				return p.max
			}
			room = max(room, p.min)
			if p.max <= 0 || p.max > room {
				return room
			}
			return p.max
		}
	}
	clampLimit(start, func() float32 {
		room := roomOf()
		if room <= 0 {
			return 0
		}
		other := float32(0)
		if end != nil && !end.collapsed() {
			other = end.min
			if end.o.Fixed {
				other = end.width()
			}
		}
		return room - other
	})
	clampLimit(end, func() float32 {
		room := roomOf()
		if room <= 0 {
			return 0
		}
		return room - start.docked()
	})
}

// body builds the pane's content, named as a group.
func (p *pane) body() {
	e := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Role(ui.RoleGroup)
	if p.o.Label != "" {
		e.Label(p.o.Label)
	}
	e.Children(p.o.Body)
}

// dock builds the pane in the row.
func (p *pane) dock(fold *ui.Animated) {
	if p == nil {
		return
	}
	if p.o.Fixed {
		p.dockFixed(fold)
		return
	}
	side := mygoui.PanelEnd
	if p.end {
		side = mygoui.PanelStart
	}
	// The panel keeps the requested size untracked by transient window clamps,
	// so widening a window later restores the caller's requested width.
	panelSize := ui.NewSignal(p.requested())
	ui.Watch(p.requested, func(next, _ float32) {
		if panelSize.Peek() != next {
			panelSize.Set(next)
		}
	})
	mygoui.ResizablePanel(mygoui.ResizablePanelOptions{
		Label:      p.o.Label,
		Side:       side,
		Size:       panelSize,
		Min:        p.min,
		Max:        p.effectiveMax(),
		MaxFunc:    p.effectiveMax,
		Collapsed:  p.o.Collapsed,
		Shown:      p.shownOut,
		BorderFunc: p.borderFunc,
		OnResize:   func(v float32) { p.size.Set(v) },
	}, func() { p.body() })
}

// dockFixed builds a pane of constant width behind a hairline. Collapsing
// moves between the width and nothing; a text scale change resizes at once.
func (p *pane) dockFixed(fold *ui.Animated) {
	c := ui.Current()
	if fold == nil {
		m := theme.Motion()
		fold = ui.AnimateTo(func() float32 {
			if p.collapsed() {
				return 1
			}
			return 0
		}, ui.Animation{Duration: m.Reveal, Ease: m.Ease})
	}

	shown := func() float32 {
		return theme.ScaleFor(c, p.width()) * (1 - fold.Get())
	}

	root := ui.Box().Style(
		s.NoShrink(true),
		s.AlignSelf(s.Stretch),
		s.Width(shown),
		s.Dynamic(func() s.Attr {
			w := shown()
			hairline := min(theme.Hairline, w)
			var bw s.Attr
			if p.end {
				bw = s.BorderWidth(s.Pad(0, 0, 0, hairline).Logical())
			} else {
				bw = s.BorderWidth(s.Pad(0, hairline, 0, 0).Logical())
			}
			attrs := []s.Attr{bw, s.BorderColor(p.borderFunc())}
			if fold.Get() > 0 {
				attrs = append(attrs, s.Overflow(s.Clip))
			}
			return s.Of(attrs...)
		}),
	)
	root.Children(func() {
		ui.Show(func() bool { return fold.Get() < 1 }, func() {
			// The body keeps its width while the pane folds, so it does not
			// reflow in every frame of the motion.
			ui.Column().Style(
				s.Width(func() float32 { return theme.ScaleFor(c, p.width()) - theme.Hairline }),
				s.Height(s.Fill),
				s.NoShrink(true),
			).Children(func() { p.body() })
		})
	})
}

// overlay shows the pane as a sheet from its edge while the view is compact
// and its Open flag is set, and clears the flag otherwise.
func (p *pane) overlay(compact func() bool) {
	if p == nil || p.o.Open == nil {
		return
	}
	c := ui.Current()
	ui.Watch(compact, func(isCompact, _ bool) {
		if !isCompact && p.o.Open.Peek() {
			p.o.Open.Set(false)
		}
	})
	// A sheet's side follows the layout direction, as the row does.
	side := mygoui.SideLeft
	if p.end {
		side = mygoui.SideRight
	}
	ui.Show(compact, func() {
		overlay.Sheet(p.o.Open, overlay.SheetOptions{
			Side:  side,
			Width: theme.ScaleFor(c, p.width()),
			Title: p.o.Label,
			Flush: true,
			Body:  p.o.Body,
		})
	})
}

// PaneToggleOptions configures the button that shows and hides a pane.
// Collapsed, Open and Compact are the pane's and its view's; End selects
// the end pane's icon and default name. Label names the button and defaults
// to the locale's ToggleSidebar or ToggleInspector.
type PaneToggleOptions struct {
	Collapsed *ui.Signal[bool]
	Open      *ui.Signal[bool]
	End       bool
	Compact   CompactMode
	Label     string
}

// PaneToggle builds a small icon button for a title bar that flips the
// pane's Collapsed flag while the view docks its panes and its Open flag
// while the view is compact. It is a toggle button, checked while the pane
// shows, and disabled when the flag it would flip is nil.
func PaneToggle(o PaneToggleOptions) ui.Element {
	c := ui.Current()
	compact := func() bool { return compactFor(c, o.Compact) }
	label := o.Label
	if label == "" {
		label = locale.M().ToggleSidebar
		if o.End {
			label = locale.M().ToggleInspector
		}
	}
	glyph := func() float32 { return theme.ScaleFor(c, theme.IconSM) }
	return mygoui.Button(mygoui.ButtonOptions{
		Label:    label,
		IconOnly: true,
		Variant:  mygoui.ButtonGhost,
		Size:     theme.ButtonSmall,
		DisabledFunc: func() bool {
			if compact() {
				return o.Open == nil
			}
			return o.Collapsed == nil
		},
		OnClick: func() {
			if compact() {
				if o.Open != nil {
					o.Open.Set(!o.Open.Peek())
				}
				return
			}
			if o.Collapsed != nil {
				o.Collapsed.Set(!o.Collapsed.Peek())
			}
		},
		Content: func() {
			ui.Icon(func() *ui.SVG {
				if o.End != (c.Direction() == ui.RightToLeft) {
					return lucide.PanelRight()
				}
				return lucide.PanelLeft()
			}).Style(s.Width(glyph), s.Height(glyph), s.NoShrink(true))
		},
	}).Role(ui.RoleToggleButton).Checked(func() bool {
		if compact() {
			return o.Open != nil && o.Open.Get()
		}
		return o.Collapsed != nil && !o.Collapsed.Get()
	}).Style(s.NoShrink(true))
}
