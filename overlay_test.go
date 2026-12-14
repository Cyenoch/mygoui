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

func TestNestedModalRestoresFocusToDrawer(test *testing.T) {
	for _, nestedInContent := range []bool{false, true} {
		name := "Sibling"
		if nestedInContent {
			name = "InsideDrawer"
		}
		test.Run(name, func(test *testing.T) {
			drawerOpen := ui.NewSignal(false)
			confirmOpen := ui.NewSignal(false)
			buildConfirm := func() {
				kit.Dialog(confirmOpen, kit.ModalOptions{Label: "Confirm Action"}, func() {
					ui.Button("Confirm").OnClick(func() { confirmOpen.Set(false) })
					ui.Button("Cancel").OnClick(func() { confirmOpen.Set(false) })
				})
			}
			tester := ui.NewTesterWith(func() {
				kit.Button("Open Drawer", kit.ButtonOptions{}).OnClick(func() { drawerOpen.Set(true) })
				kit.Drawer(drawerOpen, kit.ModalOptions{Label: "Inspector"}, func() {
					ui.Button("Inspect")
					ui.Button("Delete Item").OnClick(func() { confirmOpen.Set(true) })
					if nestedInContent {
						buildConfirm()
					}
				})
				if !nestedInContent {
					buildConfirm()
				}
			}, 720, 480, ui.TesterOptions{})
			checkRetained(test, tester)

			if err := tester.Focus("Open Drawer"); err != nil {
				test.Fatal(err)
			}
			tester.Key(0, ui.KeyEnter)
			tester.Advance(time.Second)
			if !drawerOpen.Peek() || !tester.Focused("Inspect") {
				test.Fatalf("drawer did not open with focus: open=%v", drawerOpen.Peek())
			}
			tester.Key(0, ui.KeyTab)
			if !tester.Focused("Delete Item") {
				test.Fatal("Tab did not reach Delete Item inside drawer")
			}
			tester.Key(0, ui.KeyEnter)
			tester.Advance(time.Second)
			if !confirmOpen.Peek() || !tester.Focused("Confirm") {
				test.Fatalf("nested dialog did not open with focus: open=%v", confirmOpen.Peek())
			}

			// Escape closes only the inner dialog and restores focus immediately to Delete Item in the drawer.
			tester.Key(0, ui.KeyEscape)
			if confirmOpen.Peek() || !drawerOpen.Peek() {
				test.Fatalf("Escape should close only inner dialog: confirm=%v drawer=%v", confirmOpen.Peek(), drawerOpen.Peek())
			}
			if !tester.Focused("Delete Item") {
				test.Fatal("closing nested dialog via Escape did not restore focus to drawer opener immediately")
			}
			tester.Advance(time.Second)
			if !tester.Focused("Delete Item") {
				test.Fatal("focus left drawer opener after exit transition settled")
			}

			// Reopen via keyboard, dismiss via backdrop click, verify focus still returns to drawer.
			tester.Key(0, ui.KeyEnter)
			tester.Advance(time.Second)
			if !confirmOpen.Peek() || !tester.Focused("Confirm") {
				test.Fatal("nested dialog did not reopen")
			}
			tester.ClickAt(ui.Point{X: 4, Y: 4})
			if confirmOpen.Peek() || !drawerOpen.Peek() || !tester.Focused("Delete Item") {
				test.Fatalf("backdrop dismiss broke immediate nested focus restore: confirm=%v drawer=%v", confirmOpen.Peek(), drawerOpen.Peek())
			}
			tester.Advance(time.Second)

			// Closing the drawer returns focus to Open Drawer in the main window.
			tester.Key(0, ui.KeyEscape)
			if drawerOpen.Peek() || !tester.Focused("Open Drawer") {
				test.Fatal("closing drawer did not restore focus to main window")
			}
			tester.Advance(time.Second)
		})
	}
	test.Run("AlertDialogInsideDrawer", func(test *testing.T) {
		drawerOpen := ui.NewSignal(false)
		alertOpen := ui.NewSignal(false)
		tester := ui.NewTesterWith(func() {
			kit.Button("Open Drawer", kit.ButtonOptions{}).OnClick(func() { drawerOpen.Set(true) })
			kit.Drawer(drawerOpen, kit.ModalOptions{Label: "Inspector"}, func() {
				ui.Button("Inspect")
				ui.Button("Remove").OnClick(func() { alertOpen.Set(true) })
				kit.AlertDialog(alertOpen, "Remove item?", "This cannot be undone.",
					ui.AlertButton{Label: "Cancel"},
					ui.AlertButton{Label: "Delete", Destructive: true})
			})
		}, 720, 480, ui.TesterOptions{})
		checkRetained(test, tester)
		if err := tester.Focus("Open Drawer"); err != nil {
			test.Fatal(err)
		}
		tester.Key(0, ui.KeyEnter)
		tester.Advance(time.Second)
		tester.Key(0, ui.KeyTab)
		if !tester.Focused("Remove") {
			test.Fatal("Tab did not reach Remove inside drawer")
		}
		tester.Key(0, ui.KeyEnter)
		tester.Frame()
		if !alertOpen.Peek() || !tester.Focused("Cancel") {
			test.Fatal("AlertDialog did not open with focus on default Cancel button")
		}
		tester.Key(0, ui.KeyEscape)
		if alertOpen.Peek() || !drawerOpen.Peek() || !tester.Focused("Remove") {
			test.Fatalf("closing AlertDialog did not restore focus to drawer: alert=%v drawer=%v", alertOpen.Peek(), drawerOpen.Peek())
		}
	})
}

