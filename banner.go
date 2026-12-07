package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BannerOptions configures a message bar. Status tints it as an Alert's
// does. Action builds its controls after the text. OnDismiss adds a close
// button and is called when it is pressed: the caller stops building the
// banner.
type BannerOptions struct {
	Text   string
	Status StatusColor
	Icon   *ui.SVG
	// ShowIcon uses the status glyph when Icon is nil.
	ShowIcon  bool
	Action    func()
	OnDismiss func()
}

func bannerColors(c *ui.Context, status StatusColor) (border, fill, iconInk s.Color) {
	t := theme.ColorsFor(c)
	border, fill, iconInk = t.Border, t.MutedBackground, t.MutedForeground
	if status != ColorDefault {
		st := statusColors(&t, status)
		border, fill, iconInk = st.Solid.Alpha(0.32), st.Solid.Alpha(0.08), st.Solid
	}
	return border, fill, iconInk
}

// Banner is a persistent message bar for the top of a window or a pane: one
// square row from edge to edge, ruled along its bottom. An Alert is the
// rounded callout within content. Its role is an Alert's. The text takes
// the width the icon and the close button leave, and the actions wrap below
// it when there is no room beside it. When the caller stops building it
// after OnDismiss, the bar fades out over the reveal duration; what follows it
// moves up at once unless the caller gives it a Position transition.
func Banner(o BannerOptions) ui.Element {
	c := ui.Current()
	// Everything is centered on the first line, which is as tall as the
	// close button, so that a message of several lines keeps its icon, its
	// actions and its close button at the top.
	line := theme.ScaleFor(c, bannerLine)
	m := theme.Motion()
	e := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Start),
		s.Gap(theme.Space(2)),
		s.Padding(theme.Space(1.5), theme.Space(3)),
		s.MinHeight(theme.ScaleFor(c, theme.Space(10))),
		s.Background(func() s.Color { _, fill, _ := bannerColors(c, o.Status); return fill }),
		s.BorderColor(func() s.Color { border, _, _ := bannerColors(c, o.Status); return border }),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
		s.BorderWidth(0, 0, theme.Hairline, 0),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation:    ui.Animation{Duration: m.State, Ease: m.Ease},
			Colors:       true,
			Opacity:      true,
			ExitDuration: m.Reveal,
			ExitEase:     ui.EaseInOut,
		}),
	).Role(messageRole(o.Status)).Label(o.Text)
	return e.Children(func() {
		icon := o.Icon
		if icon == nil && o.ShowIcon {
			icon = StatusIcon(o.Status)
		}
		if icon != nil {
			glyph := theme.Scale(theme.IconMD)
			ui.Row().Style(s.Height(line), s.NoShrink(true), s.Align(s.Center)).Children(func() {
				ui.Icon(icon).Style(
					s.Width(glyph),
					s.Height(glyph),
					s.TextColor(func() s.Color { _, _, ink := bannerColors(c, o.Status); return ink }),
				).Role(ui.RoleNone)
			})
		}
		// The text and the actions share rows that wrap: the text asks for
		// a readable measure, and the actions go under it when they do not
		// fit beside it.
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Wrap(true), s.GapX(theme.Space(2)), s.Align(s.Start)).Children(func() {
			pad := (line - theme.SM().LineHeight*theme.TextScale()) / 2
			style.Text(ui.Text(o.Text), theme.SM()).Style(s.Grow(1), s.Basis(theme.Scale(160)), s.MinWidth(0), s.Padding(pad, 0))
			if o.Action != nil {
				ui.Row().Style(s.NoShrink(true), s.MinHeight(line), s.Align(s.Center), s.Gap(theme.Space(2))).Children(o.Action)
			}
		})
		if o.OnDismiss != nil {
			ui.Row().Style(s.Height(line), s.NoShrink(true), s.Align(s.Center)).Children(func() {
				CloseButton(CloseButtonOptions{Label: locale.M().Close, OnClick: o.OnDismiss})
			})
		}
	})
}

// bannerLine is the height of the first line of a banner, in DIPs.
const bannerLine = 28
