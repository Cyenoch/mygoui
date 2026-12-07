package content

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// searchField is the query field of a viewer's toolbar: a search icon, the
// text bound to query, and a clear button while it holds text. Escape
// clears it before a shortcut around the viewer sees the key, and clearing
// leaves the focus in the field; onKey, when set, sees the other keys and
// reports whether it took one.
func searchField(query *ui.Signal[string], focus *ui.Element, onKey func(ui.TextKey) bool) {
	c := ui.Current()
	m := locale.M()
	row := ui.Row().Style(s.Align(s.Center), s.MinHeight(theme.Scale(theme.HeightButtonSM)), s.Grow(1), s.MinWidth(0))
	row = formstyle.Surface(row, false, false, false)
	iconSize := theme.Scale(theme.IconMD)
	clear := func() {
		if query.Peek() == "" {
			return
		}
		query.Set("")
		if focus != nil && focus.Valid() {
			focus.Focus()
		}
	}
	row.Children(func() {
		ui.Icon(lucide.Search()).Style(
			s.Width(iconSize),
			s.Height(iconSize),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).FieldPlaceholder }),
			s.NoShrink(true),
			s.MarginStart(theme.Space(2)),
		)
		in := ui.TextInputBase(query).Placeholder(m.Search).OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 && query.Peek() != "" {
				clear()
				return true
			}
			if onKey != nil {
				return onKey(k)
			}
			return false
		})
		formstyle.Text(in.Element).
			Ref(focus).
			Label(m.Search).
			Style(
				s.Grow(1),
				s.MinWidth(0),
				s.PaddingStart(theme.Space(2)),
				s.PaddingEnd(theme.Space(2)),
				s.PaddingY(theme.Scale(3)),
			)
		ui.Show(func() bool { return query.Get() != "" }, func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: m.Clear, Icon: lucide.X(), IconOnly: true, Variant: mygoui.ButtonGhost,
				Size: theme.ButtonSmall, OnClick: clear,
			}).Style(s.NoShrink(true), s.MarginEnd(theme.Space(1)))
		})
	})
}
