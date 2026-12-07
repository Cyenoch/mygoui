package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SettingsGroupOptions configures a titled group of settings rows. Action
// builds a control at the end of the header, as a button acting on the
// whole group.
type SettingsGroupOptions struct {
	Title, Description string
	Action             func()
	Rows               []SettingsRow
	// Loading shows LoadingRows skeleton rows while the group has no rows
	// yet. With rows it is a refresh: they dim, ignore input and a line runs
	// along the top of the card.
	Loading     bool
	LoadingFunc func() bool
	LoadingRows int
}

// SettingsRow is one row of a SettingsGroup: a leading icon, a title over a
// subtitle, and Trailing, which builds the row's control or value.
//
// Control is the element the caller captured with .Ref in Trailing, so that the
// title names it for assistive technology; on a plain row a click on the title
// also focuses or toggles it.
//
// OnClick makes the whole row a button with a chevron; its Trailing then
// holds passive content, as the current value. Rows makes the row an
// expander revealing them, open while Expanded, which the row keeps per
// instance when nil, under the row's Title, which then must differ among the
// expanders of a group; an expander's own OnClick is not used.
//
// The trailing control sits beside the text and goes below it where they
// do not fit in one line. Destructive inks the icon and the title with the
// danger color, for a row that deletes or resets. The rows of an expander
// start at the edge of its title.
type SettingsRow struct {
	Icon            *ui.SVG
	Title, Subtitle string
	Trailing        func()
	Control         *ui.Element
	OnClick         func()
	Rows            []SettingsRow
	Expanded        *ui.Signal[bool]
	Disabled        bool
	Destructive     bool
}

// SettingsGroup is a boxed list of settings: a header over one rounded card
// whose rows are separated by hairlines.
func SettingsGroup(o SettingsGroupOptions) ui.Element {
	c := ui.Current()
	isLoading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Scale(theme.Space(2)))).Role(ui.RoleGroup)
	if o.Title != "" {
		root.Label(o.Title)
	}
	if o.Description != "" {
		root.Description(o.Description)
	}
	if o.LoadingFunc != nil {
		root.Busy(isLoading)
	} else {
		root.Busy(o.Loading)
	}
	shown := busy.Show(isLoading)
	return root.Children(func() {
		if o.Title != "" || o.Description != "" || o.Action != nil {
			settingsHeader(&o)
		}
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			card := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Radius(theme.RadiusScale().XL),
				s.Overflow(s.Clip),
				s.Background(func() s.Color { return theme.ColorsFor(c).Card }),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).CardForeground }),
				s.BorderWidth(theme.Hairline),
				s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
			)
			refresh := func() bool { return isLoading() && len(o.Rows) > 0 }
			busy.Dim(card, refresh, shown)
			card.Children(func() {
				if isLoading() && len(o.Rows) == 0 {
					settingsSkeletonRows(&o)
					return
				}
				for i := range o.Rows {
					if i > 0 {
						Separator(SeparatorOptions{})
					}
					settingsRow(&o.Rows[i], 0)
				}
			})
			ui.Show(func() bool { return refresh() || shown.Get() > 0 }, func() {
				busy.Line(shown, theme.RadiusScale().XL)
			})
		})
	})
}

// settingsSkeletonRows stands in for the rows of a group still waiting for
// them: a title bar over a shorter subtitle bar and a control placeholder.
func settingsSkeletonRows(o *SettingsGroupOptions) {
	rows := o.LoadingRows
	if rows <= 0 {
		rows = 3
	}
	SkeletonGroup(SkeletonGroupOptions{}, func() {
		for i := range rows {
			if i > 0 {
				Separator(SeparatorOptions{})
			}
			bar := func(width, height float32) {
				Skeleton(SkeletonOptions{
					Width: theme.Scale(width), Height: theme.Scale(height), Animation: SkeletonNone,
				}).Style(s.Shrink(1), s.MinWidth(0))
			}
			settingsRowFrame(ui.Row().Key(i).Style(s.Width(s.Fill)), 0).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Scale(theme.Space(2))), s.Justify(s.Center), s.Align(s.Start)).Children(func() {
					bar(loadingBarWidths[i%len(loadingBarWidths)]+32, 14)
					bar(loadingBarWidths[(i+2)%len(loadingBarWidths)]+48, 12)
				})
				bar(36, 20)
			})
		}
	}).Style(s.Gap(0))
}

