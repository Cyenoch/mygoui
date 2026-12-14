package mygoui

import (
	"fmt"
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	treeTableDefaultRowHeight    float32 = 44
	treeTableDefaultHeaderHeight float32 = 40
	treeTableIndent              float32 = 20
	treeTableChevronSize         float32 = 24
	treeTableCheckColWidth       float32 = 44
	treeTableLeadPad             float32 = 10
)

type lazyPhase uint8

const (
	lazyIdle lazyPhase = iota
	lazyLoading
	lazyLoaded
	lazyFailed
)

type lazyState[Item any] struct {
	phase lazyPhase
	kids  []Item
}

// TreeTableCell provides row hierarchy metadata to TreeTable cell builders.
type TreeTableCell struct {
	Depth       int
	Expanded    bool
	HasChildren bool
	Loading     bool
	LoadError   bool
}

// TreeTableColumn configures one column of TreeTable.
type TreeTableColumn[Item any] struct {
	ID       string
	Title    string
	Width    float32 // 0 shares remaining width equally
	MinWidth float32
	Align    s.Alignment
	Sortable bool
	Compare  func(left, right Item) int
}

func (c TreeTableColumn[Item]) id() string {
	if c.ID != "" {
		return c.ID
	}
	return c.Title
}

// TreeTableOptions configures TreeTable appearance, selection, sorting, and lazy loading.
type TreeTableOptions[Item any, Key comparable] struct {
	Label        string
	Style        []s.Attr
	RowHeight    float32
	HeaderHeight float32
	Selectable   bool
	Selected     *ui.Set[Key]
	Expanded     *ui.Set[Key]
	Sort         *ui.Signal[ui.SortOrder]
	Compare      func(column string, left, right Item) int
	HasChildren  func(item Item) bool
	LoadChildren func(item Item) ([]Item, error)
	RowLabel     func(item Item) string
	OnActivate   func(item Item)
	Empty        func()
	ShowFooter   bool
	Summary      func(selectedKeys []Key) string
	Footer       func()
	OnReset      func()
	Borderless   bool
}

type treeTableLineKind uint8

const (
	treeTableRowLine treeTableLineKind = iota
	treeTableLoadingLine
	treeTableErrorLine
)

// treeTableLine stores only structural identity fields so toggling expansion
// keeps existing rows mounted in place for smooth chevron spring animations.
type treeTableLine[Item any, Key comparable] struct {
	kind       treeTableLineKind
	rowKey     string
	key        Key
	parentKey  Key
	hasParent  bool
	item       Item
	depth      int
	expandable bool
}

// TreeTableElement is the returned handle for a TreeTable widget.
type TreeTableElement[Item any, Key comparable] struct {
	ui.Element
	Rows     *ui.ListElement[treeTableLine[Item, Key], string]
	Expanded *ui.Set[Key]
	Selected *ui.Set[Key]
	Sort     *ui.Signal[ui.SortOrder]
}

type treeTableModel[Item any, Key comparable] struct {
	lines       []treeTableLine[Item, Key]
	roots       []Key
	allKeys     []Key
	expandables []Key
	parent      map[Key]Key
	hasParent   map[Key]bool
	children    map[Key][]Key
	items       map[Key]Item
	lineByKey   map[Key]int
}

func columnTrackAttr[Item any](col TreeTableColumn[Item]) s.Attr {
	if col.Width > 0 {
		return s.Of(s.Width(col.Width), s.NoShrink(true))
	}
	minW := col.MinWidth
	if minW <= 0 {
		minW = 60
	}
	return s.Of(s.Grow(1), s.MinWidth(minW), s.Basis(0))
}

func treeTableSortGlyph(active, desc func() bool, tokens func() Tokens) ui.Element {
	return ui.Icon(lucide.ArrowUp()).
		BaseStyle(s.Size(14), s.NoShrink(true), chevronMotion).
		Style(
			s.TextColor(func() s.Color { return tokens().Foreground }),
			s.Opacity(func() float32 {
				if active() {
					return 1
				}
				return 0
			}),
			s.Rotate(func() float32 {
				if desc() {
					return 180
				}
				return 0
			}),
		).
		AccessHidden(true)
}

