package form

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditableTextOptions configures text that edits in place. OnChange runs
// after a commit that changed the value.
type EditableTextOptions struct {
	Placeholder string
	AriaLabel   string
	Disabled    bool
	FullWidth   bool
	OnChange    func()
}

// editableState is the transient edit of one EditableText: the draft, and
// the element that returns the focus to the text after a keyboard commit.
type editableState struct {
	draft        *ui.Signal[string]
	editing      *ui.Signal[bool]
	text         ui.Element
	focusDisplay bool
}

// EditableText shows value as text. A click, Enter, Space or F2 turns it
// into an input of the same size; Enter or moving the focus away commits the
// draft to value, and Escape drops it.
func EditableText(value *ui.Signal[string], o EditableTextOptions) ui.Element {
	value = inputTextAnchor(value)
	attrs := []s.Attr{s.MinWidth(0), s.NoShrink(true)}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.Width(theme.Scale(inputDefaultWidth)))
	}
	root := ui.Row().Style(attrs...)
	st := &editableState{
		draft:   ui.NewSignal(value.Peek()),
		editing: ui.NewSignal(false),
	}
	root.Children(func() {
		ui.Show(func() bool { return !o.Disabled && st.editing.Get() }, func() {
			editableEditor(value, st, o)
		}, func() {
			editableDisplay(value, st, o)
		})
	})
	return root
}

// editableDisplay is the resting text: a button with the input's box, so the
// text stays in place when editing starts.
func editableDisplay(value *ui.Signal[string], st *editableState, o EditableTextOptions) {
	c := ui.Current()
	radius := theme.RadiusScale().Field
	b := ui.ButtonBase().Ref(&st.text).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Justify(s.Start),
		s.Padding(theme.Scale(5), theme.Space(3), theme.Scale(5), theme.Space(3)),
		s.MinHeight(theme.Scale(32)),
		s.Cursor(s.CursorText),
	).Label(func() string {
		return inputAccessibleName("", o.AriaLabel, value.Get())
	}).Value(value.Get)
	b = style.Disabled(b, o.Disabled)
	b = b.Style(s.Radius(radius), s.Overflow(s.Clip), style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
		acc := theme.ColorsFor(c).Accent
		return s.Transparent, acc, acc
	}))
	start := func() {
		st.draft.Set(value.Peek())
		st.editing.Set(true)
	}
	b.OnClick(start).OnShortcut(0, ui.KeyF2, start)
	if st.focusDisplay {
		st.focusDisplay = false
		b.AutoFocus()
	}
	b.Children(func() {
		text := func() string {
			if v := value.Get(); v != "" {
				return v
			}
			return o.Placeholder
		}
		ink := func() s.Color {
			t := theme.ColorsFor(c)
			if value.Get() == "" {
				return t.FieldPlaceholder
			}
			return t.Foreground
		}
		fieldText(ui.Text(text)).Style(s.TextColor(ink), s.SingleLine(true), s.MinWidth(0))
	})
}

// editableEditor is the input holding the draft.
func editableEditor(value *ui.Signal[string], st *editableState, o EditableTextOptions) {
	finish := func(commit, refocus bool) {
		if !st.editing.Peek() {
			return
		}
		if refocus {
			st.focusDisplay = true
		}
		st.editing.Set(false)
		next := st.draft.Peek()
		if !commit || next == value.Peek() {
			return
		}
		value.Set(next)
		if o.OnChange != nil {
			o.OnChange()
		}
	}
	ed := ui.TextInputBase(st.draft)
	if o.Placeholder != "" {
		ed.Placeholder(o.Placeholder)
	}
	// Commit happens on finish; keep OnSubmit for Enter.
	ed.OnSubmit(func() {
		finish(true, true)
	})
	ed.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEscape {
			return false
		}
		finish(false, true)
		return true
	})
	e := ed.Element
	if name := inputAccessibleName("", o.AriaLabel, o.Placeholder); name != "" {
		e.Label(name)
	}
	e = fieldText(e).Style(
		s.Width(s.Fill),
		s.Padding(theme.Scale(5), theme.Space(3), theme.Scale(5), theme.Space(3)),
		s.MinHeight(theme.Scale(32)),
		s.Shrink(0),
	)
	e = fieldSurface(e, ControlPrimary, false, false).AutoFocus()
	e.OnFocusLeave(func() { finish(true, false) })
}
