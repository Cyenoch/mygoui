package form

import (
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectOptions configures a select. SelectionSingle is the default;
// SelectionMultiple keeps the popup open while keys are toggled.
//
// State is required and caller-owned. OnChange reports the chosen keys in item
// order after a user change.
type SelectOptions struct {
	Label        string
	Description  string
	Error        string
	Placeholder  string
	Required     bool
	Disabled     bool
	Invalid      bool
	FullWidth    bool
	Clearable    bool
	Loading      bool
	LoadingFunc  func() bool
	Selection    list.SelectionMode
	Variant      ControlVariant
	Items        []list.ListBoxItem
	ItemsFunc    func() []list.ListBoxItem
	Sections     []list.ListBoxSection
	SectionsFunc func() []list.ListBoxSection
	State        *SelectState
	MaxHeight    float32
	Placement    mygoui.Placement
	OnChange     func(keys []string)
	// Flyout opens the list as a native flyout of the host's window.
	Flyout *mygoui.FlyoutHost
}

// SelectState is the caller-owned open flag, focus element and list selection
// of one Select.
type SelectState struct {
	// List keeps the popup list's place, highlight and selection.
	List list.ListBoxState
	// Trigger focuses the trigger, as it returns after a choice or a clear.
	Trigger ui.Element

	open      *ui.Signal[bool]
	focusList bool
}

func (s *SelectState) init() {
	if s.open == nil {
		s.open = ui.NewSignal(false)
	}
}

// Open reports whether the popup shows.
func (s *SelectState) Open() bool {
	s.init()
	return s.open.Get()
}

// SetOpen opens or closes the popup.
func (s *SelectState) SetOpen(open bool) {
	s.init()
	s.open.Set(open)
}

// OpenSignal returns the signal controlling whether the popup shows.
func (s *SelectState) OpenSignal() *ui.Signal[bool] {
	s.init()
	return s.open
}

// SelectedKeys returns the chosen keys, single choice first.
func (s *SelectState) SelectedKeys() []string {
	keys := s.List.SelectedKeys(list.SelectionMultiple)
	if k := s.List.SelectedKey(); k != "" {
		return append([]string{k}, keys...)
	}
	return keys
}

// Clear removes every choice.
func (s *SelectState) Clear() { s.List.ClearSelection() }

func selectItemsOf(o SelectOptions) ([]list.ListBoxItem, []list.ListBoxSection) {
	items := o.Items
	if o.ItemsFunc != nil {
		items = o.ItemsFunc()
	}
	sections := o.Sections
	if o.SectionsFunc != nil {
		sections = o.SectionsFunc()
	}
	return items, sections
}

func selectLoadingOf(o SelectOptions) func() bool {
	if o.LoadingFunc != nil {
		return o.LoadingFunc
	}
	return func() bool { return o.Loading }
}

// selectMode resolves an unset mode to single choice.
func selectMode(m list.SelectionMode) list.SelectionMode {
	if m == list.SelectionNone {
		return list.SelectionSingle
	}
	return m
}

// eachSelectItem visits items in display order, stopping when fn returns false.
func eachSelectItem(items []list.ListBoxItem, sections []list.ListBoxSection, fn func(*list.ListBoxItem) bool) {
	for i := range items {
		if !fn(&items[i]) {
			return
		}
	}
	for si := range sections {
		for ii := range sections[si].Items {
			if !fn(&sections[si].Items[ii]) {
				return
			}
		}
	}
}

func selectNotify(o SelectOptions, s *SelectState) {
	items, sections := selectItemsOf(o)
	listNotify(items, sections, &s.List, o.OnChange)
}

// sectionItemCount counts rows for the filtered list's scratch storage.
func sectionItemCount(sections []list.ListBoxSection) int {
	count := 0
	for i := range sections {
		count += len(sections[i].Items)
	}
	return count
}

// pendingFilter tracks navigation when native input and keys arrive before
// the popup has rebuilt for the new query.
type pendingFilter struct {
	keys   []string
	index  int
	active bool
}

func (p *pendingFilter) reset(query string, filter func(string, *list.ListBoxItem) bool,
	items []list.ListBoxItem, sections []list.ListBoxSection) {
	p.keys = p.keys[:0]
	p.index, p.active = 0, true
	match := filterMatch(query, filter)
	eachSelectItem(items, sections, func(item *list.ListBoxItem) bool {
		if !item.Disabled && match(item) {
			p.keys = append(p.keys, itemKey(item))
		}
		return true
	})
}

func (p *pendingFilter) key() string {
	if len(p.keys) == 0 {
		return ""
	}
	return p.keys[p.index]
}

func (p *pendingFilter) move(delta int) {
	if len(p.keys) > 0 {
		p.index = max(0, min(p.index+delta, len(p.keys)-1))
	}
}

func (p *pendingFilter) apply(s *list.ListBoxState, items []list.ListBoxItem, sections []list.ListBoxSection) {
	if !p.active {
		return
	}
	p.active = false
	key := p.key()
	index := 0
	for i := range items {
		if itemKey(&items[i]) == key {
			s.SetHighlightIndex(index)
			s.ScrollTo(index, mygostyle.Start)
			return
		}
		index++
	}
	for i := range sections {
		section := &sections[i]
		if section.Label != "" && !section.Options.HideLabel {
			index++
		}
		for j := range section.Items {
			if itemKey(&section.Items[j]) == key {
				s.SetHighlightIndex(index)
				s.ScrollTo(index, mygostyle.Start)
				return
			}
			index++
		}
	}
	s.SetHighlightIndex(0)
}

// filterMatch resolves the option predicate for a query, lowering it once
// rather than once per item.
func filterMatch(query string, filter func(string, *list.ListBoxItem) bool) func(*list.ListBoxItem) bool {
	lower := strings.ToLower(query)
	return func(it *list.ListBoxItem) bool {
		if query == "" {
			return true
		}
		if filter != nil {
			return filter(query, it)
		}
		return containsFold(it.Label, lower)
	}
}

// containsFold reports whether s contains lower, which is already lowercase,
// folding ASCII without allocating per candidate.
func containsFold(s, lower string) bool {
	if lower == "" {
		return true
	}
	if !isASCII(s) {
		return strings.Contains(strings.ToLower(s), lower)
	}
	n := len(lower)
	for i := 0; i+n <= len(s); i++ {
		if equalFoldASCII(s[i:i+n], lower) {
			return true
		}
	}
	return false
}

// hasPrefixFold reports whether s starts with lower, which is already
// lowercase.
func hasPrefixFold(s, lower string) bool {
	if lower == "" {
		return true
	}
	if len(s) < len(lower) {
		return false
	}
	if !isASCII(s) {
		return strings.HasPrefix(strings.ToLower(s), lower)
	}
	return equalFoldASCII(s[:len(lower)], lower)
}

// equalFoldASCII compares a against an already lowercase b byte by byte.
func equalFoldASCII(a, b string) bool {
	for i := range len(a) {
		c := a[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != b[i] {
			return false
		}
	}
	return true
}

// isASCII reports whether s holds only ASCII bytes.
func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// itemKey is a list item's selection identity.
func itemKey(it *list.ListBoxItem) string {
	if it.Key != "" {
		return it.Key
	}
	return it.Label
}

// Select renders a field-styled trigger opening a virtualized
// list box. The trigger keeps the tab stop; the list receives the keyboard when
// the popup opens, so its own navigation, typeahead and selection apply.
func Select(o SelectOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	s := o.State
	if s == nil {
		panic("form: Select requires a caller-owned State")
	}
	s.init()
	mode := selectMode(o.Selection)
	invalid := o.Invalid
	errText := formstyle.ErrorText(invalid, o.Error)
	isLoading := selectLoadingOf(o)

	rootAttrs := []mygostyle.Attr{mygostyle.MinWidth(0), mygostyle.Gap(theme.Space(1))}
	if o.FullWidth {
		rootAttrs = append(rootAttrs, mygostyle.Width(mygostyle.Fill))
	}
	root := ui.Column().Style(rootAttrs...)
	root.Children(func() {
		if o.Label != "" {
			fieldLabel(o.Label, o.Required, invalid, o.Disabled, &s.Trigger)
		}

		type chosenState struct {
			value   string
			hasKeys bool
		}
		chosen := ui.NewMemo(func() chosenState {
			items, sections := selectItemsOf(o)
			keys, labels := listChosen(items, sections, &s.List)
			return chosenState{value: strings.Join(labels, ", "), hasKeys: len(keys) > 0}
		})
		keysFn := func() []string {
			items, sections := selectItemsOf(o)
			keys, _ := listChosen(items, sections, &s.List)
			return keys
		}

		trigAttrs := []mygostyle.Attr{
			mygostyle.MinHeight(theme.Scale(32)),
			mygostyle.Padding(0, theme.Space(3), 0, theme.Space(3)),
			mygostyle.Gap(theme.Space(2)),
			mygostyle.Align(mygostyle.Center),
			mygostyle.NoShrink(true),
		}
		if o.FullWidth {
			trigAttrs = append(trigAttrs, mygostyle.Width(mygostyle.Fill))
		}
		name := o.Label
		if name == "" {
			name = o.Placeholder
		}
		trigger := ui.ButtonBase().Style(trigAttrs...).FocusRing(false).
			Role(ui.RolePopUpButton).Expanded(s.open).Value(func() string { return chosen.Get().value }).
			Label(name).Description(o.Description).Error(errText)
		if o.LoadingFunc != nil {
			trigger.Busy(isLoading)
		} else {
			trigger.Busy(o.Loading)
		}
		shown := busy.Swap(isLoading)
		trigger = triggerSurface(trigger, o.Variant, invalid, o.Disabled).Ref(&s.Trigger)
		triggerSize := trigger.Size()

		trigger.OnClick(func() {
			if o.Disabled {
				return
			}
			next := !s.open.Peek()
			s.open.Set(next)
			if next {
				s.focusList = true
				if key := selectPreferred(o, keysFn()); key != "" {
					s.List.SetHighlight(key)
				}
			}
		})
		trigger.OnShortcut(0, ui.KeyDown, func() { selectOpen(o, s, keysFn(), true) })
		trigger.OnShortcut(0, ui.KeyUp, func() { selectOpen(o, s, keysFn(), false) })
		trigger.OnShortcut(0, ui.KeyEnter, func() { selectOpen(o, s, keysFn(), true) })
		trigger.OnShortcut(0, ui.KeySpace, func() { selectOpen(o, s, keysFn(), true) })
		if o.Clearable {
			trigger.OnShortcut(0, ui.KeyBackspace, func() { selectClear(o, s) })
			trigger.OnShortcut(0, ui.KeyDelete, func() { selectClear(o, s) })
		}
		if mode == list.SelectionSingle && !o.Disabled {
			typeahead := &typeaheadHandlers{options: o}
			trigger.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || ev.Key < ui.KeyA || ev.Key > ui.KeyZ {
					return false
				}
				r := rune('a' + (ev.Key - ui.KeyA))
				typeahead.choose(c.Now(), r)
				return true
			})
		}

		trigger.Children(func() {
			text := func() string {
				v := chosen.Get().value
				if v == "" {
					return o.Placeholder
				}
				return v
			}
			ink := func() mygostyle.Color {
				t := theme.ColorsFor(c)
				if chosen.Get().value == "" {
					return t.FieldPlaceholder
				}
				return t.FieldForeground
			}
			style.Text(ui.Text(text), theme.SM()).Style(
				mygostyle.TextColor(ink),
				mygostyle.SingleLine(true),
				mygostyle.Grow(1),
				mygostyle.Shrink(1),
			)
			if o.Clearable {
				ui.Show(func() bool {
					return chosen.Get().hasKeys && !o.Disabled
				}, func() {
					selectClearButton(func() { selectClear(o, s) })
				}, func() {
					ui.Box().Style(mygostyle.Width(theme.Scale(20)), mygostyle.Height(theme.Scale(20)), mygostyle.NoShrink(true))
				})
			}
			selectIndicator(shown)
		})
		selectPopup(o, s, trigger, triggerSize, mode)
		if o.Description != "" && !invalid {
			Description(o.Description)
		}
		if errText != "" {
			FieldError(errText)
		}
	})
	return root
}

