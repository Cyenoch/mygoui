package navigation_test

import (
	"testing"

	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

func menubarMenus(chosen *string) []navigation.MenubarMenuOptions {
	menu := func(items ...navigation.MenuItemOptions) navigation.MenuOptions {
		return navigation.MenuOptions{
			Sections: []navigation.MenuSectionOptions{{Items: items}},
			OnSelect: func(key string) { *chosen = key },
		}
	}
	return []navigation.MenubarMenuOptions{
		{Label: "File", Menu: menu(
			navigation.MenuItemOptions{Label: "New", Shortcut: "⌘N"},
			navigation.MenuItemOptions{Label: "Recent", Submenu: []navigation.MenuItemOptions{{Label: "notes.txt"}}},
		)},
		{Label: "Edit", Menu: menu(navigation.MenuItemOptions{Label: "Undo"})},
		{Label: "Tools", Disabled: true, Menu: menu(navigation.MenuItemOptions{Label: "Lint"})},
		{Label: "View", Menu: menu(navigation.MenuItemOptions{Label: "Zoom In"})},
	}
}

func menubarTester(open *ui.Signal[string], chosen *string) *ui.Tester {
	return ui.NewTester(func() {
		theme.ApplyMode(false)
		navigation.Menubar(navigation.MenubarOptions{Label: "Application", Open: open, Menus: menubarMenus(chosen)})
	}, 480, 320)
}

func TestMenubarArrowsSwitchMenusAndEscapeRestoresFocus(t *testing.T) {
	open := ui.NewSignal("")
	var chosen string
	tt := menubarTester(open, &chosen)
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	if open.Get() != "File" || !tt.HasText("New") || !tt.Focused("New") {
		t.Fatalf("open %q, New shown %v focused %v", open.Get(), tt.HasText("New"), tt.Focused("New"))
	}
	tt.Key(0, ui.KeyRight)
	if open.Get() != "Edit" || tt.HasText("New") || !tt.Focused("Undo") {
		t.Fatalf("Right: open %q, New shown %v, Undo focused %v", open.Get(), tt.HasText("New"), tt.Focused("Undo"))
	}
	tt.Key(0, ui.KeyRight) // over the disabled Tools
	if open.Get() != "View" {
		t.Fatalf("Right past a disabled menu opened %q", open.Get())
	}
	tt.Key(0, ui.KeyRight) // round to File
	tt.Key(0, ui.KeyLeft)
	if open.Get() != "View" {
		t.Fatalf("Left from the first menu opened %q", open.Get())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Get() != "" || tt.HasText("Zoom In") || !tt.Focused("View") {
		t.Fatalf("Escape: open %q, panel shown %v, title focused %v", open.Get(), tt.HasText("Zoom In"), tt.Focused("View"))
	}
}

func TestMenubarSubmenuKeepsItsArrows(t *testing.T) {
	open := ui.NewSignal("")
	var chosen string
	tt := menubarTester(open, &chosen)
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown) // Recent
	tt.Key(0, ui.KeyRight)
	if open.Get() != "File" || !tt.HasText("notes.txt") {
		t.Fatalf("Right on a submenu item: open %q, submenu shown %v", open.Get(), tt.HasText("notes.txt"))
	}
	tt.Key(0, ui.KeyLeft)
	if open.Get() != "File" || tt.HasText("notes.txt") {
		t.Fatalf("Left in a submenu: open %q, submenu shown %v", open.Get(), tt.HasText("notes.txt"))
	}
}

func TestMenubarHoverSwitchesAnOpenMenuAndChoosingCloses(t *testing.T) {
	open := ui.NewSignal("")
	var chosen string
	tt := menubarTester(open, &chosen)
	edit, _ := tt.Find("Edit")
	tt.MoveTo(ui.Point{X: edit.X + edit.W/2, Y: edit.Y + edit.H/2})
	if open.Get() != "" {
		t.Fatalf("hover opened %q with no menu showing", open.Get())
	}
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: edit.X + edit.W/2, Y: edit.Y + edit.H/2})
	tt.Frame()
	if open.Get() != "Edit" || !tt.HasText("Undo") || tt.HasText("New") {
		t.Fatalf("hover: open %q, Undo %v, New %v", open.Get(), tt.HasText("Undo"), tt.HasText("New"))
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if chosen != "Undo" || open.Get() != "" || tt.HasText("Undo") {
		t.Fatalf("choice %q, open %q, panel shown %v", chosen, open.Get(), tt.HasText("Undo"))
	}
}

func TestMenubarRolesForAssistiveTechnology(t *testing.T) {
	open := ui.NewSignal("")
	var chosen string
	tt := menubarTester(open, &chosen)
	if _, ok := tt.AccessByRole(ui.RoleMenuBar, "Application"); !ok {
		t.Fatal("no menu bar named Application")
	}
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	file, ok := tt.AccessByRole(ui.RoleMenuItem, "File")
	if !ok || !file.Expanded {
		t.Fatalf("File title: %+v, found %v", file, ok)
	}
	if tools, _ := tt.AccessByRole(ui.RoleMenuItem, "Tools"); !tools.Disabled {
		t.Fatalf("Tools title: %+v", tools)
	}
}

// TestMenubarTabClosesTheOpenMenu protects the menubar pattern: Tab from an
// open menu moves the focus on and closes the menu behind it.
func TestMenubarTabClosesTheOpenMenu(t *testing.T) {
	open := ui.NewSignal("")
	var chosen string
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		navigation.Menubar(navigation.MenubarOptions{Label: "Application", Open: open, Menus: menubarMenus(&chosen)})
		ui.Button("After")
	}, 480, 320)
	if err := tt.Click("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if open.Get() != "" || tt.HasText("New") || !tt.Focused("After") {
		t.Fatalf("Tab: open %q, panel shown %v, After focused %v", open.Get(), tt.HasText("New"), tt.Focused("After"))
	}
}