func settingsHeader(o *SettingsGroupOptions) {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.End), s.Gap(theme.ScaleFor(c, theme.Space(3))), s.Padding(0, theme.ScaleFor(c, theme.Space(1)))).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.ScaleFor(c, theme.Space(0.5)))).Children(func() {
			if o.Title != "" {
				style.Text(ui.Text(o.Title), theme.SM()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
					s.FontWeight(s.Weight(theme.WeightMedium)),
				)
			}
			if o.Description != "" {
				style.Text(ui.Text(o.Description), theme.SM()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
			}
		})
		if o.Action != nil {
			ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(o.Action)
		}
	})
}

// settingsRow builds o with its content start inset DIPs further in than a
// top-level row's.
func settingsRow(o *SettingsRow, inset float32) {
	switch {
	case len(o.Rows) > 0:
		settingsExpanderRow(o, inset)
	case o.OnClick != nil:
		settingsPressableRow(o, inset)
	default:
		settingsPlainRow(o, inset)
	}
}

// settingsRowFrame applies the row's box to e, its content inset further
// from the start edge.
func settingsRowFrame(e ui.Element, inset float32) ui.Element {
	padH := theme.Scale(theme.Space(4))
	padV := theme.Scale(theme.Space(2))
	attrs := []s.Attr{
		s.MinWidth(0),
		s.MinHeight(theme.Scale(52)),
		s.Align(s.Center),
		s.Gap(theme.Scale(theme.Space(3))),
		s.Padding(padV, padH),
	}
	if inset > 0 {
		attrs = append(attrs, s.PaddingStart(padH+inset))
	}
	return e.Style(attrs...)
}

// settingsTextInset is how far a row's title starts from the start of its
// content: the icon and the gap after it.
func settingsTextInset(o *SettingsRow) float32 {
	if o.Icon == nil {
		return 0
	}
	return theme.Scale(theme.IconLG) + theme.Scale(theme.Space(3))
}

// settingsRowBody builds the leading icon, then the texts and, if trailing,
// the control after them. The texts ask for a readable measure and the
// control goes below them where the two do not fit side by side. It returns
// the title.
func settingsRowBody(o *SettingsRow, trailing bool) ui.Element {
	c := ui.Current()
	ink := func() s.Color {
		t := theme.ColorsFor(c)
		if o.Destructive {
			return t.Destructive
		}
		return t.CardForeground
	}
	iconInk := func() s.Color {
		t := theme.ColorsFor(c)
		if o.Destructive {
			return t.Destructive
		}
		return t.Muted
	}
	if o.Icon != nil {
		size := theme.ScaleFor(c, theme.IconLG)
		ui.Icon(o.Icon).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(iconInk))
	}
	var title ui.Element
	ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.GapX(theme.ScaleFor(c, theme.Space(3))), s.GapY(theme.ScaleFor(c, theme.Space(2)))).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(theme.ScaleFor(c, 120)), s.MinWidth(0)).Children(func() {
			title = style.Text(ui.Text(o.Title), theme.SM()).Style(
				s.FontWeight(s.Weight(theme.WeightMedium)),
				s.TextColor(ink),
			)
			if o.Subtitle != "" {
				style.Text(ui.Text(o.Subtitle), theme.SM()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
			}
		})
		if trailing {
			settingsTrailing(o)
		}
	})
	return title
}

func settingsTrailing(o *SettingsRow) {
	if o.Trailing == nil {
		return
	}
	c := ui.Current()
	ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(theme.ScaleFor(c, theme.Space(2))),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
	).Children(o.Trailing)
}

// settingsControl returns the control the caller kept via Ref in Trailing, or a
// zero element.
func settingsControl(o *SettingsRow) ui.Element {
	if o.Control == nil {
		return ui.Element{}
	}
	return *o.Control
}

func settingsPlainRow(o *SettingsRow, inset float32) {
	e := style.Disabled(settingsRowFrame(ui.Row().Style(s.Width(s.Fill)), inset), o.Disabled)
	e.Children(func() {
		title := settingsRowBody(o, true)
		if control := settingsControl(o); control.Valid() {
			control.LabelledBy(title)
			if o.Subtitle != "" {
				control.Description(o.Subtitle)
			}
		}
	})
}

