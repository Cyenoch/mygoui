package stacktable

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/table"
	"github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type pageSlotKind uint8

const (
	pageSlotHidden pageSlotKind = iota
	pageSlotNumber
	pageSlotEllipsis
)

type pageSlot struct {
	kind pageSlotKind
	page int
}

const maxPaginationSlots = 7

func computePaginationSlots(current, total int) [maxPaginationSlots]pageSlot {
	var slots [maxPaginationSlots]pageSlot
	if total <= 0 {
		return slots
	}
	if total <= maxPaginationSlots {
		for i := range total {
			slots[i] = pageSlot{kind: pageSlotNumber, page: i + 1}
		}
		return slots
	}
	switch {
	case current <= 4:
		for i := range 5 {
			slots[i] = pageSlot{kind: pageSlotNumber, page: i + 1}
		}
		slots[5] = pageSlot{kind: pageSlotEllipsis}
		slots[6] = pageSlot{kind: pageSlotNumber, page: total}
	case current >= total-3:
		slots[0] = pageSlot{kind: pageSlotNumber, page: 1}
		slots[1] = pageSlot{kind: pageSlotEllipsis}
		for i := range 5 {
			slots[2+i] = pageSlot{kind: pageSlotNumber, page: total - 4 + i}
		}
	default:
		slots[0] = pageSlot{kind: pageSlotNumber, page: 1}
		slots[1] = pageSlot{kind: pageSlotEllipsis}
		slots[2] = pageSlot{kind: pageSlotNumber, page: current - 1}
		slots[3] = pageSlot{kind: pageSlotNumber, page: current}
		slots[4] = pageSlot{kind: pageSlotNumber, page: current + 1}
		slots[5] = pageSlot{kind: pageSlotEllipsis}
		slots[6] = pageSlot{kind: pageSlotNumber, page: total}
	}
	return slots
}

// Pagination renders a controlled page bar backed directly by a table model.
// Page numbers display as 1-based (0 when empty) while clicks update the
// model's zero-based PageIndex.
func Pagination[T any](m *table.Table[T], opts mygoui.PaginationOptions) ui.Element {
	if m == nil {
		panic("stacktable: Pagination requires a non-nil table")
	}
	tokens := mygoui.CurrentTokens()
	window := ui.Current()

	page := func() int {
		if m.PageCount() == 0 {
			return 0
		}
		return m.PageIndex() + 1
	}
	goTo := func(target int) {
		total := m.PageCount()
		if total == 0 || m.PageSize() == 0 {
			return
		}
		clamped := max(1, min(target, total))
		m.SetPageIndex(clamped - 1)
	}

	stepButton := func(step int, label string, override mygoui.Override) {
		ov := override
		if ov.Content.Render == nil {
			ov.Content.Render = func() ui.Element {
				return ui.Icon(func() *ui.SVG {
					if (step < 0) != (window.Direction() == ui.RightToLeft) {
						return lucide.ChevronLeft()
					}
					return lucide.ChevronRight()
				}).BaseStyle(style.Size(16)).AccessHidden(true)
			}
		}
		base := []style.Attr{
			style.Size(mygoui.ControlHeights.Small),
			style.MinHeight(mygoui.ControlHeights.Small),
			style.Padding(0),
			style.Radius(mygoui.Radii.Control),
		}
		ov.Style = append(base, slices.Clone(ov.Style)...)
		mygoui.Button("", mygoui.ButtonOptions{
			Variant:  mygoui.Ghost,
			Size:     mygoui.Small,
			Override: ov,
		}).Label(label).Disabled(func() bool {
			if step < 0 {
				return page() <= 1
			}
			return page() >= m.PageCount()
		}).OnClick(func() {
			goTo(page() + step)
		})
	}

	slotsMemo := ui.NewMemo(func() [maxPaginationSlots]pageSlot {
		return computePaginationSlots(page(), m.PageCount())
	})

	row := ui.Row().
		BaseStyle(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(4), style.AlignSelf(style.Start), style.Wrap(true)).
		Role(ui.RoleNavigation)
	if opts.Label != "" {
		row.Label(opts.Label)
	}
	return row.Style(opts.Style...).Children(func() {
		stepButton(-1, "Previous page", opts.Previous)
		if opts.Compact || opts.Summary.Render != nil {
			render := opts.Summary.Render
			if render == nil {
				render = func() ui.Element {
					return ui.Text(func() string { return fmt.Sprintf("%d / %d", page(), m.PageCount()) }).
						BaseStyle(style.NoWrap(true), style.Padding(0, 8), style.FontSize(mygoui.TypeScale.XS), style.FontFeatures("tnum")).
						Style(style.TextColor(func() style.Color { return tokens().TextSecondary }))
				}
			}
			render().Style(opts.Summary.Style...)
		} else {
			for index := range maxPaginationSlots {
				slot := func() pageSlot { return slotsMemo.Get()[index] }
				ui.Show(func() bool { return slot().kind == pageSlotNumber }, func() {
					isCurrent := func() bool { s := slot(); return s.kind == pageSlotNumber && s.page == page() }
					pageLabel := func() string { return fmt.Sprintf("Page %d", slot().page) }
					btn := ui.ButtonBase().
						BaseStyle(
							style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
							style.Size(mygoui.ControlHeights.Small), style.Radius(mygoui.Radii.Control), style.BorderWidth(1),
							style.FontSize(mygoui.TypeScale.XS), style.FontFeatures("tnum"), style.Cursor(style.CursorPointer),
						).
						Label(pageLabel).
						AccessSelected(isCurrent).
						Style(style.Dynamic(func() style.Attr {
							t := tokens()
							if isCurrent() {
								return style.Of(
									style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.Foreground),
									style.FontWeight(mygoui.TypeScale.LabelWeight), t.Shadows.RestingAttr(),
								)
							}
							return style.Of(
								style.Background(style.Transparent), style.BorderColor(style.Transparent), style.TextColor(t.TextSecondary),
								style.FontWeight(mygoui.TypeScale.BodyWeight),
								style.Hover(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
								style.Pressed(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
							)
						})).
						OnClick(func() {
							if s := slot(); s.kind == pageSlotNumber {
								goTo(s.page)
							}
						}).
						Children(func() {
							ui.Text(func() string { return strconv.Itoa(slot().page) }).BaseStyle(style.NoWrap(true))
						})
					ui.Effect(func() {
						if isCurrent() {
							btn.Current(ui.CurrentPage)
						} else {
							btn.Current(ui.CurrentNone)
						}
					})
				})
				ui.Show(func() bool { return slot().kind == pageSlotEllipsis }, func() {
					ui.Row().BaseStyle(
						style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
						style.Size(mygoui.ControlHeights.Small), style.FontSize(mygoui.TypeScale.XS),
					).Style(style.TextColor(func() style.Color { return tokens().TextMuted })).
						AccessHidden(true).
						Children(func() { ui.Text("…") })
				})
			}
		}
		stepButton(1, "Next page", opts.Next)
	})
}
