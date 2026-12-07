package form

import (
	"unicode/utf8"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutocompleteOptions configures an editable input with a filtered,
// virtualized popup list.
//
// Loading is the caller's async indicator; the component never performs I/O.
// State is required and caller-owned.
type AutocompleteOptions struct {
	Label       string
	Description string
	Error       string
	Placeholder string
	// SearchPlaceholder and SearchLabel are fallbacks for the editor when
	// Placeholder or Label is empty. There is no separate search field.
	SearchPlaceholder string
	SearchLabel       string
	Empty             string
	Required          bool
	Disabled          bool
	Invalid           bool
	FullWidth         bool
	Clearable         bool
	Loading           bool
	LoadingFunc       func() bool
	Selection         list.SelectionMode
	Variant           ControlVariant
	Items             []list.ListBoxItem
	ItemsFunc         func() []list.ListBoxItem
	Sections          []list.ListBoxSection
	SectionsFunc      func() []list.ListBoxSection
	State             *AutocompleteState
	MaxHeight         float32
	Placement         mygoui.Placement

	// Filter overrides the default case-insensitive substring match on Label.
	// It must not perform side effects. It runs again when the query or the
	// options change; call State.BumpRevision when its results change for the
	// same query.
	Filter func(query string, item *list.ListBoxItem) bool
	// OnChange reports the chosen keys in item order.
	OnChange func(keys []string)
	// OnQueryChange reports user edits and text changes made by choosing or
	// clearing an option, including resets after multiple selection.
	OnQueryChange func(query string)
}

// AutocompleteState is the caller-owned open flag, query, selection and focus
// handles of one Autocomplete, and a revision for option changes a frame
// cannot see.
type AutocompleteState struct {
	// List keeps the popup list's place, highlight and selection.
	List list.ListBoxState
	// Trigger identifies the editable input.
	Trigger ui.Element
	// Search identifies the same input.
	Search ui.Element

	open            *ui.Signal[bool]
	query           *ui.Signal[string]
	rev             *ui.Signal[uint64]
	dirty           bool
	escaped         bool
	caretEnd        bool
	displayedKey    string
	displayed       string
	displayedSource optionSource
	pending         pendingFilter
	filtered        filteredOptions
	ed              *ui.TextInputElement
}

func (s *AutocompleteState) init() {
	if s.open == nil {
		s.open = ui.NewSignal(false)
	}
	if s.query == nil {
		s.query = ui.NewSignal("")
	}
	if s.rev == nil {
		s.rev = ui.NewSignal[uint64](0)
	}
}

// Open reports whether the popup shows.
func (s *AutocompleteState) Open() bool {
	s.init()
	return s.open.Get()
}

// SetOpen opens or closes the popup.
func (s *AutocompleteState) SetOpen(open bool) {
	s.init()
	s.open.Set(open)
}

// OpenSignal returns the signal controlling whether the popup shows.
func (s *AutocompleteState) OpenSignal() *ui.Signal[bool] {
	s.init()
	return s.open
}

// Query returns the editor text.
func (s *AutocompleteState) Query() string {
	s.init()
	return s.query.Get()
}

// SetQuery sets the editor text.
func (s *AutocompleteState) SetQuery(query string) {
	s.init()
	s.caretEnd = true
	s.query.Set(query)
}

// QuerySignal returns the signal backing Query.
func (s *AutocompleteState) QuerySignal() *ui.Signal[string] {
	s.init()
	return s.query
}

// BumpRevision notifies Autocomplete that options or Filter output changed in place.
func (s *AutocompleteState) BumpRevision() {
	s.init()
	s.rev.Set(s.rev.Peek() + 1)
}

// SelectedKeys returns the chosen keys, single choice first.
func (s *AutocompleteState) SelectedKeys() []string {
	keys := s.List.SelectedKeys(list.SelectionMultiple)
	if k := s.List.SelectedKey(); k != "" {
		return append([]string{k}, keys...)
	}
	return keys
}

// Clear removes every choice and the search text.
func (s *AutocompleteState) Clear() {
	s.init()
	s.List.ClearSelection()
	s.query.Set("")
	s.dirty = false
}

func autoItemsOf(o AutocompleteOptions) ([]list.ListBoxItem, []list.ListBoxSection) {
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

func autoLoadingOf(o AutocompleteOptions) func() bool {
	if o.LoadingFunc != nil {
		return o.LoadingFunc
	}
	return func() bool { return o.Loading }
}

// Autocomplete renders a native editable input with an anchored list of
// suggestions. The input retains focus while the popup is navigated.
func Autocomplete(o AutocompleteOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	s := o.State
	if s == nil {
		panic("form: Autocomplete requires a caller-owned State")
	}
	if o.Disabled {
		s.open = ui.NewSignal(false)
	}
	s.init()
	mode := comboMode(o.Selection)
	invalid := o.Invalid
	errText := formstyle.ErrorText(invalid, o.Error)
	isLoading := autoLoadingOf(o)

	syncDisplayed := func() {
		if mode != list.SelectionSingle {
			return
		}
		items, sections := autoItemsOf(o)
		rev := s.rev.Get()
		key := s.List.SelectedKey()
		label := s.displayed
		if key != s.displayedKey || !s.displayedSource.same(items, sections, rev) {
			label = ""
			if key != "" {
				label = labelOf(items, sections, key)
			}
			s.displayedSource.set(items, sections, rev)
		}
		if (key != s.displayedKey || label != s.displayed) && !s.dirty && s.query.Peek() == s.displayed {
			s.query.Set(label)
		}
		s.displayedKey, s.displayed = key, label
	}
	syncDisplayed()
	ui.Effect(syncDisplayed)

	rootAttrs := []style.Attr{style.MinWidth(0), style.Gap(theme.Space(1))}
	if o.FullWidth {
		rootAttrs = append(rootAttrs, style.Width(style.Fill))
	}
	root := ui.Column().Style(rootAttrs...)
	root.Children(func() {
		if o.Label != "" {
			fieldLabel(o.Label, o.Required, invalid, o.Disabled, &s.Trigger)
		}
		multiple := mode == list.SelectionMultiple
		chosenMemo := ui.NewMemoFunc(func() chosenPair {
			if !multiple {
				return chosenPair{}
			}
			items, sections := autoItemsOf(o)
			keys, labels := listChosen(items, sections, &s.List)
			return chosenPair{keys: keys, labels: labels}
		}, chosenPairEqual)
		placeholder := o.Placeholder
		if placeholder == "" {
			placeholder = o.SearchPlaceholder
		}
		name := o.Label
		if name == "" {
			name = o.SearchLabel
		}
		if name == "" {
			name = placeholder
		}
		fieldAttrs := []style.Attr{
			style.MinHeight(theme.Scale(32)),
			style.Padding(0, theme.Space(3), 0, theme.Space(3)),
			style.Gap(theme.Space(2)),
			style.Align(style.Center),
			style.NoShrink(true),
			style.Overflow(style.Clip),
		}
		if o.FullWidth {
			fieldAttrs = append(fieldAttrs, style.Width(style.Fill))
		} else {
			fieldAttrs = append(fieldAttrs, style.MinWidth(theme.Scale(inputDefaultWidth)))
		}
		if multiple {
			fieldAttrs = append(fieldAttrs,
				style.Wrap(true),
				style.Gap(theme.Space(1)),
				style.Padding(theme.Space(1), theme.Space(3), theme.Space(1), theme.Space(3)),
			)
		}
		field := ui.Row().Style(fieldAttrs...).FocusRing(false)
		field = fieldSurface(field, o.Variant, invalid, o.Disabled)
		fieldSize := field.Size()
		shown := busy.Swap(isLoading)
		field.OnClick(func() {
			if o.Disabled {
				return
			}
			s.escaped = false
			s.open.Set(true)
			if s.Trigger.Valid() {
				s.Trigger.Focus()
			}
		})
		field.OnFocusLeave(func() {
			s.open.Set(false)
			s.escaped = false
		})

		filteredMemo := ui.NewMemoFunc(func() filterSnap {
			if !s.open.Get() {
				s.pending.active = false
				return filterSnap{}
			}
			query := s.query.Get()
			if mode == list.SelectionSingle && !s.dirty && s.List.SelectedKey() != "" {
				query = ""
			}
			items, sections := autoItemsOf(o)
			s.filtered.update(items, sections, query, o.Filter, s.rev.Get(), &autoNoIndicator)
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
						comboChip(label, func() { autoRemove(o, s, k) })
					}
				})
			}
			ed := ui.TextInputBase(s.query).Placeholder(placeholder)
			if o.LoadingFunc != nil {
				ed.Busy(isLoading)
			} else {
				ed.Busy(o.Loading)
			}
			ed.OnTextKey(func(k ui.TextKey) bool { return autoTextKey(o, s, k, mode) })
			ed.OnChange(func() {
				s.dirty = true
				s.open.Set(true)
				s.escaped = false
				s.List.SetHighlightIndex(0)
				if o.OnQueryChange != nil {
					o.OnQueryChange(s.query.Peek())
				}
			})
			s.ed = ed
			ui.Effect(func() {
				q := s.query.Get()
				if s.caretEnd && s.ed != nil && s.ed.Valid() {
					s.caretEnd = false
					end := utf8.RuneCountInString(q)
					s.ed.SetTextSelection(end, end)
				}
			})
			inAttrs := []style.Attr{
				style.Grow(1),
				style.MinWidth(0),
				style.Shrink(1),
			}
			if multiple {
				inAttrs = append(inAttrs, style.MinWidth(theme.Scale(48)))
			}
			input := fieldText(ed.Element.Key("autocomplete-input")).Style(inAttrs...).
				FocusRing(false).Label(name).Description(o.Description).Error(errText).
				Role(ui.RoleComboBox).Expanded(s.open).Ref(&s.Trigger).Ref(&s.Search)
			input.OnFocus(func(focused bool) {
				if focused && !o.Disabled && !s.open.Peek() && !s.escaped {
					s.open.Set(true)
				}
			})
			ui.Show(func() bool { return shown.Get() > 0 }, func() {
				swapGlyph(busySize, shown, func() {})
			})
			if o.Clearable {
				ui.Show(func() bool {
					return (s.query.Get() != "" || s.List.SelectionCount(mode) > 0) && !o.Disabled
				}, func() {
					selectClearButton(func() { autoClear(o, s) })
				}, func() {
					ui.Box().Style(style.Width(theme.Scale(20)), style.Height(theme.Scale(20)), style.NoShrink(true))
				})
			}
		})
		autoPopup(o, s, field, fieldSize, mode, func() ([]list.ListBoxItem, []list.ListBoxSection) {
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

// autoClear clears the choice and the query.
func autoClear(o AutocompleteOptions, s *AutocompleteState) {
	if o.Disabled || (s.List.SelectionCount(comboMode(o.Selection)) == 0 && s.query.Peek() == "") {
		return
	}
	hadSelection := s.List.SelectionCount(comboMode(o.Selection)) > 0
	hadQuery := s.query.Peek() != ""
	s.Clear()
	s.dirty = false
	s.open.Set(false)
	s.escaped = true
	if s.Trigger.Valid() {
		s.Trigger.Focus()
	}
	if hadQuery && o.OnQueryChange != nil {
		o.OnQueryChange("")
	}
	if hadSelection {
		items, sections := autoItemsOf(o)
		listNotify(items, sections, &s.List, o.OnChange)
	}
}

// autoRemove takes one chosen key out.
func autoRemove(o AutocompleteOptions, s *AutocompleteState, key string) {
	if o.Disabled {
		return
	}
	s.List.SetSelected(list.SelectionMultiple, key, false)
	if s.List.SelectedKey() == key {
		s.List.SetSelectedKey("")
	}
	if s.Trigger.Valid() {
		s.Trigger.Focus()
	}
	items, sections := autoItemsOf(o)
	listNotify(items, sections, &s.List, o.OnChange)
}

// autoSetSelection applies a keyboard choice.
func autoSetSelection(s *AutocompleteState, key string, mode list.SelectionMode) {
	if mode == list.SelectionSingle {
		s.List.SetSelectedKey(key)
	} else {
		s.List.Toggle(mode, key)
	}
}

// autoFinalize closes the popup for a choice the list already applied. It
// must not mutate the selection again.
func autoFinalize(s *AutocompleteState, o AutocompleteOptions, key string, mode list.SelectionMode) {
	if mode == list.SelectionSingle {
		s.open.Set(false)
		s.escaped = true
		items, sections := autoItemsOf(o)
		label := labelOf(items, sections, key)
		s.caretEnd = true
		s.query.Set(label)
		if s.ed != nil && s.ed.Valid() {
			end := utf8.RuneCountInString(label)
			s.ed.SetTextSelection(end, end)
		}
	} else {
		s.query.Set("")
		s.List.SetHighlightIndex(0)
	}
	s.dirty = false
}

func autoNotify(o AutocompleteOptions, s *AutocompleteState, previous string) {
	if q := s.query.Peek(); q != previous && o.OnQueryChange != nil {
		o.OnQueryChange(q)
	}
	items, sections := autoItemsOf(o)
	listNotify(items, sections, &s.List, o.OnChange)
}

// autoPopup builds the suggestions without moving focus away from the editor.
func autoPopup(o AutocompleteOptions, s *AutocompleteState, field ui.Element, fieldSize ui.Reader[ui.Size], mode list.SelectionMode, filtered func() ([]list.ListBoxItem, []list.ListBoxSection)) {
	maxHeight := o.MaxHeight
	if maxHeight == 0 {
		maxHeight = 320
	}
	radius := theme.RadiusScale().LG
	empty := o.Empty
	if empty == "" {
		empty = locale.M().NoResults
	}
	isLoading := autoLoadingOf(o)
	ui.PopoverBase(field, s.open, func(panel ui.Element) {
		panel = panel.Style(
			style.MinWidth(func() style.Length {
				if w := fieldSize.Get().Width; w > 0 {
					return style.Px(w)
				}
				return style.Px(theme.Scale(200))
			}),
			style.Padding(0),
			style.Overflow(style.Clip),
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
			KeyboardHighlightFunc: s.Trigger.Focused,
			Editor:                &s.Trigger,
			OnAction: func(key string) {
				previous := s.query.Peek()
				autoFinalize(s, o, key, mode)
				if s.Trigger.Valid() {
					s.Trigger.Focus()
				}
				autoNotify(o, s, previous)
			},
		}, isLoading, func() int {
			items, sections := filtered()
			return len(items) + sectionItemCount(sections)
		})
	}, anchored.Placement(o.Placement, mygoui.SideBottom))
}

// autoTextKey handles keys the native editor would otherwise consume.
func autoTextKey(o AutocompleteOptions, s *AutocompleteState, k ui.TextKey, mode list.SelectionMode) bool {
	if o.Disabled {
		return false
	}
	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if s.open.Peek() {
			s.open.Set(false)
			s.escaped = true
			return true
		}
		if o.Clearable && (s.query.Peek() != "" || s.List.SelectionCount(mode) > 0) {
			autoClear(o, s)
			k.SetText("")
			return true
		}
		return false
	}
	// Alt+Down opens the popup and Alt+Up closes it, keeping the query.
	if k.Mods == ui.Alt && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
		if k.Key == ui.KeyDown && !s.open.Peek() {
			s.open.Set(true)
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
		if text := k.Text(); text != s.query.Peek() {
			s.query.Set(text)
			s.dirty = true
			s.open.Set(true)
			s.escaped = false
			if o.OnQueryChange != nil {
				o.OnQueryChange(text)
			}
			k.SetText(text)
			items, sections := autoItemsOf(o)
			s.pending.reset(text, o.Filter, items, sections)
		}
	}
	switch k.Key {
	case ui.KeyDown, ui.KeyUp:
		if !s.open.Peek() {
			s.open.Set(true)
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
		if s.open.Peek() {
			key := s.List.HighlightKey()
			if s.pending.active {
				key = s.pending.key()
			}
			if key != "" {
				previous := k.Text()
				autoSetSelection(s, key, mode)
				autoFinalize(s, o, key, mode)
				s.pending.active = false
				k.SetText(s.query.Peek())
				autoNotify(o, s, previous)
				return true
			}
		}
	}
	return false
}

var autoNoIndicator = false
