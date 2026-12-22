package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func CommandPalette() {
	state := command.NewState()
	state.Width, state.Height = 420, 196
	state.Placeholder = "Find a workspace command"
	r := action.NewRegistry(action.RegistryOptions{WithoutRootObserver: true})
	action.Mount(r)
	page := ui.NewSignal("Inbox")
	r.Register(action.Spec{
		ID: "open", Label: "Open commands",
		Shortcuts: []action.Chord{action.Single(ui.Cmd|ui.Shift, ui.KeyP)},
		Run:       func(action.ExecContext) { state.Open.Set(!state.Open.Peek()) },
	})
	for _, name := range []string{"Inbox", "Projects", "Archive"} {
		r.Register(action.Spec{
			ID: action.ID(name), Category: "Navigate", Label: "Go to " + name, Keywords: "workspace",
			Enabled: func() bool { return page.Get() != name },
			Run:     func(action.ExecContext) { page.Set(name) },
		})
	}
	r.Register(action.Spec{
		ID: "next", Category: "Read", Label: "Open next message",
		Run: func(action.ExecContext) { page.Set("Next message") },
	})
	ui.Column().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Text(page).Role(ui.RoleStatus)
		ui.Button("Open commands").OnClick(func() { r.Invoke("open", action.SourceButton) })
	})
	headless.CommandPalette(state, r, "open", headless.CommandPaletteView{
		Panel: func(backdrop, panel ui.Element) {
			backdrop.Style(s.Background(s.RGBA(0, 0, 0, .28)))
			panel.Style(s.Padding(12), s.Gap(8), s.Radius(14), s.Background(s.Palette.Surface))
		},
		Search: func(bar ui.Element, field func() *ui.TextInputElement) {
			bar.Style(s.Align(s.Center), s.Gap(8))
			field().Style(s.Grow(1), s.MinWidth(0), s.Padding(8))
			ui.Button("Close").OnClick(func() { state.Open.Set(false) })
		},
		Heading: func(group string, row ui.ListRow) {
			row.Element().Style(s.Padding(5, 8))
			ui.Text(group).Role(ui.RoleHeading).Level(3).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		},
		Row: func(item command.Item, row ui.ListRow) {
			row.Element().Style(s.Padding(8), s.Radius(7), s.Disabled(s.Opacity(.5)))
			ui.Text(item.Title)
		},
	})
}
