package list

import (
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeNode is one item of a Tree. Key is its stable identity in the
// expansion, the selection and the checks; it falls back to Label and must
// be unique in the tree. A node with Children is a branch, and so is a Lazy
// one. Disabled stops a node and everything below it from being chosen,
// checked or toggled.
type TreeNode struct {
	Key      string
	Label    string
	Icon     *ui.SVG
	Disabled bool
	Children []TreeNode
	// Lazy makes the node a branch before it has Children: the caller loads
	// them when OnExpandedChange reports it opened. Once loaded, an empty
	// branch shows nothing below it. Call State.BumpRevision() when Children are
	// edited in place. While it has no Children it takes a check of its own, so
	// a checked parent counts it; the loaded children do not inherit that
	// check and start unchecked.
	Lazy bool
	// Loading shows a spinner in place of the node's arrow while its
	// children are on their way, and makes the node a branch.
	Loading bool
	// LoadingFunc supplies a reactive loading state for this node.
	LoadingFunc func() bool
}

func (n *TreeNode) key() string {
	if n.Key != "" {
		return n.Key
	}
	return n.Label
}

func (n *TreeNode) isLoading() bool {
	if n.LoadingFunc != nil {
		return n.LoadingFunc()
	}
	return n.Loading
}

// TreeOptions configures a Tree. State is required and caller-owned.
type TreeOptions struct {
	// Label names the tree for assistive technology.
	Label string
	// Nodes are the top-level items. Call State.BumpRevision() after editing
	// them in place, or supply NodesFunc for signal-driven updates.
	Nodes []TreeNode
	// NodesFunc supplies reactive nodes. When non-nil, it overrides Nodes.
	NodesFunc func() []TreeNode
	// Selection selects how rows are chosen. The zero value chooses none: a
	// press then checks a Checkable row, or opens and closes a branch.
	Selection SelectionMode
	// Checkable shows a check box on every row. A branch is checked when all
	// leaves below it are, and mixed when some are.
	Checkable bool
	// Guides draws a hairline at each ancestor level of a row.
	Guides bool
	// State is required and owned by the caller.
	State *TreeState
	// Height fixes the viewport in DIPs; without it the tree sizes to its
	// rows, and MaxHeight caps it.
	Height    float32
	MaxHeight float32
	// Loading marks the nodes as on their way. With no rows the tree shows
	// LoadingRows placeholder rows at a few depths; with rows it dims them,
	// ignores input and draws a progress line along the top edge.
	Loading bool
	// LoadingFunc supplies a reactive loading state.
	LoadingFunc func() bool
	// LoadingRows is the number of placeholder rows; 0 shows 5.
	LoadingRows int
	// Disabled dims the tree, takes it out of the Tab order and stops every
	// key and click.
	Disabled bool
	// DisabledFunc supplies a reactive disabled state.
	DisabledFunc func() bool
	// OnAction reports a row activated by a click or Enter, not by Space.
	OnAction func(key string)
	// OnSelectionChange reports the chosen keys after a user change.
	OnSelectionChange func(keys []string)
	// OnCheckedChange reports the checked leaf keys after a user change.
	OnCheckedChange func(keys []string)
	// OnExpandedChange reports a branch the user opened or closed.
	OnExpandedChange func(key string, expanded bool)
	// OnContextMenu fills the menu opened on the row of key. A row that is
	// not chosen is chosen first, as Finder does; with Selection none the
	// choice is left alone. Disabled rows open none.
	OnContextMenu func(key string, m *ui.Menu)
}

// TreeState is the caller-owned expansion, selection, checks and scroll
// state of one Tree. Keep one per tree and do not copy it.
//
// The tree indexes its nodes and keeps the rows it shows between frames.
// Call BumpRevision when a node or its children are edited in place.
type TreeState struct {
	c *ui.Context

	el        *ui.ListElement[treeRow, string]
	selKey    *ui.Signal[string]
	selSet    *ui.Set[string]
	expanded  *ui.Set[string]
	checked   *ui.Set[string]
	cursorKey *ui.Signal[string]
	revSig    *ui.Signal[uint64]
	countsSig *ui.Signal[uint64]
	rowsSig   *ui.Signal[[]treeRow]

	entries []treeEntry // every node, parents before their children
	byKey   map[string]int32
	rows    []int32 // the entry indices shown, in order
	rowEls  map[string]ui.Element

	anchor string

	// typed is the prefix typed within typeWindow of typedAt.
	typed   string
	typedAt time.Time

	// revealKey tracks the branch subtree most recently opened for enter reveal.
	revealKey string
	revealAt  time.Time
}

func (s *TreeState) init() {
	if s.selKey == nil {
		s.selKey = ui.NewSignal("")
	}
	if s.selSet == nil {
		s.selSet = ui.NewSet[string]()
	}
	if s.expanded == nil {
		s.expanded = ui.NewSet[string]()
	}
	if s.checked == nil {
		s.checked = ui.NewSet[string]()
	}
	if s.cursorKey == nil {
		s.cursorKey = ui.NewSignal("")
	}
	if s.revSig == nil {
		s.revSig = ui.NewSignal[uint64](0)
	}
	if s.countsSig == nil {
		s.countsSig = ui.NewSignal[uint64](0)
	}
	if s.rowsSig == nil {
		s.rowsSig = ui.NewSignalFunc([]treeRow(nil), slices.Equal)
	}
	if s.byKey == nil {
		s.byKey = make(map[string]int32)
	}
	if s.rowEls == nil {
		s.rowEls = make(map[string]ui.Element)
	}
}

// treeEntry is an indexed node. end is the entry after its subtree, pos and
// size place it among its siblings, and leaves and checked count the leaves
// below it (itself for a leaf).
type treeEntry struct {
	node      *TreeNode
	key       string
	parent    int32
	depth     int32
	end       int32
	pos, size int32
	leaves    int32
	checked   int32
	disabled  bool
}

// unit reports whether the entry holds its own check: a leaf, or a branch
// whose children are not there yet.
func (e *treeEntry) unit() bool { return len(e.node.Children) == 0 }

func (e *treeEntry) branch() bool {
	return len(e.node.Children) > 0 || e.node.Lazy || e.node.isLoading()
}

// treeRow is the comparable value passed to ui.List. It omits expanded, checked,
// selected and cursor state so interactive state transitions update live on
// existing rows without rebuilding them.
type treeRow struct {
	key      string
	label    string
	icon     *ui.SVG
	depth    int32
	pos      int32
	size     int32
	disabled bool
	branch   bool
	unit     bool
	lazy     bool
}

// typeWindow is how long typed letters keep building one prefix: the
// toolkit's pause (MyGo ui/input.go, typePause), as a menu's.
const typeWindow = time.Second

// Focus gives the tree the keyboard focus and reports whether it was mounted.
func (s *TreeState) Focus() bool {
	if s.el == nil || !s.el.Valid() {
		return false
	}
	s.el.Focus()
	return true
}

// Focused reports whether the tree holds the keyboard focus.
func (s *TreeState) Focused() bool { return s.el != nil && s.el.Focused() }

// FocusWithin reports whether the tree or a row inside it holds the focus.
func (s *TreeState) FocusWithin() bool { return s.el != nil && s.el.FocusWithin() }

// ScrollTo scrolls row into view according to align.
func (s *TreeState) ScrollTo(row int, align mygostyle.Alignment) {
	if s.el != nil {
		s.el.ScrollTo(row, align)
	}
}

// Visible reports the first and last row indices currently visible.
func (s *TreeState) Visible() (first, last int) {
	if s.el == nil {
		return 0, 0
	}
	return s.el.Visible()
}

// SelectedKey returns the chosen key in SelectionSingle mode.
func (s *TreeState) SelectedKey() string {
	s.init()
	return s.selKey.Get()
}

// SetSelectedKey sets the chosen key in SelectionSingle mode.
func (s *TreeState) SetSelectedKey(key string) {
	s.init()
	s.selKey.Set(key)
}

// SelectedKeySignal returns the signal backing the single selection key.
func (s *TreeState) SelectedKeySignal() *ui.Signal[string] {
	s.init()
	return s.selKey
}

// Selected returns the chosen keys set in SelectionMultiple mode.
func (s *TreeState) Selected() *ui.Set[string] {
	s.init()
	return s.selSet
}

// BumpRevision notifies the tree that nodes or children edited in place
// should be re-indexed.
func (s *TreeState) BumpRevision() {
	s.init()
	s.revSig.Set(s.revSig.Peek() + 1)
}

// IsExpanded reports whether the branch of key shows its children.
func (s *TreeState) IsExpanded(key string) bool {
	s.init()
	return s.expanded.Has(key)
}

// SetExpanded opens or closes the branch of key.
func (s *TreeState) SetExpanded(key string, open bool) {
	s.init()
	if s.expanded.PeekHas(key) == open {
		return
	}
	s.expanded.Set(key, open)
	if len(s.entries) > 0 {
		s.flatten()
	}
}

// IsChecked reports whether the leaf of key is checked.
func (s *TreeState) IsChecked(key string) bool {
	s.init()
	return s.checked.Has(key)
}

// SetChecked checks or unchecks the leaf of key. Branches follow their
// leaves and hold no check of their own.
func (s *TreeState) SetChecked(key string, on bool) {
	s.init()
	if s.checked.PeekHas(key) == on {
		return
	}
	s.checked.Set(key, on)
	if len(s.entries) > 0 {
		s.recount()
	}
}

// CheckedKeys returns the checked leaf keys, in no order.
func (s *TreeState) CheckedKeys() []string {
	s.init()
	return s.checked.Keys()
}

// IsSelected reports whether key is chosen in either mode.
func (s *TreeState) IsSelected(key string) bool {
	s.init()
	return s.selKey.Get() == key || s.selSet.Has(key)
}

// selected reports whether key is chosen in mode, apart from what the other
// mode's store still holds.
func (s *TreeState) selected(mode SelectionMode, key string) bool {
	switch mode {
	case SelectionSingle:
		return key != "" && s.selKey.Get() == key
	case SelectionMultiple:
		return s.selSet.Has(key)
	}
	return false
}

// selectedKeys returns the chosen keys for mode.
func (s *TreeState) selectedKeys(mode SelectionMode) []string {
	switch mode {
	case SelectionSingle:
		if k := s.selKey.Peek(); k != "" {
			return []string{k}
		}
	case SelectionMultiple:
		return s.selSet.PeekKeys()
	}
	return nil
}

// sync re-indexes nodes, recalculates checked counts, and rebuilds rowsSig.
func (s *TreeState) sync(nodes []TreeNode) {
	s.reindex(nodes)
	s.recount()
	s.flatten()
}

// reindex lists every node, keeping the keyboard's place by key.
func (s *TreeState) reindex(nodes []TreeNode) {
	at := s.cursorKey.Peek()
	s.entries = s.entries[:0]
	clear(s.byKey)
	s.index(nodes, -1, 0, false)
	nextCursor := ""
	if at != "" {
		if i, ok := s.byKey[at]; ok && !s.entries[i].disabled {
			nextCursor = at
		}
	}
	s.cursorKey.Set(nextCursor)
}

// index appends nodes and their subtrees, and returns their leaf count.
func (s *TreeState) index(nodes []TreeNode, parent, depth int32, disabled bool) int32 {
	var leaves int32
	for i := range nodes {
		n := &nodes[i]
		key := n.key()
		at := len(s.entries)
		s.entries = append(s.entries, treeEntry{
			node: n, key: key, parent: parent, depth: depth,
			pos: int32(i + 1), size: int32(len(nodes)),
			leaves: 1, disabled: disabled || n.Disabled,
		})
		s.byKey[key] = int32(at)
		if len(n.Children) > 0 {
			below := s.index(n.Children, int32(at), depth+1, disabled || n.Disabled)
			s.entries[at].leaves = below
		}
		s.entries[at].end = int32(len(s.entries))
		leaves += s.entries[at].leaves
	}
	return leaves
}

// recount counts the checked leaves below every branch. Children follow
// their parent, so a pass from the end sums each subtree before its root.
func (s *TreeState) recount() {
	for i := range s.entries {
		s.entries[i].checked = 0
	}
	for i := len(s.entries) - 1; i >= 0; i-- {
		e := &s.entries[i]
		if e.unit() && s.checked.PeekHas(e.key) {
			e.checked = 1
		}
		if e.parent >= 0 {
			s.entries[e.parent].checked += e.checked
		}
	}
	s.countsSig.Set(s.countsSig.Peek() + 1)
}

func (s *TreeState) checkState(key string) (on, mixed bool) {
	_ = s.countsSig.Get()
	_ = s.checked.Has(key)
	i, ok := s.byKey[key]
	if !ok {
		return false, false
	}
	e := &s.entries[i]
	on = e.checked == e.leaves && e.leaves > 0
	mixed = e.checked > 0 && e.checked < e.leaves
	return on, mixed
}

func (s *TreeState) nodeLoading(key string) bool {
	_ = s.revSig.Get()
	i, ok := s.byKey[key]
	if !ok {
		return false
	}
	return s.entries[i].node.isLoading()
}

// flatten lists the entries shown: the top level, and the children of open
// branches. A keyboard place hidden by a closed branch moves to that branch;
// without one, the keyboard starts at the first enabled row.
func (s *TreeState) flatten() {
	s.rows = s.rows[:0]
	for i := 0; i < len(s.entries); {
		e := &s.entries[i]
		s.rows = append(s.rows, int32(i))
		if e.branch() && !s.expanded.PeekHas(e.key) {
			i = int(e.end)
		} else {
			i++
		}
	}
	listRows := make([]treeRow, len(s.rows))
	for r, idx := range s.rows {
		e := &s.entries[idx]
		listRows[r] = treeRow{
			key:      e.key,
			label:    e.node.Label,
			icon:     e.node.Icon,
			depth:    e.depth,
			pos:      e.pos,
			size:     e.size,
			disabled: e.disabled,
			branch:   e.branch(),
			unit:     e.unit(),
			lazy:     e.node.Lazy,
		}
	}
	s.rowsSig.Set(listRows)

	cur := s.cursorKey.Peek()
	if cur != "" {
		if i, ok := s.byKey[cur]; ok {
			for p := s.entries[i].parent; p >= 0; p = s.entries[p].parent {
				if !s.expanded.PeekHas(s.entries[p].key) {
					cur = s.entries[p].key
				}
			}
			s.cursorKey.Set(cur)
			return
		}
	}
	for _, i := range s.rows {
		if !s.entries[i].disabled {
			s.cursorKey.Set(s.entries[i].key)
			return
		}
	}
	s.cursorKey.Set("")
}

func (s *TreeState) cursorIndex() int32 {
	if i, ok := s.byKey[s.cursorKey.Peek()]; ok {
		return i
	}
	return -1
}

// rowOf returns the row showing entry i, or -1.
func (s *TreeState) rowOf(i int32) int {
	for r, at := range s.rows {
		if at == i {
			return r
		}
	}
	return -1
}

// setCursor moves the keyboard to row r and scrolls it into view.
func (s *TreeState) setCursor(r int) {
	if r < 0 || r >= len(s.rows) {
		return
	}
	s.cursorKey.Set(s.entries[s.rows[r]].key)
	s.ScrollTo(r, 0)
}

// move steps the keyboard by rows from the current one, over disabled rows.
// From no row it starts at the edge the step comes from.
func (s *TreeState) move(step int) {
	r := s.rowOf(s.cursorIndex())
	if r < 0 && step < 0 {
		r = len(s.rows)
	}
	for r += step; r >= 0 && r < len(s.rows); r += step {
		if !s.entries[s.rows[r]].disabled {
			s.setCursor(r)
			return
		}
	}
}

// page moves the keyboard by the rows in view, stopping at the last enabled
// row on the way.
func (s *TreeState) page(dir int) {
	first, last := s.Visible()
	r := s.rowOf(s.cursorIndex())
	to := min(max(r+dir*max(last-first, 1), 0), len(s.rows)-1)
	for t := to; t != r && t >= 0; t -= dir {
		if !s.entries[s.rows[t]].disabled {
			s.setCursor(t)
			return
		}
	}
}

// edge moves the keyboard to the first or the last enabled row.
func (s *TreeState) edge(last bool) {
	s.cursorKey.Set("")
	if last {
		s.move(-1)
	} else {
		s.move(1)
	}
}

// typeahead moves the keyboard to the row whose label starts with what was
// typed, as typePrefix finds it.
func (s *TreeState) typeahead(r rune, now time.Time) {
	n := len(s.rows)
	if n == 0 {
		return
	}
	prefix, next := typePrefix(&s.typed, &s.typedAt, r, now)
	curRow := s.rowOf(s.cursorIndex())
	from := max(curRow, 0)
	if next && curRow >= 0 {
		from = curRow + 1
	}
	for d := range n {
		row := (from + d) % n
		e := &s.entries[s.rows[row]]
		if !e.disabled && strings.HasPrefix(strings.ToLower(e.node.Label), prefix) {
			s.setCursor(row)
			return
		}
	}
}

// current returns the entry under the keyboard, or nil.
func (s *TreeState) current() *treeEntry {
	i := s.cursorIndex()
	if i < 0 || int(i) >= len(s.entries) {
		return nil
	}
	return &s.entries[i]
}

// toggleExpanded opens or closes the branch of key and reports it.
func (s *TreeState) toggleExpanded(o TreeOptions, key string) {
	open := !s.expanded.PeekHas(key)
	if open && s.c != nil {
		s.revealKey = key
		s.revealAt = s.c.Now()
	} else if !open && s.revealKey == key {
		s.revealKey = ""
	}
	s.SetExpanded(key, open)
	if o.OnExpandedChange != nil {
		o.OnExpandedChange(key, open)
	}
}

// descend opens the branch under the keyboard, or moves to its first child.
func (s *TreeState) descend(o TreeOptions) {
	e := s.current()
	if e == nil || !e.branch() {
		return
	}
	if !s.expanded.PeekHas(e.key) {
		s.toggleExpanded(o, e.key)
		return
	}
	if r := s.rowOf(s.cursorIndex()); r+1 < len(s.rows) && !s.entries[s.rows[r+1]].disabled {
		s.setCursor(r + 1)
	}
}

// ascend closes the branch under the keyboard, or moves to its parent.
func (s *TreeState) ascend(o TreeOptions) {
	e := s.current()
	if e == nil {
		return
	}
	if e.branch() && s.expanded.PeekHas(e.key) {
		s.toggleExpanded(o, e.key)
		return
	}
	if e.parent >= 0 && !s.entries[e.parent].disabled {
		s.setCursor(s.rowOf(e.parent))
	}
}

// toggleChecked checks every enabled leaf of key's subtree, or unchecks them
// when all already are.
func (s *TreeState) toggleChecked(o TreeOptions, key string) {
	i, ok := s.byKey[key]
	if !ok {
		return
	}
	end := s.entries[i].end
	on := false
	for j := i; j < end; j++ {
		if e := &s.entries[j]; e.unit() && !e.disabled && !s.checked.PeekHas(e.key) {
			on = true
			break
		}
	}
	changed := false
	for j := i; j < end; j++ {
		if e := &s.entries[j]; e.unit() && !e.disabled {
			if s.checked.PeekHas(e.key) != on {
				s.checked.Set(e.key, on)
				changed = true
			}
		}
	}
	if changed {
		s.recount()
		if o.OnCheckedChange != nil {
			o.OnCheckedChange(s.checked.PeekKeys())
		}
	}
}

// choose sets the single selection to key and reports a change.
func (s *TreeState) choose(o TreeOptions, key string) {
	if s.selKey.Peek() == key {
		return
	}
	s.selKey.Set(key)
	if o.OnSelectionChange != nil {
		o.OnSelectionChange(s.selectedKeys(SelectionSingle))
	}
}

// setSelected makes keys the multiple selection, or adds them to it, and
// reports a change.
func (s *TreeState) setSelected(o TreeOptions, keys []string, add bool) {
	changed := false
	if !add {
		keep := make(map[string]bool, len(keys))
		for _, k := range keys {
			keep[k] = true
		}
		for _, k := range s.selSet.PeekKeys() {
			if !keep[k] {
				s.selSet.Delete(k)
				changed = true
			}
		}
	}
	for _, k := range keys {
		if !s.selSet.PeekHas(k) {
			s.selSet.Add(k)
			changed = true
		}
	}
	if changed && o.OnSelectionChange != nil {
		o.OnSelectionChange(s.selectedKeys(SelectionMultiple))
	}
}

// enabledKeys lists the keys of the enabled rows from row a to row b, either
// way round.
func (s *TreeState) enabledKeys(a, b int) []string {
	if a > b {
		a, b = b, a
	}
	var keys []string
	for r := max(a, 0); r <= b && r < len(s.rows); r++ {
		if e := &s.entries[s.rows[r]]; !e.disabled {
			keys = append(keys, e.key)
		}
	}
	return keys
}

// rowOfKey returns the row showing key, or -1.
func (s *TreeState) rowOfKey(key string) int {
	for r, i := range s.rows {
		if s.entries[i].key == key {
			return r
		}
	}
	return -1
}

// chooseMultiple applies a press on entry key as desktop lists do: it replaces
// the selection, Cmd or Ctrl toggles the row, Shift selects from the anchor
// (adding to the selection with Cmd or Ctrl too).
func (s *TreeState) chooseMultiple(o TreeOptions, key string, mods ui.Modifiers) {
	i, ok := s.byKey[key]
	if !ok {
		return
	}
	toggle := mods&ui.Cmd != 0
	if mods&ui.Shift != 0 {
		from := s.rowOfKey(s.anchor)
		if from < 0 {
			from = s.rowOf(i)
		}
		s.setSelected(o, s.enabledKeys(from, s.rowOf(i)), toggle)
		return
	}
	s.anchor = key
	if !toggle {
		s.setSelected(o, []string{key}, false)
		return
	}
	if s.selSet.PeekHas(key) {
		s.selSet.Delete(key)
		if o.OnSelectionChange != nil {
			o.OnSelectionChange(s.selectedKeys(SelectionMultiple))
		}
		return
	}
	s.setSelected(o, []string{key}, true)
}

// extend moves the keyboard by step and selects from the anchor to it.
func (s *TreeState) extend(o TreeOptions, step int) {
	e := s.current()
	if e == nil {
		return
	}
	if s.rowOfKey(s.anchor) < 0 {
		s.anchor = e.key
	}
	before := s.cursorKey.Peek()
	s.move(step)
	if after := s.cursorKey.Peek(); after != "" && after != before {
		s.chooseMultiple(o, after, ui.Shift)
	}
}

// selectAll chooses every enabled row in view.
func (s *TreeState) selectAll(o TreeOptions) {
	s.setSelected(o, s.enabledKeys(0, len(s.rows)-1), false)
}

// selectForMenu chooses the row of key when the menu opens on it and it is
// not chosen yet.
func (s *TreeState) selectForMenu(o TreeOptions, key string) {
	switch o.Selection {
	case SelectionSingle:
		s.choose(o, key)
	case SelectionMultiple:
		if !s.selSet.PeekHas(key) {
			s.anchor = key
			s.setSelected(o, []string{key}, false)
		}
	}
	if r := s.rowOfKey(key); r >= 0 {
		s.cursorKey.Set(key)
	}
}

// activate is a click or Enter on entry key: it chooses the row, or without a
// selection checks it, or opens and closes a branch, and reports the action.
func (s *TreeState) activate(o TreeOptions, key string, mods ui.Modifiers) {
	s.toggle(o, key, mods)
	if o.OnAction != nil {
		o.OnAction(key)
	}
}

// toggle does what activate does apart from reporting the action; Space
// takes it for a multiple selection.
func (s *TreeState) toggle(o TreeOptions, key string, mods ui.Modifiers) {
	i, ok := s.byKey[key]
	if !ok {
		return
	}
	e := &s.entries[i]
	s.cursorKey.Set(key)
	switch {
	case o.Selection == SelectionSingle:
		s.choose(o, key)
	case o.Selection == SelectionMultiple:
		s.chooseMultiple(o, key, mods)
	case o.Checkable:
		s.toggleChecked(o, key)
	case e.branch():
		s.toggleExpanded(o, key)
	}
}

func (s *TreeState) isRevealing(key string) bool {
	if s.revealKey == "" || s.c == nil || s.c.Now().Sub(s.revealAt) >= theme.Motion().Reveal+revealSlack {
		return false
	}
	ri, ok := s.byKey[s.revealKey]
	if !ok {
		return false
	}
	ki, ok := s.byKey[key]
	if !ok {
		return false
	}
	return ri < ki && ki < s.entries[ri].end
}

func (s *TreeState) syncActiveDescendant() {
	if s.el == nil {
		return
	}
	var el ui.Element
	if k := s.cursorKey.Peek(); k != "" {
		el = s.rowEls[k]
	}
	s.el.ActiveDescendant(el)
}

func (s *TreeState) rtl() bool {
	return s.c != nil && s.c.Direction() == ui.RightToLeft
}

// Tree renders an expandable hierarchy. Rows are virtualized through the
// native List and the rows shown are kept in a reactive signal, so a tree of
// thousands of nodes costs what its viewport holds.
//
// The tree is one stop of Tab. Up, Down, Home and End move among the rows,
// the arrow toward the content opens a branch or moves to its first child,
// the other closes it or moves to its parent, Enter activates, Space checks
// a Checkable row, and typing letters moves to the next row starting with
// them. A double click opens and closes a branch.
//
// With SelectionMultiple a click chooses one row, Cmd or Ctrl toggles a row,
// Shift selects the range from the last one clicked, Shift with Up or Down
// extends it, and Cmd or Ctrl with A chooses every enabled row in view.
// Opening a branch fades its rows in over a moment and slides the rows below
// down; closing one shows its arrow turn and drops the rows at once.
func Tree(o TreeOptions) ui.Element {
	c := ui.Current()
	s := o.State
	if s == nil {
		panic("list: Tree requires a caller-owned State")
	}
	s.init()
	s.c = c

	nodesOf := func() []TreeNode {
		if o.NodesFunc != nil {
			return o.NodesFunc()
		}
		return o.Nodes
	}
	isLoading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	isDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}

	s.sync(nodesOf())

	st := treeStyle{
		radius: theme.RadiusScale().SM,
		padX:   theme.Scale(theme.Space(2)),
		gap:    theme.Scale(theme.Space(1.5)),
		indent: theme.Scale(theme.Space(4)),
		height: theme.Scale(28),
		mark:   theme.Scale(theme.Space(4)),
		guides: o.Guides,
	}
	padding := theme.Scale(theme.Space(1))

	rootAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Gap(0),
		mygostyle.Position(mygostyle.Relative),
	}
	if o.Height > 0 {
		rootAttrs = append(rootAttrs, mygostyle.Height(o.Height))
	}
	if o.MaxHeight > 0 {
		rootAttrs = append(rootAttrs, mygostyle.MaxHeight(o.MaxHeight))
	}
	root := ui.Column().Style(rootAttrs...).Disabled(isDisabled)

	var listEl *ui.ListElement[treeRow, string]
	listAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Gap(0),
		mygostyle.Dynamic(func() mygostyle.Attr {
			if len(s.rowsSig.Get()) == 0 {
				return mygostyle.Of(
					mygostyle.Padding(0),
					mygostyle.Height(0),
					mygostyle.MinHeight(0),
					mygostyle.MaxHeight(0),
				)
			}
			var attrs []mygostyle.Attr
			attrs = append(attrs, mygostyle.Padding(padding))
			if o.Height > 0 {
				attrs = append(attrs, mygostyle.Grow(1), mygostyle.MinHeight(0))
			} else if o.MaxHeight > 0 {
				attrs = append(attrs, mygostyle.MaxHeight(o.MaxHeight))
			}
			return mygostyle.Of(attrs...)
		}),
	}

	root.Children(func() {
		listEl = ui.List(s.rowsSig, func(r treeRow) string { return r.key }, func(r treeRow, _ ui.ListRow) {
			buildTreeRow(s, o, r, st, isDisabled, listEl)
		}).MoveAnimation(ui.Animation{Duration: theme.Motion().Reveal, Ease: theme.Motion().Ease}).
			Style(listAttrs...)
		ui.Show(func() bool { return len(s.rowsSig.Get()) == 0 && isLoading() }, func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(padding)).Children(func() {
				buildSkeletonRows(o.LoadingRows, st.height, st.padX, treeSkeletonIndent)
			})
		})
	})

	s.el = listEl
	listEl.Focusable().
		FocusRing(false).
		Role(ui.RoleTree).
		Label(o.Label).
		Multiselectable(o.Selection == SelectionMultiple).
		Busy(isLoading)

	shown := refreshing(root, listEl.Element, func() bool {
		return len(s.rowsSig.Get()) > 0 && isLoading()
	})
	listEl.Style(ui.LiveOpacity(func() float32 {
		if len(s.rowsSig.Get()) == 0 {
			return 1
		}
		return busy.Dimmed(shown.Get())
	}))

	ui.Effect(func() {
		_ = s.revSig.Get()
		s.sync(nodesOf())
	})
	ui.Effect(func() {
		_ = s.cursorKey.Get()
		_ = s.rowsSig.Get()
		s.syncActiveDescendant()
	})

	bindTreeKeys(s, listEl.Element, o, isDisabled)
	if o.OnContextMenu != nil {
		// Shift+F10 and the menu key open the menu of the row the keys are
		// on; a row's own menu takes the pointer's.
		listEl.ContextMenu(func(m *ui.Menu) {
			if isDisabled() {
				return
			}
			e := s.current()
			if e == nil || e.disabled {
				return
			}
			s.selectForMenu(o, e.key)
			o.OnContextMenu(e.key, m)
		})
	}
	return root
}

