package headless

import (
	"github.com/egoist/mygo/ui"
)

// AutocompleteMode controls how [Autocomplete] filters suggestions and updates
// the input text while navigating with arrow keys.
type AutocompleteMode uint8

const (
	// AutocompleteList filters items by input value without changing input text
	// during keyboard highlighting (default, Base UI mode="list").
	AutocompleteList AutocompleteMode = iota
	// AutocompleteBoth filters items by input value and previews the highlighted
	// item inline with the completed suffix selected (Base UI mode="both").
	AutocompleteBoth
	// AutocompleteInline leaves items unfiltered and previews the highlighted
	// item inline with the completed suffix selected (Base UI mode="inline").
	AutocompleteInline
	// AutocompleteNone leaves items unfiltered and does not preview inline
	// (Base UI mode="none").
	AutocompleteNone
)

// AutocompleteOptions configures an [Autocomplete].
type AutocompleteOptions[T comparable] struct {
	Mode                  AutocompleteMode
	AutoHighlight         bool
	LoopFocus             bool
	OpenOnInputClick      bool // defaults to false, matching Base UI
	DisableHoverHighlight bool
	KeepHighlight         bool
	Disabled              bool
	ReadOnly              bool
	Limit                 int
	Filter                FilterFunc[T]
	// ExternalFilter skips built-in fuzzy filtering so async or caller-managed
	// results are rendered as supplied.
	ExternalFilter bool
	Fuzzy          FuzzyOptions
}

// AutocompleteParts holds the composable elements of a headless [Autocomplete].
type AutocompleteParts[T comparable] struct {
	Input *ui.TextInputElement

	ps   *pickerSuggest[T]
	opts AutocompleteOptions[T]
}

// Autocomplete builds an unstyled free-form text input with suggestions backed
// by external value and open signals. Unlike [Combobox], the input value may
// hold arbitrary text that does not match any suggestion.
func Autocomplete[T comparable](
	value *ui.Signal[string],
	open *ui.Signal[bool],
	opts ...AutocompleteOptions[T],
) *AutocompleteParts[T] {
	var cfg AutocompleteOptions[T]
	if len(opts) > 0 {
		cfg = opts[0]
	}
	if value == nil {
		value = ui.NewSignal("")
	}
	if open == nil {
		open = ui.NewSignal(false)
	}

	var acKind ui.AutoComplete
	var inlinePreview, disableFiltering bool
	switch cfg.Mode {
	case AutocompleteBoth:
		acKind = ui.AutoCompleteBoth
		inlinePreview = true
	case AutocompleteInline:
		acKind = ui.AutoCompleteInline
		inlinePreview = true
		disableFiltering = true
	case AutocompleteNone:
		acKind = ui.AutoCompleteNone
		disableFiltering = true
	default:
		acKind = ui.AutoCompleteList
	}

	ac := &AutocompleteParts[T]{opts: cfg}
	sc := suggestConfig[T]{
		autoHighlight:         cfg.AutoHighlight,
		loopFocus:             cfg.LoopFocus,
		openOnClick:           cfg.OpenOnInputClick,
		disableHoverHighlight: cfg.DisableHoverHighlight,
		keepHighlight:         cfg.KeepHighlight,
		disabled:              cfg.Disabled,
		readOnly:              cfg.ReadOnly,
		limit:                 cfg.Limit,
		filter:                cfg.Filter,
		externalFilter:        cfg.ExternalFilter,
		fuzzyOpts:             cfg.Fuzzy,
		autoComplete:          acKind,
		inlinePreview:         inlinePreview,
		disableFiltering:      disableFiltering,
		onChoose: func(_ T, label string) {
			ac.ps.baseQuery.Set(label)
			n := len([]rune(label))
			ac.ps.setTextQuiet(label, n, n)
			ac.ps.closeInternal()
		},
	}
	ac.ps = newPickerSuggest(value, open, sc)
	ac.Input = ac.ps.Input
	return ac
}

