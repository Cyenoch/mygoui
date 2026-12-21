package headless

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComboboxOptions configures a [Combobox] or [ComboboxMultiple].
type ComboboxOptions[T comparable] struct {
	AutoHighlight         bool
	LoopFocus             bool
	DisableHoverHighlight bool
	DisableOpenOnClick    bool
	// KeepQueryOnSelect keeps the filter query after toggling an item in
	// [ComboboxMultiple]. Defaults to false (clears query on select).
	KeepQueryOnSelect bool
	Disabled          bool
	ReadOnly          bool
	Limit             int
	Filter            FilterFunc[T]
	// ExternalFilter skips built-in fuzzy filtering so async or caller-managed
	// results are displayed as provided.
	ExternalFilter bool
	Fuzzy          FuzzyOptions
	// FormatLabel resolves a selected value T to display text in single mode
	// when the item is not currently mounted in the popup.
	FormatLabel func(T) string
	// Equal compares values in selection checks; defaults to ==.
	Equal func(a, b T) bool
}

// ComboboxParts holds the composable elements of a headless [Combobox] or
// [ComboboxMultiple].
type ComboboxParts[T comparable] struct {
	Input *ui.TextInputElement

	ps            *pickerSuggest[T]
	selected      *ui.Signal[T]
	selectedLabel *ui.Signal[string]
	many          *ui.Signal[[]T]
	opts          ComboboxOptions[T]
}

// Combobox builds an unstyled single-selection combobox backed by external
// selected, query, and open signals. Free-form text is used for filtering only;
// leaving focus restores the selected value's label.
func Combobox[T comparable](
	selected *ui.Signal[T],
	query *ui.Signal[string],
	open *ui.Signal[bool],
	opts ...ComboboxOptions[T],
) *ComboboxParts[T] {
	var cfg ComboboxOptions[T]
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if selected == nil {
		var zero T
		selected = ui.NewSignal(zero)
	}
	if query == nil {
		query = ui.NewSignal("")
	}
	if open == nil {
		open = ui.NewSignal(false)
	}
	cb := &ComboboxParts[T]{
		selected:      selected,
		selectedLabel: ui.NewSignal(query.Peek()).OwnedWrite(),
		opts:          cfg,
	}
	sc := suggestConfig[T]{
		autoHighlight:         cfg.AutoHighlight,
		loopFocus:             cfg.LoopFocus,
		openOnClick:           !cfg.DisableOpenOnClick,
		disableHoverHighlight: cfg.DisableHoverHighlight,
		disabled:              cfg.Disabled,
		readOnly:              cfg.ReadOnly,
		limit:                 cfg.Limit,
		filter:                cfg.Filter,
		externalFilter:        cfg.ExternalFilter,
		fuzzyOpts:             cfg.Fuzzy,
		autoComplete:          ui.AutoCompleteList,
		selectAllOnClick:      true,
		isSelected:            cb.containsValue,
		onChoose: func(val T, label string) {
			selected.Set(val)
			cb.selectedLabel.Set(label)
			cb.ps.baseQuery.Set(label)
			cb.ps.setTextQuiet(label, len([]rune(label)), len([]rune(label)))
			cb.ps.closeInternal()
		},
		onLeave:  cb.restoreSelection,
		onEscape: cb.restoreSelection,
	}
	cb.ps = newPickerSuggest(query, open, sc)
	cb.Input = cb.ps.Input

	// Keep only the selected label across popup lifetimes. A controlled
	// initial query may be the only label available until the first mount.
	last := selected.Peek()
	ui.Effect(func() {
		val := selected.Get()
		cb.ps.changes.Get()
		var zero T
		if cb.equal(val, zero) {
			cb.selectedLabel.Set("")
		} else if label, found := cb.mountedLabel(val); found {
			cb.selectedLabel.Set(label)
		} else {
			var fallback string
			if cfg.FormatLabel != nil {
				fallback = cfg.FormatLabel(val)
			}
			if fallback != "" || !cb.equal(last, val) {
				cb.selectedLabel.Set(fallback)
			}
		}
		last = val
		if !cb.ps.filtering.Peek() {
			cb.restoreSelection()
		}
	})
	return cb
}

