package stacktable_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Cyenoch/mygostack/table"
	"github.com/Cyenoch/mygoui/stacktable"
	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type record struct {
	ID   string
	Name string
	Team string
	Cost int
}

var (
	nameField = table.Ordered("name", func(r record) string { return r.Name })
	teamField = table.Ordered("team", func(r record) string { return r.Team })
	costField = table.Ordered("cost", func(r record) int { return r.Cost })
)

func checkRetained(t *testing.T, tester *ui.Tester, structuralChanges int) {
	t.Helper()
	t.Cleanup(tester.Close)
	t.Cleanup(func() {
		for name, diagnostics := range map[string][]string{
			"Untracked":     tester.Untracked(),
			"OwnedWrites":   tester.OwnedWrites(),
			"StaticEffects": tester.StaticEffects(),
			"DisposedMemos": tester.DisposedMemos(),
		} {
			if len(diagnostics) != 0 {
				t.Errorf("%s: %v", name, diagnostics)
			}
		}
		var remakes int
		for _, remake := range tester.Remakes() {
			if remake.Remade() {
				remakes += remake.Runs
			}
		}
		if remakes != structuralChanges {
			t.Errorf("%d remakes for %d structural changes: %v", remakes, structuralChanges, tester.Remakes())
		}
	})
}

func TestStackTableFlexWidthAcrossViewports(t *testing.T) {
	rows := []record{
		{ID: "r1", Name: "Northstar Labs", Team: "Core", Cost: 120},
		{ID: "r2", Name: "Helios Robotics", Team: "Infra", Cost: 240},
	}
	cols := []table.Column[record]{
		nameField.Column().Header(ui.TableColumn{Title: "Name", MinWidth: 150}),
		costField.Column().Header(ui.TableColumn{Title: "Cost", Width: 100, Fixed: true, Align: style.End}),
	}
	m := table.New(func() []record { return rows }, func(r record) string { return r.ID }, cols, table.ColumnLayout())

	tt := ui.NewTesterWith(func() {
		stacktable.DataTable(m, func(row table.Row[record], colID string) {
			r, ok := row.Original()
			if !ok {
				return
			}
			switch colID {
			case nameField.ID():
				ui.Text(r.Name)
			case costField.ID():
				ui.Text(fmt.Sprintf("%d", r.Cost))
			}
		}, kit.TableOptions{
			Label:      "Flex test",
			Borderless: true,
			Style:      []style.Attr{style.Width(style.Fill), style.Height(200)},
		}).Scrollbars(false)
	}, 390, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt, 0)

	assertWidths := func(viewportW, wantNameW float32) {
		t.Helper()
		tt.Frame()
		nameHdr, okN := tt.AccessByRole(ui.RoleColumnHeader, "Name")
		costHdr, okC := tt.AccessByRole(ui.RoleColumnHeader, "Cost")
		if !okN || !okC {
			t.Fatalf("missing headers at %v: name=%v cost=%v", viewportW, okN, okC)
		}
		if nameHdr.Bounds.W != wantNameW || costHdr.Bounds.W != 100 {
			t.Fatalf("at %v: Name width=%v (want %v), Cost width=%v (want 100)",
				viewportW, nameHdr.Bounds.W, wantNameW, costHdr.Bounds.W)
		}
	}

	assertWidths(390, 290)
	tt.Resize(1024, 240)
	assertWidths(1024, 924)
	tt.Resize(1440, 240)
	assertWidths(1440, 1340)
}