// treeStyle holds metrics shared by rows.
type treeStyle struct {
	radius, padX, gap    float32
	indent, height, mark float32
	guides               bool
}

// revealSlack keeps the reveal's transitions on past its duration, so the
// last frame of the motion still finds them.
const revealSlack = 100 * time.Millisecond

func buildTreeRow(s *TreeState, o TreeOptions, r treeRow, st treeStyle, isDisabled func() bool, listEl *ui.ListElement[treeRow, string]) {
	c := ui.Current()
	key := r.key
	start := st.padX + float32(r.depth)*st.indent

	rowAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.NoShrink(true),
		mygostyle.Gap(st.gap),
		mygostyle.Align(mygostyle.Center),
		mygostyle.PaddingStart(start),
		mygostyle.PaddingEnd(st.padX),
		mygostyle.MinHeight(st.height),
		mygostyle.Radius(st.radius),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
		mygostyle.Background(mygostyle.Transparent),
	}
	if !r.disabled {
		rowAttrs = append(rowAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
	}
	if s.isRevealing(key) {
		m := theme.Motion()
		rowAttrs = append(rowAttrs,
			mygostyle.Enter(mygostyle.Opacity(0)),
			ui.Animate(&ui.Transition{
				Animation: ui.Animation{Duration: m.Reveal, Ease: m.Ease, NonMotion: true},
				Opacity:   true,
			}),
		)
	}

	row := ui.Row().Style(rowAttrs...).
		Role(ui.RoleTreeItem).
		Label(r.label).
		Level(int(r.depth)+1).
		PositionInSet(int(r.pos), int(r.size)).
		Disabled(func() bool { return r.disabled && !isDisabled() })

	// A tree item's content is not read apart from it, and MyGo keeps one
	// state for chosen and checked: a Checkable row reports its check, which
	// alone can be mixed, and any other row its selection.
	if o.Checkable {
		row.AccessMixed(func() bool {
			_, mixed := s.checkState(key)
			return mixed
		}).Checked(func() bool {
			on, _ := s.checkState(key)
			return on
		})
	} else if o.Selection != SelectionNone {
		row.AccessSelected(func() bool { return s.selected(o.Selection, key) })
	}

	if r.branch {
		row.Expanded(func() bool { return s.expanded.Has(key) }).
			Busy(func() bool { return s.nodeLoading(key) })
	}

	s.rowEls[key] = row
	if s.cursorKey.Peek() == key {
		s.syncActiveDescendant()
	}
	ui.OnCleanup(func() {
		if s.rowEls[key] == row {
			delete(s.rowEls, key)
		}
	})

	hovered := ui.NewSignal(false)
	if !r.disabled {
		row.OnHover(hovered.Set)
	}

	ui.Effect(func() {
		_ = hovered.Get()
		_ = s.selected(o.Selection, key)
		_ = s.cursorKey.Get()
		_ = listEl.FocusVisible()
		_ = isDisabled()
		row.Repaint()
	})

	peekSelected := func() bool {
		switch o.Selection {
		case SelectionSingle:
			return key != "" && s.selKey.Peek() == key
		case SelectionMultiple:
			return s.selSet.PeekHas(key)
		}
		return false
	}

	depth := r.depth
	row.Draw(func(p *ui.Painter, box ui.Rect) {
		pal := theme.ColorsFor(c)
		selected := peekSelected()
		enabled := !r.disabled && !isDisabled()
		switch {
		case selected:
			p.Fill(box, pal.Input, st.radius)
		case enabled && hovered.Peek():
			p.Fill(box, pal.Accent, st.radius)
		}
		if st.guides {
			drawTreeGuides(p, box, depth, st, s.rtl(), pal.Border)
		}
		if listEl.FocusVisible() && s.cursorKey.Peek() == key {
			p.FocusRing(box, st.radius)
		}
	})

	// A press on the arrow or the check box moves the keyboard there too.
	take := func() {
		if !s.Focused() {
			s.Focus()
		}
		s.cursorKey.Set(key)
	}
	row.Children(func() {
		buildTreeArrow(s, o, r, st, isDisabled, take)
		if o.Checkable {
			buildTreeCheck(s, o, r, st, isDisabled, take)
		}
		if r.icon != nil {
			ui.Icon(r.icon).Style(
				mygostyle.Width(st.mark),
				mygostyle.Height(st.mark),
				mygostyle.NoShrink(true),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
			)
		}
		// The fill marks the chosen row: a heavier label would be wider
		// and shift what follows it.
		style.Text(ui.Text(r.label), theme.SM()).
			Style(mygostyle.SingleLine(true), mygostyle.Grow(1), mygostyle.MinWidth(0)).
			TooltipTruncated()
	})

	if !r.disabled {
		row.OnClick(func() {
			if isDisabled() {
				return
			}
			if !s.Focused() {
				s.Focus()
			}
			s.activate(o, key, ui.Current().Modifiers())
		})
		if r.branch && (o.Selection != SelectionNone || o.Checkable) {
			row.OnPointer(func(ev ui.PointerEvent) {
				if isDisabled() {
					return
				}
				if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
					s.toggleExpanded(o, key)
				}
			})
		}
		if o.OnContextMenu != nil {
			row.ContextMenu(func(m *ui.Menu) {
				if isDisabled() {
					return
				}
				s.selectForMenu(o, key)
				o.OnContextMenu(key, m)
			})
		}
	}
}

