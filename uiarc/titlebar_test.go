package uiarc_test

import (
	"image/color"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWindowOptionsAndConfigureWindow(t *testing.T) {
	appearance := kit.NewAppearance(true, kit.Neutral)
	opts := kit.WindowOptions(kit.WindowChrome{
		Title:        "mygoui · Gallery",
		Width:        1220,
		Height:       840,
		MinWidth:     820,
		MinHeight:    560,
		Vibrancy:     mygo.VibrancySidebar,
		VibrancyTint: "light-dark(#ffffff20, #00000030)",
		StateKey:     "gallery.main",
		Appearance:   appearance,
	})
	if opts.TitleBarStyle != mygo.TitleBarHiddenInset {
		t.Fatalf("expected TitleBarHiddenInset, got %q", opts.TitleBarStyle)
	}
	if opts.TitleBarHeight != 52 {
		t.Fatalf("expected default TitleBarHeight 52, got %d", opts.TitleBarHeight)
	}
	if runtime.GOOS == "darwin" {
		if opts.TrafficLightPosition == nil || opts.TrafficLightPosition.X != 16 || opts.TrafficLightPosition.Y != 19 {
			t.Fatalf("unexpected TrafficLightPosition: %+v", opts.TrafficLightPosition)
		}
	}
	if opts.BackgroundColor != "" {
		t.Fatalf("expected vibrant BackgroundColor to stay empty so vibrancy shows through, got %q", opts.BackgroundColor)
	}
	opaqueOpts := kit.WindowOptions(kit.WindowChrome{
		Title:      "mygoui · Opaque",
		Appearance: appearance,
	})
	if !strings.HasPrefix(opaqueOpts.BackgroundColor, "light-dark(#ffffff, #") {
		t.Fatalf("unexpected opaque BackgroundColor %q", opaqueOpts.BackgroundColor)
	}
	if opts.Vibrancy != mygo.VibrancySidebar || opts.StateKey != "gallery.main" {
		t.Fatalf("lost vibrancy or stateKey: %+v", opts)
	}

	custom := kit.ConfigureWindow(mygo.WindowOptions{
		TitleBarStyle:  mygo.TitleBarHidden,
		TitleBarHeight: 44,
	}, kit.WindowChrome{Title: "Custom"})
	if custom.TitleBarStyle != mygo.TitleBarHidden || custom.TitleBarHeight != 44 || custom.Title != "Custom" {
		t.Fatalf("ConfigureWindow overwrote explicit fields: %+v", custom)
	}

	// Nil-window ApplyWindowTheme should safely update source without panicking.
	kit.ApplyWindowTheme(nil, appearance)
	kit.ApplyWindowTheme(nil, nil)

	// ConfigureWindow with Vibrancy keeps BackgroundColor empty unless explicitly set.
	vibOpts := kit.WindowOptions(kit.WindowChrome{
		Title:    "Glass",
		Vibrancy: mygo.VibrancySidebar,
	})
	if vibOpts.BackgroundColor != "" {
		t.Fatalf("expected empty BackgroundColor for Vibrancy window, got %q", vibOpts.BackgroundColor)
	}
	explicitVib := kit.ConfigureWindow(mygo.WindowOptions{BackgroundColor: "#00000080"}, kit.WindowChrome{
		Vibrancy: mygo.VibrancySidebar,
	})
	if explicitVib.BackgroundColor != "#00000080" {
		t.Fatalf("expected explicit BackgroundColor preserved, got %q", explicitVib.BackgroundColor)
	}
}

func TestTitleBarInsetsDragDoubleClickAndInactiveSoftening(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	doubleClicks := 0
	var actionHits int
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.TitleBar(kit.TitleBarOptions{
				Title:         "Workspace",
				Label:         "Workspace bar",
				OnDoubleClick: func() { doubleClicks++ },
				Leading: func() {
					kit.Button("Menu", kit.ButtonOptions{Size: kit.Small, Variant: kit.Ghost}).OnClick(func() { actionHits++ })
				},
				Trailing: func() {
					kit.Button("Share", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() { actionHits++ })
				},
			})
		})
	}, 720, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	tester.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Right: 20, Bottom: 30, ControlsLeft: 16})

	banner, ok := tester.AccessByRole(ui.RoleBanner, "Workspace bar")
	if !ok || banner.Bounds.H < 52 {
		t.Fatalf("expected TitleBar banner height >= 52, got %+v (found=%v)", banner.Bounds, ok)
	}
	menuBtn, hasMenu := tester.Find("Menu")
	shareBtn, hasShare := tester.Find("Share")
	if !hasMenu || !hasShare {
		t.Fatalf("missing titlebar slot buttons: menu=%v share=%v", hasMenu, hasShare)
	}
	if menuBtn.X < 78 {
		t.Fatalf("leading button %v overlapped macOS traffic lights inset 78", menuBtn)
	}
	if shareBtn.X+shareBtn.W > 720-20 {
		t.Fatalf("trailing button %v overlapped right window controls inset 20", shareBtn)
	}

	// Empty titlebar surface is a drag region; interactive buttons inside it are not.
	emptyPt := ui.Point{X: banner.Bounds.Center().X, Y: 10}
	if !tester.DragRegionAt(emptyPt) {
		t.Fatalf("expected empty titlebar point %v to be a drag region", emptyPt)
	}
	if tester.DragRegionAt(menuBtn.Center()) {
		t.Fatalf("expected interactive button %v not to be a drag region", menuBtn.Center())
	}

	tester.Drag(emptyPt, ui.Point{X: emptyPt.X + 40, Y: emptyPt.Y})
	if tester.WindowDrags() == 0 {
		t.Fatal("expected DragWindow to start window drag")
	}
	tester.PressButton(emptyPt, 0, 2)
	tester.ReleaseButton(emptyPt, 0)
	if doubleClicks != 1 {
		t.Fatalf("expected OnDoubleClick callback once, got %d", doubleClicks)
	}

	// Without OnDoubleClick, double-clicking empty titlebar triggers native system titlebar action.
	sysTester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.TitleBar(kit.TitleBarOptions{Title: "System Double Click"})
		})
	}, 400, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, sysTester)
	sysBanner, _ := sysTester.AccessByRole(ui.RoleBanner, "System Double Click")
	sysPt := sysBanner.Bounds.Center()
	sysTester.PressButton(sysPt, 0, 2)
	sysTester.ReleaseButton(sysPt, 0)
	if sysTester.TitleBarDoubleClicks() != 1 {
		t.Fatalf("expected system TitleBarDoubleClicks=1, got %d", sysTester.TitleBarDoubleClicks())
	}

	// Inactive window softens title contrast to TextMuted.
	titleRect, ok := tester.Find("Workspace")
	if !ok {
		t.Fatal("missing Workspace title text")
	}
	lightTokens := kit.Palette(false, kit.Neutral)
	activeDarkest := darkestPixelIn(tester.Image(), titleRect)
	tester.SetWindowActive(false)
	inactiveDarkest := darkestPixelIn(tester.Image(), titleRect)
	if activeDarkest >= inactiveDarkest {
		t.Fatalf("expected inactive window title luminance (%d) to soften compared to active (%d), muted=%v",
			inactiveDarkest, activeDarkest, lightTokens.TextMuted)
	}
}

