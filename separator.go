package mygoui

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Orientation is a horizontal or vertical layout direction.
type Orientation uint8

const (
	Horizontal Orientation = iota
	Vertical
)

// SeparatorColor selects the divider's emphasis.
type SeparatorColor uint8

const (
	SeparatorDefault SeparatorColor = iota
	SeparatorSecondary
	SeparatorTertiary
)

// SeparatorOptions configures a semantic divider.
type SeparatorOptions struct {
	Orientation Orientation
	Color       SeparatorColor
}

// Separator draws a decorative 1 DIP rule. Vertical rules stretch to the row height.
func Separator(o SeparatorOptions) ui.Element {
	c := ui.Current()
	color := func() s.Color {
		t := theme.ColorsFor(c)
		switch o.Color {
		case SeparatorSecondary:
			return t.SeparatorSecondary
		case SeparatorTertiary:
			return t.SeparatorTertiary
		}
		return t.Separator
	}
	attrs := []s.Attr{s.NoShrink(true), s.Background(color)}
	if o.Orientation == Vertical {
		attrs = append(attrs, s.Width(theme.Hairline), s.MinHeight(theme.Space(2)), s.AlignSelf(s.Stretch))
	} else {
		attrs = append(attrs, s.Height(theme.Hairline), s.Width(s.Fill))
	}
	return ui.Box().Style(attrs...).Role(ui.RoleNone)
}