// drawTreeGuides strokes a hairline through the arrow column of each ancestor
// of a row at depth.
func drawTreeGuides(p *ui.Painter, box ui.Rect, depth int32, st treeStyle, rtl bool, border mygostyle.Color) {
	for d := range depth {
		x := box.X + st.padX + float32(d)*st.indent + st.mark/2
		if rtl {
			x = box.X + box.W - (st.padX + float32(d)*st.indent + st.mark/2)
		}
		p.Fill(ui.Rect{X: x - theme.Hairline/2, Y: box.Y, W: theme.Hairline, H: box.H}, border, 0)
	}
}

// buildTreeArrow builds a branch's disclosure arrow, or the room a leaf
// keeps so labels line up.
func buildTreeArrow(s *TreeState, o TreeOptions, r treeRow, st treeStyle, isDisabled func() bool, take func()) {
	c := ui.Current()
	arrow := ui.Box().Style(
		mygostyle.Width(st.mark),
		mygostyle.Height(st.mark),
		mygostyle.NoShrink(true),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
	).Role(ui.RoleNone)
	if !r.branch {
		return
	}
	key := r.key
	loading := func() bool { return s.nodeLoading(key) }
	m := theme.Motion()
	anim := ui.Animation{Duration: m.Reveal, Ease: m.Ease, NonMotion: theme.ReduceMotion()}

	arrow.Children(func() {
		ui.Show(loading, func() {
			busy.Spinner(12, theme.ColorsFor(c).Muted)
		})
		ui.Show(func() bool { return !loading() }, func() {
			ui.Icon(treeArrowIcon).Style(
				mygostyle.Width(st.mark),
				mygostyle.Height(st.mark),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
				mygostyle.Rotate(func() float32 {
					if s.expanded.Has(key) {
						return 90
					}
					if s.rtl() {
						return 180
					}
					return 0
				}),
				ui.Animate(&ui.Transition{Animation: anim, Pose: true}),
			)
		})
	})

	if !r.disabled {
		arrow.OnClick(func() {
			if isDisabled() {
				return
			}
			take()
			s.toggleExpanded(o, key)
		})
	}
}

