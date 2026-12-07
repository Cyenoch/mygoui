package data_test

import (
	"fmt"
	"image"
	"testing"

	"github.com/Cyenoch/mygoui/data"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tablePixelNear reports whether the pixel is within tol of c.
func tablePixelNear(img *image.RGBA, x, y int, c s.Color, tol uint8) bool {
	got := img.RGBAAt(x, y)
	near := func(got, want uint8) bool {
		d := int(got) - int(want)
		return d >= -int(tol) && d <= int(tol)
	}
	return near(got.R, c.R) && near(got.G, c.G) && near(got.B, c.B)
}

func wantTablePixel(t *testing.T, img *image.RGBA, x, y int, c s.Color, what string) {
	t.Helper()
	if !tablePixelNear(img, x, y, c, 4) {
		got := img.RGBAAt(x, y)
		t.Fatalf("%s at (%d, %d) = %d,%d,%d, want %d,%d,%d",
			what, x, y, got.R, got.G, got.B, c.R, c.G, c.B)
	}
}

// TestTableSelectedRowPaintsOneBand checks a chosen row paints its tint across
// the whole row, including the toolkit's cell padding. Painting only the cell
// content boxes leaves seams of the native accent between them.
func TestTableSelectedRowPaintsOneBand(t *testing.T) {
	rows := fileRows()
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: -1}}
	o := fileTable(rows, st, nil)
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(colors.Background)).Children(func() {
			data.Table(o).Style(s.Grow(1))
		})
	}, 520, 320)
	tt.Frame()
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	row, ok := tt.Find("Alpha")
	if !ok {
		t.Fatalf("chosen row missing: %v", tt.Texts())
	}
	head, ok := tt.Find("Name")
	if !ok {
		t.Fatalf("header missing: %v", tt.Texts())
	}
	img := tt.Image()
	y := int(row.Y + row.H/2)
	// The header's box is the first column: its left edge is the table's.
	cellRight := int(head.X + head.W)
	tableRight := cellRight + 90 // the Size column
	for _, x := range []int{
		int(head.X) + 2, // the toolkit's own left cell padding
		cellRight - 2,   // the first column's end padding
		cellRight + 5,   // the next column's start padding
		tableRight - 2,  // the table's right end padding
	} {
		wantTablePixel(t, img, x, y, s.RGBA(0, 0, 0, 0.04).Over(colors.Background), "chosen row fill")
		if tablePixelNear(img, x, y, colors.Primary, 6) {
			t.Fatalf("chosen row shows the native primary at (%d, %d)", x, y)
		}
	}
	// The row below is not chosen: its fill is the table surface.
	other, _ := tt.Find("Gamma")
	wantTablePixel(t, img, int(head.X)+2, int(other.Y+other.H/2), colors.Background, "unchosen row fill")
}

// TestTableVariants distinguishes the plain background from the card body.
func TestTableVariants(t *testing.T) {
	rows := fileRows()
	for _, dark := range []bool{false, true} {
		for _, variant := range []data.TableVariant{data.TablePrimary, data.TableSecondary} {
			st := &data.TableState{}
			o := fileTable(rows, st, nil)
			o.Variant = variant
			var colors theme.Palette
			tt := ui.NewTester(func() {
				theme.ApplyMode(dark)
				colors = theme.Colors()
				data.Table(o).Style(s.Grow(1))
			}, 400, 300)
			tt.Frame()
			row, ok := tt.Find("Beta")
			if !ok {
				t.Fatalf("row missing: %v", tt.Texts())
			}
			want := colors.Background
			if variant == data.TableSecondary {
				want = colors.Card
			}
			// The row's left padding is outside every cell's content box.
			wantTablePixel(t, tt.Image(), 6, int(row.Y+row.H/2), want,
				fmt.Sprintf("variant %d, dark=%v, row fill", variant, dark))
		}
	}
}

func TestTableSecondaryRowsKeepCardBoundary(t *testing.T) {
	rows := fileRows()
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: -1}}
	o := fileTable(rows, st, nil)
	o.Variant = data.TableSecondary
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.RGB(180, 200, 220))).Children(func() {
			data.Table(o).Style(s.Height(153))
		})
	}, 440, 220)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	table, ok := tt.Find("Files")
	if !ok {
		t.Fatal("table missing")
	}
	before := tt.Image()
	wantTablePixel(t, before, int(table.X)+1, int(table.Y+table.H)-2, s.RGB(180, 200, 220), "rounded corner")
	if before.RGBAAt(int(table.X+table.W/2), int(table.Y+table.H)-1) ==
		before.RGBAAt(int(table.X+table.W/2), int(table.Y+table.H)-3) {
		t.Fatal("card bottom border is missing")
	}
	for _, tc := range []struct {
		name   string
		points [][2]int
	}{
		{"Beta", [][2]int{
			{int(table.X) + 1, int(table.Y) + 34},
			{int(table.X+table.W) - 2, int(table.Y) + 34},
		}},
		{"Gamma", [][2]int{
			{int(table.X) + 1, int(table.Y+table.H) - 2},
			{int(table.X+table.W) - 2, int(table.Y+table.H) - 2},
			{int(table.X + table.W/2), int(table.Y+table.H) - 1},
		}},
	} {
		row, ok := tt.Find(tc.name)
		if !ok {
			t.Fatalf("row %q missing", tc.name)
		}
		tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
		tt.Frame()
		hover := tt.Image()
		for _, point := range tc.points {
			if got, want := hover.RGBAAt(point[0], point[1]), before.RGBAAt(point[0], point[1]); got != want {
				t.Errorf("%s hover changed card boundary at %v: got %v, want %v", tc.name, point, got, want)
			}
		}
		x, y := int(table.X+table.W/2), int(row.Y+row.H/2)
		if hover.RGBAAt(x, y) == before.RGBAAt(x, y) {
			t.Errorf("%s was not visibly hovered", tc.name)
		}
		if err := tt.Click(tc.name); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		selected := tt.Image()
		for _, point := range tc.points {
			if got, want := selected.RGBAAt(point[0], point[1]), before.RGBAAt(point[0], point[1]); got != want {
				t.Errorf("%s selection changed card boundary at %v: got %v, want %v", tc.name, point, got, want)
			}
		}
		if selected.RGBAAt(x, y) == before.RGBAAt(x, y) {
			t.Errorf("%s was not visibly selected", tc.name)
		}
	}
}