// selectPreferred returns the key the popup should highlight when it opens.
func selectPreferred(o SelectOptions, keys []string) string {
	if len(keys) > 0 {
		return keys[0]
	}
	items, sections := selectItemsOf(o)
	key := ""
	eachSelectItem(items, sections, func(it *list.ListBoxItem) bool {
		if it.Disabled {
			return true
		}
		key = itemKey(it)
		return false
	})
	return key
}

// selectOpen opens the popup from the trigger.
func selectOpen(o SelectOptions, s *SelectState, keys []string, first bool) {
	if o.Disabled || s.open.Peek() {
		return
	}
	s.open.Set(true)
	s.focusList = true
	key := selectPreferred(o, keys)
	if !first {
		key = selectLast(o)
	}
	if key != "" {
		s.List.SetHighlight(key)
	}
}

// selectLast returns the last selectable item's key.
func selectLast(o SelectOptions) string {
	items, sections := selectItemsOf(o)
	key := ""
	eachSelectItem(items, sections, func(it *list.ListBoxItem) bool {
		if !it.Disabled {
			key = itemKey(it)
		}
		return true
	})
	return key
}

// selectClear clears the choice and reports it.
func selectClear(o SelectOptions, s *SelectState) {
	if o.Disabled || s.List.SelectionCount(selectMode(o.Selection)) == 0 {
		return
	}
	s.List.ClearSelection()
	if s.Trigger.Valid() {
		s.Trigger.Focus()
	}
	selectNotify(o, s)
}

