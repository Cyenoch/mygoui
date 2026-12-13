package data

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// buildEmpty builds a table with no rows: the same native header a populated
// table shows, so sorting, column resizing and column order keep working above
// the empty slot.
func buildEmpty(o TableOptions, st *TableState, tl *tableLayout, cols []ui.TableColumn, chrome func(p *ui.Painter, r ui.Rect), isLoading func() bool) {
	c := ui.Current()
	board := ui.Column().Style(s.Grow(1), s.MinWidth(0)).Busy(isLoading)
	var boardRect ui.Rect
	if chrome != nil {
		board.Draw(func(p *ui.Painter, r ui.Rect) {
			boardRect = r
			chrome(p, r)
		})
	}
	board.Children(func() {
		if len(cols) > 0 {
			original := ui.Untrack(c.Theme)
			makeHeader := func() {
				height := theme.Space(8) + theme.Hairline
				if o.Variant == TableSecondary {
					height = theme.Space(8)
				}
				tb := ui.Table([]tableRowEntry(nil), rowEntryKey, cols, func(tableRowEntry, int) {}).
					Sort(st.sortSig).
					Columns(st.Columns).
					Style(s.Height(height), s.NoShrink(true), s.MinWidth(0), s.FontSize(theme.Scale(14))).
					Label(o.Label)
				if o.Variant == TableSecondary {
					tb.HeaderCell(func(cell ui.Element, col int) {
						tl.decorateHeaderCell(cell, col, cols, original, original.SurfacePressed.Over(tl.colors.Background), &boardRect, nil)
					})
				}
				tb.OnChange(func() {
					if so := st.sortSig.Peek(); (TableSort{Column: so.Column, Descending: so.Descending} != st.Sort) {
						st.Sort = TableSort{Column: so.Column, Descending: so.Descending}
						st.lastSort = st.Sort
						if o.OnSort != nil {
							o.OnSort(st.Sort)
						}
					}
				})
			}
			if o.Variant == TableSecondary {
				ui.Themed(secondaryRowTheme(original, false)).
					Style(s.Background(s.Transparent), s.NoShrink(true)).
					Children(makeHeader)
				ui.Box().Style(s.Height(theme.Hairline), s.NoShrink(true))
			} else {
				makeHeader()
			}
		}
		body := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.Space(6)))
		body.Children(func() {
			if o.Empty != nil {
				o.Empty()
				return
			}
			style.Text(ui.Text(locale.M().Empty), theme.SM()).
				Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted })).
				Role(ui.RoleStatus)
		})
	})
}
