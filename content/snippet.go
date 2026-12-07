package content

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SnippetOptions configures a one-line snippet. Prefix shows before the
// text, as "$" before a command, and is left out of what is copied. Label
// names the snippet for assistive technology. NoCopy leaves out the button.
type SnippetOptions struct {
	Text   string
	Prefix string
	Label  string
	NoCopy bool
}

// Snippet shows one line of monospace text with a copy button. Text that
// does not fit ends with an ellipsis; the whole text is still copied.
func Snippet(o SnippetOptions) ui.Element {
	c := ui.Current()
	ts := theme.Code()
	ts.Size = codeFontSize
	// The copy button sits closer to the edge than text does.
	end := theme.Scale(10)
	if o.NoCopy {
		end = theme.Scale(theme.Space(4))
	}
	e := ui.Row().Style(
		s.MinWidth(0),
		s.MinHeight(theme.Scale(44)),
		s.Align(s.Center),
		s.Gap(theme.Scale(theme.Space(2))),
		s.Padding(0, end, 0, theme.Scale(theme.Space(4))),
		s.Radius(func() float32 { return theme.RadiusScale().XL }),
		s.Overflow(s.Clip),
		s.Background(func() s.Color { return theme.ColorsFor(c).SurfaceSecondary }),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
	)
	if o.Label != "" {
		e.Role(ui.RoleGroup).Label(o.Label)
	}
	return e.Children(func() {
		// Code reads left to right in a right-to-left interface too.
		line := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.Scale(theme.Space(2)))).Direction(ui.LeftToRight)
		line.Children(func() {
			if o.Prefix != "" {
				style.Text(ui.Text(o.Prefix), ts).
					Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
						s.NoShrink(true),
					).Unselectable()
			}
			style.Text(ui.Text(o.Text), ts).
				Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
					s.MinWidth(0),
					s.SingleLine(true),
				).Selectable()
		})
		if !o.NoCopy {
			CopyButton(CopyButtonOptions{Text: o.Text, Label: copyLabel(o.Label), Size: theme.ButtonSmall})
		}
	})
}