func TestTitleBarCustomWindowControlsMaximizeButton(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.TitleBar(kit.TitleBarOptions{
				Title:              "Custom Chrome",
				ShowWindowControls: true,
			})
		})
	}, 640, 120, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	maxBtn, ok := tester.Find("Maximize")
	if !ok {
		t.Fatal("expected Maximize custom window control")
	}
	if got := tester.MaximizeButton(); got != maxBtn {
		t.Fatalf("MaximizeButton()=%v want %v", got, maxBtn)
	}
	if _, ok := tester.Find("Minimize"); !ok {
		t.Fatal("expected Minimize custom window control")
	}
	if _, ok := tester.Find("Close"); !ok {
		t.Fatal("expected Close custom window control")
	}
}

func TestScaffoldFullHeightSidebarAndTrafficLightClearance(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	sidebarW := ui.NewSignal[float32](228)
	collapsed := ui.NewSignal(false)
	selected := ui.NewSignal("overview")

	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.Scaffold(kit.ScaffoldOptions{
				SidebarWidth:     sidebarW,
				SidebarCollapsed: collapsed,
				StartBar: kit.TitleBarOptions{
					Leading: func() { ui.Text("mygoui").Style(s.FontWeight(s.Bold)) },
				},
				TitleBar: kit.TitleBarOptions{
					Title: "Overview",
					Leading: func() {
						kit.SidebarToggle(collapsed, "Toggle sidebar", kit.Override{})
					},
				},
				Sidebar: func() {
					kit.Sidebar(selected, "Nav", func(sidebar *kit.SidebarItems) {
						sidebar.Item("overview", "Overview", kit.SidebarItemOptions{Icon: lucide.LayoutGrid()})
					}, s.Width(s.Fill), s.BorderWidth(0))
				},
				Content: func() {
					ui.Text("Main body").Style(s.Padding(20))
				},
				StatusBar: func() {
					kit.StatusBar("Status", func() { ui.Text("Ready") })
				},
			})
		})
	}, 960, 540, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	tester.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Bottom: 30, ControlsLeft: 16})

	brand, ok := tester.Find("mygoui")
	if !ok || brand.X < 78 {
		t.Fatalf("expected StartBar brand to clear 78px traffic lights, got %v", brand)
	}
	toggle, ok := tester.Find("Toggle sidebar")
	if !ok {
		t.Fatal("missing Toggle sidebar button")
	}
	// When sidebar (228px) is open, content TitleBar clears only normal padding, not an extra 78px.
	if toggle.X < 228 || toggle.X > 260 {
		t.Fatalf("expected Toggle sidebar right after 228px sidebar without double inset, got %v", toggle)
	}

	// Collapse sidebar -> Toggle sidebar shifts to clear 78px traffic lights!
	tester.Click("Toggle sidebar")
	tester.Frame()
	if !collapsed.Peek() {
		t.Fatal("expected SidebarToggle click to collapse sidebar")
	}
	toggleAfter, ok := tester.Find("Toggle sidebar")
	if !ok || toggleAfter.X < 78 || toggleAfter.X > 120 {
		t.Fatalf("expected Toggle sidebar to clear 78px traffic lights after sidebar collapse, got %v", toggleAfter)
	}

	// Re-expand and resize below CompactWidth (760) -> sidebar auto-hides and TitleBar clears traffic lights.
	collapsed.Set(false)
	tester.Frame()
	tester.Resize(640, 540)
	toggleCompact, ok := tester.Find("Toggle sidebar")
	if !ok || toggleCompact.X < 78 {
		t.Fatalf("expected compact TitleBar to clear 78px traffic lights, got %v", toggleCompact)
	}
	// Clicking SidebarToggle in compact mode opens the navigation Drawer so sidebar items are reachable.
	tester.Click("Toggle sidebar")
	tester.Frame()
	if !tester.HasExactText("Overview") {
		t.Fatalf("expected compact Drawer to show sidebar Overview item, texts=%v", tester.Texts())
	}
}

