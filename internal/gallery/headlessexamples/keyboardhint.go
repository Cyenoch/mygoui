package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func KeyboardHint() {
	r := action.NewRegistry(action.RegistryOptions{HintMode: action.HintActive, WithoutRootObserver: true})
	action.Mount(r)
	pinned := ui.NewSignal(false)
	r.Register(action.Spec{
		ID: "pin", Label: "Toggle pin",
		Shortcuts: []action.Chord{action.Single(ui.Cmd|ui.Shift, ui.KeyI)},
		Run:       func(action.ExecContext) { pinned.Set(!pinned.Peek()) },
	})
	ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
		ui.Toggle(pinned, "Pin note").KeyShortcuts(ui.Cmd|ui.Shift, ui.KeyI)
		headless.KeyboardHint(r, "pin").Style(s.Padding(3, 6), s.Radius(5), s.Background(s.Palette.Surface))
	})
}
