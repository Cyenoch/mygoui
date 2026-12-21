package uiarc_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/Cyenoch/mygostack/action"
	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func TestActionPaletteCrossFieldSearchAndSelection(t *testing.T) {
	state := command.NewState()
	r := action.NewRegistry()
	var got []action.ExecContext
	run := func(c action.ExecContext) { got = append(got, c) }
	r.RegisterAll(
		action.Spec{ID: "recent", Category: "History", Label: "Recent workspace", Run: run},
		action.Spec{ID: "open", Category: "Files", Label: "Open project", Keywords: "workspace", Run: run},
		action.Spec{ID: "tie", Category: "Files", Label: "Open project", Keywords: "workspace", Run: run},
	)
	w := ui.NewTesterWith(func() {
		action.Mount(r)
		ui.Button("Editor")
		kit.ActionPalette(state, r)
	}, 720, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, w)
	if err := w.Focus("Editor"); err != nil {
		t.Fatal(err)
	}
	w.Key(ui.Cmd, ui.KeyK)
	if state.Open.Peek() {
		t.Fatal("palette claimed the host shortcut")
	}
	state.Open.Set(true)
	w.Frame()
	w.Type("open workspace")
	if _, ok := w.AccessByRole(ui.RoleHeading, "Files"); !ok || w.HasExactText("History") || !w.HasExactText("Open project") {
		t.Fatalf("cross-field results: %v", w.Texts())
	}
	w.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0].ID != "open" || got[0].Via != action.SourcePalette || !w.Focused("Editor") || state.Query.Peek() != "" {
		t.Fatalf("expected first tied action and restored focus, got %v", got)
	}
}

func TestActionPaletteHighlightsTitleWhenKeywordsWin(t *testing.T) {
	state := command.NewState()
	state.Open.Set(true)
	r := action.NewRegistry()
	r.Register(action.Spec{ID: "open", Label: "Open project", Keywords: "workspace administrator", Run: func(action.ExecContext) {}})
	w := ui.NewTesterWith(func() {
		kit.ActionPalette(state, r)
	}, 640, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, w)
	// Compare the same selected row with and without a title hit. The long
	// keyword wins both searches and its byte range exceeds the title length.
	w.Type("workspace administrator")
	row, ok := w.Find("Open project")
	if !ok {
		t.Fatal("missing keyword result")
	}
	bounds := image.Rect(int(row.X), int(row.Y), int(row.X+row.W), int(row.Y+row.H))
	before := w.Image()
	w.Type(" opn")
	after := w.Image()
	if next, ok := w.Find("Open project"); !ok || next != row {
		t.Fatalf("title moved during highlighting: %v -> %v", row, next)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		start, end := before.PixOffset(bounds.Min.X, y), before.PixOffset(bounds.Max.X, y)
		if !bytes.Equal(before.Pix[start:end], after.Pix[start:end]) {
			return
		}
	}
	t.Fatal("fuzzy title match did not change any rendered pixels")
}

func TestActionPaletteKeepsSelectedIDAndSkipsDisabled(t *testing.T) {
	state := command.NewState()
	state.Open.Set(true)
	r := action.NewRegistry()
	enabled := ui.NewSignal(false)
	var got action.ID
	run := func(c action.ExecContext) { got = c.ID }
	r.RegisterAll(
		action.Spec{ID: "first", Label: "First", Category: "Edit", Enabled: enabled.Get, Run: run},
		action.Spec{ID: "second", Label: "Second", Category: "Edit", Enabled: enabled.Get, Run: run},
	)
	w := ui.NewTesterWith(func() { kit.ActionPalette(state, r) }, 640, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, w)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	if !state.Open.Peek() || got != "" {
		t.Fatal("all-disabled results allowed selection")
	}
	enabled.Set(true)
	w.Frame()
	w.Key(0, ui.KeyDown)
	r.SetShortcuts("first", action.Single(ui.Cmd, ui.KeyA))
	w.Frame()
	w.Key(0, ui.KeyEnter)
	if got != "second" {
		t.Fatalf("selected %q after the catalog changed", got)
	}
}

func TestActionPaletteCompositionAndShortcutLifetime(t *testing.T) {
	state := command.NewState()
	r := action.NewRegistry()
	mounted := ui.NewSignal(true)
	var runs int
	r.Register(action.Spec{ID: "open", Label: "Open", Shortcuts: []action.Chord{action.MustChord("Mod+P"), action.MustChord("g i")}, Run: func(action.ExecContext) { runs++ }})
	r.Register(action.Spec{
		ID: "toggle", Label: "Palette",
		Shortcuts: []action.Chord{action.Single(ui.Cmd, ui.KeyK), action.Single(ui.Cmd, ui.KeyJ)},
		Run:       func(action.ExecContext) { state.Open.Set(!state.Open.Peek()) },
	})
	w := ui.NewTesterWith(func() {
		action.Mount(r)
		ui.Show(mounted, func() { kit.ActionPalette(state, r, kit.ActionPaletteOptions{Toggle: "toggle"}) })
	}, 640, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, w)
	state.Open.Set(true)
	w.Frame()
	w.Key(ui.Cmd, ui.KeyJ)
	if state.Open.Peek() {
		t.Fatal("secondary toggle shortcut did not close the palette")
	}
	w.Key(0, ui.KeyG)
	if r.ChordState().Peek().Phase != action.ChordPending {
		t.Fatal("prefix did not start a chord")
	}
	state.Open.Set(true)
	w.Frame()
	w.Compose("拼", 1)
	if r.ChordState().Peek().Phase != action.ChordIdle {
		t.Fatal("overlay composition kept a global chord alive")
	}
	w.Key(ui.Cmd, ui.KeyJ)
	if !state.Open.Peek() {
		t.Fatal("toggle shortcut interrupted composition")
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyEscape} {
		// Raw key presses bypass Tester's platform IME filter.
		w.KeyPress(0, key)
		w.KeyRelease(0, key)
		if runs != 0 || !state.Open.Peek() {
			t.Fatalf("key %v escaped IME composition", key)
		}
	}
	if err := w.Focus("Close"); err != nil {
		t.Fatal(err)
	}
	w.Key(0, ui.KeyEscape)
	w.Key(ui.Cmd, ui.KeyP)
	if runs != 1 || state.Open.Peek() {
		t.Fatal("shortcuts did not resume after the composing input lost focus")
	}
	state.Open.Set(true)
	w.Frame()
	w.Compose("拼", 1)
	mounted.Set(false)
	w.Frame()
	w.Key(ui.Cmd, ui.KeyP)
	if runs != 2 {
		t.Fatal("unmount left shortcuts paused")
	}
	w.Key(0, ui.KeyG)
	w.Advance(time.Second)
	w.Key(0, ui.KeyI)
	w.Key(0, ui.KeyG)
	w.SetWindowActive(false)
	w.SetWindowActive(true)
	w.Key(0, ui.KeyI)
	if runs != 2 || r.ChordState().Peek().Phase != action.ChordIdle {
		t.Fatal("chord survived timeout or window change")
	}
}
