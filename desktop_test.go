package mygoui_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSplitPaneResizesWithoutRemount(test *testing.T) {
	width := ui.NewSignal[float32](144)
	tester := ui.NewTesterWith(func() {
		kit.SplitPane(width, kit.SplitOptions{}, func() { ui.Text("Left") }, func() {
			kit.ZStack(func() {
				ui.Box().Label("canvas").Style(style.Size(100))
				ui.Box().Label("marker").Style(style.Size(12))
			}, style.Height(style.Fill), style.Width(style.Fill))
		}).Limits(ui.SplitLimits{FirstMax: 200})
	}, 500, 300, ui.TesterOptions{})
	checkRetained(test, tester)
	before := tester.Stats().Made
	tester.Drag(ui.Point{X: 144.5, Y: 100}, ui.Point{X: 240.5, Y: 100})
	if width.Peek() != 200 {
		test.Fatalf("divider ignored limit: %v", width.Peek())
	}
	tester.Key(0, ui.KeyLeft)
	canvas, found := tester.Find("canvas")
	marker, shown := tester.Find("marker")
	if !found || !shown || canvas.Center() != marker.Center() || canvas.Center().X <= 300 || width.Peek() >= 200 || tester.Stats().Made != before {
		test.Fatalf("resize lost stacked layout or remounted panes: %v, %v", canvas, marker)
	}
}

func TestSplitPaneVerticalPercent(test *testing.T) {
	share := ui.NewSignal[float32](25)
	tester := ui.NewTesterWith(func() {
		kit.SplitPane(share, kit.SplitOptions{Vertical: true, Percent: true}, func() {
			ui.Box().Label("Preview").Style(style.Height(style.Fill))
		}, func() { ui.Text("Details") })
	}, 600, 400, ui.TesterOptions{})
	checkRetained(test, tester)
	preview, found := tester.Find("Preview")
	if !found || preview.H < 99 || preview.H > 101 {
		test.Fatalf("top pane did not take a quarter of the height: %v", preview)
	}
}

func TestSidebarSectionSelection(test *testing.T) {
	open := ui.NewSignal(true)
	selected := ui.NewSignal("sent")
	added := 0
	theme := kit.Palette(false, kit.Blue).Theme()
	rest := style.Hex("#fadedd")
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			kit.Sidebar(selected, "Mail", func() {
				kit.SidebarSection("Folders", open, &ui.SidebarAction{
					Label: "Add folder", Icon: lucide.Plus(), OnClick: func() { added++ },
				}, func() {
					kit.SidebarItem("inbox", "Inbox", kit.SidebarItemOptions{
						Style: []style.Attr{style.Background(rest)}, Trailing: func() { ui.Badge("3") },
					})
				})
				kit.SidebarItem("sent", "Sent", kit.SidebarItemOptions{})
			}, style.Width(200))
		})
	}, 320, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.Click("Add folder")
	if added != 1 || !open.Peek() {
		test.Fatal("section action collapsed the section or failed to run")
	}
	item, found := tester.AccessByRole(ui.RoleTreeItem, "Inbox 3")
	if !found {
		test.Fatal("missing item or trailing badge")
	}
	point := item.Bounds.Center()
	checkColor(test, tester, int(point.X), int(point.Y), rest)
	tester.MoveTo(point)
	tester.Advance(time.Second)
	checkColor(test, tester, int(point.X), int(point.Y), theme.SurfaceHover)
	tester.ClickAt(point)
	tester.Advance(time.Second)
	checkColor(test, tester, int(point.X), int(point.Y), kit.Palette(false, kit.Blue).SurfaceMuted)
	tester.Key(0, ui.KeyDown)
	if selected.Peek() != "sent" {
		test.Fatal("keyboard navigation did not cross the section boundary")
	}
	tester.Click("Folders")
	tester.Advance(time.Second)
	if open.Peek() || tester.HasExactText("Inbox") {
		test.Fatal("collapsed section still shows its children")
	}
}

