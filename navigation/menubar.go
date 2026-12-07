package navigation

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenubarMenuOptions is one top-level menu of a Menubar. Key identifies it
// in MenubarOptions.Open; it defaults to Label. Mnemonic is the letter of
// Alt+letter: it defaults to the first letter of Label that no menu before
// uses, and is underlined while Alt is held.
type MenubarMenuOptions struct {
	Key      string
	Label    string
	Mnemonic rune
	Disabled bool
	Menu     MenuOptions
}

func (m *MenubarMenuOptions) key() string {
	if m.Key != "" {
		return m.Key
	}
	return m.Label
}

// MenubarOptions configures a menu bar. Open is caller-owned and holds the
// key of the menu showing, empty for none; nil keeps it internally.
type MenubarOptions struct {
	Label string
	Open  *ui.Signal[string]
	Menus []MenubarMenuOptions
}

// mnemonicsOn is whether menus open by Alt+letter and Alt or F10 moves the
// focus to the bar: the convention of Windows and Linux, which macOS lacks.
var mnemonicsOn = ui.Cmd != ui.Super

// altTapLimit is how long Alt may be held and still count as a tap.
const altTapLimit = 600 * time.Millisecond

// menubarState is what the bar remembers across modifier/focus events.
type menubarState struct {
	keyboard *ui.Signal[bool]
	altDown  bool
	altUsed  bool
	altAt    time.Time
	triggers []ui.Element
	letters  []rune
}

// Menubar builds a horizontal application menu bar. The bar is one stop of
// Tab whose Left and Right move among the menu titles; a click, Enter, Space
// or Down opens a title's menu. While a menu shows, Left and Right switch to
// the neighbouring menu, moving the pointer over another title switches to
// it, and Escape closes the menu and gives the focus back to its title.
//
// The accelerators of the items work in the window while the bar is built,
// whether or not their menu shows. On Windows and Linux, F10 or a tap of Alt
// moves the focus to the bar and Alt with a menu's mnemonic opens it, its
// letter underlined while Alt is held; macOS has neither.
func Menubar(o MenubarOptions) ui.Element {
	c := ui.Current()
	root := ui.Row().Style(
		mygostyle.NoShrink(true), mygostyle.MinWidth(0),
		mygostyle.AlignSelf(mygostyle.Start), mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(scale(theme.Space(1))), mygostyle.Padding(scale(theme.Space(1))),
		mygostyle.Radius(theme.RadiusScale().LG),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Background }),
	).Role(ui.RoleMenuBar).FocusGroup(ui.Horizontal)
	if o.Label != "" {
		root.Label(o.Label)
	}
	open := o.Open
	if open == nil {
		open = ui.NewSignal("")
	}
	if cur := open.Peek(); cur != "" && !menubarOpens(o.Menus, cur) {
		open = ui.NewSignal("")
	}
	menubarAccelerators(o.Menus)
	st := &menubarState{
		keyboard: ui.NewSignal(false),
		triggers: make([]ui.Element, len(o.Menus)),
	}
	var letters []rune
	if mnemonicsOn {
		letters = menubarMnemonics(o.Menus)
		st.letters = letters
		menubarKeys(root, o, st, open, letters)
	}
	root.Children(func() {
		for i := range o.Menus {
			var letter rune
			if i < len(letters) {
				letter = letters[i]
			}
			buildMenubarMenu(o, i, open, st, letter)
		}
	})
	return root
}

// menubarKeys binds F10, Alt taps and Alt+letter, and follows how long Alt
// was held.
func menubarKeys(root ui.Element, o MenubarOptions, st *menubarState, open *ui.Signal[string], letters []rune) {
	c := ui.Current()
	focusBar := func() {
		st.keyboard.Set(true)
		for i, tr := range st.triggers {
			if !o.Menus[i].Disabled && tr.Valid() {
				tr.Focus()
				return
			}
		}
	}
	ui.Shortcut(0, ui.KeyF10, focusBar)
	for i, letter := range letters {
		if letter == 0 || o.Menus[i].Disabled {
			continue
		}
		key := o.Menus[i].key()
		ui.Shortcut(ui.Alt, letterKey(letter), func() {
			st.altUsed = true
			st.keyboard.Set(true)
			open.Set(key)
		})
	}
	ui.Watch(c.Modifiers, func(mods, _ ui.Modifiers) {
		alt := mods&ui.Alt != 0
		switch {
		case alt && !st.altDown:
			st.altDown, st.altUsed, st.altAt = true, mods != ui.Alt, c.Now()
		case alt && (len(c.KeysDown()) > 0 || mods != ui.Alt):
			st.altUsed = true
		case !alt && st.altDown:
			st.altDown = false
			if !st.altUsed && open.Peek() == "" && c.Now().Sub(st.altAt) < altTapLimit {
				focusBar()
			}
		}
		if alt {
			st.keyboard.Set(true)
		} else if st.keyboard.Peek() && open.Peek() == "" && !root.FocusWithin() {
			st.keyboard.Set(false)
		}
	})
	ui.Watch(func() bool {
		return c.Modifiers()&ui.Alt == 0 && open.Get() == "" && !root.FocusWithin()
	}, func(clear, _ bool) {
		if clear && st.keyboard.Peek() {
			st.keyboard.Set(false)
		}
	})
}

