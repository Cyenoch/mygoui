package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToggleButtonVariant selects a toggle surface, including a native ghost variant.
type ToggleButtonVariant uint8

const (
	ToggleDefault ToggleButtonVariant = iota
	ToggleGhost
	ToggleOutline
)

// ToggleButtonOptions configures a persistent pressed-state button. Selected
// is caller-owned; clicking flips it and reports the new value.
type ToggleButtonOptions struct {
	Label     string
	Icon      *ui.SVG
	Variant   ToggleButtonVariant
	Size      theme.ButtonSize
	IconOnly  bool
	FullWidth bool
	Selected  *ui.Signal[bool]
	// Loading answers a press in flight: the control keeps its size and
	// state, shows a spinner and takes no press until it clears.
	Loading      bool
	LoadingFunc  func() bool
	Disabled     bool
	DisabledFunc func() bool
	OnChange     func(bool)
	Tooltip      string
	// Corners overrides the uniform radius. Nil keeps it.
	Corners *[4]float32
}

// ToggleButton is a focusable native toggle whose selected paint follows the
// caller's signal. It is not a radio: each button owns its state.
func ToggleButton(o ToggleButtonOptions) ui.Element {
	var adj joinAdjust
	if o.Corners != nil {
		adj.corners, adj.hasCorners = *o.Corners, true
	}
	return toggleButtonView(o, adj)
}

// toggleButtonView is the builder ToggleButton and ToggleButtonGroup share.
func toggleButtonView(o ToggleButtonOptions, adj joinAdjust) ui.Element {
	c := ui.Current()
	isSelected := func() bool {
		return o.Selected != nil && o.Selected.Get()
	}
	isLoading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	isDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	height := theme.ButtonHeight(o.Size)
	paddingX := float32(7)
	glyph := float32(theme.IconMD)
	font := theme.SM()
	font.Weight = theme.WeightMedium
	if o.Size == theme.ButtonSmall {
		paddingX = 5
	}
	if o.Size == theme.ButtonLarge {
		paddingX = 9
		font = theme.SM()
		font.Weight = theme.WeightMedium
	}
	if o.IconOnly {
		paddingX = 0
	}
	// A selection change fades between the two faces; the pointer picks the
	// face within each at once.
	faces := func(t theme.Palette, selected bool) (normal, hover, fg s.Color) {
		normal, hover, fg = s.Transparent, t.Accent, t.Foreground
		if o.Variant == ToggleGhost {
			normal, hover, fg = s.Transparent, t.Default, t.DefaultForeground
		}
		if selected {
			normal, hover, fg = t.Input.Alpha(0.64), t.Input, t.AccentForeground
		}
		if o.Variant == ToggleOutline {
			if !selected {
				normal = t.Background
			}
			if c.Theme().Dark {
				normal, hover = t.Input.Alpha(0.32), t.Input.Alpha(0.64)
				if selected {
					normal, hover = t.Input, t.Input
				}
			}
		}
		return normal, hover, fg
	}
	side := theme.Scale(height)
	iconSize := theme.Scale(glyph)
	m := theme.Motion()

	attrs := []s.Attr{
		s.MinHeight(side),
		s.Gap(theme.Space(2)),
		s.Padding(0, paddingX, 0, paddingX),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Overflow(s.Clip),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.State, Ease: m.Ease},
			Shadow:    true,
		}),
	}
	if adj.hasCorners {
		attrs = append(attrs, s.Radius(adj.corners[0], adj.corners[1], adj.corners[2], adj.corners[3]))
	} else if adj.grouped && adj.count > 0 {
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			_ = theme.Version()
			corners := joinCorners(adj.vertical, adj.index, adj.count, theme.RadiusScale().LG, c.Direction() == ui.RightToLeft)
			return s.Radius(corners[0], corners[1], corners[2], corners[3])
		}))
	} else {
		attrs = append(attrs, s.Radius(func() float32 {
			_ = theme.Version()
			return theme.RadiusScale().LG
		}))
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.AlignSelf(s.Start))
	}
	if o.IconOnly {
		attrs = append(attrs, s.Width(side), s.MinWidth(side))
	}
	if o.Variant == ToggleOutline {
		if adj.hasBorders {
			attrs = append(attrs, s.BorderWidth(adj.borders[0], adj.borders[1], adj.borders[2], adj.borders[3]))
		} else if adj.grouped && adj.count > 0 {
			attrs = append(attrs, s.Dynamic(func() s.Attr {
				borders := joinBorders(adj.vertical, adj.index, adj.count, c.Direction() == ui.RightToLeft)
				return s.BorderWidth(borders[0], borders[1], borders[2], borders[3])
			}))
		} else {
			attrs = append(attrs, s.BorderWidth(theme.Hairline))
		}
		attrs = append(attrs, s.BorderColor(func() s.Color { return theme.ColorsFor(c).Input }))
	}
	anim := ui.Animation{Duration: m.State, Ease: m.Ease}
	normalBg := ui.AnimateColorTo(func() s.Color {
		normal, _, _ := faces(theme.ColorsFor(c), isSelected())
		return normal
	}, anim)
	hoverBg := ui.AnimateColorTo(func() s.Color {
		_, hover, _ := faces(theme.ColorsFor(c), isSelected())
		return hover
	}, anim)
	attrs = append(attrs,
		s.TextColor(func() s.Color {
			_, _, fg := faces(theme.ColorsFor(c), isSelected())
			return fg
		}),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
			normal = normalBg.Get()
			if isLoading() {
				return normal, normal, normal
			}
			hover = hoverBg.Get()
			return normal, hover, hover
		}),
	)
	if o.Variant == ToggleOutline {
		attrs = append(attrs, s.Shadow(func() []s.BoxShadow {
			if isSelected() {
				return nil
			}
			return style.BoxShadows(theme.FieldShadows(c.Theme().Dark))
		}))
	}

	e := ui.ButtonBase().Label(o.Label).Role(ui.RoleToggleButton).Checked(isSelected)
	if o.LoadingFunc != nil {
		e.Busy(o.LoadingFunc)
	} else {
		e.Busy(o.Loading)
	}
	if o.DisabledFunc != nil {
		e.Disabled(o.DisabledFunc)
	} else if o.Disabled {
		e.Disabled(true)
	}
	if adj.hasCorners || (adj.grouped && adj.count > 0) {
		e = style.CornerFocusRing(e, adj.corners)
	} else {
		e.FocusRing(true)
	}
	e = e.Style(attrs...)

	swap := busy.Swap(isLoading)
	e.Children(func() {
		ui.Row().Style(
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Gap(theme.Space(2)),
			s.MinWidth(0),
			ui.LiveOpacity(func() float32 { return 1 - swap.Get() }),
		).Children(func() {
			if o.Icon != nil {
				stateIcon(o.Icon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true), s.Margin(0, -2))
			}
			if !o.IconOnly {
				style.Text(ui.Text(o.Label), font).Style(s.SingleLine(true))
			}
		})
		ui.Show(func() bool { return swap.Get() > 0 }, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				ui.LiveOpacity(swap),
			).Children(func() {
				_, _, fg := faces(theme.ColorsFor(c), isSelected())
				busy.Spinner(glyph, fg)
			})
		})
	})
	if o.Selected != nil {
		e.OnClick(func() {
			if isDisabled() || isLoading() {
				return
			}
			next := !o.Selected.Peek()
			o.Selected.Set(next)
			if o.OnChange != nil {
				o.OnChange(next)
			}
		})
	}
	if o.Tooltip != "" {
		e.Tooltip(o.Tooltip)
	} else if o.IconOnly && o.Label != "" {
		e.Tooltip(o.Label)
	}
	if adj.seam {
		e = joinSeam(e, adj.vertical, func() bool { return c.Direction() == ui.RightToLeft }, func() s.Color {
			_, _, fg := faces(theme.ColorsFor(c), isSelected())
			return fg
		})
	}
	return e
}