func TestTableSecondaryLeavesHeaderVisible(t *testing.T) {
	rows := fileRows()
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: 0}}
	o := fileTable(rows, st, nil)
	o.Variant = data.TableSecondary
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() { data.Table(o).Style(s.Height(153)) })
	}, 440, 220)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	header, ok := tt.Find("Name")
	if !ok {
		t.Fatal("header missing")
	}
	img := tt.Image()
	background := img.RGBAAt(int(header.X+header.W)-10, int(header.Y+header.H/2))
	ink := 0
	for y := int(header.Y); y < int(header.Y+header.H); y++ {
		for x := int(header.X); x < int(header.X+80); x++ {
			if img.RGBAAt(x, y) != background {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Fatal("card clipping hid the header text")
	}
	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	if st.Sort.Column != "name" {
		t.Fatalf("header sorting stopped working: %+v", st.Sort)
	}
}

func TestTableSecondaryCellSelectionKeepsCardBoundary(t *testing.T) {
	rows := fileRows()
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
	st.CellSelect = true
	o := fileTable(rows, st, nil)
	o.Variant = data.TableSecondary
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.RGB(180, 200, 220))).Children(func() {
			data.Table(o).Style(s.Height(153))
		})
	}, 440, 220)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	table, _ := tt.Find("Files")
	before := tt.Image()
	if err := tt.Click("Gamma"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	after := tt.Image()
	points := [][2]int{
		{int(table.X) + 1, int(table.Y+table.H) - 2},
		{int(table.X+table.W) - 2, int(table.Y+table.H) - 2},
		{int(table.X + table.W/2), int(table.Y+table.H) - 1},
	}
	for _, point := range points {
		if got, want := after.RGBAAt(point[0], point[1]), before.RGBAAt(point[0], point[1]); got != want {
			t.Errorf("cell selection changed card boundary at %v: got %v, want %v", point, got, want)
		}
	}
	row, _ := tt.Find("Gamma")
	wantTablePixel(t, after, int(table.X)+100, int(row.Y+row.H/2), colors.Primary, "selected cell")
	if !st.CellSelected(2, 0) || st.CellSelected(2, 1) {
		t.Fatalf("native cell selection = %+v", st.Cells.Peek())
	}

	name, _ := tt.Find("Name")
	if got := after.RGBAAt(int(name.X+name.W/2), int(row.Y)-11); got.R < 200 {
		t.Fatalf("selected cell cursor border not visible: %v", got)
	}
	tt.Key(ui.Shift, ui.KeyRight)
	if st.Cells.Peek().Cursor != "size" || !st.CellSelected(2, 1) {
		t.Fatalf("keyboard cell selection = %+v", st.Cells.Peek())
	}
	selection := tt.Image()
	size, _ := tt.Find("Size")
	wantTablePixel(t, selection, int(name.X+name.W/2), int(row.Y+row.H/2), colors.Primary, "first selected cell")
	wantTablePixel(t, selection, int(size.X+size.W/2), int(row.Y+row.H/2), colors.Primary, "second selected cell")
	for _, point := range points {
		if got, want := selection.RGBAAt(point[0], point[1]), before.RGBAAt(point[0], point[1]); got != want {
			t.Errorf("cell selection changed card boundary at %v: got %v, want %v", point, got, want)
		}
	}
}

func TestTableSecondaryKeepsNativeCellControlsAndVirtualizedRows(t *testing.T) {
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: -1}}
	var original ui.Theme
	var wrongTheme bool
	o := data.TableOptions{
		Label:   "Rows",
		Variant: data.TableSecondary,
		Columns: []data.TableColumnOptions{{ID: "name", Header: "Name"}},
		Rows:    100,
		State:   st,
		Cell: func(cell data.TableCell) ui.Element {
			c := ui.Current()
			if *c.Theme() != original {
				wrongTheme = true
			}
			return ui.Button(fmt.Sprintf("Row %d", cell.Row.Index))
		},
	}
	tt := ui.NewTester(func() {
		c := ui.Current()
		theme.ApplyMode(false)
		original = *c.Theme()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			data.Table(o).Style(s.Height(153))
		})
	}, 440, 220)
	if err := tt.Click("Row 0"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Row 0") {
		t.Fatal("native button did not receive focus")
	}
	tt.Scroll(ui.Point{X: 200, Y: 130}, 0, 5000)
	tt.Frame()
	if wrongTheme {
		t.Fatal("a cell was built with the internal row theme")
	}
	if !tt.HasText("Row 90") {
		t.Fatalf("scroll did not build later rows: %v", tt.Texts())
	}
}

func TestTableSecondaryHoveredRowFollowsScroll(t *testing.T) {
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: -1}}
	o := data.TableOptions{
		Label:   "Rows",
		Variant: data.TableSecondary,
		Columns: []data.TableColumnOptions{{ID: "name", Header: "Name"}},
		Rows:    100,
		State:   st,
		Cell: func(cell data.TableCell) ui.Element {
			return ui.Textf("Row %d", cell.Row.Index)
		},
	}
	var hover s.Color
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		hover = ui.Current().Theme().SurfaceHover
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() { data.Table(o).Style(s.Height(153)) })
	}, 440, 220)
	table, _ := tt.Find("Rows")
	x, y := table.X+table.W/2, table.Y+100
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Scroll(ui.Point{X: x, Y: y}, 0, 1000)
	tt.Frame()
	wantTablePixel(t, tt.Image(), int(x), int(y), hover, "scrolled hovered row")
	if !tt.HasText("Row 20") && !tt.HasText("Row 21") && !tt.HasText("Row 22") && !tt.HasText("Row 23") {
		t.Fatalf("table did not scroll to later rows: %v", tt.Texts())
	}
}

// TestTableCellAlignment checks column alignment and the vertical centering of
// cell content in a row made taller by another cell.
func TestTableCellAlignment(t *testing.T) {
	st := &data.TableState{}
	o := data.TableOptions{
		Label: "Mixed",
		Columns: []data.TableColumnOptions{
			{ID: "tall", Header: "Tall", Sortable: true, Cell: func(cell data.TableCell) ui.Element {
				return ui.Box().Style(s.Width(20), s.Height(40), s.Background(s.Hex("#dddddd"))).Label("TALL")
			}},
			{ID: "end", Header: "End", Width: 90, Align: s.End, Sortable: true,
				Cell: func(cell data.TableCell) ui.Element { return ui.Text("END") }},
			{ID: "mid", Header: "Mid", Width: 90, Align: s.Center, Sortable: true,
				Cell: func(cell data.TableCell) ui.Element { return ui.Text("MID") }},
		},
		Rows: 1, State: st,
	}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		data.Table(o).Style(s.Grow(1))
	}, 500, 220)
	tt.Frame()
	tall, ok := tt.Find("TALL")
	if !ok {
		t.Fatalf("tall cell missing: %v", tt.Texts())
	}
	end, ok := tt.Find("END")
	if !ok {
		t.Fatalf("end cell missing: %v", tt.Texts())
	}
	mid, ok := tt.Find("MID")
	if !ok {
		t.Fatalf("center cell missing: %v", tt.Texts())
	}
	endHead, ok := tt.Find("End")
	if !ok {
		t.Fatalf("end header missing: %v", tt.Texts())
	}
	midHead, ok := tt.Find("Mid")
	if !ok {
		t.Fatalf("center header missing: %v", tt.Texts())
	}
	// The end-aligned text stops at the toolkit's 10 DIP cell padding.
	wantEnd := endHead.X + endHead.W - 10
	if got := end.X + end.W; got < wantEnd-3 || got > wantEnd+3 {
		t.Fatalf("end-aligned text right edge = %v, want %v", got, wantEnd)
	}
	if got, want := mid.X+mid.W/2, midHead.X+midHead.W/2; got < want-3 || got > want+3 {
		t.Fatalf("centered text center = %v, want %v", got, want)
	}
	for _, r := range []ui.Rect{end, mid} {
		if got, want := r.Y+r.H/2, tall.Y+tall.H/2; got < want-1 || got > want+1 {
			t.Fatalf("cell content center = %v, want %v", got, want)
		}
	}
}

