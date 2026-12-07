// Package list provides virtualized, selectable rows with Coss-inspired
// appearance and optional labelled sections.
//
// The caller owns the items, the selection and the scroll state. Rows are
// built lazily by MyGo's List, so long collections stay cheap; keyboard
// navigation, typeahead and selection run on the native list state rather
// than on a second widget layer.
package list

import (
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectionMode specifies how a list chooses its rows.
type SelectionMode uint8

const (
	// SelectionNone renders actions only: rows never hold a choice.
	SelectionNone SelectionMode = iota
	// SelectionSingle keeps at most one chosen key.
	SelectionSingle
	// SelectionMultiple keeps any number of chosen keys.
	SelectionMultiple
)

// ListBoxVariant selects the row color treatment.
type ListBoxVariant uint8

const (
	ListBoxDefault ListBoxVariant = iota
	ListBoxDanger
)

// ListBoxItemOptions are the per-row presentation overrides. The zero value
// follows the list: the check indicator shows with any selection mode and the
// row uses the list's variant.
type ListBoxItemOptions struct {
	// Indicator overrides whether the selection check is reserved for the row.
	Indicator *bool
	// Variant overrides the list's color for this row.
	Variant ListBoxVariant
	// Height overrides the 28 DIP minimum row height.
	Height float32
}

// ListBoxItem is one row of a ListBox. Key is the stable identity used by the
// selection; it falls back to Label, and must be unique in the list.
//
// Start and End build leading and trailing content. They run for every built
// row and must not perform I/O.
type ListBoxItem struct {
	Key         string
	Label       string
	Description string
	Disabled    bool
	Start       func()
	End         func()
	Options     ListBoxItemOptions
}

func (it ListBoxItem) key() string {
	if it.Key != "" {
		return it.Key
	}
	return it.Label
}

// ListBoxSectionOptions configures a section header.
type ListBoxSectionOptions struct {
	// HideLabel omits the header while keeping the section boundary.
	HideLabel bool
	// End builds trailing header content, such as a count.
	End func()
}

// ListBoxSection is a labelled group of rows. Items keep their order.
type ListBoxSection struct {
	Key     string
	Label   string
	Items   []ListBoxItem
	Options ListBoxSectionOptions
}

// ListBoxOptions configures a ListBox. State is required and caller-owned.
//
// Items render before Sections. Height fixes the scroll viewport; without it
// the list sizes to its rows, and MaxHeight caps it.
type ListBoxOptions struct {
	// Label names the list for assistive technology.
	Label string
	// Items are ungrouped rows shown before Sections.
	Items []ListBoxItem
	// ItemsFunc supplies reactive items. When non-nil, it overrides Items.
	ItemsFunc func() []ListBoxItem
	// Sections are labelled groups shown in order.
	Sections []ListBoxSection
	// SectionsFunc supplies reactive sections. When non-nil, it overrides Sections.
	SectionsFunc func() []ListBoxSection
	// Selection selects the selection mode. The zero value allows no
	// choice, only OnAction.
	Selection SelectionMode
	// Variant colors the list's rows.
	Variant ListBoxVariant
	// Disabled dims the list and stops every activation.
	Disabled bool
	// DisabledFunc supplies a reactive disabled state.
	DisabledFunc func() bool
	// State is required and owned by the caller.
	State *ListBoxState
	// Height fixes the visible rows' viewport in DIPs.
	Height float32
	// MaxHeight caps a content-sized viewport in DIPs.
	MaxHeight float32
	// MaxHeightFunc supplies a reactive MaxHeight in DIPs.
	MaxHeightFunc func() float32
	// Padding is the content inset; zero uses the 4 DIP base, scaled
	// with the host's text scale.
	Padding float32
	// Empty is shown when the list has no rows.
	Empty string
	// Loading marks the rows as on their way. With no rows the list shows
	// LoadingRows placeholder rows; with rows it dims them, ignores input
	// and draws a progress line along the top edge.
	Loading bool
	// LoadingFunc supplies a reactive loading state.
	LoadingFunc func() bool
	// LoadingRows is the number of placeholder rows; 0 shows 5.
	LoadingRows int
	// NoFocusOnClick leaves the keyboard focus where it is, as a text
	// input's popup needs.
	NoFocusOnClick bool
	// KeyboardHighlight paints the highlighted row while a separate editor
	// drives navigation. Pointer movement updates the same highlight.
	KeyboardHighlight bool
	// KeyboardHighlightFunc supplies a reactive KeyboardHighlight state.
	KeyboardHighlightFunc func() bool
	// Editor is bound to the element that keeps the focus while it drives
	// the list, as a combo box's text input. The highlighted row becomes its
	// active descendant too, so assistive technology follows the arrows.
	Editor *ui.Element
	// IndicatorStart places selection checks before the label, as in select
	// and combobox menus. The default keeps checks at the end.
	IndicatorStart bool
	// OnAction reports a row activated by a click, Enter or Space.
	OnAction func(key string)
	// OnSelectionChange reports the chosen keys after a user change.
	OnSelectionChange func(keys []string)
}

// ListBoxState is the caller-owned selection, highlight and scroll state of one
// ListBox. Keep one per list and do not copy it.
type ListBoxState struct {
	c *ui.Context

	el        *ui.ListElement[listBoxRow, string]
	selKey    *ui.Signal[string]
	selSet    *ui.Set[string]
	highlight *ui.Signal[int]
	rowsSig   *ui.Signal[[]listBoxRow]

	items    []ListBoxItem
	sections []ListBoxSection
	rows     []listBoxRow
	rowEls   map[string]ui.Element
	editor   *ui.Element

	// typed is the prefix typed within typeWindow of typedAt.
	typed   string
	typedAt time.Time
	// anchor is the row a Shift range of a multiple selection starts from.
	anchor     string
	pending    string
	hasPending bool
	pointerX   float32
	pointerY   float32
	pointerKey string
	pointerIn  bool
}

func (s *ListBoxState) init() {
	if s.selKey == nil {
		s.selKey = ui.NewSignal("")
	}
	if s.selSet == nil {
		s.selSet = ui.NewSet[string]()
	}
	if s.highlight == nil {
		s.highlight = ui.NewSignal(0)
	}
	if s.rowsSig == nil {
		s.rowsSig = ui.NewSignalFunc([]listBoxRow(nil), slices.Equal)
	}
	if s.rowEls == nil {
		s.rowEls = make(map[string]ui.Element)
	}
}

// listBoxRow is a flattened row, kept between builds for keyboard handling and
// list item diffing. It holds only comparable values so unchanged rows persist.
type listBoxRow struct {
	key         string
	label       string
	description string
	header      bool
	disabled    bool
	variant     ListBoxVariant
	height      float32
	indicator   int8 // -1 default, 0 hidden, 1 shown
	hasStart    bool
	hasEnd      bool
	section     int // -1 for an ungrouped item
	item        int // -1 for a header
}

// SelectedKey returns the chosen key in SelectionSingle mode.
func (s *ListBoxState) SelectedKey() string {
	s.init()
	return s.selKey.Get()
}

// SetSelectedKey sets the chosen key in SelectionSingle mode.
func (s *ListBoxState) SetSelectedKey(key string) {
	s.init()
	s.selKey.Set(key)
}

// SelectedKeySignal returns the signal backing the single selection key.
func (s *ListBoxState) SelectedKeySignal() *ui.Signal[string] {
	s.init()
	return s.selKey
}

// Selected returns the chosen keys set in SelectionMultiple mode.
func (s *ListBoxState) Selected() *ui.Set[string] {
	s.init()
	return s.selSet
}

// Highlight returns the flattened row index under the keyboard or pointer.
func (s *ListBoxState) Highlight() int {
	s.init()
	return s.highlight.Get()
}

// Focus gives the list the keyboard focus and reports whether it was mounted.
func (s *ListBoxState) Focus() bool {
	if s.el == nil || !s.el.Valid() {
		return false
	}
	s.el.Focus()
	return true
}

// Focused reports whether the list holds the keyboard focus.
func (s *ListBoxState) Focused() bool {
	return s.el != nil && s.el.Focused()
}

// FocusWithin reports whether the list or a row inside it holds the focus.
func (s *ListBoxState) FocusWithin() bool {
	return s.el != nil && s.el.FocusWithin()
}

// ScrollTo scrolls row into view according to align.
func (s *ListBoxState) ScrollTo(row int, align mygostyle.Alignment) {
	if s.el != nil {
		s.el.ScrollTo(row, align)
	}
}

// Visible reports the first and last row indices currently visible.
func (s *ListBoxState) Visible() (first, last int) {
	if s.el == nil {
		return 0, 0
	}
	return s.el.Visible()
}

// IsSelected reports whether key is chosen in either mode.
func (s *ListBoxState) IsSelected(key string) bool {
	s.init()
	return s.selKey.Get() == key || s.selSet.Has(key)
}

// SetSelected chooses or unchooses key for mode.
func (s *ListBoxState) SetSelected(mode SelectionMode, key string, on bool) {
	s.init()
	if key == "" {
		return
	}
	switch mode {
	case SelectionSingle:
		if on {
			s.selKey.Set(key)
		} else if s.selKey.Peek() == key {
			s.selKey.Set("")
		}
	case SelectionMultiple:
		s.selSet.Set(key, on)
	}
}

// Toggle flips the choice of key for mode. Single mode always ends with key
// chosen; choosing the chosen row again keeps it.
func (s *ListBoxState) Toggle(mode SelectionMode, key string) {
	s.init()
	switch mode {
	case SelectionSingle:
		s.selKey.Set(key)
	case SelectionMultiple:
		s.anchor = key
		s.selSet.Toggle(key)
	}
}

// ClearSelection chooses nothing in either mode.
func (s *ListBoxState) ClearSelection() {
	s.init()
	s.selKey.Set("")
	s.selSet.Clear()
}

// SelectionCount reports how many keys mode holds.
func (s *ListBoxState) SelectionCount(mode SelectionMode) int {
	s.init()
	switch mode {
	case SelectionSingle:
		if s.selKey.Get() != "" {
			return 1
		}
	case SelectionMultiple:
		return s.selSet.Len()
	}
	return 0
}

// SelectedKeys returns the chosen keys for mode. Multiple keys come in no
// order; components displaying values order them by their items.
func (s *ListBoxState) SelectedKeys(mode SelectionMode) []string {
	s.init()
	switch mode {
	case SelectionSingle:
		if k := s.selKey.Get(); k != "" {
			return []string{k}
		}
	case SelectionMultiple:
		return s.selSet.Keys()
	}
	return nil
}

// SetHighlight moves the keyboard highlight to key, scrolling it into view.
// A key not built yet is applied on the next row sync.
func (s *ListBoxState) SetHighlight(key string) {
	s.init()
	for i := range s.rows {
		if s.rows[i].key == key && !s.rows[i].header && !s.rows[i].disabled {
			s.highlight.Set(i)
			s.ScrollTo(i, 0)
			return
		}
	}
	s.pending, s.hasPending = key, true
}

// SetHighlightIndex sets the flattened highlight index and resolves to the
// nearest selectable row.
func (s *ListBoxState) SetHighlightIndex(i int) {
	s.init()
	s.highlight.Set(i)
	s.resolveHighlight()
}

// HighlightKey returns the highlighted item's key, or "" when the highlight is
// on no item.
func (s *ListBoxState) HighlightKey() string {
	s.init()
	hi := s.highlight.Peek()
	if hi < 0 || hi >= len(s.rows) {
		return ""
	}
	r := s.rows[hi]
	if r.header || r.disabled {
		return ""
	}
	return r.key
}

// MoveHighlight moves the keyboard highlight by delta rows, skipping headers
// and disabled rows, and returns the new key.
func (s *ListBoxState) MoveHighlight(delta int) string {
	s.init()
	if len(s.rows) == 0 {
		return ""
	}
	step := 1
	if delta < 0 {
		step, delta = -1, -delta
	}
	i := s.highlight.Peek()
	if i < 0 || i >= len(s.rows) {
		i = 0
		if step < 0 {
			i = len(s.rows) - 1
		}
		if !s.selectable(i) {
			if j, ok := s.step(i, step); ok {
				i = j
			}
		}
		delta--
	}
	for ; delta > 0; delta-- {
		j, ok := s.step(i, step)
		if !ok {
			break
		}
		i = j
	}
	s.highlight.Set(i)
	s.ScrollTo(i, 0)
	return s.HighlightKey()
}

// HighlightEdge moves the highlight to the first or the last selectable row.
func (s *ListBoxState) HighlightEdge(last bool) string {
	s.init()
	n := len(s.rows)
	if n == 0 {
		return ""
	}
	step := 1
	if last {
		step = -1
	}
	start := 0
	if last {
		start = n - 1
	}
	for i := start; i >= 0 && i < n; i += step {
		if s.selectable(i) {
			s.highlight.Set(i)
			s.ScrollTo(i, 0)
			return s.rows[i].key
		}
	}
	return ""
}

func (s *ListBoxState) selectable(i int) bool {
	return i >= 0 && i < len(s.rows) && !s.rows[i].header && !s.rows[i].disabled
}

func (s *ListBoxState) step(from, by int) (int, bool) {
	for i := from + by; i >= 0 && i < len(s.rows); i += by {
		if s.selectable(i) {
			return i, true
		}
	}
	return from, false
}

// buildRows flattens items and sections into a new row slice and updates rowsSig.
func (s *ListBoxState) buildRows(o ListBoxOptions) {
	items := o.Items
	if o.ItemsFunc != nil {
		items = o.ItemsFunc()
	}
	sections := o.Sections
	if o.SectionsFunc != nil {
		sections = o.SectionsFunc()
	}
	s.items = items
	s.sections = sections

	rows := make([]listBoxRow, 0, len(items))
	for i := range items {
		it := &items[i]
		ind := int8(-1)
		if it.Options.Indicator != nil {
			if *it.Options.Indicator {
				ind = 1
			} else {
				ind = 0
			}
		}
		rows = append(rows, listBoxRow{
			key:         it.key(),
			label:       it.Label,
			description: it.Description,
			disabled:    it.Disabled,
			variant:     rowVariant(o.Variant, it),
			height:      it.Options.Height,
			indicator:   ind,
			hasStart:    it.Start != nil,
			hasEnd:      it.End != nil,
			section:     -1,
			item:        i,
		})
	}
	for si := range sections {
		sec := &sections[si]
		if sec.Label != "" && !sec.Options.HideLabel {
			key := sec.Key
			if key == "" {
				key = "section:" + sec.Label
			}
			rows = append(rows, listBoxRow{
				key:     key,
				label:   sec.Label,
				header:  true,
				hasEnd:  sec.Options.End != nil,
				section: si,
				item:    -1,
			})
		}
		for ii := range sec.Items {
			it := &sec.Items[ii]
			ind := int8(-1)
			if it.Options.Indicator != nil {
				if *it.Options.Indicator {
					ind = 1
				} else {
					ind = 0
				}
			}
			rows = append(rows, listBoxRow{
				key:         it.key(),
				label:       it.Label,
				description: it.Description,
				disabled:    it.Disabled,
				variant:     rowVariant(o.Variant, it),
				height:      it.Options.Height,
				indicator:   ind,
				hasStart:    it.Start != nil,
				hasEnd:      it.End != nil,
				section:     si,
				item:        ii,
			})
		}
	}
	s.rows = rows
	s.rowsSig.Set(rows)
	s.resolveHighlight()
}

func (s *ListBoxState) resolveHighlight() {
	hi := s.highlight.Peek()
	if s.hasPending {
		for i := range s.rows {
			if s.rows[i].key == s.pending && s.selectable(i) {
				hi = i
				s.ScrollTo(i, 0)
				break
			}
		}
		s.pending, s.hasPending = "", false
	}
	if len(s.rows) == 0 {
		s.highlight.Set(0)
		return
	}
	if hi < 0 {
		hi = 0
	}
	if hi >= len(s.rows) {
		hi = len(s.rows) - 1
	}
	if s.selectable(hi) {
		s.highlight.Set(hi)
		return
	}
	if i, ok := s.step(hi, 1); ok {
		s.highlight.Set(i)
		return
	}
	if i, ok := s.step(hi, -1); ok {
		s.highlight.Set(i)
		return
	}
	s.highlight.Set(hi)
}

func (s *ListBoxState) syncActiveDescendant() {
	if s.el == nil {
		return
	}
	var el ui.Element
	if k := s.HighlightKey(); k != "" {
		el = s.rowEls[k]
	}
	s.el.ActiveDescendant(el)
	if s.editor != nil && (*s.editor).Valid() {
		(*s.editor).ActiveDescendant(el)
	}
}

// rowVariant resolves a row's variant from the item and the list.
func rowVariant(list ListBoxVariant, it *ListBoxItem) ListBoxVariant {
	if it.Options.Variant != ListBoxDefault {
		return it.Options.Variant
	}
	return list
}

// typeKeys are the keys that type a row's first letters. A list that does
// not edit text gets keys, not text: MyGo types a row's letters from A to Z
// and the digits only (ui/input.go, typedRune).
var typeKeys = [...]ui.Key{
	ui.KeyA, ui.KeyB, ui.KeyC, ui.KeyD, ui.KeyE, ui.KeyF, ui.KeyG, ui.KeyH,
	ui.KeyI, ui.KeyJ, ui.KeyK, ui.KeyL, ui.KeyM, ui.KeyN, ui.KeyO, ui.KeyP,
	ui.KeyQ, ui.KeyR, ui.KeyS, ui.KeyT, ui.KeyU, ui.KeyV, ui.KeyW, ui.KeyX,
	ui.KeyY, ui.KeyZ, ui.Key0, ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5,
	ui.Key6, ui.Key7, ui.Key8, ui.Key9,
}

var typeRunes = [...]rune{
	'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm',
	'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
}

// typePrefix adds r to the prefix typed within typeWindow of the last
// letter, and returns the prefix to find with whether to start after the
// current row: one letter, or one repeated, steps on to the next row
// starting with it; a longer prefix may match the row it is on.
func typePrefix(typed *string, typedAt *time.Time, r rune, now time.Time) (prefix string, next bool) {
	if now.Sub(*typedAt) > typeWindow {
		*typed = ""
	}
	*typedAt = now
	*typed += string(unicode.ToLower(r))
	if first := []rune(*typed)[0]; strings.Count(*typed, string(first)) == len(*typed) {
		return string(first), true
	}
	return *typed, false
}

// typeahead moves the highlight to the row whose label starts with what was
// typed, as typePrefix finds it.
func (s *ListBoxState) typeahead(r rune, now time.Time) {
	n := len(s.rows)
	if n == 0 {
		return
	}
	prefix, next := typePrefix(&s.typed, &s.typedAt, r, now)
	from := max(s.highlight.Peek(), 0)
	if next && s.selectable(from) {
		from++
	}
	for d := range n {
		i := (from + d) % n
		if s.selectable(i) && strings.HasPrefix(strings.ToLower(s.rows[i].label), prefix) {
			s.highlight.Set(i)
			s.ScrollTo(i, 0)
			return
		}
	}
}

// extend moves the highlight by step and chooses the rows from the anchor
// to it, as Shift with an arrow does.
func (s *ListBoxState) extend(o ListBoxOptions, step int) {
	if s.anchorRow() < 0 {
		s.anchor = s.HighlightKey()
	}
	before := s.highlight.Peek()
	s.MoveHighlight(step)
	after := s.highlight.Peek()
	if after == before {
		return
	}
	from, to := s.anchorRow(), after
	if from > to {
		from, to = to, from
	}
	s.selSet.Clear()
	for i := from; i <= to; i++ {
		if s.selectable(i) {
			s.selSet.Add(s.rows[i].key)
		}
	}
	notify(o, s)
}

func (s *ListBoxState) anchorRow() int {
	for i := range s.rows {
		if s.selectable(i) && s.rows[i].key == s.anchor {
			return i
		}
	}
	return -1
}

// selectAll chooses every enabled row.
func (s *ListBoxState) selectAll(o ListBoxOptions) {
	for i := range s.rows {
		if s.selectable(i) {
			s.selSet.Add(s.rows[i].key)
		}
	}
	notify(o, s)
}

// page moves the highlight by the rows in view.
func (s *ListBoxState) page(dir int) {
	first, last := s.Visible()
	s.MoveHighlight(dir * max(last-first, 1))
}

// ListBox renders a list box. Rows are virtualized through the native
// List, and hover, highlight and selection indicators track live signals.
func ListBox(o ListBoxOptions) ui.Element {
	c := ui.Current()
	s := o.State
	if s == nil {
		panic("list: ListBox requires a caller-owned State")
	}
	s.init()
	s.c = c
	s.editor = o.Editor
	s.buildRows(o)

	padding := o.Padding
	if padding == 0 {
		padding = theme.Scale(theme.Space(1))
	}
	mode := o.Selection
	st := rowStyle{
		radius:   theme.RadiusScale().SM,
		padX:     theme.Scale(theme.Space(2)),
		padY:     theme.Scale(theme.Space(1)),
		gap:      theme.Scale(theme.Space(2)),
		endPad:   theme.Scale(theme.Space(7)),
		mark:     theme.Scale(theme.Space(4)),
		check:    theme.Scale(theme.Space(2.5)),
		blockGap: 0,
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
	keyboardHighlight := func() bool {
		if o.KeyboardHighlightFunc != nil {
			return o.KeyboardHighlightFunc()
		}
		return o.KeyboardHighlight
	}

	rootAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Gap(0),
		mygostyle.Position(mygostyle.Relative),
	}
	if o.Height > 0 {
		rootAttrs = append(rootAttrs, mygostyle.Height(o.Height))
	}
	if o.MaxHeightFunc != nil {
		rootAttrs = append(rootAttrs, mygostyle.MaxHeight(o.MaxHeightFunc))
	} else if o.MaxHeight > 0 {
		rootAttrs = append(rootAttrs, mygostyle.MaxHeight(o.MaxHeight))
	}
	root := ui.Column().Style(rootAttrs...).Disabled(isDisabled)

	var listEl *ui.ListElement[listBoxRow, string]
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
			} else if o.MaxHeightFunc != nil {
				if mh := o.MaxHeightFunc(); mh > 0 {
					attrs = append(attrs, mygostyle.MaxHeight(mh))
				}
			} else if o.MaxHeight > 0 {
				attrs = append(attrs, mygostyle.MaxHeight(o.MaxHeight))
			}
			return mygostyle.Of(attrs...)
		}),
	}

	root.Children(func() {
		listEl = ui.List(s.rowsSig, func(r listBoxRow) string { return r.key }, func(r listBoxRow, lr ui.ListRow) {
			buildRow(s, o, r, lr, st, isDisabled, keyboardHighlight, listEl)
		}).RowLabel(func(r listBoxRow) string { return r.label }).Style(listAttrs...)
		ui.Show(func() bool { return len(s.rowsSig.Get()) == 0 && isLoading() }, func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(padding)).Children(func() {
				buildSkeletonRows(o.LoadingRows, theme.Scale(28), st.padX, func(int) float32 { return 0 })
			})
		})
		ui.Show(func() bool { return len(s.rowsSig.Get()) == 0 && !isLoading() && o.Empty != "" }, func() {
			style.Text(ui.Text(o.Empty), theme.SM()).
				Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
					mygostyle.Padding(padding+theme.Scale(theme.Space(2))),
				)
		})
	})

	s.el = listEl
	listEl.Focusable().
		FocusRing(false).
		Role(ui.RoleListBox).
		Label(o.Label).
		Multiselectable(mode == SelectionMultiple).
		Busy(isLoading)
	if o.NoFocusOnClick {
		listEl.KeepFocus()
	}

	shown := refreshing(root, listEl.Element, func() bool {
		return len(s.rowsSig.Get()) > 0 && isLoading()
	})
	listEl.Style(ui.LiveOpacity(func() float32 {
		if len(s.rowsSig.Get()) == 0 {
			return 1
		}
		return busy.Dimmed(shown.Get())
	}))

	if o.ItemsFunc != nil || o.SectionsFunc != nil {
		ui.Effect(func() {
			s.buildRows(o)
		})
	}
	ui.Effect(func() {
		_ = s.highlight.Get()
		_ = s.rowsSig.Get()
		s.syncActiveDescendant()
	})

	bindKeys(s, listEl.Element, o, mode, isDisabled)
	return root
}

