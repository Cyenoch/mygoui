package mygoui

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ResultOptions configures the outcome of an operation. Status picks the
// tint and the default icon; Icon replaces the glyph and keeps the tint.
type ResultOptions struct {
	Status             StatusColor
	Title, Description string
	Icon               *ui.SVG
	// Actions builds the buttons under the text.
	Actions func()
	// Content builds supporting detail under the actions.
	Content func()
}

// Result centers a status icon, title, description, actions and optional
// detail. Text and actions are an EmptyState; the icon carries the status,
// which assistive technology reads as an image named by it.
func Result(o ResultOptions) ui.Element {
	c := ui.Current()
	icon := o.Icon
	if icon == nil {
		icon = StatusIcon(o.Status)
	}
	e := ui.Column().Style(s.Gap(theme.Space(6)), s.Padding(theme.Space(12), theme.Space(6)), s.MinWidth(0), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center))
	return e.Children(func() {
		// EmptyState's icon tile, tinted with the status.
		size, glyph := theme.Scale(36), theme.Scale(18)
		statusMark(ui.Box(), o.Status).Style(
			s.Width(size),
			s.Height(size),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(theme.RadiusScale().MD),
			s.BorderWidth(theme.Hairline),
			s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
			s.Background(func() s.Color {
				t := theme.ColorsFor(c)
				return statusColors(&t, o.Status).Soft.Over(t.Card)
			}),
		).Children(func() {
			ui.Icon(icon).Style(
				s.Width(glyph),
				s.Height(glyph),
				s.TextColor(func() s.Color {
					t := theme.ColorsFor(c)
					return statusColors(&t, o.Status).Foreground
				}),
			).Role(ui.RoleNone)
		})
		if o.Title != "" || o.Description != "" || o.Actions != nil {
			EmptyState(EmptyStateOptions{
				Title: o.Title, Description: o.Description, Action: o.Actions,
			}).Style(s.Padding(0))
		}
		if o.Content != nil {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(o.Content)
		}
	})
}
