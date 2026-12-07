package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListGroupOptions configures a native list group.
type ListGroupOptions struct {
	Variant SurfaceVariant
	Label   string
}

// ListGroup is a rounded surface containing related rows: a list named by
// Label, whose ListGroupItems are its items.
func ListGroup(o ListGroupOptions, body func()) ui.Element {
	c := ui.Current()
	shadowed := o.Variant != SurfaceTransparent
	groupColors := func() (bg, fg s.Color) {
		t := theme.ColorsFor(c)
		switch o.Variant {
		case SurfaceSecondary:
			return t.SurfaceSecondary, t.SurfaceSecondaryForeground
		case SurfaceTertiary:
			return t.SurfaceTertiary, t.SurfaceTertiaryForeground
		case SurfaceTransparent:
			return s.Transparent, t.Foreground
		default:
			return t.Surface, t.SurfaceForeground
		}
	}
	radius := min(theme.Space(8), theme.RadiusScale().XXXL)
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(0),
		s.Radius(radius),
		s.Overflow(s.Clip),
		s.Background(func() s.Color { bg, _ := groupColors(); return bg }),
		s.TextColor(func() s.Color { _, fg := groupColors(); return fg }),
	}
	if shadowed {
		attrs = append(attrs, s.Shadow(func() []s.BoxShadow {
			return style.BoxShadows(theme.SurfaceShadows(c.Theme().Dark))
		}))
	}
	e := ui.Column().Style(attrs...).Role(ui.RoleList).Label(o.Label)
	return e.Children(body)
}

// ListGroupItemOptions configures one row.
type ListGroupItemOptions struct {
	Title, Description string
	Prefix, Suffix     func()
	Chevron            bool
	Disabled           bool
	OnClick            func()
}

// ListGroupItem renders a 16 DIP padded list item with an optional chevron,
// which points along the reading direction. With OnClick the row is a native
// button inside the item. Prefix and suffix callbacks own their layout.
func ListGroupItem(o ListGroupItemOptions) ui.Element {
	if o.OnClick == nil || o.Disabled {
		return listGroupRow(ui.Row().Role(ui.RoleListItem), o)
	}
	item := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleListItem).Label(o.Title)
	return item.Children(func() { listGroupRow(ui.ButtonBase().Style(s.Justify(s.Start)), o) })
}

func listGroupRow(e ui.Element, o ListGroupItemOptions) ui.Element {
	c := ui.Current()
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(theme.Space(3)),
		s.Padding(theme.Space(4)),
	}
	if o.OnClick != nil && !o.Disabled {
		attrs = append(attrs,
			s.Cursor(s.CursorPointer),
			style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
				hoverColor := theme.ColorsFor(c).SurfaceHover
				return s.Transparent, hoverColor, hoverColor
			}),
		)
		e = e.OnClick(o.OnClick).FocusRing(true)
	}
	e = e.Style(attrs...).Label(o.Title).Description(o.Description)
	e.Children(func() {
		if o.Prefix != nil {
			o.Prefix()
		}
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			if o.Title != "" {
				// The title inherits the group's surface foreground.
				style.Text(ui.Text(o.Title), theme.Base()).
					Style(s.FontWeight(s.Weight(theme.WeightMedium)), s.SingleLine(true))
			}
			if o.Description != "" {
				style.Text(ui.Text(o.Description), theme.SM()).
					Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }), s.SingleLine(true))
			}
		})
		if o.Suffix != nil {
			o.Suffix()
		}
		if o.Chevron {
			glyph := theme.ScaleFor(c, theme.IconMD)
			ui.Icon(func() *ui.SVG {
				if c.Direction() == ui.RightToLeft {
					return lucide.ChevronLeft()
				}
				return lucide.ChevronRight()
			}).Style(s.Width(glyph), s.Height(glyph), s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
		}
	})
	return style.Disabled(e, o.Disabled)
}