// rowStyle holds metrics shared by rows.
type rowStyle struct {
	radius              float32
	padX, padY, gap     float32
	endPad, mark, check float32
	blockGap            float32
}

// buildRow builds one virtualized row inside lr.
func buildRow(s *ListBoxState, o ListBoxOptions, r listBoxRow, lr ui.ListRow, st rowStyle, isDisabled, keyboardHighlight func() bool, listEl *ui.ListElement[listBoxRow, string]) {
	c := ui.Current()
	if r.header {
		var sec *ListBoxSection
		if r.section >= 0 && r.section < len(s.sections) {
			sec = &s.sections[r.section]
		}
		header := ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.NoShrink(true),
			mygostyle.Gap(theme.Scale(theme.Space(2))),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Padding(theme.Scale(theme.Space(1.5)), theme.Scale(theme.Space(2)), theme.Scale(theme.Space(1)), theme.Scale(theme.Space(2))),
		)
		header.Children(func() {
			style.Text(ui.Text(r.label), theme.XS()).
				Style(
					mygostyle.FontWeight(theme.WeightMedium),
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
					mygostyle.Grow(1),
				).
				Role(ui.RoleHeading).Level(3)
			if sec != nil && sec.Options.End != nil {
				sec.Options.End()
			}
		})
		return
	}
	var it *ListBoxItem
	if r.section < 0 && r.item >= 0 && r.item < len(s.items) {
		it = &s.items[r.item]
	} else if r.section >= 0 && r.section < len(s.sections) && r.item >= 0 && r.item < len(s.sections[r.section].Items) {
		it = &s.sections[r.section].Items[r.item]
	}
	fgColor := func() mygostyle.Color {
		pal := theme.ColorsFor(c)
		if r.variant == ListBoxDanger {
			return pal.Danger
		}
		return pal.Foreground
	}
	height := r.height
	if height == 0 {
		height = 28
	}
	showIndicator := r.indicator > 0 || (r.indicator < 0 && o.Selection != SelectionNone)
	rowAttrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.NoShrink(true),
		mygostyle.Gap(st.gap),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Padding(st.padY, st.padX),
		mygostyle.MinHeight(theme.Scale(height)),
		mygostyle.Radius(st.radius),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.TextColor(fgColor),
		mygostyle.Background(mygostyle.Transparent),
	}
	if showIndicator {
		if o.IndicatorStart {
			rowAttrs = append(rowAttrs, mygostyle.PaddingStart(st.padX+st.mark+st.gap))
		} else {
			rowAttrs = append(rowAttrs, mygostyle.PaddingEnd(st.endPad))
		}
	}
	if !r.disabled {
		rowAttrs = append(rowAttrs, mygostyle.Cursor(mygostyle.CursorPointer))
	}

	rowEl := lr.Element()
	rowEl.Role(ui.RoleOption).
		AccessSelected(func() bool { return s.IsSelected(r.key) }).
		Disabled(func() bool { return r.disabled && !isDisabled() })

	row := ui.Row().Style(rowAttrs...)

	s.rowEls[r.key] = rowEl
	if s.HighlightKey() == r.key {
		s.syncActiveDescendant()
	}
	ui.OnCleanup(func() {
		if s.rowEls[r.key] == rowEl {
			delete(s.rowEls, r.key)
		}
	})

	hovered := ui.NewSignal(false)
	if !r.disabled {
		row.OnHover(func(in bool) {
			hovered.Set(in)
			if !in && keyboardHighlight() && s.pointerKey == r.key {
				s.pointerIn = false
			}
		})
	}
	if (o.KeyboardHighlight || o.KeyboardHighlightFunc != nil) && !r.disabled {
		row.OnPointerMove(func(x, y float32) {
			if isDisabled() || !keyboardHighlight() {
				return
			}
			winPos := row.LayoutBounds()
			wx, wy := winPos.X+x, winPos.Y+y
			if !s.pointerIn || wx != s.pointerX || wy != s.pointerY || r.key != s.pointerKey {
				s.highlight.Set(lr.Index())
				s.pointerX, s.pointerY, s.pointerKey = wx, wy, r.key
				s.pointerIn = true
			}
		})
	}

	isHighlighted := func() bool {
		hi := s.highlight.Get()
		rows := s.rowsSig.Get()
		return hi >= 0 && hi < len(rows) && rows[hi].key == r.key
	}
	peekHighlighted := func() bool {
		hi := s.highlight.Peek()
		rows := s.rowsSig.Peek()
		return hi >= 0 && hi < len(rows) && rows[hi].key == r.key
	}
	ui.Effect(func() {
		_ = hovered.Get()
		_ = isHighlighted()
		_ = listEl.FocusVisible()
		_ = isDisabled()
		_ = keyboardHighlight()
		row.Repaint()
	})

	row.Draw(func(p *ui.Painter, box ui.Rect) {
		if r.disabled || isDisabled() {
			return
		}
		highlighted := peekHighlighted()
		focused := listEl.FocusVisible()
		kh := keyboardHighlight()
		if hovered.Peek() && !kh || highlighted && (focused || kh) {
			p.Fill(box, theme.ColorsFor(c).Accent, st.radius)
		}
		if focused && highlighted {
			p.FocusRing(box, st.radius)
		}
	})

	row.Children(func() {
		if it != nil && it.Start != nil {
			it.Start()
		}
		column := ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(0), mygostyle.Justify(mygostyle.Center))
		column.Children(func() {
			style.Text(ui.Text(r.label), theme.SM()).
				Style(mygostyle.TextColor(fgColor), mygostyle.SingleLine(true))
			if r.description != "" {
				style.Text(ui.Text(r.description), theme.XS()).
					Style(
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
						mygostyle.SingleLine(true),
					)
			}
		})
		if it != nil && it.End != nil {
			it.End()
		}
		if showIndicator {
			indicatorMark(st, fgColor, func() bool { return s.IsSelected(r.key) }, o.IndicatorStart)
		}
	})

	if !r.disabled {
		row.OnClick(func() {
			if isDisabled() {
				return
			}
			if !o.NoFocusOnClick && !s.Focused() {
				s.Focus()
			}
			activate(s, o, r.key, o.Selection)
		})
	}
}

