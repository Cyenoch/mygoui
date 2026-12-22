package gallery

import (
	"testing"

	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"
	"github.com/egoist/mygo/ui"
)

func TestNativeMail(t *testing.T) {
	tt := ui.NewTesterWith(headlessexamples.Workspace, 1440, 320, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(func() {
		tt.Close()
		assertCleanDiagnostics(t, tt)
	})
	tt.Frame()
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	control := func(role ui.AccessRole, name string) ui.AccessInfo {
		t.Helper()
		info, ok := tt.AccessByRole(role, name)
		if !ok || info.Offscreen {
			t.Fatalf("missing %s: %v", name, tt.Texts())
		}
		return info
	}
	activate := func(role ui.AccessRole, name string) {
		t.Helper()
		b := control(role, name).Bounds
		tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		tt.Advance(300 * time.Millisecond)
	}

	for _, name := range []string{"Navigation divider", "Inspector divider"} {
		before := control(ui.RoleSplitter, name)
		b := before.Bounds
		p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		tt.Drag(p, ui.Point{X: p.X + 24, Y: p.Y})
		if control(ui.RoleSplitter, name).Now == before.Now {
			t.Fatalf("%s did not move", name)
		}
	}
	click("Select Design review")
	if !tt.HasExactText("2 selected") {
		t.Fatal(tt.Texts())
	}
	if err := tt.RightClick("Design review"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	activate(ui.RoleMenuItemCheckBox, "Flag")
	click("Read")
	if !tt.HasExactText("Maya Chen  ★") || !tt.HasExactText("Theo Park  ★") {
		t.Fatal(tt.Texts())
	}
	activate(ui.RoleButton, "Archive")
	if tt.HasText("Design review") || tt.HasText("Review the release notes") || !tt.HasText("Travel plans") {
		t.Fatal(tt.Texts())
	}
	click("Undo")
	click("Design review")
	click("Flagged")
	if control(ui.RoleToggleButton, "Flag").Checked || !tt.HasExactText("Theo Park") {
		t.Fatal(tt.Texts())
	}

	tt.Resize(320, 320)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSplitter, ""); ok {
		t.Fatal("compact divider")
	}
	for _, name := range []string{"Folders", "Read", "Flag", "Archive"} {
		b, ok := tt.Find(name)
		if !ok || b.X < 0 || b.X+b.W > 320 || b.W > 120 {
			t.Fatalf("%s bounds %v", name, b)
		}
	}
	click("Travel plans")
	if !tt.HasText("The hotel") || !control(ui.RoleCheckBox, "Read").Checked {
		t.Fatal(tt.Texts())
	}
	click("Back")
	b := control(ui.RoleButton, "Design review").Bounds
	from := ui.Point{X: b.X + b.W*.8, Y: b.Y + b.H/2}
	to := ui.Point{X: from.X - 100, Y: from.Y}
	tt.Drag(from, to)
	tt.Advance(300 * time.Millisecond)
	if !control(ui.RoleButton, "Design review").Expanded {
		t.Fatal("mouse swipe did not open actions")
	}
	tt.ClickAt(to)
	tt.Advance(300 * time.Millisecond)
	if control(ui.RoleButton, "Design review").Expanded {
		t.Fatal("tap did not close actions")
	}
	tt.FingerDown(from)
	tt.FingerMove(to)
	tt.FingerUp(to)
	tt.Advance(300 * time.Millisecond)
	if !control(ui.RoleCheckBox, "Select Travel plans").Checked {
		t.Fatal("swipe changed selection")
	}
	tt.ClickAt(ui.Point{X: b.X + b.W - 30, Y: from.Y})
	tt.Frame()
	if tt.HasText("Design review") || !tt.HasText("Travel plans") {
		t.Fatal(tt.Texts())
	}
	click("Folders")
	tt.Advance(300 * time.Millisecond)
	activate(ui.RoleTreeItem, "Archive")
	click("Design review")
	click("Flagged")
	click("Back")
	click("Undo")
	if tt.HasText("Design review") || !tt.HasText("Project kickoff") {
		t.Fatal(tt.Texts())
	}
	click("Folders")
	tt.Advance(300 * time.Millisecond)
	activate(ui.RoleTreeItem, "Inbox")
	if !tt.HasExactText("Theo Park  ★") {
		t.Fatal(tt.Texts())
	}

	click("Folders")
	tt.Advance(300 * time.Millisecond)
	activate(ui.RoleTreeItem, "Sent")
	activate(ui.RoleButton, "Archive")
	if !tt.HasExactText("No messages") {
		t.Fatal(tt.Texts())
	}
	click("Undo")
	if !tt.HasExactText("Shared the prototype") {
		t.Fatal(tt.Texts())
	}
	tt.Resize(1440, 320)
	tt.Advance(300 * time.Millisecond)
	control(ui.RoleSplitter, "Navigation divider")
	control(ui.RoleSplitter, "Inspector divider")
}
