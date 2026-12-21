//go:build !js || !wasm

package gallery

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func newTestGalleryState(t *testing.T) *galleryState {
	t.Helper()
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, t.TempDir())
	}
	return &galleryState{
		catalog:       buildCatalog(),
		activeSection: ui.NewSignal("Icons"),
		iconScope:     ui.NewSignal(""),
		iconID:        ui.NewSignal(""),
		iconQuery:     ui.NewSignal(""),
		iconGroup:     ui.NewSignal(""),
		stack:         newStackServices(stackServicesOptions{memoryPrefs: true}),
	}
}

func mountIconStudioTester(t *testing.T, width, height float32) (*ui.Tester, *galleryState) {
	t.Helper()
	gs := newTestGalleryState(t)
	tt := ui.NewTesterWith(func() {
		store := desktopIcons.openStore()
		semantic := ui.NewSignal((*semanticIndex)(nil))
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			renderIconGrid(gs, desktopIcons, store, semantic)
		})
	}, width, height, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(tt.Close)
	for range 4 {
		tt.Frame()
	}
	return tt, gs
}

func settleTester(tt *ui.Tester) {
	for range 4 {
		tt.Frame()
	}
}

func TestIconSelectionGridCompactList(t *testing.T) {
	tt, _ := mountIconStudioTester(t, 1440, 900)

	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
	}
	requireSelected := func(name string, want bool) {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleListItem, name)
		if !ok {
			t.Fatalf("missing list item %q", name)
		}
		if info.Selected != want {
			t.Fatalf("%s Selected = %v, want %v", name, info.Selected, want)
		}
	}

	for _, view := range []string{"Grid", "Compact", "List"} {
		click(view)
		click("Select multiple")
		if gridRect, ok := tt.Find("Lucide icon grid"); ok {
			tt.Scroll(gridRect.Center(), 0, -400)
			settleTester(tt)
		}
		if !tt.HasText("Add 0 to Bag") {
			t.Fatalf("%s: expected Add 0 to Bag", view)
		}

		// Plain click selects one item.
		click("AArrowDown")
		if !tt.HasText("Add 1 to Bag") {
			t.Fatalf("%s: click did not select 1 item", view)
		}
		requireSelected("AArrowDown", true)

		// Cmd+click toggles additional item on and off.
		rThird, ok := tt.Find("ALargeSmall")
		if !ok {
			t.Fatalf("%s: missing ALargeSmall", view)
		}
		tt.Press(rThird.Center(), ui.Cmd)
		tt.Release(rThird.Center())
		settleTester(tt)
		if !tt.HasText("Add 2 to Bag") {
			t.Fatalf("%s: Cmd+click did not toggle ALargeSmall on", view)
		}
		requireSelected("AArrowDown", true)
		requireSelected("ALargeSmall", true)

		rFirst, ok := tt.Find("AArrowDown")
		if !ok {
			t.Fatalf("%s: missing AArrowDown", view)
		}
		tt.Press(rFirst.Center(), ui.Cmd)
		tt.Release(rFirst.Center())
		settleTester(tt)
		if !tt.HasText("Add 1 to Bag") {
			t.Fatalf("%s: Cmd+click did not toggle AArrowDown off", view)
		}
		requireSelected("AArrowDown", false)
		requireSelected("ALargeSmall", true)

		// Plain click resets anchor, Shift+click selects contiguous range.
		click("AArrowDown")
		rThird, _ = tt.Find("ALargeSmall")
		tt.Press(rThird.Center(), ui.Shift)
		tt.Release(rThird.Center())
		settleTester(tt)
		if !tt.HasText("Add 3 to Bag") {
			t.Fatalf("%s: Shift+click did not select 3 items", view)
		}
		requireSelected("AArrowDown", true)
		requireSelected("AArrowUp", true)
		requireSelected("ALargeSmall", true)

		// Cmd+A selects all visible items.
		tt.Key(ui.Cmd, ui.KeyA)
		settleTester(tt)
		if !tt.HasText("Add 2174 to Bag") {
			t.Fatalf("%s: Cmd+A did not select all 2174 icons", view)
		}

		// Escape clears multi-select mode and selection.
		tt.Key(0, ui.KeyEscape)
		settleTester(tt)
		if tt.HasText("Add 2174 to Bag") {
			t.Fatalf("%s: Escape did not leave Select multiple mode", view)
		}
		click("Select multiple")
		if !tt.HasText("Add 0 to Bag") {
			t.Fatalf("%s: selection was not cleared on re-entry", view)
		}
		click("Select multiple")
	}

	// Single keyboard owner: one arrow step moves by exactly 1 item in Grid and List.
	click("Grid")
	click("AArrowDown")
	tt.Key(0, ui.KeyEscape)
	settleTester(tt)
	tt.Key(ui.Cmd, ui.KeyC)
	settleTester(tt)
	if got := tt.Clipboard(); got != "lucide.AArrowDown()" {
		t.Fatalf("copied %q, want lucide.AArrowDown()", got)
	}
	tt.Key(0, ui.KeyRight)
	settleTester(tt)
	tt.Key(ui.Cmd, ui.KeyC)
	settleTester(tt)
	if got := tt.Clipboard(); got != "lucide.AArrowUp()" {
		t.Fatalf("single Right key copied %q, want lucide.AArrowUp() (double-consume check)", got)
	}

	click("List")
	click("AArrowUp")
	tt.Key(0, ui.KeyEscape)
	settleTester(tt)
	tt.SetClipboard("sentinel")
	tt.Key(0, ui.KeyDown)
	settleTester(tt)
	tt.Key(ui.Cmd, ui.KeyC)
	settleTester(tt)
	if got := tt.Clipboard(); got != "lucide.ALargeSmall()" {
		t.Fatalf("single Down key in List copied %q, want lucide.ALargeSmall()", got)
	}

	// Switching Grid -> Compact -> List while in Select multiple preserves selection.
	click("Grid")
	click("Select multiple")
	click("AArrowDown")
	rThird, _ := tt.Find("ALargeSmall")
	tt.Press(rThird.Center(), ui.Shift)
	tt.Release(rThird.Center())
	settleTester(tt)
	for _, view := range []string{"Compact", "List"} {
		click(view)
		if !tt.HasText("Add 3 to Bag") {
			t.Fatalf("switching to %s lost selection", view)
		}
	}

	tt.Advance(5 * time.Second)
	assertCleanDiagnostics(t, tt)
}