func TestTitleBarVerticalCenteringZoomAndDynamicRTL(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	collapsed := ui.NewSignal(false)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.TitleBar(kit.TitleBarOptions{
				Title: "Centered",
				Label: "Main bar",
				Leading: func() {
					kit.SidebarToggle(collapsed, "Toggle sidebar", kit.Override{})
				},
				Trailing: func() {
					kit.Button("Find", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
					kit.Button("Copy page", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
					kit.ThemeSwitch(appearance, kit.Override{})
				},
			})
		})
	}, 760, 120, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	tester.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Right: 20, Bottom: 56, ControlsLeft: 16, ControlsRight: 14})
	banner, ok := tester.AccessByRole(ui.RoleBanner, "Main bar")
	if !ok || banner.Bounds.H < 56 {
		t.Fatalf("expected TitleBar to respect Bottom=56, got %+v", banner.Bounds)
	}
	// ControlsLeft=16 + Left=78 -> leading sits >= 94; ControlsRight=14 + Right=20 -> trailing clears >= 34.
	toggle, ok := tester.Find("Toggle sidebar")
	if !ok || toggle.X < 94 {
		t.Fatalf("expected Toggle sidebar to clear Left+ControlsLeft (94), got %v", toggle)
	}
	for _, name := range []string{"Toggle sidebar", "Find", "Copy page", "Dark mode"} {
		btn, found := tester.Find(name)
		if !found {
			t.Fatalf("missing button %q", name)
		}
		if diff := math.Abs(float64(btn.Center().Y - banner.Bounds.Center().Y)); diff > 1.0 {
			t.Fatalf("button %q vertically off-center: btn.Center.Y=%.2f banner.Center.Y=%.2f (diff=%.2f)",
				name, btn.Center().Y, banner.Bounds.Center().Y, diff)
		}
	}

	// At 2.0x zoom, MinHeight ensures 36 DIP button is never crushed below 36 DIP.
	tester.SetZoom(2.0)
	findBtn, _ := tester.Find("Find")
	if findBtn.H < 35.5 {
		t.Fatalf("expected Find button not crushed at 2x zoom, got H=%.2f", findBtn.H)
	}
	tester.SetZoom(1.0)

	// Dynamic RTL -> LTR switch must cleanly restore LTR padding.
	tester.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Right: 0, Bottom: 30, ControlsLeft: 16})
	tester.SetDirection(ui.RightToLeft)
	toggleRTL, _ := tester.Find("Toggle sidebar")
	tester.SetDirection(ui.LeftToRight)
	toggleLTR, _ := tester.Find("Toggle sidebar")
	if toggleRTL.X <= toggleLTR.X || toggleLTR.X < 78 {
		t.Fatalf("expected dynamic RTL->LTR switch to move leading back to left inset: rtl=%v ltr=%v", toggleRTL, toggleLTR)
	}
}

