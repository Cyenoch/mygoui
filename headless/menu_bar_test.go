package headless_test

import (
	"testing"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMenubarKeyboardHoverAndSubmenu(t *testing.T) {
	fileOpen := ui.NewSignal(false)
	editOpen := ui.NewSignal(false)
	helpOpen := ui.NewSignal(false)
	var picked string

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			mb := headless.Menubar("App Menu")
			mb.Root.Style(s.Gap(8)).Children(func() {
				file := mb.Menu("File", fileOpen)
				file.Trigger.Children(func() { ui.Text("File") })
				file.Popup(func(panel ui.Element) {
					file.Item("New").OnClick(func() { picked = "New" }).Children(func() { ui.Text("New") })
					sub := file.Submenu("Export")
					sub.Trigger.Children(func() { ui.Text("Export") })
					sub.Popup(func(subPanel ui.Element) {
						sub.Item("PDF").OnClick(func() { picked = "PDF" }).Children(func() { ui.Text("PDF") })
					})
				})

				edit := mb.Menu("Edit", editOpen)
				edit.Trigger.Children(func() { ui.Text("Edit") })
				edit.Popup(func(panel ui.Element) {
					edit.Item("Undo").Disabled(true).Children(func() { ui.Text("Undo") })
					edit.Item("Cut").OnClick(func() { picked = "Cut" }).Children(func() { ui.Text("Cut") })
					edit.Item("Copy").Children(func() { ui.Text("Copy") })
				})

				help := mb.Menu("Help", helpOpen, headless.MenubarMenuOptions{Disabled: true})
				help.Trigger.Children(func() { ui.Text("Help") })
			})
			ui.ButtonBase().Label("After").Children(func() { ui.Text("After") })
		})
	}, 500, 400)
	defer tt.Close()

	// RoleMenuBar + RoleMenuItem access info.
	if info, ok := tt.AccessByRole(ui.RoleMenuBar, "App Menu"); !ok || !info.Horizontal {
		t.Fatalf("unexpected menubar access info: ok=%v %+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleMenuItem, "File"); !ok || info.HasPopup != ui.PopupMenu {
		t.Fatalf("unexpected File trigger access info: ok=%v %+v", ok, info)
	}

	// Single tab stop across menubar triggers.
	tt.Key(0, ui.KeyTab)
	menuAssertFocus(t, tt, "File")
	tt.Key(0, ui.KeyTab)
	menuAssertFocus(t, tt, "After")
	tt.Key(ui.Shift, ui.KeyTab)
	menuAssertFocus(t, tt, "File")

	// Closed menubar arrows wrap past disabled Help.
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Edit")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "File")

	// Hovering while closed does not open.
	if err := tt.Hover("Edit"); err != nil {
		t.Fatal(err)
	}
	if editOpen.Peek() || fileOpen.Peek() {
		t.Fatalf("hover while closed opened menu: file=%v edit=%v", fileOpen.Peek(), editOpen.Peek())
	}

	// Open File via keyboard, move Right into Edit (focusing Cut).
	if err := tt.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if !fileOpen.Peek() {
		t.Fatal("Down did not open File")
	}
	menuAssertFocus(t, tt, "New")

	tt.Key(0, ui.KeyRight)
	if fileOpen.Peek() || !editOpen.Peek() {
		t.Fatalf("expected File closed and Edit open, got file=%v edit=%v", fileOpen.Peek(), editOpen.Peek())
	}
	menuAssertFocus(t, tt, "Cut")
	tt.Key(0, ui.KeyEscape)
	menuAssertFocus(t, tt, "Edit")
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Cut")

	// Left switches back to File, focusing New.
	tt.Key(0, ui.KeyLeft)
	if !fileOpen.Peek() || editOpen.Peek() {
		t.Fatalf("expected File open and Edit closed, got file=%v edit=%v", fileOpen.Peek(), editOpen.Peek())
	}
	menuAssertFocus(t, tt, "New")

	// Submenu trigger keeps Right to open submenu; Left inside submenu closes only submenu.
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Export")
	tt.Key(0, ui.KeyRight)
	if !fileOpen.Peek() || editOpen.Peek() {
		t.Fatalf("Right on submenu trigger should stay in File: file=%v edit=%v", fileOpen.Peek(), editOpen.Peek())
	}
	menuAssertFocus(t, tt, "PDF")
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "Export")
	if !fileOpen.Peek() {
		t.Fatal("Left inside submenu should keep File open")
	}
	// Left on root menu submenu trigger switches to Edit (wrapping past disabled Help).
	tt.Key(0, ui.KeyLeft)
	if fileOpen.Peek() || !editOpen.Peek() {
		t.Fatalf("Left on root submenu trigger should switch to Edit: file=%v edit=%v", fileOpen.Peek(), editOpen.Peek())
	}

	// Hover switching works while a menu is open.
	if err := tt.Hover("File"); err != nil {
		t.Fatal(err)
	}
	if !fileOpen.Peek() || editOpen.Peek() {
		t.Fatalf("hover while open should switch to File: file=%v edit=%v", fileOpen.Peek(), editOpen.Peek())
	}
	// Hovering disabled Help keeps File open.
	if err := tt.Hover("Help"); err != nil {
		t.Fatal(err)
	}
	if !fileOpen.Peek() || helpOpen.Peek() {
		t.Fatalf("hover on disabled Help should keep File open: file=%v help=%v", fileOpen.Peek(), helpOpen.Peek())
	}

	// External open signal enforces single-open invariant.
	editOpen.Set(true)
	tt.Frame()
	if fileOpen.Peek() || !editOpen.Peek() {
		t.Fatalf("expected external editOpen to close File: file=%v edit=%v", fileOpen.Peek(), editOpen.Peek())
	}

	// Activating Cut closes Edit and records action.
	if err := tt.Click("Cut"); err != nil {
		t.Fatal(err)
	}
	if editOpen.Peek() || picked != "Cut" {
		t.Fatalf("expected closed and Cut picked, open=%v picked=%q", editOpen.Peek(), picked)
	}
	menuAssertCleanReactive(t, tt)
}

