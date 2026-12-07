package form

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextAreaOptions configures a multiline input. MinLines and MaxLines
// make the editor grow with its text to MaxLines, past which it scrolls.
type TextAreaOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth                 bool
	MinLines, MaxLines        int
	OnChange                  func()
}

// TextArea renders a multiline native editor on a field surface.
func TextArea(value *ui.Signal[string], o TextAreaOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	value = inputTextAnchor(value)
	build := func() ui.Element {
		ed := ui.TextAreaBase(value)
		if o.Placeholder != "" {
			ed.Placeholder(o.Placeholder)
		}
		if o.ReadOnly {
			ed.ReadOnly(true)
		}
		if o.MinLines > 0 || o.MaxLines > 0 {
			minLines := o.MinLines
			if minLines <= 0 {
				minLines = 1
			}
			maxLines := o.MaxLines
			if maxLines < minLines {
				maxLines = minLines
			}
			ed.Lines(minLines, maxLines)
		}
		if o.OnChange != nil {
			ed.OnChange(o.OnChange)
		}
		e := ed.Element
		if name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder); name != "" {
			e.Label(name)
		}
		attrs := []s.Attr{
			s.Padding(theme.Scale(5), theme.Space(3), theme.Scale(5), theme.Space(3)),
			s.Shrink(0),
		}
		if o.FullWidth {
			attrs = append(attrs, s.Width(s.Fill))
		} else {
			attrs = append(attrs, s.MinWidth(theme.Scale(inputDefaultWidth)))
		}
		if o.MinLines <= 0 && o.MaxLines <= 0 {
			attrs = append(attrs, s.MinHeight(theme.Scale(70)))
		}
		e = fieldText(e).Style(attrs...)
		return fieldSurface(e, o.Variant, o.Invalid, o.Disabled)
	}

	fieldOptions := InputOptions{
		Label:       o.Label,
		Description: o.Description,
		Error:       o.Error,
		Required:    o.Required,
		Disabled:    o.Disabled,
		Invalid:     o.Invalid,
		FullWidth:   o.FullWidth,
	}
	if !inputNeedsField(fieldOptions) {
		return build()
	}
	return inputField(fieldOptions, true, func() { build() })
}
