package navigation

import (
	"slices"
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OverflowCollapse selects the end of an OverflowList that gives way.
type OverflowCollapse uint8

const (
	// OverflowCollapseEnd moves the last items into the menu first.
	OverflowCollapseEnd OverflowCollapse = iota
	// OverflowCollapseStart moves the first items into the menu first, as a
	// breadcrumb trail keeps its tail.
	OverflowCollapseStart
)

// OverflowItem is one action of an OverflowList. Key identifies it in
// OnSelect and in the tree; it defaults to Label and must be unique.
//
// Checked makes the item a toggle: the pressed button of the row, a check in
// the overflow menu. It is caller-owned and an activation flips it before
// OnSelect runs; nil is a plain action. Pinned items never move into the
// menu. Priority orders the items that do: the lowest goes first, and among
// equal ones the end the list collapses from. Separator draws a rule between
// groups, in the row and in the menu, and ignores the rest.
type OverflowItem struct {
	Key       string
	Label     string
	Icon      *ui.SVG
	Disabled  bool
	Checked   *ui.Signal[bool]
	Pinned    bool
	Priority  int
	Separator bool
	OnSelect  func()
}

func (it *OverflowItem) key(i int) string {
	switch {
	case it.Separator:
		return "separator-" + strconv.Itoa(i)
	case it.Key != "":
		return it.Key
	}
	return it.Label
}

// OverflowListOptions configures an OverflowList. OnSelect receives the key
// of an activated item, in the row or in the menu, after its own callback.
type OverflowListOptions struct {
	Label    string
	Items    []OverflowItem
	Collapse OverflowCollapse
	OnSelect func(key string)
}

// overflowPlanState holds the latest computed overflow layout across all items.
type overflowPlanState struct {
	modes    []overflowMode
	hasMenu  bool
	measured bool
}

// overflowMode is how an item shows.
type overflowMode uint8

const (
	// The zero mode is the whole item; overflowIcon is its icon alone.
	overflowIcon overflowMode = iota + 1
	overflowInMenu
)

// OverflowList builds a row of actions that shows as many as fit its width.
// When they do not fit, the items with an icon first give up their labels,
// then the rest move into a trailing "more" menu, or a leading one when
// collapsing from the start.
func OverflowList(o OverflowListOptions) ui.Element {
	c := ui.Current()
	gap := theme.ScaleFor(c, theme.Space(1))
	root := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Gap(gap), s.Overflow(s.Clip)).
		Role(ui.RoleToolbar).FocusGroup(ui.Horizontal)
	if o.Label != "" {
		root.Label(o.Label)
	}
	open := ui.NewSignal(false)
	fromStart := o.Collapse == OverflowCollapseStart
	align := mygoui.AlignEnd
	if fromStart {
		align = mygoui.AlignStart
	}

	rootSize := root.Size()
	n := len(o.Items)
	keys := make([]string, n)
	slotSizes := make([]ui.Reader[ui.Size], n)
	planSig := ui.NewSignalFunc(overflowPlanState{modes: make([]overflowMode, n)}, nil)
	var more ui.Element
	var moreSize ui.Reader[ui.Size]
	var lastMoreW float32

	makeMore := func() {
		more = buildOverflowMore(open)
		moreSize = more.Size()
		moreHidden := func() bool { return !planSig.Get().hasMenu }
		more.Hidden(moreHidden).AccessHidden(moreHidden)
		menuPopoverFunc(more, open, func() MenuOptions {
			return overflowMenu(o, planSig.Peek().modes)
		}, mygoui.Placement{Align: align}, true, nil, nil, nil)
	}

	root.Children(func() {
		if fromStart {
			makeMore()
		}
		for i := range o.Items {
			keys[i] = o.Items[i].key(i)
			idx := i
			slotHidden := func() bool { return planSig.Get().modes[idx] == overflowInMenu }
			slot := ui.Box().Style(s.NoShrink(true)).Key("slot-" + keys[idx]).Hidden(slotHidden).AccessHidden(slotHidden)
			slotSizes[idx] = slot.Size()
			it := &o.Items[idx]
			slot.Children(func() {
				if it.Icon != nil && it.Label != "" && !it.Separator {
					iconOnly := ui.NewMemo(func() bool {
						return planSig.Get().modes[idx] == overflowIcon
					})
					ui.Dynamic(func() {
						buildOverflowItem(o, idx, keys[idx], iconOnly.Get())
					})
				} else {
					buildOverflowItem(o, idx, keys[idx], false)
				}
			})
		}
		if !fromStart {
			makeMore()
		}
	})

	lastFull := make([]float32, n)
	lastIcon := make([]bool, n)
	plan := ui.NewMemoFunc(func() overflowPlanState {
		avail := rootSize.Get().Width
		if mw := moreSize.Get().Width; mw > 0 {
			lastMoreW = mw
		}
		moreW := lastMoreW
		if moreW <= 0 {
			moreW = theme.ScaleFor(c, theme.HeightButtonSM)
		}
		for i := range o.Items {
			w := slotSizes[i].Get().Width
			if !lastIcon[i] && w > 0 {
				lastFull[i] = w
			}
		}
		modes, measured := overflowPlan(o.Items, lastFull, moreW, avail, gap, fromStart)
		hasMenu := false
		for i, mode := range modes {
			lastIcon[i] = mode == overflowIcon
			if mode == overflowInMenu {
				hasMenu = hasMenu || !o.Items[i].Separator
			}
		}
		return overflowPlanState{modes: modes, hasMenu: hasMenu, measured: measured}
	}, func(a, b overflowPlanState) bool {
		return a.hasMenu == b.hasMenu && a.measured == b.measured && slices.Equal(a.modes, b.modes)
	})

	ui.WatchFunc(plan.Get, func(st, _ overflowPlanState) {
		planSig.Set(st)
		if st.measured && !st.hasMenu {
			open.Set(false)
		}
	}, func(a, b overflowPlanState) bool {
		return a.hasMenu == b.hasMenu && a.measured == b.measured && slices.Equal(a.modes, b.modes)
	})

	return root
}