// ComboboxMultiple builds an unstyled multi-selection combobox backed by
// external selected, query, and open signals. Selecting an item toggles it and
// keeps the popup open; Backspace on an empty input removes the last item.
func ComboboxMultiple[T comparable](
	selected *ui.Signal[[]T],
	query *ui.Signal[string],
	open *ui.Signal[bool],
	opts ...ComboboxOptions[T],
) *ComboboxParts[T] {
	var cfg ComboboxOptions[T]
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if selected == nil {
		selected = ui.NewSignalFunc([]T(nil), slices.Equal[[]T])
	}
	if query == nil {
		query = ui.NewSignal("")
	}
	if open == nil {
		open = ui.NewSignal(false)
	}
	cb := &ComboboxParts[T]{
		many: selected,
		opts: cfg,
	}
	sc := suggestConfig[T]{
		autoHighlight:         cfg.AutoHighlight,
		loopFocus:             cfg.LoopFocus,
		openOnClick:           !cfg.DisableOpenOnClick,
		disableHoverHighlight: cfg.DisableHoverHighlight,
		disabled:              cfg.Disabled,
		readOnly:              cfg.ReadOnly,
		limit:                 cfg.Limit,
		filter:                cfg.Filter,
		externalFilter:        cfg.ExternalFilter,
		fuzzyOpts:             cfg.Fuzzy,
		autoComplete:          ui.AutoCompleteList,
		multiselectable:       true,
		isSelected:            cb.containsValue,
		onChoose: func(val T, label string) {
			cb.toggleValue(val)
			if !cfg.KeepQueryOnSelect {
				cb.ps.baseQuery.Set("")
				cb.ps.setTextQuiet("", 0, 0)
			}
			cb.ps.Input.Focus()
		},
		onEmptyBackspace: func() bool {
			if cfg.Disabled || cfg.ReadOnly {
				return false
			}
			cur := selected.Peek()
			if len(cur) == 0 {
				return false
			}
			next := slices.Clone(cur[:len(cur)-1])
			selected.Set(next)
			cb.ps.Input.SetChanged()
			return true
		},
	}
	cb.ps = newPickerSuggest(query, open, sc)
	cb.Input = cb.ps.Input
	return cb
}

func (cb *ComboboxParts[T]) equal(a, b T) bool {
	if cb.opts.Equal != nil {
		return cb.opts.Equal(a, b)
	}
	return a == b
}

func (cb *ComboboxParts[T]) containsValue(val T) bool {
	if cb.many != nil {
		for _, cur := range cb.many.Get() {
			if cb.equal(cur, val) {
				return true
			}
		}
		return false
	}
	if cb.selected == nil {
		return false
	}
	return cb.equal(cb.selected.Get(), val)
}

func (cb *ComboboxParts[T]) toggleValue(val T) {
	cur := cb.many.Peek()
	idx := -1
	for i, existing := range cur {
		if cb.equal(existing, val) {
			idx = i
			break
		}
	}
	if idx >= 0 {
		cb.many.Set(slices.Delete(slices.Clone(cur), idx, idx+1))
		return
	}
	next := make([]T, len(cur)+1)
	copy(next, cur)
	next[len(cur)] = val
	cb.many.Set(next)
}

func (cb *ComboboxParts[T]) mountedLabel(val T) (string, bool) {
	for _, item := range cb.ps.itemsList {
		if cb.equal(item.value, val) {
			return item.label, true
		}
	}
	return "", false
}

func (cb *ComboboxParts[T]) restoreSelection() {
	label := cb.selectedLabel.Peek()
	cb.ps.baseQuery.Set(label)
	if cb.ps.text.Peek() != label {
		cb.ps.setTextQuiet(label, -1, -1)
	}
}

// Label returns a clickable label associated with Input via LabelledBy.
func (cb *ComboboxParts[T]) Label(text string) ui.Element { return cb.ps.Label(text) }

// Trigger returns an unstyled toggle button that opens/closes the popup.
func (cb *ComboboxParts[T]) Trigger(label string) ui.Element { return cb.ps.Trigger(label) }

// Clear returns an unstyled button that clears the selected value(s) and query.
func (cb *ComboboxParts[T]) Clear(label string, zero ...T) ui.Element {
	btn := ui.ButtonBase().Label(label).Disabled(cb.opts.Disabled || cb.opts.ReadOnly)
	var z T
	if len(zero) > 0 {
		z = zero[0]
	}
	btn.OnClick(func() {
		if cb.opts.Disabled || cb.opts.ReadOnly {
			return
		}
		if cb.many != nil {
			cb.many.Set(nil)
		} else if cb.selected != nil {
			cb.selected.Set(z)
		}
		cb.ps.baseQuery.Set("")
		cb.ps.setTextQuiet("", 0, 0)
		cb.ps.closeInternal()
		cb.Input.SetChanged()
		btn.SetChanged()
	})
	return btn
}

// Value renders the formatted selected value or placeholder text.
func (cb *ComboboxParts[T]) Value(format func(T) string, placeholder string) ui.Element {
	var zero T
	return ui.Text(func() string {
		if cb.selected == nil {
			return placeholder
		}
		v := cb.selected.Get()
		if cb.equal(v, zero) {
			return placeholder
		}
		if format != nil {
			return format(v)
		}
		return cb.selectedLabel.Get()
	})
}