func TestIconSelectionPhoneTapToggle(t *testing.T) {
	tt, _ := mountIconStudioTester(t, 320, 720)

	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
	}

	click("Select multiple")
	click("AArrowDown")
	click("AArrowUp")
	if !tt.HasText("Add 2 to Bag") {
		t.Fatal("phone tap did not toggle second item on")
	}
	// Tap first item again to toggle it off without affecting the second.
	click("AArrowDown")
	if !tt.HasText("Add 1 to Bag") {
		t.Fatal("phone tap did not toggle first item off")
	}
	aDown, ok1 := tt.AccessByRole(ui.RoleListItem, "AArrowDown")
	aUp, ok2 := tt.AccessByRole(ui.RoleListItem, "AArrowUp")
	if !ok1 || !ok2 || aDown.Selected || !aUp.Selected {
		t.Fatalf("unexpected phone tap selection state: down=%v up=%v", aDown.Selected, aUp.Selected)
	}
	tt.Advance(5 * time.Second)
	assertCleanDiagnostics(t, tt)
}

func TestIconSelectionRepairClearCopyAndGhostFocus(t *testing.T) {
	tt, gs := mountIconStudioTester(t, 1440, 900)

	// Filter to "mail", click Mail, close inspector so grid holds keyboard focus on "mail".
	gs.iconQuery.Set("mail")
	settleTester(tt)
	if err := tt.Click("Mail"); err != nil {
		t.Fatal(err)
	}
	settleTester(tt)
	tt.Key(0, ui.KeyEscape)
	settleTester(tt)
	tt.Key(ui.Cmd, ui.KeyC)
	settleTester(tt)
	if got := tt.Clipboard(); got != "lucide.Mail()" {
		t.Fatalf("copied %q, want lucide.Mail()", got)
	}

	// Filter out "mail" while grid keeps focus: RepairClear clears FocusSignal so Cmd+C cannot copy vanished icon.
	tt.SetClipboard("sentinel")
	gs.iconQuery.Set("arrow-right")
	settleTester(tt)
	tt.Key(ui.Cmd, ui.KeyC)
	settleTester(tt)
	if got := tt.Clipboard(); got != "sentinel" {
		t.Fatalf("Cmd+C copied filtered-out icon %q after RepairClear", got)
	}

	// Filter to empty results, then restore "mail": previously focused icon must NOT regain ghost focus.
	gs.iconQuery.Set("no-such-icon-xyz")
	settleTester(tt)
	if !tt.HasText("No matching icons") {
		t.Fatal("expected empty state")
	}
	gs.iconQuery.Set("mail")
	settleTester(tt)
	mailItem, ok := tt.AccessByRole(ui.RoleListItem, "Mail")
	if !ok {
		t.Fatal("Mail missing after clearing filter")
	}
	if mailItem.Selected {
		t.Fatal("reappearing previously focused icon regained ghost highlight")
	}
	tt.Key(ui.Cmd, ui.KeyC)
	settleTester(tt)
	if got := tt.Clipboard(); got != "sentinel" {
		t.Fatalf("Cmd+C copied reappearing icon without refocusing: %q", got)
	}

	// Clicking the restored icon focuses and allows Cmd+C again.
	if err := tt.Click("Mail"); err != nil {
		t.Fatal(err)
	}
	settleTester(tt)
	tt.Key(ui.Cmd, ui.KeyC)
	settleTester(tt)
	if got := tt.Clipboard(); got != "lucide.Mail()" {
		t.Fatalf("clicking restored icon failed to copy: %q", got)
	}

	// Let toast auto-dismiss timers finish before checking leaked timers.
	tt.Advance(5 * time.Second)
	tt.Advance(5 * time.Second)
	assertCleanDiagnostics(t, tt)
}