// overflowPlan decides how each item shows in avail, from the full width of
// each and that of the more button, which an icon alone has too. Everything
// shows, unmeasured, while a width is still unknown: in the first frame, or
// the one that adds an item. Otherwise the labels of items with an icon go
// first, then items move into the menu: the lowest priority first, from the
// collapsing end among equals, never a pinned one.
func overflowPlan(items []OverflowItem, full []float32, more, avail, gap float32, fromStart bool) (modes []overflowMode, measured bool) {
	n := len(items)
	modes = make([]overflowMode, n)
	if avail <= 0 || more <= 0 {
		return modes, false
	}
	for _, w := range full {
		if w <= 0 {
			return modes, false
		}
	}
	separator := make([]bool, n)
	for i := range items {
		separator[i] = items[i].Separator
	}
	shown := make([]bool, n)
	fits := func() bool {
		total, count := float32(0), 0
		menu := false
		for i, mode := range modes {
			shown[i] = mode != overflowInMenu
			menu = menu || !shown[i]
		}
		settleSeparators(separator, shown)
		for i := range items {
			switch {
			case !shown[i]:
			case modes[i] == overflowIcon:
				total, count = total+more, count+1
			default:
				total, count = total+full[i], count+1
			}
		}
		if menu {
			total, count = total+more, count+1
		}
		return total+gap*float32(max(count-1, 0)) <= avail+0.5
	}
	if fits() {
		return withSeparators(modes, shown, separator), true
	}
	for i := range items {
		if items[i].Icon != nil && items[i].Label != "" && !items[i].Separator {
			modes[i] = overflowIcon
		}
	}
	if fits() {
		return withSeparators(modes, shown, separator), true
	}
	order := make([]int, 0, n)
	for i := range items {
		if !items[i].Pinned && !items[i].Separator {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if items[a].Priority != items[b].Priority {
			return items[a].Priority - items[b].Priority
		}
		if fromStart {
			return a - b
		}
		return b - a
	})
	for _, i := range order {
		modes[i] = overflowInMenu
		if fits() {
			break
		}
	}
	return withSeparators(modes, shown, separator), true
}

