package mygoui

import (
	"time"

	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant selects a button face, including native theme extensions.
type ButtonVariant uint8

const (
	ButtonPrimary ButtonVariant = iota
	ButtonSecondary
	ButtonTertiary
	ButtonOutline
	ButtonGhost
	ButtonDanger
	ButtonDangerSoft
	ButtonDestructiveOutline
	ButtonLink
)

// ButtonAlign places button content.
type ButtonAlign uint8

const (
	ButtonAlignCenter ButtonAlign = iota
	ButtonAlignStart
	ButtonAlignEnd
)

// ButtonOptions configures a native button. Label is always the accessible
// name, including icon-only layouts and custom content.
type ButtonOptions struct {
	Label        string
	Icon         *ui.SVG
	IconFunc     func() *ui.SVG
	EndIcon      *ui.SVG
	Variant      ButtonVariant
	VariantFunc  func() ButtonVariant
	Size         theme.ButtonSize
	IconOnly     bool
	FullWidth    bool
	Loading      bool
	LoadingFunc  func() bool
	Disabled     bool
	DisabledFunc func() bool
	OnClick      func()
	Tooltip      string
	Content      func()

	// Align overrides the centered label placement, for navigation rows and
	// other left-aligned actions.
	Align ButtonAlign

	// Corners overrides the uniform radius. Nil keeps the default;
	// a zero array makes square corners.
	Corners *[4]float32

	// Ref, when non-nil, receives the built button element.
	Ref *ui.Element
}

// buttonPressDuration is the native press-feedback transition.
const buttonPressDuration = 250 * time.Millisecond

// pressScaleAttr applies native centered press scale animation.
func pressScaleAttr(scale float32) s.Attr {
	return s.Of(
		s.Origin(0.5, 0.5),
		s.Pressed(s.Scale(scale)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: buttonPressDuration, Ease: theme.Motion().Ease},
			Pose:      true,
		}),
	)
}

// joinAdjust carries joined-group geometry into the internal builders
// without widening the public options. Its zero value is a standalone
// control.
type joinAdjust struct {
	corners    [4]float32
	hasCorners bool
	borders    [4]float32
	hasBorders bool
	grouped    bool
	// index and count let grouped builders recompute segment corners and borders
	// dynamically without wrapping children in ui.Dynamic.
	index int
	count int
	// seam paints a separator at the shared edge of the next segment.
	seam     bool
	vertical bool
}

// joinCorners returns one segment's corner radii in MyGo's top-left,
// top-right, bottom-right, bottom-left order. Only the outer ends of a
// joined set keep the coss ui radius.
func joinCorners(vertical bool, index, count int, radius float32, rtl bool) [4]float32 {
	if count <= 1 {
		return [4]float32{radius, radius, radius, radius}
	}
	if vertical {
		switch index {
		case 0:
			return [4]float32{radius, radius, 0, 0}
		case count - 1:
			return [4]float32{0, 0, radius, radius}
		}
		return [4]float32{}
	}
	start := [4]float32{radius, 0, 0, radius}
	end := [4]float32{0, radius, radius, 0}
	if rtl {
		start, end = end, start
	}
	switch index {
	case 0:
		return start
	case count - 1:
		return end
	}
	return [4]float32{}
}

// joinBorders removes the inside edges of a joined segment, in top, right,
// bottom and left order. An explicit separator can occupy the shared edge.
func joinBorders(vertical bool, index, count int, rtl bool) [4]float32 {
	w := float32(theme.Hairline)
	if count <= 1 {
		return [4]float32{w, w, w, w}
	}
	if vertical {
		switch index {
		case 0:
			return [4]float32{w, w, 0, w}
		case count - 1:
			return [4]float32{0, w, w, w}
		}
		return [4]float32{0, w, 0, w}
	}
	first := [4]float32{w, 0, w, w}
	last := [4]float32{w, w, w, 0}
	if rtl {
		first, last = last, first
	}
	switch index {
	case 0:
		return first
	case count - 1:
		return last
	}
	return [4]float32{w, 0, w, 0}
}

