package uiarc_test

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDataTableSortFilterAndEmpty(test *testing.T) {
	source := []string{"Zoe", "Ann", "Amy"}
	order := ui.NewSignal(ui.SortOrder{})
	query := ui.NewSignal("")
	selected := ui.NewSignal("Amy")
	var table *ui.TableElement[string, string]
	tester := ui.NewTesterWith(func() {
		kit.SearchInput(query, kit.InputOptions{Label: "Filter"})
		rows := func() []string {
			prefix := query.Get()
			var match func(string) bool
			if prefix != "" {
				match = func(name string) bool { return strings.HasPrefix(name, prefix) }
			}
			return kit.TableRows(source, match,
				order.Get(), func(column, left, right string) int { return cmp.Compare(left[0], right[0]) })
		}
		table = kit.DataTable(rows, func(name string) string { return name },
			[]ui.TableColumn{{ID: "name", Title: "Name", Sortable: true}},
			func(name string, column int) { ui.Text(name) }, kit.TableOptions{
				Label: "People", Style: []style.Attr{style.Height(240)},
				Empty: func() { kit.EmptyState("No matches", kit.NoticeOptions{}) },
			}).Select(selected).Sort(order)
	}, 400, 340, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	assertOrder := func(want ...string) {
		test.Helper()
		var got []string
		for _, text := range tester.Texts() {
			if slices.Contains(source, text) {
				got = append(got, text)
			}
		}
		if !slices.Equal(got, want) {
			test.Fatalf("visible rows %v, want %v", got, want)
		}
	}
	assertOrder("Zoe", "Ann", "Amy")
	tester.Click("Name")
	assertOrder("Ann", "Amy", "Zoe")
	if source[0] != "Zoe" {
		test.Fatal("sorting changed the source order")
	}
	tester.Click("Name")
	assertOrder("Zoe", "Ann", "Amy")
	if order.Peek().Column != "name" || !order.Peek().Descending {
		test.Fatal("sort lost the column ID or direction")
	}
	tester.Click("Filter")
	tester.Type("A")
	assertOrder("Ann", "Amy")
	tester.Type("z")
	if !tester.HasExactText("No matches") || !tester.HasExactText("Name") || !table.Valid() {
		test.Fatalf("filter should retain headers and show the empty slot: %v", tester.Texts())
	}
	query.Set("")
	tester.Frame()
	assertOrder("Zoe", "Ann", "Amy")
	if tester.HasExactText("No matches") || selected.Peek() != "Amy" {
		test.Fatal("clearing filter lost selection or retained the empty slot")
	}
}

func TestDataTableInitiallyEmpty(test *testing.T) {
	rows := ui.NewSignalFunc([]int(nil), nil)
	columns := []ui.TableColumn{{Title: "Item"}}
	cell := func(item, column int) { ui.Text(strconv.Itoa(item)) }
	tester := ui.NewTesterWith(func() {
		kit.DataTable([]int{}, rowKey, columns, cell, kit.TableOptions{
			Style: []style.Attr{style.Height(120)}, Empty: func() { ui.Text("No history") },
		})
		kit.DataTable(rows, rowKey, columns, cell, kit.TableOptions{
			Style: []style.Attr{style.Height(120)}, Empty: func() { ui.Text("No pending items") },
		})
	}, 360, 300, ui.TesterOptions{})
	checkRetained(test, tester)
	if !tester.HasExactText("No history") || !tester.HasExactText("No pending items") {
		test.Fatal("missing empty state on initial mount")
	}
	rows.Set([]int{42})
	tester.Frame()
	if !tester.HasExactText("42") || tester.HasExactText("No pending items") || !tester.HasExactText("No history") {
		test.Fatalf("loading data did not restore the correct body: %v", tester.Texts())
	}
}

func TestDataTableTypeToEdit(test *testing.T) {
	values := []*ui.Signal[string]{ui.NewSignal("Left"), ui.NewSignal("Right")}
	selected := ui.NewSet[int]()
	cells := ui.NewSignal(ui.ColumnRange{})
	tester := ui.NewTesterWith(func() {
		kit.DataTable([]int{1}, rowKey, []ui.TableColumn{{Title: "A"}, {Title: "B", Width: 160, Align: style.End}},
			func(item, column int) { ui.EditableText(values[column]).Style(style.FontWeight(style.Medium)) },
			kit.TableOptions{RowHeight: 40, HeaderStyle: []style.Attr{style.Background(style.Palette.Surface)},
				RowStyle: []style.Attr{style.Background(style.Palette.Surface)},
			}).SelectMany(selected).CellSelect(cells).TypeToEdit()
	}, 400, 220, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Click("Right"); err != nil {
		test.Fatal(err)
	}
	if !selected.PeekHas(1) || cells.Peek().Cursor != "B" || !tester.TextInputState().Active {
		test.Fatalf("click missed editor: rows=%v cells=%v input=%v", selected.PeekKeys(), cells.Peek(), tester.TextInputState())
	}
	tester.Type("New")
	tester.Key(0, ui.KeyEnter)
	if !selected.PeekHas(1) || values[1].Peek() != "New" || values[0].Peek() != "Left" {
		test.Fatalf("typed into wrong cell: %q, %q", values[0].Peek(), values[1].Peek())
	}
	tester.Key(0, ui.KeyLeft)
	tester.Type("Cancel")
	tester.Key(0, ui.KeyEscape)
	if values[0].Peek() != "Left" || values[1].Peek() != "New" {
		test.Fatal("Escape did not cancel in-place editing")
	}
}

func TestDataTableRestOverrides(test *testing.T) {
	theme := kit.Palette(false, kit.Blue).Theme()
	rest := style.Hex("#fff4de")
	selected := ui.NewSignal(-1)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			kit.DataTable([]int{1, 2}, rowKey, []ui.TableColumn{{Title: "Rank", Sortable: true}},
				func(item, column int) { ui.Text(strconv.Itoa(item)) }, kit.TableOptions{
					HeaderStyle: []style.Attr{style.Background(rest)},
					RowStyle:    []style.Attr{style.Background(rest), style.BorderColor(rest)},
				}).RowLabel(strconv.Itoa).Select(selected).Sort(ui.NewSignal(ui.SortOrder{}))
		})
	}, 360, 192, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	header, found := tester.AccessByRole(ui.RoleColumnHeader, "Rank")
	row, visible := tester.AccessByRole(ui.RoleRow, "1")
	if !found || !visible {
		test.Fatal("missing header or row")
	}
	center := int(header.Bounds.Center().X)
	checkColor(test, tester, center, int(header.Bounds.Center().Y), rest)
	tester.MoveTo(header.Bounds.Center())
	tester.Advance(time.Second)
	checkColor(test, tester, center, int(header.Bounds.Center().Y), theme.SurfaceHover)
	checkColor(test, tester, center, int(row.Bounds.Center().Y), rest)
	tester.MoveTo(row.Bounds.Center())
	tester.Advance(time.Second)
	tokens := kit.Palette(false, kit.Blue)
	checkColor(test, tester, center, int(row.Bounds.Center().Y), tokens.Surface.MixOklab(tokens.Foreground, .03))
	tester.ClickAt(row.Bounds.Center())
	tester.Advance(time.Second)
	gotSel := tester.Image().RGBAAt(center, int(row.Bounds.Center().Y))
	if gotSel.R == theme.Accent.R && gotSel.G == theme.Accent.G && gotSel.B == theme.Accent.B {
		test.Fatalf("selected row leaked solid Accent color %v", gotSel)
	}
}

