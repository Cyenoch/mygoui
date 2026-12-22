package uiarc_test

import (
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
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

func TestAlertBackdropFadesWithPanel(test *testing.T) {
	open := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Hex("#ffffff")))
		kit.AlertDialog(open, "Discard changes?", "", ui.AlertButton{Label: "Stay"})
	}, 320, 480, ui.TesterOptions{ReduceMotion: false})
	checkRetained(test, tester)
	brightness := func() uint8 { return tester.Image().RGBAAt(2, 2).R }
	background := brightness()
	open.Set(true)
	tester.Frame()
	enter := brightness()
	tester.Advance(time.Second)
	shaded := brightness()
	open.Set(false)
	tester.Frame()
	exit := brightness()
	tester.Advance(time.Second)
	if enter <= shaded || exit >= background || brightness() != background {
		test.Fatalf("unexpected backdrop fade: background=%d enter=%d shaded=%d exit=%d", background, enter, shaded, exit)
	}
}

func TestAlertEscapeRefusalKeepsFocus(test *testing.T) {
	open := ui.NewSignal(true)
	busy := ui.NewSignal(true)
	tester := ui.NewTesterWith(func() {
		kit.AlertDialog(open, "Discard changes?", "Saving draft…",
			ui.AlertButton{Label: "Stay"}, ui.AlertButton{Label: "Discard", Destructive: true})
		ui.Watch(open.Get, func(on, _ bool) {
			if !on && busy.Peek() {
				open.Set(true)
			}
		})
	}, 320, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Discard"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyEscape)
	if !open.Peek() || !tester.Focused("Discard") {
		test.Fatal("refused Escape should preserve the alert and its focused action")
	}
	busy.Set(false)
	tester.Key(0, ui.KeyEscape)
	if open.Peek() || tester.HasExactText("Discard changes?") {
		test.Fatal("Escape should dismiss once the draft is saved")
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

func TestStructuredDialogDrawerSidesAndAlertButtonColors(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	dialogOpen := ui.NewSignal(false)
	drawerOpen := ui.NewSignal(false)
	alertOpen := ui.NewSignal(false)

	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tokens.Background))
			kit.Dialog(dialogOpen, kit.ModalOptions{
				Label:       "Workspace settings",
				Title:       "Workspace settings",
				Description: "Configure workspace defaults.",
				Footer:      func() { kit.Button("Save", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}) },
			}, func() {
				ui.Text("Body copy")
			})
			kit.Drawer(drawerOpen, kit.ModalOptions{
				Label: "Side panel",
				Title: "Navigation",
				Side:  kit.DrawerLeft,
			}, func() {
				ui.Text("Drawer items")
			})
			kit.AlertDialog(alertOpen, "Delete project?", "All items will be removed.",
				ui.AlertButton{Label: "Cancel"},
				ui.AlertButton{Label: "Delete", Destructive: true})
		})
	}, 640, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	// Structured Dialog closes via its Close button.
	dialogOpen.Set(true)
	tester.Frame()
	if !tester.HasExactText("Workspace settings") || !tester.HasExactText("Configure workspace defaults.") || !tester.HasExactText("Body copy") {
		test.Fatalf("structured dialog missing parts: %v", tester.Texts())
	}
	if dialog, found := tester.AccessByRole(ui.RoleDialog, "Workspace settings"); !found || dialog.Description != "Configure workspace defaults." {
		test.Fatalf("missing dialog description: %q", dialog.Description)
	}
	if err := tester.Click("Close"); err != nil {
		test.Fatal(err)
	}
	if dialogOpen.Peek() || tester.HasExactText("Body copy") {
		test.Fatal("dialog close button did not dismiss dialog")
	}

	// Left Drawer docks at X == 0 and fills height.
	drawerOpen.Set(true)
	tester.Frame()
	panel, ok := tester.AccessByRole(ui.RoleDialog, "Side panel")
	if !ok || panel.Bounds.X != 0 || panel.Bounds.H != 480 {
		test.Fatalf("left drawer bounds unexpected: %+v", panel.Bounds)
	}
	drawerOpen.Set(false)
	tester.Frame()

	// AlertDialog under Violet accent: Cancel must be Secondary (Surface fill, NOT Violet!), Delete must be high-contrast Danger.
	alertOpen.Set(true)
	tester.Frame()
	tester.Advance(time.Second)
	cancelBox, okCancel := tester.Find("Cancel")
	deleteBox, okDelete := tester.Find("Delete")
	if !okCancel || !okDelete {
		test.Fatal("missing AlertDialog buttons")
	}
	checkColor(test, tester, int(cancelBox.X+18), int(cancelBox.Y+6), tokens.Surface)
	checkColor(test, tester, int(deleteBox.X+18), int(deleteBox.Y+6), tokens.Danger)
}