func TestKitProviderVibrancyTransparentRoot(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Text("Vibrant").Style(s.Padding(20))
		})
	}, 200, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.SetVibrancy(true)
	if !tester.HasExactText("Vibrant") {
		t.Fatal("missing text under Vibrancy")
	}
}

func TestScaffoldFullWidthAndInspectorCollapse(t *testing.T) {
	appearance := kit.NewAppearance(true, kit.Neutral)
	inspectorCollapsed := ui.NewSignal(false)
	selected := ui.NewSignal("tree-table")
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.Scaffold(kit.ScaffoldOptions{
				FullWidthTitleBar: true,
				TitleBar: kit.TitleBarOptions{
					Title: "Tree table",
					Leading: func() {
						ui.Text("Arc").Style(s.FontWeight(s.Bold))
					},
					Trailing: func() {
						kit.Button("Copy page", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
					},
				},
				Sidebar: func() {
					kit.Sidebar(selected, "Components", func(sidebar *kit.SidebarItems) {
						sidebar.Item("tree-table", "Tree table", kit.SidebarItemOptions{})
					}, s.Width(s.Fill), s.BorderWidth(0))
				},
				Content: func() {
					ui.Text("Table preview").Style(s.Padding(20))
				},
				Inspector: func() {
					ui.Text("On this page").Style(s.Padding(16))
				},
				InspectorCollapsed: inspectorCollapsed,
			})
		})
	}, 1040, 600, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	if !tester.HasExactText("On this page") || !tester.HasExactText("Table preview") {
		t.Fatal("missing FullWidthTitleBar Scaffold panes")
	}
	inspectorCollapsed.Set(true)
	tester.Frame()
	if tester.HasExactText("On this page") {
		t.Fatal("expected Inspector pane to hide when InspectorCollapsed is true")
	}
}

