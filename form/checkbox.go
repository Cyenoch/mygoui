package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GroupOrientation is the layout direction of a choice group. The zero value
// is vertical.
type GroupOrientation uint8

const (
	GroupVertical GroupOrientation = iota
	GroupHorizontal
)

// CheckboxOptions configures a native check box. Checked is caller-owned: a
// click or Space flips it and OnChange reports the new value. A nil Checked
// renders a disabled check box, since there is nowhere to store selection.
//
// Indeterminate paints the mixed mark and tells assistive technology the
// check box is mixed. Activating it clears the flag and checks the box.
type CheckboxOptions struct {
	Checked       *ui.Signal[bool]
	Indeterminate *ui.Signal[bool]
	Label         string
	Description   string
	Error         string
	Required      bool
	Invalid       bool
	Disabled      bool
	Variant       ControlVariant
	OnChange      func(bool)
	Control       *ui.Element
}

// Checkbox is a focusable row whose box, label and
// description follow the caller's value. The whole row activates the native
// check box, including Space while it has the focus.
func Checkbox(o CheckboxOptions) ui.Element {
	// An error message implies the invalid state.
	c := ui.Current()
	o.Invalid = o.Invalid || o.Error != ""
	checked := o.Checked
	if checked == nil {
		checked = ui.NewSignal(false)
		o.Disabled = true
	}
	disabled := o.Disabled
	errText := formstyle.ErrorText(o.Invalid, o.Error)

	return choiceField(o.Description, errText, disabled, theme.Space(6), func() {
		row := ui.CheckboxBase(checked).Style(
			s.Gap(theme.Space(2)),
			s.NoShrink(true),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
		).FocusRing(false).Label(o.Label)
		if o.Control != nil {
			row.Ref(o.Control)
		}
		if o.Description != "" {
			row.Description(o.Description)
		}
		if errText != "" {
			row.Error(errText)
		}
		if o.Indeterminate != nil {
			row.AccessMixed(o.Indeterminate.Get)
		}
		if o.Checked != nil && !disabled && (o.OnChange != nil || o.Indeterminate != nil) {
			row.OnChange(func() {
				if o.Indeterminate != nil {
					o.Indeterminate.Set(false)
				}
				if o.OnChange != nil {
					o.OnChange(checked.Peek())
				}
			})
		}

		row.Children(func() {
			checkboxControl(checked, o.Indeterminate, func() bool { return o.Invalid }, o.Variant, row)
			if o.Label != "" {
				Label(o.Label, LabelOptions{
					Required: o.Required, Invalid: o.Invalid,
				})
			}
		})
	})
}

// checkboxControl paints the 16 DIP Coss checkbox around the native row.
func checkboxControl(checked *ui.Signal[bool], indeterminate *ui.Signal[bool], invalid func() bool, _ ControlVariant, owner ui.Element) ui.Element {
	c := ui.Current()
	size := theme.Scale(16)
	radius := theme.Scale(4)
	mixed := func() bool { return indeterminate != nil && indeterminate.Get() }
	selected := func() bool { return checked.Get() && !mixed() }

	box := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	fill := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		if selected() {
			return t.Primary
		}
		if c.Theme().Dark {
			return t.Input.Alpha(0.32)
		}
		return t.Background
	})
	border := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		if selected() {
			return t.Primary
		}
		if invalid != nil && invalid() {
			return t.Destructive.Alpha(0.36)
		}
		return t.Input
	})
	check := motion.Progress(selected)
	dash := motion.Progress(mixed)
	ui.Effect(func() {
		_ = fill.Get()
		_ = border.Get()
		_ = check.Get()
		_ = dash.Get()
		_ = theme.ColorsFor(c)
		if owner.Valid() {
			_ = owner.FocusVisible()
		}
		if invalid != nil {
			_ = invalid()
		}
		box.Repaint()
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		t := theme.ColorsFor(c)
		inv := invalid != nil && invalid()
		focused := owner.Valid() && owner.FocusVisible()
		sel := selected()
		mix := mixed()
		ink := t.Foreground
		if sel {
			ink = t.PrimaryForeground
		}
		p.Fill(r, fill.Peek(), radius)
		p.Border(r, border.Peek(), theme.Hairline, radius)
		if focused {
			choiceFocusRing(p, r, radius, inv, t)
		}
		if d := dash.Peek(); d > 0 {
			// The dash grows from its centre in and fades out.
			w, h := r.W*0.56, theme.ScaleFor(c, 1.5)
			if mix {
				w *= d
			}
			p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h}, ink.Alpha(d), h/2)
		}
		if ck := check.Peek(); ck > 0 {
			// The check draws in along its path and fades out.
			mark, drawn := r.W*0.65, float32(1)
			if sel {
				drawn = ck
			}
			p.StrokePath(choiceCheckPath(ui.Rect{
				X: r.X + (r.W-mark)/2, Y: r.Y + (r.H-mark)/2,
				W: mark, H: mark,
			}).Trim(0, drawn), theme.ScaleFor(c, 1.8), ink.Alpha(ck))
		}
	})
	return box
}

// choiceCheckPath fits the check mark into its box.
func choiceCheckPath(r ui.Rect) *ui.Path {
	var p ui.Path
	return p.MoveTo(r.X+r.W*0.084, r.Y+r.H*0.5).
		LineTo(r.X+r.W*0.417, r.Y+r.H*0.778).
		LineTo(r.X+r.W*0.861, r.Y+r.H*0.222)
}

// choiceFocusRing paints the focus ring, in a destructive color for an invalid
// control, outside the control's box.
func choiceFocusRing(p *ui.Painter, r ui.Rect, radius float32, invalid bool, t theme.Palette) {
	if invalid {
		p.Border(choiceExpand(r, 2), t.Destructive.Alpha(0.48), 2, radius+2)
		return
	}
	p.FocusRing(r, radius)
}

// choiceExpand grows r by by on every side.
func choiceExpand(r ui.Rect, by float32) ui.Rect {
	return ui.Rect{X: r.X - by, Y: r.Y - by, W: r.W + 2*by, H: r.H + 2*by}
}

// choiceField lays out a choice row built by body with field-level
// description and error, indented under the label.
func choiceField(description, errText string, disabled bool, indent float32, body func()) ui.Element {
	outer := ui.Column().Style(s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
		body()
		if description != "" {
			Description(description).Style(s.PaddingStart(indent))
		}
		if errText != "" {
			choiceErrorMessage(errText).Style(s.PaddingStart(indent))
		}
	})
	return style.Disabled(outer, disabled)
}

// choiceErrorMessage renders the field-level error of a choice control.
func choiceErrorMessage(text string) ui.Element {
	c := ui.Current()
	return style.Text(ui.Text(text), theme.HelpText()).
		Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).DestructiveForeground })).Role(ui.RoleStatus)
}
