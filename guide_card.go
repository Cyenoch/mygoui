package mygoui

import (
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GuideCardOptions configures a dismissible tip. Cover is an already-decoded
// picture shown across the top at its own ratio; CoverContent builds a custom
// cover instead. OnDismiss adds the close button: the caller stops rendering
// the card.
type GuideCardOptions struct {
	Title, Description string
	Cover              ui.ImageSource
	CoverContent       func()
	Actions            func()
	OnDismiss          func()
}

// GuideCard is a card introducing a feature: cover, title, description,
// actions and a close button.
func GuideCard(o GuideCardOptions) ui.Element {
	c := ui.Current()
	covered := o.CoverContent != nil || hasImage(o.Cover)
	return Card(CardOptions{Label: o.Title}, func() {
		switch {
		case o.CoverContent != nil:
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Children(o.CoverContent)
		case covered:
			w, h := ui.ImageSize(o.Cover)
			ui.Image(func() ui.ImageSource { return o.Cover }).
				Fit(ui.Cover).Style(s.Width(s.Fill), s.AspectRatio(w/h), s.NoShrink(true)).
				Role(ui.RoleNone)
		}
		if o.Title != "" || o.Description != "" {
			header := CardHeader(func() {
				if o.Title != "" {
					CardTitle(o.Title)
				}
				if o.Description != "" {
					CardDescription(o.Description)
				}
			})
			if o.OnDismiss != nil && !covered {
				// Keep the title clear of the close button.
				header.Style(s.PaddingEnd(theme.Space(6) + theme.ScaleFor(c, theme.Space(6))))
			}
		}
		if o.Actions != nil {
			footer := CardFooter(o.Actions)
			if o.Title != "" || o.Description != "" {
				footer.Style(s.Padding(0, theme.Space(6), theme.Space(6)))
			}
		}
		if o.OnDismiss != nil {
			attrs := []s.Attr{s.Position(s.Absolute), s.Top(theme.Space(2)), s.InsetEnd(theme.Space(2)), s.Radius(theme.RadiusScale().XL)}
			if covered {
				// A cover can be any color; the button keeps its own ground.
				attrs = append(attrs, s.Background(func() s.Color { return theme.ColorsFor(c).Surface }))
			}
			ui.Box().Style(attrs...).Children(func() {
				CloseButton(CloseButtonOptions{Label: locale.M().Close, OnClick: o.OnDismiss})
			})
		}
	})
}
