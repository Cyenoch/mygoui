package form

import (
	"slices"
	"strings"
	"unicode/utf8"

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

// ComboBoxOptions configures a combo box: a text input filtering a
// virtualized list of options.
//
// SelectionMultiple shows chosen keys as removable chips before the input.
// AllowsCustomValue keeps text that matches no item as State.Custom. State is
// required and caller-owned.
type ComboBoxOptions struct {
	Label       string
	Description string
	Error       string
	Placeholder string
	Required    bool
	Disabled    bool
	Invalid     bool
	FullWidth   bool
	Clearable   bool
	// Loading crossfades the chevron to a spinner. The popup shows a Loading
	// row when it has no options and keeps its rows otherwise. The input
	// stays editable.
	Loading      bool
	LoadingFunc  func() bool
	Selection    list.SelectionMode
	Variant      ControlVariant
	Items        []list.ListBoxItem
	ItemsFunc    func() []list.ListBoxItem
	Sections     []list.ListBoxSection
	SectionsFunc func() []list.ListBoxSection
	State        *ComboBoxState
	MaxHeight    float32
	Placement    mygoui.Placement

	// AllowsCustomValue keeps text that matches no option.
	AllowsCustomValue bool
	// Filter overrides the default case-insensitive substring match on Label.
	// It must not perform side effects. It runs again when the query or the
	// options change; call State.BumpRevision when its results change for the
	// same query.
	Filter func(query string, item *list.ListBoxItem) bool
	// Empty is shown when nothing matches; zero uses the localized message.
	Empty string
	// OnChange reports the chosen keys in item order.
	OnChange func(keys []string)
	// OnQueryChange reports each text change for caller-owned async work.
	OnQueryChange func(query string)
}

// ComboBoxState is the caller-owned open flag, text, selection and focus
// element of one ComboBox, and a revision for option changes a frame cannot
// see.
type ComboBoxState struct {
	// List keeps the popup list's place, highlight and selection.
	List list.ListBoxState
	// Input is the text input.
	Input ui.Element

	open     *ui.Signal[bool]
	text     *ui.Signal[string]
	custom   *ui.Signal[string]
	rev      *ui.Signal[uint64]
	dirty    bool
	escaped  bool
	caretEnd bool
	pending  pendingFilter
	filtered filteredOptions
	ed       *ui.TextInputElement
}

func (s *ComboBoxState) init() {
	if s.open == nil {
		s.open = ui.NewSignal(false)
	}
	if s.text == nil {
		s.text = ui.NewSignal("")
	}
	if s.custom == nil {
		s.custom = ui.NewSignal("")
	}
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0)
	}
}

// Open reports whether the popup shows.
func (s *ComboBoxState) Open() bool {
	s.init()
	return s.open.Get()
}

// SetOpen opens or closes the popup.
func (s *ComboBoxState) SetOpen(open bool) {
	s.init()
	s.open.Set(open)
}

// OpenSignal returns the signal controlling whether the popup shows.
func (s *ComboBoxState) OpenSignal() *ui.Signal[bool] {
	s.init()
	return s.open
}

// Text returns the input's text.
func (s *ComboBoxState) Text() string {
	s.init()
	return s.text.Get()
}

// SetText sets the input's text.
func (s *ComboBoxState) SetText(text string) {
	s.init()
	s.caretEnd = true
	s.text.Set(text)
}

// TextSignal returns the signal backing Text.
func (s *ComboBoxState) TextSignal() *ui.Signal[string] {
	s.init()
	return s.text
}

// Custom returns the custom value accepted when AllowsCustomValue is set.
func (s *ComboBoxState) Custom() string {
	s.init()
	return s.custom.Get()
}

// BumpRevision notifies ComboBox that options or Filter output changed in place.
func (s *ComboBoxState) BumpRevision() {
	s.init()
	s.rev.Set(s.rev.Peek() + 1)
}

// SelectedKeys returns the chosen keys, single choice first.
func (s *ComboBoxState) SelectedKeys() []string {
	keys := s.List.SelectedKeys(list.SelectionMultiple)
	if k := s.List.SelectedKey(); k != "" {
		return append([]string{k}, keys...)
	}
	return keys
}

// Clear removes every choice, the custom value and the text.
func (s *ComboBoxState) Clear() {
	s.init()
	s.List.ClearSelection()
	s.custom.Set("")
	s.text.Set("")
	s.dirty = false
}

