package list

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortableItem is one row of a SortableList. ID is its stable identity: the
// row keeps its focus and state as the order changes. Content replaces the
// Label text, which still names the row's handle.
type SortableItem struct {
	ID      string
	Label   string
	Content func()
}

// SortableListOptions configures a reorderable list. Items are caller-owned
// and never modified: OnMove reports that the item at from goes to index to,
// counted after its removal, and the caller applies it.
type SortableListOptions struct {
	Items        []SortableItem
	ItemsFunc    func() []SortableItem
	Label        string
	Disabled     bool
	DisabledFunc func() bool
	OnMove       func(from, to int)
}

// SortableList shows rows the user reorders by dragging a row's grip handle,
// the other rows making room as it passes, or with Alt+Up and Alt+Down while
// the handle has the focus. Escape cancels a drag. Each row tells assistive
// technology its place, the grip its keys, and a move is read out.
func SortableList(o SortableListOptions) ui.Element {
	c := ui.Current()
	gap := theme.Scale(theme.Space(2))
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(gap)).Role(ui.RoleList)
	if o.Label != "" {
		root.Label(o.Label)
	}
	getItems := func() []SortableItem {
		if o.ItemsFunc != nil {
			return o.ItemsFunc()
		}
		return o.Items
	}
	isDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}

	activeID := ui.NewSignal("")
	activeIdx := ui.NewSignal(-1)
	overIdx := ui.NewSignal(-1)
	dySig := ui.NewSignal(float32(0))
	var startWinY float32
	var dragBounds []ui.Rect
	var snapGen uint64
	var cancelledID string
	rowEls := map[string]ui.Element{}

	moveItem := func(from, to int) {
		items := getItems()
		if from == to || from < 0 || to < 0 || from >= len(items) || to >= len(items) || o.OnMove == nil {
			return
		}
		c.Announce(fmt.Sprintf(locale.M().MovedTo, items[from].Label, to+1, len(items)))
		o.OnMove(from, to)
	}

	ids := func() []string {
		items := getItems()
		out := make([]string, len(items))
		for i := range items {
			out[i] = items[i].ID
		}
		return out
	}

	root.Children(func() {
		ui.For(ids, func(id string) string { return id }, func(id string) {
			findItem := func() (SortableItem, int, int) {
				items := getItems()
				for i := range items {
					if items[i].ID == id {
						return items[i], i, len(items)
					}
				}
				return SortableItem{ID: id}, -1, len(items)
			}
			it, _, _ := findItem()
			lifted := ui.NewMemo(func() bool { return activeID.Get() == id })

			m := theme.Motion()
			shiftAnim := ui.NewAnimated(0, ui.Animation{Duration: m.Shift, Ease: m.Ease})
			rowSnap := snapGen
			ui.Watch(func() float32 {
				act := activeIdx.Get()
				ov := overIdx.Get()
				_, idx, _ := findItem()
				if act < 0 || len(dragBounds) == 0 || idx < 0 || idx >= len(dragBounds) {
					return 0
				}
				return sortShiftOf(dragBounds, act, ov, idx, gap)
			}, func(shift, _ float32) {
				if rowSnap != snapGen {
					rowSnap = snapGen
					if shift == 0 {
						shiftAnim.Jump(0)
						return
					}
				}
				shiftAnim.Animate(shift, ui.Animation{Duration: m.Shift, Ease: m.Ease})
			})

			row := sortRow(lifted)
			row = row.Style(
				s.Y(func() float32 {
					if lifted.Get() {
						return dySig.Get()
					}
					return shiftAnim.Get()
				}),
				s.ZIndex(func() int {
					if lifted.Get() {
						return 1
					}
					return 0
				}),
			)
			if it.Label != "" {
				row.Label(it.Label)
			}
			rowEls[id] = row
			ui.OnCleanup(func() { delete(rowEls, id) })
			ui.Effect(func() {
				cur, idx, n := findItem()
				if idx >= 0 {
					row.PositionInSet(idx+1, n)
				}
				if cur.Label != "" {
					row.Label(cur.Label)
				}
			})

			row.Children(func() {
				h := sortHandle(it, isDisabled)
				var held bool
				cancelDrag := func() {
					held = false
					if activeID.Peek() == id {
						cancelledID = id
						activeID.Set("")
						activeIdx.Set(-1)
						overIdx.Set(-1)
						dySig.Set(0)
					}
				}
				h.OnPointer(func(ev ui.PointerEvent) {
					if ev.Button != 0 && ev.Kind == ui.PointerPress {
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						if isDisabled() || o.OnMove == nil {
							return
						}
						if cancelledID == id {
							cancelledID = ""
						}
						items := getItems()
						_, idx, n := findItem()
						if idx < 0 {
							return
						}
						dragBounds = make([]ui.Rect, n)
						for i, x := range items {
							if el, ok := rowEls[x.ID]; ok && el.Valid() {
								dragBounds[i] = el.LayoutBounds()
							}
						}
						held = true
						startWinY = ev.Window.Y
						dySig.Set(0)
						activeID.Set(id)
						activeIdx.Set(idx)
						overIdx.Set(idx)
					case ui.PointerMove:
						if !held || cancelledID == id || activeID.Peek() != id {
							return
						}
						if isDisabled() {
							cancelDrag()
							return
						}
						act := activeIdx.Peek()
						if act < 0 || act >= len(dragBounds) {
							return
						}
						rawDy := ev.Window.Y - startWinY
						clamped := sortClamp(dragBounds, act, rawDy)
						dySig.Set(clamped)
						overIdx.Set(sortOver(dragBounds, act, clamped))
					case ui.PointerRelease:
						if !held {
							return
						}
						held = false
						if cancelledID == id {
							cancelledID = ""
							return
						}
						if activeID.Peek() != id {
							return
						}
						from, to := activeIdx.Peek(), overIdx.Peek()
						snapGen++
						activeID.Set("")
						activeIdx.Set(-1)
						overIdx.Set(-1)
						dySig.Set(0)
						shiftAnim.Jump(0)
						moveItem(from, to)
					case ui.PointerCancel:
						held = false
						cancelledID = ""
						if activeID.Peek() == id {
							activeID.Set("")
							activeIdx.Set(-1)
							overIdx.Set(-1)
							dySig.Set(0)
						}
					}
				})
				h.OnShortcut(0, ui.KeyEscape, cancelDrag)
				stepMove := func(delta int) {
					if isDisabled() || o.OnMove == nil || activeID.Peek() != "" {
						return
					}
					_, idx, n := findItem()
					to := idx + delta
					if idx >= 0 && to >= 0 && to < n {
						moveItem(idx, to)
					}
				}
				h.OnShortcut(ui.Alt, ui.KeyUp, func() { stepMove(-1) })
				h.OnShortcut(ui.Alt, ui.KeyDown, func() { stepMove(1) })

				body := ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center))
				body.Children(func() {
					cur, _, _ := findItem()
					if cur.Content != nil {
						cur.Content()
						return
					}
					style.Text(ui.Text(cur.Label), theme.SM())
				})
			})
		})
	})
	return root
}

