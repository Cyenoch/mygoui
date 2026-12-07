package data_test

import (
	"testing"

	"github.com/Cyenoch/mygoui/data"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestTableColumnResize proves that Resizable is wired to the toolkit's header
// drag. The column's right edge is ten DIPs past the end-aligned header text
// (the toolkit's cell padding), where its resize handle sits.
func TestTableColumnResize(t *testing.T) {
	rows := fileRows()
	st := &data.TableState{}
	o := data.TableOptions{
		Label: "Files",
		Columns: []data.TableColumnOptions{
			{
				ID: "name", Header: "Name", Resizable: true,
				Cell: func(cell data.TableCell) ui.Element {
					return ui.Text(rows[cell.Row.Index].name)
				},
			},
			{
				ID: "size", Header: "Size", Width: 90, MinWidth: 60, Resizable: true, Align: s.End,
				Cell: func(cell data.TableCell) ui.Element {
					return ui.Text("1234")
				},
			},
		},
		Rows: len(rows), State: st,
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		data.Table(o).Style(s.Grow(1))
	}, 520, 320)
	rect, ok := tt.Find("Size")
	if !ok {
		t.Fatal("Size header missing")
	}
	edge := rect.X + rect.W - 2
	y := rect.Y + rect.H/2
	tt.Press(ui.Point{X: edge, Y: y}, 0)
	tt.MoveTo(ui.Point{X: edge + 30, Y: y})
	tt.Release(ui.Point{X: edge + 30, Y: y})
	if w := st.Columns.Peek().Widths["size"]; w != 120 {
		t.Fatalf("resized width = %v, want 120", w)
	}
}