func TestDesktopBars(test *testing.T) {
	status := ui.NewSignal("Ready")
	tester := ui.NewTesterWith(func() {
		kit.Toolbar("Actions", func() {
			ui.Button("New")
			ui.Button("Save").OnClick(func() { status.Set("Saved") })
		})
		kit.StatusBar("Document", func() { ui.Text(status) }, style.Height(32))
	}, 420, 200, ui.TesterOptions{})
	checkRetained(test, tester)
	if err := tester.Focus("New"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyEnter)
	bar, found := tester.AccessByRole(ui.RoleStatus, "Document")
	if !found || bar.Bounds.H != 32 || !tester.HasExactText("Saved") {
		test.Fatalf("toolbar action did not update status bar: %v", bar)
	}
}

func TestDesktopChineseBarsNarrowAndLargeTextScale(test *testing.T) {
	appearance := kit.NewAppearance(false, kit.Blue)
	var opened, tookOver int
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Padding(0, 8)).Children(func() {
				ui.Text("协作工作区控制台").Style(style.NoWrap(true), style.NoShrink(true))
				ui.Spacer()
				kit.Toolbar("顶栏操作", func() {
					kit.Button("新建会话", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() { opened++ })
					kit.Button("模型路由配置", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
					kit.Button("导出运行日志", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
					kit.Button("云端节点状态", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
					kit.Button("接管当前会话", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() { tookOver++ })
				})
			})
			ui.Spacer()
			kit.StatusBar("连接状态", func() {
				ui.Text("已连接主控节点")
				ui.Text("延迟 18ms")
				ui.Text("当前并发任务：3 个进行中")
				ui.Text("同步队列：全部已持久化")
				ui.Text("工作区版本：v0.4.2")
			})
		})
	}, 640, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	tester.SetPreferences(ui.Preferences{TextScale: 1.5})

	heading, hasHeading := tester.Find("协作工作区控制台")
	toolbar, hasToolbar := tester.AccessByRole(ui.RoleToolbar, "顶栏操作")
	status, hasStatus := tester.AccessByRole(ui.RoleStatus, "连接状态")
	if !hasHeading || !hasToolbar || !hasStatus {
		test.Fatalf("missing bars: heading=%v toolbar=%v status=%v", hasHeading, hasToolbar, hasStatus)
	}
	if heading.H > 36 {
		test.Fatalf("Chinese heading beside toolbar was squeezed into multiple lines: %v", heading)
	}
	if toolbar.Bounds.X+toolbar.Bounds.W > 640.5 {
		test.Fatalf("toolbar overflowed 640 DIP viewport at 1.5x scale: %v", toolbar.Bounds)
	}
	if status.Bounds.X+status.Bounds.W > 640.5 {
		test.Fatalf("status bar overflowed 640 DIP viewport at 1.5x scale: %v", status.Bounds)
	}
	for _, label := range []string{"已连接主控节点", "同步队列：全部已持久化", "工作区版本：v0.4.2"} {
		item, ok := tester.Find(label)
		if !ok || item.X+item.W > 640.5 {
			test.Fatalf("status item %q overflowed viewport: %v", label, item)
		}
	}
	if err := tester.Click("More"); err != nil {
		test.Fatalf("expected toolbar overflow button in narrow 1.5x row: %v", err)
	}
	if err := tester.ChooseMenuItem("接管当前会话"); err != nil {
		test.Fatalf("expected overflowed Chinese action in More menu: %v", err)
	}
	if err := tester.Click("新建会话"); err != nil {
		test.Fatal(err)
	}
	if opened != 1 || tookOver != 1 {
		test.Fatalf("expected toolbar clicks (opened=%d, tookOver=%d)", opened, tookOver)
	}

	// Standalone top-level Toolbar in a narrow Column at 1.5x scale keeps controls inside bounds.
	topTester := ui.NewTesterWith(func() {
		kit.KitProvider(kit.NewAppearance(false, kit.Blue), func() {
			kit.Toolbar("主顶栏", func() {
				ui.Text("协作空间")
				ui.Spacer()
				kit.Button("新建任务", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
				kit.Button("切换节点", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
				kit.Button("导出运行日志", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
				kit.Button("接管当前会话", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
			})
		})
	}, 640, 200, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, topTester)
	topTester.SetPreferences(ui.Preferences{TextScale: 1.5})
	topBar, ok := topTester.AccessByRole(ui.RoleToolbar, "主顶栏")
	title, hasTitle := topTester.Find("协作空间")
	if !ok || !hasTitle || topBar.Bounds.X+topBar.Bounds.W > 640.5 || title.H > 36 {
		test.Fatalf("standalone narrow Chinese toolbar layout failed: bar=%v title=%v", topBar, title)
	}
}

func TestBackDrag(test *testing.T) {
	router := ui.NewRouter("/home")
	tester := ui.NewTesterWith(func() {
		edge := ui.Box().Style(style.Width(style.Fill), style.Height(40))
		kit.BackDrag(edge, router, 300)
		router.View(func(route *ui.Route) { ui.Text(route.Path()) })
	}, 400, 300, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	start, end := ui.Point{X: 10, Y: 20}, ui.Point{X: 210, Y: 20}
	tester.Drag(start, end)
	router.Push("/detail")
	tester.Frame()
	tester.Drag(start, ui.Point{X: 100, Y: 20})
	tester.Press(start, 0)
	tester.MoveTo(end)
	tester.CancelPress()
	if router.Path() != "/detail" {
		test.Fatal("short or cancelled drag changed history")
	}
	tester.Drag(start, end)
	if router.Path() != "/home" || !router.CanGoForward() {
		test.Fatal("completed drag did not go back one entry")
	}
	router.Forward()
	tester.Frame()
	tester.Press(start, 0)
	router.Push("/other")
	tester.Frame()
	tester.Release(end)
	if router.Path() != "/other" {
		test.Fatal("stale drag changed the new route")
	}
}

func TestBackDragPreview(test *testing.T) {
	router := ui.NewRouter("/first")
	tester := ui.NewTesterWith(func() {
		kit.BackDrag(ui.Box().Style(style.Height(40)), router, 400)
		router.View(func(route *ui.Route) { ui.Text(route.Path()) })
	}, 400, 300, ui.TesterOptions{})
	checkRetained(test, tester)
	router.Push("/second")
	tester.Advance(time.Second)
	tester.Press(ui.Point{X: 10, Y: 20}, 0)
	tester.MoveTo(ui.Point{X: 110, Y: 20})
	page, found := tester.Find("/second")
	if !found || page.X != 100 || !tester.HasExactText("/first") {
		test.Fatalf("drag did not preview the previous page: %v", page)
	}
	tester.CancelPress()
	tester.Advance(time.Second)
	if router.Path() != "/second" || tester.HasExactText("/first") {
		test.Fatal("cancel left the preview open")
	}
}

func TestBindShortcutLifetime(test *testing.T) {
	visible := ui.NewSignal(true)
	key := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyS})
	count := 0
	tester := ui.NewTesterWith(func() {
		ui.Show(visible, func() {
			kit.BindShortcut(key, func() { count++ })
		})
	}, 240, 100, ui.TesterOptions{})
	checkRetained(test, tester)
	tester.Key(ui.Cmd, ui.KeyS)
	key.Set(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyJ})
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyS)
	if count != 1 {
		test.Fatal("old binding survived reassignment")
	}
	tester.Key(ui.Cmd, ui.KeyJ)
	key.Set(ui.KeyShortcut{})
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyJ)
	if count != 2 {
		test.Fatal("clearing shortcut left it registered")
	}
	key.Set(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyJ})
	tester.Frame()
	visible.Set(false)
	tester.Frame()
	tester.Key(ui.Cmd, ui.KeyJ)
	if count != 2 {
		test.Fatalf("shortcut missing or not disposed: %d", count)
	}
}