// joinSeam paints a 1 DIP group separator without taking layout width.
func joinSeam(e ui.Element, vertical bool, rtl func() bool, ink func() s.Color) ui.Element {
	ui.Effect(func() {
		_ = ink()
		_ = rtl()
		e.Repaint()
	})
	w := float32(theme.Hairline)
	return e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		col := ink().Alpha(0.15)
		if col.A == 0 {
			return
		}
		radius := theme.RadiusScale().SM
		if vertical {
			p.Fill(ui.Rect{X: r.X + r.W*0.25, Y: r.Y, W: r.W * 0.5, H: w}, col, radius)
			return
		}
		x := r.X
		if rtl() {
			x = r.X + r.W - w
		}
		p.Fill(ui.Rect{X: x, Y: r.Y + r.H*0.25, W: w, H: r.H * 0.5}, col, radius)
	})
}

// Button builds a coss action on MyGo's native focusable button base.
// A pending spinner crossfades over the content, preserving the button size.
func Button(o ButtonOptions) ui.Element {
	var adj joinAdjust
	if o.Corners != nil {
		adj.corners, adj.hasCorners = *o.Corners, true
	}
	return buttonView(o, adj)
}

// buttonView is the builder Button and ButtonGroup share, so a group can
// supply its segment geometry without an ambient scope.
func buttonView(o ButtonOptions, adj joinAdjust) ui.Element {
	c := ui.Current()
	isLoading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	variantOf := func() ButtonVariant {
		if o.VariantFunc != nil {
			return o.VariantFunc()
		}
		return o.Variant
	}
	isDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	height := theme.ButtonHeight(o.Size)
	paddingX := float32(11)
	glyph := float32(theme.IconMD)
	font := theme.SM()
	font.Weight = theme.WeightMedium
	switch o.Size {
	case theme.ButtonSmall:
		paddingX = 9
	case theme.ButtonLarge:
		paddingX = 13
	case theme.ButtonExtraSmall:
		paddingX = 7
		font = theme.XS()
		font.Weight = theme.WeightMedium
	case theme.ButtonExtraLarge:
		paddingX = 15
		font = theme.Base()
		font.Weight = theme.WeightMedium
	}
	if o.IconOnly {
		paddingX = 0
	}
	side := theme.Scale(height)
	iconSize := theme.Scale(glyph)

	attrs := []s.Attr{
		s.MinHeight(side),
		s.Gap(theme.Space(2)),
		s.Padding(0, paddingX, 0, paddingX),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Overflow(s.Clip),
	}
	if adj.hasCorners {
		attrs = append(attrs, s.Radius(adj.corners[0], adj.corners[1], adj.corners[2], adj.corners[3]))
	} else if adj.grouped {
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			_ = theme.Version()
			corners := joinCorners(adj.vertical, adj.index, adj.count, theme.RadiusScale().LG, c.Direction() == ui.RightToLeft)
			return s.Radius(corners[0], corners[1], corners[2], corners[3])
		}))
	} else {
		attrs = append(attrs, s.Radius(func() float32 {
			_ = theme.Version()
			if o.Size == theme.ButtonExtraSmall {
				return theme.RadiusScale().MD
			}
			return theme.RadiusScale().LG
		}))
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.AlignSelf(s.Start))
	}
	switch o.Align {
	case ButtonAlignStart:
		attrs = append(attrs, s.Justify(s.Start))
	case ButtonAlignEnd:
		attrs = append(attrs, s.Justify(s.End))
	}
	if o.IconOnly {
		attrs = append(attrs, s.Width(side), s.MinWidth(side))
	}
	if o.VariantFunc != nil {
		attrs = append(attrs,
			s.Dynamic(func() s.Attr {
				v := variantOf()
				if v != ButtonOutline && v != ButtonDestructiveOutline {
					return s.Of()
				}
				if adj.hasBorders {
					return s.Of(
						s.BorderWidth(adj.borders[0], adj.borders[1], adj.borders[2], adj.borders[3]),
						s.BorderColor(func() s.Color { return theme.ColorsFor(c).Input }),
					)
				}
				if adj.grouped {
					borders := joinBorders(adj.vertical, adj.index, adj.count, c.Direction() == ui.RightToLeft)
					return s.Of(
						s.BorderWidth(borders[0], borders[1], borders[2], borders[3]),
						s.BorderColor(func() s.Color { return theme.ColorsFor(c).Input }),
					)
				}
				return s.Of(
					s.BorderWidth(theme.Hairline),
					s.BorderColor(func() s.Color { return theme.ColorsFor(c).Input }),
				)
			}),
		)
	} else if o.Variant == ButtonOutline || o.Variant == ButtonDestructiveOutline {
		if adj.hasBorders {
			attrs = append(attrs, s.BorderWidth(adj.borders[0], adj.borders[1], adj.borders[2], adj.borders[3]))
		} else if adj.grouped {
			attrs = append(attrs, s.Dynamic(func() s.Attr {
				borders := joinBorders(adj.vertical, adj.index, adj.count, c.Direction() == ui.RightToLeft)
				return s.BorderWidth(borders[0], borders[1], borders[2], borders[3])
			}))
		} else {
			attrs = append(attrs, s.BorderWidth(theme.Hairline))
		}
		attrs = append(attrs, s.BorderColor(func() s.Color { return theme.ColorsFor(c).Input }))
	}
	attrs = append(attrs,
		s.TextColor(func() s.Color {
			_, _, _, fg := buttonColors(theme.ColorsFor(c), variantOf(), c.Theme().Dark)
			return fg
		}),
		style.DynamicBackgroundAttr(func() (bg, hover, pressed s.Color) {
			bg, hover, pressed, _ = buttonColors(theme.ColorsFor(c), variantOf(), c.Theme().Dark)
			if isLoading() {
				// A pending press keeps the readable surface and takes no pointer
				// face; it is not dimmed like an unavailable control.
				return bg, bg, bg
			}
			return bg, hover, pressed
		}),
	)
	if !adj.grouped {
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			if isDisabled() {
				return s.Of()
			}
			dark := c.Theme().Dark
			v := variantOf()
			bg, _, _, _ := buttonColors(theme.ColorsFor(c), v, dark)
			switch v {
			case ButtonPrimary, ButtonDanger:
				rest := []s.BoxShadow{
					{X: 0, Y: 1, Blur: 2, Color: bg.Alpha(0.24)},
					{X: 0, Y: 1, Color: s.RGBA(255, 255, 255, 0.16), Inset: true},
				}
				return s.Of(s.Shadow(rest), s.Pressed(s.Shadow(s.BoxShadow{})))
			case ButtonOutline, ButtonDestructiveOutline:
				layers := style.BoxShadows(theme.FieldShadows(dark))
				return s.Of(s.Shadow(layers), s.Pressed(s.Shadow(s.BoxShadow{})))
			}
			return s.Of()
		}))
	}

	e := ui.ButtonBase().Group().Label(o.Label)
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
	if adj.hasCorners || adj.grouped {
		e = style.CornerFocusRing(e, adj.corners)
	} else {
		e.FocusRing(true)
	}
	e = e.Style(attrs...)

	if o.OnClick != nil {
		e.OnClick(func() {
			if !isDisabled() && !isLoading() {
				o.OnClick()
			}
		})
	}
	if o.Tooltip != "" {
		e.Tooltip(o.Tooltip)
	} else if o.IconOnly && o.Label != "" {
		e.Tooltip(o.Label)
	}

	swap := busy.Swap(isLoading)
	content := func() {
		row := ui.Row().Style(
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Gap(theme.Space(2)),
			s.MinWidth(0),
			ui.LiveOpacity(func() float32 { return 1 - swap.Get() }),
		)
		row.Children(func() {
			if o.IconFunc != nil {
				ui.DynamicOn(o.IconFunc, func(glyph *ui.SVG) {
					if glyph != nil {
						stateIcon(glyph).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true), s.Margin(0, -2), s.Opacity(0.8))
					}
				})
			} else if o.Icon != nil {
				stateIcon(o.Icon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true), s.Margin(0, -2), s.Opacity(0.8))
			}
			if o.Content != nil {
				o.Content()
			} else if !o.IconOnly {
				label := style.Text(ui.Text(o.Label), font).Style(s.SingleLine(true))
				if o.VariantFunc != nil || o.Variant == ButtonLink {
					label.Style(s.Dynamic(func() s.Attr {
						if isDisabled() || variantOf() != ButtonLink {
							return s.Of()
						}
						return s.Of(s.GroupHover(s.Underline(true)), s.GroupPressed(s.Underline(true)))
					}))
				}
			}
			if o.EndIcon != nil && !o.IconOnly {
				ui.Icon(o.EndIcon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true), s.Margin(0, -2), s.Opacity(0.8))
			}
		})
	}
	e.Children(func() {
		content()
		ui.Show(func() bool { return swap.Get() > 0 }, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				ui.LiveOpacity(swap),
			).Children(func() {
				ui.Dynamic(func() {
					t := theme.ColorsFor(c)
					v := variantOf()
					var ink s.Color
					if v == ButtonDestructiveOutline {
						ink = t.Foreground
					} else {
						_, _, _, ink = buttonColors(t, v, c.Theme().Dark)
					}
					busy.Spinner(glyph, ink)
				})
			})
		})
	})
	if adj.seam {
		e = joinSeam(e, adj.vertical, func() bool { return c.Direction() == ui.RightToLeft }, func() s.Color {
			_, _, _, fg := buttonColors(theme.ColorsFor(c), variantOf(), c.Theme().Dark)
			return fg
		})
	}
	if o.Ref != nil {
		e.Ref(o.Ref)
	}
	return e
}