// Label returns a clickable label associated with Input via LabelledBy.
func (ac *AutocompleteParts[T]) Label(text string) ui.Element { return ac.ps.Label(text) }

// Trigger returns an unstyled toggle button that opens/closes the popup.
func (ac *AutocompleteParts[T]) Trigger(label string) ui.Element { return ac.ps.Trigger(label) }

// Clear returns an unstyled button that clears the input value and closes the popup.
func (ac *AutocompleteParts[T]) Clear(label string) ui.Element {
	btn := ui.ButtonBase().Label(label).Disabled(ac.opts.Disabled || ac.opts.ReadOnly)
	btn.OnClick(func() {
		if ac.opts.Disabled || ac.opts.ReadOnly {
			return
		}
		ac.ps.baseQuery.Set("")
		ac.ps.setTextQuiet("", 0, 0)
		ac.ps.closeInternal()
		ac.Input.SetChanged()
		btn.SetChanged()
	})
	return btn
}

// Popup builds the floating suggestion listbox anchored to Input while open.
func (ac *AutocompleteParts[T]) Popup(fn func(panel ui.Element), place ...ui.Placement) {
	ac.ps.Popup(fn, place...)
}

// Inline builds an always-mounted suggestion listbox in the current layout.
func (ac *AutocompleteParts[T]) Inline(fn func(panel ui.Element)) ui.Element {
	return ac.ps.Inline(fn)
}

// Filtered filters items against the active query (using mygostack/fuzzy by
// default in list/both modes, or passthrough in inline/none/ExternalFilter
// modes) and records keyboard navigation order.
func (ac *AutocompleteParts[T]) Filtered(items []T, label func(T) string) []FilteredItem[T] {
	return ac.ps.Filtered(items, label)
}

// Item creates an option element for value with accessible label.
func (ac *AutocompleteParts[T]) Item(value T, label string) SuggestOption {
	return ac.ps.item(value, label, nil)
}

// Empty renders fn while no suggestions are mounted, announcing to assistive tech.
func (ac *AutocompleteParts[T]) Empty(fn func()) { ac.ps.Empty(fn) }

// Status creates a RoleStatus live region inside the popup or inline panel.
func (ac *AutocompleteParts[T]) Status(fn func()) ui.Element { return ac.ps.Status(fn) }

// Group creates a labeled option group container.
func (ac *AutocompleteParts[T]) Group(label string) SuggestGroup[T] {
	return ac.ps.Group(label)
}

// GroupLabel creates an unstyled group heading text element.
func (ac *AutocompleteParts[T]) GroupLabel(text string) ui.Element { return ac.ps.GroupLabel(text) }

// Separator creates a RoleSeparator element between groups.
func (ac *AutocompleteParts[T]) Separator() ui.Element { return ac.ps.Separator() }

// Open reports reactively whether the popup is open.
func (ac *AutocompleteParts[T]) Open() bool { return ac.ps.Open() }

// SetOpen sets the popup open state.
func (ac *AutocompleteParts[T]) SetOpen(on bool) { ac.ps.SetOpen(on) }

// Close closes the popup (inline panels remain visible).
func (ac *AutocompleteParts[T]) Close() { ac.ps.Close() }

// Filtering reports reactively whether user typing is actively filtering items.
func (ac *AutocompleteParts[T]) Filtering() bool { return ac.ps.Filtering() }

// FilterQuery returns the active filter query (empty when not filtering).
func (ac *AutocompleteParts[T]) FilterQuery() string { return ac.ps.FilterQuery() }

// Highlighted returns the currently highlighted suggestion value and true, or
// zero and false when no suggestion is highlighted.
func (ac *AutocompleteParts[T]) Highlighted() (T, bool) { return ac.ps.Highlighted() }

// IsHighlighted reports reactively whether value is currently highlighted.
func (ac *AutocompleteParts[T]) IsHighlighted(value T) bool { return ac.ps.IsHighlighted(value) }