func TestIconSelectionFilterAndCollectionClear(t *testing.T) {
	isolateAssetCache(t)
	oldRemote := remote.get
	defer func() { remote.get = oldRemote }()
	body := []byte(`{"prefix":"tabler","icons":{"home":{"body":"<path d='M0 0'/>"},"star":{"body":"<path d='M1 1'/>"}}}`)
	remote.get = func(_ context.Context, _ string, _ int) (webResponse, error) {
		return webResponse{status: 200, body: body}, nil
	}
	synctest.Test(t, func(t *testing.T) {
		if err := cacheWrite("tabler", cacheBytes(body, time.Now())); err != nil {
			t.Fatal(err)
		}
		gs := newTestGalleryState(t)
		tt := ui.NewTesterWith(func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				gs.initIconStore()
				iconWorkspace(gs, desktopIcons)
			})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		settleTester(tt)

		if err := tt.Click("Select multiple"); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
		if err := tt.Click("AArrowDown"); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
		if !tt.HasText("Add 1 to Bag") {
			t.Fatal("expected 1 selected before filter change")
		}

		// Category filter change clears selection even when switching to Arrows.
		gs.iconGroup.Set("arrows")
		settleTester(tt)
		if !tt.HasText("Add 0 to Bag") {
			t.Fatal("category filter change did not clear selection")
		}

		// Select in Arrows, then switch scope to Favorites -> clears selection.
		if err := tt.Click("ArrowDown"); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
		if !tt.HasText("Add 1 to Bag") {
			t.Fatal("expected 1 selected in Arrows")
		}
		if err := tt.Click("Filter Favorites"); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
		if !tt.HasText("Add 0 to Bag") {
			t.Fatal("scope switch did not clear selection")
		}

		// Switch back to All, select an item, then switch collection to tabler.
		if err := tt.Click("Filter All"); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
		if err := tt.Click("AArrowDown"); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
		gs.iconScope.Set("tabler")
		synctest.Wait()
		settleTester(tt)
		synctest.Wait()
		settleTester(tt)
		if _, ok := tt.Find("home"); !ok {
			t.Fatalf("cached tabler collection did not render; texts=%v", tt.Texts()[:min(len(tt.Texts()), 25)])
		}
		if err := tt.Click("Select multiple"); err != nil {
			t.Fatal(err)
		}
		settleTester(tt)
		if !tt.HasText("Add 0 to Bag") {
			t.Fatal("new collection did not start with 0 selected")
		}

		// Settle any pending semantic debounce timers from iconWorkspace before closing.
		tt.Advance(300 * time.Millisecond)
		synctest.Wait()
		tt.Advance(5 * time.Second)
		assertCleanDiagnostics(t, tt)
	})
}