// The default Coss table has a transparent header and a border below it.
func TestTableHeaderChrome(t *testing.T) {
	rows := fileRows()
	var colors theme.Palette
	o := fileTable(rows, &data.TableState{}, nil)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		data.Table(o).Style(s.Grow(1))
	}, 400, 240)
	tt.Frame()
	wantTablePixel(t, tt.Image(), 200, 16, colors.Background, "header face")
	wantTablePixel(t, tt.Image(), 200, 32, colors.Border.Over(colors.Background), "header divider")
}

func TestCardTableHasOneTopBoundaryBelowItsHeader(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			o := fileTable(fileRows(), &data.TableState{}, nil)
			o.Variant = data.TableSecondary
			background := s.RGB(180, 200, 220)
			tt := ui.NewTester(func() {
				theme.ApplyMode(dark)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(background)).Children(func() {
					data.Table(o).Style(s.Grow(1))
				})
			}, 440, 240)
			head, ok := tt.Find("Name")
			if !ok {
				t.Fatal("header missing")
			}
			img := tt.Image()
			// A full-width native divider above the rounded card would make a
			// second top edge outside its corner, as in the reported screenshot.
			wantTablePixel(t, img, int(head.X)+2, int(head.Y+head.H), background, "space above card corner")
		})
	}
}

func TestCardTableKeepsHeaderFeedback(t *testing.T) {
	for _, rows := range []int{0, 3} {
		t.Run(fmt.Sprint(rows), func(t *testing.T) {
			o := fileTable(fileRows(), &data.TableState{}, nil)
			o.Rows, o.Variant = rows, data.TableSecondary
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				data.Table(o).Style(s.Grow(1))
			}, 440, 240)
			head, _ := tt.Find("Name")
			x, y := int(head.X)+4, int(head.Y+head.H/2)
			before := tt.Image().RGBAAt(x, y)
			tt.MoveTo(ui.Point{X: head.X + head.W/2, Y: head.Y + head.H/2})
			if got := tt.Image().RGBAAt(x, y); got == before {
				t.Fatal("sortable header has no hover feedback")
			}
			// The native resize grip is on the first column's trailing edge.
			edge := int(head.X+head.W) - 1
			tt.MoveTo(ui.Point{X: 2, Y: 100})
			before = tt.Image().RGBAAt(edge, y)
			if tablePixelNear(tt.Image(), edge, y, theme.ColorsForMode(false).Background, 4) {
				t.Fatal("resize grip is missing at rest")
			}
			tt.MoveTo(ui.Point{X: float32(edge), Y: float32(y)})
			if got := tt.Image().RGBAAt(edge, y); got == before {
				t.Fatal("resize grip has no hover feedback")
			}
			tt.Press(ui.Point{X: float32(edge), Y: float32(y)}, 0)
			tt.MoveTo(ui.Point{X: float32(edge + 24), Y: float32(y)})
			tt.Release(ui.Point{X: float32(edge + 24), Y: float32(y)})
			if width := o.State.Columns.Peek().Widths["name"]; width != head.W+24 {
				t.Fatalf("restored grip no longer resizes its native column: %g", width)
			}
			if err := tt.Click("Name"); err != nil {
				t.Fatal(err)
			}
			if o.State.Sort.Column != "name" {
				t.Fatal("restored feedback no longer sorts its native column")
			}
		})
	}
}

func TestEmptyCardWithoutColumnsStartsAtTop(t *testing.T) {
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(true)
		colors = theme.Colors()
		data.Table(data.TableOptions{
			Variant: data.TableSecondary,
			Empty:   func() ui.Element { return ui.Text("No rows") },
		}).Style(s.Grow(1))
	}, 400, 240)
	wantTablePixel(t, tt.Image(), 200, 16, colors.Card, "empty card body")
}

func TestTableKeepsNativeFocusRing(t *testing.T) {
	rows := fileRows()
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: -1}}
	o := fileTable(rows, st, nil)
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(colors.Background)).Children(func() {
			data.Table(o).Style(s.Grow(1))
		})
	}, 420, 260)
	table, ok := tt.Find("Files")
	if !ok {
		t.Fatal("table missing")
	}
	x, y := int(table.X+table.W/2), int(table.Y)-2
	wantTablePixel(t, tt.Image(), x, y, colors.Background, "unfocused table edge")
	// Sortable column headers are Tab stops before the table rows in MyGo 1.0.
	focusedTable := func() bool {
		a, ok := tt.AccessByRole(ui.RoleTable, "Files")
		return ok && a.Focused
	}
	for range 3 {
		tt.Key(0, ui.KeyTab)
		if focusedTable() {
			break
		}
	}
	if !focusedTable() {
		t.Fatal("tab did not focus the table")
	}
	// The focus ring is drawn around the rows region below the header.
	fy := int(table.Y) + int(theme.Space(8)+theme.Hairline) - 2
	if tablePixelNear(tt.Image(), x, fy, colors.Background, 4) {
		t.Fatal("keyboard focus ring is not visible")
	}
	tt.Key(0, ui.KeyDown)
	if st.Selection.Row < 0 {
		t.Fatal("keyboard navigation did not choose a row")
	}
}

func TestTableNativeCellSelectionKeepsItsPaint(t *testing.T) {
	rows := fileRows()
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
	st.CellSelect = true
	o := fileTable(rows, st, nil)
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(colors.Background)).Children(func() {
			data.Table(o).Style(s.Grow(1))
		})
	}, 520, 260)
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	row, _ := tt.Find("Beta")
	head, _ := tt.Find("Name")
	y := int(row.Y + row.H/2)
	img := tt.Image()
	wantTablePixel(t, img, int(head.X)+3, y, colors.Primary, "selected cell")
	wantTablePixel(t, img, int(head.X+head.W)+5, y, colors.Background, "unselected cell")
	if !st.CellSelected(0, 0) || st.CellSelected(0, 1) {
		t.Fatalf("native cell selection = %+v", st.Cells.Peek())
	}
	tt.Key(0, ui.KeyRight)
	if st.Cells.Peek().Cursor != "size" || !st.CellSelected(0, 1) {
		t.Fatalf("keyboard cell selection = %+v", st.Cells.Peek())
	}
}

// The footer remains in the table and follows its body.
func TestTableFooterSitsInFrame(t *testing.T) {
	rows := fileRows()
	o := fileTable(rows, &data.TableState{}, nil)
	o.Footer = func() ui.Element { return ui.Text("1 to 3 of 3 results") }
	tt := ui.NewTester(tableView(&o), 400, 320)
	foot, ok := tt.Find("1 to 3 of 3 results")
	if !ok {
		t.Fatalf("footer missing: %v", tt.Texts())
	}
	row, ok := tt.Find("Gamma")
	if !ok || foot.Y <= row.Y {
		t.Fatalf("footer=%v row=%v", foot, row)
	}
	if foot.X != theme.Space16 {
		t.Fatalf("footer inset = %v, want %v", foot.X, theme.Space16)
	}
}

