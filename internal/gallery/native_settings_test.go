package gallery

import (
	"testing"

	"github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"
	"github.com/egoist/mygo/ui"
)

func TestSettingsSurviveCompactNavigation(t *testing.T) {
	tt := ui.NewTesterWith(headlessexamples.NavigationSplitView, 620, 480, ui.TesterOptions{ReduceMotion: true})
	defer func() { tt.Close(); assertCleanDiagnostics(t, tt) }()
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "Workspace name")
	if !ok {
		t.Fatal("missing name editor")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Office")
	click("Apply")
	click("Keyboard")
	if err := tt.Focus("Appearance shortcut"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyJ)
	tt.Resize(300, 480)
	tt.Frame()
	click("Settings")
	click("General")
	tt.Frame()
	if n, ok := tt.AccessByRole(ui.RoleTextField, "Workspace name"); !ok || n.Value != "Office" {
		t.Fatalf("lost workspace name: %v, %v", n.Value, tt.Texts())
	}
	before, _ := tt.AccessNamed("Dark appearance")
	tt.Key(ui.Cmd|ui.Shift, ui.KeyJ)
	if after, ok := tt.AccessNamed("Dark appearance"); !ok || after.Checked == before.Checked {
		t.Fatal("recorded shortcut did not switch themes")
	}
}