type chosenPair struct {
	keys, labels []string
}

func chosenPairEqual(a, b chosenPair) bool {
	return slices.Equal(a.keys, b.keys) && slices.Equal(a.labels, b.labels)
}

type filterSnap struct {
	open     bool
	gen      uint64
	items    []list.ListBoxItem
	sections []list.ListBoxSection
}

func filterSnapEqual(a, b filterSnap) bool {
	return a.open == b.open && a.gen == b.gen
}

// listChosen returns chosen keys and labels in item order. A row with an
// empty key is never chosen, so without a choice there is nothing to walk.
func listChosen(items []list.ListBoxItem, sections []list.ListBoxSection, ls *list.ListBoxState) (keys, labels []string) {
	if ls.SelectedKey() == "" && ls.Selected().Len() == 0 {
		return nil, nil
	}
	// Keys are unique, so without multiple choices one row at most matches.
	single := ls.Selected().Len() == 0
	eachSelectItem(items, sections, func(it *list.ListBoxItem) bool {
		key := itemKey(it)
		if key != "" && ls.IsSelected(key) {
			keys = append(keys, key)
			labels = append(labels, it.Label)
			return !single
		}
		return true
	})
	return keys, labels
}

func listNotify(items []list.ListBoxItem, sections []list.ListBoxSection, ls *list.ListBoxState, fn func([]string)) {
	if fn == nil {
		return
	}
	keys, _ := listChosen(items, sections, ls)
	fn(keys)
}

// comboMode resolves an unset mode to single choice.
func comboMode(m list.SelectionMode) list.SelectionMode {
	if m == list.SelectionNone {
		return list.SelectionSingle
	}
	return m
}

// optionSource identifies the options a result was derived from: the Items
// and each section's rows by address and length, and the caller's Revision.
// It keeps the slices themselves, not only their addresses, so the collector
// cannot give a new slice the address of one a cached result describes.
type optionSource struct {
	items        []list.ListBoxItem
	sections     []list.ListBoxSection
	sectionItems [][]list.ListBoxItem
	revision     uint64
}

// same reports whether items, sections and revision are the remembered ones.
func (src *optionSource) same(items []list.ListBoxItem, sections []list.ListBoxSection, revision uint64) bool {
	if revision != src.revision || !sameSlice(items, src.items) ||
		!sameSlice(sections, src.sections) {
		return false
	}
	for i := range sections {
		if !sameSlice(sections[i].Items, src.sectionItems[i]) {
			return false
		}
	}
	return true
}

func (src *optionSource) set(items []list.ListBoxItem, sections []list.ListBoxSection, revision uint64) {
	src.items, src.sections, src.revision = items, sections, revision
	src.sectionItems = src.sectionItems[:0]
	for i := range sections {
		src.sectionItems = append(src.sectionItems, sections[i].Items)
	}
}