// selectTypePause ends a typed prefix, as the toolkit's list typeahead does.
const selectTypePause = time.Second

// typeaheadHandlers are one Select's letter shortcuts. typed is the prefix
// being typed and at when its last letter came.
type typeaheadHandlers struct {
	options SelectOptions
	at      time.Time
	typed   string
}

// choose extends the typed prefix with r and selects the item it names. A
// letter typed again cycles through the items starting with it; a longer
// prefix keeps the current item while it still matches.
func (t *typeaheadHandlers) choose(now time.Time, r rune) {
	o, s := t.options, t.options.State
	if o.Disabled {
		return
	}
	if now.Sub(t.at) > selectTypePause {
		t.typed = ""
	}
	t.at = now
	letter := strings.ToLower(string(r))
	t.typed += letter
	prefix, skip := t.typed, 0
	if strings.Count(t.typed, letter) == len(t.typed) {
		prefix, skip = letter, 1
	}
	items, sections := selectItemsOf(o)
	var keys []string
	current := -1
	curSel := s.List.SelectedKey()
	eachSelectItem(items, sections, func(it *list.ListBoxItem) bool {
		if !it.Disabled && hasPrefixFold(it.Label, prefix) {
			if itemKey(it) == curSel {
				current = len(keys)
			}
			keys = append(keys, itemKey(it))
		}
		return true
	})
	if len(keys) == 0 {
		return
	}
	found := keys[0]
	if current >= 0 {
		found = keys[(current+skip)%len(keys)]
	}
	if curSel == found {
		return
	}
	s.List.SetSelectedKey(found)
	selectNotify(o, s)
}