// Chips creates a RoleGroup container for multi-selection chips.
func (cb *ComboboxParts[T]) Chips(fn func(container ui.Element)) ui.Element {
	box := ui.Row().Role(ui.RoleGroup).BaseStyle(s.Gap(0))
	box.Children(func() {
		fn(box)
	})
	return box
}

// Chip creates an unstyled chip element representing a selected value.
func (cb *ComboboxParts[T]) Chip(_ T, label string) ui.Element {
	return ui.Row().Label(label).BaseStyle(s.Gap(0))
}

// ChipRemove returns an unstyled button that removes value from the multi
// selection while keeping focus on Input.
func (cb *ComboboxParts[T]) ChipRemove(value T, label string) ui.Element {
	btn := ui.ButtonBase().Label(label).KeepFocus().Disabled(cb.opts.Disabled || cb.opts.ReadOnly)
	btn.OnClick(func() {
		if cb.many == nil || cb.opts.Disabled || cb.opts.ReadOnly {
			return
		}
		cur := cb.many.Peek()
		for i, existing := range cur {
			if cb.equal(existing, value) {
				cb.many.Set(slices.Delete(slices.Clone(cur), i, i+1))
				cb.Input.SetChanged()
				btn.SetChanged()
				cb.Input.Focus()
				return
			}
		}
	})
	return btn
}

// Popup builds the floating listbox anchored to Input while open.
func (cb *ComboboxParts[T]) Popup(fn func(panel ui.Element), place ...ui.Placement) {
	cb.ps.Popup(fn, place...)
}

// Inline builds an always-mounted listbox in the current layout flow.
func (cb *ComboboxParts[T]) Inline(fn func(panel ui.Element)) ui.Element {
	return cb.ps.Inline(fn)
}

// Filtered filters items against the active query (using mygostack/fuzzy by
// default) and records keyboard navigation order.
func (cb *ComboboxParts[T]) Filtered(items []T, label func(T) string) []FilteredItem[T] {
	return cb.ps.Filtered(items, label)
}

// Item creates an option element for value with accessible label.
func (cb *ComboboxParts[T]) Item(value T, label string) SuggestOption {
	return cb.ps.item(value, label, nil)
}

// ItemIndicator renders fn only while value is selected.
func (cb *ComboboxParts[T]) ItemIndicator(value T, fn func()) {
	ui.Show(func() bool { return cb.IsSelected(value) }, fn)
}

// Empty renders fn while no options are mounted, announcing to assistive tech.
func (cb *ComboboxParts[T]) Empty(fn func()) { cb.ps.Empty(fn) }

// Status creates a RoleStatus live region inside the popup or inline panel.
func (cb *ComboboxParts[T]) Status(fn func()) ui.Element { return cb.ps.Status(fn) }

// Group creates a labeled option group container.
func (cb *ComboboxParts[T]) Group(label string) SuggestGroup[T] {
	return cb.ps.Group(label)
}

// GroupLabel creates an unstyled group heading text element.
func (cb *ComboboxParts[T]) GroupLabel(text string) ui.Element { return cb.ps.GroupLabel(text) }

// Separator creates a RoleSeparator element between groups.
func (cb *ComboboxParts[T]) Separator() ui.Element { return cb.ps.Separator() }

// Open reports reactively whether the popup is open.
func (cb *ComboboxParts[T]) Open() bool { return cb.ps.Open() }

// SetOpen sets the popup open state.
func (cb *ComboboxParts[T]) SetOpen(on bool) { cb.ps.SetOpen(on) }

// Close closes the popup (inline panels remain visible).
func (cb *ComboboxParts[T]) Close() { cb.ps.Close() }

// Filtering reports reactively whether user typing is actively filtering items.
func (cb *ComboboxParts[T]) Filtering() bool { return cb.ps.Filtering() }

// FilterQuery returns the active filter query (empty when not filtering).
func (cb *ComboboxParts[T]) FilterQuery() string { return cb.ps.FilterQuery() }

// Highlighted returns the currently highlighted option value and true, or zero
// and false when no option is highlighted.
func (cb *ComboboxParts[T]) Highlighted() (T, bool) { return cb.ps.Highlighted() }

// IsHighlighted reports reactively whether value is currently highlighted.
func (cb *ComboboxParts[T]) IsHighlighted(value T) bool { return cb.ps.IsHighlighted(value) }

// IsSelected reports reactively whether value is currently selected.
func (cb *ComboboxParts[T]) IsSelected(value T) bool { return cb.containsValue(value) }