func TestModalAnimateNilLeavesZeroExitFrames(test *testing.T) {
	bg := style.Hex("#ffffff")
	panelFill := style.Hex("#112233")
	for _, variant := range []struct {
		name  string
		build func(*ui.Signal[bool], kit.ModalOptions, func())
	}{
		{"Dialog", kit.Dialog}, {"Sheet", kit.Sheet}, {"Drawer", kit.Drawer},
	} {
		test.Run(variant.name, func(test *testing.T) {
			open := ui.NewSignal(false)
			tester := ui.NewTesterWith(func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg))
				variant.build(open, kit.ModalOptions{
					Label: "Sensitive",
					Style: []style.Attr{ui.Animate(nil), style.Background(panelFill)},
				}, func() {
					ui.Button("Secret Action")
				})
			}, 600, 440, ui.TesterOptions{ReduceMotion: false})
			checkRetained(test, tester)

			open.Set(true)
			tester.Frame()
			if tester.Animating() {
				test.Fatal("ui.Animate(nil) modal should not animate on enter")
			}
			panel, found := tester.AccessByRole(ui.RoleDialog, "Sensitive")
			if !found || !tester.HasExactText("Secret Action") {
				test.Fatalf("modal missing after open: found=%v", found)
			}
			// Sample inside the flat top padding (past corner radius) to inspect the panel fill itself.
			px, py := int(panel.Bounds.X)+20, int(panel.Bounds.Y)+6
			checkColor(test, tester, px, py, panelFill)

			// Closing via signal must clear content, role, animation, and pixels on the very next frame.
			open.Set(false)
			tester.Frame()
			if tester.Animating() || tester.HasExactText("Secret Action") {
				test.Fatalf("ui.Animate(nil) modal left exit animation or content: animating=%v texts=%v", tester.Animating(), tester.Texts())
			}
			if _, stillThere := tester.AccessByRole(ui.RoleDialog, "Sensitive"); stillThere {
				test.Fatal("ui.Animate(nil) modal still present in accessibility tree after close")
			}
			checkColor(test, tester, px, py, bg)
			checkColor(test, tester, 4, 4, bg)

			// Reopen and close via Escape: still zero exit frames.
			open.Set(true)
			tester.Frame()
			tester.Key(0, ui.KeyEscape)
			if tester.Animating() || tester.HasExactText("Secret Action") {
				test.Fatalf("ui.Animate(nil) modal left exit frames after Escape: animating=%v", tester.Animating())
			}
			checkColor(test, tester, px, py, bg)
		})
	}
	test.Run("Popover", func(test *testing.T) {
		open := ui.NewSignal(false)
		tester := ui.NewTesterWith(func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(bg), style.Padding(20)).Children(func() {
				anchor := ui.Button("Trigger").OnClick(func() { open.Set(true) })
				kit.Popover(anchor, open, kit.PopoverOptions{
					Style: []style.Attr{style.Of(ui.Animate(nil)), style.Background(panelFill)},
				}, func() {
					ui.Text("Secret Tip").Style(style.TextColor(style.Hex("#ffffff")))
				})
			})
		}, 400, 300, ui.TesterOptions{ReduceMotion: false})
		checkRetained(test, tester)
		if err := tester.Click("Trigger"); err != nil {
			test.Fatal(err)
		}
		if tester.Animating() || !tester.HasExactText("Secret Tip") {
			test.Fatalf("popover Animate(nil) animated or did not open: animating=%v", tester.Animating())
		}
		tip, found := tester.Find("Secret Tip")
		if !found {
			test.Fatal("missing popover text")
		}
		open.Set(false)
		tester.Frame()
		if tester.Animating() || tester.HasExactText("Secret Tip") {
			test.Fatalf("popover Animate(nil) left exit frames: animating=%v", tester.Animating())
		}
		checkColor(test, tester, int(tip.X), int(tip.Y), bg)
	})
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