// TestTableOverflowScrollsSideways checks columns keep their widths when the
// table is narrower than their sum, and a precise scroll reveals them.
func TestTableOverflowScrollsSideways(t *testing.T) {
	st := &data.TableState{}
	o := data.TableOptions{
		Label: "Wide",
		Columns: []data.TableColumnOptions{
			{ID: "first", Header: "First", Width: 200, MinWidth: 200,
				Cell: func(cell data.TableCell) ui.Element { return ui.Text("1") }},
			{ID: "second", Header: "Second", Width: 200, MinWidth: 200,
				Cell: func(cell data.TableCell) ui.Element { return ui.Text("2") }},
		},
		Rows: 4, State: st,
	}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		data.Table(o).Style(s.Grow(1))
	}, 300, 240)
	tt.Frame()
	before, ok := tt.Find("Second")
	if !ok {
		t.Fatalf("second header missing: %v", tt.Texts())
	}
	// A press inside the first column, then a precise sideways scroll.
	tt.MoveTo(ui.Point{X: 100, Y: 100})
	tt.Scroll(ui.Point{X: 100, Y: 100}, 120, 0)
	tt.Frame()
	after, ok := tt.Find("Second")
	if !ok {
		t.Fatalf("second header missing after scrolling: %v", tt.Texts())
	}
	if after.X > before.X-80 {
		t.Fatalf("table did not scroll sideways: second header %v -> %v", before.X, after.X)
	}
}

// TestTableEmptyHeaderMatchesPopulatedHeader keeps the empty table's header
// the same native header a populated table shows.
func TestTableEmptyHeaderMatchesPopulatedHeader(t *testing.T) {
	rows := fileRows()
	build := func(rowCount int) (ui.Rect, ui.Rect) {
		st := &data.TableState{}
		o := data.TableOptions{
			Label: "Files",
			Columns: []data.TableColumnOptions{
				{ID: "name", Header: "Name", Sortable: true, Resizable: true},
				{ID: "size", Header: "Size", Sortable: true, Width: 90, Align: s.End},
			},
			Rows:  rowCount,
			State: st,
		}
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			data.Table(o).Style(s.Grow(1))
		}, 400, 300)
		tt.Frame()
		name, ok := tt.Find("Name")
		if !ok {
			t.Fatalf("Name header missing with %d rows: %v", rowCount, tt.Texts())
		}
		size, ok := tt.Find("Size")
		if !ok {
			t.Fatalf("Size header missing with %d rows: %v", rowCount, tt.Texts())
		}
		return name, size
	}
	emptyName, emptySize := build(0)
	fullName, fullSize := build(len(rows))
	if emptyName != fullName || emptySize != fullSize {
		t.Fatalf("empty header %v/%v differs from populated %v/%v",
			emptyName, emptySize, fullName, fullSize)
	}
}

// TestTableInsertionKeepsKeyedSelection checks a stable row key keeps the
// choice on its row across an insertion, without reporting a change.
func TestTableInsertionKeepsKeyedSelection(t *testing.T) {
	rows := []fileRow{
		{id: "b", name: "Beta"},
		{id: "a", name: "Alpha"},
		{id: "c", name: "Gamma"},
	}
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: -1}}
	calls := 0
	build := func() {
		theme.ApplyMode(false)
		data.Table(data.TableOptions{
			Label: "Files",
			Columns: []data.TableColumnOptions{{
				ID: "name", Header: "Name",
				Cell: func(cell data.TableCell) ui.Element {
					return ui.Text(rows[cell.Row.Index].name)
				},
			}},
			RowsFunc:          func() int { return len(rows) },
			State:             st,
			RowKey:            func(row int) any { return rows[row].id },
			OnSelectionChange: func(data.TableSelection) { calls++ },
		}).Style(s.Grow(1))
	}
	tt := ui.NewTester(build, 400, 320)
	tt.Frame()
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if st.Selection.Row != 0 || calls != 1 {
		t.Fatalf("chosen row = %d, callbacks %d, want 0 and 1", st.Selection.Row, calls)
	}
	rows = append([]fileRow{{id: "z", name: "Zulu"}}, rows...)
	st.BumpRevision()
	tt.Frame()
	if st.Selection.Row != 1 {
		t.Fatalf("selection did not follow its key: row = %d", st.Selection.Row)
	}
	if calls != 1 {
		t.Fatalf("insertion reported a selection change: %d callbacks", calls)
	}
	zulu, _ := tt.Find("Zulu")
	beta, _ := tt.Find("Beta")
	if !(zulu.Y < beta.Y) {
		t.Fatalf("inserted row not first: zulu=%v beta=%v", zulu, beta)
	}
}

func hasTableInk(img *image.RGBA, r ui.Rect, want s.Color, tol uint8) bool {
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if tablePixelNear(img, x, y, want, tol) {
				return true
			}
		}
	}
	return false
}