func buttonColors(t theme.Palette, v ButtonVariant, dark bool) (bg, hover, pressed, fg s.Color) {
	dim := theme.Effects().HoverOpacity
	switch v {
	case ButtonSecondary, ButtonTertiary:
		return t.Secondary, t.Secondary.Alpha(dim), t.Secondary.Alpha(0.8), t.SecondaryForeground
	case ButtonOutline:
		if dark {
			return t.Input.Alpha(0.32), t.Input.Alpha(0.64), t.Input.Alpha(0.64), t.Foreground
		}
		return t.Popover, t.Accent.Alpha(0.5), t.Accent.Alpha(0.5), t.Foreground
	case ButtonGhost:
		return s.Transparent, t.Accent, t.Accent, t.Foreground
	case ButtonLink:
		return s.Transparent, s.Transparent, s.Transparent, t.Foreground
	case ButtonDanger:
		return t.Destructive, t.Destructive.Alpha(dim), t.Destructive.Alpha(dim), s.RGB(255, 255, 255)
	case ButtonDestructiveOutline:
		bg := t.Popover
		if dark {
			bg = t.Input.Alpha(0.32)
		}
		return bg, t.Destructive.Alpha(0.04), t.Destructive.Alpha(0.04), t.DestructiveForeground
	case ButtonDangerSoft:
		return t.DangerSoft, t.DangerSoftHover, t.DangerSoftHover, t.DestructiveForeground
	}
	return t.Primary, t.Primary.Alpha(dim), t.Primary.Alpha(dim), t.PrimaryForeground
}

