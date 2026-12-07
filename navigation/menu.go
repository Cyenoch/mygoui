package navigation

import (
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuSelection is how a menu tracks checked items.
type MenuSelection uint8

const (
	MenuSelectNone MenuSelection = iota
	MenuSelectSingle
	MenuSelectMultiple
)

// MenuItemVariant is a menu item's emphasis.
type MenuItemVariant uint8

const (
	MenuItemDefault MenuItemVariant = iota
	MenuItemDanger
)

// MenuItemOptions configures one menu row. Key identifies it in a selection;
// it defaults to Label. Submenu turns the row into a submenu trigger opening
// the given items to the side. Separator renders a rule and ignores the rest.
//
// Accelerator is the item's key chord, shown in the platform's glyphs where
// Shortcut is empty. A Menubar also registers it for the window, so it
// activates the item without the menu open; use ui.Cmd for the platform's
// command key. Elsewhere it only labels the row.
type MenuItemOptions struct {
	Key         string
	Label       string
	Description string
	Shortcut    string
	Accelerator form.Hotkey
	Icon        *ui.SVG
	Variant     MenuItemVariant
	Disabled    bool
	Separator   bool
	Checked     bool
	// Checkable makes the row a check box that is off while Checked is
	// false, in a menu without a selection mode.
	Checkable bool
	Submenu   []MenuItemOptions
	OnSelect  func()
	// inset keeps a plain row's label in line with the check boxes around it.
	inset bool
}

// MenuSectionOptions configures a group of menu items with an optional
// heading. Key keeps the group stable when headings are absent.
type MenuSectionOptions struct {
	Key   string
	Title string
	Items []MenuItemOptions
}

// MenuOptions configures menu contents. Selected is caller-owned and holds
// the keys of checked items; nil keeps it internally. OnSelect receives the
// key of an activated item, in addition to its own callback.
type MenuOptions struct {
	Label        string
	Selection    MenuSelection
	Selected     *ui.Signal[[]string]
	Sections     []MenuSectionOptions
	SectionsFunc func() []MenuSectionOptions
	OnSelect     func(key string)
}

func menuSections(o MenuOptions) []MenuSectionOptions {
	if o.SectionsFunc != nil {
		return o.SectionsFunc()
	}
	return o.Sections
}

// menuScope is the selection and closing state a menu shares with its items.
type menuScope struct {
	selection  MenuSelection
	selected   *ui.Signal[[]string]
	onSelect   func(string)
	close      *ui.Signal[bool]
	focusFirst bool
	focusLast  bool
	list       *menuList
	keyed      *ui.Signal[bool]
	ahead      *menuAhead
}

// menuExtra carries wiring that only a root (Dropdown, Popover or SubMenu) has.
type menuExtra struct {
	close      *ui.Signal[bool]
	focusFirst bool
	focusLast  bool
}

// Menu builds a menu: a vertical stack of sections and items with Arrow, Home
// and End moving focus, Enter and Space activating, and checked semantics for
// single or multiple selection. It is the panel content of Dropdown, and can
// stand alone when a caller anchors it.
func Menu(o MenuOptions) ui.Element {
	return buildMenu(o, menuExtra{}, nil)
}

func buildMenu(o MenuOptions, extra menuExtra, parent *menuScope) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true),
		s.Gap(scale(theme.Space(1))), s.Padding(scale(theme.Space(1))), s.Overflow(s.Clip),
	).Role(ui.RoleMenu).FocusGroup(ui.Vertical)
	if o.Label != "" {
		root.Label(o.Label)
	}
	sc := newMenuScope(o, extra, parent)
	if sc.selection != MenuSelectNone && sc.selected == nil {
		sc.selected = ui.NewSignalFunc[[]string](nil, slices.Equal[[]string])
	}
	sc.ahead = &menuAhead{}
	root.Children(func() {
		for _, section := range menuSections(o) {
			buildMenuSection(section, sc)
		}
	})
	if len(sc.ahead.items) > 0 {
		switch {
		case extra.focusLast:
			sc.ahead.items[len(sc.ahead.items)-1].AutoFocus()
		case extra.focusFirst:
			sc.ahead.items[0].AutoFocus()
		}
	}
	return root
}