// menubarMnemonics returns the Alt+letter of each menu: its own Mnemonic, or
// the first letter of its label no earlier menu has, 0 for none.
func menubarMnemonics(menus []MenubarMenuOptions) []rune {
	letters := make([]rune, len(menus))
	taken := map[rune]bool{}
	for i := range menus {
		if r := unicode.ToLower(menus[i].Mnemonic); r != 0 {
			letters[i], taken[r] = r, true
		}
	}
	for i := range menus {
		if letters[i] != 0 {
			continue
		}
		for _, r := range menus[i].Label {
			if r = unicode.ToLower(r); r >= 'a' && r <= 'z' && !taken[r] {
				letters[i], taken[r] = r, true
				break
			}
		}
	}
	return letters
}

// letterKey is the key typing a lowercase ASCII letter, 0 for others.
func letterKey(r rune) ui.Key {
	if r < 'a' || r > 'z' {
		return ui.KeyUnknown
	}
	return ui.KeyA + ui.Key(r-'a')
}

// menubarAccelerators registers the accelerator of every enabled item of the
// enabled menus for the window.
func menubarAccelerators(menus []MenubarMenuOptions) {
	for i := range menus {
		if menus[i].Disabled {
			continue
		}
		m := menus[i].Menu
		sc := newMenuScope(m, menuExtra{}, nil)
		for _, section := range m.Sections {
			registerAccelerators(section.Items, sc)
		}
	}
}

func registerAccelerators(items []MenuItemOptions, sc *menuScope) {
	for _, item := range items {
		switch {
		case item.Separator || item.Disabled:
		case len(item.Submenu) > 0:
			registerAccelerators(item.Submenu, sc)
		case item.Accelerator.Key != ui.KeyUnknown:
			it := item
			key := it.Key
			if key == "" {
				key = it.Label
			}
			ui.Shortcut(it.Accelerator.Mods, it.Accelerator.Key, func() {
				activateMenuItem(sc, true, key, it)
			})
		}
	}
}

func buildMenubarMenu(o MenubarOptions, i int, open *ui.Signal[string], st *menubarState, mnemonic rune) {
	c := ui.Current()
	m := &o.Menus[i]
	key := m.key()
	radius := theme.RadiusScale().SM
	shownSig := ui.NewSignal(open.Peek() == key)
	suppressFocusReturn := false

	el := ui.ButtonBase().Style(
		mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
		mygostyle.Padding(scale(theme.Space(1)), scale(theme.Space(2))),
		mygostyle.MinHeight(scale(28)), mygostyle.Radius(radius),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
		mygostyle.Cursor(mygostyle.CursorPointer),
	).Key(key).FocusRing(true).Role(ui.RoleMenuItem).Label(m.Label).Expanded(shownSig)
	el = style.Disabled(el, m.Disabled)
	st.triggers[i] = el
	el.Style(
		mygostyle.Radius(radius),
		mygostyle.Overflow(mygostyle.Clip),
		style.DynamicBackgroundAttr(func() (mygostyle.Color, mygostyle.Color, mygostyle.Color) {
			ac := theme.ColorsFor(c).Accent
			bg := mygostyle.Transparent
			if shownSig.Get() {
				bg = ac
			}
			return bg, ac, ac
		}),
	)

	ui.Watch(open.Get, func(cur, _ string) {
		want := cur == key
		if shownSig.Peek() != want {
			shownSig.Set(want)
		}
	})
	ui.Watch(shownSig.Get, func(on, was bool) {
		if was && !on {
			if open.Peek() == key {
				open.Set("")
			}
			if !suppressFocusReturn && open.Peek() == "" && el.Valid() {
				el.Focus()
			}
			suppressFocusReturn = false
		}
	})

	if !m.Disabled {
		var over bool
		var lastX, lastY float32
		el.OnPointerMove(func(x, y float32) {
			moved := !over || x != lastX || y != lastY
			over, lastX, lastY = true, x, y
			if moved && open.Peek() != "" && open.Peek() != key {
				suppressFocusReturn = true
				open.Set(key)
			}
		})
		el.OnHover(func(in bool) {
			if !in {
				over = false
			}
		})
	}
	el.Children(func() { menubarTitleText(m.Label, mnemonic, func() bool { return mnemonicsOn && st.keyboard.Get() }) })

	toggle := func() {
		if m.Disabled {
			return
		}
		if open.Peek() == key {
			open.Set("")
		} else {
			open.Set(key)
		}
	}
	el.OnClick(toggle)
	el.OnShortcut(0, ui.KeyDown, func() {
		if !shownSig.Peek() {
			toggle()
		}
	})

	menuPopoverFunc(el, shownSig, func() MenuOptions { return m.Menu },
		mygoui.Placement{Align: mygoui.AlignStart}, false,
		func(outside bool) {
			if outside {
				suppressFocusReturn = true
			}
			if open.Peek() == key {
				open.Set("")
			}
			if !outside && !suppressFocusReturn && el.Valid() {
				el.Focus()
			}
		},
		nil,
		func(p ui.Element) {
			p.OnShortcut(0, ui.KeyRight, func() {
				next := menubarNeighbour(o.Menus, i, 1)
				if c.Direction() == ui.RightToLeft {
					next = menubarNeighbour(o.Menus, i, -1)
				}
				suppressFocusReturn = true
				open.Set(next)
			})
			p.OnShortcut(0, ui.KeyLeft, func() {
				prev := menubarNeighbour(o.Menus, i, -1)
				if c.Direction() == ui.RightToLeft {
					prev = menubarNeighbour(o.Menus, i, 1)
				}
				suppressFocusReturn = true
				open.Set(prev)
			})
			p.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0 && open.Peek() == key {
					suppressFocusReturn = true
					if el.Valid() {
						el.Focus()
					}
					open.Set("")
					return false
				}
				return false
			})
			for idx, letter := range st.letters {
				if letter == 0 || o.Menus[idx].Disabled {
					continue
				}
				targetKey := o.Menus[idx].key()
				p.OnShortcut(ui.Alt, letterKey(letter), func() {
					suppressFocusReturn = true
					open.Set(targetKey)
				})
			}
		},
	)
}