func TestToolbarPreservesSecondaryButtonBorders(test *testing.T) {
	appearance := kit.NewAppearance(false, kit.Violet)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.Toolbar("Top actions", func() {
				kit.Button("Find", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
			})
		})
	}, 360, 120, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	btn, ok := tester.Find("Find")
	if !ok {
		test.Fatal("missing Find button in Toolbar")
	}
	lightTokens := kit.Palette(false, kit.Violet)
	// Top border pixel of Secondary button must draw Border (not stripped to transparent Background).
	checkColor(test, tester, int(btn.Center().X), int(btn.Y), lightTokens.Border)
}

func TestSidebarZeroPurpleAndCountSections(test *testing.T) {
	appearance := kit.NewAppearance(false, kit.Violet)
	selected := ui.NewSignal("tree-table")
	openTables := ui.NewSignal(true)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.SidebarWith(selected, "Components", kit.SidebarOptions{
				Header: func() { ui.Text("Filter").Style(style.Padding(10)) },
				Footer: func() { ui.Text("4 new").Style(style.Padding(10)) },
			}, func() {
				kit.SidebarSectionWith("Tables", kit.SidebarSectionOptions{
					Open:  openTables,
					Count: "7",
				}, func() {
					kit.SidebarItem("tree-table", "Tree table", kit.SidebarItemOptions{Icon: lucide.TableProperties()})
					kit.SidebarItem("code-block", "Code block", kit.SidebarItemOptions{Icon: lucide.FileCode2(), Badge: "New"})
				})
			})
		})
	}, 260, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	if !tester.HasExactText("7") || !tester.HasExactText("Filter") || !tester.HasExactText("4 new") {
		t := tester.Texts()
		test.Fatalf("missing Sidebar header/footer/count texts: %v", t)
	}
	// Ensure zero Violet purple pixels appear anywhere in the sidebar (even under kit.Violet!).
	img := tester.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if int(c.B)-int(c.G) > 25 {
				test.Fatalf("found unexpected purple pixel %v at (%d,%d) inside Sidebar", c, x, y)
			}
		}
	}
}

