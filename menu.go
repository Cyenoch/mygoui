package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type DropdownOptions struct {
	Trigger ButtonOptions
	Menu    ui.PopoverMenuButtonOptions
}

type SplitButtonOptions struct {
	Primary                        bool
	ArrowLabel                     string
	Style, ButtonStyle, ArrowStyle []style.Attr
	Menu                           ui.PopoverMenuButtonOptions
}

var (
	menuPanel     = style.Of(style.Radius(12), style.Padding(4))
	menuRow       = style.Of(style.Radius(8), style.Padding(7, 10))
	menuSeparator = style.Margin(4, 8)
)

func withChevron(override Override) Override {
	if override.Trailing == nil {
		override.Trailing = func() { ui.Icon(lucide.ChevronDown()).BaseStyle(style.Size(15), style.NoShrink(true)) }
	}
	return override
}

func menuButton(trigger ui.Element, build func(*ui.Menu), options ui.PopoverMenuButtonOptions) ui.Element {
	options.Panel = style.Of(menuPanel, options.Panel)
	options.Item = style.Of(menuRow, options.Item)
	options.Separator = style.Of(menuSeparator, options.Separator)
	return trigger.PopoverMenuButton(build, options)
}

// DropdownMenu opens an in-window menu. Override.Trailing replaces the chevron.
func DropdownMenu[Label ui.StringValue](label Label, build func(*ui.Menu), options DropdownOptions) ui.Element {
	options.Trigger.Override = withChevron(options.Trigger.Override)
	return menuButton(buildButton(label, options.Trigger, false), build, options.Menu)
}

// ContextMenu honors MyGo's menu presentation. System menus ignore drawn styles.
func ContextMenu(target ui.Element, build func(*ui.Menu)) ui.Element {
	return target.ContextMenu(func(menu *ui.Menu) {
		menu.Style(menuPanel).ItemStyle(menuRow).SeparatorStyle(menuSeparator)
		build(menu)
	})
}

// SplitButton keeps MyGo's joined segments, labels and keyboard navigation.
// Disable Group for both segments or Button for the main action alone.
func SplitButton(label string, action func(), build func(*ui.Menu), options SplitButtonOptions) ui.SplitButtonParts {
	makeParts := ui.SplitButton
	if options.Primary {
		makeParts = ui.PrimarySplitButton
	}
	parts := makeParts(label)
	parts.Group.Style(options.Style...)
	parts.Button.Style(options.ButtonStyle...).OnClick(action)
	menuButton(namedControl(parts.Arrow, options.ArrowLabel, options.ArrowStyle), build, options.Menu)
	return parts
}

// MenuCheckbox toggles checked on selection. OnClick replaces that binding.
func MenuCheckbox(menu *ui.Menu, label string, checked *ui.Signal[bool]) *ui.MenuItem {
	return menu.Item(label).Checked(checked.Get()).OnClick(func() { checked.Set(!checked.Peek()) })
}

// MenuRadio writes value to selected when chosen. OnClick replaces that binding.
func MenuRadio[Value comparable](menu *ui.Menu, label string, selected *ui.Signal[Value], value Value) *ui.MenuItem {
	return menu.Item(label).Radio(selected.Get() == value).OnClick(func() { selected.Set(value) })
}
