package uiarc_test

import (
	"strconv"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func numberedRows(count int) []int {
	rows := make([]int, count)
	for index := range rows {
		rows[index] = index
	}
	return rows
}

func rowKey(value int) int { return value }

func numberRow(value int, _ ui.ListRow) { ui.Text(strconv.Itoa(value)) }

func TestVirtualListSelectionAndJump(test *testing.T) {
	rows := numberedRows(100_000)
	selected := ui.NewSignal(1)
	activated := -1
	built := 0
	var list *ui.ListElement[int, int]
	tester := ui.NewTesterWith(func() {
		list = kit.VirtualList(rows, rowKey, func(value int, row ui.ListRow) {
			built++
			numberRow(value, row)
		}, kit.ListOptions{Label: "Files", RowHeight: 32, Style: []style.Attr{style.Height(192)}}).
			RowLabel(strconv.Itoa).Select(selected).OnActivate(func(value int) { activated = value })
	}, 360, 440, ui.TesterOptions{})
	checkRetained(test, tester)
	if err := tester.Focus("Files"); err != nil {
		test.Fatal(err)
	}
	first, last := list.Visible()
	if first != 0 || last != 6 || built > last+2 {
		test.Fatalf("visible [%d,%d), built %d rows", first, last, built)
	}
	before := tester.Stats()
	tester.Key(0, ui.KeyDown)
	after := tester.Stats()
	if selected.Peek() != 2 || after.Made != before.Made || after.Measured != before.Measured {
		test.Fatalf("moving selection to %d made %d nodes and measured %d", selected.Peek(), after.Made-before.Made, after.Measured-before.Measured)
	}
	tester.Key(0, ui.KeyEnter)
	if activated != 2 {
		test.Fatalf("activated %d instead of selected row", activated)
	}
	built = 0
	list.ScrollTo(80_000, style.Start)
	tester.Frame()
	first, last = list.Visible()
	if first != 80_000 || built > last-first+4 || !tester.HasExactText("80000") || tester.HasExactText("2") {
		test.Fatalf("jump to [%d,%d) built %d rows", first, last, built)
	}
}

func TestVirtualListRowOverridesAndRangeSelection(test *testing.T) {
	theme := kit.Palette(false, kit.Blue).Theme()
	rest := style.Hex("#fff4de")
	chosen := ui.NewSet[int]()
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(theme, func() {
			kit.VirtualList(numberedRows(3), rowKey, numberRow, kit.ListOptions{
				RowStyle: []style.Attr{style.Background(rest), style.BorderColor(rest), style.BorderWidth(2)},
			}).RowLabel(strconv.Itoa).SelectMany(chosen)
		})
	}, 360, 240, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	row, found := tester.AccessByRole(ui.RoleListItem, "1")
	if !found {
		test.Fatal("missing named list row")
	}
	left, middle := int(row.Bounds.X), int(row.Bounds.Center().Y)
	checkColor(test, tester, left+1, middle, rest)
	tokens := kit.Palette(false, kit.Blue)
	tester.MoveTo(row.Bounds.Center())
	tester.Advance(time.Second)
	checkColor(test, tester, left+1, middle, rest)
	checkColor(test, tester, left+6, middle, tokens.SurfaceMuted)
	tester.ClickAt(row.Bounds.Center())
	tester.Advance(time.Second)
	checkColor(test, tester, left+6, middle, tokens.SurfaceMuted)
	tester.Key(ui.Shift, ui.KeyDown)
	if !chosen.PeekHas(1) || !chosen.PeekHas(2) || chosen.PeekHas(0) {
		test.Fatalf("incorrect range: %v", chosen.PeekKeys())
	}
}

func TestVirtualListFollowEnd(test *testing.T) {
	rows := ui.NewSignalFunc(numberedRows(10_000), nil)
	var list *ui.ListElement[int, int]
	tester := ui.NewTesterWith(func() {
		list = kit.VirtualList(rows, rowKey, numberRow, kit.ListOptions{RowHeight: 32}).FollowEnd()
	}, 360, 192, ui.TesterOptions{})
	checkRetained(test, tester)
	if !list.AtEnd() || !tester.HasExactText("9999") {
		test.Fatal("log did not open at the latest row")
	}
	point := ui.Point{X: 100, Y: 100}
	tester.Scroll(point, 0, -320)
	first, _ := list.Visible()
	rows.Set(numberedRows(10_001))
	tester.Frame()
	if current, _ := list.Visible(); current != first || list.AtEnd() {
		test.Fatal("append interrupted reading older rows")
	}
	list.ScrollToEnd()
	tester.Frame()
	rows.Set(numberedRows(10_002))
	tester.Frame()
	if !list.AtEnd() || !tester.HasExactText("10001") {
		test.Fatal("returning to the end did not resume following")
	}
}