// sameSlice reports whether a and b are the same rows of the same array.
func sameSlice[T any](a, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

// filteredOptions is a popup's filtered rows, rebuilt only when the query,
// the options, whether a custom filter is set, or the revision changes.
type filteredOptions struct {
	items        []list.ListBoxItem
	sectionItems []list.ListBoxItem
	sections     []list.ListBoxSection

	source optionSource
	query  string
	custom bool
	valid  bool
	gen    uint64
}

// update refilters when its inputs changed. A non-nil indicator replaces
// every row's Options.Indicator.
func (f *filteredOptions) update(items []list.ListBoxItem, sections []list.ListBoxSection,
	query string, filter func(string, *list.ListBoxItem) bool, revision uint64, indicator *bool) {
	if f.valid && query == f.query && (filter != nil) == f.custom &&
		f.source.same(items, sections, revision) {
		return
	}
	f.valid, f.query, f.custom = true, query, filter != nil
	f.source.set(items, sections, revision)
	f.filter(items, sections, filterMatch(query, filter), indicator)
	f.gen++
}

// filter rebuilds the rows in fresh slices: a copy of the state, or a list
// built from the previous result, may still hold the old ones.
func (f *filteredOptions) filter(items []list.ListBoxItem, sections []list.ListBoxSection,
	match func(*list.ListBoxItem) bool, indicator *bool) {
	f.items = make([]list.ListBoxItem, 0, len(items))
	f.sectionItems = make([]list.ListBoxItem, 0, sectionItemCount(sections))
	f.sections = make([]list.ListBoxSection, 0, len(sections))
	keep := func(dst []list.ListBoxItem, it *list.ListBoxItem) []list.ListBoxItem {
		if !match(it) {
			return dst
		}
		row := *it
		if indicator != nil {
			row.Options.Indicator = indicator
		}
		return append(dst, row)
	}
	for i := range items {
		f.items = keep(f.items, &items[i])
	}
	for si := range sections {
		sec := &sections[si]
		start := len(f.sectionItems)
		for ii := range sec.Items {
			f.sectionItems = keep(f.sectionItems, &sec.Items[ii])
		}
		if len(f.sectionItems) == start {
			continue
		}
		f.sections = append(f.sections, list.ListBoxSection{
			Key:     sec.Key,
			Label:   sec.Label,
			Options: sec.Options,
			Items:   f.sectionItems[start:],
		})
	}
}

func comboItemsOf(o ComboBoxOptions) ([]list.ListBoxItem, []list.ListBoxSection) {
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

func comboLoadingOf(o ComboBoxOptions) func() bool {
	if o.LoadingFunc != nil {
		return o.LoadingFunc
	}
	return func() bool { return o.Loading }
}

// ComboBox renders a combo box. The input keeps the tab stop and the
// keyboard; the popup list highlights the row the arrows are on, and Enter or
// a click chooses it.
func ComboBox(o ComboBoxOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	s := o.State
	if s == nil {
		panic("form: ComboBox requires a caller-owned State")
	}
	if o.Disabled {
		s.open = ui.NewSignal(false)
	}
	s.init()
	mode := comboMode(o.Selection)
	invalid := o.Invalid
	errText := formstyle.ErrorText(invalid, o.Error)
	isLoading := comboLoadingOf(o)

	rootAttrs := []mygostyle.Attr{mygostyle.MinWidth(0), mygostyle.Gap(theme.Space(1))}
	if o.FullWidth {
		rootAttrs = append(rootAttrs, mygostyle.Width(mygostyle.Fill))
	}
	root := ui.Column().Style(rootAttrs...)
	root.Children(func() {
		if o.Label != "" {
			fieldLabel(o.Label, o.Required, invalid, o.Disabled, &s.Input)
		}

		fieldAttrs := []mygostyle.Attr{
			mygostyle.MinHeight(theme.Scale(32)),
			mygostyle.Padding(0, theme.Space(3), 0, theme.Space(3)),
			mygostyle.Gap(theme.Space(2)),
			mygostyle.Align(mygostyle.Center),
			mygostyle.NoShrink(true),
			mygostyle.Overflow(mygostyle.Clip),
		}
		if o.FullWidth {
			fieldAttrs = append(fieldAttrs, mygostyle.Width(mygostyle.Fill))
		}
		if mode == list.SelectionMultiple {
			fieldAttrs = append(fieldAttrs,
				mygostyle.Wrap(true),
				mygostyle.Gap(theme.Space(1)),
				mygostyle.Padding(theme.Space(1), theme.Space(3), theme.Space(1), theme.Space(3)),
			)
		}
		name := o.Label
		if name == "" {
			name = o.Placeholder
		}
		field := ui.Row().Style(fieldAttrs...).FocusRing(false).
			Label(name).Description(o.Description).Error(errText)
		field = fieldSurface(field, o.Variant, invalid, o.Disabled)
		fieldSize := field.Size()
		shown := busy.Swap(isLoading)

		field.OnClick(func() {
			if o.Disabled {
				return
			}
			s.escaped = false
			if !s.open.Peek() {
				comboOpen(s)
			}
			if s.Input.Valid() {
				s.Input.Focus()
			}
		})
		field.OnFocusLeave(func() {
			s.open.Set(false)
			s.escaped = false
		})
		multiple := mode == list.SelectionMultiple
		chosenMemo := ui.NewMemoFunc(func() chosenPair {
			if !multiple {
				return chosenPair{}
			}
			items, sections := comboItemsOf(o)
			keys, labels := listChosen(items, sections, &s.List)
			return chosenPair{keys: keys, labels: labels}
		}, chosenPairEqual)

		filteredMemo := ui.NewMemoFunc(func() filterSnap {
			if !s.open.Get() {
				s.pending.active = false
				return filterSnap{}
			}
			query := s.text.Get()
			if !s.dirty {
				query = ""
			}
			items, sections := comboItemsOf(o)
			s.filtered.update(items, sections, query, o.Filter, s.rev.Get(), nil)
			return filterSnap{open: true, gen: s.filtered.gen, items: s.filtered.items, sections: s.filtered.sections}
		}, filterSnapEqual)
		ui.Effect(func() {
			snap := filteredMemo.Get()
			if s.open.Get() {
				s.pending.apply(&s.List, snap.items, snap.sections)
			}
		})

		field.Children(func() {
			if multiple {
				ui.Dynamic(func() {
					pair := chosenMemo.Get()
					for i, key := range pair.keys {
						k, label := key, pair.labels[i]
						comboChip(label, func() { comboRemove(o, s, k) })
					}
				})
			}
			ed := ui.TextInputBase(s.text).Placeholder(o.Placeholder)
			if o.LoadingFunc != nil {
				ed.Busy(isLoading)
			} else {
				ed.Busy(o.Loading)
			}
			ed.OnTextKey(func(k ui.TextKey) bool { return comboTextKey(o, s, k, mode) })
			ed.OnChange(func() {
				s.dirty = true
				s.open.Set(true)
				s.escaped = false
				s.custom.Set("")
				s.List.SetHighlightIndex(0)
				if o.OnQueryChange != nil {
					o.OnQueryChange(s.text.Peek())
				}
			})
			s.ed = ed
			ui.Effect(func() {
				q := s.text.Get()
				if s.caretEnd && s.ed != nil && s.ed.Valid() {
					s.caretEnd = false
					end := utf8.RuneCountInString(q)
					s.ed.SetTextSelection(end, end)
				}
			})
			inAttrs := []mygostyle.Attr{
				mygostyle.Grow(1),
				mygostyle.MinWidth(0),
				mygostyle.Shrink(1),
			}
			if multiple {
				inAttrs = append(inAttrs, mygostyle.MinWidth(theme.Scale(48)))
			}
			input := fieldText(ed.Element.Key("combobox-input")).Style(inAttrs...).
				FocusRing(false).Label(name).Description(o.Description).Error(errText).
				Role(ui.RoleComboBox).Expanded(s.open).Ref(&s.Input)
			input.OnFocus(func(focused bool) {
				if focused && !o.Disabled && !s.open.Peek() && !s.escaped {
					comboOpen(s)
				}
			})
			if o.Clearable {
				hasClearable := func() bool {
					if s.custom.Get() != "" || s.text.Get() != "" {
						return true
					}
					if multiple {
						return len(chosenMemo.Get().keys) > 0
					}
					return s.List.SelectedKey() != ""
				}
				ui.Show(hasClearable, func() {
					selectClearButton(func() { comboClear(o, s) })
				}, func() {
					ui.Box().Style(mygostyle.Width(theme.Scale(20)), mygostyle.Height(theme.Scale(20)), mygostyle.NoShrink(true))
				})
			}
			selectIndicator(shown)
		})
		style.Disabled(field, o.Disabled)

		comboPopup(o, s, field, fieldSize, mode, func() ([]list.ListBoxItem, []list.ListBoxSection) {
			snap := filteredMemo.Get()
			return snap.items, snap.sections
		})
		if o.Description != "" && !invalid {
			Description(o.Description)
		}
		if errText != "" {
			FieldError(errText)
		}
	})
	return root
}

// comboLabel returns the label of key.
func comboLabel(o ComboBoxOptions, key string) string {
	items, sections := comboItemsOf(o)
	return labelOf(items, sections, key)
}

// labelOf finds the label of key among items or fall back to the key.
func labelOf(items []list.ListBoxItem, sections []list.ListBoxSection, key string) string {
	label := key
	eachSelectItem(items, sections, func(it *list.ListBoxItem) bool {
		if itemKey(it) == key {
			label = it.Label
			return false
		}
		return true
	})
	return label
}

// comboTextKey handles keys the native editor would otherwise consume.
func comboTextKey(o ComboBoxOptions, s *ComboBoxState, k ui.TextKey, mode list.SelectionMode) bool {
	if o.Disabled {
		return false
	}
	// Escape closes the popup before a surrounding shortcut sees it, and
	// otherwise clears a Clearable field with a value.
	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if s.open.Peek() {
			s.open.Set(false)
			s.escaped = true
			return true
		}
		if o.Clearable && (s.text.Peek() != "" || s.custom.Peek() != "" || s.List.SelectionCount(mode) > 0) {
			comboClear(o, s)
			k.SetText("")
			return true
		}
		return false
	}
	// Alt+Down opens the popup and Alt+Up closes it, keeping the text.
	if k.Mods == ui.Alt && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
		if k.Key == ui.KeyDown && !s.open.Peek() {
			comboOpen(s)
			s.escaped = false
		} else if k.Key == ui.KeyUp && s.open.Peek() {
			s.open.Set(false)
			s.escaped = true
		}
		return true
	}
	if k.Mods != 0 {
		return false
	}
	switch k.Key {
	case ui.KeyDown, ui.KeyUp, ui.KeyEnter:
		if text := k.Text(); text != s.text.Peek() {
			s.text.Set(text)
			s.dirty = true
			s.open.Set(true)
			s.escaped = false
			s.custom.Set("")
			if o.OnQueryChange != nil {
				o.OnQueryChange(text)
			}
			k.SetText(text)
			items, sections := comboItemsOf(o)
			s.pending.reset(text, o.Filter, items, sections)
		}
	}
	switch k.Key {
	case ui.KeyDown, ui.KeyUp:
		if !s.open.Peek() {
			comboOpen(s)
			s.escaped = false
		} else if s.pending.active && k.Key == ui.KeyDown {
			s.pending.move(1)
		} else if s.pending.active {
			s.pending.move(-1)
		} else if k.Key == ui.KeyDown {
			s.List.MoveHighlight(1)
		} else {
			s.List.MoveHighlight(-1)
		}
		return true
	case ui.KeyEnter:
		items, sections := comboItemsOf(o)
		if s.open.Peek() {
			key := s.List.HighlightKey()
			if s.pending.active {
				key = s.pending.key()
			}
			if key != "" {
				s.text.Set(k.Text())
				comboSetSelection(s, key, mode)
				comboCommit(o, s, key, mode, false)
				s.pending.active = false
				k.SetText(s.text.Peek())
				listNotify(items, sections, &s.List, o.OnChange)
				return true
			}
		}
		s.text.Set(k.Text())
		changed := comboCustom(s, o)
		k.SetText(s.text.Peek())
		if changed {
			listNotify(items, sections, &s.List, o.OnChange)
		}
		return true
	}
	return false
}

