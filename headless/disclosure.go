package headless

import "github.com/egoist/mygo/ui"

// Collapsible returns a disclosure trigger and a lazily mounted panel.
func Collapsible(open *ui.Signal[bool], label string) *ui.CollapsibleParts {
	parts := ui.CollapsibleBase(open)
	parts.Trigger.Label(label)
	return parts
}

// AccordionParts groups disclosures with arrow, Home and End navigation.
type AccordionParts[K comparable] struct {
	Root  ui.Element
	base  *ui.AccordionParts
	model ToggleSelection[K]
}

// Accordion takes a selection of open keys. Sync the model before use.
// Use selection.Single for exclusive panels, or Multiple for independent
// panels. Set DisallowEmpty to require an open panel.
func Accordion[K comparable](open ToggleSelection[K], label string) AccordionParts[K] {
	base := ui.AccordionBase()
	return AccordionParts[K]{base.Root.Label(label), base, open}
}

// Item makes a trigger in Root. Build its Panel after the trigger.
// The model owns expansion. MyGo needs a per-trigger signal for its
// disclosure role and panel lifetime, including external selection changes.
func (a AccordionParts[K]) Item(key K, label string) *ui.CollapsibleParts {
	if signals, ok := a.model.(ToggleSignals[K]); ok {
		parts := a.base.Item(signals(key))
		parts.Trigger.Label(label)
		return parts
	}
	selected := func() bool { return a.model.IsSelected(key) }
	open := ui.NewSignal(ui.Untrack(selected))
	ui.Watch(selected, func(next, _ bool) {
		open.Set(next)
	})
	parts := a.base.Item(open)
	bindToggle(parts.Trigger.Label(label), a.model, key)
	return parts
}

// TabParts pairs MyGo's tab list with panels outside the list.
type TabParts struct {
	*ui.TabsParts
	selected *ui.Signal[int]
}

// Tabs builds an automatically activated tab list, indexed from zero.
func Tabs(selected *ui.Signal[int], label string) TabParts {
	parts := ui.TabsBase(selected)
	parts.List.Label(label)
	return TabParts{parts, selected}
}

// Panel keeps its children mounted while inactive, preserving local state.
// Pass the matching Tab and its position in List.
func (t TabParts) Panel(index int, tab ui.Element, label string) ui.Element {
	// LabelledBy would replace the tab’s own activation handler.
	panel := ui.Column().Role(ui.RoleTabPanel).Label(label).
		Hidden(func() bool { return t.selected.Get() != index })
	tab.Controls(panel)
	return panel
}
