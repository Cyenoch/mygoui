package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertOptions configures a status callout.
type AlertOptions struct {
	Title, Description string
	Status             StatusColor
	Icon               *ui.SVG
	// ShowIcon uses the status glyph when Icon is nil.
	ShowIcon bool
	Action   func()
}

// messageRole is how urgently a message of status is announced.
func messageRole(status StatusColor) ui.AccessRole {
	if status == ColorDanger {
		return ui.RoleAlert
	}
	return ui.RoleStatus
}

func alertColors(c *ui.Context, status StatusColor) (border, fill, iconInk s.Color) {
	t := theme.ColorsFor(c)
	border, fill, iconInk = t.Border, s.Transparent, t.MutedForeground
	if status != ColorDefault {
		st := statusColors(&t, status)
		border, fill, iconInk = st.Solid.Alpha(0.32), st.Solid.Alpha(0.04), st.Solid
	} else if c.Theme().Dark {
		fill = t.Input.Alpha(0.32)
	}
	return border, fill, iconInk
}

// Alert renders a status callout with an optional icon and action. A danger
// alert is an alert, which screen readers announce at once; the others are a
// polite status.
func Alert(o AlertOptions) ui.Element {
	c := ui.Current()
	e := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Start),
		s.Gap(theme.Space(2)),
		s.Padding(theme.Space(3), theme.Space(3.5)),
		s.Radius(func() float32 { return theme.RadiusScale().XL }),
		s.Background(func() s.Color { _, fill, _ := alertColors(c, o.Status); return fill }),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { border, _, _ := alertColors(c, o.Status); return border }),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).SurfaceForeground }),
		appearTransition(),
	).Role(messageRole(o.Status)).Label(o.Title).Description(o.Description)
	e.Children(func() {
		icon := o.Icon
		if icon == nil && o.ShowIcon {
			icon = StatusIcon(o.Status)
		}
		if icon != nil {
			glyph := theme.Scale(theme.IconMD)
			ui.Row().Style(
				s.Padding(theme.Space(0.5), 0, theme.Space(0.5), 0),
				s.NoShrink(true),
				s.TextColor(func() s.Color { _, _, ink := alertColors(c, o.Status); return ink }),
			).Children(func() {
				ui.Icon(icon).Style(s.Width(glyph), s.Height(glyph), s.NoShrink(true))
			})
		}
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Wrap(true), s.Gap(theme.Space(2)), s.Align(s.Center)).Children(func() {
			if o.Title != "" || o.Description != "" {
				ui.Column().Style(s.Grow(1), s.Basis(theme.Scale(120)), s.MinWidth(0), s.Gap(theme.Space(0.5)), s.Align(s.Start)).Children(func() {
					if o.Title != "" {
						ts := theme.SM()
						ts.Weight = theme.WeightMedium
						style.Text(ui.Text(o.Title), ts).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }))
					}
					if o.Description != "" {
						style.Text(ui.Text(o.Description), theme.SM()).
							Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground })).Selectable()
					}
				})
			}
			if o.Action != nil {
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(o.Action)
			}
		})
	})
	return e
}
