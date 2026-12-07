package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypographyOptions selects a semantic theme role and emphasis.
type TypographyOptions struct {
	Type       theme.SemanticType
	Muted      bool
	Truncate   bool
	Align      s.Alignment
	Weight     int
	Selectable bool
	Level      int
}

// Typography renders a semantic theme type role. Headings expose a heading
// role and level to assistive technology; body and code remain ordinary text.
func Typography(text string, o TypographyOptions) ui.Element {
	c := ui.Current()
	ts := o.Type.Style()
	if o.Weight != 0 {
		ts.Weight = o.Weight
	}
	attrs := []s.Attr{s.TextAlign(o.Align)}
	if o.Muted {
		attrs = append(attrs, s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }))
	} else {
		attrs = append(attrs, s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }))
	}
	if o.Type == theme.TypeCode {
		// The code role uses an inline chip on the default fill.
		attrs = append(attrs,
			s.Background(func() s.Color { return theme.ColorsFor(c).Default }),
			s.Radius(theme.RadiusScale().MD),
			s.Padding(theme.Space(0.5), theme.Space(1.5)),
			s.AlignSelf(s.Start),
		)
	}
	if o.Truncate {
		attrs = append(attrs, s.SingleLine(true))
	}
	e := style.Text(ui.Text(text), ts).Style(attrs...)
	if o.Selectable {
		e.Selectable()
	}
	if o.Type >= theme.TypeH1 && o.Type <= theme.TypeH6 {
		level := o.Level
		if level == 0 {
			level = int(o.Type-theme.TypeH1) + 1
		}
		e.Role(ui.RoleHeading).Level(level)
	}
	return e
}

// Heading renders a heading level 1–6.
func Heading(level int, text string) ui.Element {
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}
	return Typography(text, TypographyOptions{
		Type:  theme.SemanticType(int(theme.TypeH1) + level - 1),
		Level: level,
	})
}

// Paragraph renders selectable body copy at base or small size.
func Paragraph(text string, small bool) ui.Element {
	t := theme.TypeBody
	if small {
		t = theme.TypeBodySM
	}
	return Typography(text, TypographyOptions{Type: t, Selectable: true})
}

// Code renders selectable inline code.
func Code(text string) ui.Element {
	return Typography(text, TypographyOptions{Type: theme.TypeCode, Selectable: true})
}

// Prose arranges caller-composed typography with an 8 DIP gap.
func Prose(body func()) ui.Element {
	c := ui.Current()
	return ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.Space(2)),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
	).Children(body)
}
