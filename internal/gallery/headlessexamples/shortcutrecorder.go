package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ShortcutRecorder() {
	r := action.NewRegistry(action.RegistryOptions{WithoutRootObserver: true})
	action.Mount(r)
	count := ui.NewSignal(0)
	r.Register(action.Spec{
		ID: "mark", Label: "Add marker",
		Shortcuts: []action.Chord{action.Single(ui.Cmd|ui.Shift, ui.KeyM)},
		Run:       func(action.ExecContext) { count.Set(count.Peek() + 1) },
	})
	ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Textf("Markers: %d", count).Role(ui.RoleStatus)
		headless.ShortcutRecorder(r, "mark", "Add marker shortcut")
		ui.Button("Reset shortcut").OnClick(func() { r.ResetShortcuts("mark") })
	})
}
