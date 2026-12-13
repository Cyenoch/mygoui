package form

import (
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasswordFieldOptions configures a password input with a reveal toggle.
// Revealed is the caller-owned reveal flag; nil keeps it per window, starting
// concealed. The characters are concealed again when the focus leaves the
// field, unless KeepRevealed is set.
//
// Strength rates the value as it changes: level 0 to PasswordStrengthLevels
// fills that many segments of a bar under the field, and hint is the text
// beside it. The field sets no policy; the caller decides what makes a
// password strong.
type PasswordFieldOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth                 bool
	Revealed                  *ui.Signal[bool]
	KeepRevealed              bool
	Strength                  func(value string) (level int, hint string)
	OnChange, OnSubmit        func()
}

// PasswordStrengthLevels is the number of segments of the strength bar.
const PasswordStrengthLevels = 4

// PasswordField is a native password editor with a trailing toggle button
// that shows or conceals the characters. While concealed the text stays out
// of the clipboard and input methods, as the native password mode keeps it.
func PasswordField(value *ui.Signal[string], o PasswordFieldOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	value = inputTextAnchor(value)
	fieldOptions := InputOptions{
		Label: o.Label, Description: o.Description, Error: o.Error,
		Required: o.Required, Disabled: o.Disabled, Invalid: o.Invalid, FullWidth: o.FullWidth,
	}
	if !inputNeedsField(fieldOptions) {
		if o.Strength == nil {
			return passwordShell(value, o)
		}
		attrs := []s.Attr{s.Gap(theme.Space(1.5))}
		if o.FullWidth {
			attrs = append(attrs, s.Width(s.Fill))
		}
		return ui.Column().Style(attrs...).Children(func() { passwordShell(value, o) })
	}
	return inputField(fieldOptions, true, func() { passwordShell(value, o) })
}

// passwordShell builds the field face around the editor and its toggle, and
// the strength bar below it.
func passwordShell(value *ui.Signal[string], o PasswordFieldOptions) ui.Element {
	shell := passwordFace(value, o)
	if o.Strength != nil {
		passwordStrength(value, o)
	}
	return shell
}

// passwordFace is the field face around the editor and its toggle.
func passwordFace(value *ui.Signal[string], o PasswordFieldOptions) ui.Element {
	height := theme.Scale(32)
	attrs := []s.Attr{
		s.Columns(s.Tracks(s.Fr(1), s.Fixed(height))),
		s.Align(s.Center),
		s.MinHeight(height),
		s.NoShrink(true),
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.MinWidth(theme.Scale(inputDefaultWidth)))
	}
	shell := ui.Box().Style(attrs...)
	revealed := o.Revealed
	if revealed == nil {
		revealed = ui.NewSignal(false)
	}
	shell.OnFocusLeave(func() {
		if !o.KeepRevealed {
			revealed.Set(false)
		}
	})
	var editor ui.Element
	shell.Children(func() {
		ed := ui.TextInputBase(value).
			Password(func() bool { return !revealed.Get() })
		if o.Placeholder != "" {
			ed.Placeholder(o.Placeholder)
		}
		if o.ReadOnly {
			ed.ReadOnly(true)
		}
		if o.OnChange != nil {
			ed.OnChange(o.OnChange)
		}
		if o.OnSubmit != nil {
			ed.OnSubmit(o.OnSubmit)
		}
		editor = fieldText(ed.Element).Style(
			s.MinWidth(0),
			s.JustifySelf(s.Stretch),
			s.PaddingStart(theme.Space(3)),
			s.PaddingEnd(theme.Space(1)),
			s.Padding(theme.Scale(5), 0, theme.Scale(5), 0),
		)
		if name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder); name != "" {
			editor.Label(name)
		}
		passwordToggle(revealed, height, o.Disabled, "")
	})
	return formstyle.SurfaceFocusedFunc(shell, editor.Focused, func() bool { return o.Invalid }, func() bool { return o.Disabled })
}