// settingsActivatable gives a row that takes a click its hover face and an
// inset focus ring, which the card's clip would otherwise cut.
func settingsActivatable(e ui.Element, o *SettingsRow) ui.Element {
	c := ui.Current()
	e = style.Disabled(e.Label(o.Title).Description(o.Subtitle).FocusRing(false), o.Disabled)
	attrs := []s.Attr{s.Cursor(s.CursorPointer)}
	if !o.Disabled {
		attrs = append(attrs, style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
			h := theme.ColorsFor(c).SurfaceHover
			return s.Transparent, h, h
		}))
	}
	e = e.Style(attrs...)
	ringInset := theme.Scale(theme.Space(1))
	ringRadius := theme.RadiusScale().MD
	ui.Effect(func() {
		_ = e.FocusVisible()
		e.Repaint()
	})
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if e.FocusVisible() {
			p.FocusRing(ui.Rect{X: r.X + ringInset, Y: r.Y + ringInset, W: r.W - 2*ringInset, H: r.H - 2*ringInset}, ringRadius)
		}
	})
	return e
}

func settingsPressableRow(o *SettingsRow, inset float32) {
	c := ui.Current()
	e := settingsRowFrame(ui.ButtonBase().Style(s.Width(s.Fill), s.Justify(s.Start)), inset)
	e = settingsActivatable(e, o)
	if !o.Disabled {
		e.OnClick(o.OnClick)
	}
	e.Children(func() {
		settingsRowBody(o, true)
		size := theme.Scale(theme.IconMD)
		ui.Icon(func() *ui.SVG {
			if c.Direction() == ui.RightToLeft {
				return lucide.ChevronLeft()
			}
			return lucide.ChevronRight()
		}).Style(
			s.Width(size), s.Height(size),
			s.NoShrink(true),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
		)
	})
}

func settingsExpanderRow(o *SettingsRow, inset float32) {
	c := ui.Current()
	// Disabling the whole row also stops its trailing control and the
	// nested rows of an expander left open.
	// The open state belongs to the row's title, not its position, so rows
	// added above it do not hand it on.
	root := style.Disabled(ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)), o.Disabled)
	if o.Title != "" {
		root.Key(o.Title)
	}
	open := o.Expanded
	if open == nil {
		open = ui.NewSignal(false)
	}
	// The rows below start where this row's title does.
	childInset := inset + settingsTextInset(o)
	if o.Icon == nil {
		childInset = inset + theme.Scale(theme.Space(4))
	}
	m := theme.Motion()
	root.Children(func() {
		var parts *ui.CollapsibleParts
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch)).Children(func() {
			parts = ui.CollapsibleBase(open)
			trigger := settingsRowFrame(parts.Trigger.Style(s.Grow(1), s.Basis(0)), inset)
			trigger = settingsActivatable(trigger, o)
			chevron := func() {
				size := theme.Scale(theme.IconMD)
				ui.Icon(lucide.ChevronDown()).Style(
					s.Width(size), s.Height(size),
					s.NoShrink(true),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
					s.Rotate(func() float32 {
						if open.Get() {
							return 180
						}
						return 0
					}),
					ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease}, Pose: true}),
				)
			}
			trigger.Children(func() {
				settingsRowBody(o, false)
				if o.Trailing == nil {
					chevron()
				}
			})
			if o.Trailing != nil {
				// The control cannot sit inside the trigger button. It and the
				// chevron, which ends the row, take the room after it, with the
				// row's own padding at the end.
				end := theme.Scale(theme.Space(4))
				ui.Row().Style(
					s.NoShrink(true),
					s.Align(s.Center),
					s.Gap(theme.Scale(theme.Space(3))),
					s.Padding(s.Pad(0, end, 0, 0).Logical()),
				).Children(func() {
					settingsTrailing(o)
					// A press on the chevron toggles like the trigger; the
					// keyboard has the trigger.
					size := theme.Scale(theme.IconMD)
					ui.Box().Style(
						s.Width(size), s.Height(size),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
					).Role(ui.RoleNone).OnClick(func() {
						if !o.Disabled {
							open.Set(!open.Peek())
						}
					}).Children(chevron)
				})
				if control := settingsControl(o); control.Valid() {
					control.Label(o.Title)
				}
			}
		})
		parts.Panel(func(panel ui.Element) {
			panel.Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground.Alpha(0.5) }),
				s.Enter(s.Collapse(true), s.Opacity(0)),
				s.Exit(s.Collapse(true), s.Opacity(0)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease}}),
			)
			for i := range o.Rows {
				Separator(SeparatorOptions{})
				settingsRow(&o.Rows[i], childInset)
			}
		})
	})
}
