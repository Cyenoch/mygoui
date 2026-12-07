package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmptyStateOptions configures a quiet empty result.
type EmptyStateOptions struct {
	Title, Description string
	Icon               *ui.SVG
	Action             func()
}

// EmptyState centers an icon, title, description and optional recovery action.
// The title is a level-3 heading. With no content it shows the localized
// empty placeholder.
func EmptyState(o EmptyStateOptions) ui.Element {
	c := ui.Current()
	e := ui.Column().Style(s.Gap(theme.Space(6)), s.Padding(theme.Space(12), theme.Space(6)), s.MinWidth(0), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center))
	e.Children(func() {
		if o.Icon == nil && o.Title == "" && o.Description == "" && o.Action == nil {
			style.Text(ui.Text(locale.M().Empty), theme.SM()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
			return
		}
		if o.Icon != nil || o.Title != "" || o.Description != "" {
			ui.Column().Style(s.MaxWidth(384), s.Align(s.Center)).Children(func() {
				if o.Icon != nil {
					attrs := []s.Attr{
						s.Width(36), s.Height(36),
						s.Radius(theme.RadiusScale().MD),
						s.BorderWidth(theme.Hairline),
						s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
						s.Background(func() s.Color { return theme.ColorsFor(c).Card }),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Shadow(func() []s.BoxShadow {
							return style.BoxShadows(theme.SurfaceShadows(c.Theme().Dark))
						}),
					}
					if o.Title != "" || o.Description != "" {
						attrs = append(attrs, s.Margin(0, 0, theme.Space(6), 0))
					}
					ui.Box().Style(attrs...).Children(func() {
						ui.Icon(o.Icon).Style(s.Width(18), s.Height(18), s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }))
					})
				}
				if o.Title != "" {
					ts := theme.XL()
					ts.Heading, ts.Weight = true, theme.WeightBold
					style.Text(ui.Text(o.Title), ts).Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
						s.TextAlign(s.Center),
					).Role(ui.RoleHeading).Level(3)
				}
				if o.Description != "" {
					attrs := []s.Attr{
						s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
						s.TextAlign(s.Center),
					}
					if o.Title != "" {
						attrs = append(attrs, s.Margin(theme.Space(1), 0, 0, 0))
					}
					style.Text(ui.Text(o.Description), theme.SM()).Style(attrs...)
				}
			})
		}
		if o.Action != nil {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(theme.Space(2)), s.Justify(s.Center)).Children(o.Action)
		}
	})
	return e
}

// HeaderOptions configures a section header.
type HeaderOptions struct {
	Text string
}

// Header is a small muted section heading used by menus and lists.
func Header(o HeaderOptions) ui.Element {
	c := ui.Current()
	ts := theme.XS()
	ts.Weight = theme.WeightMedium
	return style.Text(ui.Text(o.Text), ts).Style(
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
		s.Padding(theme.Space(1.5), theme.Space(2), theme.Space(1), theme.Space(2)),
		s.Width(s.Fill),
	)
}
