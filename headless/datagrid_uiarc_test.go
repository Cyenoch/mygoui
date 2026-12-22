package headless_test

import (
	"testing"

	"github.com/Cyenoch/mygoui/headless"
	"github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDataGridStyledSourceAndHeader(t *testing.T) {
	rows := ui.NewSignalFunc([]string{}, nil)
	reads := 0
	tt := ui.NewTesterWith(func() {
		uiarc.DataGrid(func() []string {
			reads++
			return rows.Get()
		}, func(v string) string { return v }, []ui.TableColumn{{Title: "Name"}},
			func(v string, col int) { ui.Text(v) },
			uiarc.TableOptions{RowHeight: 58, Style: []s.Attr{s.Height(200)}, Empty: func() { ui.Text("Empty") }},
			headless.DataGridOptions[string, string]{
				RowHeight: 36, RowLabel: func(v string) string { return v },
				HeaderCell: func(ui.Element, int) { ui.Text("Filter") },
			})
	}, 400, 260, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if _, ok := tt.Find("Empty"); !ok || reads != 1 {
		t.Fatalf("empty source read %d times", reads)
	}
	rows.Set([]string{"Ada"})
	tt.Frame()
	row, ok := tt.AccessByRole(ui.RoleRow, "Ada")
	if !ok || row.Bounds.H != 36 || reads != 2 {
		t.Fatalf("row %v, reads %d", row.Bounds, reads)
	}
	if _, ok := tt.Find("Filter"); !ok {
		t.Fatal("custom header missing")
	}
}

func TestDataGridTreeColumnOrderAndCopy(t *testing.T) {
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	tt := ui.NewTesterWith(func() {
		uiarc.TreeTable([]string{"A"}, func(v string) string { return v }, nil,
			[]uiarc.TreeTableColumn[string]{{Title: "Name", Fixed: true}, {Title: "Region"}, {Title: "Owner"}},
			func(_ string, col int, _ uiarc.TreeTableCell) { ui.Text([]string{"Ada", "East", "Kai"}[col]) },
			uiarc.TreeTableOptions[string, string]{Layout: layout, Style: []s.Attr{s.Height(220)}, CopyText: func(_ string, id string) string { return id }})
	}, 460, 280, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	layout.Set(ui.TableLayout{Order: []string{"Owner", "Name", "Owner", "unknown"}})
	tt.Frame()
	for _, pair := range [][2]string{{"Owner", "Region"}, {"Kai", "East"}} {
		left, ok1 := tt.Find(pair[0])
		right, ok2 := tt.Find(pair[1])
		if !ok1 || !ok2 || left.X >= right.X {
			t.Fatalf("order %v: %v %v", pair, left, right)
		}
	}
	if err := tt.Click("Ada"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "Name\tOwner\tRegion" {
		t.Fatalf("copied %q", got)
	}
}

func TestUIArcTreeViewNativePrefix(t *testing.T) {
	var arrow ui.Element
	tt := ui.NewTesterWith(func() {
		uiarc.TreeView([]string{"root"}, func(v string) string { return v }, func(v string) []string {
			if v == "root" {
				return []string{"child"}
			}
			return nil
		}, func(v string, _ ui.TreeRow) { ui.Text(v) }, uiarc.ListOptions{}).Prefix(func(r ui.TreeRow) {
			if r.HasChildren() {
				arrow = r.Arrow().Style(s.Size(24))
			}
			ui.Text("custom")
		})
	}, 260, 140, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if !tt.HasExactText("custom") || !arrow.Valid() {
		t.Fatal("custom prefix missing")
	}
	tt.ClickAt(arrow.Bounds().Center())
	if !tt.HasExactText("child") {
		t.Fatal("custom disclosure did not expand")
	}
	assertCleanReactivity(t, tt)
}

func TestTreeTableResizeKeepsGalleryColumnsVisible(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		columns := []uiarc.TreeTableColumn[string]{
			{ID: "Name", Title: "Cluster", MinWidth: 180},
			{ID: "Kind", Title: "Type", Width: 110},
		}
		uiarc.TreeTable([]string{"A"}, func(v string) string { return v }, nil, columns,
			func(_ string, col int, _ uiarc.TreeTableCell) { ui.Text([]string{"Alpha", "Folder"}[col]) },
			uiarc.TreeTableOptions[string, string]{Style: []s.Attr{s.Height(210)}})
	}, 460, 240, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	check := func() ui.Rect {
		t.Helper()
		var headers, cells []ui.Rect
		for _, a := range tt.AccessAll() {
			switch a.Role {
			case ui.RoleColumnHeader:
				headers = append(headers, a.Bounds)
			case ui.RoleCell:
				cells = append(cells, a.Bounds)
			}
		}
		if len(headers) != 2 || len(cells) != 2 {
			t.Fatalf("headers %v cells %v", headers, cells)
		}
		if headers[0].W < 180 || headers[1].W != 110 || headers[1].X+headers[1].W > 460 ||
			cells[1].X != headers[1].X || cells[1].W != 110 || !tt.HasExactText("Folder") {
			t.Fatalf("headers %v cells %v", headers, cells)
		}
		return headers[0]
	}
	drag := func(dx float32) {
		h := check()
		p := ui.Point{X: h.X + h.W - 4, Y: h.Center().Y}
		tt.Drag(p, ui.Point{X: p.X + dx, Y: p.Y})
	}
	initial := check()
	drag(-220)
	if check().W != 180 {
		t.Fatal("first column did not shrink")
	}
	drag(220)
	if check().W != initial.W {
		t.Fatal("first column did not grow to available width")
	}
	tt.Resize(320, 240)
	tt.Frame()
	if check().W > 210 {
		t.Fatal("resized column pushed the second column out of view")
	}
	tt.Resize(460, 240)
	tt.Frame()
	if check().W != initial.W {
		t.Fatal("lost preferred column width")
	}
	assertCleanReactivity(t, tt)
}
