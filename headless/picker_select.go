package headless

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectParts holds the composable elements of a headless [Select] or
// [SelectMultiple], reusing MyGo's pinned ui.SelectBaseOpen and
// ui.SelectBaseMultiple.
type SelectParts[T comparable] struct {
	Trigger ui.Element

	base     *ui.SelectParts[T]
	selected *ui.Signal[T]
	many     *ui.Signal[[]T]
	open     *ui.Signal[bool]
}

// Select builds an unstyled single-selection dropdown backed by external
// selected and open signals via ui.SelectBaseOpen. If open is nil, a local
// signal is created.
func Select[T comparable](selected *ui.Signal[T], open *ui.Signal[bool]) *SelectParts[T] {
	if open == nil {
		open = ui.NewSignal(false)
	}
	base := ui.SelectBaseOpen(selected, open)
	return &SelectParts[T]{
		Trigger:  base.Trigger,
		base:     base,
		selected: selected,
		open:     open,
	}
}

// SelectMultiple builds an unstyled multi-selection dropdown backed by an
// external selected slice signal via ui.SelectBaseMultiple.
//
// Note: pinned MyGo beta.14 does not provide SelectBaseMultipleOpen, so
// SelectMultiple cannot bind an external open signal without reimplementing
// popupBase. Use [SelectParts.Open] and [SelectParts.Close] instead.
func SelectMultiple[T comparable](selected *ui.Signal[[]T]) *SelectParts[T] {
	base := ui.SelectBaseMultiple(selected)
	return &SelectParts[T]{
		Trigger: base.Trigger,
		base:    base,
		many:    selected,
	}
}

// Label returns a clickable label associated with Trigger via LabelledBy.
func (sp *SelectParts[T]) Label(text string) ui.Element {
	lbl := ui.Text(text)
	sp.Trigger.LabelledBy(lbl)
	lbl.OnClick(func() {
		sp.Trigger.Focus()
	})
	return lbl
}

// Value renders the formatted selected value for a single-select control, or
// placeholder when the selected value equals the zero value of T.
func (sp *SelectParts[T]) Value(format func(T) string, placeholder string) ui.Element {
	var zero T
	return ui.Text(func() string {
		if sp.selected == nil {
			return placeholder
		}
		v := sp.selected.Get()
		if v == zero {
			return placeholder
		}
		if format != nil {
			return format(v)
		}
		return placeholder
	})
}

// ValueMany renders the formatted selected values for a multi-select control,
// or placeholder when no values are selected.
func (sp *SelectParts[T]) ValueMany(format func([]T) string, placeholder string) ui.Element {
	return ui.Text(func() string {
		if sp.many == nil {
			return placeholder
		}
		vals := sp.many.Get()
		if len(vals) == 0 {
			return placeholder
		}
		if format != nil {
			return format(vals)
		}
		return placeholder
	})
}

// Clear returns an unstyled button that resets the selection to zero (single)
// or empty (multiple) and notifies OnChange observers on Trigger.
func (sp *SelectParts[T]) Clear(label string, zero ...T) ui.Element {
	btn := ui.ButtonBase().Label(label)
	var z T
	if len(zero) > 0 {
		z = zero[0]
	}
	btn.OnClick(func() {
		if sp.many != nil {
			if len(sp.many.Peek()) > 0 {
				sp.many.Set(nil)
				sp.Trigger.SetChanged()
				btn.SetChanged()
			}
			return
		}
		if sp.selected != nil && sp.selected.Peek() != z {
			sp.selected.Set(z)
			sp.Trigger.SetChanged()
			btn.SetChanged()
		}
	})
	return btn
}

// Popup builds the option panel while open, delegating directly to MyGo's
// SelectParts.Popup.
func (sp *SelectParts[T]) Popup(fn func(panel ui.Element), place ...ui.Placement) {
	sp.base.Popup(fn, place...)
}

// Group creates a labeled option group container inside Popup.
func (sp *SelectParts[T]) Group(label string, fn func(group ui.Element)) ui.Element {
	grp := ui.Column().Role(ui.RoleGroup).Label(label).BaseStyle(s.Gap(0))
	grp.Children(func() {
		fn(grp)
	})
	return grp
}

// GroupLabel creates an unstyled group heading text element.
func (sp *SelectParts[T]) GroupLabel(text string) ui.Element {
	return ui.Text(text)
}

// Separator creates a RoleSeparator element between option groups.
func (sp *SelectParts[T]) Separator() ui.Element {
	return ui.Box().Role(ui.RoleSeparator)
}

// Item returns an option element for value with accessible name label,
// delegating directly to MyGo's SelectParts.Item.
func (sp *SelectParts[T]) Item(value T, label string) ui.Element {
	return sp.base.Item(value).Label(label)
}

// ItemIndicator renders fn only while value is selected.
func (sp *SelectParts[T]) ItemIndicator(value T, fn func()) {
	ui.Show(func() bool { return sp.IsSelected(value) }, fn)
}

// IsSelected reports reactively whether value is currently selected.
func (sp *SelectParts[T]) IsSelected(value T) bool {
	if sp.many != nil {
		return slices.Contains(sp.many.Get(), value)
	}
	if sp.selected == nil {
		return false
	}
	return sp.selected.Get() == value
}

// Open reports reactively whether the popup is open.
func (sp *SelectParts[T]) Open() bool { return sp.base.Open() }

// Close closes the popup.
func (sp *SelectParts[T]) Close() { sp.base.Close() }

// SetOpen opens or closes the popup when backed by an external open signal
// ([Select]). For [SelectMultiple], SetOpen(false) closes the popup and
// SetOpen(true) is a no-op because pinned ui.SelectBaseMultiple owns its open
// signal internally.
func (sp *SelectParts[T]) SetOpen(on bool) {
	if sp.open != nil {
		sp.open.Set(on)
		return
	}
	if !on {
		sp.base.Close()
	}
}
