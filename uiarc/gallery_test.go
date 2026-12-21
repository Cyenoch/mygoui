package uiarc_test

import (
	"math"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery"
	"github.com/egoist/mygo/ui"
)

func clickInScrollArea(t *testing.T, tester *ui.Tester, pt ui.Point, minY, maxY float32, label string) {
	t.Helper()
	if r, ok := tester.Find(label); ok {
		if r.Y < minY {
			for range 6 {
				tester.Scroll(pt, 0, -240)
				tester.Frame()
				if r2, ok2 := tester.Find(label); ok2 && r2.Y >= minY {
					break
				}
			}
		} else if r.Y+r.H > maxY {
			for range 6 {
				tester.Scroll(pt, 0, 240)
				tester.Frame()
				if r2, ok2 := tester.Find(label); ok2 && r2.Y+r2.H <= maxY {
					break
				}
			}
		}
	}
	if err := tester.Click(label); err == nil {
		return
	}
	for _, dy := range []float32{240, 240, 240, 240, -480, -480, -480, -480} {
		tester.Scroll(pt, 0, dy)
		tester.Frame()
		if err := tester.Click(label); err == nil {
			return
		}
	}
	if err := tester.Click(label); err != nil {
		t.Fatal(err)
	}
}

func clickInStage(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	clickInScrollArea(t, tester, ui.Point{X: 720, Y: 450}, 56, 840, label)
}

func clickInSidebar(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	clickInScrollArea(t, tester, ui.Point{X: 120, Y: 450}, 110, 825, label)
}

func scrollStageTableIntoView(t *testing.T, tt *ui.Tester, label string, minH float32) (ui.AccessInfo, bool) {
	t.Helper()
	for range 8 {
		if tbl, ok := tt.AccessByRole(ui.RoleTable, label); ok && tbl.Bounds.H >= minH {
			return tbl, true
		}
		tt.Scroll(ui.Point{X: 720, Y: 450}, 0, 240)
		tt.Frame()
	}
	return tt.AccessByRole(ui.RoleTable, label)
}

func TestGalleryUIArcNeutralTreeTableAndThreeColumns(t *testing.T) {
	tester := ui.NewTesterWith(func() { gallery.ViewWith(gallery.Options{Section: "Components"}) }, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 76, ControlsLeft: 16})
	tester.Frame()

	// UIArc landing page must be Tree table with Neutral palette and 3-column stage.
	if stage, ok := tester.Find("Documentation stage"); !ok || stage.Y != 53 {
		t.Fatalf("expected desktop documentation stage at y=53, got %v", stage)
	}
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Tree table"); !ok {
		t.Fatalf("expected default Tree table heading, got texts: %v", tester.Texts())
	}
	for _, required := range []string{"On this page", "Back to top", "Platform", "API gateway", "api-prod", "Appearance", "Search"} {
		if !tester.HasText(required) {
			t.Fatalf("expected %q on initial Gallery screen", required)
		}
	}

	// TitleBar right controls must stay vertically aligned and clear of macOS traffic lights on the left.
	toggleBounds, hasToggle := tester.Find("Toggle sidebar")
	if !hasToggle || toggleBounds.X < 76 {
		t.Fatalf("sidebar toggle failed to clear macOS traffic light inset (76): %v", toggleBounds)
	}
	searchBounds, hasSearch := tester.Find("Search")
	appBounds, hasApp := tester.Find("Appearance")
	themeBounds, hasTheme := tester.Find("Dark mode")
	if !hasSearch || !hasApp || !hasTheme {
		t.Fatalf("missing titlebar trailing controls: search=%v app=%v theme=%v", hasSearch, hasApp, hasTheme)
	}
	if searchBounds.Center().Y != appBounds.Center().Y || appBounds.Center().Y != themeBounds.Center().Y {
		t.Fatalf("titlebar trailing controls vertically misaligned: search=%v app=%v theme=%v",
			searchBounds.Center().Y, appBounds.Center().Y, themeBounds.Center().Y)
	}

	if !tester.HasText("Preview") || !tester.HasText("Code") {
		t.Fatal("missing Preview | Code tabs")
	}
	if !tester.HasExactText("Select rows to total their spend") {
		t.Fatalf("missing TreeTable initial spend footer")
	}

	// Verify redundant "$ go get ..." CLI bar and "New" badge noise are absent.
	if tester.HasText("go get github.com/Cyenoch/mygoui") {
		t.Fatal("unexpected redundant per-page go get install bar")
	}
	if _, found := tester.Find("Filter New"); found {
		t.Fatal("unexpected sidebar Filter New pill")
	}

	// Verify sidebar child item text left-aligns with section heading text (<= 1px tolerance).
	secRect, okSec := tester.Find("Controls")
	itemRect, okItem := tester.Find("Button")
	if !okSec || !okItem {
		t.Fatalf("missing Controls (%v) or Button (%v) in sidebar", okSec, okItem)
	}
	titleTextX := secRect.X + 8 + 13 + 6
	if math.Abs(float64(titleTextX-itemRect.X)) > 1.0 || itemRect.X <= secRect.X+20 {
		t.Fatalf("sidebar item text misaligned with section heading: titleX=%.1f itemX=%.1f (sec=%v item=%v)",
			titleTextX, itemRect.X, secRect, itemRect)
	}
}

func TestGalleryInspectorHidesAbsentSectionsAndScrollsToTarget(t *testing.T) {
	// Alert defines neither Variants nor Examples nor Keyboard interactions, so those TOC links must be hidden.
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "Alert"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if _, found := tester.AccessByRole(ui.RoleLink, "Variants & States"); found {
		t.Fatal("On this page exposed dead link for absent Variants & States section")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "Examples"); found {
		t.Fatal("On this page exposed dead link for absent Examples section")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "Keyboard interactions"); found {
		t.Fatal("On this page exposed dead link for absent Keyboard interactions section")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "API reference"); !found {
		t.Fatal("On this page missing API reference link")
	}

	// Switch to TreeTable via CommandPalette and verify clicking API reference actually scrolls the section into view.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("Tree table")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	beforeBounds, ok := tester.AccessByRole(ui.RoleHeading, "API reference")
	if !ok {
		t.Fatal("missing API reference heading on TreeTable")
	}
	if err := tester.Click("API reference"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	afterBounds, _ := tester.AccessByRole(ui.RoleHeading, "API reference")
	if afterBounds.Bounds.Y >= beforeBounds.Bounds.Y || afterBounds.Bounds.Y < 52 || afterBounds.Bounds.Y > 900 {
		t.Fatalf("On this page link did not scroll API reference into view: before=%v after=%v", beforeBounds.Bounds, afterBounds.Bounds)
	}
	if err := tester.Click("Back to top"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	resetBounds, _ := tester.AccessByRole(ui.RoleHeading, "API reference")
	if resetBounds.Bounds.Y <= afterBounds.Bounds.Y {
		t.Fatalf("Back to top did not scroll stage back up: after=%v reset=%v", afterBounds.Bounds, resetBounds.Bounds)
	}
}

func TestGallerySidebarFilterAutoExpandsAndRestoresFoldState(t *testing.T) {
	tester := ui.NewTesterWith(func() { gallery.ViewWith(gallery.Options{Section: "Components"}) }, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Overlays & Menus starts collapsed, so Dialog is hidden initially.
	if _, found := tester.Find("Dialog"); found {
		t.Fatal("expected Dialog to be hidden inside collapsed Overlays & Menus initially")
	}

	// Typing "Dialog" in Filter components auto-expands Overlays & Menus so it can be clicked.
	if err := tester.Click("Filter components"); err != nil {
		t.Fatal(err)
	}
	tester.Type("Dialog")
	tester.Frame()
	if _, found := tester.Find("Dialog"); !found {
		t.Fatal("expected auto-expanded Dialog item to be visible when filtering")
	}
	clickInSidebar(t, tester, "Dialog")
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Dialog"); !ok {
		t.Fatal("clicking filtered Dialog item did not navigate to Dialog page")
	}

	// Clearing search restores pre-filter collapsed state for Overlays? Wait: Dialog was clicked,
	// so Overlays & Menus stays open for the active page; check a collapsed sibling like Dates & Color.
	if err := tester.Click("Clear"); err != nil {
		// Clear button inside SearchInput: select and clear via Cmd+A + Backspace if needed.
		_ = tester.Click("Filter components")
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
	}
	tester.Frame()
	if _, found := tester.Find("Range calendar"); found {
		t.Fatal("expected Dates & Color to remain collapsed after clearing filter")
	}
}

func TestGalleryBreadcrumbNavigationAndMotion(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "NumberInput"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: false})
	checkRetained(t, tester)
	tester.Advance(400 * time.Millisecond)

	if _, ok := tester.AccessByRole(ui.RoleHeading, "Number input"); !ok {
		t.Fatalf("expected Number input heading initially, got %v", tester.Texts())
	}
	// Clicking category breadcrumb "Inputs & Form" expands/selects that category's first page.
	catLink, ok := tester.AccessByRole(ui.RoleLink, "Inputs & Form")
	if !ok {
		t.Fatal("missing Inputs & Form breadcrumb link")
	}
	tester.ClickAt(catLink.Bounds.Center())
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Text input"); !ok {
		t.Fatalf("expected clicking Inputs & Form breadcrumb to navigate to category first page Text input, got %v", tester.Texts())
	}

	// Clicking root breadcrumb "UIArc" returns to UIArc home (Tree table).
	compLink, ok := tester.AccessByRole(ui.RoleLink, "UIArc")
	if !ok {
		t.Fatal("missing UIArc breadcrumb link")
	}
	tester.ClickAt(compLink.Bounds.Center())
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Tree table"); !ok {
		t.Fatalf("expected clicking UIArc breadcrumb to return to Tree table, got %v", tester.Texts())
	}
}