// newMenuScope resolves a menu's selection and closing wiring, inheriting
// what a submenu leaves unset from its parent. A selection kept internally
// is left nil for the caller to place.
func newMenuScope(o MenuOptions, extra menuExtra, parent *menuScope) *menuScope {
	sc := &menuScope{
		selection:  o.Selection,
		selected:   o.Selected,
		onSelect:   o.OnSelect,
		close:      extra.close,
		focusFirst: extra.focusFirst,
		focusLast:  extra.focusLast,
	}
	if parent != nil {
		if sc.selection == MenuSelectNone {
			sc.selection = parent.selection
		}
		if sc.selected == nil {
			sc.selected = parent.selected
		}
		if sc.onSelect == nil {
			sc.onSelect = parent.onSelect
		}
		if sc.close == nil {
			sc.close = parent.close
		}
		sc.keyed = parent.keyed
	}
	return sc
}

// buildMenuSection builds a titled group of menu items.
func buildMenuSection(o MenuSectionOptions, sc *menuScope) ui.Element {
	section := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(0)).Role(ui.RoleGroup)
	if o.Key != "" {
		section.Key(o.Key)
	}
	if o.Title != "" {
		section.Label(o.Title)
	}
	section.Children(func() {
		if o.Title != "" {
			buildMenuHeading(o.Title)
		}
		for i := range o.Items {
			buildMenuItem(o.Items[i], sc, i)
		}
	})
	return section
}

// buildMenuHeading builds a section's title row.
func buildMenuHeading(title string) ui.Element {
	c := ui.Current()
	heading := ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true),
		s.Padding(scale(theme.Space(1.5)), scale(theme.Space(2)), scale(theme.Space(1)), scale(theme.Space(2))),
	).Role(ui.RoleText)
	heading.Children(func() {
		style.Text(ui.Text(title), theme.XS()).Style(
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
			s.FontWeight(theme.WeightMedium),
			s.SingleLine(true),
		)
	})
	return heading
}

