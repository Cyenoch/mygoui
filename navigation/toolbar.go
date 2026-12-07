package navigation

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolbarOptions configures a toolbar. Items builds its controls; use
// ToolbarSeparator between groups. Attached gives the toolbar a bordered card surface.
type ToolbarOptions struct {
	Orientation mygoui.Orientation
	Attached    bool
	Label       string
	Items       func()
}

// Toolbar groups controls into one focus stop whose arrows move between
// them: Left and Right in a horizontal toolbar, Up and Down in a vertical
// one, with Home and End at the ends. Assistive technology sees a toolbar
// named by Label, running the way of its orientation.
func Toolbar(o ToolbarOptions) ui.Element {
	c := ui.Current()
	vertical := o.Orientation == mygoui.Vertical
	attrs := []s.Attr{s.NoShrink(true), s.MinWidth(0), s.Gap(scale(theme.Space(2)))}
	if vertical {
		attrs = append(attrs, s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start))
	} else {
		attrs = append(attrs, s.Direction(s.Horizontal), s.Align(s.Center))
	}
	if o.Attached {
		radius := theme.RadiusScale().XL
		attrs = append(attrs,
			s.Background(func() s.Color { return theme.ColorsFor(c).Card }),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).CardForeground }),
			s.BorderWidth(theme.Hairline),
			s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
			s.Radius(radius),
			s.Overflow(s.Clip),
			s.Padding(scale(theme.Space(1))),
		)
	}
	root := ui.Box().Style(attrs...).Role(ui.RoleToolbar)
	if vertical {
		root.FocusGroup(ui.Vertical).Orientation(ui.Vertical)
	} else {
		root.FocusGroup(ui.Horizontal).Orientation(ui.Horizontal)
	}
	if o.Label != "" {
		root.Label(o.Label)
	}
	root.Children(o.Items)
	return root
}

// ToolbarSeparator draws a rule between groups of toolbar controls:
// a short vertical rule in a horizontal toolbar and a short horizontal rule
// in a vertical one, exposed as a separator running that way. Orientation
// is explicit because Go composition has no ambient toolbar context.
func ToolbarSeparator(orientation mygoui.Orientation) ui.Element {
	c := ui.Current()
	vertical := orientation == mygoui.Vertical
	attrs := []s.Attr{
		s.NoShrink(true),
		s.AlignSelf(s.Center),
		s.Background(func() s.Color { return theme.ColorsFor(c).Separator }),
	}
	var uiOrient ui.Orientation
	if vertical {
		attrs = append(attrs, s.Width(scale(theme.Space(5))), s.Height(hairline))
		uiOrient = ui.Horizontal
	} else {
		attrs = append(attrs, s.Width(hairline), s.Height(scale(theme.Space(5))))
		uiOrient = ui.Vertical
	}
	return ui.Box().Style(attrs...).Role(ui.RoleSeparator).Orientation(uiOrient)
}