func TestMenubarNoLoopAndVertical(t *testing.T) {
	openA := ui.NewSignal(false)
	openB := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			mb := headless.Menubar("Side Menu", headless.MenubarOptions{
				Orientation: ui.Vertical,
				NoLoop:      true,
			})
			mb.Root.Children(func() {
				a := mb.Menu("Alpha", openA)
				a.Trigger.Children(func() { ui.Text("Alpha") })
				a.Popup(func(panel ui.Element) {
					a.Item("One").Children(func() { ui.Text("One") })
				})
				b := mb.Menu("Beta", openB)
				b.Trigger.Children(func() { ui.Text("Beta") })
				b.Popup(func(panel ui.Element) {
					b.Item("Two").Children(func() { ui.Text("Two") })
				})
			})
		})
	}, 400, 400)
	defer tt.Close()

	if info, ok := tt.AccessByRole(ui.RoleMenuBar, "Side Menu"); !ok || !info.Vertical {
		t.Fatalf("unexpected vertical menubar info: ok=%v %+v", ok, info)
	}
	if err := tt.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	menuAssertFocus(t, tt, "Alpha") // NoLoop
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Beta")
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Beta") // NoLoop
	tt.Key(0, ui.KeyRight)
	if !openB.Peek() {
		t.Fatal("Right did not open vertical menubar item")
	}
	menuAssertFocus(t, tt, "Two")
	tt.Key(0, ui.KeyEscape)
	menuAssertCleanReactive(t, tt)
}

func TestMenubarLocalDirection(t *testing.T) {
	fileOpen, editOpen := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		bar := headless.Menubar("App")
		bar.Root.Direction(ui.RightToLeft).Children(func() {
			file := bar.Menu("File", fileOpen)
			file.Trigger.Children(func() { ui.Text("File") })
			file.Popup(func(panel ui.Element) {
				sub := file.Submenu("Export")
				sub.Trigger.Children(func() { ui.Text("Export") })
				sub.Popup(func(panel ui.Element) { sub.Item("PDF").Children(func() { ui.Text("PDF") }) })
			})
			edit := bar.Menu("Edit", editOpen)
			edit.Trigger.Children(func() { ui.Text("Edit") })
			edit.Popup(func(panel ui.Element) { edit.Item("Cut").Children(func() { ui.Text("Cut") }) })
		})
	}, 500, 300)
	defer tt.Close()
	if err := tt.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	menuAssertFocus(t, tt, "Export")
	tt.Key(0, ui.KeyLeft)
	menuAssertFocus(t, tt, "PDF")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Export")
	tt.Key(0, ui.KeyRight)
	menuAssertFocus(t, tt, "Cut")
}
