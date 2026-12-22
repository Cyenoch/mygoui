package headless

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/Cyenoch/mygostack/table"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func checkGridRetained(t *testing.T, tt *ui.Tester) {
	t.Helper()
	t.Cleanup(func() {
		tt.Close()
		for name, list := range map[string][]string{
			"Untracked":     tt.Untracked(),
			"OwnedWrites":   tt.OwnedWrites(),
			"StaticEffects": tt.StaticEffects(),
			"DisposedMemos": tt.DisposedMemos(),
		} {
			if len(list) != 0 {
				t.Errorf("%s: %v", name, list)
			}
		}
	})
}

func TestFormatAndParseTSV(t *testing.T) {
	rows := [][]string{
		{"alpha", "beta", ""},
		{""},
		{"a\rb", "c\r\nd"},
		{"has\ttab", "line1\nline2", `say "hi"`},
	}
	encoded := FormatTSV(rows)
	want := "alpha\tbeta\t\n\"\"\n\"a\rb\"\t\"c\r\nd\"\n\"has\ttab\"\t\"line1\nline2\"\t\"say \"\"hi\"\"\""
	if encoded != want {
		t.Fatalf("FormatTSV =\n%q\nwant\n%q", encoded, want)
	}
	if got := ParseTSV(encoded + "\r\n"); !slices.EqualFunc(got, rows, slices.Equal[[]string]) {
		t.Fatalf("ParseTSV roundtrip = %#v, want %#v", got, rows)
	}
	if got := ParseTSV("a\tb\r\nc\td\r\n"); len(got) != 2 || got[0][1] != "b" || got[1][0] != "c" {
		t.Fatalf("ParseTSV CRLF = %#v", got)
	}
	if got := ParseTSV("x\r\ny"); len(got) != 2 || got[1][0] != "y" {
		t.Fatalf("ParseTSV embedded CRLF = %#v", got)
	}
	if got := ParseTSV(""); got != nil {
		t.Fatalf("ParseTSV empty = %#v, want nil", got)
	}
}

type testGridRow struct {
	id   int
	vals map[string]*ui.Signal[string]
}

func newTestGridRows() []*testGridRow {
	return []*testGridRow{
		{id: 1, vals: map[string]*ui.Signal[string]{"a": ui.NewSignal("A1"), "b": ui.NewSignal("B1"), "c": ui.NewSignal("C1")}},
		{id: 2, vals: map[string]*ui.Signal[string]{"a": ui.NewSignal("A2"), "b": ui.NewSignal("B2"), "c": ui.NewSignal("C2")}},
		{id: 3, vals: map[string]*ui.Signal[string]{"a": ui.NewSignal("A3"), "b": ui.NewSignal("B3"), "c": ui.NewSignal("C3")}},
	}
}