func comboOpen(s *ComboBoxState) {
	s.open.Set(true)
	if s.List.SelectedKey() == "" && s.text.Peek() != "" {
		s.dirty = true
	}
	s.List.SetHighlightIndex(0)
}

// comboSetSelection applies a keyboard choice.
func comboSetSelection(s *ComboBoxState, key string, mode list.SelectionMode) {
	switch mode {
	case list.SelectionSingle:
		s.List.SetSelectedKey(key)
	default:
		s.List.Toggle(mode, key)
	}
}

// comboCommit finalizes a choice the popup list already applied, or one
// applied from the keyboard. It must not mutate the selection again.
func comboCommit(o ComboBoxOptions, s *ComboBoxState, key string, mode list.SelectionMode, notify bool) {
	switch mode {
	case list.SelectionSingle:
		label := comboLabel(o, key)
		s.caretEnd = true
		s.text.Set(label)
		s.custom.Set("")
		s.dirty = false
		s.open.Set(false)
		s.escaped = true
		if s.Input.Valid() {
			s.Input.Focus()
		}
		if s.ed != nil && s.ed.Valid() {
			end := utf8.RuneCountInString(label)
			s.ed.SetTextSelection(end, end)
		}
	case list.SelectionMultiple:
		s.text.Set("")
		s.custom.Set("")
		s.dirty = false
		s.List.SetHighlightIndex(0)
		if s.Input.Valid() {
			s.Input.Focus()
		}
	}
	if notify {
		items, sections := comboItemsOf(o)
		listNotify(items, sections, &s.List, o.OnChange)
	}
}

