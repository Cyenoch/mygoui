package uiarc_test

import (
	"runtime"
	"slices"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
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
	tester.Key(0, ui.KeyRight)
	if !tester.Focused("Other formats") {
		test.Fatal("Right did not focus the split menu trigger")
	}
	tester.Key(0, ui.KeyLeft)
	if !tester.Focused("Save") {
		test.Fatal("Left did not return to the primary action")
	}
	tester.Key(0, ui.KeyEnter)
	tester.Key(ui.Alt, ui.KeyDown)
	if !tester.HasExactText("Save copy") || saves != 1 {
		test.Fatal("Alt+Down should open the menu without repeating the main action")
	}
	tester.Key(0, ui.KeyEscape)
	if tester.HasExactText("Save copy") || saves != 1 || copies != 0 {
		test.Fatal("Escape should dismiss the split menu without invoking either action")
	}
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

			// Hovering/clicking disabled Archive: non-Windows leaves background un-highlighted (SurfaceRaised);
			// Windows (menusReachUnavailable=true) focuses row in wantHi while keeping legible TextMuted contrast (< enabled AccentText) and never firing OnClick.
			if err := tt.Hover("Archive"); err != nil {
				test.Fatal(err)
			}
			tt.Advance(time.Second)
			archRect, okArch := tt.Find("Archive")
			if !okArch {
				test.Fatal("ContextMenu Archive item missing")
			}
			archImg := tt.Image()
			if runtime.GOOS == "windows" {
				checkColor(test, tt, int(archRect.X+4), int(archRect.Center().Y), wantHi)
				archBg := archImg.RGBAAt(int(archRect.X+4), int(archRect.Center().Y))
				if int(archBg.B)-int(archBg.G) > 10 || int(archBg.R)-int(archBg.G) > 10 {
					test.Fatalf("Windows focused disabled row must be neutral monochrome, got %+v", archBg)
				}
				archBgLum := luminance(style.RGB(archBg.R, archBg.G, archBg.B))
				archBestContrast := 0.0
				for y := int(archRect.Y) + 4; y < int(archRect.Y+archRect.H)-4; y++ {
					for x := int(archRect.X) + 10; x < int(archRect.X+archRect.W)-10; x++ {
						p := archImg.RGBAAt(x, y)
						fgLum := luminance(style.RGB(p.R, p.G, p.B))
						hiL, loL := max(archBgLum, fgLum), min(archBgLum, fgLum)
						if ratio := (hiL + 0.05) / (loL + 0.05); ratio > archBestContrast {
							archBestContrast = ratio
						}
					}
				}
				if archBestContrast < 2.9 {
					test.Fatalf("Windows disabled focused row text contrast %.2f < 2.9 on bg %+v", archBestContrast, archBg)
				}
				if archBestContrast >= bestContrast-3.0 {
					test.Fatalf("Windows disabled row text contrast %.2f should stay softer than enabled %.2f", archBestContrast, bestContrast)
				}
			} else {
				checkColor(test, tt, int(archRect.X+4), int(archRect.Center().Y), tok.SurfaceRaised)
			}

			tt.ClickAt(archRect.Center())
			tt.Advance(time.Second)
			if archiveClicks != 0 {
				test.Fatalf("disabled ContextMenu Archive item triggered OnClick %d times", archiveClicks)
			}
		})
	}
}