func TestIconSelectionModelIntegrationContract(t *testing.T) {
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, t.TempDir())
	}
	items := []iconcatalog.Item{
		{ID: "", Name: "Empty key", SVG: lucide.Plus},
		{ID: "alpha", Name: "Alpha", SVG: lucide.Plus},
		{ID: "beta", Name: "Beta", SVG: lucide.Plus},
		{ID: "gamma", Name: "Gamma", SVG: lucide.Plus},
	}
	c := newIndex(items, "lucide", "", "")
	var v *iconStudio
	var query *ui.Signal[string]
	var checkState selection.CheckState

	tt := ui.NewTesterWith(func() {
		query = ui.NewSignal("")
		g := &galleryState{
			iconID:    ui.NewSignal(""),
			iconQuery: query,
			iconGroup: ui.NewSignal(""),
			iconScope: ui.NewSignal(""),
			stack:     newStackServices(stackServicesOptions{memoryPrefs: true}),
		}
		v = &iconStudio{
			iconIndex: c,
			iconStore: c.openStore(),
			state:     g,
			window:    ui.Current(),
			tokens:    kit.CurrentTokens(),
			scope:     ui.NewSignal("All"),
			panel:     ui.NewSignal(browseIcons),
			sel: selection.New[string](selection.Options{
				Mode:        selection.Multiple,
				Prune:       selection.PruneMissing,
				FocusRepair: selection.RepairClear,
			}),
			size:       ui.NewSignal(24.0),
			zoom:       ui.NewSignal(112.0),
			stroke:     ui.NewSignal("2"),
			color:      ui.NewSignal(s.Color{}),
			background: ui.NewSignal("Checkerboard"),
			edits:      ui.NewSignal(0),
		}
		v.results = ui.NewMemoFunc(func() iconResults {
			return c.filter(g.iconQuery.Get(), "", nil)
		}, nil)
		synced := false
		ui.WatchFunc(func() []string { return v.results.Get().ids }, func(ids, _ []string) {
			if synced {
				v.sel.Clear()
			}
			synced = true
			v.sel.Sync(ids)
		}, slices.Equal)
		ui.Watch(v.sel.CheckState, func(st, _ selection.CheckState) {
			checkState = st
		})
		v.browser()
	}, 480, 320, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()

	for _, view := range []string{"List", "Grid"} {
		v.view.Set(view)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleListItem, "Empty key"); !ok || info.Selected {
			t.Fatalf("%s unfocused empty key: present=%v selected=%v", view, ok, info.Selected)
		}
	}
	v.panel.Set(selectIcons)
	tt.Frame()
	if checkState != selection.Unchecked {
		t.Fatalf("initial CheckState = %v, want Unchecked", checkState)
	}
	v.sel.Click("alpha", 0)
	tt.Frame()
	if checkState != selection.Indeterminate {
		t.Fatalf("after Click(alpha), CheckState = %v, want Indeterminate", checkState)
	}
	v.sel.Toggle("gamma")
	tt.Frame()
	if got := v.sel.SelectedInOrder(); !slices.Equal(got, []string{"alpha", "gamma"}) {
		t.Fatalf("SelectedInOrder = %v, want [alpha gamma]", got)
	}
	v.sel.SelectAll()
	tt.Frame()
	if checkState != selection.Checked {
		t.Fatalf("after SelectAll, CheckState = %v, want Checked", checkState)
	}

	// Filter out "gamma" while "gamma" is focused -> RepairClear resets FocusSignal to "".
	query.Set("alpha")
	tt.Frame()
	if k, ok := v.sel.Focused(); ok || k != "" || v.sel.FocusSignal().Peek() != "" {
		t.Fatalf("after filter out, Focused=(%q,%v) FocusSignal=%q", k, ok, v.sel.FocusSignal().Peek())
	}
	if checkState != selection.Unchecked || v.sel.Count() != 0 {
		t.Fatalf("after filter change, CheckState=%v Count=%d", checkState, v.sel.Count())
	}

	// Restore full list -> no ghost focus on "gamma".
	query.Set("")
	tt.Frame()
	if k, ok := v.sel.Focused(); ok || k != "" || v.sel.IsFocused("gamma") {
		t.Fatalf("after restore, ghost focus=(%q,%v)", k, ok)
	}

	tt.Advance(5 * time.Second)
	assertCleanDiagnostics(t, tt)
}
