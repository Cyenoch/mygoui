package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func SwipeActions() {
	archived := ui.NewSignal(false)
	flagged := ui.NewSignal(false)
	open := ui.NewSignal(headless.SwipeDirection(0))
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(360), s.Radius(12), s.Overflow(s.Clip)).Children(func() {
		ui.Show(archived, func() {
			ui.Row().Style(s.Height(72), s.Padding(0, 14), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Background(s.Palette.Surface)).Children(func() {
				ui.Text("Message archived")
				ui.Button("Undo").OnClick(func() { archived.Set(false) })
			})
		}, func() {
			action := func(text func() string, color s.Color) func(ui.Element) {
				return func(b ui.Element) {
					b.Label(text).Style(s.Background(color), s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Focused(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).
						Children(func() { ui.Text(text) })
				}
			}
			flag := func() string {
				if flagged.Get() {
					return "Unflag"
				}
				return "Flag"
			}
			headless.SwipeActions(open, "Message actions for Maya Chen", headless.SwipeActionsOptions{
				Width: 68,
				Left: []headless.SwipeAction{{
					Label: "Archive", OnClick: func() { archived.Set(true) },
					Render: action(func() string { return "Archive" }, s.Palette.SurfacePressed),
				}},
				Right: []headless.SwipeAction{{
					Label: "Flag", OnClick: func() { flagged.Set(!flagged.Peek()) },
					Render: action(flag, s.Palette.Selection),
				}},
			}, func(b ui.Element) {
				b.Style(s.Height(72), s.Padding(0, 16), s.Justify(s.Center), s.Gap(4), s.Direction(s.Vertical), s.Align(s.Center),
					s.Background(s.Palette.Surface), s.Focused(s.Background(s.Palette.SurfaceHover))).Children(func() {
					ui.Text(func() string {
						if flagged.Get() {
							return "Maya Chen  ★"
						}
						return "Maya Chen"
					}).Style(s.FontWeight(s.Semibold))
					ui.Text("Launch notes").Style(s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}