func TestGalleryPreviewCodeViewportAndReset(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "TreeTable"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Select all rows on TreeTable, then click stage Reset and verify interactive state resets.
	if err := tester.Click("Select all rows"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tester.HasExactText("Select rows to total their spend") {
		t.Fatal("expected selecting all rows to update spend summary")
	}
	if err := tester.Click("Reset"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasExactText("Select rows to total their spend") {
		t.Fatalf("stage Reset did not reset interactive TreeTable state: %v", tester.Texts())
	}

	// Navigate to Select via sidebar search filter, switch to Code tab (TabsUnderline), copy code, and test SegmentedControl viewports.
	if err := tester.Click("Filter components"); err != nil {
		t.Fatal(err)
	}
	tester.Type("Select")
	tester.Frame()
	clickInSidebar(t, tester, "Select")
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Select"); !ok {
		t.Fatal("failed to open Select page")
	}
	if err := tester.Click("Code"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(50 * time.Millisecond)
	if !strings.Contains(tester.Clipboard(), "kit.Select") {
		t.Fatalf("expected kit.Select in clipboard, got %q", tester.Clipboard())
	}
	if err := tester.Click("Preview"); err != nil {
		t.Fatal(err)
	}
	for _, vp := range []string{"Phone viewport", "Desktop viewport"} {
		if err := tester.Click(vp); err != nil {
			t.Fatalf("viewport segment %s failed: %v", vp, err)
		}
		tester.Frame()
	}
	if err := tester.Click("Fullscreen preview"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.Find("Fullscreen preview canvas"); !ok {
		t.Fatal("expected Fullscreen preview dialog to open")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Advance(600 * time.Millisecond)
	if _, ok := tester.Find("Fullscreen preview canvas"); ok {
		t.Fatalf("expected Escape to close Fullscreen preview dialog, texts=%v", tester.Texts())
	}
}

func TestGalleryEmbeddedTitleBarAndScaffoldIgnoreHostTrafficLights(t *testing.T) {
	for _, pageID := range []string{"TitleBar", "Scaffold"} {
		tester := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Page: pageID})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, ControlsLeft: 16})
		tester.Frame()

		if pageID == "Scaffold" {
			tog, okTog := tester.Find("Toggle embedded sidebar")
			sbRect, okSB := tester.Find("Embedded sidebar")
			if !okTog || !okSB {
				t.Fatalf("missing embedded Scaffold toggle (%v) or sidebar (%v)", okTog, okSB)
			}
			// Must sit near preview card left edge (~16px), NOT shifted right by 78px host macOS traffic lights.
			if tog.X-sbRect.X > 42 {
				t.Fatalf("embedded Scaffold toggle shifted right by host 78px traffic lights: tog=%v sb=%v", tog, sbRect)
			}
		} else {
			bar, okBar := tester.Find("Workspace · Preview")
			if !okBar || bar.H > 60 {
				t.Fatalf("embedded TitleBar bar unexpected bounds: ok=%v bar=%v", okBar, bar)
			}
		}
	}
}

func TestGalleryAppearancePopoverPaletteBlockJumpAndZoom(t *testing.T) {
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{})
	checkRetained(t, tester)

	// Open Appearance Popover, verify Neutral default, change Accent to Rose, toggle Compact & Reduce motion.
	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	if !tester.HasExactText("Neutral") {
		t.Fatal("expected default Accent readout Neutral inside Appearance popover")
	}
	for _, label := range []string{"Rose", "Compact", "Reduce motion"} {
		if err := tester.Click(label); err != nil {
			t.Fatalf("Appearance control %s failed: %v", label, err)
		}
		tester.Advance(time.Second)
	}
	if !tester.HasExactText("Rose") || !tester.Checked("Reduce motion") {
		t.Fatal("Appearance popover did not apply Rose accent and Reduce motion")
	}
	if err := tester.Click("Dark mode"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(time.Second)
	if !tester.Checked("Dark mode") {
		t.Fatal("ThemeSwitch did not toggle dark mode")
	}

	// CommandPalette via Cmd+K jumps to a specific Block (KPI drilldown) and renders its detail stage.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("KPI drilldown")
	tester.Key(0, ui.KeyEnter)
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.AccessByRole(ui.RoleHeading, "KPI drilldown"); !ok {
		t.Fatalf("CommandPalette block jump did not open KPI drilldown stage, texts=%v", tester.Texts())
	}

	// CommandPalette via Cmd+K jumps to DataTable and renders 10,000 virtualized rows.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("datatable")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !tester.HasExactText("Record 00001") || tester.HasExactText("Record 10000") {
		t.Fatalf("palette did not navigate to virtual DataTable: %v", tester.Texts())
	}
	clickInStage(t, tester, "Last row")
	if !tester.HasExactText("Record 10000") {
		t.Fatal("DataTable failed to jump to Record 10000")
	}

	// Zoom shortcuts Cmd+= / Cmd+- / Cmd+0.
	tester.Key(ui.Cmd, ui.KeyEqual)
	tester.Frame()
	if !tester.HasText("110%") {
		t.Fatalf("expected 110%% zoom badge after Cmd+=, texts=%v", tester.Texts())
	}
	tester.Key(ui.Cmd, ui.Key0)
	tester.Frame()
	if tester.HasText("110%") {
		t.Fatal("expected zoom reset to 100% on Cmd+0")
	}
}

func TestGalleryBlocksTreeViewAndIconsBrowser(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "TreeView"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// TreeView demo must not drop internal/gallery children due to duplicate key.
	for _, want := range []string{"chrome.go", "stage.go"} {
		if !tester.HasExactText(want) {
			t.Fatalf("TreeView missing %q (duplicate key regression)", want)
		}
	}

	// Switch to Blocks tab (Overview shows all 14 blocks across 5 categories).
	if err := tester.Click("Blocks"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	for _, expected := range []string{"KPI drilldown", "Uptime status", "Plan & billing", "Team & access", "AI Copilot panel", "Desktop shell & inspector"} {
		if !tester.HasText(expected) {
			t.Fatalf("expected block %q on Blocks page", expected)
		}
	}

	// Switch to Icons, inspect a search result, and copy its expression.
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, t.TempDir())
	}
	if err := tester.Click("Icons"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Search Lucide icons"); err != nil {
		t.Fatal(err)
	}
	tester.Type("arrow-right")
	tester.Frame()
	if err := tester.Click("ArrowRight"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("lucide.ArrowRight()"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(50 * time.Millisecond)
	if tester.Clipboard() != "lucide.ArrowRight()" {
		t.Fatalf("expected clipboard lucide.ArrowRight(), got %q", tester.Clipboard())
	}
	if !tester.HasText("Copied lucide.ArrowRight()") {
		t.Fatalf("expected Toast confirmation on icon copy")
	}
}

func TestGalleryResponsiveBreakpointsAndNarrowToggleIsolation(t *testing.T) {
	pages := gallery.Pages()
	if len(pages) < 80 {
		t.Fatalf("expected >= 80 registered component pages, got %d", len(pages))
	}

	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	if !tester.HasText("On this page") {
		t.Fatal("expected On this page inspector at 1440px")
	}

	tester.Resize(960, 800)
	if tester.HasText("On this page") {
		t.Fatal("expected On this page inspector to hide below 1180px")
	}
	if !tester.HasText("Filter Headless") {
		t.Fatal("expected left sidebar to remain visible at 960px")
	}

	tester.Resize(720, 840)
	tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 76, ControlsLeft: 16})
	tester.Frame()
	for _, label := range []string{"Search", "Appearance", "Dark mode"} {
		b, ok := tester.Find(label)
		if !ok || b.X < 0 || b.X+b.W > 720 || b.Y < 0 || b.Y+b.H > 52 {
			t.Fatalf("titlebar control %s clipped or out of bounds at 720px: %v", label, b)
		}
	}

	// Open Drawer via Toggle sidebar at 720px, dismiss with Escape, then resize back to desktop:
	// desktop sidebar must remain open (narrow drawer toggling must not pollute desktop state).
	if err := tester.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("Filter Headless") {
		t.Fatal("expected compact Drawer to reveal Filter Headless at 720px")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Resize(1440, 900)
	tester.Frame()
	if !tester.HasText("Filter Headless") {
		t.Fatal("narrow Toggle sidebar polluted desktop sidebarCollapsed state")
	}
}

func TestGalleryCompactDrawerPreservesDesktopSidebarScrollTarget(t *testing.T) {
	// At 960x480 desktop width, bottom Charts sidebar section starts off-screen below Y=480.
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "ActivityHeatmap"})
	}, 960, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	// Shrink <780px to mount compact Drawer, dismiss Drawer, then widen back to desktop.
	tester.Resize(720, 480)
	tester.Frame()
	if err := tester.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	tester.Resize(960, 480)
	tester.Frame()

	// Click "Charts" category breadcrumb: desktop sidebar must still hold valid section elements
	// and scroll "Line chart" into the desktop sidebar viewport (< 480px).
	catLink, ok := tester.AccessByRole(ui.RoleLink, "Charts")
	if !ok {
		t.Fatal("missing Charts breadcrumb link")
	}
	tester.ClickAt(catLink.Bounds.Center())
	tester.Frame()
	lineRect, okLine := tester.Find("Line chart")
	if !okLine || lineRect.Y < 48 || lineRect.Y+lineRect.H > 480 {
		t.Fatalf("expected desktop sidebar to scroll Charts item into view (0..480) after Drawer cycle, got ok=%v rect=%v", okLine, lineRect)
	}
}

func TestGalleryEveryRegisteredPageMountsCleanly(t *testing.T) {
	for _, pageID := range gallery.Pages() {
		id := pageID
		t.Run(id, func(t *testing.T) {
			tester := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Page: id})
			}, 1280, 840, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tester)
			tester.Frame()
		})
	}
}

func TestGalleryEveryRegisteredBlockMountsCleanly(t *testing.T) {
	blocks := gallery.Blocks()
	if len(blocks) != 22 {
		t.Fatalf("expected 22 registered blocks, got %d (%v)", len(blocks), blocks)
	}
	cats := gallery.BlockCategories()
	if len(cats) != 5 {
		t.Fatalf("expected 5 block categories, got %d (%v)", len(cats), cats)
	}
	for _, blockID := range blocks {
		id := blockID
		t.Run(id, func(t *testing.T) {
			tester := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Blocks", Page: id})
			}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tester)
			tester.Frame()
			if !tester.HasExactText("Live block · sample data") {
				t.Fatalf("missing Live block · sample data label on %s", id)
			}
			if tester.HasExactText("Get Pro") || tester.HasExactText("Sign in") || tester.HasExactText("Pro") {
				t.Fatalf("unexpected commercial badge/button on %s", id)
			}
		})
	}
}

