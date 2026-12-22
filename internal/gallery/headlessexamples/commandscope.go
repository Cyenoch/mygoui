package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func CommandScope() {
	r := action.NewRegistry(action.RegistryOptions{WithoutRootObserver: true})
	action.Mount(r)
	editing := ui.NewSignal(true)
	count := ui.NewSignal(0)
	headless.CommandScope(r, "editor", editing, action.Spec{
		ID: "add", Label: "Add note",
		Shortcuts: []action.Chord{action.Single(ui.Cmd|ui.Shift, ui.KeyN)},
		Run:       func(action.ExecContext) { count.Set(count.Peek() + 1) },
	})
	ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Checkbox(editing, "Edit notes")
		ui.Textf("Notes: %d", count)
		ui.Button("Add note").Disabled(func() bool { return !r.Binding("add").Get().Enabled }).OnClick(func() { r.Invoke("add", action.SourceButton) })
	})
}