// buildMenuItem builds one focusable row.
func buildMenuItem(o MenuItemOptions, sc *menuScope, rowIdx int) ui.Element {
	c := ui.Current()
	if o.Separator {
		sep := ui.Box().Style(s.Width(s.Fill), s.NoShrink(true), s.Height(hairline)).Role(ui.RoleNone)
		sep.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + r.W*0.03, Y: r.Y, W: r.W * 0.94, H: r.H}, theme.ColorsFor(c).Separator, 2)
		})
		return sep
	}
	key := o.Key
	if key == "" {
		key = o.Label
	}
	role := ui.RoleMenuItem
	switch {
	case sc.selection == MenuSelectSingle:
		role = ui.RoleMenuItemRadio
	case sc.selection == MenuSelectMultiple:
		role = ui.RoleMenuItemCheckBox
	case o.Checked || o.Checkable:
		role = ui.RoleMenuItemCheckBox
	}
	isChecked := func() bool {
		if sc.selection != MenuSelectNone && sc.selected != nil {
			return containsKey(sc.selected.Get(), key)
		}
		return o.Checked
	}
	hasIndicator := sc.selection != MenuSelectNone || o.Checked || o.Checkable
	hasSubmenu := len(o.Submenu) > 0
	radius := theme.RadiusScale().SM

	padStart, padEnd := scale(theme.Space(2)), scale(theme.Space(2))
	if hasIndicator || o.inset {
		padStart = scale(28)
		if hasSubmenu {
			padStart = scale(theme.Space(2))
			padEnd = scale(28)
		}
	}
	fgColor := func() s.Color {
		t := theme.ColorsFor(c)
		if o.Variant == MenuItemDanger {
			return t.DestructiveForeground
		}
		return t.Foreground
	}
	indicatorColor := func() s.Color {
		t := theme.ColorsFor(c)
		if o.Variant == MenuItemDanger {
			return t.DestructiveForeground
		}
		return t.Muted
	}

	el := ui.ButtonBase().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start),
		s.Gap(scale(theme.Space(2))),
		s.Padding(scale(theme.Space(1)), padEnd, scale(theme.Space(1)), padStart),
		s.MinHeight(scale(28)), s.Radius(radius), s.Cursor(s.CursorPointer),
		s.TextColor(fgColor),
	).FocusRing(true).Role(role).Label(o.Label).Checked(isChecked)
	if o.Key != "" {
		el.Key(o.Key)
	}
	if o.Description != "" {
		el.Description(o.Description)
	}
	el.Style(
		s.Radius(radius),
		style.DynamicBackgroundAttr(func() (s.Color, s.Color, s.Color) {
			ac := theme.ColorsFor(c).Accent
			return s.Transparent, ac, ac
		}),
	)

	var subOpen *ui.Signal[bool]
	if hasSubmenu {
		subOpen = ui.NewSignal(false)
		el.Expanded(subOpen)
		el.OnClick(func() { subOpen.Set(!subOpen.Peek()) })
		el.OnShortcut(0, ui.KeyRight, func() { subOpen.Set(true) })
	} else {
		el.OnClick(func() { activateMenuItem(sc, true, key, o) })
	}
	if sc.ahead != nil && !o.Disabled {
		sc.ahead.addShort(c, o.Label, el)
	}

	if hasIndicator || sc.keyed != nil {
		var shown *ui.Animated
		if hasIndicator {
			shown = motion.Progress(isChecked)
		}
		pressed := ui.NewSignal(false)
		if sc.keyed != nil {
			el.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					pressed.Set(true)
					sc.keyed.Set(false)
				case ui.PointerRelease, ui.PointerCancel:
					pressed.Set(false)
				}
			})
		}
		glyph := &ui.Path{}
		iconSize := scale(theme.IconMD)
		ui.Effect(func() {
			if shown != nil {
				_ = shown.Get()
			}
			if sc.keyed != nil {
				_ = sc.keyed.Get()
				_ = el.Focused()
				_ = el.FocusVisible()
			}
			_ = theme.ColorsFor(c)
			el.Repaint()
		})
		el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if sc.keyed != nil && sc.keyed.Peek() && el.Focused() && !el.FocusVisible() && !pressed.Peek() {
				defer p.FocusRing(r, radius)
			}
			if !hasIndicator || shown == nil {
				return
			}
			sh := shown.Peek()
			if sh <= 0.001 {
				return
			}
			start := r.X + scale(theme.Space(2))
			end := r.X + r.W - scale(theme.Space(2)) - iconSize
			if c.Direction() == ui.RightToLeft {
				start, end = end, start
			}
			x := start
			if hasSubmenu {
				x = end
			}
			box := ui.Rect{X: x, Y: r.Y + (r.H-iconSize)/2, W: iconSize, H: iconSize}
			drawCheck(p, glyph, box, sh, isChecked(), 1.5, indicatorColor())
		})
	}
	_ = rowIdx

	el.Children(func() {
		if o.Icon != nil {
			ui.Icon(o.Icon).Style(s.Width(scale(theme.IconMD)), s.Height(scale(theme.IconMD)), s.NoShrink(true))
		}
		text := ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(0))
		text.Children(func() {
			style.Text(ui.Text(o.Label), theme.SM()).Style(s.TextColor(fgColor), s.SingleLine(true))
			if o.Description != "" {
				style.Text(ui.Text(o.Description), theme.XS()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }), s.SingleLine(true),
				)
			}
		})
		if shortcut := menuItemShortcut(o); shortcut != "" {
			style.Text(ui.Text(shortcut), theme.SM()).Style(
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
				s.FontWeight(theme.WeightMedium), s.Shrink(0),
			)
		}
		if hasSubmenu {
			chev := ui.Box().Style(s.Width(scale(theme.IconSM)), s.Height(scale(theme.IconSM)), s.NoShrink(true))
			glyph := &ui.Path{}
			chev.Draw(func(p *ui.Painter, r ui.Rect) {
				angle := float32(0)
				if c.Direction() == ui.RightToLeft {
					angle = 180
				}
				drawChevron(p, glyph, r, angle, 1.5, theme.ColorsFor(c).Muted)
			})
		}
	})
	el = style.Disabled(el, o.Disabled)
	if hasSubmenu {
		SubMenu(el, SubMenuOptions{Open: subOpen, Items: o.Submenu, Label: o.Label, parent: sc})
	}
	return el
}

// menuItemShortcut is the text at a row's end: its Shortcut, or the glyphs of
// its Accelerator.
func menuItemShortcut(o MenuItemOptions) string {
	if o.Shortcut != "" {
		return o.Shortcut
	}
	keys := o.Accelerator.Keys()
	if ui.Cmd == ui.Super {
		return strings.Join(keys, "")
	}
	return strings.Join(keys, "+")
}

// activateMenuItem applies a menu item's selection, callbacks and close.
func activateMenuItem(sc *menuScope, inMenu bool, key string, o MenuItemOptions) {
	if inMenu && sc.selection != MenuSelectNone && sc.selected != nil {
		cur := sc.selected.Peek()
		switch sc.selection {
		case MenuSelectSingle:
			sc.selected.Set([]string{key})
		case MenuSelectMultiple:
			if containsKey(cur, key) {
				sc.selected.Set(removeKeyCopy(cur, key))
			} else {
				sc.selected.Set(append(slices.Clone(cur), key))
			}
		}
	}
	if o.OnSelect != nil {
		o.OnSelect()
	}
	if inMenu {
		if sc.onSelect != nil {
			sc.onSelect(key)
		}
		if sc.close != nil {
			sc.close.Set(false)
		}
	}
}