func TestDataTableHasCleanHeadersDefaultRowHeightAndSubtleDividers(test *testing.T) {
	tokens := kit.Palette(false, kit.Violet)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(tokens.Theme(), func() {
			kit.DataTable([]int{1, 2}, rowKey,
				[]ui.TableColumn{{Title: "Name", Width: 140}, {Title: "Role", Width: 140}},
				func(item, col int) {
					if col == 0 {
						ui.Text("Row " + strconv.Itoa(item))
					} else {
						ui.Text("Member")
					}
				},
				kit.TableOptions{Label: "Team"},
			).RowLabel(strconv.Itoa)
		})
	}, 360, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	header, ok := tester.AccessByRole(ui.RoleColumnHeader, "Name")
	row1, ok1 := tester.AccessByRole(ui.RoleRow, "1")
	row2, ok2 := tester.AccessByRole(ui.RoleRow, "2")
	if !ok || !ok1 || !ok2 {
		test.Fatalf("missing header or rows")
	}
	if row1.Bounds.H != 48 || row2.Bounds.H != 48 {
		test.Fatalf("default row height=%v/%v, want 48", row1.Bounds.H, row2.Bounds.H)
	}
	// Right edge of first column header must be Surface (no vertical "|" separator line).
	checkColor(test, tester, int(header.Bounds.X+header.Bounds.W)-1, int(header.Bounds.Center().Y), tokens.Surface)
	// Subtle divider between row 1 and row 2; row 2's bottom pixel is clean Surface (no redundant last divider) above the 1px outer Border.
	checkColor(test, tester, int(row1.Bounds.Center().X), int(row1.Bounds.Y+row1.Bounds.H), tokens.BorderSubtle)
	checkColor(test, tester, int(row2.Bounds.Center().X), int(row2.Bounds.Y+row2.Bounds.H)-1, tokens.Surface)
	checkColor(test, tester, int(row2.Bounds.Center().X), int(row2.Bounds.Y+row2.Bounds.H), tokens.Border)
}