func sortRow(lifted *ui.Memo[bool]) ui.Element {
	c := ui.Current()
	return ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Gap(theme.Scale(theme.Space(1))),
		s.Padding(theme.Scale(theme.Space(1.5)), theme.Scale(theme.Space(3)), theme.Scale(theme.Space(1.5)), theme.Scale(theme.Space(1.5))),
		s.Radius(theme.RadiusScale().LG),
		s.Background(func() s.Color { return theme.ColorsFor(c).Card }),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).CardForeground }),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.Shadow(func() []s.BoxShadow {
			if lifted.Get() {
				return style.BoxShadows(theme.OverlayShadows(c.Theme().Dark))
			}
			return nil
		}),
	).Role(ui.RoleListItem)
}

// sortHandle builds a row's grip.
func sortHandle(it SortableItem, disabled func() bool) ui.Element {
	c := ui.Current()
	side := theme.ScaleFor(c, theme.Space(7))
	radius := theme.RadiusScale().MD
	label := locale.M().Reorder
	if it.Label != "" {
		label += " " + it.Label
	}
	h := ui.ButtonBase().Style(
		s.Width(side), s.Height(side),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
		s.Cursor(s.CursorGrab),
		s.Pressed(s.Cursor(s.CursorGrabbing)),
		s.Radius(radius),
		s.Overflow(s.Clip),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
			if disabled() {
				return s.Transparent, s.Transparent, s.Transparent
			}
			acc := theme.ColorsFor(c).Accent
			return s.Transparent, acc, acc
		}),
	).FocusRing(true).
		Disabled(disabled).
		Label(label).
		KeyShortcuts(ui.Alt, ui.KeyUp).KeyShortcuts(ui.Alt, ui.KeyDown)
	h.Children(func() {
		glyph := theme.Scale(theme.IconMD)
		ui.Icon(lucide.GripVertical()).Style(s.Width(glyph), s.Height(glyph), s.NoShrink(true))
	})
	return h
}

// sortClamp keeps the held row between the first and the last row.
func sortClamp(bounds []ui.Rect, active int, dy float32) float32 {
	a, first, last := bounds[active], bounds[0], bounds[len(bounds)-1]
	return min(max(dy, first.Y-a.Y), last.Y+last.H-a.Y-a.H)
}

// sortOver returns the place whose row center is nearest the held row's.
func sortOver(bounds []ui.Rect, active int, dy float32) int {
	center := bounds[active].Y + bounds[active].H/2 + dy
	best, far := active, float32(-1)
	for i, b := range bounds {
		d := b.Y + b.H/2 - center
		if d < 0 {
			d = -d
		}
		if far < 0 || d < far {
			best, far = i, d
		}
	}
	return best
}

// sortShiftOf is how far row i moves aside for the held row going to over.
func sortShiftOf(bounds []ui.Rect, active, over, i int, gap float32) float32 {
	if active < 0 {
		return 0
	}
	room := bounds[active].H + gap
	switch {
	case active < i && i <= over:
		return -room
	case over <= i && i < active:
		return room
	}
	return 0
}