// SubMenuOptions configures a submenu panel. Open is the caller-owned (or
// item-owned) expansion; nil renders nothing.
type SubMenuOptions struct {
	Open  *ui.Signal[bool]
	Items []MenuItemOptions
	Label string

	parent *menuScope
}

// SubMenu builds the panel of a submenu beside anchor while Open is true.
// Escape or Left closes it; activating an item closes the enclosing dropdown.
func SubMenu(anchor ui.Element, o SubMenuOptions) ui.Element {
	if o.Open == nil {
		return ui.Element{}
	}
	radius := theme.RadiusScale().LG
	var out ui.Element
	ui.PopoverBase(anchor, o.Open, func(p ui.Element) {
		out = p
		p.Style(
			s.MinWidth(scale(128)), s.MaxWidth(scale(360)), s.Padding(0), s.Overflow(s.Clip),
		)
		anchored.Surface(p, radius)
		ml := newMenuList()
		buildMenuPanel(MenuOptions{Label: o.Label, Sections: []MenuSectionOptions{{Items: o.Items}}},
			menuExtra{focusFirst: true}, o.parent, ml, scale(360)).
			Style(s.MaxHeight(scale(360)), s.MinWidth(0), s.NoShrink(true))
		p.OnShortcut(0, ui.KeyLeft, func() { o.Open.Set(false) })
	}, anchored.Placement(mygoui.Placement{
		Side: mygoui.SideRight, Align: mygoui.AlignStart, Offset: scale(theme.Space(1)),
	}, mygoui.SideRight))
	return out
}

// DropdownOptions configures a drop-down menu. Open is caller-owned; nil keeps
// it internally. Label is both the trigger text and its accessible name.
type DropdownOptions struct {
	Open         *ui.Signal[bool]
	Label        string
	Icon         *ui.SVG
	Disabled     bool
	DisabledFunc func() bool
	Placement    mygoui.Placement
	Menu         MenuOptions
	// Flyout opens the menu as a native flyout of the host's window. A menu
	// with submenus stays in the window, where its submenus have room.
	Flyout *mygoui.FlyoutHost
}

// hasSubmenu reports whether any item of o opens a submenu.
func hasSubmenu(o MenuOptions) bool {
	for _, section := range menuSections(o) {
		for _, item := range section.Items {
			if len(item.Submenu) > 0 {
				return true
			}
		}
	}
	return false
}

// Dropdown builds a menu button and its anchored menu panel. Click, Enter,
// Space or Down opens it at its first item, Up at its last; a press outside
// or Escape closes it; choosing an item closes it and reports the item.
// Choosing or Escape returns the focus to the button.
func Dropdown(o DropdownOptions) ui.Element {
	open := o.Open
	if open == nil {
		open = ui.NewSignal(false)
	}
	isDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	var trigger ui.Element
	trigger = mygoui.Button(mygoui.ButtonOptions{
		Label:        o.Label,
		Icon:         o.Icon,
		EndIcon:      lucide.ChevronDown(),
		Variant:      mygoui.ButtonSecondary,
		Disabled:     o.Disabled,
		DisabledFunc: o.DisabledFunc,
		Ref:          &trigger,
		OnClick: func() {
			if !isDisabled() {
				open.Set(!open.Peek())
			}
		},
	})
	trigger.Role(ui.RoleMenuButton).Expanded(open)

	host := o.Flyout
	if hasSubmenu(o.Menu) {
		host = nil // a fitted flyout would clip its submenus
	}
	if anchored.Flyout(host, trigger, open, anchored.FlyoutSpec{
		Placement: o.Placement, Fallback: mygoui.SideBottom, Label: o.Menu.Label,
		MinWidth: scale(128), MaxWidth: scale(320), MaxHeight: scale(420),
		Body: func() {
			ml := newMenuList()
			buildMenuPanel(o.Menu, menuExtra{close: open, focusFirst: true}, nil, ml, scale(320)).
				Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
		},
	}) {
		return trigger
	}
	menuPopover(trigger, open, o.Menu, o.Placement, true)
	return trigger
}

func containsKey(keys []string, key string) bool {
	return slices.Contains(keys, key)
}

func removeKeyCopy(keys []string, key string) []string {
	out := slices.Clone(keys)
	return slices.DeleteFunc(out, func(k string) bool { return k == key })
}
