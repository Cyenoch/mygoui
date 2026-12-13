package mygoui_test

import (
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestModalPlacementAndFocus(test *testing.T) {
	for _, variant := range []struct {
		name  string
		build func(*ui.Signal[bool], kit.ModalOptions, func())
	}{
		{"Dialog", kit.Dialog}, {"Sheet", kit.Sheet}, {"Drawer", kit.Drawer},
	} {
		test.Run(variant.name, func(test *testing.T) {
			open := ui.NewSignal(false)
			tester := ui.NewTesterWith(func() {
				kit.Button("Open", kit.ButtonOptions{}).OnClick(func() { open.Set(true) })
				variant.build(open, kit.ModalOptions{Label: "Editor", Style: []style.Attr{style.Width(280)}}, func() {
					ui.Button("First")
					ui.Button("Last")
				})
			}, 600, 440, ui.TesterOptions{ReduceMotion: true})
			checkRetained(test, tester)
			if err := tester.Focus("Open"); err != nil {
				test.Fatal(err)
			}
			tester.Key(0, ui.KeyEnter)
			panel, found := tester.AccessByRole(ui.RoleDialog, "Editor")
			if !found || panel.Bounds.W != 280 || !tester.Focused("First") {
				test.Fatalf("modal did not receive focus or style: %+v", panel)
			}
			box := panel.Bounds
			switch variant.name {
			case "Dialog":
				if box.Center().X != 300 || box.Center().Y != 220 {
					test.Fatalf("not centered: %v", box)
				}
			case "Sheet":
				if box.Y+box.H != 440 {
					test.Fatalf("not at bottom: %v", box)
				}
			case "Drawer":
				if box.X+box.W != 600 || box.H != 440 {
					test.Fatalf("not docked: %v", box)
				}
			}
			tester.Key(ui.Shift, ui.KeyTab)
			if !tester.Focused("Last") {
				test.Fatal("focus escaped the modal")
			}
			tester.Key(0, ui.KeyEscape)
			if open.Peek() || !tester.Focused("Open") {
				test.Fatal("Escape did not return focus to the opener")
			}
			tester.Key(0, ui.KeyEnter)
			tester.ClickAt(ui.Point{X: 4, Y: 4})
			if open.Peek() {
				test.Fatal("backdrop did not dismiss the modal")
			}
		})
	}
}

func TestAnimatedDrawerKeepsEdgePlacement(test *testing.T) {
	open := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.Drawer(open, kit.ModalOptions{Label: "Inspector"}, func() { ui.Text("Properties") })
	}, 720, 480, ui.TesterOptions{})
	checkRetained(test, tester)
	open.Set(true)
	tester.Frame()
	tester.Advance(time.Second)
	panel, found := tester.AccessByRole(ui.RoleDialog, "Inspector")
	if !found || panel.Bounds.X+panel.Bounds.W != 720 || panel.Bounds.H != 480 {
		test.Fatalf("drawer lost edge placement during backdrop transition: %v", panel.Bounds)
	}
	open.Set(false)
	tester.Frame()
	tester.Advance(time.Second)
	if tester.HasExactText("Properties") {
		test.Fatal("closed drawer retained its content")
	}
}

func TestDestructiveAlertHasNoImplicitConfirmation(test *testing.T) {
	open := ui.NewSignal(true)
	deleted := false
	tester := ui.NewTesterWith(func() {
		kit.AlertDialog(open, "Delete file?", "This cannot be undone.",
			ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() { deleted = true }})
	}, 520, 360, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.ClickAt(ui.Point{X: 2, Y: 2})
	tester.Key(0, ui.KeyEnter)
	if !open.Peek() || deleted {
		test.Fatal("outside click or Enter resolved a destructive alert")
	}
	tester.Key(0, ui.KeyEscape)
	if open.Peek() || deleted {
		test.Fatal("Escape must cancel without acting")
	}
}

func TestPopoverRestoresFocusAndAllowsOutsidePress(test *testing.T) {
	open := ui.NewSignal(false)
	pressed := false
	tester := ui.NewTesterWith(func() {
		ui.Row().Children(func() {
			anchor := ui.Button("More").OnClick(func() { open.Set(!open.Peek()) })
			kit.Popover(anchor, open, kit.PopoverOptions{}, func() { ui.Button("Details") })
			ui.Button("Outside").OnClick(func() { pressed = true })
		})
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("More"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEnter)
	tester.Key(0, ui.KeyTab)
	if !tester.Focused("Details") {
		test.Fatal("Tab did not enter the popover")
	}
	tester.Key(0, ui.KeyEscape)
	if open.Peek() || !tester.Focused("More") {
		test.Fatal("popover failed to restore focus")
	}
	tester.Key(0, ui.KeyEnter)
	if err := tester.Click("Outside"); err != nil {
		test.Fatal(err)
	}
	if open.Peek() || !pressed {
		test.Fatal("outside click should dismiss and reach its target")
	}
}

func TestHoverCardAndTooltip(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		ui.Row().Children(func() {
			kit.HoverCard(ui.Button("Author"), ui.PreviewCardOptions{Delay: time.Second}, func() { ui.Text("Ada") })
			kit.Tooltip(ui.Button("Sync"), "Update now", kit.Override{})
		})
	}, 480, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Hover("Author"); err != nil {
		test.Fatal(err)
	}
	if tester.HasExactText("Ada") {
		test.Fatal("preview ignored delay")
	}
	tester.Advance(1100 * time.Millisecond)
	if !tester.HasExactText("Ada") {
		test.Fatal("missing preview")
	}
	if err := tester.Hover("Sync"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(2 * time.Second)
	if tester.HasExactText("Ada") || !tester.HasExactText("Update now") {
		test.Fatal("preview did not close or tooltip did not appear")
	}
}

func BenchmarkDialogCycle(bench *testing.B) {
	open := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.Dialog(open, kit.ModalOptions{Label: "Editor"}, func() { ui.Button("Close") })
	}, 600, 440, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		open.Set(true)
		tester.Frame()
		open.Set(false)
		tester.Frame()
	}
}
