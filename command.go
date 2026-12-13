package mygoui

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type CommandGroup struct {
	Label string
	Items []command.Item
}

// GroupCommands preserves catalog order and makes each group searchable.
// MyGo has no header slot, so the group appears in each result's detail.
func GroupCommands(groups ...CommandGroup) []command.Item {
	count := 0
	for _, group := range groups {
		count += len(group.Items)
	}
	items := make([]command.Item, 0, count)
	for _, group := range groups {
		for _, item := range group.Items {
			if group.Label != "" {
				if item.Detail != "" {
					item.Detail = " · " + item.Detail
				}
				item.Detail = group.Label + item.Detail
				item.Keywords = group.Label + " " + item.Keywords
			}
			items = append(items, item)
		}
	}
	return items
}

// CommandPalette binds Cmd/Ctrl+K for the component's lifetime. Configure
// labels and dimensions on state; MyGo owns the input and virtual rows.
func CommandPalette[Items ui.ListValue[command.Item]](state *command.State, items Items, choose func(string)) {
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { state.Open.Set(true) })
	command.Palette(state, items, choose)
}
