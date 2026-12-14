package mygoui_test

import (
	"runtime"
	"slices"
	"testing"
	"time"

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

func TestMenusAndSplitButtonMatchUiarcUnderVioletAccent(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	dropOpen := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Column().Style(style.Width(400), style.Padding(20), style.Gap(12)).Children(func() {
				kit.DropdownMenu("Options", func(menu *ui.Menu) {
					menu.Item("Duplicate")
					menu.Separator()
					menu.Item("Delete").Danger()
				}, kit.DropdownOptions{
					Trigger: kit.ButtonOptions{Variant: kit.Secondary},
					Menu:    ui.PopoverMenuButtonOptions{Open: dropOpen},
				})
				kit.SplitButton("Deploy", func() {}, func(menu *ui.Menu) {
					menu.Item("Staging")
				}, kit.SplitButtonOptions{Primary: true, Size: kit.Medium})
				kit.SplitButton("Draft", func() {}, func(menu *ui.Menu) {
					menu.Item("Schedule")
				}, kit.SplitButtonOptions{Primary: false, Size: kit.Small})
			})
		})
	}, 520, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	// DropdownMenu trigger stays compact (AlignSelf Start, not 400px-40px=360px wide).
	optRect, okOpt := tester.Find("Options")
	if !okOpt || optRect.W >= 240 {
		test.Fatalf("DropdownMenu trigger stretched in Column: %v", optRect)
	}
	// Primary SplitButton matches ControlHeights.Medium (44px) and uses monochrome Foreground (not Violet!).
	deployRect, okDeploy := tester.Find("Deploy")
	if !okDeploy || deployRect.H < 42 || deployRect.H > 45 {
		test.Fatalf("Primary SplitButton height = %v, want ~44", deployRect.H)
	}
	checkColor(test, tester, int(deployRect.X+10), int(deployRect.Y+4), tokens.Foreground)
	// Secondary SplitButton Small matches ControlHeights.Small (36px).
	draftRect, okDraft := tester.Find("Draft")
	if !okDraft || draftRect.H < 34 || draftRect.H > 37 {
		test.Fatalf("Secondary SplitButton Small height = %v, want ~36", draftRect.H)
	}

	// Open DropdownMenu via keyboard so first item ("Duplicate") is highlighted: must use SurfaceMuted, NOT Violet!
	if err := tester.Focus("Options"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyDown)
	tester.Advance(time.Second)
	dupRect, okDup := tester.Find("Duplicate")
	if !okDup {
		test.Fatal("DropdownMenu did not open")
	}
	checkColor(test, tester, int(dupRect.X+8), int(dupRect.Center().Y), tokens.SurfaceMuted)
}