// ToggleButtonGroupOptions controls a joined or detached toggle set.
type ToggleButtonGroupOptions struct {
	Orientation Orientation
	FullWidth   bool
	// Detached keeps a 4 DIP gap even for outline toggles.
	Detached bool
	// Separators paints a divider at the shared edges of joined outline toggles.
	Separators bool
}

// ToggleButtonGroup lays out caller-owned toggle states. Each option carries
// its own Selected pointer, so single- and multi-select are both explicit Go
// state rather than an ambient group context. Outline-only groups join their
// items; other groups use independent rounded items with a 2 DIP gap.
func ToggleButtonGroup(o ToggleButtonGroupOptions, buttons ...ToggleButtonOptions) ui.Element {
	vertical := o.Orientation == Vertical
	joined := !o.Detached && len(buttons) > 0
	for _, b := range buttons {
		if b.Variant != ToggleOutline {
			joined = false
			break
		}
	}
	gap := float32(theme.Space(0.5))
	if o.Detached {
		gap = theme.Space(1)
	} else if joined {
		gap = 0
	}
	var e ui.Element
	if vertical {
		e = ui.Column().Style(s.Gap(gap), s.MinWidth(0))
	} else {
		e = ui.Row().Style(s.Gap(gap), s.MinWidth(0))
	}
	if o.FullWidth {
		e.Style(s.Width(s.Fill))
	} else {
		e.Style(s.AlignSelf(s.Start))
	}
	n := len(buttons)
	e.Children(func() {
		for i := range buttons {
			b := buttons[i]
			adj := joinAdjust{grouped: true, vertical: vertical}
			if joined {
				adj.index, adj.count = i, n
				adj.seam = o.Separators && i > 0
			} else if b.Corners != nil {
				adj.corners, adj.hasCorners = *b.Corners, true
			}
			if o.FullWidth && vertical {
				b.FullWidth = true
			}
			item := toggleButtonView(b, adj)
			if vertical {
				item.Style(s.Width(s.Fill))
			}
			if o.FullWidth && !vertical {
				item.Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
			}
		}
	})
	return e
}
