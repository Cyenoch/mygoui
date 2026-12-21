package gallery

import (
	"testing"

	"github.com/Cyenoch/mygostack/action"
	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
)

func TestChromePaletteShortcutAndConflicts(t *testing.T) {
	var g *galleryState
	var transitions int
	w := ui.NewTesterWith(func() {
		g = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{memoryPrefs: true})
		ui.Watch(g.palette.Open.Get, func(open, prev bool) {
			if open != prev {
				transitions++
			}
		})
	}, 1200, 800, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { w.Close(); assertCleanDiagnostics(t, w) })
	r := g.stack.actions
	if conflicts := r.Conflicts(); len(conflicts) != 0 {
		t.Fatalf("gallery shortcuts conflict: %v", conflicts)
	}
	w.KeyPress(ui.Cmd, ui.KeyK)
	w.KeyRepeat(ui.Cmd, ui.KeyK)
	w.KeyRelease(ui.Cmd, ui.KeyK)
	if transitions != 1 || !g.palette.Open.Peek() || !w.TextInputState().Active {
		t.Fatalf("opening palette produced %d transitions, open=%t", transitions, g.palette.Open.Peek())
	}
	w.Compose("拼", 1)
	w.Key(ui.Cmd, ui.KeyK)
	w.Key(0, ui.KeyEscape)
	w.Key(0, ui.KeyEnter)
	if transitions != 1 || !g.palette.Open.Peek() {
		t.Fatal("shortcut or IME candidate key escaped composition")
	}
	w.Compose("", 0)
	w.Key(ui.Cmd, ui.KeyK)
	if transitions != 2 || g.palette.Open.Peek() {
		t.Fatalf("closing palette produced %d transitions, open=%t", transitions, g.palette.Open.Peek())
	}
	g.window.Post(func() { r.SetShortcuts("action:palette", action.Single(ui.Cmd, ui.KeyP)) })
	w.Frame()
	if !w.HasExactText(ui.ShortcutText(ui.Cmd, ui.KeyP)) {
		t.Fatal("search button did not follow the rebound shortcut")
	}
	w.Key(ui.Cmd, ui.KeyK)
	if g.palette.Open.Peek() {
		t.Fatal("another shortcut still owns Mod+K after rebinding")
	}
	w.Key(ui.Cmd, ui.KeyP)
	w.Key(ui.Cmd, ui.KeyK)
	if !g.palette.Open.Peek() {
		t.Fatal("the previous shortcut closed the rebound palette")
	}
	w.Type("tree table")
	w.Key(0, ui.KeyEnter)
	if g.activePage.Peek() != "TreeTable" || g.palette.Open.Peek() {
		t.Fatalf("palette selected %q", g.activePage.Peek())
	}
}

func TestChromeActionScopesAndToastFocus(t *testing.T) {
	var g *galleryState
	w := ui.NewTesterWith(func() {
		g = viewWithOptions(Options{Page: "Button"}, nil, stackServicesOptions{memoryPrefs: true})
	}, 1200, 800, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { w.Close(); assertCleanDiagnostics(t, w) })
	r := g.stack.actions
	if err := w.Click("Toggle sidebar"); err != nil || !g.sidebarCollapsed.Peek() {
		t.Fatalf("sidebar action unavailable in docs: %v", err)
	}
	w.Key(ui.Cmd, ui.KeyK)
	w.Type("Browse Lucide Icons")
	w.Key(0, ui.KeyEnter)
	if g.activeSection.Peek() != "Icons" || r.Binding("action:sidebar").Peek().Visible {
		t.Fatal("docs sidebar remained active in Icons")
	}
	dark := g.appearance.Dark.Peek()
	w.Key(ui.Cmd, ui.KeyK)
	w.Type("Toggle Light")
	w.Key(0, ui.KeyEnter)
	if g.appearance.Dark.Peek() == dark {
		t.Fatal("global theme toggle unavailable in Icons")
	}
	w.Key(ui.Cmd, ui.KeyK)
	w.Type("Accent Rose")
	w.Key(0, ui.KeyEnter)
	if g.appearance.Accent.Peek() != kit.Rose {
		t.Fatal("accent selection did not apply the requested preset")
	}
	g.window.AddToast(ui.Toast{Title: "Saved", Action: "Undo", Timeout: -1})
	w.Frame()
	w.Key(0, ui.KeyF6)
	if !w.Focused("Undo") {
		t.Fatal("Gallery shortcuts prevented F6 from focusing the toast action")
	}
}

func TestChromeShortcutRecorderCapturesPaletteKey(t *testing.T) {
	var g *galleryState
	w := ui.NewTesterWith(func() {
		g = viewWithOptions(Options{Page: "ShortcutRecorder"}, nil, stackServicesOptions{memoryPrefs: true})
	}, 1200, 800, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { w.Close(); assertCleanDiagnostics(t, w) })
	if err := w.Click("Quick action shortcut"); err != nil {
		t.Fatal(err)
	}
	if !w.CapturingKeys() {
		t.Fatal("recorder never took keyboard focus")
	}
	w.Key(ui.Cmd, ui.KeyK)
	if g.palette.Open.Peek() || w.CapturingKeys() {
		t.Fatal("Mod+K escaped shortcut recording")
	}
	w.Key(ui.Cmd, ui.KeyK)
	if !g.palette.Open.Peek() {
		t.Fatal("shortcut did not resume after recording")
	}
}

func TestChromePaletteDemoShortcut(t *testing.T) {
	var g *galleryState
	w := ui.NewTesterWith(func() {
		g = viewWithOptions(Options{Page: "CommandPalette"}, nil, stackServicesOptions{memoryPrefs: true})
	}, 1200, 800, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() { w.Close(); assertCleanDiagnostics(t, w) })
	w.Key(ui.Cmd, ui.KeyK)
	if !g.palette.Open.Peek() {
		t.Fatal("local palette claimed the global shortcut")
	}
	w.Key(0, ui.KeyEscape)
	if err := w.Click("Open local CommandPalette"); err != nil {
		t.Fatal(err)
	}
	w.Type("invite")
	w.Key(0, ui.KeyEnter)
	if !w.HasExactText("Executed command: invite") {
		t.Fatal("the local demo did not execute its own command")
	}
}