type passwordRating struct {
	level int
	hint  string
}

// passwordStrength draws the strength of value as filled segments of a bar,
// warming from the danger of a weak password to the calm of a strong one,
// with the caller's hint under it.
func passwordStrength(value *ui.Signal[string], o PasswordFieldOptions) {
	c := ui.Current()
	rating := ui.NewMemo(func() passwordRating {
		level, hint := o.Strength(value.Get())
		return passwordRating{
			level: min(max(level, 0), PasswordStrengthLevels),
			hint:  hint,
		}
	})
	ui.Column().Style(s.Gap(theme.Space(1)), s.Width(s.Fill)).Children(func() {
		bar := ui.Box().Style(s.Width(s.Fill), s.Height(theme.Scale(4)), s.NoShrink(true))
		var fills [PasswordStrengthLevels]*ui.AnimatedColor
		for i := range fills {
			fills[i] = motion.Color(func() s.Color {
				t := theme.ColorsFor(c)
				r := rating.Get()
				if i >= r.level {
					return t.Input
				}
				switch {
				case r.level >= 3:
					return t.Success
				case r.level == 2:
					return t.Warning
				default:
					return t.Destructive
				}
			})
		}
		ui.Effect(func() {
			for i := range fills {
				_ = fills[i].Get()
			}
			_ = c.Direction()
			bar.Repaint()
		})
		gap := theme.Scale(theme.Space(1))
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			rtl := c.Direction() == ui.RightToLeft
			w := (r.W - gap*(PasswordStrengthLevels-1)) / PasswordStrengthLevels
			for i := range fills {
				x := r.X + float32(i)*(w+gap)
				if rtl {
					x = r.X + r.W - w - float32(i)*(w+gap)
				}
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, fills[i].Peek(), r.H/2)
			}
		})
		style.Text(ui.Text(func() string { return rating.Get().hint }), theme.HelpText()).Style(
			s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			s.SingleLine(true),
			s.MinHeight(theme.Scale(theme.HelpText().LineHeight)),
		)
	})
}

// passwordToggle is the reveal button: a toggle button assistive technology
// reads as pressed while the characters show. subject names what it reveals
// when several toggles share a window.
func passwordToggle(revealed *ui.Signal[bool], size float32, disabled bool, subject string) ui.Element {
	c := ui.Current()
	m := locale.M()
	b := ui.ToggleBase(revealed).Style(
		s.Width(size),
		s.Height(size),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Padding(0),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
	).FocusRing(false).Label(strings.TrimSpace(m.ShowPassword + " " + subject)).Tooltip(func() string {
		if revealed.Get() {
			return m.HidePassword
		}
		return m.ShowPassword
	})
	b = style.Disabled(b, disabled)
	b = b.Style(style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
		t := theme.ColorsFor(c)
		if b.FocusVisible() {
			normal = t.Accent
		}
		return normal, t.Accent, t.Accent
	}))
	eyeOff := motion.Progress(revealed.Get)
	b.Children(func() {
		// The two icons crossfade in place while the state swaps.
		iconSize := theme.Scale(theme.IconMD)
		ui.Box().Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true)).Children(func() {
			ui.Show(func() bool { return eyeOff.Get() < 1 }, func() {
				ui.Icon(lucide.Eye()).Style(
					s.Width(iconSize),
					s.Height(iconSize),
					s.NoShrink(true),
					ui.LiveOpacity(func() float32 { return 1 - eyeOff.Get() }),
				)
			})
			ui.Show(func() bool { return eyeOff.Get() > 0 }, func() {
				ui.Icon(lucide.EyeOff()).Style(
					s.Width(iconSize),
					s.Height(iconSize),
					s.NoShrink(true),
					s.Position(s.Absolute),
					s.Left(0),
					s.Top(0),
					ui.LiveOpacity(eyeOff),
				)
			})
		})
	})
	return b
}