// TestTableUnfocusedSelectionKeepsContrastAndCardBoundary checks that when a
// table loses keyboard focus, primary selected cells switch to SurfacePressed
// with legible Foreground ink, while TableSecondary derives a Card-based muted
// fill paired with CardForeground and keeps native fills off its card corners.
func TestTableUnfocusedSelectionKeepsContrastAndCardBoundary(t *testing.T) {
	rows := fileRows()

	t.Run("primary cell selection unfocused", func(t *testing.T) {
		st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
		st.CellSelect = true
		o := fileTable(rows, st, nil)
		var colors theme.Palette
		var surfacePressed s.Color
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			colors = theme.Colors()
			// Clear TODO lines
			surfacePressed = ui.Current().Theme().SurfacePressed
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8), s.Background(colors.Background)).Children(func() {
				ui.Button("Blur")
				data.Table(o).Style(s.Grow(1))
			})
		}, 520, 320)
		tt.Frame()
		if err := tt.Click("Gamma"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		table, _ := tt.Find("Files")
		row, _ := tt.Find("Gamma")
		focusedImg := tt.Image()
		wantTablePixel(t, focusedImg, int(table.X)+100, int(row.Y+row.H/2), colors.Primary, "focused selected cell")
		if !hasTableInk(focusedImg, row, colors.PrimaryForeground, 20) {
			t.Fatal("focused selected cell is missing PrimaryForeground ink")
		}

		if err := tt.Click("Blur"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if tt.Focused("Files") {
			t.Fatal("table kept focus after clicking Blur")
		}
		unfocusedImg := tt.Image()
		wantTablePixel(t, unfocusedImg, int(table.X)+100, int(row.Y+row.H/2), surfacePressed, "unfocused selected cell")
		if tablePixelNear(unfocusedImg, int(table.X)+100, int(row.Y+row.H/2), colors.Primary, 6) {
			t.Fatal("unfocused selected cell kept Primary fill")
		}
		if !hasTableInk(unfocusedImg, row, colors.Foreground, 20) {
			t.Fatal("unfocused selected cell lost legible Foreground ink")
		}
	})

	t.Run("secondary unfocused row selection keeps card boundary", func(t *testing.T) {
		outer := s.RGB(180, 200, 220)
		st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionSingle, Row: 2}}
		o := fileTable(rows, st, nil)
		o.Variant = data.TableSecondary
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(outer)).Children(func() {
				data.Table(o).Style(s.Height(153))
			})
		}, 440, 220)
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		table, _ := tt.Find("Files")
		img := tt.Image()
		wantTablePixel(t, img, int(table.X)+1, int(table.Y+table.H)-2, outer, "bottom-left corner")
		wantTablePixel(t, img, int(table.X+table.W)-2, int(table.Y+table.H)-2, outer, "bottom-right corner")
	})

	t.Run("secondary cell selection unfocused", func(t *testing.T) {
		outer := s.RGB(180, 200, 220)
		st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
		st.CellSelect = true
		o := fileTable(rows, st, nil)
		o.Variant = data.TableSecondary
		var colors theme.Palette
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			colors = theme.Colors()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8), s.Background(outer)).Children(func() {
				ui.Button("Blur")
				data.Table(o).Style(s.Height(153))
			})
		}, 440, 280)
		tt.Frame()
		if err := tt.Click("Gamma"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Blur"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if tt.Focused("Files") {
			t.Fatal("secondary table kept focus after clicking Blur")
		}
		table, _ := tt.Find("Files")
		row, _ := tt.Find("Gamma")
		img := tt.Image()
		wantTablePixel(t, img, int(table.X)+1, int(table.Y+table.H)-2, outer, "bottom-left corner")
		wantTablePixel(t, img, int(table.X+table.W)-2, int(table.Y+table.H)-2, outer, "bottom-right corner")
		wantFill := colors.Card.Mix(colors.CardForeground, 0.08)
		wantTablePixel(t, img, int(table.X)+100, int(row.Y+row.H/2), wantFill, "unfocused secondary selected cell")
		if !hasTableInk(img, row, colors.CardForeground, 20) {
			t.Fatal("unfocused secondary selected cell lost legible CardForeground ink")
		}
	})
}

func TestTableSecondaryDraggedHeaderKeepsOpaqueBackground(t *testing.T) {
	cases := []struct {
		name         string
		cols         []string
		dragCol      int
		dragDelta    float32
		overlapRange func(col1Start int, draggedHead ui.Rect) (xLo, xHi, blankX int)
	}{
		{
			name:      "right to left",
			cols:      []string{"HeaderTitleColA", "B", "Note"},
			dragCol:   1,
			dragDelta: -60,
			overlapRange: func(col1Start int, draggedHead ui.Rect) (int, int, int) {
				// Column 1 shifts left into [col1Start-60, col1Start]; its text sits near the
				// left edge, leaving its trailing box over column 0's trailing glyphs.
				return col1Start - 35, col1Start - 4, col1Start - 15
			},
		},
		{
			name:      "left to right",
			cols:      []string{"A", "HeaderTitleColB", "Note"},
			dragCol:   0,
			dragDelta: 60,
			overlapRange: func(col1Start int, _ ui.Rect) (int, int, int) {
				// Column 0 shifts right into [table.X+60, col1Start+60]; its "A" stays left
				// of col1Start, leaving its trailing box over column 1's leading glyphs.
				return col1Start + 10, col1Start + 56, col1Start + 4
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := &data.TableState{}
			cell := func(text string) func(data.TableCell) ui.Element {
				return func(_ data.TableCell) ui.Element { return ui.Text(text) }
			}
			o := data.TableOptions{
				Label:   "Files",
				Variant: data.TableSecondary,
				Columns: []data.TableColumnOptions{
					{ID: "c0", Header: tc.cols[0], Width: 140, Resizable: true, Cell: cell("Row")},
					{ID: "c1", Header: tc.cols[1], Width: 140, Resizable: true, Cell: cell("Text")},
					{ID: "c2", Header: tc.cols[2], Resizable: true, Cell: cell("More")},
				},
				Rows:  3,
				State: st,
			}
			var colors theme.Palette
			var surfacePressed s.Color
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				colors = theme.Colors()
				surfacePressed = ui.Current().Theme().SurfacePressed
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(colors.Background)).Children(func() {
					data.Table(o).Style(s.Height(153))
				})
			}, 480, 220)
			tt.Frame()

			table, ok := tt.Find("Files")
			if !ok {
				t.Fatal("table missing")
			}
			draggedHead, ok := tt.Find(tc.cols[tc.dragCol])
			if !ok {
				t.Fatalf("dragged header %q missing: %v", tc.cols[tc.dragCol], tt.Texts())
			}
			otherHead, ok := tt.Find(tc.cols[1-tc.dragCol])
			if !ok {
				t.Fatalf("adjacent header %q missing: %v", tc.cols[1-tc.dragCol], tt.Texts())
			}
			before := tt.Image()
			col0Start := int(table.X)
			col1Start := col0Start + 140

			pressY := draggedHead.Y + draggedHead.H/2
			pressX := float32(col0Start+tc.dragCol*140) + 70
			tt.Press(ui.Point{X: pressX, Y: pressY}, 0)
			tt.MoveTo(ui.Point{X: pressX + tc.dragDelta, Y: pressY})
			during := tt.Image()

			dragOverlay := s.RGBA(surfacePressed.R, surfacePressed.G, surfacePressed.B, 0.9)
			wantOverBlank := dragOverlay.Over(colors.Background)
			xLo, xHi, blankX := tc.overlapRange(col1Start, draggedHead)
			checkedInk := 0
			yLo, yHi := int(otherHead.Y), int(otherHead.Y+otherHead.H)
			for y := yLo; y < yHi; y++ {
				for x := xLo; x < xHi; x++ {
					if tablePixelNear(before, x, y, colors.Muted, 30) {
						checkedInk++
						if tablePixelNear(during, x, y, colors.Muted, 20) {
							t.Fatalf("dragged header left underlying text ink visible at (%d, %d): got %v", x, y, during.RGBAAt(x, y))
						}
					}
				}
			}
			if checkedInk == 0 {
				t.Fatalf("failed to sample any underlying header ink pixels in [%d, %d); otherHead=%v", xLo, xHi, otherHead)
			}
			wantTablePixel(t, during, blankX, int(table.Y)+3, wantOverBlank, "dragged header background fill")
			tt.Release(ui.Point{X: pressX + tc.dragDelta, Y: pressY})
		})
	}
}