func TestPopconfirmAndTooltipWith(test *testing.T) {
	open := ui.NewSignal(false)
	confirmed := false
	placement := ui.Placement{Side: ui.SideBottom, Offset: 8}
	tester := ui.NewTesterWith(func() {
		ui.Row().Style(style.Padding(40), style.Gap(16)).Children(func() {
			anchor := kit.Button("Archive", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { open.Set(true) })
			kit.Popconfirm(anchor, open, kit.PopconfirmOptions{
				Title:        "Archive project?",
				Description:  "You can restore it later.",
				ConfirmLabel: "Archive item",
				Destructive:  true,
				OnConfirm:    func() { confirmed = true },
			})
			tipTarget := kit.Button("Info", kit.ButtonOptions{Variant: kit.Secondary})
			kit.TooltipWith(tipTarget, "Follows pointer", kit.TooltipOptions{
				Placement:      &placement,
				FollowsPointer: true,
			})
		})
	}, 560, 360, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if err := tester.Click("Archive"); err != nil {
		test.Fatal(err)
	}
	if !open.Peek() || !tester.HasExactText("Archive project?") || !tester.Focused("Cancel") {
		test.Fatalf("destructive popconfirm did not open with Cancel focused: open=%v texts=%v", open.Peek(), tester.Texts())
	}
	if err := tester.Click("Archive item"); err != nil {
		test.Fatal(err)
	}
	if open.Peek() || !confirmed {
		test.Fatal("popconfirm confirm button did not run callback and close")
	}

	if err := tester.Hover("Info"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(time.Second)
	if !tester.HasExactText("Follows pointer") {
		test.Fatal("TooltipWith did not show on hover")
	}
}

func TestPopconfirmLoadingRespectsControlledOpen(t *testing.T) {
	open := ui.NewSignal(false)
	loading := ui.NewSignal(true)
	tester := ui.NewTesterWith(func() {
		anchor := kit.Button("Archive", kit.ButtonOptions{})
		kit.Popconfirm(anchor, open, kit.PopconfirmOptions{Title: "Archive item?", Loading: loading.Get})
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	if open.Peek() || tester.HasExactText("Archive item?") {
		t.Fatal("loading opened a closed popconfirm on mount")
	}
	open.Set(true)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.ClickAt(ui.Point{X: 460, Y: 300})
	if !open.Peek() || !tester.HasExactText("Archive item?") {
		t.Fatal("loading allowed user dismissal")
	}
	open.Set(false)
	tester.Frame()
	if open.Peek() || tester.HasExactText("Archive item?") {
		t.Fatal("loading reversed the owner's close")
	}
}

func TestSheetGesturesDrawerEdgesAndPopconfirmLoading(test *testing.T) {
	sheetOpen := ui.NewSignal(false)
	topOpen := ui.NewSignal(false)
	bottomOpen := ui.NewSignal(false)
	confirmOpen := ui.NewSignal(false)
	loading := ui.NewSignal(false)
	confirmCalls, cancelCalls := 0, 0

	tester := ui.NewTesterWith(func() {
		ui.Row().Style(style.Padding(24), style.Gap(12)).Children(func() {
			anchor := kit.Button("Delete", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { confirmOpen.Set(true) })
			kit.Popconfirm(anchor, confirmOpen, kit.PopconfirmOptions{
				Title:        "Delete item?",
				ConfirmLabel: "Confirm",
				Destructive:  true,
				Loading:      loading.Get,
				OnCancel:     func() { cancelCalls++ },
				OnConfirm: func() {
					confirmCalls++
					loading.Set(true)
				},
			})
		})
		kit.Sheet(sheetOpen, kit.ModalOptions{Title: "Upload"}, func() {
			ui.Text("Sheet content")
		})
		kit.Drawer(topOpen, kit.ModalOptions{Title: "Top panel", Side: kit.DrawerTop}, func() {
			ui.Text("Top drawer body")
		})
		kit.Drawer(bottomOpen, kit.ModalOptions{Title: "Edge panel", Side: kit.DrawerBottom}, func() {
			ui.Text("Bottom drawer body")
		})
	}, 640, 480, ui.TesterOptions{ReduceMotion: false})
	checkRetained(test, tester)

	// Sheet: sub-threshold downward drag snaps back; large downward drag dismisses.
	sheetOpen.Set(true)
	tester.Advance(500 * time.Millisecond)
	panel, ok := tester.AccessByRole(ui.RoleDialog, "Upload")
	if !ok {
		test.Fatal("Sheet missing title accessibility fallback")
	}
	dragStart := ui.Point{X: panel.Bounds.Center().X, Y: panel.Bounds.Y + 12}
	tester.Drag(dragStart, ui.Point{X: dragStart.X, Y: dragStart.Y + 24})
	tester.Advance(500 * time.Millisecond)
	if !sheetOpen.Peek() || !tester.HasExactText("Sheet content") {
		test.Fatal("sub-threshold drag closed Sheet instead of snapping back")
	}
	tester.Drag(dragStart, ui.Point{X: dragStart.X, Y: dragStart.Y + 220})
	tester.Key(0, ui.KeyEscape)
	if sheetOpen.Peek() {
		test.Fatal("Escape did not close outgoing Sheet")
	}
	sheetOpen.Set(true)
	tester.Advance(time.Second)
	if !sheetOpen.Peek() {
		test.Fatal("old swipe closed the reopened Sheet")
	}
	tester.Drag(dragStart, ui.Point{X: dragStart.X, Y: dragStart.Y + 220})
	tester.Advance(600 * time.Millisecond)
	if sheetOpen.Peek() || tester.HasExactText("Sheet content") {
		test.Fatal("downward drag past threshold did not dismiss Sheet")
	}

	// Top Drawer docks at Y == 0 full width.
	topOpen.Set(true)
	tester.Advance(500 * time.Millisecond)
	tPanel, okTop := tester.AccessByRole(ui.RoleDialog, "Top panel")
	if !okTop || tPanel.Bounds.W != 640 || tPanel.Bounds.Y != 0 {
		test.Fatalf("top drawer bounds unexpected: %+v", tPanel.Bounds)
	}
	topOpen.Set(false)
	tester.Advance(400 * time.Millisecond)

	// Bottom Drawer docks at bottom edge full width.
	bottomOpen.Set(true)
	tester.Advance(500 * time.Millisecond)
	dPanel, okDrawer := tester.AccessByRole(ui.RoleDialog, "Edge panel")
	if !okDrawer || dPanel.Bounds.W != 640 || dPanel.Bounds.Y+dPanel.Bounds.H < 479 {
		test.Fatalf("bottom drawer bounds unexpected: %+v", dPanel.Bounds)
	}
	bottomOpen.Set(false)
	tester.Advance(400 * time.Millisecond)

	// Popconfirm calls OnConfirm first and refuses to close while Loading() becomes true.
	if err := tester.Click("Delete"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(300 * time.Millisecond)
	if err := tester.Click("Confirm"); err != nil {
		test.Fatal(err)
	}
	if !confirmOpen.Peek() || confirmCalls != 1 {
		test.Fatalf("Popconfirm closed while Loading became true: open=%v calls=%d", confirmOpen.Peek(), confirmCalls)
	}
	tester.Key(0, ui.KeyEscape)
	tester.ClickAt(ui.Point{X: 600, Y: 430})
	if !confirmOpen.Peek() || !tester.HasExactText("Delete item?") || cancelCalls != 0 {
		test.Fatal("loading confirmation should refuse Escape and outside dismissal")
	}
	loading.Set(false)
	tester.Frame()
	if err := tester.Click("Cancel"); err != nil {
		test.Fatal(err)
	}
	tester.Advance(300 * time.Millisecond)
	if confirmOpen.Peek() || confirmCalls != 1 || cancelCalls != 1 {
		test.Fatalf("Popconfirm did not close after Loading cleared: open=%v calls=%d", confirmOpen.Peek(), confirmCalls)
	}
}
