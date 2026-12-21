// Package stacktable adapts typed mygostack/table models to mygoui tables and pagination.
package stacktable

import (
	"github.com/Cyenoch/mygostack/table"
	"github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
)

// DataTable mounts a mygoui DataTable backed by a mygostack table model.
// The model must be constructed with table.ColumnLayout().
//
// Cells receive the typed Row[T] and the mounted column ID from m.UIColumns()
// so reordering or hiding columns keeps cell rendering aligned. Rebuild the
// table subtree with ui.DynamicOn(m.ColumnsVersion().Get, ...) when visibility,
// pins or order change. Width drags are handled in place via Columns(m.Layout()).
func DataTable[T any](m *table.Table[T], cell func(table.Row[T], string), opts uiarc.TableOptions) *ui.TableElement[table.Row[T], string] {
	if m == nil || m.Layout() == nil {
		panic("stacktable: DataTable requires a non-nil table with table.ColumnLayout()")
	}
	if cell == nil {
		panic("stacktable: cell callback is required")
	}
	cols := m.UIColumns()
	tb := uiarc.DataTable(m.Rows, table.Row[T].ID, cols, func(row table.Row[T], col int) {
		if col >= 0 && col < len(cols) {
			cell(row, cols[col].ID)
		} else if row.IsGroup() {
			cell(row, "")
		}
	}, opts)
	tb.Columns(m.Layout())
	if sortBy := m.SortBy(); sortBy != nil {
		tb.SortBy(sortBy)
	}
	if selected := m.Selected(); selected != nil {
		tb.SelectMany(selected)
	}
	if m.Grouped() {
		tb.Header(table.Row[T].IsGroup)
	}
	return tb
}