// indicatorMark places a check in the reserved leading or trailing slot.
func indicatorMark(st rowStyle, fg func() mygostyle.Color, selected func() bool, start bool) {
	markAttrs := []mygostyle.Attr{
		mygostyle.Position(mygostyle.Absolute),
		mygostyle.Top(0),
		mygostyle.Bottom(0),
		mygostyle.Width(st.mark),
		mygostyle.Height(st.mark),
		mygostyle.Margin(mygostyle.AutoMargin, 0, mygostyle.AutoMargin, 0),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
	}
	if start {
		markAttrs = append(markAttrs, mygostyle.InsetStart(st.padX))
	} else {
		markAttrs = append(markAttrs, mygostyle.InsetEnd(st.padX))
	}
	mark := ui.Box().Style(markAttrs...).Role(ui.RoleNone)
	m := theme.Motion()
	anim := ui.Animation{Duration: m.State, Ease: m.Ease, NonMotion: theme.ReduceMotion()}
	mark.Children(func() {
		ui.Show(selected, func() {
			enterAttrs := []mygostyle.Attr{mygostyle.Opacity(0)}
			if !theme.ReduceMotion() {
				enterAttrs = append(enterAttrs, mygostyle.Scale(0.6))
			}
			ui.Icon(checkIcon).Style(
				mygostyle.Width(st.check),
				mygostyle.Height(st.check),
				mygostyle.TextColor(fg),
				mygostyle.Enter(enterAttrs...),
				mygostyle.Exit(mygostyle.Opacity(0)),
				ui.Animate(&ui.Transition{Animation: anim, Opacity: true, Pose: true}),
			)
		})
	})
}

