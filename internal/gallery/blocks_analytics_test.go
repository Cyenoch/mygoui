package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func checkAnalyticsRetained(t *testing.T, tt *ui.Tester, wantRemakes int) {
	t.Helper()
	t.Cleanup(tt.Close)
	t.Cleanup(func() {
		for name, diags := range map[string][]string{
			"Untracked":     tt.Untracked(),
			"OwnedWrites":   tt.OwnedWrites(),
			"StaticEffects": tt.StaticEffects(),
			"DisposedMemos": tt.DisposedMemos(),
		} {
			if len(diags) != 0 {
				t.Errorf("%s: %v", name, diags)
			}
		}
		var remakes int
		for _, remake := range tt.Remakes() {
			if remake.Remade() {
				remakes += remake.Runs
			}
		}
		if remakes != wantRemakes {
			t.Errorf("got %d remakes for %d column changes: %v", remakes, wantRemakes, tt.Remakes())
		}
	})
}

func clickAnalyticsControl(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if r, ok := tt.Find(label); ok {
		if r.Y < 56 {
			for range 6 {
				tt.Scroll(ui.Point{X: 720, Y: 450}, 0, -240)
				tt.Frame()
				if r2, ok2 := tt.Find(label); ok2 && r2.Y >= 56 {
					break
				}
			}
		} else if r.Y+r.H > 840 {
			for range 6 {
				tt.Scroll(ui.Point{X: 720, Y: 450}, 0, 240)
				tt.Frame()
				if r2, ok2 := tt.Find(label); ok2 && r2.Y+r2.H <= 840 {
					break
				}
			}
		}
	}
	if err := tt.Click(label); err == nil {
		return
	}
	for _, dy := range []float32{240, 240, 240, -480, -480, -480} {
		tt.Scroll(ui.Point{X: 720, Y: 450}, 0, dy)
		tt.Frame()
		if err := tt.Click(label); err == nil {
			return
		}
	}
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func scrollAccountHeaderIntoView(t *testing.T, tt *ui.Tester, scrollAt ui.Point) ui.AccessInfo {
	t.Helper()
	for range 8 {
		if h, ok := tt.AccessByRole(ui.RoleColumnHeader, "Account"); ok && h.Bounds.W > 0 && h.Bounds.H >= 20 {
			return h
		}
		tt.Scroll(scrollAt, 0, 240)
		tt.Frame()
	}
	h, ok := tt.AccessByRole(ui.RoleColumnHeader, "Account")
	if !ok {
		t.Fatal("missing Account column header")
	}
	return h
}

func TestAccountHealthFlexWidthAndResponsive(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		ViewWith(Options{Section: "Blocks", Page: "AccountHealth"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkAnalyticsRetained(t, tt, 0)
	tt.Frame()

	acct1440 := scrollAccountHeaderIntoView(t, tt, ui.Point{X: 720, Y: 450})

	tt.Resize(1024, 900)
	tt.Frame()
	acct1024 := scrollAccountHeaderIntoView(t, tt, ui.Point{X: 600, Y: 450})
	if acct1440.Bounds.W <= acct1024.Bounds.W || acct1024.Bounds.W <= 150 {
		t.Fatalf("expected Account flex width to expand across viewports: 1024=%v, 1440=%v",
			acct1024.Bounds.W, acct1440.Bounds.W)
	}

	tt.Resize(390, 844)
	tt.Frame()
	acct390 := scrollAccountHeaderIntoView(t, tt, ui.Point{X: 195, Y: 422})
	tbl390, okTbl := tt.AccessByRole(ui.RoleTable, "Account health directory")
	if !okTbl {
		t.Fatalf("missing table at 390")
	}
	if acct390.Bounds.W < 150 {
		t.Fatalf("Account column collapsed below MinWidth 150 at 390px: %+v (tbl=%+v)", acct390.Bounds, tbl390.Bounds)
	}
	if tbl390.Bounds.X < 0 || tbl390.Bounds.X+tbl390.Bounds.W > 390.5 {
		t.Fatalf("Account health table overflows 390px viewport: %+v", tbl390.Bounds)
	}
}

func TestAccountHealthSortFilterFacetSelectAndPagination(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		ViewWith(Options{Section: "Blocks", Page: "AccountHealth"})
	}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	checkAnalyticsRetained(t, tt, 4) // Hide, show, pin, unpin.
	tt.Frame()

	// 1. Controlled pagination: 4 per page, 6 total -> 2 pages.
	if !tt.HasExactText("Showing 1–4 of 6") || !tt.HasExactText("Northstar Labs") || tt.HasExactText("Boreal Analytics") {
		t.Fatalf("unexpected initial page 1 state: %v", tt.Texts())
	}
	clickAnalyticsControl(t, tt, "Page 2")
	tt.Frame()
	if !tt.HasExactText("Showing 5–6 of 6") || !tt.HasExactText("Boreal Analytics") || tt.HasExactText("Northstar Labs") {
		t.Fatalf("unexpected page 2 state: %v", tt.Texts())
	}
	clickAnalyticsControl(t, tt, "Page 1")
	tt.Frame()

	// 2. Row selection (SelectPage & SelectFiltered).
	clickAnalyticsControl(t, tt, "Select page")
	tt.Frame()
	if !tt.HasExactText("4 selected") || !tt.HasExactText("Clear page") {
		t.Fatalf("Select page failed: %v", tt.Texts())
	}
	clickAnalyticsControl(t, tt, "Select matching")
	tt.Frame()
	if !tt.HasExactText("6 selected") || !tt.HasExactText("Deselect matching") {
		t.Fatalf("Select matching failed: %v", tt.Texts())
	}
	clickAnalyticsControl(t, tt, "Deselect matching")
	tt.Frame()
	if !tt.HasExactText("No accounts selected") {
		t.Fatalf("Deselect matching failed: %v", tt.Texts())
	}

	// 3. Faceting + Filter chips.
	clickAnalyticsControl(t, tt, "Facet Health: At risk")
	tt.Frame()
	if !tt.HasExactText("2 shown") || !tt.HasExactText("Helios Robotics") || !tt.HasExactText("Cinder AI") || tt.HasExactText("Northstar Labs") {
		t.Fatalf("At risk facet filter failed: %v", tt.Texts())
	}
	// Plan facets update with active Health filter: 1 Enterprise + 1 Starter + 0 Growth.
	if !tt.HasExactText("Enterprise · 1") || !tt.HasExactText("Starter · 1") || !tt.HasExactText("Growth · 0") {
		t.Fatalf("Plan facets did not react to Health filter: %v", tt.Texts())
	}
	clickAnalyticsControl(t, tt, "Facet Health: At risk")
	tt.Frame()
	if !tt.HasExactText("6 shown") {
		t.Fatalf("clearing facet chip failed: %v", tt.Texts())
	}

	// 4. Cross-field global search (Name, Plan, Health) + empty state.
	clickAnalyticsControl(t, tt, "Filter accounts")
	tt.Type("Critical")
	tt.Frame()
	if !tt.HasExactText("1 shown") || !tt.HasExactText("Vesper Media") {
		t.Fatalf("global search for Health 'Critical' failed: %v", tt.Texts())
	}
	for range len("Critical") {
		tt.Key(0, ui.KeyBackspace)
	}
	tt.Type("Enterprise")
	tt.Frame()
	if !tt.HasExactText("3 shown") || !tt.HasExactText("Boreal Analytics") || tt.HasExactText("Vesper Media") {
		t.Fatalf("global search for Plan 'Enterprise' failed: %v", tt.Texts())
	}
	tt.Type(" boreal")
	tt.Frame()
	if !tt.HasExactText("1 shown") || !tt.HasExactText("Boreal Analytics") {
		t.Fatalf("search across Plan and Account failed: %v", tt.Texts())
	}
	tt.Type("zzz")
	tt.Frame()
	if !tt.HasExactText("No matching accounts") || !tt.HasExactText("0 accounts") {
		t.Fatalf("empty search state missing: %v", tt.Texts())
	}
	clickAnalyticsControl(t, tt, "Clear filters")
	tt.Frame()
	if !tt.HasExactText("6 shown") || !tt.HasExactText("Showing 1–4 of 6") {
		t.Fatalf("Clear filters did not restore table: %v", tt.Texts())
	}

	// 5. Sorting by Account ascending then descending.
	acctHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Account")
	if !ok {
		t.Fatal("missing Account header")
	}
	tt.ClickAt(acctHdr.Bounds.Center())
	tt.Frame()
	if !tt.HasExactText("Boreal Analytics") || tt.HasExactText("Northstar Labs") {
		t.Fatalf("ascending sort by Account did not bring Boreal Analytics to page 1: %v", tt.Texts())
	}
	tt.ClickAt(acctHdr.Bounds.Center())
	tt.Frame()
	if !tt.HasExactText("Vesper Media") || !tt.HasExactText("Northstar Labs") || tt.HasExactText("Boreal Analytics") {
		t.Fatalf("descending sort by Account did not bring Vesper Media/Northstar Labs to page 1: %v", tt.Texts())
	}

	// 6. Typed ColumnRef layout controls (SetVisible & SetPin).
	clickAnalyticsControl(t, tt, "Hide renewal")
	tt.Frame()
	if _, hasRenewal := tt.AccessByRole(ui.RoleColumnHeader, "Renewal"); hasRenewal {
		t.Fatal("Renewal header still present after Hide renewal")
	}
	clickAnalyticsControl(t, tt, "Show renewal")
	tt.Frame()
	if _, hasRenewal := tt.AccessByRole(ui.RoleColumnHeader, "Renewal"); !hasRenewal {
		t.Fatal("Renewal header missing after Show renewal")
	}

	clickAnalyticsControl(t, tt, "Pin account")
	tt.Frame()
	pinnedHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Account")
	if !ok || pinnedHdr.Bounds.W != 150 {
		t.Fatalf("expected pinned Account width 150, got ok=%v bounds=%+v", ok, pinnedHdr.Bounds)
	}
	clickAnalyticsControl(t, tt, "Unpin account")
	tt.Frame()
	unpinnedHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Account")
	if !ok || unpinnedHdr.Bounds.W <= 150 {
		t.Fatalf("expected unpinned Account to resume flex width > 150, got ok=%v bounds=%+v", ok, unpinnedHdr.Bounds)
	}
}