func TestTableSecondaryCustomCellsStyleNoDoublePaintOrCornerBleed(t *testing.T) {
	outer := s.RGB(180, 200, 220)
	cellFill := s.RGBA(20, 120, 220, 0.5)
	cellText := s.RGB(250, 240, 60)
	rowFill := s.RGBA(60, 180, 90, 0.25)
	stripeFill := s.RGBA(220, 80, 80, 0.25)

	t.Run("focused and unfocused last-row cell", func(t *testing.T) {
		rows := fileRows()
		st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
		st.CellSelect = true
		wantStyle := ui.CellsStyle{
			Row:      rowFill,
			Cell:     cellFill,
			CellText: cellText,
			Stripe:   stripeFill,
		}
		st.CellsStyle = wantStyle
		o := fileTable(rows, st, nil)
		o.Variant = data.TableSecondary

		var colors theme.Palette
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			colors = theme.Colors()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8), s.Background(outer)).Children(func() {
				ui.Button("Blur")
				data.Table(o).Style(s.Height(153))
			})
		}, 440, 280)
		tt.Frame()
		if st.CellsStyle != wantStyle {
			t.Fatalf("initial build corrupted CellsStyle: got %+v, want %+v", st.CellsStyle, wantStyle)
		}

		if err := tt.Click("Gamma"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if st.CellsStyle != wantStyle {
			t.Fatalf("focused build corrupted CellsStyle: got %+v, want %+v", st.CellsStyle, wantStyle)
		}

		wantRow := rowFill.Over(colors.Card)
		wantSingle := cellFill.Over(wantRow)
		wantDouble := cellFill.Over(wantSingle)
		table, _ := tt.Find("Files")
		row, _ := tt.Find("Gamma")
		name, _ := tt.Find("Name")
		alpha, _ := tt.Find("Alpha")

		focusedImg := tt.Image()
		sampleX, sampleY := int(table.X)+100, int(row.Y+row.H/2)
		wantTablePixel(t, focusedImg, sampleX, sampleY, wantSingle, "focused custom CellsStyle single composite")
		if tablePixelNear(focusedImg, sampleX, sampleY, wantDouble, 15) {
			t.Fatalf("focused custom cell was double-painted: got %v, double=%v", focusedImg.RGBAAt(sampleX, sampleY), wantDouble)
		}
		// Unselected cell in chosen row paints clipped Row tint over Card.
		wantTablePixel(t, focusedImg, int(table.X+table.W)-70, sampleY, wantRow, "chosen row unselected cell fill")
		if !hasTableInk(focusedImg, row, cellText, 20) {
			t.Fatal("focused custom cell is missing custom CellText ink")
		}
		// Cursor border uses custom CellText inside the card boundary when focused.
		borderX := int(name.X + name.W/2)
		foundBorder := false
		for y := int(row.Y) - 12; y < int(row.Y); y++ {
			if tablePixelNear(focusedImg, borderX, y, cellText, 4) {
				foundBorder = true
				break
			}
		}
		if !foundBorder {
			t.Fatalf("focused custom cursor border %v not visible above row=%v at x=%d", cellText, row, borderX)
		}
		wantTablePixel(t, focusedImg, int(table.X)+1, int(table.Y+table.H)-2, outer, "focused bottom-left corner")
		wantTablePixel(t, focusedImg, int(table.X+table.W)-2, int(table.Y+table.H)-2, outer, "focused bottom-right corner")
		// Unselected odd row (index 1, Alpha) uses clipped Stripe fill.
		wantTablePixel(t, focusedImg, int(table.X)+100, int(alpha.Y+alpha.H/2), stripeFill.Over(colors.Card), "striped row fill")

		if err := tt.Click("Blur"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if tt.Focused("Files") {
			t.Fatal("secondary table kept focus after clicking Blur")
		}
		if st.CellsStyle != wantStyle {
			t.Fatalf("unfocused build corrupted CellsStyle: got %+v, want %+v", st.CellsStyle, wantStyle)
		}
		unfocusedImg := tt.Image()
		wantTablePixel(t, unfocusedImg, sampleX, sampleY, wantSingle, "unfocused custom CellsStyle single composite")
		if tablePixelNear(unfocusedImg, sampleX, sampleY, wantDouble, 15) {
			t.Fatalf("unfocused custom cell was double-painted: got %v, double=%v", unfocusedImg.RGBAAt(sampleX, sampleY), wantDouble)
		}
		if !hasTableInk(unfocusedImg, row, cellText, 20) {
			t.Fatal("unfocused custom cell lost custom CellText ink")
		}
		for y := int(row.Y) - 12; y < int(row.Y); y++ {
			if tablePixelNear(unfocusedImg, borderX, y, cellText, 4) {
				t.Fatalf("unfocused custom cursor border remained visible at (%d, %d)", borderX, y)
			}
		}
		wantTablePixel(t, unfocusedImg, int(table.X)+1, int(table.Y+table.H)-2, outer, "unfocused bottom-left corner")
		wantTablePixel(t, unfocusedImg, int(table.X+table.W)-2, int(table.Y+table.H)-2, outer, "unfocused bottom-right corner")
	})

	t.Run("scrolled virtualized and layout-late-built rows", func(t *testing.T) {
		rows := make([]fileRow, 40)
		for i := range rows {
			rows[i] = fileRow{id: fmt.Sprintf("r%d", i), name: fmt.Sprintf("Item %02d", i), size: (i + 1) * 10}
		}
		st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: 7, Rows: ui.NewSet[any]()}}
		st.Selection.Rows.Add("r7")
		st.CellSelect = true
		st.Cells = ui.NewSignal(ui.ColumnRange{Anchor: "name", Cursor: "name"})
		// First-frame compact RowHeight causes layoutList to build row 7 via f.buildLate
		// beyond the initial estimated row budget while keeping it visible inside the card.
		st.RowHeight = 20
		wantStyle := ui.CellsStyle{Cell: cellFill, CellText: cellText}
		st.CellsStyle = wantStyle
		o := fileTable(rows, st, nil)
		o.Variant = data.TableSecondary

		var colors theme.Palette
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			colors = theme.Colors()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8), s.Background(outer)).Children(func() {
				ui.Button("Blur")
				data.Table(o).Style(s.Height(192))
			})
		}, 440, 280)
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if st.CellsStyle != wantStyle {
			t.Fatalf("layout-late first build corrupted CellsStyle: got %+v, want %+v", st.CellsStyle, wantStyle)
		}
		wantSingle := cellFill.Over(colors.Card)
		wantDouble := cellFill.Over(wantSingle)
		table, _ := tt.Find("Files")
		lateRow, ok := tt.Find("Item 07")
		if !ok {
			t.Fatalf("layout-late row Item 07 missing: %v", tt.Texts())
		}
		lateImg := tt.Image()
		wantTablePixel(t, lateImg, int(table.X)+100, int(lateRow.Y+lateRow.H/2), wantSingle, "layout-late cell single composite")
		if tablePixelNear(lateImg, int(table.X)+100, int(lateRow.Y+lateRow.H/2), wantDouble, 15) {
			t.Fatalf("layout-late cell was double-painted: got %v, double=%v", lateImg.RGBAAt(int(table.X)+100, int(lateRow.Y+lateRow.H/2)), wantDouble)
		}
		wantTablePixel(t, lateImg, int(table.X)+1, int(table.Y+table.H)-2, outer, "layout-late bottom-left corner")

		tt.Scroll(ui.Point{X: table.X + table.W/2, Y: table.Y + 80}, 0, 5000)
		tt.Frame()
		if err := tt.Click("Item 39"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Blur"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if st.CellsStyle != wantStyle {
			t.Fatalf("virtualized scroll corrupted CellsStyle: got %+v, want %+v", st.CellsStyle, wantStyle)
		}
		row, _ := tt.Find("Item 39")
		img := tt.Image()
		sampleX, sampleY := int(table.X)+100, int(row.Y+row.H/2)
		wantTablePixel(t, img, sampleX, sampleY, wantSingle, "virtualized cell single composite")
		if tablePixelNear(img, sampleX, sampleY, wantDouble, 15) {
			t.Fatalf("virtualized cell was double-painted: got %v, double=%v", img.RGBAAt(sampleX, sampleY), wantDouble)
		}
		wantTablePixel(t, img, int(table.X)+1, int(table.Y+table.H)-2, outer, "virtualized bottom-left corner")
		wantTablePixel(t, img, int(table.X+table.W)-2, int(table.Y+table.H)-2, outer, "virtualized bottom-right corner")
	})
}

