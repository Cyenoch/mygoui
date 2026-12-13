package data

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// decorateHeaderCell restores header hover, drag fill, and resize grips on
// TableSecondary while the shared native table theme suppresses square row
// paints and the native header divider.
func (tl *tableLayout) decorateHeaderCell(cell ui.Element, col int, cols []ui.TableColumn, original *ui.Theme, dragFill s.Color, boardRect *ui.Rect, prev func(ui.Element, int)) {
	if prev != nil {
		ui.Themed(original).Children(func() {
			prev(cell, col)
		})
	}
	if col < 0 || col >= len(cols) {
		return
	}
	tc := cols[col]
	if tc.Sortable && !tc.RowHeader {
		cell.Style(s.Hover(s.Background(original.SurfaceHover)))
	}
	if tc.Fixed {
		return
	}

	c := ui.Current()
	dragging := ui.NewSignal(false)
	gripHover := ui.NewSignal(false)
	var pressX float32
	var pressed bool

	cell.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed = true
				pressX = ev.Window.X
				dragging.Set(false)
			}
		case ui.PointerMove:
			if pressed && !dragging.Peek() && (ev.Window.X-pressX > 4 || pressX-ev.Window.X > 4) {
				dragging.Set(true)
			}
		case ui.PointerRelease, ui.PointerCancel:
			pressed = false
			dragging.Set(false)
		}
	})
	cell.OnPointerMove(func(x, y float32) {
		size := cell.Size().Peek()
		inY := y >= 0 && y < theme.Space(8)
		rtl := c.Direction() == ui.RightToLeft
		inEdge := (!rtl && x >= size.Width-8 && x < size.Width) || (rtl && x >= 0 && x < 8)
		gripHover.Set(inY && inEdge)
	})
	cell.OnHover(func(in bool) {
		if !in {
			gripHover.Set(false)
		}
	})

	cell.Style(s.Dynamic(func() s.Attr {
		if dragging.Get() {
			return s.ZIndex(1)
		}
		return s.Of()
	}))
	ui.Effect(func() {
		_ = dragging.Get()
		_ = gripHover.Get()
		cell.Repaint()
	})

	cell.Draw(func(p *ui.Painter, r ui.Rect) {
		if dragging.Peek() {
			p.Fill(r, dragFill, 0)
		}
	})
	cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W == 0 {
			return
		}
		// Native tables omit the outer edge of a final flex column.
		var widths map[string]float32
		if tl.st.Columns != nil {
			widths = tl.st.Columns.Peek().Widths
		}
		if tc.Width == 0 && widths[tc.ID] == 0 && boardRect.W > 0 {
			rtl := c.Direction() == ui.RightToLeft
			if !rtl && r.X+r.W >= boardRect.X+boardRect.W || rtl && r.X <= boardRect.X {
				return
			}
		}
		end := r.X + r.W
		if c.Direction() == ui.RightToLeft {
			end = r.X + 1
		}
		color := original.Border
		if gripHover.Peek() {
			color = original.Accent
		}
		p.Fill(ui.Rect{X: end - 1, Y: r.Y + theme.Space(8)/4, W: 1, H: theme.Space(8) / 2}, color, 0)
	})
}
