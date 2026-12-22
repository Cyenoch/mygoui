package headlessexamples

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/history"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func UndoRedo() {
	r := action.NewRegistry()
	stack := history.NewStack(0)
	editor := ui.Column().Style(s.Align(s.Center), s.Gap(8))
	specs := headless.UndoRedo(stack, "undo", "redo")
	r.RegisterAll(specs...)
	for _, spec := range specs {
		key, _ := spec.Shortcuts[0].SingleShortcut()
		editor.OnShortcut(key.Mods, key.Key, func() { r.Invoke(spec.ID, action.SourceShortcut) })
	}
	editor.Children(func() {
		ui.Textf("Shapes: %d", ui.NewMemo(stack.State)).Role(ui.RoleStatus)
		ui.Button("Add shape").OnClick(func() { stack.Push(stack.Peek()+1, history.WithLabel("Add shape")) })
		ui.Row().Style(s.Gap(6)).Children(func() {
			for _, id := range []action.ID{"undo", "redo"} {
				binding := r.Binding(id)
				ui.Button(func() string { return binding.Get().Label }).
					Disabled(func() bool { return !binding.Get().Enabled }).
					OnClick(func() { r.Invoke(id, action.SourceButton) })
			}
		})
	})
}