func TestTableCellsStyleCallbacksAndHiddenPreserveState(t *testing.T) {
	initial := ui.CellsStyle{
		Cell:     s.RGBA(20, 120, 220, 0.5),
		CellText: s.RGB(250, 240, 60),
	}
	updated := ui.CellsStyle{
		Cell:     s.RGB(40, 160, 80),
		CellText: s.RGB(255, 255, 255),
	}

	t.Run("Footer and OnSelectionChange read and update CellsStyle", func(t *testing.T) {
		rows := fileRows()
		st := &data.TableState{
			Selection:  data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1},
			CellsStyle: initial,
		}
		st.CellSelect = true
		var footerSeen []ui.CellsStyle
		var onChangeSeen []ui.CellsStyle
		var nextOnSelect *ui.CellsStyle

		o := fileTable(rows, st, nil)
		o.Variant = data.TableSecondary
		o.Footer = func() ui.Element {
			footerSeen = append(footerSeen, st.CellsStyle)
			return ui.Text(func() string {
				footerSeen = append(footerSeen, st.CellsStyle)
				return "Summary"
			})
		}
		o.OnSelectionChange = func(data.TableSelection) {
			onChangeSeen = append(onChangeSeen, st.CellsStyle)
			if nextOnSelect != nil {
				st.CellsStyle = *nextOnSelect
			}
		}

		var colors theme.Palette
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			colors = theme.Colors()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(colors.Background)).Children(func() {
				data.Table(o).Style(s.Height(190))
			})
		}, 440, 260)
		tt.Frame()
		if len(footerSeen) == 0 || footerSeen[len(footerSeen)-1] != initial {
			t.Fatalf("Footer saw CellsStyle = %+v, want %+v", footerSeen, initial)
		}

		// Clearing CellsStyle inside OnSelectionChange persists without stale write-back.
		empty := ui.CellsStyle{}
		nextOnSelect = &empty
		if err := tt.Click("Gamma"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if len(onChangeSeen) != 1 || onChangeSeen[0] != initial {
			t.Fatalf("OnSelectionChange saw CellsStyle = %+v, want [%+v]", onChangeSeen, initial)
		}
		if st.CellsStyle != (ui.CellsStyle{}) {
			t.Fatalf("cleared CellsStyle inside OnSelectionChange was overwritten: got %+v", st.CellsStyle)
		}
		table, _ := tt.Find("Files")
		row, _ := tt.Find("Gamma")
		wantTablePixel(t, tt.Image(), int(table.X)+100, int(row.Y+row.H/2), colors.Primary, "cleared CellsStyle renders default Primary")

		// Replacing CellsStyle inside OnSelectionChange takes effect on subsequent frame.
		nextOnSelect = &updated
		if err := tt.Click("Beta"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if len(onChangeSeen) != 2 || onChangeSeen[1] != (ui.CellsStyle{}) {
			t.Fatalf("second OnSelectionChange saw = %+v, want zero", onChangeSeen)
		}
		if st.CellsStyle != updated {
			t.Fatalf("updated CellsStyle = %+v, want %+v", st.CellsStyle, updated)
		}
		beta, _ := tt.Find("Beta")
		wantTablePixel(t, tt.Image(), int(table.X)+100, int(beta.Y+beta.H/2), updated.Cell, "updated CellsStyle renders new fill")
	})

	t.Run("Hidden table preserves CellsStyle", func(t *testing.T) {
		rows := fileRows()
		st := &data.TableState{
			Selection:  data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1},
			CellsStyle: initial,
		}
		st.CellSelect = true
		var footerSeen ui.CellsStyle
		o := fileTable(rows, st, nil)
		o.Variant = data.TableSecondary
		o.Footer = func() ui.Element {
			footerSeen = st.CellsStyle
			return ui.Text("Hidden footer")
		}
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			data.Table(o).Hidden(true)
		}, 440, 260)
		tt.Frame()
		if st.CellsStyle != initial {
			t.Fatalf("Hidden table cleared st.CellsStyle: got %+v, want %+v", st.CellsStyle, initial)
		}
		if footerSeen != initial {
			t.Fatalf("Hidden table Footer saw %+v, want %+v", footerSeen, initial)
		}
	})

	t.Run("TablePrimary forwards CellsStyle", func(t *testing.T) {
		rows := fileRows()
		st := &data.TableState{
			Selection:  data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1},
			CellsStyle: updated,
		}
		st.CellSelect = true
		o := fileTable(rows, st, nil)
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				data.Table(o).Style(s.Grow(1))
			})
		}, 440, 260)
		tt.Frame()
		if err := tt.Click("Gamma"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		if st.CellsStyle != updated {
			t.Fatalf("TablePrimary CellsStyle mismatch: public=%+v, want %+v", st.CellsStyle, updated)
		}
		table, _ := tt.Find("Files")
		row, _ := tt.Find("Gamma")
		wantTablePixel(t, tt.Image(), int(table.X)+100, int(row.Y+row.H/2), updated.Cell, "TablePrimary custom cell fill")
	})
}

func TestTableSecondaryUnfocusedCellContrastOnCustomDarkCardPalette(t *testing.T) {
	darkCard := s.RGB(24, 28, 36)
	whiteInk := s.RGB(250, 250, 250)
	lightPopover := s.RGB(245, 245, 248)
	mutedBorder := s.RGB(80, 86, 98)
	defer theme.Configure(theme.Preferences{})
	theme.Configure(theme.Preferences{
		Palette: theme.PaletteOverrides{
			Light: &theme.PalettePatch{
				Card:           &darkCard,
				CardForeground: &whiteInk,
				Popover:        &lightPopover,
				Border:         &mutedBorder,
			},
		},
	})

	rows := fileRows()
	st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
	st.CellSelect = true
	o := fileTable(rows, st, nil)
	o.Variant = data.TableSecondary

	var colors theme.Palette
	var surfacePressed s.Color
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		surfacePressed = ui.Current().Theme().SurfacePressed
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8), s.Background(colors.Background)).Children(func() {
			ui.Button("Blur")
			data.Table(o).Style(s.Height(153))
		})
	}, 440, 280)
	tt.Frame()
	if surfacePressed.R < 200 || colors.Card != darkCard {
		t.Fatalf("test setup did not produce light Popover SurfacePressed over dark Card: surfacePressed=%v card=%v", surfacePressed, colors.Card)
	}

	if err := tt.Click("Gamma"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Blur"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if tt.Focused("Files") {
		t.Fatal("secondary table kept focus after clicking Blur")
	}

	table, _ := tt.Find("Files")
	row, _ := tt.Find("Gamma")
	img := tt.Image()
	wantFill := darkCard.Mix(whiteInk, 0.08)
	sampleX, sampleY := int(table.X)+100, int(row.Y+row.H/2)
	wantTablePixel(t, img, sampleX, sampleY, wantFill, "dark-card unfocused secondary selected cell")
	if tablePixelNear(img, sampleX, sampleY, surfacePressed, 40) {
		t.Fatalf("unfocused cell used light SurfacePressed %v over dark card", surfacePressed)
	}
	if !hasTableInk(img, row, whiteInk, 20) {
		t.Fatal("unfocused dark-card cell lost legible white CardForeground ink")
	}
}

