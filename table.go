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
	Borderless                   bool
}

const defaultTableRowHeight float32 = 48

var (
	tableFace = style.Of(style.Overflow(style.Clip), style.MinHeight(0), style.Radius(Radii.Control))
	tableRow  = style.Of(inputMotion, accentRowColors)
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

// DataTable returns MyGo's table for Sort, Select, CellSelect and TypeToEdit,
// styled to match uiarc's bordered container, subtle row dividers, gentle
// hover wash, and restrained selection tint without vertical column rules.
func DataTable[Item any, Key comparable, Items ui.ListValue[Item]](items Items, key func(Item) Key, columns []ui.TableColumn, cell func(Item, int), options TableOptions) *ui.TableElement[Item, Key] {
	tokens := CurrentTokens()
	wrappedCell := func(item Item, col int) {
		var align style.Alignment
		if col >= 0 && col < len(columns) {
			align = columns[col].Align
		}
		// Natural-height Row keeps children carrying AlignSelf(Start) (Tag/Badge/Button) centered in the 48px cell.
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Justify(align), style.Gap(4), style.Overflow(style.Clip)).
			Children(func() { cell(item, col) })
	}
	var table *ui.TableElement[Item, Key]
	if source, ok := any(items).(func() []Item); ok && options.Empty != nil {
		rows := ui.NewMemoFunc(source, nil)
		table = ui.Table(rows, key, columns, wrappedCell)
		collectionEmpty(table.Element, table.Rows, rows, options.Empty)
	} else {
		table = ui.Table(items, key, columns, wrappedCell)
		if options.Empty != nil {
			switch source := any(items).(type) {
			case []Item:
				if len(source) == 0 {
					table.Rows.Hidden(true)
					table.Children(options.Empty)
				}
			case ui.Reader[[]Item]:
				collectionEmpty(table.Element, table.Rows, source, options.Empty)
			}
		}
	}
	table.Element.Style(tableFace, collectionContainerStyle(tokens, options.Borderless))
	namedControl(table.Element, options.Label, options.Style)

	table.Rows.SelectionColor(style.Palette.Accent.Alpha(.08)).
		SelectionTextColor(style.Palette.Text).
		MoveAnimation(defaults.Spring.Smooth).
		RowStyle(style.Of(tableRow, style.Of(options.RowStyle...))).
		Dividers(style.Rule{Width: 1, Color: style.LightDark(light.BorderSubtle, dark.BorderSubtle)})

	rowHeight := options.RowHeight
	if rowHeight <= 0 {
		rowHeight = defaultTableRowHeight
	}
	table.RowHeight(rowHeight)

	table.HeaderCell(func(header ui.Element, column int) {
		interactive := column >= 0 && column < len(columns) && (columns[column].Sortable || columns[column].RowHeader)
		header.Style(inputMotion, style.Dynamic(func() style.Attr {
			t := tokens()
			base := style.Of(style.Background(t.Surface), style.TextColor(t.TextMuted))
			if interactive {
				base = style.Of(base, style.Hover(style.Background(t.SurfaceHover), style.TextColor(t.Foreground)))
			}
			return base
		})).Style(options.HeaderStyle...)
		if len(options.HeaderStyle) == 0 {
			// Mask MyGo's native vertical column resize tick "|" while keeping the drag hitbox intact.
			header.DrawOver(func(p *ui.Painter, r ui.Rect) {
				t := TokensOf(p.Theme())
				fill := t.Surface
				if interactive && p.Hovered() {
					fill = t.SurfaceHover
				}
				x := r.X + r.W - 2
				p.Fill(ui.Rect{X: x, Y: r.Y + 1, W: 2, H: max(r.H-2, 0)}, fill, 0)
			})
		}
	})
	return table
}
