package form

import (
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComposerOptions configures a multiline draft and its submit action. The
// caller owns the draft and decides whether to clear it in OnSubmit.
type ComposerOptions struct {
	Label, Placeholder, SubmitLabel string
	Disabled, ReadOnly              bool
	SubmitDisabled, AllowEmpty      bool
	DisableEnterSubmit              bool
	MinLines, MaxLines              int
	Actions                         func()
	OnChange                        func()
	OnSubmit                        func(string)
}

// Composer builds a Coss-style plain-text draft editor. Enter submits and
// Shift+Enter inserts a newline; the caller clears the draft in OnSubmit.
// Coss's rich tokens, suggestion menus and adaptive layout are not provided.
func Composer(draft *ui.Signal[string], o ComposerOptions) ui.Element {
	if draft == nil {
		panic("form: Composer requires a caller-owned draft")
	}
	c := ui.Current()
	minLines, maxLines := o.MinLines, o.MaxLines
	if minLines <= 0 {
		minLines = 2
	}
	if maxLines < minLines {
		maxLines = max(minLines, 8)
	}
	label := o.Label
	if label == "" {
		label = o.Placeholder
	}
	canSubmit := func(text string) bool {
		return !o.Disabled && !o.ReadOnly && !o.SubmitDisabled && o.OnSubmit != nil &&
			(o.AllowEmpty || strings.TrimSpace(text) != "")
	}
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.Space(1)),
		s.Padding(theme.Space(2)),
		s.Radius(theme.RadiusScale().XL),
	)
	root = fieldSurface(root, ControlPrimary, false, o.Disabled).Style(s.Radius(theme.RadiusScale().XL))
	root.Children(func() {
		ed := ui.TextAreaBase(draft).
			Lines(minLines, maxLines).
			Placeholder(o.Placeholder).
			ReadOnly(o.ReadOnly)
		if o.OnChange != nil {
			ed.OnChange(o.OnChange)
		}
		if !o.DisableEnterSubmit {
			ed.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				text := k.Text()
				if canSubmit(text) {
					draft.Set(text)
					o.OnSubmit(text)
					if draft.Peek() != text {
						k.SetText(draft.Peek())
					}
				}
				return true
			})
		}
		fieldText(ed.Element).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.Space(1))).Label(label)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space(2))).Children(func() {
			if o.Actions != nil {
				o.Actions()
			}
			ui.Spacer()
			submitLabel := o.SubmitLabel
			if submitLabel == "" {
				submitLabel = locale.M().Submit
			}
			mygoui.Button(mygoui.ButtonOptions{
				Label:        submitLabel,
				Icon:         lucide.ArrowUp(),
				IconOnly:     true,
				DisabledFunc: func() bool { return !canSubmit(draft.Get()) },
				OnClick: func() {
					text := draft.Peek()
					if canSubmit(text) {
						o.OnSubmit(text)
					}
				},
			}).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).PrimaryForeground })).KeepFocus()
		})
	})
	return root
}
