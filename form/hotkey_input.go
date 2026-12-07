package form

import (
	"runtime"
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hotkey is a keyboard shortcut as MyGo reports and takes it, so it passes
// straight to OnShortcut. The zero value is no shortcut.
type Hotkey struct {
	Mods ui.Modifiers
	Key  ui.Key
}

// Keys returns the shortcut's key caps in the platform's order and naming:
// modifier glyphs on macOS, words elsewhere. It is nil for no shortcut.
func (h Hotkey) Keys() []string {
	name := hotkeyKeyName(h.Key)
	if name == "" {
		return nil
	}
	mac := runtime.GOOS == "darwin"
	var keys []string
	for _, m := range hotkeyModifiers {
		if h.Mods&m.mod == 0 {
			continue
		}
		switch {
		case mac:
			keys = append(keys, m.glyph)
		case m.mod == ui.Super && runtime.GOOS == "windows":
			keys = append(keys, "Win")
		default:
			keys = append(keys, m.word)
		}
	}
	return append(keys, name)
}

var hotkeyModifiers = [...]struct {
	mod         ui.Modifiers
	glyph, word string
}{
	{ui.Ctrl, "⌃", "Ctrl"},
	{ui.Alt, "⌥", "Alt"},
	{ui.Shift, "⇧", "Shift"},
	{ui.Super, "⌘", "Super"},
}

var hotkeyNamedKeys = map[ui.Key]string{
	ui.KeyEnter: "Enter", ui.KeyEscape: "Esc", ui.KeyBackspace: "Backspace",
	ui.KeyTab: "Tab", ui.KeySpace: "Space", ui.KeyDelete: "Delete",
	ui.KeyInsert: "Insert", ui.KeyHome: "Home", ui.KeyEnd: "End",
	ui.KeyPageUp: "PageUp", ui.KeyPageDown: "PageDown",
	ui.KeyLeft: "←", ui.KeyRight: "→", ui.KeyUp: "↑", ui.KeyDown: "↓",
	ui.KeyMinus: "-", ui.KeyEqual: "=", ui.KeyComma: ",", ui.KeyPeriod: ".",
	ui.KeySlash: "/", ui.KeySemicolon: ";", ui.KeyQuote: "'",
	ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyBackslash: "\\",
	ui.KeyBackquote: "`",
}

// hotkeyKeyName names a key for its key cap, empty when it has no name.
func hotkeyKeyName(key ui.Key) string {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return string(rune('A' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key9:
		return string(rune('0' + key - ui.Key0))
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		return "F" + strconv.Itoa(int(key-ui.KeyF1)+1)
	}
	return hotkeyNamedKeys[key]
}

// HotkeyInputOptions configures a shortcut recorder. OnChange runs after the
// shortcut is recorded or cleared.
type HotkeyInputOptions struct {
	Placeholder string
	AriaLabel   string
	Clearable   bool
	Disabled    bool
	FullWidth   bool
	OnChange    func()
}

// HotkeyInput records a keyboard shortcut into value. A click, Enter or
// Space starts recording; the next key pressed with a modifier is stored and
// shown as key caps. Escape or leaving the control stops recording, and
// Backspace or Delete clears a Clearable shortcut.
func HotkeyInput(value *ui.Signal[Hotkey], o HotkeyInputOptions) ui.Element {
	c := ui.Current()
	disabled := o.Disabled || value == nil
	if value == nil {
		value = ui.NewSignal(Hotkey{})
	}
	attrs := []s.Attr{s.Align(s.Center), s.NoShrink(true), s.MinHeight(theme.Scale(32))}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.Width(theme.Scale(inputDefaultWidth)))
	}
	row := ui.Row().Style(attrs...)
	recording := ui.NewSignal(false)
	set := func(h Hotkey) {
		recording.Set(false)
		if value.Peek() == h {
			return
		}
		value.Set(h)
		if o.OnChange != nil {
			o.OnChange()
		}
	}

	var recorder ui.Element
	row.Children(func() {
		recorder = ui.ButtonBase().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.AlignSelf(s.Stretch),
			s.Justify(s.Start),
			s.Padding(0, theme.Space(3), 0, theme.Space(3)),
			s.Cursor(s.CursorPointer),
		).FocusRing(false).
			Label(inputAccessibleName("", o.AriaLabel, o.Placeholder)).
			Value(func() string { return strings.Join(value.Get().Keys(), "+") })
		if !disabled {
			recorder.OnFocusLeave(func() { recording.Set(false) })
			recorder.OnClick(func() { recording.Set(!recording.Peek()) })
			recorder.OnKey(func(ev ui.KeyEvent) bool {
				clears := ev.Mods == 0 && (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete)
				switch {
				case clears && o.Clearable:
					set(Hotkey{})
				case !recording.Peek() || ev.Key == ui.KeyTab:
					return false
				case ev.Mods == 0 && ev.Key == ui.KeyEscape:
					recording.Set(false)
				case ev.Mods != 0 && hotkeyKeyName(ev.Key) != "":
					set(Hotkey{Mods: ev.Mods, Key: ev.Key})
				}
				return true
			})
		}
		recorder.Role(ui.RoleToggleButton).Checked(recording)
		fade := motion.Progress(recording.Get)
		recorder.Children(func() {
			ui.Dynamic(func() {
				keys := value.Get().Keys()
				if len(keys) == 0 {
					fieldText(ui.Text(o.Placeholder)).Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).FieldPlaceholder }),
						s.SingleLine(true),
						s.MinWidth(0),
					)
					return
				}
				mygoui.KbdGroup(mygoui.KbdOptions{Keys: keys}).Style(
					s.AlignSelf(s.Center),
					ui.LiveOpacity(func() float32 { return 1 - 0.5*fade.Get() }),
				)
			})
		})
		if o.Clearable && !disabled {
			ui.Show(func() bool { return len(value.Get().Keys()) > 0 }, func() {
				hotkeyClear(c, func() { set(Hotkey{}) })
			})
		}
	})
	return formstyle.SurfaceFocusedFunc(
		row,
		// The ring marks recording, not mere focus: a focused recorder
		// still lets Tab, Enter and Space through.
		func() bool { return recording.Get() || recorder.FocusVisible() },
		func() bool { return false },
		func() bool { return disabled },
	)
}

// hotkeyClear is the trailing button that removes the shortcut.
func hotkeyClear(c *ui.Context, clear func()) {
	size := theme.Scale(theme.Space(5))
	b := ui.ButtonBase().Style(
		s.Width(size),
		s.Height(size),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Padding(0),
		s.MarginEnd(theme.Space(2)),
		s.Radius(theme.RadiusScale().SM),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).FieldPlaceholder }),
	).Label(locale.M().Clear).Tooltip(locale.M().Clear)
	b = b.Style(s.Radius(theme.RadiusScale().SM), s.Overflow(s.Clip), style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
		acc := theme.ColorsFor(c).Accent
		return s.Transparent, acc, acc
	}))
	b.OnClick(clear).Children(func() {
		xs := theme.Scale(theme.IconXS)
		ui.Icon(lucide.X()).Style(s.Width(xs), s.Height(xs), s.NoShrink(true))
	})
}