// withSeparators sets the mode of each rule to whether it shows in the row,
// as the last fits call settled it: a rule that does not stands for nothing,
// and counts as out of the row.
func withSeparators(modes []overflowMode, shown, separator []bool) []overflowMode {
	for i := range modes {
		if separator[i] && !shown[i] {
			modes[i] = overflowInMenu
		}
	}
	return modes
}

// buildOverflowItem builds one item of the row: a button, a toggle where it
// has a pressed state, or a rule. The icon of an item that gave up its label
// keeps the label for assistive technology and a tooltip.
func buildOverflowItem(o OverflowListOptions, i int, key string, iconOnly bool) ui.Element {
	c := ui.Current()
	it := &o.Items[i]
	if it.Separator {
		return ui.Box().Key(key).Style(
			s.Width(hairline), s.Height(theme.ScaleFor(c, theme.Space(4))), s.NoShrink(true),
			s.Margin(0, theme.ScaleFor(c, theme.Space(1))),
			s.Background(func() s.Color { return theme.ColorsFor(c).Border }),
		).Role(ui.RoleNone)
	}
	if it.Checked != nil {
		return mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: it.Label, Icon: it.Icon, Size: theme.ButtonSmall, IconOnly: iconOnly,
			Selected: it.Checked, Disabled: it.Disabled, OnChange: func(bool) { selectOverflowItem(o, it, key) },
		}).Key(key)
	}
	return mygoui.Button(mygoui.ButtonOptions{
		Label: it.Label, Icon: it.Icon, IconOnly: iconOnly, Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
		Disabled: it.Disabled, OnClick: func() { selectOverflowItem(o, it, key) },
	}).Key(key)
}

func selectOverflowItem(o OverflowListOptions, it *OverflowItem, key string) {
	if it.OnSelect != nil {
		it.OnSelect()
	}
	if o.OnSelect != nil {
		o.OnSelect(key)
	}
}

// buildOverflowMore builds the button opening the menu of collapsed items.
func buildOverflowMore(open *ui.Signal[bool]) ui.Element {
	more := mygoui.Button(mygoui.ButtonOptions{
		Label: locale.M().More, Icon: lucide.Ellipsis(), IconOnly: true,
		Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
		OnClick: func() { open.Set(!open.Get()) },
	})
	return more.Key("overflow-more").Role(ui.RoleMenuButton).Expanded(open)
}

// overflowMenu lists the items moved out of the row, in their order, with a
// rule where a group ends between them. A toggle is a check item in the menu,
// checked while pressed; plain actions stay plain items.
func overflowMenu(o OverflowListOptions, modes []overflowMode) MenuOptions {
	hidden := make([]MenuItemOptions, 0, len(o.Items))
	shown := make([]bool, len(o.Items))
	separator := make([]bool, len(o.Items))
	for i := range o.Items {
		it := &o.Items[i]
		separator[i] = it.Separator
		shown[i] = it.Separator || modes[i] == overflowInMenu
	}
	settleSeparators(separator, shown)
	for i := range o.Items {
		it := &o.Items[i]
		if !shown[i] {
			continue
		}
		if it.Separator {
			hidden = append(hidden, MenuItemOptions{Separator: true})
			continue
		}
		key := it.key(i)
		hidden = append(hidden, MenuItemOptions{
			Key: key, Label: it.Label, Icon: it.Icon, Disabled: it.Disabled,
			Checked: it.Checked != nil && it.Checked.Peek(), Checkable: it.Checked != nil,
			OnSelect: func() {
				if it.Checked != nil {
					it.Checked.Set(!it.Checked.Peek())
				}
				if it.OnSelect != nil {
					it.OnSelect()
				}
			},
		})
	}
	if slices.ContainsFunc(hidden, func(m MenuItemOptions) bool { return m.Checkable }) {
		for i := range hidden {
			hidden[i].inset = !hidden[i].Checkable && !hidden[i].Separator
		}
	}
	return MenuOptions{
		Label:    locale.M().More,
		Sections: []MenuSectionOptions{{Items: hidden}},
		OnSelect: o.OnSelect,
	}
}
