package mygoui_test

import (
	"slices"
	"testing"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDropdownSubmenuKeyboard(test *testing.T) {
	open := ui.NewSignal(false)
	sortBy := ui.NewSignal("Name")
	tester := ui.NewTesterWith(func() {
		kit.DropdownMenu("View", func(menu *ui.Menu) {
			menu.Submenu("Sort by", func(sub *ui.Menu) {
				for _, key := range []string{"Name", "Date"} {
					kit.MenuRadio(sub, key, sortBy, key)
				}
			})
		}, kit.DropdownOptions{
			Trigger: kit.ButtonOptions{Override: kit.Override{Trailing: func() { ui.Text("More") }}},
			Menu:    ui.PopoverMenuButtonOptions{Open: open, Item: style.Height(42)},
		})
	}, 600, 400, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("View"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyDown)
	if !open.Peek() || !tester.HasExactText("More") || !tester.Focused("Sort by") {
		test.Fatal("custom trigger did not open and focus its menu")
	}
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyDown)
	if row, found := tester.Find("Date"); !found || row.H != 42 || !tester.Focused("Date") {
		test.Fatalf("submenu did not inherit row style and keyboard navigation: %v", row)
	}
	tester.Key(0, ui.KeyEnter)
	if sortBy.Peek() != "Date" || open.Peek() || !tester.Focused("View") {
		test.Fatal("selection did not close both menus and return focus")
	}
}

func TestContextMenuSystemAndFallback(test *testing.T) {
	pinned := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.ContextMenu(ui.Button("Document"), func(menu *ui.Menu) {
			kit.MenuCheckbox(menu, "Pin", pinned).Shortcut(ui.Cmd, ui.KeyP)
			menu.Separator()
			menu.Item("Delete").Disabled(true)
		})
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.SetSystemMenus(true)
	if err := tester.RightClick("Document"); err != nil {
		test.Fatal(err)
	}
	if !slices.Equal(tester.Menu(), []string{"Pin", "-", "Delete"}) || tester.SystemMenu().Items[0].Accelerator == "" {
		test.Fatal("missing system menu separator or shortcut")
	}
	if err := tester.ChooseMenuItem("Delete"); err == nil {
		test.Fatal("disabled action was available")
	}
	if err := tester.ChooseMenuItem("Pin"); err != nil || !pinned.Peek() {
		test.Fatalf("system checkbox selection failed: %v", err)
	}
	tester.SetSystemMenus(false)
	if err := tester.RightClick("Document"); err != nil {
		test.Fatal(err)
	}
	if err := tester.Click("Pin"); err != nil || pinned.Peek() {
		test.Fatalf("drawn checkbox selection failed: %v", err)
	}
}

func TestSplitButtonSeparateActions(test *testing.T) {
	locked := ui.NewSignal(false)
	saves, copies := 0, 0
	tester := ui.NewTesterWith(func() {
		parts := kit.SplitButton("Save", func() { saves++ }, func(menu *ui.Menu) {
			menu.Item("Save copy").OnClick(func() { copies++ })
		}, kit.SplitButtonOptions{Primary: true, ArrowLabel: "Other formats", ArrowStyle: []style.Attr{style.Width(56)}})
		parts.Button.Disabled(locked)
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Save"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Key(ui.Alt, ui.KeyDown)
	if !tester.HasExactText("Save copy") || saves != 1 {
		test.Fatal("Alt+Down should open the menu without repeating the main action")
	}
	tester.Key(0, ui.KeyEscape)
	locked.Set(true)
	tester.Frame()
	if arrow, found := tester.Find("Other formats"); !found || arrow.W != 56 {
		test.Fatalf("missing custom arrow name or width: %v", arrow)
	}
	tester.Click("Save")
	tester.Click("Other formats")
	tester.Click("Save copy")
	if saves != 1 || copies != 1 {
		test.Fatalf("locked action affected arrow: %d saves, %d copies", saves, copies)
	}
}

func BenchmarkDropdownCycle(bench *testing.B) {
	open := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.DropdownMenu("Project", func(menu *ui.Menu) {
			menu.Item("Open")
			menu.Item("Save")
			menu.Separator()
			menu.Item("Close")
		}, kit.DropdownOptions{Menu: ui.PopoverMenuButtonOptions{Open: open}})
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		open.Set(true)
		tester.Frame()
		open.Set(false)
		tester.Frame()
	}
}
