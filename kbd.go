package mygoui

import (
	"strings"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KbdOptions configures a keyboard chord.
type KbdOptions struct {
	Keys []string
	// Light removes the default background.
	Light bool
}

// Kbd renders one coss ui keycap. Multiple keys form a chord separated by a
// thin gap, with the concatenated chord as its accessible text.
func Kbd(o KbdOptions) ui.Element {
	c := ui.Current()
	background := func() s.Color {
		if o.Light {
			return s.Transparent
		}
		return theme.ColorsFor(c).MutedBackground
	}
	label := strings.Join(o.Keys, " ")
	e := ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Start),
		s.Gap(theme.Space(1)),
		s.MinHeight(theme.Scale(theme.HeightKbd)),
		s.MinWidth(theme.Scale(theme.HeightKbd)),
		s.Padding(0, theme.Space(1), 0, theme.Space(1)),
		s.Radius(4),
		s.Background(background),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
	).Label(label)
	e.Children(func() {
		ts := theme.XS()
		ts.Weight = theme.WeightMedium
		for _, key := range o.Keys {
			style.Text(ui.Text(key), ts).Style(s.SingleLine(true))
		}
	})
	return e
}

// KbdGroup renders each key in a chord as a separate keycap.
func KbdGroup(o KbdOptions) ui.Element {
	e := ui.Row().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(theme.Space(1))).Label(strings.Join(o.Keys, " "))
	return e.Children(func() {
		for _, key := range o.Keys {
			Kbd(KbdOptions{Keys: []string{key}, Light: o.Light})
		}
	})
}