// menubarTitleText draws a title, with its mnemonic letter underlined while
// the keyboard is driving the bar.
func menubarTitleText(label string, mnemonic rune, underline func() bool) {
	text := func(s string) ui.Element {
		return style.Text(ui.Text(s), theme.SM()).Style(mygostyle.FontWeight(theme.WeightMedium), mygostyle.SingleLine(true))
	}
	at := strings.IndexFunc(label, func(r rune) bool { return unicode.ToLower(r) == mnemonic })
	if mnemonic == 0 || at < 0 {
		text(label)
		return
	}
	_, size := utf8.DecodeRuneInString(label[at:])
	ui.Row().Style(mygostyle.NoShrink(true)).Children(func() {
		if at > 0 {
			text(label[:at])
		}
		text(label[at : at+size]).Style(mygostyle.Underline(underline))
		if at+size < len(label) {
			text(label[at+size:])
		}
	})
}

// menubarOpens reports whether key names an enabled menu.
func menubarOpens(menus []MenubarMenuOptions, key string) bool {
	for i := range menus {
		if menus[i].key() == key {
			return !menus[i].Disabled
		}
	}
	return false
}

// menubarNeighbour returns the key of the next enabled menu from i in
// direction step, going round the ends.
func menubarNeighbour(menus []MenubarMenuOptions, i, step int) string {
	n := len(menus)
	for d := 1; d <= n; d++ {
		j := ((i+step*d)%n + n) % n
		if !menus[j].Disabled {
			return menus[j].key()
		}
	}
	return menus[i].key()
}

// menuPopover anchors menu to trigger while open is true.
func menuPopover(trigger ui.Element, open *ui.Signal[bool], menu MenuOptions, placement mygoui.Placement, menuButton bool) {
	menuPopoverFunc(trigger, open, func() MenuOptions { return menu }, placement, menuButton, nil, nil, nil)
}

func menuPopoverFunc(trigger ui.Element, open *ui.Signal[bool], menuFn func() MenuOptions, placement mygoui.Placement, menuButton bool, onDismiss func(outside bool), onFocusLeave func(), configurePanel func(ui.Element)) {
	fromEnd := false
	pressedOutside := false
	if menuButton {
		trigger.OnShortcut(0, ui.KeyDown, func() {
			if !open.Peek() {
				fromEnd = false
				open.Set(true)
			}
		})
		trigger.OnShortcut(0, ui.KeyUp, func() {
			if !open.Peek() {
				fromEnd = true
				open.Set(true)
			}
		})
	}
	ui.Watch(open.Get, func(isOpen, wasOpen bool) {
		if wasOpen && !isOpen {
			if onDismiss != nil {
				onDismiss(pressedOutside)
			} else if menuButton && !pressedOutside && trigger.Valid() {
				trigger.Focus()
			}
			pressedOutside = false
			fromEnd = false
		}
	})
	radius := theme.RadiusScale().LG
	ui.PopoverBase(trigger, open, func(p ui.Element) {
		p.Style(
			mygostyle.MinWidth(scale(128)), mygostyle.MaxWidth(scale(320)),
			mygostyle.Padding(0), mygostyle.Overflow(mygostyle.Clip),
		)
		anchored.Surface(p, radius)
		p.OnPressOutside(func() {
			pressedOutside = true
		})
		if onFocusLeave != nil {
			p.OnFocusLeave(onFocusLeave)
		}
		if configurePanel != nil {
			configurePanel(p)
		}
		ml := newMenuList()
		end := fromEnd
		fromEnd = false
		buildMenuPanel(menuFn(), menuExtra{
			close: open, focusFirst: !end, focusLast: end,
		}, nil, ml, scale(320)).
			Style(mygostyle.MaxHeight(scale(420)), mygostyle.MinWidth(0), mygostyle.NoShrink(true))
	}, anchored.Placement(placement, mygoui.SideBottom))
}
