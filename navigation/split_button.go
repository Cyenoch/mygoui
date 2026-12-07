package navigation

import (
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitButtonOptions configures a split button. Label names the action
// segment; MenuLabel names the arrow segment and defaults to the library's
// "More". Open is caller-owned; nil keeps it internally. Disabled stops the
// whole control, ActionDisabled the action alone, leaving the menu.
type SplitButtonOptions struct {
	Label              string
	Icon               *ui.SVG
	Variant            mygoui.ButtonVariant
	Size               theme.ButtonSize
	Disabled           bool
	DisabledFunc       func() bool
	ActionDisabled     bool
	ActionDisabledFunc func() bool
	// Loading marks the action in flight: it shows a spinner and takes no
	// press, while the menu stays usable.
	Loading     bool
	LoadingFunc func() bool
	OnClick     func()
	MenuLabel   string
	Open        *ui.Signal[bool]
	Menu        MenuOptions
	// Selected is caller-owned: the key of the alternative chosen last. The
	// menu marks it, and choosing an item writes its key; the caller makes
	// that alternative the action. It replaces Menu's own selection.
	Selected  *ui.Signal[string]
	Placement mygoui.Placement
}

// SplitButton builds an action joined to an arrow that opens a menu of
// alternatives, as Save beside Save As. The two segments are buttons of one
// joined group in the same variant and size; each takes the focus on its
// own. Down on the arrow opens the menu at its first item, Up at its last.
// Choosing an item, Escape or a press outside closes the menu; choosing or
// Escape returns the focus to the arrow.
func SplitButton(o SplitButtonOptions) ui.Element {
	root := ui.Row().Style(s.NoShrink(true), s.MinWidth(0), s.AlignSelf(s.Start)).Role(ui.RoleGroup).Label(o.Label)
	open := o.Open
	if open == nil {
		open = ui.NewSignal(false)
	}
	menuLabel := o.MenuLabel
	if menuLabel == "" {
		menuLabel = locale.M().More
	}
	placement := o.Placement
	if placement == (mygoui.Placement{}) {
		placement.Align = mygoui.AlignEnd
	}
	menu := o.Menu
	if o.Selected != nil {
		chosen := ui.NewSignalFunc([]string{o.Selected.Peek()}, slices.Equal[[]string])
		ui.Watch(o.Selected.Get, func(k, _ string) {
			cur := chosen.Peek()
			if len(cur) != 1 || cur[0] != k {
				chosen.Set([]string{k})
			}
		})
		menu.Selection, menu.Selected = MenuSelectSingle, chosen
		onSelect := o.Menu.OnSelect
		menu.OnSelect = func(key string) {
			o.Selected.Set(key)
			if onSelect != nil {
				onSelect(key)
			}
		}
	}
	actionDisabled := func() bool {
		if o.DisabledFunc != nil && o.DisabledFunc() {
			return true
		}
		if o.Disabled {
			return true
		}
		if o.ActionDisabledFunc != nil {
			return o.ActionDisabledFunc()
		}
		return o.ActionDisabled
	}
	var arrow ui.Element
	root.Children(func() {
		mygoui.ButtonGroup(mygoui.ButtonGroupOptions{Separators: true},
			mygoui.ButtonOptions{
				Label: o.Label, Icon: o.Icon, Variant: o.Variant, Size: o.Size,
				Loading: o.Loading, LoadingFunc: o.LoadingFunc,
				Disabled:     o.Disabled || o.ActionDisabled,
				DisabledFunc: actionDisabled,
				OnClick:      o.OnClick,
			},
			mygoui.ButtonOptions{
				Label: menuLabel, Icon: lucide.ChevronDown(), IconOnly: true,
				Variant: o.Variant, Size: o.Size,
				Disabled: o.Disabled, DisabledFunc: o.DisabledFunc,
				Ref:     &arrow,
				OnClick: func() { open.Set(!open.Peek()) },
			})
		if arrow.Valid() {
			arrow.Role(ui.RoleMenuButton).Expanded(open)
			menuPopover(arrow, open, menu, placement, true)
		}
	})
	return root
}
