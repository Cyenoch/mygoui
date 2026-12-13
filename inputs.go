package mygoui

import (
	"github.com/Cyenoch/mygoicons/lucide"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InputOptions struct {
	Label, Placeholder string
	Style              []style.Attr
}

type PasswordOptions struct {
	InputOptions
	Reveal      Override
	RevealLabel string
}

var (
	inputFace = style.Of(
		style.Padding(8, 12), style.MinHeight(38), style.MinWidth(80), style.Radius(11), style.NoShrink(true),
		style.Overflow(style.Clip), style.Cursor(style.CursorText), style.Background(style.Palette.Surface),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.PlaceholderColor(style.Palette.TextMuted),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)), style.Focused(style.BorderColor(style.Palette.Focus)),
		style.Invalid(style.BorderColor(style.Palette.Danger)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: defaults.Duration.Fast, Ease: defaults.Ease.Standard}, Colors: true}),
	)
	searchFace   = style.Of(inputFace, style.Padding(8, 30, 8, 32))
	passwordFace = style.Of(inputFace, style.PaddingEnd(40))
	revealSlot   = style.Of(style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.InsetEnd(4), style.Justify(style.Center))
	revealFace   = style.Of(buttonStyle, buttonFaces[Ghost], style.Size(30), style.Radius(8),
		style.TextColor(style.Palette.TextMuted), style.Cursor(style.CursorDefault))
)

func (options InputOptions) line(editor *ui.TextInputElement, face style.Attr) *ui.TextInputElement {
	namedControl(editor.BaseStyle(face), options.Label, options.Style)
	if options.Placeholder != "" {
		editor.Placeholder(options.Placeholder)
	}
	return editor
}

func TextInput(value *ui.Signal[string], options InputOptions) *ui.TextInputElement {
	return options.line(ui.TextInputBase(value), inputFace)
}

func SearchInput(query *ui.Signal[string], options InputOptions) *ui.TextInputElement {
	return options.line(ui.SearchField(query), searchFace)
}

func TextArea(value *ui.Signal[string], options InputOptions) *ui.TextAreaElement {
	editor := ui.TextAreaBase(value).Lines(3, 8)
	namedControl(editor.BaseStyle(inputFace), options.Label, options.Style)
	return editor.Placeholder(options.Placeholder)
}

func PasswordInput(value *ui.Signal[string], options PasswordOptions) *ui.TextInputElement {
	visible := ui.NewSignal(false)
	editor := options.line(ui.TextInputBase(value), passwordFace).
		Password(func() bool { return !visible.Get() }).Autocorrect(false).Autofill(ui.AutofillPassword)
	if options.RevealLabel == "" {
		options.RevealLabel = "Show password"
	}
	toggleIcon(&options.Reveal, visible, lucide.EyeOff, lucide.Eye)
	editor.Children(func() {
		ui.Box().BaseStyle(revealSlot).Children(func() {
			toggle := ui.ToggleBase(visible).BaseStyle(revealFace).KeepFocus()
			labeled(toggle, options.RevealLabel, options.Reveal, nil)
		})
	})
	return editor
}
