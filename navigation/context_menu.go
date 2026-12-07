package navigation

import (
	"slices"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMenu attaches a native context menu to anchor. MyGo positions it at
// the secondary click and also opens it with the platform menu key or
// Shift+F10. The operating system owns its appearance and submenu placement.
func ContextMenu(anchor ui.Element, o MenuOptions) ui.Element {
	return anchor.ContextMenu(contextMenuBuilder(o, false))
}

// PopoverMenu attaches a context menu drawn inside the window using the current
// MyGo theme and the library's panel and item radii. It uses the same
// secondary-click and keyboard triggers as ContextMenu, with native focus
// restoration, type-ahead and submenu navigation. Attach only one context menu
// to an anchor. Both support actions, selection, disabled items, separators,
// submenus, descriptions, typed accelerators and danger items; PopoverMenu also
// draws custom shortcut strings. Section headings and item icons are not shown.
func PopoverMenu(anchor ui.Element, o MenuOptions) ui.Element {
	return anchor.PopoverMenu(contextMenuBuilder(o, true))
}

func contextMenuBuilder(o MenuOptions, styled bool) func(*ui.Menu) {
	if o.Selection != MenuSelectNone && o.Selected == nil {
		o.Selected = ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	}
	return func(m *ui.Menu) {
		if styled {
			m.Style(s.Radius(theme.RadiusScale().LG))
		}
		sc := &menuScope{selection: o.Selection, selected: o.Selected, onSelect: o.OnSelect}
		for _, section := range o.Sections {
			contextMenuItems(m, section.Items, sc)
		}
	}
}

func contextMenuItems(m *ui.Menu, items []MenuItemOptions, sc *menuScope) {
	for _, item := range items {
		if item.Separator {
			m.Separator()
			continue
		}
		if len(item.Submenu) != 0 {
			sub := item
			m.Submenu(sub.Label, func(sm *ui.Menu) {
				contextMenuItems(sm, sub.Submenu, sc)
			}).Disabled(sub.Disabled)
			continue
		}
		it := item
		key := it.Key
		if key == "" {
			key = it.Label
		}
		checked := it.Checked
		if sc.selection != MenuSelectNone && sc.selected != nil {
			checked = containsKey(sc.selected.Peek(), key)
		}
		entry := m.Item(it.Label).Disabled(it.Disabled)
		if it.Key != "" {
			entry.ID(it.Key)
		}
		if it.Description != "" {
			entry.Subtitle(it.Description)
		}
		switch {
		case it.Shortcut != "":
			entry.Trailing(it.Shortcut)
		case it.Accelerator.Key != 0:
			entry.Shortcut(it.Accelerator.Mods, it.Accelerator.Key)
		}
		if it.Variant == MenuItemDanger {
			entry.Danger()
		}
		switch {
		case sc.selection == MenuSelectSingle:
			entry.Radio(checked)
		case sc.selection == MenuSelectMultiple || it.Checked || it.Checkable:
			entry.Checked(checked)
		}
		entry.OnClick(func() {
			activateMenuItem(sc, true, key, it)
		})
	}
}