// buildTreeCheck builds r's check box: checked when every leaf below it is,
// mixed when some are.
func buildTreeCheck(s *TreeState, o TreeOptions, r treeRow, st treeStyle, isDisabled func() bool, take func()) {
	c := ui.Current()
	key := r.key
	radius := theme.Scale(4)
	box := ui.Box().Style(
		mygostyle.Width(st.mark),
		mygostyle.Height(st.mark),
		mygostyle.NoShrink(true),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
	).Role(ui.RoleNone)

	onFn := func() bool {
		on, _ := s.checkState(key)
		return on
	}
	mixedFn := func() bool {
		_, mixed := s.checkState(key)
		return mixed
	}
	fill := motion.Color(func() mygostyle.Color {
		t := theme.ColorsFor(c)
		if on, mixed := s.checkState(key); on || mixed {
			return t.Primary
		}
		if c.Theme().Dark {
			return t.Input.Alpha(0.32)
		}
		return t.Background
	})
	border := motion.Color(func() mygostyle.Color {
		t := theme.ColorsFor(c)
		if on, mixed := s.checkState(key); on || mixed {
			return t.Primary
		}
		return t.Input
	})
	tick := motion.Progress(onFn)
	dash := motion.Progress(mixedFn)

	ui.Effect(func() {
		_ = fill.Get()
		_ = border.Get()
		_ = tick.Get()
		_ = dash.Get()
		box.Repaint()
	})

	glyph := theme.Scale(theme.Space(2.5))
	var path ui.Path
	box.Draw(func(p *ui.Painter, rect ui.Rect) {
		p.Fill(rect, fill.Peek(), radius)
		p.Border(rect, border.Peek(), theme.Hairline, radius)
		tv, dv := tick.Peek(), dash.Peek()
		if tv <= 0 && dv <= 0 {
			return
		}
		ink := theme.ColorsFor(c).PrimaryForeground
		mark := ui.Rect{X: rect.X + (rect.W-glyph)/2, Y: rect.Y + (rect.H-glyph)/2, W: glyph, H: glyph}
		drawTick(p, &path, mark, tv, onFn(), ink)
		drawDash(p, &path, mark, dv, mixedFn(), ink)
	})

	if !r.disabled {
		box.OnClick(func() {
			if isDisabled() {
				return
			}
			take()
			s.toggleChecked(o, key)
		})
	}
}

