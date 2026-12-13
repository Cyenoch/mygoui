package anchored

import (
	"math"
	"runtime"
	"sync/atomic"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlyoutSpec describes a popup presented in a native flyout.
type FlyoutSpec struct {
	Placement mygoui.Placement
	// Fallback is the side used when Placement leaves it unset.
	Fallback mygoui.Side
	// MinWidth, MaxWidth and MaxHeight bound the fitted flyout in the
	// parent's content units.
	MinWidth, MaxWidth, MaxHeight float32
	// Bounds optionally resolves MinWidth and MaxWidth dynamically when the
	// flyout opens or its parent updates while open.
	Bounds func() (minW, maxW float32)
	Label  string
	// Body builds the popup content in the flyout's own retained view.
	Body func()
	// OnDismiss runs after the user closes the flyout and open becomes false.
	OnDismiss func()
}

func (s FlyoutSpec) bounds() (minW, maxW float32) {
	if s.Bounds != nil {
		return s.Bounds()
	}
	return s.MinWidth, s.MaxWidth
}

// flyoutState is one presented flyout.
type flyoutState struct {
	open     *ui.Signal[bool]
	parent   *mygo.Window
	anchorEl ui.Element
	win      *mygo.Window
	anchor   mygo.Rectangle
	spec     FlyoutSpec
	zoom     float32
	bounds   *ui.Signal[[2]float32]
	dark     *ui.Signal[bool]
	disposed atomic.Bool
	seq      atomic.Uint64
}

// close forgets any pending show and closes s's window on the main thread.
func (s *flyoutState) close() {
	s.seq.Add(1)
	if win := s.win; win != nil {
		s.win = nil
		s.parent.Update(win.Close)
	}
}

// dispose marks s permanently closed when its parent scope tears down.
func (s *flyoutState) dispose() {
	s.disposed.Store(true)
	s.close()
}

// canShow reports whether a queued show call matches the current open, valid,
// and undisposed flyout generation.
func (s *flyoutState) canShow(seq uint64) bool {
	return !s.disposed.Load() &&
		s.seq.Load() == seq &&
		s.open.Peek() &&
		s.anchorEl.Valid() &&
		s.win == nil
}

// Flyout presents spec in a native flyout of host's window while open is true
// and reports whether it did; false asks the caller to build the popup
// in-window. The flyout opens when open turns true, closes when open turns
// false or the calling component cleans up, and clears open when dismissed.
func Flyout(host *mygoui.FlyoutHost, anchor ui.Element, open *ui.Signal[bool], spec FlyoutSpec) bool {
	c := ui.Current()
	if host == nil || host.Window == nil || runtime.GOOS == "js" || open == nil {
		return false
	}
	st := &flyoutState{
		open:     open,
		parent:   host.Window,
		anchorEl: anchor,
		spec:     spec,
		bounds:   ui.NewSignal([2]float32{}),
		dark:     ui.NewSignal(ui.Untrack(func() bool { return c.Theme().Dark })),
	}
	syncAnchor := func() {
		if st.disposed.Load() || !open.Peek() || st.win == nil {
			return
		}
		if !anchor.Valid() {
			st.close()
			return
		}
		rect := flyoutRect(anchor.Bounds(), st.zoom)
		if rect != st.anchor {
			st.anchor = rect
			win := st.win
			c.Post(func() {
				if !st.disposed.Load() && st.win == win {
					win.SetAnchor(rect)
				}
			})
		}
	}
	anchorSize := anchor.Size()
	anchorInView := anchor.InView(ui.InViewOptions{})
	ui.OnCleanup(st.dispose)
	ui.Watch(func() bool { return c.Theme().Dark }, func(dark, _ bool) {
		st.dark.Set(dark)
	})
	ui.Watch(func() [2]float32 {
		if !open.Get() || !anchor.Valid() || st.disposed.Load() {
			return [2]float32{}
		}
		minW, maxW := spec.bounds()
		return [2]float32{minW, maxW}
	}, func(b, _ [2]float32) {
		st.bounds.Set(b)
	})
	ui.Effect(func() {
		isOpen := open.Get()
		_ = c.Size().Get()
		_ = anchorSize.Get()
		_ = anchorInView.Get()
		st.zoom = c.Zoom()
		if !isOpen || !anchor.Valid() || st.disposed.Load() {
			st.close()
			return
		}
		rect := flyoutRect(anchor.Bounds(), st.zoom)
		if st.win == nil {
			seq := st.seq.Add(1)
			st.anchor = rect
			host.Window.Update(func() { st.show(seq) })
			return
		}
		if rect != st.anchor {
			st.anchor = rect
			st.win.SetAnchor(rect)
		}
	})
	// AttachTo repositions with anchor on layout/scroll. Painting an invisible
	// gradient defeats MyGo's copyMoved fast path so Draw still sees whole-pixel
	// anchor translations without keeping an idle OnFrame loop running.
	ui.Show(open.Get, func() {
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(probe ui.Element) {
			probe.Style(style.Width(1), style.Height(1)).IgnoreInput(true).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{}, 0)
				syncAnchor()
			})
		})
	})
	return true
}