// comboCustom keeps the text when it matches no item and custom values are
// allowed.
func comboCustom(s *ComboBoxState, o ComboBoxOptions) bool {
	if !o.AllowsCustomValue {
		s.open.Set(false)
		s.escaped = true
		return false
	}
	text := strings.TrimSpace(s.text.Peek())
	if text == "" {
		return false
	}
	s.custom.Set(text)
	s.List.SetSelectedKey("")
	s.open.Set(false)
	s.escaped = true
	s.dirty = false
	return true
}

// comboClear clears the choice and the text.
func comboClear(o ComboBoxOptions, s *ComboBoxState) {
	empty := s.text.Peek() == "" && s.custom.Peek() == "" &&
		s.List.SelectionCount(comboMode(o.Selection)) == 0
	if o.Disabled || empty {
		return
	}
	s.Clear()
	s.open.Set(false)
	s.escaped = true
	if s.Input.Valid() {
		s.Input.Focus()
	}
	items, sections := comboItemsOf(o)
	listNotify(items, sections, &s.List, o.OnChange)
}

// comboRemove takes one chosen key out.
func comboRemove(o ComboBoxOptions, s *ComboBoxState, key string) {
	if o.Disabled {
		return
	}
	s.List.SetSelected(list.SelectionMultiple, key, false)
	if s.List.SelectedKey() == key {
		s.List.SetSelectedKey("")
	}
	if s.Input.Valid() {
		s.Input.Focus()
	}
	items, sections := comboItemsOf(o)
	listNotify(items, sections, &s.List, o.OnChange)
}

