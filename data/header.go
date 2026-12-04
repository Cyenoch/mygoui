package data

import (
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

type headerGeometryKey struct{}

type headerDragKey struct{}

type headerDragState struct {
	dx     float32
	moving bool
}

// wrapHeaderCell preserves the dragged movable header's pressed fill while
// TableSecondary clears SurfacePressed on the theme shared with body rows.
func (tl *tableLayout) wrapHeaderCell(c *ui.Context, cols []ui.TableColumn, original *ui.Theme, prev func(ui.Element, int), dragFill ui.Color) func(ui.Element, int) {
	return func(cell ui.Element, col int) {
		if prev != nil {
			cur := c.Theme()
			c.SetTheme(original)
			prev(cell, col)
			c.SetTheme(cur)
		}
		if col < 0 || col >= len(cols) || cols[col].Fixed {
			return
		}
		d := ui.Local(cell, headerDragKey{}, func() headerDragState { return headerDragState{} })
		if dx, _, held := cell.Dragged(); held {
			d.dx += dx
			if !d.moving && (d.dx > 4 || d.dx < -4) {
				d.moving = true
			}
			if d.moving {
				// Keep the dragged header above adjacent columns in both drag
				// directions without escaping the header row's stacking context.
				cell.ZIndex(1).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(r, dragFill, 0)
				})
			}
			return
		}
		*d = headerDragState{}
	}
}

// MyGo 0.7.1 shares header and row colors. Restore header affordances using
// native cells' committed column geometry, without changing native input.
func (tl *tableLayout) decorateHeader(c *ui.Context, table ui.Element, cols []ui.TableColumn) {
	ready := ui.Local(table, headerGeometryKey{}, func() bool { return false })
	if !*ready {
		*ready = true
		c.AnimationFrame()
	}
	x, y, over := table.PointerPosition()
	bounds := table.LayoutBounds()
	px := bounds.X + x
	hover, grip, border := c.Theme().SurfaceHover, c.Theme().Accent, c.Theme().Border
	rtl := c.Direction() == ui.RightToLeft
	focus := table.FocusVisible()
	chrome := tableChrome(tl.o, tl.colors, true)
	table.Draw(func(p *ui.Painter, r ui.Rect) {
		tl.body = tableBody(r, true)
		chrome(p, r)
		if !over || y < 0 || y >= theme.Space(8) {
			return
		}
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: theme.Space(8)}, 0, func() {
			for i, box := range tl.headers {
				if cols[i].Sortable && px >= box.X && px < box.X+box.W {
					p.Fill(ui.Rect{X: box.X, Y: r.Y, W: box.W, H: theme.Space(8)}, hover, 0)
				}
			}
		})
	})
	table.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if focus {
			p.FocusRing(r, [4]float32{})
		}
		p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: theme.Space(8)}, 0, func() {
			for i, box := range tl.headers {
				col := cols[i]
				if box.W == 0 || col.Fixed {
					continue
				}
				end := box.X + box.W
				lo, hi := end-8, end
				if rtl {
					end = box.X + 1
					lo, hi = box.X, box.X+8
				}
				// Native tables omit the outer edge of a final flex column.
				if col.Width == 0 && tl.st.List.Columns.Widths[col.ID] == 0 &&
					(!rtl && end >= r.X+r.W || rtl && box.X <= r.X) {
					continue
				}
				color := border
				if over && y >= 0 && y < theme.Space(8) && px >= lo && px < hi {
					color = grip
				}
				p.Fill(ui.Rect{X: end - 1, Y: r.Y + theme.Space(8)/4, W: 1, H: theme.Space(8) / 2}, color, 0)
			}
		})
	})
}