// show creates the flyout on the main thread after open turns true.
func (s *flyoutState) show(seq uint64) {
	if !s.canShow(seq) {
		return
	}
	side := Side(s.spec.Placement, s.spec.Fallback)
	gap := s.spec.Placement.Offset
	if gap == 0 {
		gap = defaultOffset
	}
	minW := s.bounds.Peek()[0]
	// Leave FitContent MinWidth/MaxWidth unbounded at window creation so dynamic
	// panel bounds resize the open flyout in place without replacing it.
	win := mygo.NewFlyout(mygo.FlyoutOptions{
		Parent: s.parent, Anchor: s.anchor, Placement: flyoutPlacement(side, s.spec.Placement.Align),
		Gap: s.dip(gap), Width: s.dip(minW), Height: 1,
		FitContent: true, MaxHeight: s.dip(s.spec.MaxHeight),
		Focusable: true, Hidden: true, Shadow: true,
		CornerRadius: s.dip(theme.RadiusScale().LG),
		Content:      ui.View(s.build),
	})
	s.win = win
	win.OnClosed(func() {
		if s.win != win {
			return // closed by the parent
		}
		s.win = nil
		s.open.Set(false)
		if s.spec.OnDismiss != nil {
			s.spec.OnDismiss()
		}
	})
	win.Show()
}

// build is the flyout's retained view.
func (s *flyoutState) build() { s.buildPanel() }

func (s *flyoutState) buildPanel() ui.Element {
	c := ui.Current()
	ui.Watch(s.dark.Get, func(dark, _ bool) {
		theme.ApplyMode(dark)
	})
	attrs := []style.Attr{
		style.MinHeight(0),
		style.Overflow(style.Clip),
		style.Radius(theme.RadiusScale().LG),
		style.Background(func() style.Color { return theme.ColorsFor(c).Popover }),
		style.TextColor(func() style.Color { return theme.ColorsFor(c).PopoverForeground }),
		style.Dynamic(func() style.Attr {
			b := s.bounds.Get()
			minW, maxW := b[0], b[1]
			// AlignSelf(Start) keeps non-fixed flyouts content-sized when the
			// parent window starts wider so shrinking advances MyGo's e.moved
			// counter and triggers ui/fit FitContent reporting.
			wAttrs := []style.Attr{style.AlignSelf(style.Start)}
			if minW > 0 {
				wAttrs = append(wAttrs, style.MinWidth(minW))
			} else {
				wAttrs = append(wAttrs, style.MinWidth(0))
			}
			if maxW > 0 {
				wAttrs = append(wAttrs, style.MaxWidth(maxW))
			}
			if minW > 0 && minW == maxW {
				wAttrs = append(wAttrs, style.Width(minW))
			}
			return style.Of(wAttrs...)
		}),
	}
	if runtime.GOOS == "linux" {
		// macOS and Windows outline a flyout with its system shadow.
		attrs = append(attrs,
			style.BorderWidth(theme.Hairline),
			style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
		)
	}
	panel := ui.Column().Style(attrs...)
	if s.spec.Label != "" {
		panel.Label(s.spec.Label)
	}
	panel.Children(func() { s.spec.Body() })
	return panel
}

// flyoutRect converts committed content bounds to parent window DIPs.
func flyoutRect(r ui.Rect, z float32) mygo.Rectangle {
	zoom := float64(z)
	x := math.Floor(float64(r.X) * zoom)
	y := math.Floor(float64(r.Y) * zoom)
	right := math.Ceil(float64(r.X+r.W) * zoom)
	bottom := math.Ceil(float64(r.Y+r.H) * zoom)
	return mygo.Rectangle{X: int(x), Y: int(y), Width: int(right - x), Height: int(bottom - y)}
}

// dip converts parent content units to DIPs.
func (s *flyoutState) dip(v float32) int { return int(math.Ceil(float64(v * s.zoom))) }

func flyoutPlacement(side mygoui.Side, align mygoui.Align) mygo.Placement {
	suffix := map[mygoui.Align]string{mygoui.AlignStart: "-start", mygoui.AlignEnd: "-end"}[align]
	switch side {
	case mygoui.SideTop:
		return mygo.Placement("top" + suffix)
	case mygoui.SideLeft:
		return mygo.Placement("left" + suffix)
	case mygoui.SideRight:
		return mygo.Placement("right" + suffix)
	}
	return mygo.Placement("bottom" + suffix)
}
