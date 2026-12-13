package mygoui

import (
	"slices"

	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TableOptions struct {
	Label                        string
	Style, RowStyle, HeaderStyle []style.Attr
	RowHeight                    float32
	Empty                        func()
}

var (
	tableFace = style.Of(listFace, style.Overflow(style.Clip))
	tableRow  = style.Of(style.BorderWidth(0, 0, 1, 0), rowHover)
)

// TableRows filters before sorting without mutating items. With no predicate
// and no sort column the result shares the input slice. Treat it as read-only.
func TableRows[Item any](items []Item, match func(Item) bool, order ui.SortOrder, compare func(column string, left, right Item) int) []Item {
	rows := items
	if match != nil {
		rows = nil
		for _, item := range items {
			if match(item) {
				rows = append(rows, item)
			}
		}
	} else if order.Column != "" {
		rows = slices.Clone(items)
	}
	if order.Column != "" {
		slices.SortStableFunc(rows, func(left, right Item) int {
			if order.Descending {
				left, right = right, left
			}
			return compare(order.Column, left, right)
		})
	}
	return rows
}

// DataTable returns MyGo's table for Sort, Select, CellSelect and TypeToEdit.
// The cell callback owns content, not the native cell chrome or editor.
// Opt into VirtualColumns only on read-only tables: in beta.12 it prevents
// TypeToEdit from activating the selected cell's text input.
func DataTable[Item any, Key comparable, Items ui.ListValue[Item]](items Items, key func(Item) Key, columns []ui.TableColumn, cell func(Item, int), options TableOptions) *ui.TableElement[Item, Key] {
	var table *ui.TableElement[Item, Key]
	if source, ok := any(items).(func() []Item); ok && options.Empty != nil {
		rows := ui.NewMemoFunc(source, nil)
		table = ui.Table(rows, key, columns, cell)
		tableEmpty(table, rows, options.Empty)
	} else {
		table = ui.Table(items, key, columns, cell)
		if options.Empty != nil {
			switch source := any(items).(type) {
			case []Item:
				if len(source) == 0 {
					table.Rows.Hidden(true)
					table.Children(options.Empty)
				}
			case ui.Reader[[]Item]:
				tableEmpty(table, source, options.Empty)
			}
		}
	}
	namedControl(table.Element.BaseStyle(tableFace), options.Label, options.Style)
	table.Rows.RowStyle(style.Of(tableRow, style.Of(options.RowStyle...)))
	if options.RowHeight > 0 {
		table.RowHeight(options.RowHeight)
	}
	if len(options.HeaderStyle) != 0 {
		table.HeaderCell(func(header ui.Element, column int) { header.Style(options.HeaderStyle...) })
	}
	return table
}

func tableEmpty[Item any, Key comparable](table *ui.TableElement[Item, Key], rows ui.Reader[[]Item], render func()) {
	empty := func() bool { return len(rows.Get()) == 0 }
	table.Rows.Hidden(empty)
	table.Children(func() { ui.Show(empty, render) })
}
