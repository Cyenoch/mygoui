package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PathFieldOptions configures a path field. OnBrowse runs when the trailing
// button is activated; the field opens no dialog itself, so the caller shows
// one (see PickFiles) and writes the chosen path to the value. A nil OnBrowse
// disables the button. BrowseLabel replaces the localized "Browse".
type PathFieldOptions struct {
	Label, Description, Error string
	Placeholder               string
	AriaLabel                 string
	BrowseLabel               string
	Required, Disabled        bool
	ReadOnly, Invalid         bool
	FullWidth                 bool
	OnBrowse                  func()
	OnChange, OnSubmit        func()
}

// PathField is a native editor for a file-system path with a trailing browse
// button. A path too long for the field shows its start and end around an
// ellipsis, and the whole path in a tooltip, until the editor takes the
// focus, which shows the editable text. A file or folder dropped on the field
// sets its path, the first one when several are dropped, and reports it to
// OnChange; a read-only or disabled field takes no drop.
func PathField(value *ui.Signal[string], o PathFieldOptions) ui.Element {
	// An error message implies the invalid state.
	o.Invalid = o.Invalid || o.Error != ""
	value = inputTextAnchor(value)
	fieldOptions := InputOptions{
		Label: o.Label, Description: o.Description, Error: o.Error,
		Required: o.Required, Disabled: o.Disabled, Invalid: o.Invalid, FullWidth: o.FullWidth,
	}
	if !inputNeedsField(fieldOptions) {
		return pathShell(value, o)
	}
	return inputField(fieldOptions, true, func() { pathShell(value, o) })
}

// pathShell builds the field face around the editor and the browse button.
func pathShell(value *ui.Signal[string], o PathFieldOptions) ui.Element {
	height := theme.Scale(32)
	attrs := []s.Attr{
		s.Columns(s.Tracks(s.Fr(1), s.FitContent())),
		s.Align(s.Center),
		s.MinHeight(height),
		s.NoShrink(true),
	}
	if o.FullWidth {
		attrs = append(attrs, s.Width(s.Fill))
	} else {
		attrs = append(attrs, s.MinWidth(theme.Scale(280)))
	}
	shell := ui.Box().Style(attrs...)
	over := ui.NewSignal(false)
	if !o.ReadOnly && !o.Disabled {
		shell.OnFileDrop(func(files []string) {
			if len(files) > 0 {
				value.Set(files[0])
				if o.OnChange != nil {
					o.OnChange()
				}
			}
		})
		shell.OnFileDragOver(func(v bool) { over.Set(v) })
	}
	var editor ui.Element
	shell.Children(func() {
		ui.Box().Style(s.MinWidth(0), s.JustifySelf(s.Stretch)).Children(func() {
			editor = pathEditor(value, o)
		})
		pathBrowseButton(o, height)
	})
	return formstyle.SurfaceFocusedFunc(
		shell,
		func() bool { return editor.Focused() || over.Get() },
		func() bool { return o.Invalid },
		func() bool { return o.Disabled },
	)
}

// pathEditor is the native editor. The editor cuts overflowing text at its
// end only, so while it rests with a value its text is hidden under a label
// that cuts the same text in the middle; the editor still owns focus, input
// and the accessible value.
func pathEditor(value *ui.Signal[string], o PathFieldOptions) ui.Element {
	c := ui.Current()
	padX, padY := float32(theme.Space(3)), theme.Scale(5)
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
	e := fieldText(ed.Element).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(padY, padX, padY, padX),
		s.TextColor(func() s.Color {
			if !ed.Focused() && value.Get() != "" {
				return s.Transparent
			}
			return theme.ColorsFor(c).FieldForeground
		}),
	)
	if name := inputAccessibleName(o.Label, o.AriaLabel, o.Placeholder); name != "" {
		e.Label(name)
	}
	e.Tooltip(func() string {
		v := value.Get()
		if v == "" || ed.Focused() || !pathTruncated(c, e, v, padX) {
			return ""
		}
		return v
	})
	ui.Show(func() bool { return !ed.Focused() && value.Get() != "" }, func() {
		resting := fieldText(ui.Text(value.Get)).Style(
			s.SingleLine(true),
			s.Position(s.Absolute),
			s.InsetStart(padX),
			s.InsetEnd(padX),
			s.Top(padY),
		).IgnoreInput(true).Role(ui.RoleNone)
		resting.TruncateMiddle()
	})
	return e
}

// pathBrowseButton is the trailing action, divided from the editor by a
// hairline as part of the same field.
func pathBrowseButton(o PathFieldOptions, height float32) {
	c := ui.Current()
	label := o.BrowseLabel
	if label == "" {
		label = locale.M().Browse
	}
	b := ui.ButtonBase().Style(
		s.Height(height),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Padding(0, theme.Space(3), 0, theme.Space(3)),
		s.Radius(0),
	).FocusRing(false)
	b = style.Disabled(b, o.Disabled || o.OnBrowse == nil)
	b = b.Style(style.DynamicBackgroundAttr(func() (normal, hover, pressed s.Color) {
		t := theme.ColorsFor(c)
		if b.FocusVisible() {
			normal = t.Accent
		}
		return normal, t.Accent, t.Accent
	}))
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		x := r.X
		if c.Direction() == ui.RightToLeft {
			x = r.X + r.W - theme.Hairline
		}
		p.Fill(ui.Rect{X: x, Y: r.Y, W: theme.Hairline, H: r.H}, theme.ColorsFor(c).Input, 0)
	})
	b.Children(func() {
		style.Text(ui.Text(label), theme.SM()).Style(
			s.FontWeight(s.Weight(theme.WeightMedium)),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
			s.SingleLine(true),
		)
	})
	if o.OnBrowse != nil && !o.Disabled {
		b.OnClick(o.OnBrowse)
	}
}

// pathTruncated reports whether path, as the editor showed it in the last
// frame, did not fit between its paddings.
func pathTruncated(c *ui.Context, e ui.Element, path string, padX float32) bool {
	room := e.Size().Get().Width - 2*padX
	if room <= 0 {
		return false
	}
	m := c.ShapeText(path, s.Of(s.Font(theme.FontFamily()), s.FontSize(theme.ScaleFor(c, theme.SM().Size))), 0)
	return m.Width > room
}
