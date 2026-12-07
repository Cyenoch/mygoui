package navigation

import (
	"slices"
	"strconv"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// menuListRows is the row count, headings included, from which a menu panel
// builds only the rows near its viewport through a native List. Shorter
// menus build every row in a plain scroll, with sections as groups.
const menuListRows = 32

// menuList is the state of a long menu panel: the native list, its rows
// flattened from the sections, and the rows holding and taking the focus.
type menuList struct {
	listEl    *ui.ListElement[menuRow, string]
	rowsSig   *ui.Signal[[]menuRow]
	sections  []MenuSectionOptions
	rows      []menuRow
	rowEls    map[int]ui.Element
	items     int // the item rows, separators aside
	focused   int // the row holding the focus, -1 for none
	pending   int // the row to focus when realized, -1 for none
	keyed     *ui.Signal[bool]
	ahead     menuAhead
	aheadRows []int
}

func newMenuList() *menuList {
	return &menuList{
		rowEls:  make(map[int]ui.Element),
		focused: -1,
		pending: -1,
		keyed:   ui.NewSignal(false),
	}
}

// menuRow is a section heading (item -1) or an item of a section. pos is
// an item's place among the menu's items from 1, 0 for a heading or a
// separator. gap puts the menu's section gap below the last row of a
// section another follows.
type menuRow struct {
	index     int
	key       string
	section   int
	item      int
	pos       int
	focusable bool
	gap       bool
}

// menuRowCount returns the rows a menu shows, headings included.
func menuRowCount(o MenuOptions) int {
	n := 0
	for _, sec := range menuSections(o) {
		n += len(sec.Items)
		if sec.Title != "" {
			n++
		}
	}
	return n
}

// buildMenuPanel builds a panel's menu in a scroll viewport. A long menu's
// rows are not all built, so its width is fixed at width rather than taken
// from its widest row, which would change as it scrolls.
func buildMenuPanel(o MenuOptions, extra menuExtra, parent *menuScope, ml *menuList, width float32) ui.Element {
	if o.SectionsFunc == nil && menuRowCount(o) < menuListRows {
		scroll := ui.ScrollView()
		scroll.Children(func() { buildMenu(o, extra, parent) })
		return scroll
	}
	return buildMenuList(o, extra, parent, ml).Style(s.Width(width))
}

func buildMenuList(o MenuOptions, extra menuExtra, parent *menuScope, ml *menuList) ui.Element {
	c := ui.Current()
	ml.flatten(menuSections(o))
	sc := newMenuScope(o, extra, parent)
	if sc.selection != MenuSelectNone && sc.selected == nil {
		sc.selected = ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	}
	sc.list, sc.keyed = ml, ml.keyed
	ml.rowsSig = ui.NewSignalFunc(ml.rows, nil)
	if o.SectionsFunc != nil {
		ui.WatchFunc(o.SectionsFunc, func(sections, prev []MenuSectionOptions) {
			if prev == nil {
				return
			}
			ml.flatten(sections)
			ml.rowsSig.Set(slices.Clone(ml.rows))
		}, nil)
	}

	if extra.focusLast {
		ml.moveTo(len(ml.rows), -1, false)
	} else if extra.focusFirst {
		ml.moveTo(-1, 1, false)
	}

	listEl := ui.List(ml.rowsSig, func(r menuRow) string { return r.key }, func(r menuRow, _ ui.ListRow) {
		ml.build(c, sc, r)
	})
	listEl.Style(s.Padding(scale(theme.Space(1))), s.Gap(0), s.MinWidth(0)).
		Role(ui.RoleMenu).FocusGroup(ui.Vertical)
	ml.listEl = listEl
	if o.Label != "" {
		listEl.Label(o.Label)
	}
	listEl.OnShortcut(0, ui.KeyDown, func() { ml.moveTo(ml.focused, 1, true) })
	listEl.OnShortcut(0, ui.KeyUp, func() { ml.moveTo(ml.focused, -1, true) })
	listEl.OnShortcut(0, ui.KeyHome, func() { ml.moveTo(-1, 1, true) })
	listEl.OnShortcut(0, ui.KeyEnd, func() { ml.moveTo(len(ml.rows), -1, true) })
	return listEl.Element
}

// flatten lays the sections out as rows.
func (ml *menuList) flatten(sections []MenuSectionOptions) {
	ml.sections = sections
	ml.rows, ml.items = ml.rows[:0], 0
	ml.ahead.reset()
	ml.aheadRows = ml.aheadRows[:0]
	for si := range sections {
		section := &sections[si]
		if section.Title != "" {
			idx := len(ml.rows)
			ml.rows = append(ml.rows, menuRow{
				index: idx, key: "h:" + strconv.Itoa(idx), section: si, item: -1,
			})
		}
		for ii := range section.Items {
			item := &section.Items[ii]
			idx := len(ml.rows)
			k := item.Key
			if k == "" {
				k = item.Label
			}
			k = strconv.Itoa(idx) + ":" + k
			r := menuRow{
				index: idx, key: k, section: si, item: ii,
				focusable: !item.Separator && !item.Disabled,
			}
			if !item.Separator {
				ml.items++
				r.pos = ml.items
			}
			if r.focusable {
				ml.ahead.labels = append(ml.ahead.labels, item.Label)
				ml.aheadRows = append(ml.aheadRows, idx)
			}
			ml.rows = append(ml.rows, r)
		}
		if n := len(ml.rows); n > 0 && ml.rows[n-1].section == si && si < len(sections)-1 {
			ml.rows[n-1].gap = true
		}
	}
}

func (ml *menuList) build(c *ui.Context, sc *menuScope, r menuRow) {
	section := &ml.sections[r.section]
	var row ui.Element
	if r.item < 0 {
		row = buildMenuHeading(section.Title)
	} else {
		row = buildMenuItem(section.Items[r.item], sc, r.index)
		if r.focusable {
			idx := r.index
			ml.rowEls[idx] = row
			row.OnFocus(func(in bool) {
				if in {
					ml.focused = idx
				}
			})
			row.OnKey(func(ev ui.KeyEvent) bool {
				return ml.typed(c, ev)
			})
			if ml.pending == idx {
				ml.pending = -1
				row.AutoFocus()
			}
			ui.OnCleanup(func() {
				if ml.rowEls[idx] == row {
					delete(ml.rowEls, idx)
				}
			})
		}
		if r.pos > 0 {
			row.PositionInSet(r.pos, ml.items)
		}
	}
	if r.gap {
		row.Style(s.Margin(0, 0, scale(theme.Space(1)), 0))
	}
}

// typed runs the type-ahead from the row holding the focus and moves the
// focus to the row it found, scrolling it into view.
func (ml *menuList) typed(c *ui.Context, ev ui.KeyEvent) bool {
	cur := slices.Index(ml.aheadRows, ml.focused)
	return ml.ahead.handleKey(c.Now(), cur, ev, func(at int) {
		target := ml.aheadRows[at]
		ml.focusRow(target, true)
	})
}

func (ml *menuList) focusRow(idx int, keyed bool) {
	if keyed {
		ml.keyed.Set(true)
	}
	if el, ok := ml.rowEls[idx]; ok && el.Valid() {
		ml.pending = -1
		el.Focus()
		if ml.listEl != nil {
			ml.listEl.ScrollTo(idx, 0)
		}
		return
	}
	ml.pending = idx
	if ml.listEl != nil {
		ml.listEl.ScrollTo(idx, 0)
	}
}

// moveTo moves focus to the next focusable row starting after from along step.
func (ml *menuList) moveTo(from, step int, keyed bool) {
	n := len(ml.rows)
	if n == 0 {
		return
	}
	if from < 0 && step < 0 {
		from = n
	}
	for d := 1; d <= n; d++ {
		i := ((from+step*d)%n + n) % n
		if ml.rows[i].focusable {
			ml.focusRow(i, keyed)
			return
		}
	}
}