func TestTableSecondaryUnfocusedCellPreservesWCAGContrast(t *testing.T) {
	cases := []struct {
		name     string
		card     s.Color
		ink      s.Color
		wantAway s.Color
	}{
		{
			name:     "opaque mid-gray card with white ink",
			card:     s.RGB(0x76, 0x76, 0x76),
			ink:      s.RGB(0xFF, 0xFF, 0xFF),
			wantAway: s.RGB(0, 0, 0),
		},
		{
			name:     "mid-gray card with translucent dark ink",
			card:     s.RGB(0x84, 0x84, 0x84),
			ink:      s.RGBA(0, 0, 0, 0.8),
			wantAway: s.RGB(255, 255, 255),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			renderedBaseInk := tc.ink.Over(tc.card)
			if ratio := style.ContrastRatio(renderedBaseInk, tc.card); ratio < style.MinTextContrast {
				t.Fatalf("fixture Card/CardForeground rendered contrast = %.2f, want >= %.1f", ratio, style.MinTextContrast)
			}
			defer theme.Configure(theme.Preferences{})
			theme.Configure(theme.Preferences{
				Palette: theme.PaletteOverrides{
					Light: &theme.PalettePatch{
						Card:           &tc.card,
						CardForeground: &tc.ink,
					},
				},
			})

			rows := fileRows()
			st := &data.TableState{Selection: data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1}}
			st.CellSelect = true
			o := fileTable(rows, st, nil)
			o.Variant = data.TableSecondary

			var colors theme.Palette
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				colors = theme.Colors()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(8), s.Background(colors.Background)).Children(func() {
					ui.Button("Blur")
					data.Table(o).Style(s.Height(153))
				})
			}, 440, 280)
			tt.Frame()
			if err := tt.Click("Gamma"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Blur"); err != nil {
				t.Fatal(err)
			}
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			if tt.Focused("Files") {
				t.Fatal("secondary table kept focus after clicking Blur")
			}

			table, _ := tt.Find("Files")
			row, _ := tt.Find("Gamma")
			img := tt.Image()
			sampleX, sampleY := int(table.X)+100, int(row.Y+row.H/2)
			got := img.RGBAAt(sampleX, sampleY)
			gotColor := s.RGB(got.R, got.G, got.B)
			if tablePixelNear(img, sampleX, sampleY, tc.card, 4) {
				t.Fatalf("unfocused cell fill %v is indistinguishable from Card %v", gotColor, tc.card)
			}
			wantFill := tc.card.Mix(tc.wantAway, 0.12)
			wantTablePixel(t, img, sampleX, sampleY, wantFill, "adjusted unfocused selection fill")
			renderedInk := tc.ink.Over(gotColor)
			if ratio := style.ContrastRatio(renderedInk, gotColor); ratio < style.MinTextContrast {
				t.Fatalf("unfocused cell rendered contrast (%v on %v) = %.2f, want >= %.1f", renderedInk, gotColor, ratio, style.MinTextContrast)
			}
			if !hasTableInk(img, row, renderedInk, 20) {
				t.Fatalf("unfocused cell lost legible rendered ink %v", renderedInk)
			}
		})
	}
}

func TestTableCompactRowHeightKeepsSeparatorsAndCursorBorder(t *testing.T) {
	cellFill := s.RGB(30, 90, 170)
	cellText := s.RGB(250, 240, 60)

	t.Run("secondary compact row borders and separators", func(t *testing.T) {
		rows := fileRows()
		st := &data.TableState{
			Selection:  data.TableSelection{Mode: data.TableSelectionMultiple, Row: -1},
			CellsStyle: ui.CellsStyle{Cell: cellFill, CellText: cellText},
		}
		st.CellSelect = true
		st.RowHeight = 20
		o := fileTable(rows, st, nil)
		o.Variant = data.TableSecondary

		var colors theme.Palette
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			colors = theme.Colors()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(colors.Background)).Children(func() {
				data.Table(o).Style(s.Height(120))
			})
		}, 440, 180)
		tt.Frame()
		if err := tt.Click("Alpha"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()

		table, _ := tt.Find("Files")
		img := tt.Image()
		bodyTop := int(table.Y) + int(theme.Space(8)+theme.Hairline)
		col0X := int(table.X) + 100
		col1X := int(table.X+table.W) - 70
		wantSep := colors.Border.Over(colors.Card)

		// Row 1 ("Alpha") is 20 DIP tall at [bodyTop+20, bodyTop+40).
		wantTablePixel(t, img, col0X, bodyTop+20, cellText, "compact row 1 top cursor border")
		wantTablePixel(t, img, col0X, bodyTop+39, cellText, "compact row 1 bottom cursor border")
		wantTablePixel(t, img, col0X, bodyTop+30, cellFill, "compact row 1 interior fill")
		// Unselected column in row 1 still renders its top row separator without clipping.
		wantTablePixel(t, img, col1X, bodyTop+20, wantSep, "compact row 1 unselected cell separator")
		// Row 2 ("Gamma") top separator at bodyTop+40 is visible above Card body.
		wantTablePixel(t, img, col0X, bodyTop+40, wantSep, "compact row 2 top separator")
		wantTablePixel(t, img, col0X, bodyTop+50, colors.Card, "compact row 2 unchosen body")
	})

	t.Run("primary compact row separators", func(t *testing.T) {
		rows := fileRows()
		st := &data.TableState{}
		st.RowHeight = 20
		o := fileTable(rows, st, nil)

		var colors theme.Palette
		tt := ui.NewTester(func() {
			theme.ApplyMode(false)
			colors = theme.Colors()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(colors.Background)).Children(func() {
				data.Table(o).Style(s.Height(120))
			})
		}, 440, 180)
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()

		table, _ := tt.Find("Files")
		img := tt.Image()
		bodyTop := int(table.Y) + int(theme.Space(8)+theme.Hairline)
		col0X := int(table.X) + 100
		wantSep := colors.Border.Over(colors.Background)
		wantTablePixel(t, img, col0X, bodyTop+20, wantSep, "primary compact row 1 separator")
		wantTablePixel(t, img, col0X, bodyTop+40, wantSep, "primary compact row 2 separator")
	})
}