func TestContextMenuDisabledFocusContrastAcrossPalettes(test *testing.T) {
	for _, tc := range []struct {
		name     string
		dark     bool
		accent   kit.Accent
		minMuted float64
	}{
		{"light-neutral", false, kit.Neutral, 3.8},
		{"light-violet", false, kit.Violet, 3.8},
		{"light-amber", false, kit.Amber, 3.8},
		{"dark-neutral", true, kit.Neutral, 2.99},
		{"dark-violet", true, kit.Violet, 2.99},
		{"dark-amber", true, kit.Amber, 2.99},
	} {
		test.Run(tc.name, func(test *testing.T) {
			tok := kit.Palette(tc.dark, tc.accent)
			tt := ui.NewTesterWith(func() {
				kit.ThemeScope(tok.Theme(), func() {
					kit.ContextMenu(ui.Button("Target"), func(m *ui.Menu) {
						m.Item("Open").Shortcut(ui.Cmd, ui.KeyO)
						m.Item("Archive").Disabled(true)
					})
				})
			}, 420, 260, ui.TesterOptions{ReduceMotion: true})
			checkRetained(test, tt)
			tt.SetSystemMenus(false)
			if err := tt.RightClick("Target"); err != nil {
				test.Fatal(err)
			}
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyDown)
			tt.Advance(time.Second)

			openRect, ok := tt.Find("Open")
			if !ok {
				test.Fatal("ContextMenu Open item missing")
			}
			bgPx := tt.Image().RGBAAt(int(openRect.X+4), int(openRect.Center().Y))
			bgLum := luminance(style.RGB(bgPx.R, bgPx.G, bgPx.B))
			mutedLum := luminance(tok.TextMuted)
			accentInkLum := luminance(tok.AccentForeground)

			mutedRatio := (max(bgLum, mutedLum) + 0.05) / (min(bgLum, mutedLum) + 0.05)
			if mutedRatio < tc.minMuted {
				test.Fatalf("%s: TextMuted (%v) contrast on ContextMenu highlight (%v) = %.2f < %.2f",
					tc.name, tok.TextMuted, bgPx, mutedRatio, tc.minMuted)
			}
			enabledRatio := (max(bgLum, accentInkLum) + 0.05) / (min(bgLum, accentInkLum) + 0.05)
			if enabledRatio < 10.0 {
				test.Fatalf("%s: AccentForeground (%v) contrast on highlight (%v) = %.2f < 10.0",
					tc.name, tok.AccentForeground, bgPx, enabledRatio)
			}
			if enabledRatio <= mutedRatio+5.0 {
				test.Fatalf("%s: enabled contrast (%.2f) must remain clearly stronger than muted (%.2f)",
					tc.name, enabledRatio, mutedRatio)
			}
		})
	}
}