func TestGalleryBlocksSidebarSearchAlignmentAndBreadcrumb(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "KpiDrilldown"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Verify 0px left alignment between Blocks category heading text and child item text.
	secRect, okSec := tester.Find("Analytics")
	itemRect, okItem := tester.Find("KPI drilldown")
	if !okSec || !okItem {
		t.Fatalf("missing Analytics (%v) or KPI drilldown (%v) in Blocks sidebar", okSec, okItem)
	}
	titleTextX := secRect.X + 8 + 13 + 6
	if math.Abs(float64(titleTextX-itemRect.X)) > 1.0 || itemRect.X <= secRect.X+20 {
		t.Fatalf("Blocks sidebar item misaligned with section heading: titleX=%.1f itemX=%.1f", titleTextX, itemRect.X)
	}

	// Desktop Chrome starts collapsed, so Desktop shell & inspector is hidden until searched.
	if _, found := tester.Find("Desktop shell & inspector"); found {
		t.Fatal("expected Desktop Chrome block to start collapsed in sidebar")
	}
	if err := tester.Click("Filter blocks"); err != nil {
		t.Fatal(err)
	}
	tester.Type("Desktop shell")
	tester.Frame()
	if err := tester.Click("Desktop shell & inspector"); err != nil {
		t.Fatalf("expected filtered Desktop shell & inspector to auto-expand and be clickable: %v", err)
	}
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Desktop shell & inspector"); !ok {
		t.Fatal("clicking filtered block did not open Desktop shell & inspector stage")
	}

	// Clearing search restores collapsed state of AI & Developer.
	_ = tester.Click("Filter blocks")
	tester.Key(ui.Cmd, ui.KeyA)
	tester.Key(0, ui.KeyBackspace)
	tester.Frame()
	if _, found := tester.Find("Deployments & logs"); found {
		t.Fatal("expected collapsed AI & Developer group to remain collapsed after clearing search")
	}

	// Clicking category breadcrumb "Desktop Chrome" selects first block in that category.
	catLink, ok := tester.AccessByRole(ui.RoleLink, "Desktop Chrome")
	if !ok {
		t.Fatal("missing Desktop Chrome breadcrumb link")
	}
	tester.ClickAt(catLink.Bounds.Center())
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Desktop shell & inspector"); !ok {
		t.Fatal("category breadcrumb did not keep/select Desktop shell & inspector")
	}

	// Clicking root "Blocks" breadcrumb returns to Blocks Overview.
	blocksLink, ok := tester.AccessByRole(ui.RoleLink, "Blocks")
	if !ok {
		t.Fatal("missing Blocks breadcrumb link")
	}
	tester.ClickAt(blocksLink.Bounds.Center())
	tester.Frame()
	if !tester.HasText("22 blocks") {
		t.Fatalf("clicking Blocks breadcrumb did not return to Blocks overview, texts=%v", tester.Texts())
	}
}

func TestGalleryKPIDrilldownComparePeriodCodeAndFullscreen(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "KpiDrilldown"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: false})
	checkRetained(t, tester)
	tester.Advance(400 * time.Millisecond)

	// Verify initial 6-card overview values and On this page links (no dead links).
	for _, want := range []string{"€184.3k", "2,418", "118.5%", "1.9%", "€76.4", "22.3%"} {
		if !tester.HasExactText(want) {
			t.Fatalf("missing KPI overview value %q", want)
		}
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "API reference"); found {
		t.Fatal("On this page exposed dead API reference link on KPI drilldown")
	}
	if _, found := tester.AccessByRole(ui.RoleLink, "When to use"); !found {
		t.Fatal("On this page missing When to use link on KPI drilldown")
	}

	// Switch period and toggle Compare, then drill down into Monthly recurring revenue.
	clickInStage(t, tester, "Compare")
	clickInStage(t, tester, "90 days")
	tester.Advance(400 * time.Millisecond)
	if !tester.HasText("+9.8%") {
		t.Fatalf("switching to 90 days did not update delta to +9.8%%, texts=%v", tester.Texts())
	}

	clickInStage(t, tester, "Monthly recurring revenue")
	tester.Advance(400 * time.Millisecond)
	if !tester.HasText("Back to overview") || !tester.HasText("North America") {
		t.Fatalf("clicking KPI card did not expand into drilldown chart + breakdown table, texts=%v", tester.Texts())
	}

	// Fold back to overview.
	clickInStage(t, tester, "Back to overview")
	tester.Advance(400 * time.Millisecond)
	if !tester.HasExactText("Trial conversion") {
		t.Fatal("Back to overview did not fold back to 6 KPI cards")
	}

	// Switch to Code tab and back, toggle Phone viewport and Fullscreen preview dialog.
	if err := tester.Click("Code"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if !tester.HasText("kpi_drilldown.go") {
		t.Fatal("Code tab did not display kpi_drilldown.go snippet")
	}
	if err := tester.Click("Preview"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("Phone viewport"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("Desktop viewport"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if err := tester.Click("Fullscreen preview"); err != nil {
		t.Fatal(err)
	}
	tester.Advance(400 * time.Millisecond)
	if _, ok := tester.Find("Fullscreen preview canvas"); !ok {
		t.Fatal("expected Fullscreen preview dialog to open on Block page")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Advance(500 * time.Millisecond)
}

func TestGalleryDesktopShellInspectorResize(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "DesktopShellInspector"})
	}, 800, 600, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.Resize(390, 844)
	table, found := tt.Find("Cluster nodes")
	inspector, ok := tt.Find("Inspector")
	if !found || !ok || inspector.Y < table.Y+table.H {
		t.Fatalf("expected stacked table and inspector: %v %v", table, inspector)
	}
	if err := tt.Click("api-prod-02"); err != nil {
		t.Fatal(err)
	}
	tt.Resize(800, 600)
	table, found = tt.Find("Cluster nodes")
	inspector, ok = tt.Find("Inspector")
	if !found || !ok || inspector.X < table.X+table.W || !tt.HasExactText("Selected: api-prod-02") {
		t.Fatalf("expected side-by-side panes retaining selection: %v %v", table, inspector)
	}
}

func TestGalleryEmbeddedDesktopShellBlockIgnoresHostTrafficLights(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "DesktopShellInspector"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, ControlsLeft: 16})
	tester.Frame()

	tog, okTog := tester.Find("Toggle cluster sidebar")
	sbRect, okSB := tester.Find("Cluster sections")
	tblRect, okTbl := tester.Find("Cluster nodes")
	if !okTog || !okSB || !okTbl {
		t.Fatalf("missing embedded cluster toggle (%v), sidebar (%v), or table (%v)", okTog, okSB, okTbl)
	}
	if tog.X-sbRect.X > 42 {
		t.Fatalf("embedded Desktop shell toggle shifted right by host 78px traffic lights: tog=%v sb=%v", tog, sbRect)
	}
	// Embedded borderless Sidebar must fill its 164px SplitPane slot directly into Cluster nodes (no 68px double-line gap).
	if gap := tblRect.X - (sbRect.X + sbRect.W); gap > 4 {
		t.Fatalf("unexpected gap between embedded sidebar (%v) and table (%v): %.1fpx", sbRect, tblRect, gap)
	}
}

func TestGalleryWorkspaceSettingsSaveTeamInviteValidationAndInteractiveBlocks(t *testing.T) {
	// 1. Workspace settings: toggling auditStream -> Save clears dirty state and keeps saved state on Discard.
	t.Run("WorkspaceSettingsSaveAuditStream", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			tester := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "WorkspaceSettings"})
			}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tester)
			tester.Frame()

			clickInStage(t, tester, "Stream security audit events to webhook sink")
			tester.Frame()
			if !tester.HasExactText("Unsaved changes") {
				t.Fatalf("expected Unsaved changes badge after toggling audit stream, texts=%v", tester.Texts())
			}
			clickInStage(t, tester, "Save changes")
			tester.Frame()
			if err := tester.Click("Save"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			tester.Frame()
			if !tester.HasExactText("All changes saved") || tester.HasExactText("Unsaved changes") {
				t.Fatalf("dirty state remained stuck after saving audit stream: texts=%v", tester.Texts())
			}
			if tester.Checked("Stream security audit events to webhook sink") {
				t.Fatal("expected audit stream switch to remain unchecked after Save")
			}
			// Clicking Discard must be a no-op once changes are saved.
			clickInStage(t, tester, "Discard")
			tester.Frame()
			if tester.Checked("Stream security audit events to webhook sink") {
				t.Fatal("Discard rolled back already-saved audit stream state")
			}
		})
	})

	// 2. Team & access: invalid emails ("@", "@acme.dev", "alex@") must show validation error and never panic.
	t.Run("TeamAccessInviteValidation", func(t *testing.T) {
		tester := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "TeamAccess"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tester)
		tester.Frame()

		if err := tester.Click("Invite member"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()

		for _, bad := range []string{"@", "@acme.dev", "alex@"} {
			if err := tester.Click("Invite email"); err != nil {
				t.Fatal(err)
			}
			tester.Key(ui.Cmd, ui.KeyA)
			tester.Key(0, ui.KeyBackspace)
			tester.Type(bad)
			tester.Frame()
			if err := tester.Click("Send invite"); err != nil {
				t.Fatal(err)
			}
			tester.Frame()
			if !tester.HasExactText("Enter a valid email address.") {
				t.Fatalf("expected validation error for %q, texts=%v", bad, tester.Texts())
			}
		}

		// Valid UTF-8 localPart must succeed without panic.
		_ = tester.Click("Invite email")
		tester.Key(ui.Cmd, ui.KeyA)
		tester.Key(0, ui.KeyBackspace)
		tester.Type("üna@acme.dev")
		tester.Frame()
		if err := tester.Click("Send invite"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if !tester.HasExactText("Üna") {
			t.Fatalf("expected invited UTF-8 user Üna in member list, texts=%v", tester.Texts())
		}
	})

	// 3. Uptime status Code tab uses valid kit.SuccessTone; Account health 92% onboarding does not warn Near limit;
	//    Webhook switch updates status badge; AI Copilot mode changes reply text.
	t.Run("WebhooksCopilotAccountHealthAndUptimeCode", func(t *testing.T) {
		// Uptime status Code tab
		uptime := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "UptimeStatus", Tab: 1})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, uptime)
		uptime.Frame()
		if !uptime.HasText("kit.SuccessTone") || uptime.HasText("NoticeSuccess") {
			t.Fatalf("UptimeStatus Code tab must reference kit.SuccessTone without NoticeSuccess: %v", uptime.Texts())
		}

		// Account health: 92% Onboarding completion (below Seat utilization) must not show Near limit warning
		health := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "AccountHealth"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, health)
		health.Frame()
		if nearRect, hasNear := health.Find("Near limit"); hasNear {
			if onboardRect, okOnb := health.Find("Onboarding completion"); okOnb && nearRect.Y >= onboardRect.Y-10 {
				t.Fatalf("AccountHealth Onboarding completion (92%%) should not display Near limit warning (near=%v onboard=%v)", nearRect, onboardRect)
			}
		}

		// API keys & webhooks: toggling Audit webhook updates status from Paused to 99.7% delivered
		keys := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "APIKeysWebhooks"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, keys)
		keys.Frame()
		clickInStage(t, keys, "Enable Audit webhook")
		keys.Frame()
		if !keys.HasExactText("99.7% delivered") {
			t.Fatalf("toggling Audit webhook did not update status badge to 99.7%% delivered, texts=%v", keys.Texts())
		}

		// AI Copilot panel: switching mode to Patch reflects mode in assistant reply
		copilot := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "AICopilotPanel"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, copilot)
		copilot.Frame()
		clickInStage(t, copilot, "Patch")
		clickInStage(t, copilot, "Explain latency spike")
		copilot.Frame()
		if !copilot.HasText("[Hydrogen 4 · Patch]") {
			t.Fatalf("expected AI Copilot reply to include active Patch mode, texts=%v", copilot.Texts())
		}
	})
}

