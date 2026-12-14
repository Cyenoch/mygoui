package mygoui

import (
	"fmt"
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultReorderRowHeight float32 = 56

// ReorderableOptions configures a ReorderableList.
type ReorderableOptions[Item any, Key comparable] struct {
	Label        string
	Style        []s.Attr
	RowStyle     []s.Attr
	RowHeight    float32
	Selected     *ui.Signal[Key]
	OnReorder    func(rows []int, to int)
	RowLabel     func(Item) string
	ShowPosition bool
	Borderless   bool
}

var (
	reorderRowFace = s.Of(
		choiceRow, s.Gap(12), s.Padding(7, 14, 7, 7), s.Radius(collectionRowRadius),
		s.BorderWidth(1), s.BorderColor(s.Transparent),
		ui.Animate(&ui.Transition{Animation: defaults.Spring.Snappy, Colors: true, Shadow: true, Pose: true}),
		neutralRowColors,
	)
	reorderHandleFace = s.Of(
		s.Size(36), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Cursor(s.CursorGrab), inputMotion,
	)
)

// ReorderableList renders a bordered list whose rows can be reordered by
// dragging or with Alt+Up / Alt+Down while keeping selection and focus intact.
func ReorderableList[Item any, Key comparable, Items ui.ListValue[Item]](
	items Items,
	key func(Item) Key,
	row func(Item, ui.ListRow),
	options ReorderableOptions[Item, Key],
) *ui.ListElement[Item, Key] {
	tokens := CurrentTokens()
	selected := options.Selected
	if selected == nil {
		selected = ui.NewSignal(*new(Key))
	}
	readItems := readListValue[Item](items)

	moveItems := func(rows []int, to int) {
		if options.OnReorder != nil {
			options.OnReorder(rows, to)
			return
		}
		if sig, ok := any(items).(*ui.Signal[[]Item]); ok {
			sig.Set(ui.MoveItems(sig.Peek(), rows, to))
		}
	}

	var list *ui.ListElement[Item, Key]
	list = ui.List(items, key, func(item Item, lr ui.ListRow) {
		dragging := ui.NewSignal(false)
		lr.Element().OnDragging(dragging.Set).Style(s.Dynamic(func() s.Attr {
			if !dragging.Get() {
				return s.Attr{}
			}
			t := tokens()
			return s.Of(
				s.Background(t.SurfaceRaised),
				s.BorderColor(t.BorderStrong),
				s.Scale(1.015),
				t.Shadows.FloatingAttr(),
			)
		}))

		ui.Box().Group().
			BaseStyle(reorderHandleFace).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if dragging.Get() {
					return s.Of(s.Background(t.Border), s.TextColor(t.Foreground), s.Cursor(s.CursorGrabbing))
				}
				return s.Of(
					s.Background(t.SurfaceMuted), s.TextColor(t.TextMuted),
					s.Hover(s.Background(t.Border), s.TextColor(t.Foreground)),
				)
			})).
			Children(func() {
				ui.Icon(lucide.GripVertical()).BaseStyle(s.Size(16), s.NoShrink(true)).AccessHidden(true)
			})

		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center)).Children(func() {
			row(item, lr)
		})

		if options.ShowPosition {
			ui.Text(func() string {
				return fmt.Sprintf("%02d", lr.Index()+1)
			}).BaseStyle(s.FontSize(TypeScale.XS), s.FontFeatures("tnum"), s.NoShrink(true)).
				Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
		}
	})

	rowHeight := options.RowHeight
	if rowHeight <= 0 {
		rowHeight = defaultReorderRowHeight
	}
	styleList(list, reorderRowFace, rowHeight, ListOptions{
		Label:      options.Label,
		Style:      options.Style,
		RowStyle:   options.RowStyle,
		RowHeight:  rowHeight,
		Borderless: options.Borderless,
	}, tokens)

	if options.RowLabel != nil {
		list.RowLabel(options.RowLabel)
	}
	list.Select(selected).
		MoveAnimation(defaults.Spring.Smooth).
		Reorder(moveItems).
		Dividers(s.Rule{Width: 1, Color: s.LightDark(light.BorderSubtle, dark.BorderSubtle)})

	list.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != ui.Alt || (k.Key != ui.KeyUp && k.Key != ui.KeyDown) {
			return false
		}
		curList := ui.Untrack(readItems)
		if len(curList) < 2 {
			return false
		}
		curKey := selected.Peek()
		idx := slices.IndexFunc(curList, func(it Item) bool { return key(it) == curKey })
		if idx < 0 {
			return false
		}
		if k.Key == ui.KeyUp {
			if idx == 0 {
				return true
			}
			moveItems([]int{idx}, idx-1)
			list.ScrollTo(idx-1, 0)
			list.Focus()
			return true
		}
		if idx+1 >= len(curList) {
			return true
		}
		moveItems([]int{idx}, idx+2)
		list.ScrollTo(idx+1, 0)
		list.Focus()
		return true
	})

	return list
}