func TestTreeViewVirtualChildren(test *testing.T) {
	children := numberedRows(10_000)
	expanded := ui.NewSet[int]()
	selected := ui.NewSignal(-1)
	built := 0
	tester := ui.NewTesterWith(func() {
		kit.TreeView([]int{-1}, rowKey, func(value int) []int {
			if value == -1 {
				return children
			}
			return nil
		}, func(value int, row ui.TreeRow) {
			built++
			numberRow(value, row.ListRow)
		}, kit.ListOptions{Label: "Folders", RowHeight: 32}).RowLabel(strconv.Itoa).Expanded(expanded).Select(selected)
	}, 360, 192, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)
	if err := tester.Focus("Folders"); err != nil {
		test.Fatal(err)
	}
	tester.Key(0, ui.KeyRight)
	tester.Key(0, ui.KeyRight)
	if !expanded.PeekHas(-1) || selected.Peek() != 0 || built > 9 {
		test.Fatalf("expanding root built %d rows and selected %d", built, selected.Peek())
	}
	tester.Key(0, ui.KeyLeft)
	tester.Key(0, ui.KeyLeft)
	if expanded.PeekHas(-1) || selected.Peek() != -1 || tester.HasExactText("0") {
		test.Fatal("collapse did not restore the parent and remove children")
	}
}

func TestTreeViewDepthOneGuideAlignsWithArrowCenter(test *testing.T) {
	kids := map[string][]string{
		"src":        {"components"},
		"components": {"table.go"},
	}
	expanded := ui.NewSet("src", "components")
	darkTokens := kit.Palette(true, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.ThemeScope(darkTokens.Theme(), func() {
			kit.TreeView([]string{"src"}, func(s string) string { return s }, func(s string) []string {
				return kids[s]
			}, func(s string, _ ui.TreeRow) {
				ui.Text(s)
			}, kit.ListOptions{Label: "Repo", Style: []style.Attr{style.Height(160)}}).
				Expanded(expanded)
		})
	}, 320, 200, ui.TesterOptions{ReduceMotion: true})
	checkRetained(test, tester)

	srcText, ok1 := tester.Find("src")
	compText, ok2 := tester.Find("components")
	leafText, ok3 := tester.Find("table.go")
	if !ok1 || !ok2 || !ok3 {
		test.Fatalf("missing tree items: %v %v %v", ok1, ok2, ok3)
	}
	// depth=1 text starts exactly 18px right of depth=0 text (no extra Gap(6) before arrow!).
	if compText.X-srcText.X != 18 {
		test.Fatalf("depth=1 text delta=%v, want 18 (src=%v, comp=%v)", compText.X-srcText.X, srcText.X, compText.X)
	}
	// level=1 guide line X under components sits at row.X + 10 + 18 + 7.
	row, _ := tester.AccessByRole(ui.RoleTreeItem, "")
	guideX := int(row.Bounds.X) + 10 + 18 + 7
	guideY := int(leafText.Center().Y)
	bg := tester.Image().RGBAAt(guideX-4, guideY)
	got := tester.Image().RGBAAt(guideX, guideY)
	if got == bg {
		test.Fatalf("missing level=1 guide line at (%d,%d), got bg %v", guideX, guideY, bg)
	}
}

func BenchmarkVirtualList(bench *testing.B) {
	benchmarkRows(bench, func(rows []int, selected *ui.Signal[int]) *ui.ListElement[int, int] {
		return kit.VirtualList(rows, rowKey, numberRow, kit.ListOptions{RowHeight: 32}).Select(selected)
	})
}

func benchmarkRows(bench *testing.B, build func([]int, *ui.Signal[int]) *ui.ListElement[int, int]) {
	for _, count := range []int{10_000, 1_000_000} {
		bench.Run(strconv.Itoa(count), func(bench *testing.B) {
			selected := ui.NewSignal(1)
			rows := numberedRows(count)
			var list *ui.ListElement[int, int]
			tester := ui.NewTesterWith(func() {
				list = build(rows, selected)
			}, 360, 192, ui.TesterOptions{})
			bench.Cleanup(tester.Close)
			bench.Run("Select", func(bench *testing.B) {
				bench.ReportAllocs()
				for bench.Loop() {
					selected.Set(3 - selected.Peek())
					tester.Frame()
				}
			})
			bench.Run("Jump", func(bench *testing.B) {
				first, last := list.Visible()
				index := first
				bench.ReportAllocs()
				for bench.Loop() {
					index = count - (last - first) - index
					list.ScrollTo(index, style.Start)
					tester.Frame()
				}
			})
		})
	}
}