func TestGalleryScreensNavigationOverviewAndAllSixMount(t *testing.T) {
	screens := gallery.Screens()
	if len(screens) != 12 {
		t.Fatalf("expected 12 registered screens, got %d (%v)", len(screens), screens)
	}
	cats := gallery.ScreenCategories()
	if len(cats) != 7 {
		t.Fatalf("expected 7 screen categories, got %d (%v)", len(cats), cats)
	}

	// 1. Navigate to Screens via top bar tab and verify Overview grid + sidebar alignment + search + palette jump.
	tester := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if err := tester.Click("Screens"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	for _, want := range []string{"Dashboards", "Projects", "Workspace & AI", "Metrics dashboard", "Market terminal", "Kanban board", "Project overview", "AI Workbench", "Desktop Settings App"} {
		if !tester.HasText(want) {
			t.Fatalf("missing %q on Screens overview", want)
		}
	}
	if tester.HasExactText("Get Pro") || tester.HasExactText("Sign in") || tester.HasExactText("Pro") {
		t.Fatal("unexpected commercial badge/button on Screens overview")
	}

	// Verify 0px left alignment between Screens sidebar category heading and child item text.
	secRect, okSec := tester.Find("Dashboards")
	itemRect, okItem := tester.Find("Metrics dashboard")
	if !okSec || !okItem {
		t.Fatalf("missing Dashboards (%v) or Metrics dashboard (%v) in Screens sidebar", okSec, okItem)
	}
	titleTextX := secRect.X + 8 + 13 + 6
	if math.Abs(float64(titleTextX-itemRect.X)) > 1.0 || itemRect.X <= secRect.X+20 {
		t.Fatalf("Screens sidebar item misaligned with section heading: titleX=%.1f itemX=%.1f", titleTextX, itemRect.X)
	}

	// Filter screens in sidebar, click Kanban board, then test breadcrumb navigation.
	if err := tester.Click("Filter screens"); err != nil {
		t.Fatal(err)
	}
	tester.Type("Kanban")
	tester.Frame()
	if err := tester.Click("Kanban board"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Kanban board"); !ok {
		t.Fatal("clicking filtered Kanban board did not open Kanban board stage")
	}
	if !tester.HasExactText("Live screen · desktop size") {
		t.Fatal("missing Live screen · desktop size label on Screen detail page")
	}

	// Cmd+K CommandPalette jump to Market terminal.
	tester.Key(ui.Cmd, ui.KeyK)
	tester.Frame()
	tester.Type("Market terminal")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Market terminal"); !ok {
		t.Fatalf("CommandPalette did not jump to Market terminal, texts=%v", tester.Texts())
	}

	// Clicking Screens breadcrumb returns to Screens overview.
	screensLink, ok := tester.AccessByRole(ui.RoleLink, "Screens")
	if !ok {
		t.Fatal("missing Screens breadcrumb link")
	}
	tester.ClickAt(screensLink.Bounds.Center())
	tester.Frame()
	if !tester.HasText("Complete app views, from a trading desk to a kanban board") {
		t.Fatalf("clicking Screens breadcrumb did not return to Screens overview, texts=%v", tester.Texts())
	}

	// 2. Every registered Screen mounts cleanly on both Desktop (1440px) and Phone preview (390px).
	for _, screenID := range screens {
		id := screenID
		t.Run(id, func(t *testing.T) {
			desktop := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Screens", Page: id})
			}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, desktop)
			desktop.Frame()
			if !desktop.HasExactText("Live screen · desktop size") {
				t.Fatalf("missing Live screen · desktop size label on %s", id)
			}
			if desktop.HasExactText("Get Pro") || desktop.HasExactText("Sign in") || desktop.HasExactText("Pro") {
				t.Fatalf("unexpected commercial badge/button on %s", id)
			}

			phone := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Screens", Page: id, PhonePreview: true})
			}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, phone)
			phone.Frame()
		})
	}
}