func TestStackTableResizeDragZeroRemounts(t *testing.T) {
	rows := []record{{ID: "r1", Name: "Alpha", Team: "Core", Cost: 100}}
	cols := []table.Column[record]{
		nameField.Column().Header(ui.TableColumn{Title: "Name", Width: 120, MinWidth: 80}),
		costField.Column().Header(ui.TableColumn{Title: "Cost", Width: 100, MinWidth: 80}),
	}
	m := table.New(func() []record { return rows }, func(r record) string { return r.ID }, cols, table.ColumnLayout())

	var mounts int
	var liveWidth float32
	tt := ui.NewTesterWith(func() {
		ui.DynamicOn(m.ColumnsVersion().Get, func(uint64) {
			mounts++
			stacktable.DataTable(m, func(row table.Row[record], colID string) {
				if r, ok := row.Original(); ok {
					if colID == nameField.ID() {
						ui.Text(r.Name)
					} else {
						ui.Text(fmt.Sprintf("%d", r.Cost))
					}
				}
			}, kit.TableOptions{
				Label:      "Resize table",
				Borderless: true,
				Style:      []style.Attr{style.Width(style.Fill), style.Height(180)},
			})
		})
		ui.Effect(func() {
			liveWidth = m.VisibleColumns().Center[1].Width
		})
	}, 600, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt, 0)
	tt.Frame()

	madeBefore := tt.Stats().Made
	costHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Cost")
	if !ok {
		t.Fatal("missing Cost header")
	}
	edgeX := costHdr.Bounds.X + costHdr.Bounds.W - 2
	midY := costHdr.Bounds.Center().Y

	tt.Press(ui.Point{X: edgeX, Y: midY}, 0)
	tt.MoveTo(ui.Point{X: edgeX + 40, Y: midY})
	tt.Release(ui.Point{X: edgeX + 40, Y: midY})
	tt.Frame()

	if mounts != 1 {
		t.Fatalf("resize drag caused remounts: mounts=%d, want 1", mounts)
	}
	if tt.Stats().Made != madeBefore {
		t.Fatalf("resize drag created unexpected nodes: made %d -> %d", madeBefore, tt.Stats().Made)
	}
	if liveWidth != 140 {
		t.Fatalf("VisibleColumns Cost width=%v, want 140", liveWidth)
	}
}

func TestStackTableMultiSortFilterFacetsAndColumnOrder(t *testing.T) {
	rows := []record{
		{ID: "r1", Name: "Zeta", Team: "Alpha", Cost: 300},
		{ID: "r2", Name: "Beta", Team: "Alpha", Cost: 100},
		{ID: "r3", Name: "Gamma", Team: "Beta", Cost: 200},
		{ID: "r4", Name: "Alpha", Team: "Beta", Cost: 100},
	}
	cols := []table.Column[record]{
		nameField.Column(table.Searchable(nameField)).Header(ui.TableColumn{Title: "Name", MinWidth: 140}),
		teamField.Column(table.Searchable(teamField)).Header(ui.TableColumn{Title: "Team", Width: 110}),
		costField.Column().Header(ui.TableColumn{Title: "Cost", Width: 100, Align: style.End}),
	}
	m := table.New(
		func() []record { return rows },
		func(r record) string { return r.ID },
		cols,
		table.ColumnLayout(),
		table.Sorting(),
		table.Filtering(),
		table.GlobalFilter(),
		table.Faceting(),
	)

	var teamFacets *table.Facets[string]
	var gotTeamFacets map[string]int
	tt := ui.NewTesterWith(func() {
		teamFacets = table.Facet(m, teamField)
		ui.Effect(func() {
			gotTeamFacets = teamFacets.FacetedValues()
		})
		cell := func(row table.Row[record], colID string) {
			r, ok := row.Original()
			if !ok {
				return
			}
			switch colID {
			case nameField.ID():
				ui.Text("N:" + r.Name)
			case teamField.ID():
				ui.Text("T:" + r.Team)
			case costField.ID():
				ui.Text(fmt.Sprintf("C:%d", r.Cost))
			}
		}
		ui.DynamicOn(m.ColumnsVersion().Get, func(uint64) {
			stacktable.DataTable(m, cell, kit.TableOptions{
				Label: "Multi-sort table",
				Style: []style.Attr{style.Width(style.Fill), style.Height(260)},
				Empty: func() { ui.Text("Empty") },
			})
		})
	}, 600, 320, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt, 2) // SetOrder and RestoreLayout.
	tt.Frame()

	if gotTeamFacets["Alpha"] != 2 || gotTeamFacets["Beta"] != 2 {
		t.Fatalf("unexpected initial team facets: %v", gotTeamFacets)
	}

	// Primary sort by Team ascending, then Shift-click Cost ascending.
	if err := tt.Click("Team"); err != nil {
		t.Fatal(err)
	}
	costHdr, ok := tt.AccessByRole(ui.RoleColumnHeader, "Cost")
	if !ok {
		t.Fatal("missing Cost header")
	}
	tt.HoldModifiers(ui.Shift)
	tt.ClickAt(costHdr.Bounds.Center())
	tt.HoldModifiers(0)
	tt.Frame()

	if orders := m.SortBy().Peek(); len(orders) != 2 || orders[0].Column != "team" || orders[1].Column != "cost" {
		t.Fatalf("expected multi-column sort [team, cost], got %+v", orders)
	}
	rowOrder := make([]string, len(m.Rows()))
	for i, r := range m.Rows() {
		rowOrder[i] = r.ID()
	}
	if !slices.Equal(rowOrder, []string{"r2", "r1", "r4", "r3"}) {
		t.Fatalf("multi-sorted row order=%v, want [r2 r1 r4 r3]", rowOrder)
	}

	// Filter by cost == 100 and check faceting ignores cost? No, teamFacet includes cost filter!
	m.SetFilters(costField.Equals(100))
	tt.Frame()
	if gotTeamFacets["Alpha"] != 1 || gotTeamFacets["Beta"] != 1 {
		t.Fatalf("team facets after cost==100 filter: %v", gotTeamFacets)
	}

	// Filter empty -> Empty slot displays.
	m.SetGlobalFilter("nonexistent")
	tt.Frame()
	if !tt.HasExactText("Empty") {
		t.Fatalf("expected Empty slot when filtered to 0 rows, texts=%v", tt.Texts())
	}

	// Clear filter & test column order dispatch (move Cost before Name).
	m.SetGlobalFilter("")
	m.SetFilters()
	saved := m.Layout().Peek()
	m.SetOrder(costField, teamField, nameField)
	tt.Frame()
	// Verify cell rendering stayed aligned by column ID (N:, T:, C: prefixes match headers).
	costHdr, _ = tt.AccessByRole(ui.RoleColumnHeader, "Cost")
	nameHdr, _ := tt.AccessByRole(ui.RoleColumnHeader, "Name")
	if costHdr.Bounds.X >= nameHdr.Bounds.X {
		t.Fatalf("expected Cost (%v) left of Name (%v) after reorder", costHdr.Bounds, nameHdr.Bounds)
	}
	cText, okC := tt.Find("C:100")
	nText, okN := tt.Find("N:Beta")
	if !okC || !okN || cText.X >= nText.X {
		t.Fatalf("cell dispatch misaligned with column reorder: C=%v (%v) N=%v (%v)", cText, okC, nText, okN)
	}
	m.RestoreLayout(saved)
	tt.Frame()
	cText, okC = tt.Find("C:100")
	nText, okN = tt.Find("N:Beta")
	if !okC || !okN || nText.X >= cText.X {
		t.Fatalf("restored column order: name=%v cost=%v", nText, cText)
	}
}