func TestDataGridKeyboardNavigationAndTab(t *testing.T) {
	rows := newTestGridRows()
	cols := []ui.TableColumn{
		{ID: "#", Title: "#", Width: 36, Fixed: true, RowHeader: true},
		{ID: "a", Title: "A", Width: 100},
		{ID: "b", Title: "B", Width: 100},
		{ID: "c", Title: "C", Width: 100},
	}
	var grid *DataGridParts[*testGridRow, int]
	tt := ui.NewTesterWith(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			grid = DataGrid(rows, func(r *testGridRow) int { return r.id }, cols,
				func(r *testGridRow, col int) {
					if col == 0 {
						ui.Textf("%d", r.id)
						return
					}
					ui.EditableText(r.vals[cols[col].ID])
				},
				DataGridOptions[*testGridRow, int]{
					Label:         "Test grid",
					RowHeight:     36,
					TabMovesCells: true,
					TypeToEdit:    true,
					RowLabel:      func(r *testGridRow) string { return r.vals["a"].Peek() },
				},
			)
			grid.Table.Style(s.Height(180))
			ui.Button("After")
		})
	}, 400, 300, ui.TesterOptions{ReduceMotion: true})
	checkGridRetained(t, tt)

	row1, ok := tt.AccessByRole(ui.RoleRow, "A1")
	if !ok {
		t.Fatal("missing row A1")
	}
	tt.ClickAt(ui.Point{X: row1.Bounds.X + 36 + 50, Y: row1.Bounds.Center().Y})
	if grid.Cells.Peek().Cursor != "a" || !grid.Selected.PeekHas(1) {
		t.Fatalf("initial cell: sel=%v cells=%+v", grid.Selected.PeekKeys(), grid.Cells.Peek())
	}

	// Tab advances across columns and wraps to the next row.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if grid.Cells.Peek().Cursor != "c" || !grid.Selected.PeekHas(1) {
		t.Fatalf("after 2 Tabs: sel=%v cells=%+v", grid.Selected.PeekKeys(), grid.Cells.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if grid.Cells.Peek().Cursor != "a" || !grid.Selected.PeekHas(2) {
		t.Fatalf("after wrap Tab: sel=%v cells=%+v", grid.Selected.PeekKeys(), grid.Cells.Peek())
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if grid.Cells.Peek().Cursor != "c" || !grid.Selected.PeekHas(1) {
		t.Fatalf("after Shift+Tab wrap: sel=%v cells=%+v", grid.Selected.PeekKeys(), grid.Cells.Peek())
	}

	// Cmd+Right / Cmd+Left jump to last/first data column.
	tt.Key(ui.Cmd, ui.KeyLeft)
	if grid.Cells.Peek().Cursor != "a" {
		t.Fatalf("Cmd+Left cursor=%q, want a", grid.Cells.Peek().Cursor)
	}
	tt.Key(ui.Cmd, ui.KeyRight)
	if grid.Cells.Peek().Cursor != "c" {
		t.Fatalf("Cmd+Right cursor=%q, want c", grid.Cells.Peek().Cursor)
	}

	// Cmd+End jumps to bottom-right; Tab then exits to the next control.
	tt.Key(ui.Cmd, ui.KeyEnd)
	if grid.Cells.Peek().Cursor != "c" || !grid.Selected.PeekHas(3) {
		t.Fatalf("Cmd+End: sel=%v cells=%+v", grid.Selected.PeekKeys(), grid.Cells.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if after, ok := tt.AccessByRole(ui.RoleButton, "After"); !ok || !after.Focused {
		t.Fatalf("Tab at last cell did not exit grid to After button")
	}

	// Cmd+Home returns to top-left.
	row3, ok := tt.AccessByRole(ui.RoleRow, "A3")
	if !ok {
		t.Fatal("missing row A3")
	}
	tt.ClickAt(ui.Point{X: row3.Bounds.X + 36 + 250, Y: row3.Bounds.Center().Y})
	tt.Key(ui.Cmd, ui.KeyHome)
	if grid.Cells.Peek().Cursor != "a" || !grid.Selected.PeekHas(1) {
		t.Fatalf("Cmd+Home: sel=%v cells=%+v", grid.Selected.PeekKeys(), grid.Cells.Peek())
	}
}

func TestDataGridEditCopyCutPasteAndClear(t *testing.T) {
	rows := newTestGridRows()
	cols := []ui.TableColumn{
		{ID: "#", Title: "#", Width: 36, Fixed: true, RowHeader: true},
		{ID: "a", Title: "A", Width: 100, MinWidth: 70, MaxWidth: 180},
		{ID: "b", Title: "B", Width: 100},
		{ID: "c", Title: "C", Width: 100},
	}
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	var grid *DataGridParts[*testGridRow, int]
	tt := ui.NewTesterWith(func() {
		grid = DataGrid(rows, func(r *testGridRow) int { return r.id }, cols,
			func(r *testGridRow, col int) {
				if col == 0 {
					ui.Textf("%d", r.id)
					return
				}
				ui.EditableText(r.vals[cols[col].ID])
			},
			DataGridOptions[*testGridRow, int]{
				Label:      "Editable grid",
				Layout:     layout,
				RowHeight:  36,
				TypeToEdit: true,
				CopyText:   func(r *testGridRow, colID string) string { return r.vals[colID].Peek() },
				Editable:   func(_ *testGridRow, colID string) bool { return colID != "c" },
				OnPaste: func(edits []DataGridCell[*testGridRow]) {
					for _, e := range edits {
						e.Item.vals[e.Column].Set(e.Value)
					}
				},
			},
		)
		grid.Table.Style(s.Height(180))
	}, 400, 260, ui.TesterOptions{ReduceMotion: true})
	checkGridRetained(t, tt)

	// Column width clamping and reset.
	grid.SetColumnWidth("a", 40)
	if got := layout.Peek().Widths["a"]; got != 70 {
		t.Fatalf("MinWidth clamp got %v, want 70", got)
	}
	grid.SetColumnWidth("a", 260)
	if got := layout.Peek().Widths["a"]; got != 180 {
		t.Fatalf("MaxWidth clamp got %v, want 180", got)
	}
	grid.SetColumnWidth("#", 120)
	if _, ok := layout.Peek().Widths["#"]; ok {
		t.Fatal("Fixed column width should not be overridden")
	}

	// Reorder columns via Layout and verify copy follows visual order (b, a, c).
	layout.Set(ui.TableLayout{Order: []string{"b", "a", "c"}})
	tt.Frame()
	if got := grid.VisibleColumnIDs(); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("VisibleColumnIDs = %v, want [b a c]", got)
	}

	// Select top-left 2x2 block (rows 1..2, cols b..a).
	if err := tt.Click("B1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Key(ui.Cmd, ui.KeyC)
	if got, want := tt.Clipboard(), "B1\tA1\nB2\tA2"; got != want {
		t.Fatalf("Cmd+C clipboard = %q, want %q", got, want)
	}

	// Paste a single value into the 2x2 block fills all selected editable cells.
	tt.SetClipboard("Z")
	tt.Key(ui.Cmd, ui.KeyV)
	if rows[0].vals["b"].Peek() != "Z" || rows[0].vals["a"].Peek() != "Z" ||
		rows[1].vals["b"].Peek() != "Z" || rows[1].vals["a"].Peek() != "Z" ||
		rows[0].vals["c"].Peek() != "C1" {
		t.Fatalf("1x1 fill paste unexpected values")
	}

	// Block paste respects Editable guard (column c is read-only).
	tt.SetClipboard("X1\tY1\tLOCK1\nX2\tY2\tLOCK2")
	tt.Key(ui.Cmd, ui.KeyV)
	if rows[0].vals["b"].Peek() != "X1" || rows[0].vals["a"].Peek() != "Y1" || rows[0].vals["c"].Peek() != "C1" ||
		rows[1].vals["b"].Peek() != "X2" || rows[1].vals["a"].Peek() != "Y2" || rows[1].vals["c"].Peek() != "C2" {
		t.Fatalf("block paste failed or leaked into read-only column c")
	}

	// Cut copies and clears editable selected cells.
	tt.Key(ui.Cmd, ui.KeyX)
	if got, want := tt.Clipboard(), "X1\tY1\nX2\tY2"; got != want {
		t.Fatalf("Cmd+X clipboard = %q, want %q", got, want)
	}
	if rows[0].vals["b"].Peek() != "" || rows[0].vals["a"].Peek() != "" {
		t.Fatalf("Cmd+X did not clear editable cells")
	}

	// Delete clears editable cell; when editing inline, Delete/Cmd+C do not trigger grid clear/copy.
	grid.ResetLayout()
	tt.Frame()
	if err := tt.Click("C1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDelete)
	if rows[0].vals["c"].Peek() != "C1" {
		t.Fatal("Delete cleared read-only column c")
	}
	tt.Key(0, ui.KeyLeft) // column b row 1
	tt.Key(0, ui.KeyF2)
	tt.Type("Hello")
	tt.Key(0, ui.KeyBackspace) // removes 'o' inside editor, NOT full grid clear
	tt.Key(0, ui.KeyEnter)
	if got := rows[0].vals["b"].Peek(); got != "Hell" {
		t.Fatalf("inline edit after Backspace = %q, want Hell", got)
	}
	grid.Selected.Replace(1, 3)
	if !grid.PasteText("first\nlast") || rows[0].vals["b"].Peek() != "first" ||
		rows[1].vals["b"].Peek() != "" || rows[2].vals["b"].Peek() != "last" {
		t.Fatal("paste into disjoint rows changed the wrong cells")
	}
}

func TestStackDataGridSkipsGroupsAndSupportsSortBy(t *testing.T) {
	type service struct {
		ID   string
		Team string
		Name string
		Cost int
	}
	data := []service{
		{ID: "s1", Team: "Core", Name: "api", Cost: 300},
		{ID: "s2", Team: "Core", Name: "auth", Cost: 100},
		{ID: "s3", Team: "Data", Name: "ingest", Cost: 200},
	}
	teamField := table.Ordered("team", func(r service) string { return r.Team })
	nameField := table.Ordered("name", func(r service) string { return r.Name })
	costField := table.Ordered("cost", func(r service) int { return r.Cost })
	cols := []table.Column[service]{
		teamField.Column(table.GroupKey(teamField, func(v string) string { return v })).Header(ui.TableColumn{Title: "Team", Width: 90}),
		nameField.Column().Header(ui.TableColumn{Title: "Name", Width: 110}),
		costField.Column().Header(ui.TableColumn{Title: "Cost", Width: 90, Align: s.End}),
	}
	m := table.New(
		func() []service { return data },
		func(r service) string { return r.ID },
		cols,
		table.ColumnLayout(),
		table.Sorting(),
		table.RowSelection(),
		table.Grouping(teamField),
		table.GroupThenSort(),
	)
	var grid *DataGridParts[table.Row[service], string]
	var edits []DataGridCell[table.Row[service]]
	tt := ui.NewTesterWith(func() {
		grid = StackDataGrid(m, func(row table.Row[service], colID string) {
			if row.IsGroup() {
				ui.Text("Group " + row.GroupKey())
				return
			}
			rec, _ := row.Original()
			switch colID {
			case "team":
				ui.Text(rec.Team)
			case "name":
				ui.Text(rec.Name)
			case "cost":
				ui.Textf("%d", rec.Cost)
			}
		}, DataGridOptions[table.Row[service], string]{
			Label:         "Grouped services",
			TabMovesCells: true,
			Configure: func(tb *ui.TableElement[table.Row[service], string]) {
				tb.Style(s.Height(240))
			},
			OnPaste:   func(batch []DataGridCell[table.Row[service]]) { edits = batch },
			RowHeight: 34,
			CopyText: func(row table.Row[service], colID string) string {
				rec, ok := row.Original()
				if !ok {
					return ""
				}
				switch colID {
				case "team":
					return rec.Team
				case "name":
					return rec.Name
				case "cost":
					return strconv.Itoa(rec.Cost)
				default:
					return ""
				}
			},
		})
	}, 360, 280, ui.TesterOptions{ReduceMotion: true})
	checkGridRetained(t, tt)

	if err := tt.Click("Cost"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	grid.SelectAll()
	if got := grid.SelectedRows(); len(got) != 3 || got[0].ID() != "s2" || got[1].ID() != "s1" || got[2].ID() != "s3" {
		t.Fatalf("SelectedRows skipped groups or ignored sort: %v", got)
	}
	if tsv := grid.Copy(); tsv != "Core\tauth\t100\nCore\tapi\t300\nData\tingest\t200" {
		t.Fatalf("grouped TSV copy = %q", tsv)
	}

	m.SetOrder(costField, teamField, nameField)
	m.SetVisible(teamField, false)
	tt.Frame()
	if _, found := tt.Find("Team"); found || grid.Copy() != "100\tauth\n300\tapi\n200\tingest" {
		t.Fatalf("hidden column after reorder: %v, %q", grid.VisibleColumnIDs(), grid.Copy())
	}
	if err := tt.Click("auth"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if grid.Cursor.Peek() != "s1" || grid.Cells.Peek().Cursor != "cost" {
		t.Fatalf("Tab after hiding team: %v %+v", grid.Cursor.Peek(), grid.Cells.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyRight)
	if grid.Cells.Peek().Cursor != "name" {
		t.Fatalf("last visible column: %+v", grid.Cells.Peek())
	}
	grid.Selected.Replace("s1")
	grid.Cells.Set(ui.ColumnRange{Anchor: "cost", Cursor: "cost"})
	if !grid.PasteText("10\talpha\n20\tbeta") || len(edits) != 4 {
		t.Fatalf("paste across groups: %v", edits)
	}
	for i, want := range []string{"s1/cost/10", "s1/name/alpha", "s3/cost/20", "s3/name/beta"} {
		e := edits[i]
		if got := e.Item.ID() + "/" + e.Column + "/" + e.Value; got != want {
			t.Fatalf("edit %d = %q, want %q", i, got, want)
		}
	}
	m.SetVisible(teamField, true)
	m.SetPin(nameField, table.Left)
	tt.Frame()
	grid.SelectAll()
	if got := grid.Copy(); got != "auth\t100\tCore\napi\t300\tCore\ningest\t200\tData" {
		t.Fatalf("restored and pinned columns: %q", got)
	}
	m.SetPin(nameField, table.Unpinned)
	grid.ResetLayout()
	tt.Frame()
	if got := grid.VisibleColumnIDs(); !slices.Equal(got, []string{"team", "name", "cost"}) {
		t.Fatalf("reset columns = %v", got)
	}
	m.SetVisible(teamField, false)
	m.SetVisible(nameField, false)
	m.SetVisible(costField, false)
	tt.Frame()
	if grid.Copy() != "" || grid.PasteText("discard") || grid.MoveCell(1, 0, false) {
		t.Fatal("grid with all columns hidden accepted a cell operation")
	}
}

func TestDataGridMoveAndEditRangeCursor(t *testing.T) {
	rows := newTestGridRows()
	var grid *DataGridParts[*testGridRow, int]
	tt := ui.NewTesterWith(func() {
		grid = DataGrid(rows, func(r *testGridRow) int { return r.id },
			[]ui.TableColumn{{Title: "A"}, {Title: "B"}},
			func(row *testGridRow, col int) {
				ui.EditableText(row.vals[[]string{"a", "b"}[col]])
			}, DataGridOptions[*testGridRow, int]{TabMovesCells: true})
		grid.Table.Style(s.Height(180))
	}, 360, 240, ui.TesterOptions{ReduceMotion: true})
	checkGridRetained(t, tt)
	if err := tt.Click("A1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyDown)
	grid.MoveCell(1, 0, true)
	if grid.Selected.PeekLen() != 3 || grid.Cursor.Peek() != 3 {
		t.Fatalf("extended range %v, cursor %v", grid.Selected.PeekKeys(), grid.Cursor.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyF2)
	tt.Type("updated")
	tt.Key(0, ui.KeyEnter)
	if got := rows[2].vals["b"].Peek(); got != "updated" || !grid.Selected.PeekHas(3) {
		t.Fatalf("edited %q, selection %v", got, grid.Selected.PeekKeys())
	}
	tt.Key(ui.Shift, ui.KeyUp)
	if grid.Selected.PeekLen() != 2 || !grid.Selected.PeekHas(3) || !grid.Selected.PeekHas(2) {
		t.Fatalf("range after tab: %v", grid.Selected.PeekKeys())
	}
	grid.Selected.Replace(1)
	tt.Frame()
	if !grid.Edit() {
		t.Fatal("could not edit the externally selected row")
	}
	tt.Type("first")
	tt.Key(0, ui.KeyEnter)
	if rows[0].vals["b"].Peek() != "first" || rows[1].vals["b"].Peek() != "B2" {
		t.Fatalf("external selection edited the wrong row: %v", grid.Cursor.Peek())
	}
}

func TestDataGridZeroKeyNeedsCursor(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		t.Run(strconv.FormatBool(explicit), func(t *testing.T) {
			rows := newTestGridRows()
			rows[0].id = 0
			var grid *DataGridParts[*testGridRow, int]
			tt := ui.NewTesterWith(func() {
				opt := DataGridOptions[*testGridRow, int]{TypeToEdit: true}
				if explicit {
					opt.Cursor = ui.NewSignal(0)
				}
				grid = DataGrid(rows, func(r *testGridRow) int { return r.id },
					[]ui.TableColumn{{Title: "A"}}, func(r *testGridRow, _ int) {
						ui.EditableText(r.vals["a"])
					}, opt)
				grid.Table.Style(s.Height(180))
				grid.Table.Rows.Focus()
			}, 320, 220, ui.TesterOptions{ReduceMotion: true})
			checkGridRetained(t, tt)
			if !explicit {
				tt.Key(0, ui.KeyF2)
				tt.Type("unwanted")
				tt.Key(0, ui.KeyEnter)
				if got := rows[0].vals["a"].Peek(); got != "A1" || grid.Selected.PeekLen() != 0 {
					t.Errorf("empty selection edited %q or chose %v", got, grid.Selected.PeekKeys())
				}
				tt.Key(0, ui.KeyDown)
				if !grid.Selected.PeekHas(0) || grid.Selected.PeekLen() != 1 {
					t.Fatalf("first Down selected %v", grid.Selected.PeekKeys())
				}
			}
			tt.Key(0, ui.KeyF2)
			tt.Type("zero")
			tt.Key(0, ui.KeyEnter)
			if got := rows[0].vals["a"].Peek(); got != "zero" {
				t.Fatalf("zero-key edit = %q", got)
			}
			grid.Selected.Replace(0)
			tt.Frame()
			grid.Selected.Clear()
			tt.Frame()
			tt.Type("unwanted")
			tt.Key(0, ui.KeyEnter)
			want := "zero"
			if explicit {
				want = "unwanted"
			}
			if got := rows[0].vals["a"].Peek(); got != want || grid.Selected.PeekLen() != 0 {
				t.Errorf("typing after clear: value=%q selection=%v", got, grid.Selected.PeekKeys())
			}
			tt.Compose("ling", 4)
			if ui.Untrack(grid.Table.Rows.Focused) == explicit {
				t.Error("unexpected editor focus during composition")
			}
			tt.Type("零")
			tt.Key(0, ui.KeyEnter)
			if explicit {
				want = "零"
			}
			if got := rows[0].vals["a"].Peek(); got != want || grid.Selected.PeekLen() != 0 {
				t.Errorf("IME after clear: value=%q selection=%v", got, grid.Selected.PeekKeys())
			}
			if !explicit {
				tt.Key(0, ui.KeyF2)
				if !ui.Untrack(grid.Table.Rows.Focused) || grid.Edit() || grid.Table.EditChosen() {
					t.Fatal("cleared row remained editable")
				}
				tt.Key(0, ui.KeyDown)
				if !grid.Selected.PeekHas(0) {
					t.Fatalf("Down after clear: %v", grid.Selected.PeekKeys())
				}
				tt.Compose("ling", 4)
				tt.Type("零")
				tt.Key(0, ui.KeyEnter)
				if got := rows[0].vals["a"].Peek(); got != "零" {
					t.Fatalf("IME after reselect = %q", got)
				}
			}
		})
	}
}

func TestDataGridMixedNavigation(t *testing.T) {
	rows := newTestGridRows()
	var grid *DataGridParts[*testGridRow, int]
	var edits []DataGridCell[*testGridRow]
	changes := 0
	tt := ui.NewTesterWith(func() {
		cols := []ui.TableColumn{{ID: "a", Title: "A", Width: 100}, {ID: "b", Title: "B", Width: 100}}
		grid = DataGrid(rows, func(r *testGridRow) int { return r.id }, cols,
			func(r *testGridRow, col int) { ui.Text(r.vals[cols[col].ID]) },
			DataGridOptions[*testGridRow, int]{
				TabMovesCells: true,
				OnPaste:       func(batch []DataGridCell[*testGridRow]) { edits = batch },
			})
		grid.Table.Style(s.Height(180)).OnChange(func() { changes++ })
	}, 320, 220, ui.TesterOptions{ReduceMotion: true})
	checkGridRetained(t, tt)
	if err := tt.Click("A1"); err != nil {
		t.Fatal(err)
	}
	changes = 0
	tt.Key(0, ui.KeyTab)
	if changes != 1 {
		t.Errorf("Tab changes = %d", changes)
	}
	changes = 0
	tt.Key(ui.Shift, ui.KeyDown)
	if changes != 1 {
		t.Errorf("Shift+Down changes = %d", changes)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyRight)
	if grid.Selected.PeekLen() != 2 {
		t.Fatal("Shift jump lost row range")
	}
	changes = 0
	tt.Key(ui.Cmd, ui.KeyRight)
	tt.Key(ui.Cmd, ui.KeyRight)
	if changes != 1 {
		t.Errorf("collapse and repeat changes = %d", changes)
	}
	tt.Key(0, ui.KeyDelete)
	if len(edits) != 1 || edits[0].Item != rows[1] || edits[0].Column != "b" {
		t.Errorf("Delete edits = %v", edits)
	}
	if err := tt.Click("B1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	box, ok := tt.Find("B3")
	if !ok {
		t.Fatal("missing B3")
	}
	tt.Press(box.Center(), ui.Shift)
	tt.Release(box.Center())
	if !slices.Equal(grid.SelectedRows(), rows[1:]) || grid.Cursor.Peek() != 3 || !slices.Equal(grid.SelectedColumnIDs(), []string{"a", "b"}) {
		t.Fatalf("Tab then Shift-click: %v %+v", grid.Selected.PeekKeys(), grid.Cells.Peek())
	}
	tt.Key(ui.Shift, ui.KeyUp)
	if !slices.Equal(grid.SelectedRows(), rows[1:2]) {
		t.Fatalf("shrink: %v", grid.Selected.PeekKeys())
	}
	changes = 0
	grid.MoveCell(-1, 0, true)
	if changes != 0 || !slices.Equal(grid.SelectedRows(), rows[:2]) {
		t.Fatalf("programmatic extension: changes=%d rows=%v", changes, grid.Selected.PeekKeys())
	}
	if err := tt.Click("A3"); err != nil {
		t.Fatal(err)
	}
	changes = 0
	tt.Key(ui.Shift, ui.KeyUp)
	if changes != 1 || !slices.Equal(grid.SelectedRows(), rows[1:]) {
		t.Fatalf("native extension: changes=%d rows=%v", changes, grid.Selected.PeekKeys())
	}
}

func TestDataGridWideNavigation(t *testing.T) {
	cols := []ui.TableColumn{{Title: "#", RowHeader: true, Fixed: true, Frozen: true, Width: 80}}
	for i := range 8 {
		cols = append(cols, ui.TableColumn{Title: strconv.Itoa(i), Width: 80})
	}
	var grid *DataGridParts[int, int]
	heads := make([]ui.Element, len(cols))
	tt := ui.NewTesterWith(func() {
		grid = DataGrid([]int{0, 1}, func(i int) int { return i }, cols,
			func(i, col int) { ui.Textf("%d/%d", i, col) },
			DataGridOptions[int, int]{
				VirtualColumns: true,
				TabMovesCells:  true,
				HeaderCell:     func(el ui.Element, col int) { heads[col] = el },
			})
		grid.Table.Style(s.Height(180))
	}, 240, 220, ui.TesterOptions{ReduceMotion: true})
	checkGridRetained(t, tt)
	if err := tt.Click("0/1"); err != nil {
		t.Fatal(err)
	}
	check := func(col int) {
		t.Helper()
		row, head, pinned := grid.Table.Rows.Bounds(), heads[col].Bounds(), heads[0].Bounds()
		if grid.Cells.Peek().Cursor != cols[col].Title || pinned.X != row.X || head.X < pinned.X+pinned.W || head.X+head.W > row.X+row.W {
			t.Fatalf("column %d cursor %q header %+v pinned %+v viewport %+v scroll %v", col, grid.Cells.Peek().Cursor, head, pinned, row, grid.Table.Rows.ScrollX())
		}
	}
	tt.Key(ui.Cmd, ui.KeyRight)
	check(8)
	tt.Key(ui.Cmd, ui.KeyLeft)
	check(1)
	for col := 2; col <= 8; col++ {
		tt.Key(0, ui.KeyTab)
		check(col)
	}
	tt.Key(0, ui.KeyTab)
	check(1)
	tt.Key(ui.Shift, ui.KeyTab)
	check(8)
	for col := 7; col >= 1; col-- {
		tt.Key(ui.Shift, ui.KeyTab)
		check(col)
	}
}

func TestDataGridEditAfterKeyboardReselection(t *testing.T) {
	for _, tc := range []struct {
		start string
		key   ui.Key
		want  string
	}{
		{"B1", ui.KeyHome, "b"}, {"A1", ui.KeyRight, "b"}, {"B1", ui.KeyLeft, "a"},
	} {
		t.Run(tc.start+fmt.Sprint(tc.key), func(t *testing.T) {
			rows := newTestGridRows()
			rows[0].id = 0
			cols := []ui.TableColumn{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
			var grid *DataGridParts[*testGridRow, int]
			tt := ui.NewTesterWith(func() {
				grid = DataGrid(rows, func(r *testGridRow) int { return r.id }, cols, func(r *testGridRow, i int) { ui.EditableText(r.vals[cols[i].ID]) }, DataGridOptions[*testGridRow, int]{TypeToEdit: true})
				grid.Table.Style(s.Height(180))
			}, 320, 220, ui.TesterOptions{ReduceMotion: true})
			checkGridRetained(t, tt)
			if err := tt.Click(tc.start); err != nil {
				t.Fatal(err)
			}
			grid.Selected.Clear()
			tt.Frame()
			tt.Key(0, tc.key)
			tt.Type("new")
			tt.Key(0, ui.KeyEnter)
			if rows[0].vals[tc.want].Peek() != "new" {
				t.Fatalf("edited wrong column: %v", grid.Cells.Peek())
			}
		})
	}
}

func TestDataGridClipboardCompletion(t *testing.T) {
	rows := newTestGridRows()
	var grid *DataGridParts[*testGridRow, int]
	var results []error
	var batches [][]DataGridCell[*testGridRow]
	tt := ui.NewTester(func() {
		cols := []ui.TableColumn{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
		grid = DataGrid(rows, func(r *testGridRow) int { return r.id }, cols,
			func(r *testGridRow, col int) { ui.Text(r.vals[cols[col].ID]) },
			DataGridOptions[*testGridRow, int]{
				CopyText:         func(r *testGridRow, col string) string { return r.vals[col].Peek() },
				OnClipboardWrite: func(tsv string, err error) { results = append(results, err) },
				OnPaste:          func(edits []DataGridCell[*testGridRow]) { batches = append(batches, edits) },
			})
		grid.Table.Style(s.Height(180))
	}, 360, 240)
	checkGridRetained(t, tt)
	if err := tt.Click("A1"); err != nil {
		t.Fatal(err)
	}
	refused := fmt.Errorf("clipboard denied")
	tt.SetClipboard("previous")
	tt.FailClipboard(refused)
	tt.Key(ui.Cmd, ui.KeyX)
	tt.Frame()
	if !slices.Equal(results, []error{refused}) || len(batches) != 0 || tt.Clipboard() != "previous" {
		t.Fatalf("refused cut: results=%v batches=%v clipboard=%q", results, batches, tt.Clipboard())
	}

	tt.FailClipboard(nil)
	tt.Key(ui.Shift, ui.KeyDown)
	if got := grid.Cut(); got != "A1\nA2" || len(batches) != 0 {
		t.Fatalf("pending cut: text=%q batches=%v", got, batches)
	}
	grid.MoveCell(1, 1, false)
	rows[1].vals["a"].Set("new value")
	tt.Frame()
	want := []DataGridCell[*testGridRow]{{Item: rows[0], Column: "a"}}
	if !slices.Equal(results, []error{refused, nil}) || len(batches) != 1 || !slices.Equal(batches[0], want) || tt.Clipboard() != "A1\nA2" {
		t.Fatalf("completed cut: results=%v batches=%v clipboard=%q", results, batches, tt.Clipboard())
	}
}

func TestDataGridFilteredShiftAnchor(t *testing.T) {
	for _, action := range []string{"keyboard", "pointer", "MoveCell", "arrow"} {
		t.Run(action, func(t *testing.T) {
			rows := newTestGridRows()
			filtered := ui.NewSignal(false)
			visible := func() []*testGridRow {
				if filtered.Get() {
					return rows[1:]
				}
				return rows
			}
			var grid *DataGridParts[*testGridRow, int]
			var edits []DataGridCell[*testGridRow]
			tt := ui.NewTester(func() {
				grid = DataGrid(visible, func(r *testGridRow) int { return r.id },
					[]ui.TableColumn{{ID: "a", Title: "A"}},
					func(r *testGridRow, col int) { ui.Text(r.vals["a"]) },
					DataGridOptions[*testGridRow, int]{
						OnPaste: func(batch []DataGridCell[*testGridRow]) { edits = batch },
					})
				grid.Table.Style(s.Height(180))
			}, 320, 220)
			checkGridRetained(t, tt)
			if err := tt.Click("A1"); err != nil {
				t.Fatal(err)
			}
			if action == "arrow" {
				tt.Key(0, ui.KeyDown)
				if grid.Cursor.Peek() != 2 || !slices.Equal(grid.SelectedRows(), rows[1:2]) {
					t.Fatalf("Down: cursor=%d selection=%v", grid.Cursor.Peek(), grid.Selected.PeekKeys())
				}
				tt.Key(0, ui.KeyUp)
			}
			tt.Key(ui.Shift, ui.KeyDown)
			if grid.Cursor.Peek() != 2 || !slices.Equal(grid.SelectedRows(), rows[:2]) {
				t.Fatalf("initial extension: cursor=%d selection=%v", grid.Cursor.Peek(), grid.Selected.PeekKeys())
			}
			filtered.Set(true)
			tt.Frame()
			switch action {
			case "keyboard", "arrow":
				tt.Key(ui.Shift, ui.KeyDown)
			case "pointer":
				box, ok := tt.Find("A3")
				if !ok {
					t.Fatal("missing A3")
				}
				tt.Press(box.Center(), ui.Shift)
				tt.Release(box.Center())
			case "MoveCell":
				grid.MoveCell(1, 0, true)
			}
			if grid.Cursor.Peek() != 3 || grid.Selected.PeekLen() != 2 || !slices.Equal(grid.SelectedRows(), rows[1:]) {
				t.Fatalf("cursor=%d selection=%v", grid.Cursor.Peek(), grid.Selected.PeekKeys())
			}
			filtered.Set(false)
			tt.Frame()
			tt.Key(0, ui.KeyDelete)
			if len(edits) != 2 || edits[0].Item != rows[1] || edits[1].Item != rows[2] {
				t.Fatalf("Delete after restoring hidden row: %v", edits)
			}
			tt.Key(0, ui.KeyUp)
			if grid.Cursor.Peek() != 2 || !slices.Equal(grid.SelectedRows(), rows[1:2]) {
				t.Fatalf("Up after extension: cursor=%d selection=%v", grid.Cursor.Peek(), grid.Selected.PeekKeys())
			}
			tt.Key(ui.Shift, ui.KeyUp)
			if !slices.Equal(grid.SelectedRows(), rows[:2]) {
				t.Fatalf("Shift+Up from the new pivot: %v", grid.Selected.PeekKeys())
			}
		})
	}
}

func TestDataGridCutResolvesCurrentRows(t *testing.T) {
	type row struct {
		id      int
		text    string
		version int
		locked  bool
	}
	rows := ui.NewSignalFunc([]row{
		{1, "one", 1, false},
		{2, "two", 1, false},
		{3, "three", 1, false},
		{4, "four", 1, false},
	}, slices.Equal[[]row])
	var grid *DataGridParts[row, int]
	var edits []DataGridCell[row]
	tt := ui.NewTester(func() {
		grid = DataGrid(rows, func(r row) int { return r.id }, []ui.TableColumn{{ID: "a", Title: "A"}},
			func(r row, col int) { ui.Text(r.text) }, DataGridOptions[row, int]{
				CopyText: func(r row, col string) string { return r.text },
				Editable: func(r row, col string) bool { return !r.locked },
				OnPaste:  func(batch []DataGridCell[row]) { edits = append(edits, batch...) },
			})
		grid.Table.Style(s.Height(180))
	}, 320, 220)
	checkGridRetained(t, tt)
	grid.SelectAll()
	tt.Frame()
	if got := grid.Cut(); got != "one\ntwo\nthree\nfour" {
		t.Fatalf("cut=%q", got)
	}
	current := row{4, "four", 2, false}
	rows.Set([]row{current, {2, "updated", 2, false}, {1, "one", 2, true}})
	tt.Frame()
	if !slices.Equal(edits, []DataGridCell[row]{{Item: current, Column: "a"}}) {
		t.Fatalf("edits=%+v", edits)
	}
}

func TestDataGridCopySupersedesCut(t *testing.T) {
	rows := newTestGridRows()
	var first, second *DataGridParts[*testGridRow, int]
	var results []string
	tt := ui.NewTester(func() {
		build := func(colID string) *DataGridParts[*testGridRow, int] {
			grid := DataGrid(rows, func(r *testGridRow) int { return r.id }, []ui.TableColumn{{ID: colID, Title: colID}},
				func(r *testGridRow, col int) { ui.Text(r.vals[colID]) }, DataGridOptions[*testGridRow, int]{
					CopyText: func(r *testGridRow, col string) string { return r.vals[col].Peek() },
					OnPaste:  func(batch []DataGridCell[*testGridRow]) { t.Errorf("superseded cut cleared %v", batch) },
					OnClipboardWrite: func(tsv string, err error) {
						if err != nil {
							t.Error(err)
						}
						results = append(results, tsv)
					},
				})
			grid.Table.Style(s.Height(180))
			return grid
		}
		ui.Column().Children(func() {
			first = build("a")
			second = build("b")
		})
	}, 320, 420)
	checkGridRetained(t, tt)
	if err := tt.Click("A1"); err != nil {
		t.Fatal(err)
	}
	first.Cut()
	first.MoveCell(1, 0, false)
	first.Copy()
	tt.Frame()
	if !slices.Equal(results, []string{"A1", "A2"}) || tt.Clipboard() != "A2" {
		t.Fatalf("results=%v clipboard=%q", results, tt.Clipboard())
	}

	results = nil
	if err := tt.Click("B1"); err != nil {
		t.Fatal(err)
	}
	first.Cut()
	second.Copy()
	tt.Frame()
	if !slices.Equal(results, []string{"A2", "B1"}) || tt.Clipboard() != "B1" {
		t.Fatalf("results=%v clipboard=%q", results, tt.Clipboard())
	}
}

func TestStackDataGridCut(t *testing.T) {
	type record struct{ Name, Version string }
	for _, action := range []string{"replace", "hide", "remount"} {
		t.Run(action, func(t *testing.T) {
			data := ui.NewSignalFunc([]record{{"api", "v1"}}, slices.Equal[[]record])
			name := table.Ordered("name", func(r record) string { return r.Name })
			version := table.Ordered("version", func(r record) string { return r.Version })
			model := table.New(data.Get, func(r record) string { return r.Name }, []table.Column[record]{
				name.Column().Header(ui.TableColumn{Title: "Name"}),
				version.Column().Header(ui.TableColumn{Title: "Version"}),
			}, table.ColumnLayout(), table.RowSelection())
			var grid *DataGridParts[table.Row[record], string]
			var cleared []record
			var results []string
			text := func(row table.Row[record], col string) string {
				r, _ := row.Original()
				if col == "name" {
					return r.Name
				}
				return r.Version
			}
			tt := ui.NewTester(func() {
				grid = StackDataGrid(model, func(row table.Row[record], col string) { ui.Text(text(row, col)) },
					DataGridOptions[table.Row[record], string]{
						Configure: func(tb *ui.TableElement[table.Row[record], string]) { tb.Style(s.Height(180)) },
						CopyText:  text,
						OnClipboardWrite: func(tsv string, err error) {
							if err != nil {
								t.Error(err)
							}
							results = append(results, tsv)
						},
						OnPaste: func(batch []DataGridCell[table.Row[record]]) {
							for _, edit := range batch {
								r, _ := edit.Item.Original()
								cleared = append(cleared, r)
							}
						},
					})
			}, 320, 220)
			checkGridRetained(t, tt)
			if err := tt.Click("api"); err != nil {
				t.Fatal(err)
			}
			original := grid.Table
			grid.Cut()
			var want []record
			switch action {
			case "replace":
				want = []record{{"api", "v2"}}
				data.Set(want)
			case "hide":
				model.SetVisible(name, false)
			case "remount":
				model.SetVisible(version, false)
				ui.Flush()
				if original == grid.Table {
					t.Fatal("expected a replacement table")
				}
			}
			tt.Frame()
			if !slices.Equal(results, []string{"api"}) || !slices.Equal(cleared, want) {
				t.Fatalf("results=%v cleared=%v", results, cleared)
			}
		})
	}
}

func TestDataGridNativeShiftSelection(t *testing.T) {
	rows := newTestGridRows()
	filtered := ui.NewSignal(false)
	reads := 0
	visible := func() []*testGridRow {
		reads++
		if filtered.Get() {
			return rows[1:]
		}
		return rows
	}
	var grid *DataGridParts[*testGridRow, int]
	tt := ui.NewTester(func() {
		grid = DataGrid(visible, func(r *testGridRow) int { return r.id },
			[]ui.TableColumn{{ID: "a", Title: "A"}},
			func(r *testGridRow, col int) { ui.Text(r.vals["a"]) })
		grid.Table.Style(s.Height(180))
	}, 320, 220)
	checkGridRetained(t, tt)
	if err := tt.Click("A1"); err != nil {
		t.Fatal(err)
	}
	box, ok := tt.Find("A2")
	if !ok {
		t.Fatal("missing A2")
	}
	tt.Press(box.Center(), ui.Cmd)
	tt.Release(box.Center())
	if !slices.Equal(grid.SelectedRows(), rows[:2]) || grid.Cursor.Peek() != 2 {
		t.Fatalf("Cmd-click: cursor=%d selection=%v", grid.Cursor.Peek(), grid.Selected.PeekKeys())
	}
	tt.Key(ui.Shift, ui.KeyDown)
	reads = 0
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyDown)
	if reads != 0 {
		t.Errorf("repeated native Shift navigation reread the row source %d times", reads)
	}
	keepFirst := grid.Selected.PeekHas(1)
	filtered.Set(true)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyUp)
	if grid.Selected.PeekHas(1) != keepFirst || !slices.Equal(grid.SelectedRows(), rows[1:2]) {
		t.Fatalf("shrinking a native range changed an unrelated selection: before=%v after=%v", keepFirst, grid.Selected.PeekKeys())
	}
}
