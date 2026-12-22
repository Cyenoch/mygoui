package gallery

import (
	"testing"

	"github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"
	"github.com/egoist/mygo/ui"
)

func TestNativeFiles(t *testing.T) {
	const width = 240
	tt := ui.NewTester(headlessexamples.VirtualGrid, width, 290)
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	tt.Frame()
	bounds := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > width {
			t.Fatalf("%s out of bounds: %v", label, r)
		}
		return r
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	for _, label := range []string{"Up", "Grid", "List", "Rename", "Open"} {
		if bounds(label).W > width/2 {
			t.Fatalf("%s takes more than half the width", label)
		}
	}
	click("Brief.txt")
	click("List")
	tt.Frame()
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeySpace} {
		tt.Key(0, ui.KeySpace)
		if !tt.HasText("Build a travel journal.") {
			t.Fatalf("lost selection before %v: %v", key, tt.Texts())
		}
		tt.Key(0, ui.KeyRight)
		if !tt.HasText("Follow the coast to the lighthouse.") {
			t.Fatal("right arrow did not advance the open preview")
		}
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, key)
		if tt.HasText("Close") || !tt.Focused("Workspace files") {
			t.Fatalf("%v did not dismiss preview and restore focus", key)
		}
	}

	tt.Key(0, ui.KeyF2)
	tt.Type("Map.txt")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasExactText("Map.txt") || !tt.Focused("Workspace files") {
		t.Fatalf("rename failed: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyF2)
	tt.Type("Route.txt")
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Name in use") {
		t.Fatal("expected a duplicate name error")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Workspace files") || !tt.HasExactText("Map.txt") {
		t.Fatal("cancel did not restore the file and focus")
	}

	click("Grid")
	tt.Drag(bounds("Map.txt").Center(), bounds("Notes").Center())
	if tt.HasText("Map.txt") {
		t.Fatal("file still in Studio after grid drag")
	}
	click("Open")
	if !tt.HasText("Map.txt") || !tt.HasText("Plan.txt") {
		t.Fatalf("unexpected Notes contents: %v", tt.Texts())
	}
	click("Up")
	click("List")
	tt.Drag(bounds("Route.txt").Center(), bounds("Design").Center())
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Route.txt") || !tt.HasText("Colors.txt") {
		t.Fatalf("unexpected Design contents: %v", tt.Texts())
	}
}

func TestPreviewRespectsFocusedButton(t *testing.T) {
	tt := ui.NewTester(headlessexamples.QuickPreview, 320, 300)
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	if err := tt.Focus("Brief"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if !tt.HasExactText("Sea glass, slate and warm sand.") {
		t.Fatalf("wrong preview: %v", tt.Texts())
	}
}

func TestCollapsedBreadcrumb(t *testing.T) {
	tt := ui.NewTester(headlessexamples.Breadcrumb, 280, 300)
	t.Cleanup(func() { tt.Close(); assertCleanDiagnostics(t, tt) })
	for _, name := range []string{"Show ancestors", "Japan"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	if item, ok := tt.AccessByRole(ui.RoleText, "Japan"); !ok || item.Current != ui.CurrentPage || tt.HasExactText("Kyoto") {
		t.Fatalf("wrong ancestor: %v", tt.Texts())
	}
}

func TestFilesKeepSelectionAcrossViews(t *testing.T) {
	tt := ui.NewTesterWith(headlessexamples.VirtualGrid, 720, 380, ui.TesterOptions{ReduceMotion: true})
	defer func() { tt.Close(); assertCleanDiagnostics(t, tt) }()
	if err := tt.Focus("Workspace files"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	if err := tt.Click("List"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("4 selected") {
		t.Fatalf("selection lost: %v", tt.Texts())
	}
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("Plan.txt") || tt.HasExactText("4 selected") {
		t.Fatalf("folder switch: %v", tt.Texts())
	}
}