func TestTitleBarRTLInsets(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Box().Direction(ui.RightToLeft).Style(s.Width(s.Fill)).Children(func() {
				kit.TitleBar(kit.TitleBarOptions{
					Title: "RTL Bar",
					Span:  kit.SpanStart,
					Leading: func() {
						ui.Text("StartItem")
					},
				})
			})
		})
	}, 500, 100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.SetTitleBar(ui.TitleBar{Height: 38, Left: 20, Right: 80})
	item, ok := tester.Find("StartItem")
	if !ok || item.X+item.W > 500-80 {
		t.Fatalf("expected RTL SpanStart Leading item %v to clear right inset 80", item)
	}
}

func TestEmbeddedTitleBarAndScaffoldIgnoreHostTrafficLightInsets(t *testing.T) {
	appearance := kit.NewAppearance(true, kit.Neutral)
	collapsed := ui.NewSignal(false)
	embeddedDoubleClicks := 0
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
				kit.TitleBar(kit.TitleBarOptions{
					Title:         "Embedded Card",
					MinHeight:     48,
					Embedded:      true,
					OnDoubleClick: func() { embeddedDoubleClicks++ },
					Leading: func() {
						ui.Text("DotsAnchor")
					},
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(220)).Children(func() {
					kit.Scaffold(kit.ScaffoldOptions{
						Embedded:          true,
						FullWidthTitleBar: true,
						SidebarCollapsed:  collapsed,
						TitleBar: kit.TitleBarOptions{
							Title:     "Embedded Shell",
							MinHeight: 44,
							Leading: func() {
								kit.SidebarToggle(collapsed, "Embedded toggle", kit.Override{})
							},
						},
						Sidebar: func() {
							kit.Sidebar(ui.NewSignal("overview"), "Embedded sidebar", func(sidebar *kit.SidebarItems) {
								sidebar.Item("overview", "Overview", kit.SidebarItemOptions{})
							}, s.Width(s.Fill))
						},
						Content: func() {
							ui.Text("Body")
						},
					})
				})
			})
		})
	}, 720, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	// Inject realistic macOS host traffic lights (Left=78) and vibrancy: embedded cards must NOT indent by 78px.
	tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, ControlsLeft: 16})
	tester.SetVibrancy(true)
	tester.Frame()

	if dot, ok := tester.Find("DotsAnchor"); !ok || dot.X > 42 {
		t.Fatalf("expected Embedded TitleBar leading clear of 78px host inset (X<=42), got ok=%v rect=%v", ok, dot)
	}
	if tog, ok := tester.Find("Embedded toggle"); !ok || tog.X > 42 {
		t.Fatalf("expected Embedded Scaffold toggle clear of 78px host inset (X<=42), got ok=%v rect=%v", ok, tog)
	}

	// Embedded TitleBar must NOT register DragWindow or OnWindowDoubleClick on the host window.
	embBanner, okBanner := tester.AccessByRole(ui.RoleBanner, "Embedded Card")
	if !okBanner {
		t.Fatal("missing Embedded Card banner")
	}
	embPt := ui.Point{X: embBanner.Bounds.Center().X, Y: embBanner.Bounds.Y + 8}
	if tester.DragRegionAt(embPt) {
		t.Fatalf("expected Embedded TitleBar %v NOT to be a window drag region", embPt)
	}
	tester.Drag(embPt, ui.Point{X: embPt.X + 40, Y: embPt.Y})
	tester.PressButton(embPt, 0, 2)
	tester.ReleaseButton(embPt, 0)
	if tester.WindowDrags() != 0 || tester.TitleBarDoubleClicks() != 0 || embeddedDoubleClicks != 0 {
		t.Fatalf("Embedded TitleBar must not trigger host drags/double-clicks: drags=%d sysDC=%d cb=%d",
			tester.WindowDrags(), tester.TitleBarDoubleClicks(), embeddedDoubleClicks)
	}
}