func treeTableExpandAllIcon(everyOpen func() bool, tokens func() Tokens) ui.Element {
	return ui.Icon(func() *ui.SVG {
		if everyOpen() {
			return lucide.ChevronsDownUp()
		}
		return lucide.ChevronsUpDown()
	}).
		BaseStyle(s.Size(15), s.NoShrink(true)).
		Style(s.TextColor(func() s.Color { return tokens().TextMuted })).
		ContentTransition(ui.ContentTransition{Animation: defaults.Spring.Snappy}).
		AccessHidden(true)
}

// TreeTable renders a bordered hierarchical table matching uiarc's TreeTable:
// 1px vertical ancestor guide lines, spring-rotated chevrons, tri-state
// cascading checkboxes, hierarchy-preserving sibling sort, and optional lazy loading.
func TreeTable[Item any, Key comparable, Items ui.ListValue[Item]](
	roots Items,
	key func(Item) Key,
	children func(Item) []Item,
	columns []TreeTableColumn[Item],
	cell func(item Item, column int, ctx TreeTableCell),
	options TreeTableOptions[Item, Key],
) *TreeTableElement[Item, Key] {
	tokens := CurrentTokens()
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	expanded := options.Expanded
	if expanded == nil {
		expanded = ui.NewSet[Key]()
	}
	selected := options.Selected
	if selected == nil {
		selected = ui.NewSet[Key]()
	}
	sortOrder := options.Sort
	if sortOrder == nil {
		sortOrder = ui.NewSignal(ui.SortOrder{})
	}
	rowHeight := options.RowHeight
	if rowHeight <= 0 {
		rowHeight = treeTableDefaultRowHeight
	}
	headerHeight := options.HeaderHeight
	if headerHeight <= 0 {
		headerHeight = treeTableDefaultHeaderHeight
	}

	lazyMap := map[Key]lazyState[Item]{}
	lazyVer := ui.NewSignal(0)
	focusKey := ui.NewSignal(*new(Key))
	hasFocusKey := ui.NewSignal(false)
	hoverKey := ui.NewSignal(*new(Key))
	hasHoverKey := ui.NewSignal(false)

	readRoots := readListValue[Item](roots)

	kidsOf := func(item Item, k Key) ([]Item, lazyPhase) {
		if children != nil {
			if direct := children(item); direct != nil {
				return direct, lazyLoaded
			}
		}
		if entry, ok := lazyMap[k]; ok {
			return entry.kids, entry.phase
		}
		return nil, lazyIdle
	}

	canExpand := func(item Item, k Key) bool {
		kids, phase := kidsOf(item, k)
		if len(kids) > 0 || phase == lazyLoading || phase == lazyFailed {
			return true
		}
		if options.HasChildren != nil && options.HasChildren(item) {
			return phase != lazyLoaded || len(kids) > 0
		}
		return false
	}

	sortSiblings := func(list []Item, order ui.SortOrder) []Item {
		if order.Column == "" || len(list) < 2 {
			return list
		}
		var cmpFn func(left, right Item) int
		for _, col := range columns {
			if col.id() == order.Column {
				cmpFn = col.Compare
				break
			}
		}
		if cmpFn == nil && options.Compare != nil {
			colID := order.Column
			cmpFn = func(left, right Item) int { return options.Compare(colID, left, right) }
		}
		if cmpFn == nil {
			return list
		}
		return TableRows(list, nil, order, func(_ string, left, right Item) int {
			return cmpFn(left, right)
		})
	}

	model := ui.NewMemo(func() *treeTableModel[Item, Key] {
		_ = lazyVer.Get()
		order := sortOrder.Get()
		m := &treeTableModel[Item, Key]{
			parent:    map[Key]Key{},
			hasParent: map[Key]bool{},
			children:  map[Key][]Key{},
			items:     map[Key]Item{},
			lineByKey: map[Key]int{},
		}
		var visitIndex func(items []Item, parent Key, hasP bool)
		visitIndex = func(items []Item, parent Key, hasP bool) {
			for _, it := range items {
				k := key(it)
				m.allKeys = append(m.allKeys, k)
				m.items[k] = it
				if hasP {
					m.parent[k] = parent
					m.hasParent[k] = true
					m.children[parent] = append(m.children[parent], k)
				} else {
					m.roots = append(m.roots, k)
				}
				if kids, _ := kidsOf(it, k); len(kids) > 0 {
					m.expandables = append(m.expandables, k)
					visitIndex(kids, k, true)
				} else if options.HasChildren != nil && options.HasChildren(it) {
					if entry, ok := lazyMap[k]; !ok || entry.phase != lazyLoaded {
						m.expandables = append(m.expandables, k)
					}
				}
			}
		}
		rootList := readRoots()
		visitIndex(rootList, *new(Key), false)

		var walk func(items []Item, depth int, parent Key, hasP bool)
		walk = func(items []Item, depth int, parent Key, hasP bool) {
			sorted := sortSiblings(items, order)
			for _, it := range sorted {
				k := key(it)
				exp := canExpand(it, k)
				isOpen := exp && expanded.Has(k)
				m.lineByKey[k] = len(m.lines)
				m.lines = append(m.lines, treeTableLine[Item, Key]{
					kind:       treeTableRowLine,
					rowKey:     fmt.Sprintf("r:%v", k),
					key:        k,
					parentKey:  parent,
					hasParent:  hasP,
					item:       it,
					depth:      depth,
					expandable: exp,
				})
				if !isOpen {
					continue
				}
				kids, phase := kidsOf(it, k)
				switch {
				case kids != nil:
					walk(kids, depth+1, k, true)
				case phase == lazyFailed:
					m.lines = append(m.lines, treeTableLine[Item, Key]{
						kind:      treeTableErrorLine,
						rowKey:    fmt.Sprintf("e:%v", k),
						key:       k,
						parentKey: k,
						hasParent: true,
						item:      it,
						depth:     depth + 1,
					})
				default:
					m.lines = append(m.lines, treeTableLine[Item, Key]{
						kind:      treeTableLoadingLine,
						rowKey:    fmt.Sprintf("l:%v", k),
						key:       k,
						parentKey: k,
						hasParent: true,
						item:      it,
						depth:     depth + 1,
					})
				}
			}
		}
		walk(rootList, 0, *new(Key), false)
		return m
	})

	var fetchChildren func(item Item, k Key)
	fetchChildren = func(item Item, k Key) {
		if options.LoadChildren == nil {
			return
		}
		if cur, ok := lazyMap[k]; ok && cur.phase == lazyLoading {
			return
		}
		lazyMap[k] = lazyState[Item]{phase: lazyLoading}
		lazyVer.Set(lazyVer.Peek() + 1)
		go func() {
			kids, err := options.LoadChildren(item)
			c.Post(func() {
				if !alive {
					return
				}
				if err != nil {
					lazyMap[k] = lazyState[Item]{phase: lazyFailed}
					lazyVer.Set(lazyVer.Peek() + 1)
					return
				}
				lazyMap[k] = lazyState[Item]{phase: lazyLoaded, kids: kids}
				if options.Selectable && selected.PeekHas(k) && len(kids) > 0 {
					next := slices.Clone(selected.PeekKeys())
					var collect func([]Item)
					collect = func(list []Item) {
						for _, child := range list {
							ck := key(child)
							if !slices.Contains(next, ck) {
								next = append(next, ck)
							}
							if sub, _ := kidsOf(child, ck); len(sub) > 0 {
								collect(sub)
							}
						}
					}
					collect(kids)
					selected.Replace(next...)
				}
				lazyVer.Set(lazyVer.Peek() + 1)
			})
		}()
	}

	// Trigger lazy loads even when rows start expanded or are opened externally via Expanded.Set.
	if options.LoadChildren != nil {
		ui.Effect(func() {
			for _, ln := range model.Get().lines {
				if ln.kind == treeTableLoadingLine {
					if cur, ok := lazyMap[ln.parentKey]; !ok || cur.phase == lazyIdle {
						item, parentKey := ln.item, ln.parentKey
						c.Post(func() {
							if alive {
								fetchChildren(item, parentKey)
							}
						})
					}
				}
			}
		})
	}

	setOpen := func(item Item, k Key, open bool) {
		if expanded.PeekHas(k) == open {
			return
		}
		expanded.Set(k, open)
		if open {
			kids, phase := kidsOf(item, k)
			if kids == nil && phase == lazyIdle && options.HasChildren != nil && options.HasChildren(item) {
				fetchChildren(item, k)
			}
		}
	}

	toggleOpen := func(item Item, k Key) {
		setOpen(item, k, !expanded.PeekHas(k))
	}

	normalizeSelection := func(next map[Key]bool) []Key {
		m := model.Peek()
		var settle func(Key) bool
		settle = func(k Key) bool {
			kids := m.children[k]
			if len(kids) == 0 {
				return next[k]
			}
			allKids := true
			for _, kid := range kids {
				if !settle(kid) {
					allKids = false
				}
			}
			if allKids {
				next[k] = true
			} else {
				delete(next, k)
			}
			return next[k]
		}
		for _, root := range m.roots {
			settle(root)
		}
		out := make([]Key, 0, len(next))
		for k := range next {
			out = append(out, k)
		}
		return out
	}

	toggleSelect := func(k Key) {
		m := model.Peek()
		turnOn := !selected.PeekHas(k)
		next := make(map[Key]bool, selected.PeekLen()+8)
		for _, cur := range selected.PeekKeys() {
			next[cur] = true
		}
		var applyDesc func(Key)
		applyDesc = func(node Key) {
			if turnOn {
				next[node] = true
			} else {
				delete(next, node)
			}
			for _, kid := range m.children[node] {
				applyDesc(kid)
			}
		}
		applyDesc(k)
		selected.Replace(normalizeSelection(next)...)
	}

	allSelected := func() bool {
		m := model.Get()
		if len(m.roots) == 0 {
			return false
		}
		for _, r := range m.roots {
			if !selected.Has(r) {
				return false
			}
		}
		return true
	}

	someSelected := func() bool {
		if allSelected() {
			return false
		}
		for _, k := range model.Get().allKeys {
			if selected.Has(k) {
				return true
			}
		}
		return false
	}

	toggleAll := func() {
		m := model.Peek()
		all := len(m.roots) > 0
		for _, r := range m.roots {
			if !selected.PeekHas(r) {
				all = false
				break
			}
		}
		if all {
			selected.Clear()
			return
		}
		selected.Replace(m.allKeys...)
	}

	isMixed := func(k Key) bool {
		if selected.Has(k) {
			return false
		}
		m := model.Get()
		var hasDesc func(Key) bool
		hasDesc = func(node Key) bool {
			for _, kid := range m.children[node] {
				if selected.Has(kid) || hasDesc(kid) {
					return true
				}
			}
			return false
		}
		return hasDesc(k)
	}

	everyExpanded := func() bool {
		m := model.Get()
		if len(m.expandables) == 0 {
			return false
		}
		for _, k := range m.expandables {
			if !expanded.Has(k) {
				return false
			}
		}
		return true
	}

	toggleExpandAll := func() {
		m := model.Peek()
		all := len(m.expandables) > 0
		for _, k := range m.expandables {
			if !expanded.PeekHas(k) {
				all = false
				break
			}
		}
		if all {
			expanded.Clear()
			return
		}
		for _, k := range m.expandables {
			expanded.Set(k, true)
			if it, ok := m.items[k]; ok {
				if kids, phase := kidsOf(it, k); kids == nil && phase == lazyIdle && options.HasChildren != nil && options.HasChildren(it) {
					fetchChildren(it, k)
				}
			}
		}
	}

	cycleSort := func(colID string) {
		cur := sortOrder.Peek()
		var next ui.SortOrder
		switch {
		case cur.Column != colID:
			next = ui.SortOrder{Column: colID, Descending: false}
		case !cur.Descending:
			next = ui.SortOrder{Column: colID, Descending: true}
		default:
			next = ui.SortOrder{}
		}
		sortOrder.Set(next)
	}

	type branchKey struct {
		key Key
		ok  bool
	}
	activeBranchKey := ui.NewMemo(func() branchKey {
		m := model.Get()
		var k Key
		var ok bool
		if hasHoverKey.Get() {
			k, ok = hoverKey.Get(), true
		} else if hasFocusKey.Get() {
			k, ok = focusKey.Get(), true
		}
		if !ok {
			return branchKey{}
		}
		if idx, found := m.lineByKey[k]; found {
			line := m.lines[idx]
			if line.expandable && expanded.Has(line.key) {
				return branchKey{key: k, ok: true}
			}
			if line.hasParent {
				return branchKey{key: line.parentKey, ok: true}
			}
		}
		return branchKey{}
	})

	rowsMemo := ui.NewMemoFunc(func() []treeTableLine[Item, Key] {
		return model.Get().lines
	}, nil)

	var list *ui.ListElement[treeTableLine[Item, Key], string]

	rootCol := ui.Column().Style(s.Gap(10), s.MinWidth(0))
	rootCol.Children(func() {
		panel := ui.Column().Style(s.Overflow(s.Clip), s.MinWidth(0), s.Radius(Radii.Panel)).
			Style(collectionContainerStyle(tokens, options.Borderless))
		namedControl(panel, options.Label, options.Style)

		panel.Children(func() {
			// Header
			header := ui.Row().Role(ui.RoleRow).
				Style(s.Align(s.Center), s.Height(headerHeight), s.NoShrink(true), s.BorderWidth(0, 0, 1, 0)).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
				}))

			header.Children(func() {
				if options.Selectable {
					ui.ButtonBase().Group().Role(ui.RoleColumnHeader).Label("Select all rows").
						BaseStyle(s.Direction(s.Horizontal), s.Width(treeTableCheckColWidth), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, 0, 0, 6), s.NoShrink(true), s.Cursor(s.CursorPointer)).
						OnClick(toggleAll).
						Children(func() {
							checkMark(func() bool { return allSelected() || someSelected() }, someSelected, false)
						})
				}
				for colIdx, col := range columns {
					colID := col.id()
					cellBox := ui.Row().Role(ui.RoleColumnHeader).
						Style(columnTrackAttr(col), s.Align(s.Center), s.Height(s.Fill), s.MinWidth(0))
					if colIdx == 0 {
						cellBox.Style(s.Padding(0, 12, 0, 8), s.Gap(2))
					} else {
						cellBox.Style(s.Padding(0, 12), s.Justify(col.Align))
					}
					cellBox.Children(func() {
						if colIdx == 0 {
							ui.Show(func() bool { return len(model.Get().expandables) > 0 }, func() {
								ui.ButtonBase().Label("Expand or collapse all").
									BaseStyle(s.Size(28), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), inputMotion).
									Style(s.Dynamic(func() s.Attr {
										t := tokens()
										return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceMuted)), s.Pressed(s.Scale(.94)))
									})).
									OnClick(toggleExpandAll).
									Children(func() { treeTableExpandAllIcon(everyExpanded, tokens) })
							}, func() {
								ui.Box().BaseStyle(s.Width(treeTableChevronSize), s.MarginRight(4), s.NoShrink(true))
							})
						}
						if col.Sortable {
							sortBtn := ui.ButtonBase().Label(col.Title).
								BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Height(28), s.Padding(0, 8), s.Margin(0, -8), s.Gap(4), s.Radius(10), s.Cursor(s.CursorPointer), inputMotion).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									ink := t.TextMuted
									if sortOrder.Get().Column == colID {
										ink = t.Foreground
									}
									return s.Of(
										s.Background(s.Transparent), s.TextColor(ink),
										s.Hover(s.Background(t.SurfaceMuted), s.TextColor(t.Foreground)),
									)
								})).
								OnClick(func() { cycleSort(colID) })
							sortBtn.Children(func() {
								if col.Align == s.End {
									treeTableSortGlyph(
										func() bool { return sortOrder.Get().Column == colID },
										func() bool { return sortOrder.Get().Column == colID && sortOrder.Get().Descending },
										tokens,
									)
								}
								ui.Text(col.Title).BaseStyle(s.FontSize(TypeScale.XS), s.FontWeight(TypeScale.LabelWeight), s.SingleLine(true))
								if col.Align != s.End {
									treeTableSortGlyph(
										func() bool { return sortOrder.Get().Column == colID },
										func() bool { return sortOrder.Get().Column == colID && sortOrder.Get().Descending },
										tokens,
									)
								}
							})
						} else {
							ui.Text(col.Title).BaseStyle(s.FontSize(TypeScale.XS), s.FontWeight(TypeScale.LabelWeight), s.SingleLine(true)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						}
					})
				}
			})

			// Body list
			list = ui.List(rowsMemo, func(line treeTableLine[Item, Key]) string { return line.rowKey }, func(line treeTableLine[Item, Key], row ui.ListRow) {
				rowEl := row.Element().Role(ui.RoleRow)
				if options.RowLabel != nil && line.kind == treeTableRowLine {
					rowEl.Label(options.RowLabel(line.item))
				}
				rowEl.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.MinWidth(0), inputMotion).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						isSel := options.Selectable && line.kind == treeTableRowLine && selected.Has(line.key)
						isFoc := hasFocusKey.Get() && focusKey.Get() == line.key && line.kind == treeTableRowLine
						bg := t.Surface
						hoverBg := t.SurfaceMuted
						if isSel {
							bg = t.AccentSubtle
							hoverBg = t.AccentSubtle.MixOklab(t.Foreground, .04)
						} else if isFoc {
							bg = t.SurfaceMuted
						}
						return s.Of(s.Background(bg), s.TextColor(t.Foreground), s.Hover(s.Background(hoverBg)))
					}))

				if line.kind == treeTableRowLine {
					rowEl.OnHover(func(in bool) {
						if in {
							hoverKey.Set(line.key)
							hasHoverKey.Set(true)
						} else if hasHoverKey.Peek() && hoverKey.Peek() == line.key {
							hasHoverKey.Set(false)
						}
					})
					rowEl.OnClick(func() {
						focusKey.Set(line.key)
						hasFocusKey.Set(true)
						list.Focus()
						if line.expandable {
							toggleOpen(line.item, line.key)
						} else if options.OnActivate != nil {
							options.OnActivate(line.item)
						}
					})
				}

				// Checkbox cell
				if options.Selectable {
					checkCell := ui.Row().Role(ui.RoleCell).Style(s.Width(treeTableCheckColWidth), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, 0, 0, 6), s.NoShrink(true))
					if line.kind == treeTableRowLine {
						checkCell.Children(func() {
							ui.ButtonBase().Group().
								Label(func() string {
									if options.RowLabel != nil {
										return "Select " + options.RowLabel(line.item)
									}
									return "Select row"
								}()).
								BaseStyle(s.Size(32), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
								OnClick(func() {
									focusKey.Set(line.key)
									hasFocusKey.Set(true)
									toggleSelect(line.key)
								}).
								Children(func() {
									checkMark(
										func() bool { return selected.Has(line.key) || isMixed(line.key) },
										func() bool { return isMixed(line.key) },
										false,
									)
								})
						})
					}
				}

				// Tree + Data cells
				for colIdx, col := range columns {
					cellBox := ui.Row().Role(ui.RoleCell).
						Style(columnTrackAttr(col), s.Align(s.Center), s.Height(s.Fill), s.MinWidth(0))
					if colIdx == 0 {
						cellBox.Style(s.Padding(0, 12, 0, treeTableLeadPad), s.Gap(4))
						if line.depth > 0 {
							activeLevel := -1
							cellBox.Draw(func(p *ui.Painter, r ui.Rect) {
								t := TokensOf(p.Theme())
								drawTreeGuides(p, r, line.depth, treeTableIndent, treeTableLeadPad+treeTableChevronSize/2, activeLevel, t.Border, t.BorderStrong)
							})
							ui.Effect(func() {
								branch := activeBranchKey.Get()
								m := model.Get()
								activeLevel = -1
								if branch.ok {
									cur := line.parentKey
									has := line.hasParent
									for level := line.depth - 1; level >= 0 && has; level-- {
										if cur == branch.key {
											activeLevel = level
											break
										}
										cur, has = m.parent[cur], m.hasParent[cur]
									}
								}
								cellBox.Repaint()
							})
						}
						cellBox.Children(func() {
							switch line.kind {
							case treeTableLoadingLine:
								ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(0, 0, 0, float32(line.depth)*treeTableIndent+treeTableChevronSize+4)).Children(func() {
									ui.Icon(lucide.LoaderCircle()).BaseStyle(s.Size(15), s.NoShrink(true)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									ui.Text("Loading…").BaseStyle(s.FontSize(TypeScale.SM)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})
							case treeTableErrorLine:
								ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(0, 0, 0, float32(line.depth)*treeTableIndent+treeTableChevronSize+4)).Children(func() {
									ui.Text("Couldn't load").BaseStyle(s.FontSize(TypeScale.SM)).
										Style(s.TextColor(func() s.Color { return tokens().Danger }))
									ui.ButtonBase().Label("Retry").
										BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Height(26), s.Padding(0, 10), s.Radius(Radii.Pill), s.Cursor(s.CursorPointer)).
										Style(s.Dynamic(func() s.Attr {
											t := tokens()
											return s.Of(s.Background(t.SurfaceMuted), s.TextColor(t.Foreground), s.Hover(s.Background(t.Border)))
										})).
										OnClick(func() { fetchChildren(line.item, line.parentKey) }).
										Children(func() {
											ui.Icon(lucide.RotateCw()).BaseStyle(s.Size(13), s.NoShrink(true))
											ui.Text("Retry").BaseStyle(s.FontSize(TypeScale.XS), s.FontWeight(TypeScale.LabelWeight))
										})
								})
							default:
								// Group indent + chevron/leaf inside a Gap(0) box so depth >= 1 arrows align with guides.
								ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true)).Children(func() {
									if line.depth > 0 {
										ui.Box().BaseStyle(s.Width(float32(line.depth)*treeTableIndent), s.NoShrink(true))
									}
									if line.expandable {
										ui.ButtonBase().Label("Toggle expand").
											BaseStyle(s.Size(treeTableChevronSize), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), inputMotion).
											Style(s.Dynamic(func() s.Attr {
												t := tokens()
												return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceMuted)))
											})).
											OnClick(func() {
												focusKey.Set(line.key)
												hasFocusKey.Set(true)
												toggleOpen(line.item, line.key)
											}).
											Children(func() {
												rotatingIcon(lucide.ChevronRight, 15, func() bool { return expanded.Has(line.key) }, 90, tokens)
											})
									} else {
										ui.Box().BaseStyle(s.Width(treeTableChevronSize), s.Height(treeTableChevronSize), s.NoShrink(true))
									}
								})
								ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Overflow(s.Clip)).Children(func() {
									_, phase := kidsOf(line.item, line.key)
									cell(line.item, 0, TreeTableCell{
										Depth:       line.depth,
										Expanded:    expanded.PeekHas(line.key),
										HasChildren: line.expandable,
										Loading:     phase == lazyLoading,
										LoadError:   phase == lazyFailed,
									})
								})
							}
						})
					} else {
						cellBox.Style(s.Padding(0, 12), s.Justify(col.Align))
						if col.Align == s.End {
							cellBox.Style(s.FontFeatures("tnum"))
						}
						cellBox.Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						if line.kind == treeTableRowLine {
							cellBox.Children(func() {
								_, phase := kidsOf(line.item, line.key)
								ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(col.Align), s.Gap(4), s.Overflow(s.Clip)).Children(func() {
									cell(line.item, colIdx, TreeTableCell{
										Depth:       line.depth,
										Expanded:    expanded.PeekHas(line.key),
										HasChildren: line.expandable,
										Loading:     phase == lazyLoading,
										LoadError:   phase == lazyFailed,
									})
								})
							})
						}
					}
				}
			})

			list.SelectionColor(s.Transparent).
				SelectionTextColor(s.Palette.Text).
				MoveAnimation(defaults.Spring.Smooth).
				RowHeight(rowHeight).
				Style(s.Grow(1), s.MinHeight(0)).
				Role(ui.RoleTreeGrid).
				Focusable().
				Dividers(s.Rule{Width: 1, Color: s.LightDark(light.BorderSubtle, dark.BorderSubtle)})

			list.OnKey(func(k ui.KeyEvent) bool {
				m := model.Peek()
				if len(m.lines) == 0 {
					return false
				}
				curIdx := -1
				if hasFocusKey.Peek() {
					if idx, ok := m.lineByKey[focusKey.Peek()]; ok {
						curIdx = idx
					}
				}
				rowIndices := make([]int, 0, len(m.lines))
				posInRows := -1
				for idx, ln := range m.lines {
					if ln.kind == treeTableRowLine {
						if idx == curIdx {
							posInRows = len(rowIndices)
						}
						rowIndices = append(rowIndices, idx)
					}
				}
				if len(rowIndices) == 0 {
					return false
				}
				moveToRow := func(rowPos int) bool {
					if rowPos < 0 {
						rowPos = 0
					}
					if rowPos >= len(rowIndices) {
						rowPos = len(rowIndices) - 1
					}
					target := m.lines[rowIndices[rowPos]]
					focusKey.Set(target.key)
					hasFocusKey.Set(true)
					list.ScrollTo(rowIndices[rowPos], 0)
					return true
				}
				if k.Mods == 0 {
					switch k.Key {
					case ui.KeyDown:
						if posInRows < 0 {
							return moveToRow(0)
						}
						return moveToRow(posInRows + 1)
					case ui.KeyUp:
						if posInRows < 0 {
							return moveToRow(len(rowIndices) - 1)
						}
						return moveToRow(posInRows - 1)
					case ui.KeyHome:
						return moveToRow(0)
					case ui.KeyEnd:
						return moveToRow(len(rowIndices) - 1)
					case ui.KeyRight:
						if curIdx < 0 {
							return moveToRow(0)
						}
						ln := m.lines[curIdx]
						if ln.expandable && !expanded.PeekHas(ln.key) {
							setOpen(ln.item, ln.key, true)
							return true
						}
						if ln.expandable && expanded.PeekHas(ln.key) && curIdx+1 < len(m.lines) && m.lines[curIdx+1].kind == treeTableRowLine && m.lines[curIdx+1].parentKey == ln.key {
							focusKey.Set(m.lines[curIdx+1].key)
							hasFocusKey.Set(true)
							list.ScrollTo(curIdx+1, 0)
							return true
						}
						return false
					case ui.KeyLeft:
						if curIdx < 0 {
							return false
						}
						ln := m.lines[curIdx]
						if ln.expandable && expanded.PeekHas(ln.key) {
							setOpen(ln.item, ln.key, false)
							return true
						}
						if ln.hasParent {
							focusKey.Set(ln.parentKey)
							hasFocusKey.Set(true)
							if pIdx, ok := m.lineByKey[ln.parentKey]; ok {
								list.ScrollTo(pIdx, 0)
							}
							return true
						}
						return false
					case ui.KeySpace:
						if !options.Selectable || curIdx < 0 {
							return false
						}
						toggleSelect(m.lines[curIdx].key)
						return true
					case ui.KeyEnter:
						if curIdx < 0 {
							return false
						}
						ln := m.lines[curIdx]
						if ln.expandable {
							toggleOpen(ln.item, ln.key)
						} else if options.OnActivate != nil {
							options.OnActivate(ln.item)
						}
						return true
					}
				}
				if options.Selectable && (k.Mods == ui.Cmd || k.Mods == ui.Ctrl) && k.Key == ui.KeyA {
					toggleAll()
					return true
				}
				return false
			})

			if options.Empty != nil {
				empty := func() bool { return len(rowsMemo.Get()) == 0 }
				list.Hidden(empty)
				ui.Show(empty, options.Empty)
			}
			// Bottom padding matching uiarc's .grid { padding-bottom: 6px; }
			ui.Box().BaseStyle(s.Height(6), s.NoShrink(true))
		})

		if options.Footer != nil {
			options.Footer()
		} else if options.ShowFooter || options.Summary != nil || options.OnReset != nil {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(2, 4), s.Gap(10)).Children(func() {
				ui.Text(func() string {
					if options.Summary != nil {
						return options.Summary(selected.Keys())
					}
					if n := selected.Len(); n > 0 {
						return fmt.Sprintf("%d selected", n)
					}
					return "No rows selected"
				}).BaseStyle(s.FontSize(TypeScale.SM), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color {
						t := tokens()
						if selected.Len() > 0 {
							return t.Foreground
						}
						return t.TextMuted
					}))
				ui.Spacer()
				Button("Clear", ButtonOptions{
					Variant: Ghost,
					Size:    Small,
					Override: Override{
						Leading: func() { ui.Icon(lucide.X()).BaseStyle(s.Size(14)) },
						Style:   []s.Attr{s.MinHeight(32), s.Padding(0, 10), s.Radius(12)},
					},
				}).OnClick(func() { selected.Clear() })
				Button("Reset", ButtonOptions{
					Variant: Secondary,
					Size:    Small,
					Override: Override{
						Leading: func() { ui.Icon(lucide.RotateCcw()).BaseStyle(s.Size(14)) },
						Style:   []s.Attr{s.MinHeight(32), s.Padding(0, 12), s.Radius(12)},
					},
				}).OnClick(func() {
					if options.OnReset != nil {
						options.OnReset()
						return
					}
					selected.Clear()
					sortOrder.Set(ui.SortOrder{})
				})
			})
		}
	})

	return &TreeTableElement[Item, Key]{
		Element:  rootCol,
		Rows:     list,
		Expanded: expanded,
		Selected: selected,
		Sort:     sortOrder,
	}
}