// selectPopup builds the anchored popup while it is open.
func selectPopup(o SelectOptions, s *SelectState, trigger ui.Element, triggerSize ui.Reader[ui.Size], mode list.SelectionMode) {
	maxHeight := o.MaxHeight
	if maxHeight == 0 {
		maxHeight = 320
	}
	isLoading := selectLoadingOf(o)
	popupList := func(refocus func()) {
		loadingList(list.ListBoxOptions{
			Label:          o.Label,
			ItemsFunc:      func() []list.ListBoxItem { items, _ := selectItemsOf(o); return items },
			SectionsFunc:   func() []list.ListBoxSection { _, sections := selectItemsOf(o); return sections },
			Selection:      mode,
			State:          &s.List,
			Padding:        theme.Space(1),
			MaxHeight:      maxHeight,
			Empty:          locale.M().NoResults,
			LoadingFunc:    isLoading,
			IndicatorStart: true,
			OnSelectionChange: func(keys []string) {
				selectNotify(o, s)
				if mode == list.SelectionSingle {
					s.open.Set(false)
					refocus()
				}
			},
			OnAction: func(key string) {
				if mode == list.SelectionSingle {
					s.open.Set(false)
					refocus()
				}
			},
		}, isLoading, func() int {
			items, sections := selectItemsOf(o)
			return len(items) + sectionItemCount(sections)
		})
		if s.focusList {
			s.focusList = false
			s.List.Focus()
		}
	}
	// The trigger keeps the parent window's focus while a flyout shows.
	if anchored.Flyout(o.Flyout, trigger, s.open, anchored.FlyoutSpec{
		Placement: o.Placement, Fallback: mygoui.SideBottom, Label: o.Label,
		MinWidth: triggerSize.Peek().Width,
		Body: func() {
			// The flyout has the keyboard and holds only the list.
			s.focusList = s.focusList || !s.List.FocusWithin()
			popupList(func() {})
		},
	}) {
		return
	}
	radius := theme.RadiusScale().LG
	ui.PopoverBase(trigger, s.open, func(panel ui.Element) {
		panel = panel.Style(
			mygostyle.MinWidth(func() mygostyle.Length {
				if w := triggerSize.Get().Width; w > 0 {
					return mygostyle.Px(w)
				}
				return mygostyle.Px(theme.Scale(inputDefaultWidth))
			}),
			mygostyle.Padding(0),
			mygostyle.Overflow(mygostyle.Clip),
		)
		anchored.Surface(panel, radius)
		popupList(func() {
			if s.Trigger.Valid() {
				s.Trigger.Focus()
			}
		})
	}, anchored.Placement(o.Placement, mygoui.SideBottom))
}