func TestDataTableCentersTagCellsVertically(test *testing.T) {
	tester := ui.NewTesterWith(func() {
		kit.DataTable([]int{1}, rowKey,
			[]ui.TableColumn{{Title: "Name", Width: 120}, {Title: "Status", Width: 140}},
			func(item, col int) {
				if col == 0 {
					ui.Text("Core")
				} else {
					kit.Tag("Healthy", kit.Override{})
				}
			},
			kit.TableOptions{Label: "Services"},
		).RowLabel(strconv.Itoa)
	}, 320, 160, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	row, okRow := tester.AccessByRole(ui.RoleRow, "1")
	tag, okTag := tester.Find("Healthy")
	if !okRow || !okTag {
		test.Fatalf("missing row (%v) or tag (%v)", okRow, okTag)
	}
	if diff := math.Abs(float64(tag.Center().Y - row.Bounds.Center().Y)); diff > 1 {
		test.Fatalf("tag Center.Y=%v drifted from row Center.Y=%v (diff=%v)", tag.Center().Y, row.Bounds.Center().Y, diff)
	}
}

func TestDataTableVirtualCells(test *testing.T) {
	columns := make([]ui.TableColumn, 100)
	for index := range columns {
		columns[index] = ui.TableColumn{Title: "Column " + strconv.Itoa(index), Width: 100}
	}
	var table *ui.TableElement[int, int]
	selected := ui.NewSignal(1)
	built := 0
	tester := ui.NewTesterWith(func() {
		table = kit.DataTable(numberedRows(100_000), rowKey, columns, func(item, column int) {
			built++
			ui.Text(strconv.Itoa(item))
		}, kit.TableOptions{Label: "Grid", RowHeight: 32}).VirtualColumns().Select(selected)
	}, 400, 225, ui.TesterOptions{})
	checkRetained(test, tester)
	if built == 0 || built >= len(columns) {
		test.Fatalf("unexpected viewport size: %d cells", built)
	}
	before := tester.Stats()
	selected.Set(2)
	tester.Frame()
	if after := tester.Stats(); after.Made != before.Made || after.Measured != before.Measured {
		test.Fatal("selection rebuilt or remeasured cells")
	}
	built = 0
	table.Rows.ScrollToEnd()
	tester.Frame()
	if !tester.HasExactText("99999") || built >= len(columns) {
		test.Fatalf("jump failed or mounted offscreen cells: %d", built)
	}
}

func BenchmarkDataTable(bench *testing.B) {
	columns := []ui.TableColumn{{Title: "Index"}, {Title: "Value", Width: 120, Align: style.End}}
	benchmarkRows(bench, func(rows []int, selected *ui.Signal[int]) *ui.ListElement[int, int] {
		return kit.DataTable(rows, rowKey, columns, func(item, column int) {
			ui.Text(strconv.Itoa(item + column))
		}, kit.TableOptions{RowHeight: 32}).Select(selected).Rows
	})
}
