package headlessexamples

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type gridService struct {
	id     int
	name   *ui.Signal[string]
	owner  *ui.Signal[string]
	region *ui.Signal[string]
}

func DataGrid() {
	rows := []*gridService{
		{id: 1, name: ui.NewSignal("api-gateway"), owner: ui.NewSignal("Daniel"), region: ui.NewSignal("us-east-1")},
		{id: 2, name: ui.NewSignal("auth-core"), owner: ui.NewSignal("Olivia"), region: ui.NewSignal("eu-west-1")},
		{id: 3, name: ui.NewSignal("billing-sync"), owner: ui.NewSignal("Marcus"), region: ui.NewSignal("us-west-2")},
		{id: 4, name: ui.NewSignal("search-index"), owner: ui.NewSignal("Chloe"), region: ui.NewSignal("ap-south-1")},
	}
	sortOrder := ui.NewSignal(ui.SortOrder{})
	selected := ui.NewSet[int]()
	cells := ui.NewSignal(ui.ColumnRange{})
	layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	report := func(message string) {
		ui.Current().AddToast(ui.Toast{ID: "grid-status", Title: message})
	}

	sortedRows := func() []*gridService {
		out := slices.Clone(rows)
		order := sortOrder.Get()
		if order.Column == "" {
			return out
		}
		slices.SortStableFunc(out, func(a, b *gridService) int {
			if order.Descending {
				a, b = b, a
			}
			switch order.Column {
			case "service":
				return cmp.Compare(a.name.Get(), b.name.Get())
			case "owner":
				return cmp.Compare(a.owner.Get(), b.owner.Get())
			case "region":
				return cmp.Compare(a.region.Get(), b.region.Get())
			default:
				return 0
			}
		})
		return out
	}

	signalFor := func(item *gridService, colID string) *ui.Signal[string] {
		switch colID {
		case "service":
			return item.name
		case "owner":
			return item.owner
		case "region":
			return item.region
		default:
			return nil
		}
	}

	columns := []ui.TableColumn{
		{ID: "#", Title: "#", Width: 40, Fixed: true, RowHeader: true, Align: s.Center},
		{ID: "service", Title: "Service", Width: 150, MinWidth: 100, Sortable: true},
		{ID: "owner", Title: "Owner", Width: 120, MinWidth: 80, Sortable: true},
		{ID: "region", Title: "Region", Width: 120, MinWidth: 80, Sortable: true},
	}

	var grid *headless.DataGridParts[*gridService, int]
	actionBtn := func(label string, onClick func()) {
		headless.Button(label).
			Style(
				s.Height(28), s.PaddingX(10), s.Radius(7), s.Cursor(s.CursorPointer),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.TextColor(s.Palette.Text), s.FontSize(12),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
			).
			OnClick(onClick).
			Children(func() { ui.Text(label) })
	}

	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(540), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
			actionBtn("Edit", func() {
				if !grid.Edit() {
					report("Select a cell to edit.")
				}
			})
			actionBtn("Copy", func() {
				if grid.Copy() == "" {
					report("Select cells to copy.")
				}
			})
			actionBtn("Paste", func() {
				if !grid.Paste() {
					report("Clipboard is empty or no target cell is selected.")
				}
			})
			actionBtn("Reset columns", func() {
				grid.ResetLayout()
				report("Column order and widths reset.")
			})
		})

		grid = headless.DataGrid(sortedRows, func(r *gridService) int { return r.id }, columns,
			func(item *gridService, col int) {
				if col == 0 {
					ui.Textf("%d", item.id).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					return
				}
				if sig := signalFor(item, columns[col].ID); sig != nil {
					ui.EditableText(sig).Style(s.Width(s.Fill), s.FontSize(13))
				}
			},
			headless.DataGridOptions[*gridService, int]{
				Label:         "Services grid",
				Selected:      selected,
				Cells:         cells,
				Layout:        layout,
				Sort:          sortOrder,
				RowHeight:     38,
				TypeToEdit:    true,
				TabMovesCells: true,
				RowLabel:      func(r *gridService) string { return r.name.Peek() },
				OnActivate:    func(*gridService) { grid.Edit() },
				CopyText: func(item *gridService, colID string) string {
					if sig := signalFor(item, colID); sig != nil {
						return sig.Peek()
					}
					return ""
				},
				OnClipboardWrite: func(tsv string, err error) {
					if err != nil {
						report("Clipboard write failed: " + err.Error())
						return
					}
					report(fmt.Sprintf("Copied %d bytes of TSV.", len(tsv)))
				},
				OnPaste: func(edits []headless.DataGridCell[*gridService]) {
					for _, edit := range edits {
						if sig := signalFor(edit.Item, edit.Column); sig != nil {
							sig.Set(edit.Value)
						}
					}
					report(fmt.Sprintf("Cells updated: %d", len(edits)))
				},
			},
		)

		grid.Table.CellsStyle(ui.CellsStyle{
			Cell:     s.Palette.Accent.Alpha(0.16),
			CellText: s.Palette.Text,
			Row:      s.Palette.Accent.Alpha(0.05),
		}).Style(
			s.Width(s.Fill), s.Height(210), s.Radius(10), s.Overflow(s.Clip),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		)
	})
}