// comboChip draws one chosen value inside the field.
func comboChip(label string, remove func()) {
	c := ui.Current()
	radius := theme.RadiusScale().XL
	chip := ui.Row().Style(
		mygostyle.NoShrink(true),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.Center),
		mygostyle.Height(theme.Scale(20)),
		mygostyle.Gap(theme.Space(1)),
		mygostyle.Padding(0, theme.Space(1.5), 0, theme.Space(1.5)),
		mygostyle.Radius(radius),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Accent }),
	)
	chip.Children(func() {
		style.Text(ui.Text(label), theme.XS()).Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).AccentForeground }),
			mygostyle.SingleLine(true),
		)
		sz12 := theme.Scale(12)
		btn := ui.ButtonBase().Style(
			mygostyle.Width(sz12),
			mygostyle.Height(sz12),
			mygostyle.NoShrink(true),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Justify(mygostyle.Center),
			mygostyle.Padding(0),
			mygostyle.Cursor(mygostyle.CursorPointer),
		).Label(locale.M().Remove + " " + label).FocusRing(true)
		btn.OnClick(remove)
		btn.Children(func() {
			sz10 := theme.Scale(10)
			ui.Icon(selectClearIcon).Style(
				mygostyle.Width(sz10),
				mygostyle.Height(sz10),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
			)
		})
	})
}

// comboPopup builds the anchored option list while it is open.
func comboPopup(o ComboBoxOptions, s *ComboBoxState, field ui.Element, fieldSize ui.Reader[ui.Size], mode list.SelectionMode, filtered func() ([]list.ListBoxItem, []list.ListBoxSection)) {
	maxHeight := o.MaxHeight
	if maxHeight == 0 {
		maxHeight = 320
	}
	radius := theme.RadiusScale().LG
	empty := o.Empty
	if empty == "" {
		empty = locale.M().NoResults
	}
	isLoading := comboLoadingOf(o)
	ui.PopoverBase(field, s.open, func(panel ui.Element) {
		panel = panel.Style(
			mygostyle.MinWidth(func() mygostyle.Length {
				if w := fieldSize.Get().Width; w > 0 {
					return mygostyle.Px(w)
				}
				return mygostyle.Px(theme.Scale(inputDefaultWidth))
			}),
			mygostyle.Padding(0),
			mygostyle.Overflow(mygostyle.Clip),
		).KeepFocus()
		anchored.Surface(panel, radius)
		loadingList(list.ListBoxOptions{
			Label:                 o.Label,
			ItemsFunc:             func() []list.ListBoxItem { items, _ := filtered(); return items },
			SectionsFunc:          func() []list.ListBoxSection { _, sections := filtered(); return sections },
			Selection:             mode,
			State:                 &s.List,
			Padding:               theme.Space(1),
			MaxHeight:             maxHeight,
			Empty:                 empty,
			LoadingFunc:           isLoading,
			NoFocusOnClick:        true,
			KeyboardHighlightFunc: s.Input.Focused,
			Editor:                &s.Input,
			IndicatorStart:        true,
			OnAction: func(key string) {
				comboCommit(o, s, key, mode, true)
			},
		}, isLoading, func() int {
			items, sections := filtered()
			return len(items) + sectionItemCount(sections)
		})
	}, anchored.Placement(o.Placement, mygoui.SideBottom))
}
