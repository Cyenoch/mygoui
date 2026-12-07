package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputGroupOptions configures one input with inline Prefix and Suffix
// regions, or BlockPrefix and BlockSuffix rows above and below it. The
// callbacks build ordinary elements; actions inside them keep their own
// activation.
type InputGroupOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	Variant                   ControlVariant
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth                 bool
	Prefix, Suffix            func()
	BlockPrefix, BlockSuffix  func()
	OnChange, OnSubmit        func()
}

// InputGroup wraps one native editor in a group shell. Clicking a
// non-interactive prefix or suffix focuses the editor; actions keep their
// own activation. Block regions span the full width.
func InputGroup(value *ui.Signal[string], o InputGroupOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	value = inputTextAnchor(value)

	build := func() ui.Element {
		var editor ui.Element
		focusEditor := func() {
			if !o.Disabled && editor.Valid() {
				editor.Focus()
			}
		}
		row := 1
		if o.BlockPrefix != nil {
			row = 2
		}
		attrs := []s.Attr{
			s.Columns(s.Tracks(s.FitContent(), s.Fr(1), s.FitContent())),
			s.Align(s.Center),
			s.MinHeight(theme.Scale(32)),
			s.NoShrink(true),
		}
		if o.FullWidth {
			attrs = append(attrs, s.Width(s.Fill))
		} else {
			attrs = append(attrs, s.MinWidth(theme.Scale(inputDefaultWidth)))
		}
		shell := ui.Box().Style(attrs...)
		shell.Children(func() {
			paddingStart, paddingEnd := float32(theme.Space(3)), float32(theme.Space(3))
			if o.Prefix != nil {
				paddingStart = theme.Space(2)
			}
			if o.Suffix != nil {
				paddingEnd = theme.Space(2)
			}
			ed := ui.TextInputBase(value)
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
				s.ColumnStart(2),
				s.RowStart(int16(row)),
				s.JustifySelf(s.Stretch),
				s.PaddingStart(paddingStart),
				s.PaddingEnd(paddingEnd),
				s.Padding(theme.Scale(5), 0, theme.Scale(5), 0),
			)
			if name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder); name != "" {
				editor.Label(name)
			}
			if o.Prefix != nil {
				prefix := ui.Row().Style(
					s.Align(s.Center),
					s.Gap(theme.Space(2)),
					s.NoShrink(true),
					s.ColumnStart(1),
					s.RowStart(int16(row)),
					s.PaddingStart(theme.Space(3)),
					s.MinHeight(theme.Scale(32)),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
				).OnClick(focusEditor)
				prefix.Children(o.Prefix)
			}
			if o.Suffix != nil {
				suffix := ui.Row().Style(
					s.Align(s.Center),
					s.Gap(theme.Space(2)),
					s.NoShrink(true),
					s.ColumnStart(3),
					s.RowStart(int16(row)),
					s.PaddingEnd(theme.Space(3)),
					s.MinHeight(theme.Scale(32)),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
				).OnClick(focusEditor)
				suffix.Children(o.Suffix)
			}
			if o.BlockPrefix != nil {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Justify(s.Start),
					s.Gap(theme.Space(2)),
					s.ColumnStart(1),
					s.ColumnSpan(3),
					s.RowStart(1),
					s.Padding(theme.Space(2), theme.Space(3), 0, theme.Space(3)),
				).OnClick(focusEditor).Children(o.BlockPrefix)
			}
			if o.BlockSuffix != nil {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Justify(s.Start),
					s.Gap(theme.Space(2)),
					s.ColumnStart(1),
					s.ColumnSpan(3),
					s.RowStart(int16(row+1)),
					s.Padding(0, theme.Space(3), theme.Space(2), theme.Space(3)),
				).OnClick(focusEditor).Children(o.BlockSuffix)
			}
		})
		return formstyle.SurfaceFocusedFunc(shell, editor.Focused, func() bool { return o.Invalid }, func() bool { return o.Disabled })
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