func TestContextMenuHighlightUnderVioletAndDropdownModifiers(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	hidden := ui.NewSignal(false)
	var dropRect ui.Rect
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			ui.Column().Style(style.Width(360), style.Padding(20), style.Gap(12)).Children(func() {
				kit.DropdownMenu("StretchedMenu", func(m *ui.Menu) {
					m.Item("Action")
				}, kit.DropdownOptions{}).
					Hidden(hidden.Get).
					Style(style.Width(style.Fill))

				kit.ContextMenu(ui.Button("Target"), func(m *ui.Menu) {
					m.Item("Open").Shortcut(ui.Cmd, ui.KeyO)
					m.Item("Duplicate")
					m.Separator()
					m.Item("Delete").Danger()
				})
			})
		})
	}, 520, 380, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	// Width(Fill) on DropdownMenu's returned element stretches the visible button (360 - 40 = 320px).
	var ok bool
	dropRect, ok = tester.Find("StretchedMenu")
	if !ok || dropRect.W < 300 {
		test.Fatalf("DropdownMenu Width(Fill) did not reach outer width: %v", dropRect)
	}
	hidden.Set(true)
	tester.Frame()
	if _, visible := tester.Find("StretchedMenu"); visible {
		test.Fatal("DropdownMenu Hidden(true) did not hide outermost wrapper")
	}

	// ContextMenu drawn fallback under Light & Dark Violet must use neutral high-contrast highlight
	// keeping shortcut glyphs (⌘O) visible and leaving disabled items un-highlighted on hover.
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		test.Run(mode, func(test *testing.T) {
			tok := kit.Palette(dark, kit.Violet)
			archiveClicks := 0
			tt := ui.NewTesterWith(func() {
				kit.ThemeScope(tok.Theme(), func() {
					kit.ContextMenu(ui.Button("Target"), func(m *ui.Menu) {
						m.Item("Open").Shortcut(ui.Cmd, ui.KeyO)
						m.Item("Duplicate")
						m.Separator()
						m.Item("Archive").Disabled(true).OnClick(func() { archiveClicks++ })
						m.Item("Delete").Danger()
					})
				})
			}, 480, 340, ui.TesterOptions{ReduceMotion: true})
			checkRetained(test, tt)

			wantHi := tok.Foreground
			wantDisabledHover := tok.SurfaceRaised
			if runtime.GOOS == "windows" {
				// Windows sets menusReachUnavailable = true (ui/menu.go:1902), so disabled rows
				// receive stateFocused; ContextMenu uses t.TextSecondary rather than solid t.Foreground.
				wantHi = tok.TextSecondary
				wantDisabledHover = tok.TextSecondary
			}

			tt.SetSystemMenus(false)
			if err := tt.RightClick("Target"); err != nil {
				test.Fatal(err)
			}
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyDown)
			tt.Advance(time.Second)

			openRect, okOpen := tt.Find("Open")
			if !okOpen {
				test.Fatal("ContextMenu Open item missing")
			}
			checkColor(test, tt, int(openRect.X+4), int(openRect.Center().Y), wantHi)

			// Verify highlight stays neutral (zero Violet chroma) and shortcut glyphs (⌘O) maintain >= 4.5:1 contrast.
			img := tt.Image()
			bgRGBA := img.RGBAAt(int(openRect.X+4), int(openRect.Center().Y))
			if int(bgRGBA.B)-int(bgRGBA.G) > 10 || int(bgRGBA.R)-int(bgRGBA.G) > 10 {
				test.Fatalf("ContextMenu highlight must be neutral monochrome, got %+v", bgRGBA)
			}
			bgLum := luminance(style.RGB(bgRGBA.R, bgRGBA.G, bgRGBA.B))
			bestContrast := 0.0
			for y := int(openRect.Y) + 4; y < int(openRect.Y+openRect.H)-4; y++ {
				for x := int(openRect.X+openRect.W) - 42; x < int(openRect.X+openRect.W)-6; x++ {
					p := img.RGBAAt(x, y)
					fgLum := luminance(style.RGB(p.R, p.G, p.B))
					hiL, loL := max(bgLum, fgLum), min(bgLum, fgLum)
					if ratio := (hiL + 0.05) / (loL + 0.05); ratio > bestContrast {
						bestContrast = ratio
					}
				}
			}
			if bestContrast < 4.5 {
				test.Fatalf("ContextMenu highlighted row shortcut contrast %.2f < 4.5 on bg %+v", bestContrast, bgRGBA)
			}

			// Hovering enabled Duplicate updates focus highlight cleanly to neutral monochrome (never purple).
			if err := tt.Hover("Duplicate"); err != nil {
				test.Fatal(err)
			}
			tt.Advance(time.Second)
			dupRect, okDup := tt.Find("Duplicate")
			if !okDup {
				test.Fatal("ContextMenu Duplicate item missing")
			}
			checkColor(test, tt, int(dupRect.X+4), int(dupRect.Center().Y), wantHi)

			// Hovering/clicking disabled Archive must NOT paint solid tok.Foreground or trigger OnClick.
			if err := tt.Hover("Archive"); err != nil {
				test.Fatal(err)
			}
			tt.Advance(time.Second)
			archRect, okArch := tt.Find("Archive")
			if !okArch {
				test.Fatal("ContextMenu Archive item missing")
			}
			archPx := tt.Image().RGBAAt(int(archRect.X+4), int(archRect.Center().Y))
			if archPx.R == tok.Foreground.R && archPx.G == tok.Foreground.G && archPx.B == tok.Foreground.B {
				test.Fatalf("disabled ContextMenu row must never paint solid Foreground %+v, got %+v", tok.Foreground, archPx)
			}
			checkColor(test, tt, int(archRect.X+4), int(archRect.Center().Y), wantDisabledHover)

			tt.ClickAt(archRect.Center())
			tt.Advance(time.Second)
			if archiveClicks != 0 {
				test.Fatalf("disabled ContextMenu Archive item triggered OnClick %d times", archiveClicks)
			}
		})
	}
}
