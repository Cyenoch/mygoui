package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDocumentSearchAndUndo(t *testing.T) {
	for _, width := range []float32{320, 1440} {
		tt := ui.NewTesterWith(func() { ViewWith(Options{Page: "HeadlessDocumentTabs"}) }, width, 900, ui.TesterOptions{ReduceMotion: true})
		defer func() { tt.Close(); assertCleanDiagnostics(t, tt) }()
		tt.Frame()
		click := func(name string) {
			t.Helper()
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
		}
		click("Notes")
		click("Note text")
		tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
		tt.Type("split")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if _, ok := tt.AccessNamed("Note preview"); !ok {
			t.Fatal("command did not open preview")
		}
		click("Note text")
		tt.Key(ui.Cmd, ui.KeyF)
		if !tt.Focused("Search note") {
			t.Fatal("find shortcut did not focus the query")
		}
		tt.Type("P")
		before, _ := tt.AccessNamed("Replacement")
		tt.Type("x")
		after, ok := tt.AccessNamed("Replacement")
		if !ok || before.Bounds.Y != after.Bounds.Y {
			t.Fatalf("search status moved replacement: %v -> %v", before.Bounds, after.Bounds)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("Packing")
		click("Replacement")
		tt.Type("Reading")
		click("All")
		check := func(want string) {
			t.Helper()
			if n, ok := tt.AccessNamed("Note text"); !ok || n.Value != want {
				t.Fatalf("editor = %q, want %q", n.Value, want)
			}
		}
		check("Reading list")
		click("Close search")
		click("Note text")
		tt.Key(ui.Cmd, ui.KeyZ)
		check("Packing list")
		click("Close Notes")
		if _, ok := tt.AccessNamed("Close without saving"); !ok {
			t.Fatal("edited note closed without confirmation")
		}
	}
}
