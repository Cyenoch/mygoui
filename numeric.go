package mygoui

import (
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberOptions describes a bounded control. Step must be positive for
// editors and steppers. For sliders, zero selects continuous movement.
type NumberOptions struct {
	Label          string
	Min, Max, Step float64
	Style          []style.Attr
}

// DecimalOptions keeps exact amounts in decimal notation, with the scale
// specified by Step. An empty Min or Max leaves that end unbounded.
type DecimalOptions struct {
	Label          string
	Min, Max, Step string
	Style          []style.Attr
}

type ScrubInputOptions struct {
	NumberOptions
	Handle   Slot
	Drag     ui.ScrubOptions
	RowStyle []style.Attr
}

var (
	numberRow   = style.Of(choiceRow, style.Gap(6))
	scrubRow    = style.Of(choiceRow, style.Gap(10))
	scrubHandle = style.Of(style.NoWrap(true), style.NoShrink(true), style.FontWeight(style.Medium),
		style.TextColor(style.Palette.TextMuted), style.Hover(style.TextColor(style.Palette.Text)),
		style.Pressed(style.TextColor(style.Palette.Focus)))
)

func numericControl(control ui.Element, label string, attrs []style.Attr) ui.Element {
	if label != "" {
		control.Label(label)
	}
	return control.Style(attrs...)
}

// MyGo owns the numeric editor and its step buttons. Only the containing
// row exposes styling; replacing its children would lose native editing.
func NumberInput(value *ui.Signal[float64], options NumberOptions) ui.Element {
	editor := ui.NumberInput(value, options.Min, options.Max, options.Step)
	return numericControl(editor.BaseStyle(numberRow), options.Label, options.Style)
}

func DecimalInput(value *ui.Signal[string], options DecimalOptions) ui.Element {
	editor := ui.DecimalInput(value, options.Min, options.Max, options.Step)
	return numericControl(editor.BaseStyle(numberRow), options.Label, options.Style)
}

// ScrubInput pairs the editor with a draggable label. Replacing the label
// changes only its contents, not the gesture or the editor's accessible name.
func ScrubInput(value *ui.Signal[float64], options ScrubInputOptions) ui.Element {
	return ui.Row().BaseStyle(scrubRow).Style(options.RowStyle...).Children(func() {
		ui.Box().BaseStyle(scrubHandle).Scrub(value, options.Min, options.Max, options.Step, options.Drag).Children(func() {
			options.Handle.build(func() ui.Element { return ui.Text(options.Label) })
		})
		NumberInput(value, options.NumberOptions)
	})
}

// Stepper, Slider, RangeSlider and Rating retain native geometry and hit
// testing. MyGo does not expose slots for the arrows, thumbs or stars.
func Stepper(value *ui.Signal[float64], options NumberOptions) ui.Element {
	return numericControl(ui.Stepper(value, options.Min, options.Max, options.Step), options.Label, options.Style)
}

func Slider(value *ui.Signal[float64], options NumberOptions) ui.Element {
	return numericControl(ui.StepSlider(value, options.Min, options.Max, options.Step), options.Label, options.Style)
}

func RangeSlider(low, high *ui.Signal[float64], options NumberOptions) ui.Element {
	return numericControl(ui.RangeSlider(low, high, options.Min, options.Max, options.Step), options.Label, options.Style)
}

func Rating(value *ui.Signal[int], maximum int, label string, attrs ...style.Attr) ui.Element {
	return numericControl(ui.Rating(value, maximum), label, attrs)
}