// bindTreeKeys registers the tree's keyboard behavior on its focusable list.
func bindTreeKeys(s *TreeState, list ui.Element, o TreeOptions, isDisabled func() bool) {
	list.OnShortcut(0, ui.KeyDown, func() {
		if !isDisabled() {
			s.move(1)
		}
	})
	list.OnShortcut(0, ui.KeyUp, func() {
		if !isDisabled() {
			s.move(-1)
		}
	})
	list.OnShortcut(0, ui.KeyHome, func() {
		if !isDisabled() {
			s.edge(false)
		}
	})
	list.OnShortcut(0, ui.KeyEnd, func() {
		if !isDisabled() {
			s.edge(true)
		}
	})
	list.OnShortcut(0, ui.KeyRight, func() {
		if isDisabled() {
			return
		}
		if s.rtl() {
			s.ascend(o)
		} else {
			s.descend(o)
		}
	})
	list.OnShortcut(0, ui.KeyLeft, func() {
		if isDisabled() {
			return
		}
		if s.rtl() {
			s.descend(o)
		} else {
			s.ascend(o)
		}
	})
	list.OnShortcut(0, ui.KeyEnter, func() {
		if !isDisabled() {
			if cur := s.cursorKey.Peek(); cur != "" {
				s.activate(o, cur, 0)
			}
		}
	})
	list.OnShortcut(0, ui.KeySpace, func() {
		if isDisabled() {
			return
		}
		cur := s.cursorKey.Peek()
		switch {
		case cur == "":
		case o.Checkable:
			s.toggleChecked(o, cur)
		default:
			// Space toggles a row of a multiple selection, as Cmd-click does.
			s.toggle(o, cur, ui.Cmd)
		}
	})
	if o.Selection == SelectionMultiple {
		list.OnShortcut(ui.Shift, ui.KeyDown, func() {
			if !isDisabled() {
				s.extend(o, 1)
			}
		})
		list.OnShortcut(ui.Shift, ui.KeyUp, func() {
			if !isDisabled() {
				s.extend(o, -1)
			}
		})
		list.OnShortcut(ui.Cmd, ui.KeyA, func() {
			if !isDisabled() {
				s.selectAll(o)
			}
		})
	}
	// As in ListBox, the page keys scroll on macOS and move a page elsewhere.
	if runtime.GOOS != "darwin" {
		list.OnShortcut(0, ui.KeyPageDown, func() {
			if !isDisabled() {
				s.page(1)
			}
		})
		list.OnShortcut(0, ui.KeyPageUp, func() {
			if !isDisabled() {
				s.page(-1)
			}
		})
	}
	for i := range typeKeys {
		r := typeRunes[i]
		list.OnShortcut(0, typeKeys[i], func() {
			if !isDisabled() && s.c != nil {
				s.typeahead(r, s.c.Now())
			}
		})
	}
}

