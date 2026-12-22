package headless_test

import (
	"slices"
	"testing"

	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/history"
	"github.com/Cyenoch/mygoui/headless"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func TestCommandNativeScopeHistory(t *testing.T) {
	r := action.NewRegistry()
	stack := history.NewStack(0)
	active, mounted := ui.NewSignal(true), ui.NewSignal(true)
	specs := headless.UndoRedo(stack, "undo", "redo")
	tt := ui.NewTester(func() {
		action.Mount(r)
		ui.Show(mounted, func() { headless.CommandScope(r, "canvas", active, specs...) })
		headless.KeyboardHint(r, "redo")
		ui.Textf("%d", ui.NewMemo(stack.State))
	}, 320, 220)
	defer tt.Close()
	defer assertCleanReactivity(t, tt)
	stack.Push(1)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	if !tt.HasExactText("0") || r.Binding("undo").Peek().Enabled || !r.Binding("redo").Peek().Enabled {
		t.Fatal("history cursor did not update the commands")
	}
	active.Set(false)
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if !tt.HasExactText("0") || r.Binding("redo").Peek().Visible {
		t.Fatal("inactive editor handled redo")
	}
	r.SetHintMode(action.HintAll)
	tt.Frame()
	if !tt.HasExactText(ui.ShortcutText(ui.Cmd|ui.Shift, ui.KeyZ)) {
		t.Fatal("HintAll lost the inactive editor shortcut")
	}
	active.Set(true)
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if !tt.HasExactText("1") {
		t.Fatal("redo did not resume")
	}
	mounted.Set(false)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	if !tt.HasExactText("1") || len(r.Shortcuts("undo")) != 0 {
		t.Fatal("unmounted editor kept its commands")
	}
	mounted.Set(true)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	stack.Push(2)
	tt.Frame()
	if !tt.HasExactText("2") || r.Binding("redo").Peek().Enabled {
		t.Fatal("new edit left a redo branch")
	}
}

func TestCommandNativeRecorderAndHint(t *testing.T) {
	r := action.NewRegistry(action.RegistryOptions{HintMode: action.HintActive})
	var runs int
	alternate := action.MustChord("g i")
	r.RegisterAll(
		action.Spec{ID: "pin", Label: "Pin", Shortcuts: []action.Chord{action.Single(ui.Cmd, ui.KeyP), alternate}, Run: func(action.ExecContext) { runs++ }},
		action.Spec{ID: "open", Label: "Open", Shortcuts: []action.Chord{action.Single(ui.Cmd, ui.KeyK)}, Run: func(action.ExecContext) { t.Error("recording invoked another command") }},
	)
	tt := ui.NewTester(func() {
		action.Mount(r)
		headless.ShortcutRecorder(r, "pin", "Pin shortcut")
		headless.KeyboardHint(r, "pin")
	}, 360, 180)
	defer tt.Close()
	defer assertCleanReactivity(t, tt)
	if err := tt.Focus("Pin shortcut"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Cmd, ui.KeyK)
	if !tt.CapturingKeys() || r.Shortcuts("pin")[0][0].Key != ui.KeyP {
		t.Fatal("accepted a conflicting shortcut")
	}
	tt.Key(ui.Cmd, ui.KeyJ)
	tt.Key(ui.Cmd, ui.KeyP)
	tt.Key(ui.Cmd, ui.KeyJ)
	if runs != 1 || !tt.HasExactText(ui.ShortcutText(ui.Cmd, ui.KeyJ)) {
		t.Fatalf("runs %d, labels %v", runs, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyBackspace)
	if chords := r.Shortcuts("pin"); len(chords) != 1 || !slices.Equal(chords[0], alternate) || !tt.HasExactText(alternate.String()) {
		t.Fatalf("after clearing: %v %v", chords, tt.Texts())
	}
	r.ResetShortcuts("pin")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyP)
	if runs != 2 || !tt.HasExactText(ui.ShortcutText(ui.Cmd, ui.KeyP)) {
		t.Fatal("reset did not restore the binding")
	}
}

func TestCommandNativeMenuAndContext(t *testing.T) {
	pinned, enabled, visible := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	r := action.NewRegistry()
	var via action.InvokeSource
	r.Register(action.Spec{ID: "pin", Label: "Pin", Checked: pinned.Get, Enabled: enabled.Get, Visible: visible.Get, Run: func(c action.ExecContext) { via = c.Via; pinned.Set(!pinned.Peek()) }})
	open := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		render := func(el ui.Element, b ui.Reader[action.ButtonState]) {
			el.Children(func() { ui.Text(func() string { return b.Get().Label }) })
		}
		ids := []action.ID{"pin"}
		headless.ContextActions(r, ids, render)
		target := ui.Button("File")
		menu := headless.ContextMenu(target, open)
		menu.Popup(func(panel ui.Element) { headless.CommandMenu(menu, r, ids, render) })
	}, 360, 240, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	defer assertCleanReactivity(t, tt)
	if err := tt.Click("Pin"); err != nil {
		t.Fatal(err)
	}
	if !pinned.Peek() || via != action.SourceButton {
		t.Fatal("button did not toggle")
	}
	if err := tt.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if _, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Pin"); !ok {
		t.Fatal("missing checkable menu item")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if pinned.Peek() || via != action.SourceMenu || open.Peek() {
		t.Fatal("menu did not toggle and dismiss")
	}
	enabled.Set(false)
	tt.Frame()
	if item, ok := tt.AccessByRole(ui.RoleToggleButton, "Pin"); !ok || !item.Disabled {
		t.Fatal("inline button did not disable")
	}
	visible.Set(false)
	tt.Frame()
	if tt.HasExactText("Pin") {
		t.Fatal("hidden action still visible")
	}
}

func TestCommandNativePaletteLiveScope(t *testing.T) {
	state := command.NewState()
	active := ui.NewSignal(true)
	r := action.NewRegistry()
	var chosen action.ExecContext
	run := func(c action.ExecContext) { chosen = c }
	r.Register(action.Spec{ID: "global", Label: "Global", Run: run})
	tt := ui.NewTesterWith(func() {
		headless.CommandScope(r, "local", active, action.Spec{ID: "local", Label: "Local", Category: "Editor", Run: run})
		ui.Button("Commands").OnClick(func() { state.Open.Set(true) })
		headless.CommandPalette(state, r, "", headless.CommandPaletteView{})
	}, 320, 320, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	defer assertCleanReactivity(t, tt)
	if err := tt.Click("Commands"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	active.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if chosen.ID != "global" || chosen.Via != action.SourcePalette || state.Open.Peek() {
		t.Fatalf("selection after scope change: %v", chosen)
	}
}