func selectClearButton(clear func()) {
	c := ui.Current()
	radius := theme.RadiusScale().XL
	btn := ui.ButtonBase().Style(
		mygostyle.Width(theme.Scale(20)),
		mygostyle.Height(theme.Scale(20)),
		mygostyle.NoShrink(true),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.Padding(0),
		mygostyle.Radius(radius),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Cursor(mygostyle.CursorPointer),
		style.DynamicBackgroundAttr(func() (normal, hover, pressed mygostyle.Color) {
			acc := theme.ColorsFor(c).Accent
			return mygostyle.Transparent, acc, acc
		}),
	).FocusRing(true).Label(locale.M().Clear)
	btn.OnClick(clear)
	btn.Children(func() {
		sz14 := theme.Scale(14)
		ui.Icon(selectClearIcon).Style(
			mygostyle.Width(sz14),
			mygostyle.Height(sz14),
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
		)
	})
}

// selectIndicator is the trigger's static up-down chevron, as in coss. While
// the field loads, the chevron crossfades to a spinner in the same box;
// shown is busy.Swap of the field.
func selectIndicator(shown *ui.Animated) ui.Element {
	c := ui.Current()
	return swapGlyph(16, shown, func() {
		sz16 := theme.Scale(16)
		ui.Icon(selectChevron).Style(
			mygostyle.Width(sz16),
			mygostyle.Height(sz16),
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).FieldPlaceholder }),
			ui.LiveOpacity(func() float32 { return 1 - shown.Get() }),
		)
	})
}

// swapGlyph is a size DIP box holding glyph, crossfaded to a spinner by
// shown. The spinner exists only while shown is above zero.
func swapGlyph(size float32, shown *ui.Animated, glyph func()) ui.Element {
	c := ui.Current()
	px := theme.Scale(size)
	box := ui.Box().Style(mygostyle.Width(px), mygostyle.Height(px), mygostyle.NoShrink(true))
	return box.Children(func() {
		glyph()
		ui.Show(func() bool { return shown.Get() > 0 }, func() {
			busy.Spinner(size, theme.ColorsFor(c).MutedForeground).Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Top(0),
				mygostyle.Left(0),
				ui.LiveOpacity(shown),
			)
		})
	})
}

// loadingList builds a popup ListBox. A loading list without rows shows one
// muted Loading row in place of the empty message; with rows it keeps them.
func loadingList(o list.ListBoxOptions, loading func() bool, rows func() int) ui.Element {
	c := ui.Current()
	pending := func() bool { return loading() && rows() == 0 }
	empty := o.Empty
	o.Empty = ""
	box := list.ListBox(o)
	box.Children(func() {
		ui.Show(pending, func() { loadingRow() })
		if empty != "" {
			ui.Show(func() bool { return !loading() && rows() == 0 }, func() {
				style.Text(ui.Text(empty), theme.SM()).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
					mygostyle.Padding(theme.Space(4)),
					mygostyle.TextAlign(mygostyle.Center),
				)
			})
		}
	})
	return box
}

// loadingRow is the popup's muted Loading row.
func loadingRow() {
	c := ui.Current()
	ui.Row().Style(
		mygostyle.Gap(theme.Space(2)),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Padding(theme.Space(2), theme.Space(2), theme.Space(2), theme.Space(2)),
	).Children(func() {
		busy.Spinner(busySize, theme.ColorsFor(c).MutedForeground)
		style.Text(ui.Text(locale.M().Loading), theme.SM()).Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
		)
	})
}

var (
	selectChevron   = lucide.ChevronsUpDown()
	selectClearIcon = lucide.X()
)