var treeArrowIcon = lucide.ChevronRight()

// drawTick strokes a check in r. While on it draws in up to progress of its
// length; while off it fades out, never drawing backwards.
func drawTick(p *ui.Painter, path *ui.Path, r ui.Rect, progress float32, on bool, ink mygostyle.Color) {
	if progress <= 0 {
		return
	}
	path.Reset().
		MoveTo(r.X+r.W*0.12, r.Y+r.H*0.54).
		LineTo(r.X+r.W*0.40, r.Y+r.H*0.80).
		LineTo(r.X+r.W*0.88, r.Y+r.H*0.22)
	strokeMark(p, path, progress, on, ink)
}

// drawDash strokes the mixed mark in r with the rules of drawTick.
func drawDash(p *ui.Painter, path *ui.Path, r ui.Rect, progress float32, on bool, ink mygostyle.Color) {
	if progress <= 0 {
		return
	}
	path.Reset().MoveTo(r.X+r.W*0.15, r.Y+r.H/2).LineTo(r.X+r.W*0.85, r.Y+r.H/2)
	strokeMark(p, path, progress, on, ink)
}

func strokeMark(p *ui.Painter, path *ui.Path, progress float32, on bool, ink mygostyle.Color) {
	switch {
	case !on:
		ink = ink.Alpha(progress)
	case progress < 1:
		path.Trim(0, progress)
	}
	p.StrokePath(path, 1.25, ink)
}