// ButtonGroupOrientation selects the join axis.
type ButtonGroupOrientation uint8

const (
	GroupHorizontal ButtonGroupOrientation = iota
	GroupVertical
)

// ButtonGroupOptions controls a joined set of buttons.
type ButtonGroupOptions struct {
	Orientation ButtonGroupOrientation
	FullWidth   bool
	Separators  bool
	Ref         *ui.Element
}

// ButtonGroup builds buttons with only the outer corners rounded, as coss ui
// does. The caller supplies complete button options, avoiding an ambient
// context and keeping each action independently focusable. Separators paint
// a half-height divider at each shared edge instead of taking layout width.
// Adjacent outline edges are removed, and buttons do not scale on press.
func ButtonGroup(o ButtonGroupOptions, buttons ...ButtonOptions) ui.Element {
	vertical := o.Orientation == GroupVertical
	var e ui.Element
	if vertical {
		e = ui.Column().Style(s.Gap(0), s.MinWidth(0))
	} else {
		e = ui.Row().Style(s.Gap(0), s.MinWidth(0))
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
			adj := joinAdjust{
				grouped:  true,
				index:    i,
				count:    n,
				seam:     o.Separators && i > 0,
				vertical: vertical,
			}
			if o.FullWidth && vertical {
				b.FullWidth = true
			}
			item := buttonView(b, adj)
			if vertical {
				item.Style(s.Width(s.Fill))
			}
			if o.FullWidth && !vertical {
				item.Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
			}
		}
	})
	if o.Ref != nil {
		e.Ref(o.Ref)
	}
	return e
}