func TestGalleryScreensInteractiveFlows(t *testing.T) {
	// 1. Metrics dashboard: clicking KPI card switches primary LineChart metric.
	t.Run("MetricsDashboardKPISwitch", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "MetricsDashboard"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		if !tt.HasText("Visitors · 30d") {
			t.Fatalf("expected initial Visitors · 30d chart, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Metric Bounce rate")
		clickInStage(t, tt, "Compare baseline")
		tt.Frame()
		if !tt.HasText("Bounce rate · 30d") || !tt.HasText("Prior period") {
			t.Fatalf("clicking Bounce rate KPI and Compare did not update LineChart, texts=%v", tt.Texts())
		}
	})

	// 2. Market terminal: Watchlist switch, nav preserves symbol, Shares readout, Buy/Sell validation & Cancel refund.
	t.Run("MarketTerminalWatchlistAndOrder", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "MarketTerminal"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		// Shares readout "10" must be visible beside the Stepper.
		if !tt.HasExactText("10") {
			t.Fatalf("missing numeric Shares readout 10 beside Stepper, texts=%v", tt.Texts())
		}

		// Switch to AAPL, switch to Orders ledger, then back to Trade: active symbol must stay AAPL.
		if err := tt.Click("AAPL"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("Trade AAPL") || !tt.HasText("$268.14") {
			t.Fatalf("clicking AAPL did not switch ticker, texts=%v", tt.Texts())
		}
		if err := tt.Click("Orders"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("Orders & executions") {
			t.Fatalf("clicking Orders in sidebar did not open Orders ledger, texts=%v", tt.Texts())
		}
		if err := tt.Click("Trade"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("Trade AAPL") || !tt.HasText("$268.14") {
			t.Fatalf("returning to Trade reset activeSymbol away from AAPL, texts=%v", tt.Texts())
		}

		// Market Buy 10 AAPL -> fills immediately, increases AAPL held 45 -> 55, deducts $2,681.40 -> $22,178.95.
		clickInStage(t, tt, "Buy 10 AAPL")
		tt.Frame()
		if !tt.HasText("55 shares held") || !tt.HasExactText("$22,178.95") {
			t.Fatalf("market Buy 10 AAPL did not fill position and update buyingPower, texts=%v", tt.Texts())
		}

		// Place Limit Buy 10 AAPL -> goes to Open orders ($19,497.95), then Cancel in Orders refunds to $22,178.95.
		clickInStage(t, tt, "Limit")
		tt.Frame()
		clickInStage(t, tt, "Buy 10 AAPL")
		tt.Frame()
		if !tt.HasExactText("$19,497.95") {
			t.Fatalf("limit Buy 10 AAPL did not reserve buyingPower, texts=%v", tt.Texts())
		}
		if err := tt.Click("Orders"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		clickInStage(t, tt, "Cancel ord-4")
		tt.Frame()
		if err := tt.Click("Trade"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasExactText("$22,178.95") {
			t.Fatalf("canceling ord-4 did not refund buyingPower to $22,178.95, texts=%v", tt.Texts())
		}

		// Switch back to Market, META ($742.60, 12 held): 3rd Buy 10 META fails buyingPower; 4th Sell 10 META fails held check.
		clickInStage(t, tt, "Market")
		tt.Frame()
		clickInStage(t, tt, "META")
		tt.Frame()
		for range 3 {
			clickInStage(t, tt, "Buy 10 META")
			tt.Frame()
		}
		if !tt.HasText("Insufficient buying power") {
			t.Fatalf("expected buying power rejection toast on excessive META buys, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Sell")
		tt.Frame()
		for range 4 {
			clickInStage(t, tt, "Sell 10 META")
			tt.Frame()
		}
		if !tt.HasText("Insufficient META shares (2 held)") || !tt.HasText("2 shares held") {
			t.Fatalf("expected insufficient shares rejection and 2 shares held, texts=%v", tt.Texts())
		}
	})

	// 3. Kanban board: moving card across columns & creating new issue via Dialog.
	t.Run("KanbanBoardMoveAndNewIssue", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "KanbanBoard"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		cardRect, okC := tt.Find("CHK-221")
		todoCardsRect, okTC := tt.Find("Todo cards")
		if !okC || !okTC {
			t.Fatalf("missing initial CHK-221 or Todo cards rect: card=%v todoCards=%v", cardRect, todoCardsRect)
		}
		start := ui.Point{X: cardRect.X + cardRect.W/2, Y: cardRect.Y + cardRect.H/2}
		target := ui.Point{X: todoCardsRect.X + todoCardsRect.W/2, Y: todoCardsRect.Y + 40}
		tt.Press(start, 0)
		tt.MoveTo(ui.Point{X: start.X + 12, Y: start.Y})
		tt.MoveTo(target)
		tt.Release(target)
		tt.Frame()
		backlogRect, okB := tt.Find("Backlog")
		todoRect, okT := tt.Find("Todo")
		cardRect, okC = tt.Find("CHK-221")
		if !okB || !okT || !okC || cardRect.X < todoRect.X-20 || cardRect.X <= backlogRect.X+40 {
			t.Fatalf("CHK-221 did not move into Todo column: backlog=%v todo=%v card=%v", backlogRect, todoRect, cardRect)
		}

		if err := tt.Click("New issue"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("Issue title"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Support SEPA instant settlement")
		tt.Frame()
		if err := tt.Click("Create issue"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("CHK-225") || !tt.HasText("Support SEPA instant settlement") {
			t.Fatalf("creating new issue did not add CHK-225 to board, texts=%v", tt.Texts())
		}
	})

	// 4. Project overview: toggling milestone Checkbox recalculates Complete % and Open tasks.
	t.Run("ProjectOverviewChecklistProgress", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "ProjectOverview"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		if !tt.HasExactText("40%") || !tt.HasExactText("3") {
			t.Fatalf("expected initial 40%% complete and 3 open tasks, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Add Shop Pay & Link saved wallet autofill")
		tt.Frame()
		if !tt.HasExactText("60%") || !tt.HasExactText("2") {
			t.Fatalf("toggling milestone checkbox did not update Complete %% to 60%% and Open tasks to 2, texts=%v", tt.Texts())
		}
	})
}

func TestGalleryScreensEmbeddedScaffoldsAndWorkspaceFlows(t *testing.T) {
	// 1. AI Workbench: embedded Scaffold ignores macOS Left=78 traffic lights & supports new thread + inspector tabs.
	t.Run("AIWorkbenchScaffoldAndTabs", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "AIWorkbench"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, ControlsLeft: 16})
		tt.Frame()

		tog, okTog := tt.Find("Toggle AI workbench sidebar")
		sbRect, okSB := tt.Find("AI sessions")
		if !okTog || !okSB {
			t.Fatalf("missing embedded AI workbench toggle (%v) or sidebar (%v)", okTog, okSB)
		}
		if tog.X-sbRect.X > 42 {
			t.Fatalf("embedded AI workbench toggle shifted by host 78px traffic lights: tog=%v sb=%v", tog, sbRect)
		}

		// Initial thread displays pool_guard.go; switching to Wasm bundle size pass switches to build.sh.
		if !tt.HasText("pool_guard.go") {
			t.Fatalf("expected initial AIWorkbench CodeBlock filename pool_guard.go, texts=%v", tt.Texts())
		}
		if err := tt.Click("Wasm bundle size pass"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("build.sh") {
			t.Fatalf("switching thread did not update CodeBlock filename to build.sh, texts=%v", tt.Texts())
		}

		// Sending prompt updates sidebar timestamp for active thread to "Now".
		clickInStage(t, tt, "Explain trace")
		tt.Frame()
		if !tt.HasExactText("Now") {
			t.Fatalf("sending prompt did not update sidebar thread time to Now, texts=%v", tt.Texts())
		}

		if err := tt.Click("Token budget"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("Context window") {
			t.Fatalf("switching to Token budget tab did not show Context window meter, texts=%v", tt.Texts())
		}
		if err := tt.Click("New thread"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("New session #1") {
			t.Fatalf("New thread did not create New session #1, texts=%v", tt.Texts())
		}
	})

	// 2. Desktop Settings App: embedded Scaffold ignores host traffic lights & Save clears dirty state.
	t.Run("DesktopSettingsScaffoldAndSave", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "DesktopSettings"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.SetTitleBar(ui.TitleBar{Height: 52, Left: 78, ControlsLeft: 16})
		tt.Frame()

		tog, okTog := tt.Find("Toggle preferences sidebar")
		sbRect, okSB := tt.Find("Preferences categories")
		if !okTog || !okSB {
			t.Fatalf("missing embedded preferences toggle (%v) or sidebar (%v)", okTog, okSB)
		}
		if tog.X-sbRect.X > 42 {
			t.Fatalf("embedded preferences toggle shifted by host 78px traffic lights: tog=%v sb=%v", tog, sbRect)
		}

		clickInStage(t, tt, "Launch at login")
		tt.Frame()
		// Scroll Documentation stage down so the bottom dirty-state Save bar enters the 900px viewport.
		tt.Scroll(ui.Point{X: 720, Y: 450}, 0, 400)
		tt.Frame()
		if !tt.HasExactText("Unsaved changes") {
			t.Fatalf("expected Unsaved changes badge after toggling Launch at login, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Save changes")
		tt.Frame()
		if !tt.HasExactText("All preferences saved") || tt.HasExactText("Unsaved changes") {
			t.Fatalf("Save changes did not clear dirty state, texts=%v", tt.Texts())
		}

		// Scroll back up so TitleBar Filter settings is visible, then test empty search state.
		tt.Scroll(ui.Point{X: 720, Y: 450}, 0, -400)
		tt.Frame()
		if err := tt.Click("Filter settings"); err != nil {
			t.Fatal(err)
		}
		tt.Type("xyz-no-match")
		tt.Frame()
		if !tt.HasExactText("No matching preferences") {
			t.Fatalf("expected empty state for unmatched preferences query, texts=%v", tt.Texts())
		}
		if err := tt.Click("Clear filter"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if tt.HasExactText("No matching preferences") {
			t.Fatalf("Clear filter did not dismiss empty state, texts=%v", tt.Texts())
		}
	})
}

func TestGalleryFullDocSectionsCopyMarkdownAndRelatedNavigation(t *testing.T) {
	tester := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Page: "Button"})
	}, 1440, 1100, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Verify full uiarc-grade sections and absence of Pro/commercial noise.
	for _, heading := range []string{
		"Usage", "Examples", "API reference", "Keyboard interactions",
		"Accessibility", "Motion", "Responsive behavior", "Performance",
		"Notes for AI", "Related",
	} {
		if _, ok := tester.AccessByRole(ui.RoleHeading, heading); !ok {
			t.Fatalf("missing heading %q on Button page", heading)
		}
		if _, ok := tester.AccessByRole(ui.RoleLink, heading); !ok {
			t.Fatalf("missing On this page TOC link %q on Button page", heading)
		}
	}
	if tester.HasText("More like this in Pro") || tester.HasExactText("Get Pro") || tester.HasText("go get github.com/Cyenoch/mygoui@") {
		t.Fatal("unexpected Pro / go get noise on Button page")
	}
	if !tester.HasText("mygoui/components/button.md") {
		t.Fatalf("expected Notes for AI markdown reference path on Button page, texts=%v", tester.Texts())
	}

	// Verify Button Examples interactive morph ("Save draft" -> "Saved").
	if err := tester.Click("Examples"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("Label that morphs after saving") {
		t.Fatal("missing Button morph example subtitle")
	}
	// Click the interactive Save draft button inside Examples (or Preview) and confirm Saved appears.
	clickInStage(t, tester, "Save draft")
	tester.Frame()

	// Scroll to Notes for AI and test Copy Markdown button.
	if err := tester.Click("Notes for AI"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	clickInStage(t, tester, "Copy Markdown")
	tester.Frame()
	clip := tester.Clipboard()
	if !strings.Contains(clip, "# Button") || !strings.Contains(clip, "## API reference") || !strings.Contains(clip, "## Notes for AI") {
		t.Fatalf("Copy Markdown did not populate structured Markdown in clipboard: %q", clip)
	}
	if !tester.HasText("Copied Markdown reference") {
		t.Fatalf("expected Toast confirmation on Copy Markdown, texts=%v", tester.Texts())
	}

	// Click a Related card ("Open Action button Component") and verify direct navigation.
	if err := tester.Click("Related"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	clickInStage(t, tester, "Open Action button Component")
	tester.Frame()
	if _, ok := tester.AccessByRole(ui.RoleHeading, "Action button"); !ok {
		t.Fatalf("clicking Related card did not navigate to Action button, texts=%v", tester.Texts())
	}
}

func TestGalleryPhoneNavigationAndMetricControls(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "MetricExplorer", PhonePreview: true})
	}, 390, 844, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	for _, w := range []float32{390, 320} {
		tt.Resize(w, 844)
		tt.Advance(time.Second)
		for _, label := range []string{"Toggle sidebar", "MyGo UI Home", "Search", "Appearance", "Dark mode", "GitHub", "Headless", "UIArc", "Blocks", "Screens", "Icons", "Fullscreen preview", "Reset", "Select metric", "Line", "Bar", "24h", "7d", "30d"} {
			r, ok := tt.Find(label)
			if !ok || r.X < 0 || r.X+r.W > w || r.Y+r.H > 844 {
				t.Fatalf("%s outside %.0f viewport %v", label, w, r)
			}
		}
		if _, visible := tt.Find("Phone viewport"); visible {
			t.Fatal("phone simulation available on a phone")
		}
		first, _ := tt.Find("Headless")
		last, _ := tt.Find("Icons")
		if first.Y < 52 || first.Y != last.Y || first.X >= last.X {
			t.Fatalf("navigation not on one row: %v %v", first, last)
		}
	}
}

func TestGalleryPhoneTreeTableReachesLastColumn(t *testing.T) {
	tt := ui.NewTesterWith(func() { gallery.ViewWith(gallery.Options{Page: "TreeTable"}) }, 390, 844, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.Advance(time.Second)
	tt.Scroll(ui.Point{X: 200, Y: 325}, 500, 0)
	if r, ok := tt.Find("Monthly"); !ok || r.X+r.W > 390 {
		t.Fatalf("last column inaccessible: %v", r)
	}
}

func TestGalleryShortFullscreenSettingsScroll(t *testing.T) {
	tt := ui.NewTesterWith(func() { gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "WorkspaceSettings"}) }, 390, 640, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if err := tt.Click("Fullscreen preview"); err != nil {
		t.Fatal(err)
	}
	tt.Scroll(ui.Point{X: 195, Y: 420}, 0, 500)
	if save, ok := tt.AccessByRole(ui.RoleButton, "Save changes"); !ok || save.Offscreen || save.Bounds.H < 30 || save.Bounds.Y+save.Bounds.H > 624 {
		t.Fatalf("save button clipped at end of dialog: %v", save.Bounds)
	}
}

func TestGalleryBrandGitHubFrameAndStageNesting(t *testing.T) {
	tt := ui.NewTesterWith(gallery.View, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	tt.Frame()

	if !tt.HasExactText("MyGo") || !tt.HasExactText("UI") {
		t.Fatalf("missing MyGo UI brand mark in topbar, texts=%v", tt.Texts())
	}
	if err := tt.Click("GitHub"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Contains(tt.OpenedURLs(), "https://github.com/Cyenoch/mygoui") {
		t.Fatalf("clicking GitHub button did not open repo URL, got %v", tt.OpenedURLs())
	}

	// Phone mode switches to unified iPhone 18 Pro Max frame across Components, Blocks, and Screens.
	if err := tt.Click("Phone viewport"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("iPhone 18 Pro Max preview frame"); !ok || !tt.HasExactText("9:41") || !tt.HasText("Live · iPhone 18 Pro Max") {
		t.Fatalf("expected iPhone 18 Pro Max preview frame, 9:41, and status copy, texts=%v", tt.Texts())
	}

	if err := tt.Click("Blocks"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("KPI drilldown"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("iPhone 18 Pro Max preview frame"); !ok || !tt.HasText("Live block · iPhone 18 Pro Max") {
		t.Fatalf("expected iPhone 18 Pro Max preview frame & block label inside Blocks phone preview, texts=%v", tt.Texts())
	}

	if err := tt.Click("Screens"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Market terminal"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	frameRect, okF := tt.Find("iPhone 18 Pro Max preview frame")
	if !okF || !tt.HasText("Live screen · iPhone 18 Pro Max") {
		t.Fatalf("expected iPhone 18 Pro Max preview frame & screen label inside Screens phone preview, texts=%v", tt.Texts())
	}
	if priceRect, okP := tt.Find("$212.04"); !okP || priceRect.X+priceRect.W > frameRect.X+frameRect.W {
		t.Fatalf("MarketTerminal price clipped in iPhone 18 PM phone preview: frame=%v price=%v", frameRect, priceRect)
	}
	if err := tt.Click("Blocks"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("KPI drilldown"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if err := tt.Click("Dark mode"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("iPhone 18 Pro Max preview frame"); !ok {
		t.Fatalf("expected iPhone 18 Pro Max preview frame after toggling Dark mode")
	}

	// Desktop Blocks preview renders cleanly without losing interactive preview content.
	if err := tt.Click("Desktop viewport"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Monthly recurring revenue") {
		t.Fatalf("expected Block preview content directly in desktop Blocks stage, texts=%v", tt.Texts())
	}
}

func TestGalleryKanbanHorizontalScrollAndDragDropDetails(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		gallery.ViewWith(gallery.Options{Section: "Screens", Page: "KanbanBoard"})
	}, 1280, 860, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	tt.Frame()

	// All 4 fixed 284px columns must share a single horizontal baseline (no wrapping).
	bRect, okB := tt.Find("Backlog")
	tRect, okT := tt.Find("Todo")
	pRect, okP := tt.Find("In progress")
	rRect, okR := tt.Find("In review")
	if !okB || !okT || !okP || !okR {
		t.Fatalf("missing Kanban columns: b=%v t=%v p=%v r=%v", okB, okT, okP, okR)
	}
	if math.Abs(float64(bRect.Y-tRect.Y)) > 4 || math.Abs(float64(bRect.Y-pRect.Y)) > 4 || math.Abs(float64(bRect.Y-rRect.Y)) > 4 {
		t.Fatalf("Kanban columns wrapped vertically instead of horizontal strip: b=%v t=%v p=%v r=%v", bRect, tRect, pRect, rRect)
	}
	if !(bRect.X < tRect.X && tRect.X < pRect.X && pRect.X < rRect.X) {
		t.Fatalf("Kanban columns out of horizontal order: b=%v t=%v p=%v r=%v", bRect, tRect, pRect, rRect)
	}

	// Drag both Backlog cards to Todo so Backlog becomes empty, then drag CHK-221 back into empty Backlog.
	for _, id := range []string{"CHK-221", "CHK-222"} {
		cR, okC := tt.Find(id)
		todoR, okTC := tt.Find("Todo cards")
		if !okC || !okTC {
			t.Fatalf("missing %s or Todo cards: %v %v", id, okC, okTC)
		}
		start := ui.Point{X: cR.X + cR.W/2, Y: cR.Y + cR.H/2}
		dst := ui.Point{X: todoR.X + todoR.W/2, Y: todoR.Y + 40}
		tt.Press(start, 0)
		tt.MoveTo(ui.Point{X: start.X + 10, Y: start.Y})
		tt.MoveTo(dst)
		tt.Release(dst)
		tt.Frame()
	}
	if !tt.HasText("Drop issues here") {
		t.Fatalf("expected empty Backlog column placeholder after moving all cards out, texts=%v", tt.Texts())
	}

	c221, ok221 := tt.Find("CHK-221")
	emptyBacklog, okEB := tt.Find("Backlog cards")
	if !ok221 || !okEB {
		t.Fatalf("missing CHK-221 or Backlog cards drop zone: %v %v", ok221, okEB)
	}
	start := ui.Point{X: c221.X + c221.W/2, Y: c221.Y + c221.H/2}
	dst := ui.Point{X: emptyBacklog.X + emptyBacklog.W/2, Y: emptyBacklog.Y + 40}
	tt.Press(start, 0)
	tt.MoveTo(ui.Point{X: start.X - 10, Y: start.Y})
	tt.MoveTo(dst)
	tt.Release(dst)
	tt.Frame()
	bNow, _ := tt.Find("Backlog")
	tNow, _ := tt.Find("Todo")
	c221Now, _ := tt.Find("CHK-221")
	if c221Now.X >= tNow.X-10 || c221Now.X < bNow.X-20 {
		t.Fatalf("CHK-221 did not drop back into empty Backlog: b=%v t=%v card=%v", bNow, tNow, c221Now)
	}

	// Escape cancels an active drag without moving card.
	c222Before, _ := tt.Find("CHK-222")
	dragStart := ui.Point{X: c222Before.X + c222Before.W/2, Y: c222Before.Y + c222Before.H/2}
	tt.Press(dragStart, 0)
	tt.MoveTo(ui.Point{X: dragStart.X + 140, Y: dragStart.Y})
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: dragStart.X + 140, Y: dragStart.Y})
	tt.Frame()
	c222After, _ := tt.Find("CHK-222")
	if math.Abs(float64(c222After.X-c222Before.X)) > 15 {
		t.Fatalf("Escape cancel moved CHK-222 unexpectedly: before=%v after=%v", c222Before, c222After)
	}

	// Short click (< 4 DIP) opens card detail Drawer where status/title edits persist.
	if err := tt.Click("CHK-221"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Kanban issue drawer"); !ok {
		t.Fatalf("tapping CHK-221 did not open Kanban issue drawer, texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()

	// Switching project in sidebar updates cards.
	if err := tt.Click("iOS 4.2"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("IOS-104") || tt.HasText("CHK-221") {
		t.Fatalf("switching sidebar project to iOS 4.2 did not update Kanban cards, texts=%v", tt.Texts())
	}
}

func TestGalleryBlocksAndScreensDeepInteractivity(t *testing.T) {
	// 1. PlanBilling: dynamic quota update on plan switch & invoice receipt preview
	t.Run("PlanBillingQuotaAndInvoice", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "PlanBilling"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		if !tt.HasText("13 / 15 M") {
			t.Fatalf("expected Team plan 15M monthly events quota initially, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Select Enterprise")
		tt.Frame()
		if !tt.HasText("13 / 100 M") || !tt.HasText("Enterprise active") {
			t.Fatalf("switching to Enterprise plan did not update UsageMeter quota or badge, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Receipt INV-2026-09")
		tt.Frame()
		if !tt.HasText("Paid") || !tt.HasText("INV-2026-09") {
			t.Fatalf("clicking Receipt did not open invoice preview dialog, texts=%v", tt.Texts())
		}
	})

	// 2. MetricExplorer: StatCard metrics react to 24h vs 30d timeframe
	t.Run("MetricExplorerTimeframeStats", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "MetricExplorer"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		if !tt.HasText("2,443 req/s") {
			t.Fatalf("expected initial 7d rolling mean 2,443 req/s, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "24h")
		tt.Frame()
		if tt.HasText("2,443 req/s") {
			t.Fatalf("clicking 24h did not update MetricExplorer StatCards away from 7d mean, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "30d")
		tt.Frame()
		if tt.HasText("2,443 req/s") {
			t.Fatalf("clicking 30d did not update MetricExplorer StatCards away from 7d mean, texts=%v", tt.Texts())
		}
	})

	// 3. DesktopShellInspector: sidebar view switch + Drain node toggle
	t.Run("DesktopShellInspectorViewsAndDrain", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "DesktopShellInspector"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "Drain node")
		tt.Frame()
		if !tt.HasText("Uncordon node") {
			t.Fatalf("clicking Drain node did not toggle node action to Uncordon node, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Metrics")
		tt.Frame()
		if !tt.HasText("Section: Metrics") {
			t.Fatalf("switching Inspector sidebar to Metrics did not update view, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Security")
		tt.Frame()
		if !tt.HasText("Section: Security") {
			t.Fatalf("switching Inspector sidebar to Security did not update view, texts=%v", tt.Texts())
		}
	})

	// 4. DesktopSettings: Clear cache mutates local cache readout to 0 MB
	t.Run("DesktopSettingsClearCache", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "DesktopSettings"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "Privacy")
		tt.Frame()
		clickInStage(t, tt, "Clear cache")
		tt.Frame()
		if !tt.HasText("0 MB") {
			t.Fatalf("clicking Clear cache did not clear local cache to 0 MB, texts=%v", tt.Texts())
		}
	})

	// 5. AccountHealth: Review drawer modifies account health state and chart
	t.Run("AccountHealthReviewDrawer", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "AccountHealth"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "Review Vesper Media")
		tt.Frame()
		clickInStage(t, tt, "Schedule QBR & mark healthy")
		tt.Frame()
		if !tt.HasText("QBR scheduled for Vesper Media") {
			t.Fatalf("AccountHealth Review drawer action did not update health state, texts=%v", tt.Texts())
		}
	})

	// 6. MetricsDashboard: sidebar pages + Export CSV/JSON dialog
	t.Run("MetricsDashboardSidebarAndExport", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "MetricsDashboard"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		if err := tt.Click("Pages"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("Pages breakdown") {
			t.Fatalf("clicking Pages sidebar item did not switch MetricsDashboard view, texts=%v", tt.Texts())
		}
		if err := tt.Click("Export"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("Export analytics report") {
			t.Fatalf("clicking Export did not open export dialog, texts=%v", tt.Texts())
		}
	})
}

func TestGalleryBatch3BlocksAndScreens(t *testing.T) {
	t.Run("CohortRetentionSegmentAndCurve", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "CohortRetention"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "Enterprise")
		tt.Frame()
		if !tt.HasText("91.0%") && !tt.HasText("96%") {
			t.Fatalf("expected Enterprise cohort retention metrics, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Curve")
		tt.Frame()
		if !tt.HasText("Retention curve (W0–W6)") {
			t.Fatalf("expected Retention curve chart after clicking Curve, texts=%v", tt.Texts())
		}
	})

	t.Run("PricingCalculatorQuoteDialog", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "PricingCalculator"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "Continue with Growth")
		tt.Frame()
		if !tt.HasText("Quote summary") || !tt.HasText("Estimated total") {
			t.Fatalf("clicking Continue with Growth did not open Quote summary dialog, texts=%v", tt.Texts())
		}
	})

	t.Run("CodeReviewPanelResolveAndApprove", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "CodeReviewPanel"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "Resolve")
		tt.Frame()
		clickInStage(t, tt, "router_test.go (+5/-0)")
		tt.Frame()
		clickInStage(t, tt, "Resolve")
		tt.Frame()
		if !tt.HasText("All threads resolved") {
			t.Fatalf("expected All threads resolved after resolving open threads, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Approve PR")
		tt.Frame()
		if !tt.HasText("Approved") {
			t.Fatalf("clicking Approve PR did not transition button to Approved, texts=%v", tt.Texts())
		}
	})

	t.Run("ReleaseReadinessGateRerunAndShip", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "ReleaseReadiness"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "Re-run")
		tt.Advance(250 * time.Millisecond)
		clickInStage(t, tt, "Approve")
		tt.Frame()
		clickInStage(t, tt, "Ship release")
		tt.Frame()
		if !tt.HasText("Confirm production release") {
			t.Fatalf("expected Confirm production release dialog once gates passed, texts=%v", tt.Texts())
		}
	})

	t.Run("GanttTimelineListAndDrawer", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "GanttTimeline"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "List")
		tt.Frame()
		if !tt.HasText("Express Apple Pay token bridge") {
			t.Fatalf("expected Roadmap task list rows in List view, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Edit Express Apple Pay token bridge")
		tt.Frame()
		if !tt.HasText("Task schedule") || !tt.HasText("Apply changes") {
			t.Fatalf("expected Task schedule drawer on row click, texts=%v", tt.Texts())
		}
	})

	t.Run("InvoiceStudioMarkPaidAndExport", func(t *testing.T) {
		tt := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "InvoiceStudio"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, tt)
		tt.Frame()

		clickInStage(t, tt, "+ Add item")
		tt.Frame()
		if !tt.HasText("Custom engineering hours") {
			t.Fatalf("expected newly added line item in InvoiceStudio, texts=%v", tt.Texts())
		}
		clickInStage(t, tt, "Mark paid")
		tt.Frame()
		if !tt.HasText("Paid ✓") {
			t.Fatalf("expected Paid status after Mark paid, texts=%v", tt.Texts())
		}
	})

	t.Run("PhonePreviewBatch3ZeroClip", func(t *testing.T) {
		for _, tc := range []struct {
			section string
			page    string
			probe   string
		}{
			{"Blocks", "CohortRetention", "Cohort retention"},
			{"Screens", "GanttTimeline", "Express Apple Pay token bridge"},
			{"Screens", "InboxTriage", "Clara Lindqvist"},
			{"Screens", "InvoiceStudio", "Live invoice preview"},
		} {
			tt := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: tc.section, Page: tc.page})
			}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tt)
			tt.Frame()
			if err := tt.Click("Phone viewport"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)
			frameRect, okF := tt.Find("iPhone 18 Pro Max preview frame")
			if !okF {
				t.Fatalf("%s/%s missing iPhone 18 Pro Max preview frame", tc.section, tc.page)
			}
			if probeRect, okP := tt.Find(tc.probe); !okP || probeRect.X+probeRect.W > frameRect.X+frameRect.W {
				t.Fatalf("%s/%s probe %q clipped or missing in iPhone 18 PM frame: frame=%v probe=%v", tc.section, tc.page, tc.probe, frameRect, probeRect)
			}
		}
	})

	t.Run("WeekCalendarSidebarZeroClip", func(t *testing.T) {
		weekdays := []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
		for _, vp := range [][2]float32{{1440, 900}, {1024, 768}} {
			tt := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Screens", Page: "WeekCalendar"})
			}, vp[0], vp[1], ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tt)
			tt.Frame()

			calNode, okC := tt.AccessByRole(ui.RoleTable, "Mini month calendar")
			if !okC {
				t.Fatalf("%gx%g: missing Mini month calendar", vp[0], vp[1])
			}
			if calNode.Bounds.W < 299 || calNode.Bounds.X+calNode.Bounds.W > vp[0] {
				t.Fatalf("%gx%g: Mini month calendar expected full ~300px width, got %+v", vp[0], vp[1], calNode.Bounds)
			}
			octBounds := calNode.Bounds
			assertHeaderSingleLine := func(monthTitle string) {
				titleRect, okTitle := tt.Find(monthTitle)
				prevRect, okPrev := tt.Find("Previous month")
				nextRect, okNext := tt.Find("Next month")
				if !okTitle || !okPrev || !okNext {
					t.Fatalf("%gx%g (%s): missing calendar header controls title=%v prev=%v next=%v", vp[0], vp[1], monthTitle, okTitle, okPrev, okNext)
				}
				var todayRect ui.Rect
				for _, info := range tt.AccessAll() {
					if info.Role == ui.RoleButton && info.Name == "Today" &&
						info.Bounds.X >= calNode.Bounds.X-0.5 && info.Bounds.X+info.Bounds.W <= calNode.Bounds.X+calNode.Bounds.W+0.5 &&
						info.Bounds.Y >= calNode.Bounds.Y && info.Bounds.Y <= calNode.Bounds.Y+80 {
						todayRect = info.Bounds
						break
					}
				}
				if todayRect.W < 45 {
					t.Fatalf("%gx%g (%s): Today button inside Mini month calendar missing or clipped: %+v (cal=%+v)", vp[0], vp[1], monthTitle, todayRect, calNode.Bounds)
				}
				for _, pair := range []struct {
					name string
					r    ui.Rect
				}{
					{monthTitle, titleRect},
					{"Previous month", prevRect},
					{"Today", todayRect},
					{"Next month", nextRect},
				} {
					if pair.r.X < calNode.Bounds.X+15 || pair.r.X+pair.r.W > calNode.Bounds.X+calNode.Bounds.W-15 {
						t.Fatalf("%gx%g (%s): header %q %+v encroaches calendar card padding %+v", vp[0], vp[1], monthTitle, pair.name, pair.r, calNode.Bounds)
					}
				}
				if math.Abs(float64(titleRect.Center().Y-todayRect.Center().Y)) > 2 ||
					titleRect.X+titleRect.W > prevRect.X+0.5 ||
					prevRect.X+prevRect.W > todayRect.X+0.5 ||
					todayRect.X+todayRect.W > nextRect.X+0.5 {
					t.Fatalf("%gx%g (%s): calendar header row misaligned/overlapping: title=%+v prev=%+v today=%+v next=%+v",
						vp[0], vp[1], monthTitle, titleRect, prevRect, todayRect, nextRect)
				}
			}
			assertHeaderSingleLine("October 2026")
			var prevColRight float32 = -1
			for _, wd := range weekdays {
				colNode, ok := tt.AccessByRole(ui.RoleColumnHeader, wd)
				if !ok {
					t.Fatalf("%gx%g: missing weekday header %q", vp[0], vp[1], wd)
				}
				if colNode.Bounds.W < 37 || colNode.Bounds.X+colNode.Bounds.W > calNode.Bounds.X+calNode.Bounds.W-15 {
					t.Fatalf("%gx%g: weekday %q %+v clipped/overflows calendar %+v", vp[0], vp[1], wd, colNode.Bounds, calNode.Bounds)
				}
				if prevColRight >= 0 && colNode.Bounds.X < prevColRight-0.5 {
					t.Fatalf("%gx%g: weekday %q %+v overlaps previous column right %.1f", vp[0], vp[1], wd, colNode.Bounds, prevColRight)
				}
				prevColRight = colNode.Bounds.X + colNode.Bounds.W
			}
			for _, dayName := range []string{"October 3, 2026", "October 10, 2026", "October 17, 2026", "October 31, 2026"} {
				btn, ok := tt.AccessByRole(ui.RoleButton, dayName)
				if !ok {
					t.Fatalf("%gx%g: missing Saturday/end day %q", vp[0], vp[1], dayName)
				}
				if btn.Bounds.W < 35 || math.Abs(float64(btn.Bounds.W-btn.Bounds.H)) > 1.0 ||
					btn.Bounds.X+btn.Bounds.W > calNode.Bounds.X+calNode.Bounds.W-15 {
					t.Fatalf("%gx%g: day %q %+v clipped/distorted in calendar %+v", vp[0], vp[1], dayName, btn.Bounds, calNode.Bounds)
				}
			}
			// Step to September 2026 and assert single-line header with zero vertical layout shift.
			if err := tt.Click("Previous month"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			sepCal, okSep := tt.AccessByRole(ui.RoleTable, "Mini month calendar")
			if !okSep {
				t.Fatalf("%gx%g: missing Mini month calendar after Previous month", vp[0], vp[1])
			}
			calNode = sepCal
			assertHeaderSingleLine("September 2026")
			if math.Abs(float64(sepCal.Bounds.W-octBounds.W)) > 0.5 || math.Abs(float64(sepCal.Bounds.H-octBounds.H)) > 0.5 {
				t.Fatalf("%gx%g: layout shift stepping Oct -> Sep: sep=%+v oct=%+v", vp[0], vp[1], sepCal.Bounds, octBounds)
			}
		}
	})

	t.Run("TeamAccessMembersTableZeroClip", func(t *testing.T) {
		for _, vp := range [][2]float32{{1440, 900}, {640, 900}} {
			tt := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "TeamAccess"})
			}, vp[0], vp[1], ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tt)
			tt.Frame()

			tblNode, okT := tt.AccessByRole(ui.RoleTable, "Team members")
			if !okT {
				t.Fatalf("%gx%g: missing Team members table", vp[0], vp[1])
			}
			if vp[0] < 700 {
				// Narrow viewport uses tableViewport horizontal ScrollArea; scroll right on the header so Actions is in view.
				if hdr, okH := tt.AccessByRole(ui.RoleColumnHeader, "Role"); okH {
					tt.Scroll(hdr.Bounds.Center(), 500, 0)
					tt.Advance(time.Second)
				}
			}
			roleCol, okRC := tt.AccessByRole(ui.RoleColumnHeader, "Role")
			statusCol, okSC := tt.AccessByRole(ui.RoleColumnHeader, "Status")
			actionsCol, okAC := tt.AccessByRole(ui.RoleColumnHeader, "Actions")
			if !okRC || !okSC || !okAC {
				t.Fatalf("%gx%g: missing column headers role=%v status=%v actions=%v", vp[0], vp[1], okRC, okSC, okAC)
			}

			for _, member := range []string{"Elena Rostova", "Marcus Chen", "Sora Takahashi", "Devon Brooks"} {
				sel, ok := tt.AccessByRole(ui.RolePopUpButton, "Role for "+member)
				if !ok {
					t.Fatalf("%gx%g: missing Role selector for %s", vp[0], vp[1], member)
				}
				if sel.Bounds.W < 110 || sel.Bounds.X < roleCol.Bounds.X+9.5 || sel.Bounds.X+sel.Bounds.W > roleCol.Bounds.X+roleCol.Bounds.W-9.5 {
					t.Fatalf("%gx%g: Role selector for %s %+v clipped or missing cell padding in Role column %+v", vp[0], vp[1], member, sel.Bounds, roleCol.Bounds)
				}
				if sel.Bounds.X+sel.Bounds.W > statusCol.Bounds.X+0.5 {
					t.Fatalf("%gx%g: Role selector for %s %+v overlaps Status column %+v", vp[0], vp[1], member, sel.Bounds, statusCol.Bounds)
				}
			}

			resend, okR := tt.AccessByRole(ui.RoleButton, "Resend Devon Brooks")
			if !okR {
				t.Fatalf("%gx%g: missing Resend Devon Brooks button", vp[0], vp[1])
			}
			var removeButtons []ui.AccessInfo
			for _, info := range tt.AccessAll() {
				if info.Role == ui.RoleButton && info.Name == "Remove" &&
					info.Bounds.Y >= tblNode.Bounds.Y && info.Bounds.Y+info.Bounds.H <= tblNode.Bounds.Y+tblNode.Bounds.H+0.5 {
					removeButtons = append(removeButtons, info)
				}
			}
			if len(removeButtons) != 3 {
				t.Fatalf("%gx%g: expected 3 Remove buttons in Team members table, got %d", vp[0], vp[1], len(removeButtons))
			}
			// Align: End row must have slack on the left (>= 10px cell pad + > 0.5px slack) so right edge is never clipped.
			if resend.Bounds.W < 58 || resend.Bounds.X <= actionsCol.Bounds.X+10.5 || resend.Bounds.X+resend.Bounds.W > actionsCol.Bounds.X+actionsCol.Bounds.W-9.5 {
				t.Fatalf("%gx%g: Resend button %+v clipped in Actions %+v", vp[0], vp[1], resend.Bounds, actionsCol.Bounds)
			}
			matchedInvitedRemove := false
			for _, rem := range removeButtons {
				if rem.Bounds.W < 64 || rem.Bounds.X <= actionsCol.Bounds.X+10.5 ||
					rem.Bounds.X+rem.Bounds.W > actionsCol.Bounds.X+actionsCol.Bounds.W-9.5 ||
					rem.Bounds.X+rem.Bounds.W > tblNode.Bounds.X+tblNode.Bounds.W+0.5 {
					t.Fatalf("%gx%g: Remove button %+v clipped outside Actions %+v / table %+v", vp[0], vp[1], rem.Bounds, actionsCol.Bounds, tblNode.Bounds)
				}
				if math.Abs(float64(rem.Bounds.Center().Y-resend.Bounds.Center().Y)) < 6 {
					matchedInvitedRemove = true
					if resend.Bounds.X+resend.Bounds.W > rem.Bounds.X+0.5 {
						t.Fatalf("%gx%g: Resend %+v overlaps Remove %+v", vp[0], vp[1], resend.Bounds, rem.Bounds)
					}
				}
			}
			if !matchedInvitedRemove {
				t.Fatalf("%gx%g: could not match Remove button on Invited row with Resend %+v", vp[0], vp[1], resend.Bounds)
			}
		}
	})

	t.Run("SiblingCalendarsAndTablesZeroClip", func(t *testing.T) {
		// 1. Standalone Calendar and RangeCalendar on mobile 390px viewport.
		for _, page := range []string{"Calendar", "RangeCalendar"} {
			tt := ui.NewTesterWith(func() {
				gallery.ViewWith(gallery.Options{Section: "Components", Page: page})
			}, 390, 844, ui.TesterOptions{ReduceMotion: true})
			checkRetained(t, tt)
			tt.Frame()
			for _, wd := range []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"} {
				colNode, ok := tt.AccessByRole(ui.RoleColumnHeader, wd)
				if !ok || colNode.Bounds.W <= 0 || colNode.Bounds.X+colNode.Bounds.W > 390 {
					t.Fatalf("%s at 390px: weekday %q out of bounds: ok=%v bounds=%+v", page, wd, ok, colNode.Bounds)
				}
			}
		}

		// 2. EnvSecretsManager table actions (Show + Copy/Copied + Delete).
		envTT := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "EnvSecretsManager"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, envTT)
		envTT.Frame()
		assertEnvActions := func(phase string, minCount int) {
			envTbl, okET := envTT.AccessByRole(ui.RoleTable, "Environment variables table")
			envAct, okEA := envTT.AccessByRole(ui.RoleColumnHeader, "Actions")
			if !okET || !okEA {
				t.Fatalf("EnvSecretsManager (%s) missing table=%v or Actions=%v", phase, okET, okEA)
			}
			checked := 0
			for _, info := range envTT.AccessAll() {
				if info.Role == ui.RoleButton && info.Bounds.Y >= envTbl.Bounds.Y && info.Bounds.Y+info.Bounds.H <= envTbl.Bounds.Y+envTbl.Bounds.H+0.5 {
					checked++
					if info.Bounds.W < 36 || info.Bounds.X <= envAct.Bounds.X+10.5 || info.Bounds.X+info.Bounds.W > envAct.Bounds.X+envAct.Bounds.W-9.5 {
						t.Fatalf("EnvSecretsManager (%s) action %q %+v clipped in Actions %+v", phase, info.Name, info.Bounds, envAct.Bounds)
					}
				}
			}
			if checked < minCount {
				t.Fatalf("EnvSecretsManager (%s): expected >= %d action buttons checked, got %d", phase, minCount, checked)
			}
		}
		assertEnvActions("Copy", 9)
		if err := envTT.Click("Copy"); err != nil {
			t.Fatal(err)
		}
		envTT.Frame()
		if !envTT.HasText("Copied") {
			t.Fatalf("EnvSecretsManager: Copy button did not transition to Copied: %v", envTT.Texts())
		}
		assertEnvActions("Copied", 9)

		// 3. MarketTerminal Positions & Orders action buttons.
		portTT := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Screens", Page: "MarketTerminal"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, portTT)
		portTT.Frame()
		clickInStage(t, portTT, "Positions")
		portTT.Frame()
		posTbl, okPT := portTT.AccessByRole(ui.RoleTable, "Portfolio positions")
		posAct, okPA := portTT.AccessByRole(ui.RoleColumnHeader, "Action")
		if !okPT || !okPA {
			t.Fatalf("MarketTerminal missing Positions table=%v or Action=%v", okPT, okPA)
		}
		posChecked := 0
		for _, info := range portTT.AccessAll() {
			if info.Role == ui.RoleButton && strings.HasPrefix(info.Name, "Trade ") &&
				info.Bounds.Y >= posTbl.Bounds.Y && info.Bounds.Y+info.Bounds.H <= posTbl.Bounds.Y+posTbl.Bounds.H+0.5 {
				posChecked++
				if info.Bounds.W < 58 || info.Bounds.X <= posAct.Bounds.X+10.5 || info.Bounds.X+info.Bounds.W > posAct.Bounds.X+posAct.Bounds.W-9.5 {
					t.Fatalf("MarketTerminal action %q %+v clipped in Action %+v", info.Name, info.Bounds, posAct.Bounds)
				}
			}
		}
		if posChecked == 0 {
			t.Fatal("MarketTerminal Positions: checked 0 Trade buttons")
		}
		clickInStage(t, portTT, "Orders")
		portTT.Frame()
		ordTbl, okOT := portTT.AccessByRole(ui.RoleTable, "Orders ledger")
		ordAct, okOA := portTT.AccessByRole(ui.RoleColumnHeader, "Actions")
		if !okOT || !okOA {
			t.Fatalf("MarketTerminal missing Orders table=%v or Actions=%v", okOT, okOA)
		}
		ordChecked := 0
		for _, info := range portTT.AccessAll() {
			if info.Role == ui.RoleButton && (strings.HasPrefix(info.Name, "Fill ") || strings.HasPrefix(info.Name, "Cancel ")) &&
				info.Bounds.Y >= ordTbl.Bounds.Y && info.Bounds.Y+info.Bounds.H <= ordTbl.Bounds.Y+ordTbl.Bounds.H+0.5 {
				ordChecked++
				if info.Bounds.W < 40 || info.Bounds.X <= ordAct.Bounds.X+10.5 || info.Bounds.X+info.Bounds.W > ordAct.Bounds.X+ordAct.Bounds.W-9.5 {
					t.Fatalf("MarketTerminal action %q %+v clipped in Actions %+v", info.Name, info.Bounds, ordAct.Bounds)
				}
			}
		}
		if ordChecked == 0 {
			t.Fatal("MarketTerminal Orders: checked 0 Fill/Cancel buttons")
		}

		// 4. PlanBilling Recent invoices Receipt Download buttons.
		billTT := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "PlanBilling"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, billTT)
		billTT.Frame()
		billTbl, okBT := scrollStageTableIntoView(t, billTT, "Recent invoices", 170)
		billRec, okBR := billTT.AccessByRole(ui.RoleColumnHeader, "Receipt")
		if !okBT || !okBR {
			t.Fatalf("PlanBilling missing Recent invoices=%v or Receipt=%v", okBT, okBR)
		}
		billChecked := 0
		for _, info := range billTT.AccessAll() {
			if info.Role == ui.RoleButton && strings.HasPrefix(info.Name, "Receipt ") &&
				info.Bounds.Y >= billTbl.Bounds.Y && info.Bounds.Y+info.Bounds.H <= billTbl.Bounds.Y+billTbl.Bounds.H+0.5 {
				billChecked++
				if info.Bounds.W < 74 || info.Bounds.X <= billRec.Bounds.X+10.5 || info.Bounds.X+info.Bounds.W > billRec.Bounds.X+billRec.Bounds.W-9.5 {
					t.Fatalf("PlanBilling button %q %+v clipped in Receipt %+v", info.Name, info.Bounds, billRec.Bounds)
				}
			}
		}
		if billChecked == 0 {
			t.Fatal("PlanBilling: checked 0 Receipt buttons")
		}

		// 5. AccountHealth directory Action Review buttons.
		ahTT := ui.NewTesterWith(func() {
			gallery.ViewWith(gallery.Options{Section: "Blocks", Page: "AccountHealth"})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		checkRetained(t, ahTT)
		ahTT.Frame()
		ahTbl, okAT := scrollStageTableIntoView(t, ahTT, "Account health directory", 240)
		ahAct, okAA := ahTT.AccessByRole(ui.RoleColumnHeader, "Action")
		if !okAT || !okAA {
			t.Fatalf("AccountHealth missing table=%v or Action=%v", okAT, okAA)
		}
		ahChecked := 0
		for _, info := range ahTT.AccessAll() {
			if info.Role == ui.RoleButton && strings.HasPrefix(info.Name, "Review ") &&
				info.Bounds.Y >= ahTbl.Bounds.Y && info.Bounds.Y+info.Bounds.H <= ahTbl.Bounds.Y+ahTbl.Bounds.H+0.5 {
				ahChecked++
				if info.Bounds.W < 58 || info.Bounds.X <= ahAct.Bounds.X+10.5 || info.Bounds.X+info.Bounds.W > ahAct.Bounds.X+ahAct.Bounds.W-9.5 {
					t.Fatalf("AccountHealth button %q %+v clipped in Action %+v", info.Name, info.Bounds, ahAct.Bounds)
				}
			}
		}
		if ahChecked == 0 {
			t.Fatal("AccountHealth: checked 0 Review buttons")
		}
	})
}