func darkestPixelIn(img interface{ RGBAAt(x, y int) color.RGBA }, r ui.Rect) uint8 {
	minL := uint8(255)
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			lum := uint8((299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000)
			if lum < minL {
				minL = lum
			}
		}
	}
	return minL
}

func TestScaffoldAnimatedSidebarAndInspectorSpring(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		t.Run("reduceMotion="+func() string {
			if reduceMotion {
				return "true"
			}
			return "false"
		}(), func(t *testing.T) {
			appearance := kit.NewAppearance(false, kit.Neutral)
			sidebarW := ui.NewSignal[float32](240)
			sidebarCollapsed := ui.NewSignal(false)
			inspectorW := ui.NewSignal[float32](220)
			inspectorCollapsed := ui.NewSignal(false)
			selected := ui.NewSignal("overview")

			tester := ui.NewTesterWith(func() {
				kit.KitProvider(appearance, func() {
					kit.Scaffold(kit.ScaffoldOptions{
						SidebarWidth:       sidebarW,
						SidebarCollapsed:   sidebarCollapsed,
						InspectorWidth:     inspectorW,
						InspectorCollapsed: inspectorCollapsed,
						StartBar: kit.TitleBarOptions{
							Leading: func() { ui.Text("AppBrand") },
						},
						TitleBar: kit.TitleBarOptions{
							Title: "Workspace",
							Leading: func() {
								kit.SidebarToggle(sidebarCollapsed, "Toggle sidebar", kit.Override{})
							},
						},
						Sidebar: func() {
							kit.Sidebar(selected, "Main nav", func(sidebar *kit.SidebarItems) {
								sidebar.Item("overview", "Overview", kit.SidebarItemOptions{
									Icon:  lucide.LayoutGrid(),
									Badge: "12",
								})
							}, s.Width(s.Fill), s.BorderWidth(0))
						},
						Content: func() {
							ui.Box().BaseStyle(s.Width(s.Fill), s.Padding(16)).Children(func() {
								ui.Text("Primary Canvas")
							})
						},
						Inspector: func() {
							ui.Box().BaseStyle(s.Width(s.Fill), s.Padding(16)).Children(func() {
								ui.Text("Inspector Panel Details")
							})
						},
					})
				})
			}, 1040, 600, ui.TesterOptions{ReduceMotion: reduceMotion})
			checkRetained(t, tester)
			tester.SetTitleBar(ui.TitleBar{Height: 38, Left: 78, Bottom: 30, ControlsLeft: 16})
			tester.Frame()

			if !reduceMotion {
				// Drag sidebar divider from 240 to 268 and verify custom width is retained across collapse/expand.
				tester.Drag(ui.Point{X: 240, Y: 280}, ui.Point{X: 268, Y: 280})
				tester.Frame()
				if math.Abs(float64(sidebarW.Peek()-268)) > 1 {
					t.Fatalf("expected dragged sidebarW=268, got %v", sidebarW.Peek())
				}
			}

			toggleOpen, ok := tester.Find("Toggle sidebar")
			itemOpen, okItem := tester.Find("Overview")
			badgeOpen, okBadge := tester.Find("12")
			inspOpen, okInsp := tester.Find("Inspector Panel Details")
			if !ok || !okItem || !okBadge || !okInsp {
				t.Fatalf("missing initial scaffold elements: toggle=%v item=%v badge=%v insp=%v", ok, okItem, okBadge, okInsp)
			}
			itemHeightOpen := itemOpen.H

			// Focus the sidebar tree inside sidebar, then collapse both panes.
			if err := tester.Focus("Main nav"); err != nil {
				t.Fatal(err)
			}
			sidebarCollapsed.Set(true)
			inspectorCollapsed.Set(true)

			if reduceMotion {
				tester.Frame()
				if tester.HasExactText("Overview") || tester.HasExactText("Inspector Panel Details") {
					t.Fatalf("ReduceMotion=true did not hide collapsed panes immediately: %v", tester.Texts())
				}
				toggleAfter, _ := tester.Find("Toggle sidebar")
				if toggleAfter.X < 78 {
					t.Fatalf("ReduceMotion=true TitleBar LeadingInset did not clear 78px traffic lights: %v", toggleAfter)
				}
				tester.Advance(100 * time.Millisecond)
				toggleLater, _ := tester.Find("Toggle sidebar")
				if toggleLater != toggleAfter {
					t.Fatalf("ReduceMotion=true continued spatial transition after first frame: %v -> %v", toggleAfter, toggleLater)
				}
				return
			}

			// Normal motion: advance to mid-animation frame (120ms).
			tester.Advance(120 * time.Millisecond)
			toggleMid, okMid := tester.Find("Toggle sidebar")
			itemMid, okItemMid := tester.Find("Overview")
			badgeMid, okBadgeMid := tester.Find("12")
			inspMid, okInspMid := tester.Find("Inspector Panel Details")
			if !okMid || !okItemMid || !okBadgeMid || !okInspMid {
				t.Fatalf("expected panes visible mid-animation: toggle=%v item=%v badge=%v insp=%v",
					okMid, okItemMid, okBadgeMid, okInspMid)
			}
			// Outer clip shrank (toggle shifted left), while inner sidebar slid flush with divider & kept single-line height.
			if toggleMid.X >= toggleOpen.X || toggleMid.X <= 94 {
				t.Fatalf("expected TitleBar toggle mid-transition between 94 and %.1f, got %.1f", toggleOpen.X, toggleMid.X)
			}
			if math.Abs(float64(itemMid.H-itemHeightOpen)) > 0.5 {
				t.Fatalf("inner sidebar wrapped during collapse: itemH %.1f->%.1f", itemHeightOpen, itemMid.H)
			}
			// Because innerBox anchors InsetEnd(0), trailing badge shifts identically to the divider (never clipped at right).
			toggleDelta := toggleOpen.X - toggleMid.X
			badgeDelta := badgeOpen.X - badgeMid.X
			if math.Abs(float64(toggleDelta-badgeDelta)) > 1.5 {
				t.Fatalf("expected sidebar badge to slide flush with divider: toggleDelta=%.1f badgeDelta=%.1f",
					toggleDelta, badgeDelta)
			}
			if inspMid.X <= inspOpen.X {
				t.Fatalf("expected right inspector to slide outward during collapse: %.1f->%.1f", inspOpen.X, inspMid.X)
			}
			if tester.Focused("Main nav") {
				t.Fatal("focus remained trapped inside collapsing sidebar")
			}

			// Settle completely closed.
			tester.Advance(800 * time.Millisecond)
			if tester.HasExactText("Overview") || tester.HasExactText("Inspector Panel Details") {
				t.Fatalf("expected collapsed panes hidden after settle, texts=%v", tester.Texts())
			}
			toggleClosed, _ := tester.Find("Toggle sidebar")
			if toggleClosed.X < 78 || toggleClosed.X > 120 {
				t.Fatalf("expected TitleBar toggle to clear 78px traffic lights when closed, got %v", toggleClosed)
			}

			// Re-expand and confirm user-dragged 268px width is preserved.
			sidebarCollapsed.Set(false)
			inspectorCollapsed.Set(false)
			tester.Advance(800 * time.Millisecond)
			toggleRestored, _ := tester.Find("Toggle sidebar")
			if math.Abs(float64(toggleRestored.X-toggleOpen.X)) > 1 {
				t.Fatalf("expected restored sidebar width to match dragged width (toggle.X %.1f -> %.1f)",
					toggleOpen.X, toggleRestored.X)
			}
			if !tester.HasExactText("Inspector Panel Details") {
				t.Fatal("expected Inspector to re-appear on expand")
			}
		})
	}
}