func TestStackTableGroupingSelectionAndPagination(t *testing.T) {
	rows := []record{
		{ID: "r1", Name: "Northstar", Team: "Alpha", Cost: 100},
		{ID: "r2", Name: "Helios", Team: "Alpha", Cost: 200},
		{ID: "r3", Name: "Vesper", Team: "Beta", Cost: 300},
		{ID: "r4", Name: "Boreal", Team: "Beta", Cost: 400},
		{ID: "r5", Name: "Cinder", Team: "Gamma", Cost: 500},
	}
	sumCost := table.Sum(costField)
	cols := []table.Column[record]{
		teamField.Column(table.GroupKey(teamField, func(v string) string { return v })).Header(ui.TableColumn{Title: "Team", MinWidth: 140}),
		nameField.Column().Header(ui.TableColumn{Title: "Name", Width: 140}),
		costField.Column(sumCost).Header(ui.TableColumn{Title: "Cost", Width: 100, Align: style.End}),
	}

	// 1. Grouping + Selection (group header rows skipped by pointer selection)
	grouped := table.New(
		func() []record { return rows },
		func(r record) string { return r.ID },
		cols,
		table.ColumnLayout(),
		table.Grouping(teamField),
		table.RowSelection(),
	)
	ttGroup := ui.NewTesterWith(func() {
		stacktable.DataTable(grouped, func(row table.Row[record], colID string) {
			if row.IsGroup() {
				total, _ := sumCost.Value(row)
				ui.Text(fmt.Sprintf("Group:%s (%d)", row.GroupKey(), total))
				return
			}
			r, _ := row.Original()
			switch colID {
			case teamField.ID():
				ui.Text(r.Team)
			case nameField.ID():
				ui.Text(r.Name)
			case costField.ID():
				ui.Text(fmt.Sprintf("%d", r.Cost))
			}
		}, kit.TableOptions{
			Label:     "Grouped table",
			RowHeight: 36,
			Style:     []style.Attr{style.Width(style.Fill), style.Height(360)},
		})
	}, 520, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, ttGroup, 0)
	ttGroup.Frame()

	if !ttGroup.HasExactText("Group:Alpha (300)") {
		t.Fatalf("missing group header aggregate text, got %v", ttGroup.Texts())
	}

	// Clicking the group header row must NOT select the synthetic group row.
	if err := ttGroup.Click("Group:Alpha (300)"); err != nil {
		t.Fatal(err)
	}
	if grouped.Selected().PeekLen() != 0 {
		t.Fatalf("clicking group header mutated selection: %v", grouped.Selected().PeekKeys())
	}

	// Clicking a leaf row selects it.
	if err := ttGroup.Click("Northstar"); err != nil {
		t.Fatal(err)
	}
	if !grouped.Selected().PeekHas("r1") || grouped.Selected().PeekLen() != 1 {
		t.Fatalf("clicking leaf row failed to select r1: %v", grouped.Selected().PeekKeys())
	}

	// 2. Controlled Pagination + Row Selection scopes
	paged := table.New(
		func() []record { return rows },
		func(r record) string { return r.ID },
		cols,
		table.ColumnLayout(),
		table.Pagination(2),
		table.RowSelection(),
		table.Filtering(),
	)
	ttPage := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(style.Width(style.Fill), style.Gap(8)).Children(func() {
			stacktable.DataTable(paged, func(row table.Row[record], colID string) {
				r, ok := row.Original()
				if !ok {
					return
				}
				if colID == nameField.ID() {
					ui.Text(r.Name)
				} else if colID == teamField.ID() {
					ui.Text(r.Team)
				} else {
					ui.Text(fmt.Sprintf("%d", r.Cost))
				}
			}, kit.TableOptions{
				Label:     "Paged table",
				RowHeight: 36,
				Style:     []style.Attr{style.Width(style.Fill), style.Height(140)},
			})
			stacktable.Pagination(paged, kit.PaginationOptions{Label: "Table pages"})
		})
	}, 520, 260, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, ttPage, 0)
	ttPage.Frame()

	p1, ok1 := ttPage.AccessByRole(ui.RoleButton, "Page 1")
	if !ok1 || p1.Current != ui.CurrentPage || paged.PageCount() != 3 || paged.PageIndex() != 0 {
		t.Fatalf("initial pagination mismatch: ok=%v current=%v pageCount=%d pageIndex=%d",
			ok1, p1.Current, paged.PageCount(), paged.PageIndex())
	}

	if err := ttPage.Click("Page 2"); err != nil {
		t.Fatal(err)
	}
	if paged.PageIndex() != 1 || !ttPage.HasExactText("Vesper") || ttPage.HasExactText("Northstar") {
		t.Fatalf("page 2 mismatch: idx=%d texts=%v", paged.PageIndex(), ttPage.Texts())
	}

	paged.SelectPage(true)
	ttPage.Frame()
	if ui.Untrack(paged.PageSelection) != table.All || ui.Untrack(paged.FilteredSelection) != table.Some || paged.Selected().PeekLen() != 2 {
		t.Fatalf("SelectPage mismatch: len=%d keys=%v", paged.Selected().PeekLen(), paged.Selected().PeekKeys())
	}

	// Empty filtered result sets PageCount to 0 and disables step buttons.
	paged.SetFilters(teamField.Equals("Missing"))
	ttPage.Frame()
	prev, okPrev := ttPage.AccessByRole(ui.RoleButton, "Previous page")
	next, okNext := ttPage.AccessByRole(ui.RoleButton, "Next page")
	if paged.PageCount() != 0 || !okPrev || !prev.Disabled || !okNext || !next.Disabled {
		t.Fatalf("empty pagination state invalid: pages=%d prevDisabled=%v nextDisabled=%v",
			paged.PageCount(), prev.Disabled, next.Disabled)
	}
}