// notify reports the keys chosen for mode.
func notify(o ListBoxOptions, s *ListBoxState) {
	if o.OnSelectionChange != nil {
		o.OnSelectionChange(s.SelectedKeys(o.Selection))
	}
}

// activate chooses a row for the list's mode and reports the action.
func activate(s *ListBoxState, o ListBoxOptions, key string, mode SelectionMode) {
	switch mode {
	case SelectionSingle:
		changed := s.selKey.Peek() != key
		s.selKey.Set(key)
		if changed {
			notify(o, s)
		}
	case SelectionMultiple:
		s.Toggle(mode, key)
		notify(o, s)
	}
	if o.OnAction != nil {
		o.OnAction(key)
	}
}

// bindKeys registers the list's keyboard behavior on its focusable element.
func bindKeys(s *ListBoxState, list ui.Element, o ListBoxOptions, mode SelectionMode, isDisabled func() bool) {
	list.OnShortcut(0, ui.KeyDown, func() {
		if !isDisabled() {
			s.MoveHighlight(1)
		}
	})
	list.OnShortcut(0, ui.KeyUp, func() {
		if !isDisabled() {
			s.MoveHighlight(-1)
		}
	})
	list.OnShortcut(0, ui.KeyHome, func() {
		if !isDisabled() {
			s.HighlightEdge(false)
		}
	})
	list.OnShortcut(0, ui.KeyEnd, func() {
		if !isDisabled() {
			s.HighlightEdge(true)
		}
	})
	list.OnShortcut(0, ui.KeySpace, func() {
		if isDisabled() {
			return
		}
		if mode == SelectionNone {
			if key := s.HighlightKey(); key != "" && o.OnAction != nil {
				o.OnAction(key)
			}
			return
		}
		if key := s.HighlightKey(); key != "" {
			activate(s, o, key, mode)
		}
	})
	list.OnShortcut(0, ui.KeyEnter, func() {
		if isDisabled() {
			return
		}
		key := s.HighlightKey()
		if key == "" {
			return
		}
		if mode != SelectionNone {
			switch mode {
			case SelectionSingle:
				if s.selKey.Peek() != key {
					s.selKey.Set(key)
					notify(o, s)
				}
			case SelectionMultiple:
				s.Toggle(mode, key)
				notify(o, s)
			}
		}
		if o.OnAction != nil {
			o.OnAction(key)
		}
	})
	if mode == SelectionMultiple {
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
	// On macOS the page keys scroll, as in the toolkit's lists (MyGo
	// ui/list.go, navigate); elsewhere they move the highlight a page.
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

// checkIcon is the shared, immutable selection mark.
var checkIcon = lucide.Check()