func TestDrawnMenuAndContext(t *testing.T) {
	checked := ui.NewSignal(false)
	calls := 0
	tt := ui.NewTesterWith(func() {
		build := func(m *kit.MenuItems) {
			m.CheckItem("Pin", checked).KeepOpen()
			m.Separator()
			m.Item("Remove", func() { t.Fatal("disabled action ran") }).Disabled(true)
			m.Submenu("Export", func(sub *kit.MenuItems) {
				sub.Item("PDF", func() { calls++ })
			})
		}
		kit.Menu("Actions", build)
		kit.DrawnContextMenu(ui.Button("Document"), build)
	}, 420, 280, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	tt.SetSystemMenus(true)
	if err := tt.Focus("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !checked.Peek() || !tt.Focused("Pin") {
		t.Fatal("check item lost focus or failed to toggle")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if calls != 1 || !tt.Focused("Actions") || tt.HasText("Pin") {
		t.Fatal("submenu did not select and restore focus")
	}
	if err := tt.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	if !tt.Checked("Pin") || len(tt.Menu()) != 0 {
		t.Fatal("expected drawn context menu with current check state")
	}
	if err := tt.Click("Pin"); err != nil || checked.Peek() {
		t.Fatalf("context toggle failed: %v", err)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Pin") {
		t.Fatal("context menu stayed open")
	}
}

func TestDrawnMenubarSkipsDisabledTrigger(t *testing.T) {
	var picked string
	locked := ui.NewSignal(true)
	tt := ui.NewTesterWith(func() {
		kit.Menubar("Application", func(bar *kit.MenubarItems) {
			bar.Menu("File", func(m *kit.MenuItems) { m.Item("New", func() { picked = "New" }) })
			bar.Menu("Edit", func(m *kit.MenuItems) { m.Item("Copy", func() { picked = "Copy" }) }).Disabled(locked.Get)
			bar.Menu("Help", func(m *kit.MenuItems) { m.Item("About", func() { picked = "About" }) })
		})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	if err := tt.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if picked != "About" || !tt.Focused("Help") {
		t.Fatalf("Right then Enter picked %q, want About and focus on Help", picked)
	}
	tt.Key(0, ui.KeyDown)
	if err := tt.Hover("Edit"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Copy") || !tt.HasText("About") {
		t.Fatal("hover switched to disabled menu")
	}
	locked.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Copy") {
		t.Fatal("Left skipped re-enabled Edit")
	}
	locked.Set(true)
	tt.Frame()
	if tt.HasText("Copy") {
		t.Fatal("disabling Edit left Copy open")
	}
}

func TestDrawnNavigationDisabledHover(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		kit.NavigationMenu("Main", func(nav *kit.NavigationItems) {
			nav.Menu("Products", func(links *kit.NavigationLinks) {
				links.Link("Overview", func() { t.Fatal("disabled navigation link executed") })
			}).Disabled(true)
		})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	if tt.HasText("Overview") {
		t.Fatal("hover opened disabled navigation")
	}
}

func TestDrawnMenubarAndNavigation(t *testing.T) {
	var picked string
	tt := ui.NewTesterWith(func() {
		ui.Column().Style(style.Padding(12), style.Gap(8)).Children(func() {
			kit.Menubar("Application", func(bar *kit.MenubarItems) {
				bar.Menu("File", func(m *kit.MenuItems) { m.Item("New", func() { picked = "New" }) })
				bar.Menu("Edit", func(m *kit.MenuItems) { m.Item("Copy", func() { picked = "Copy" }) })
			})
			kit.NavigationMenu("Main", func(nav *kit.NavigationItems) {
				nav.Menu("Products", func(links *kit.NavigationLinks) {
					links.Link("Overview", func() { picked = "Overview" })
				})
				nav.Link("Docs", func() { picked = "Docs" })
			})
		})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	for _, pair := range [][2]string{{"File", "Edit"}, {"Products", "Docs"}} {
		left, foundLeft := tt.Find(pair[0])
		right, foundRight := tt.Find(pair[1])
		if !foundLeft || !foundRight || left.Y != right.Y || left.X+left.W > right.X || right.X+right.W > 320 {
			t.Fatalf("expected adjacent triggers within viewport: %v %v", left, right)
		}
	}
	if err := tt.Focus("File"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Copy") || tt.HasText("New") {
		t.Fatal("Right failed to switch open menus")
	}
	tt.Key(0, ui.KeyEnter)
	if picked != "Copy" || !tt.Focused("Edit") {
		t.Fatal("wrong menubar action or focus")
	}
	if err := tt.Hover("Products"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Overview") {
		t.Fatal("navigation opened without delay")
	}
	tt.Advance(80 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleLink, "Overview"); !ok {
		t.Fatal("missing navigation link")
	}
	if err := tt.Focus("Products"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if picked != "Overview" || tt.HasText("Overview") {
		t.Fatal("navigation failed to activate and dismiss")
	}
	if err := tt.Click("Docs"); err != nil || picked != "Docs" {
		t.Fatalf("direct link failed: %v", err)
	}
}

func TestDrawnNavigationLateLinks(t *testing.T) {
	ready := ui.NewSignal(false)
	tt := ui.NewTesterWith(func() {
		kit.NavigationMenu("Main", func(nav *kit.NavigationItems) {
			ui.Show(ready, func() { nav.Link("Home", nil) })
			nav.Menu("Docs", func(links *kit.NavigationLinks) {
				ui.Show(ready, func() { links.Link("Guide", nil) })
			})
		})
	}, 320, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	if err := tt.Focus("Docs"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	ready.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Guide") {
		t.Fatal("Down did not enter the newly mounted panel link")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("Home") {
		t.Fatal("late top-level link did not participate in the list")
	}
}
