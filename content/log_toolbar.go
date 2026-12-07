package content

import (
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// logToolbar is the search field and the toggles above the lines.
func logToolbar(st *LogViewerState, o *LogViewerOptions, totalOf func() int) {
	c := ui.Current()
	m := locale.M()
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Scale(theme.Space(2))),
		mygostyle.Padding(theme.Scale(theme.Space(1.5)), theme.Scale(theme.Space(2))),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.BorderWidth(0, 0, theme.Hairline, 0),
	).Children(func() {
		searchField(st.query, &st.searchEl, nil)
		// A button keeps its own alignment, so the row around them
		// centers them against the field.
		ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Scale(theme.Space(1)))).Children(func() {
			if o.Level != nil {
				for _, l := range []struct {
					level LogLevel
					label string
					icon  *ui.SVG
				}{
					{LogDebug, m.LevelDebug, lucide.Bug()},
					{LogInfo, m.LevelInfo, lucide.Info()},
					{LogWarning, m.LevelWarning, lucide.TriangleAlert()},
					{LogError, m.LevelError, lucide.CircleX()},
				} {
					on := ui.NewSignal(st.levels.Peek().has(l.level))
					ui.Watch(func() bool { return st.levels.Get().has(l.level) }, func(v, _ bool) { on.Set(v) })
					mygoui.ToggleButton(mygoui.ToggleButtonOptions{
						Label: l.label, Icon: l.icon, IconOnly: true, Variant: mygoui.ToggleOutline,
						Size: theme.ButtonSmall, Selected: on,
						OnChange: func(v bool) { st.levels.Set(st.levels.Peek().toggled(l.level, v)) },
					})
				}
			}
			wrapOn := ui.NewSignal(!st.noWrap.Peek())
			ui.Watch(func() bool { return !st.noWrap.Get() }, func(v, _ bool) { wrapOn.Set(v) })
			mygoui.ToggleButton(mygoui.ToggleButtonOptions{
				Label: m.WrapLines, Icon: lucide.WrapText(), IconOnly: true, Variant: mygoui.ToggleOutline,
				Size: theme.ButtonSmall, Selected: wrapOn,
				OnChange: func(v bool) { st.noWrap.Set(!v) },
			})
			ui.Show(st.filtering, func() {
				ts := theme.Code()
				ts.Size, ts.LineHeight = codeFontSize-1, codeLineHeight
				style.Text(ui.Text(func() string {
					return groupDigits(len(st.rowsSig.Get())) + " / " + groupDigits(totalOf())
				}), ts).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
					mygostyle.NoShrink(true),
					mygostyle.MarginStart(theme.Scale(theme.Space(2))),
				).Key("count").Unselectable().Role(ui.RoleStatus)
			})
		})
	})
}

// groupDigits writes n with a comma between thousands.
func groupDigits(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