func TestSplitPaneHoverGripAndCollapsed(test *testing.T) {
	width := ui.NewSignal[float32](160)
	collapsed := ui.NewSignal(false)
	appearance := kit.NewAppearance(false, kit.Violet)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.SplitPane(width, kit.SplitOptions{Collapsed: collapsed.Get}, func() {
				ui.Box().Label("LeftPane").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(sBG()))
			}, func() {
				ui.Box().Label("RightPane").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(sBG()))
			})
		})
	}, 500, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	tokens := kit.Palette(false, kit.Violet)
	// Hovering divider reveals centered 4x32px BorderStrong pill grip (never purple Accent).
	tester.MoveTo(ui.Point{X: 160, Y: 120})
	tester.Frame()
	checkColor(test, tester, 160, 120, tokens.BorderStrong)

	// Collapsing first pane hides LeftPane cleanly while RightPane fills viewport.
	collapsed.Set(true)
	tester.Frame()
	if _, found := tester.Find("LeftPane"); found {
		test.Fatal("expected LeftPane to hide when Collapsed is true")
	}
	right, ok := tester.Find("RightPane")
	if !ok || right.W < 499 {
		t := right
		test.Fatalf("expected RightPane to fill viewport when LeftPane collapsed, got %v", t)
	}
}

func sBG() style.Color { return style.Hex("#ffffff") }

func BenchmarkSidebarSelection(bench *testing.B) {
	selected := ui.NewSignal("inbox")
	tester := ui.NewTesterWith(func() {
		kit.Sidebar(selected, "Mail", func() {
			kit.SidebarItem("inbox", "Inbox", kit.SidebarItemOptions{})
			kit.SidebarItem("sent", "Sent", kit.SidebarItemOptions{})
		})
	}, 300, 400, ui.TesterOptions{ReduceMotion: true})
	bench.Cleanup(tester.Close)
	bench.ReportAllocs()
	for bench.Loop() {
		if selected.Peek() == "sent" {
			selected.Set("inbox")
		} else {
			selected.Set("sent")
		}
		tester.Frame()
	}
}
