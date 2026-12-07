package form

import (
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/egoist/mygo/ui"
)

func trackHover(el ui.Element) *ui.Signal[bool] {
	hovered := ui.NewSignal(false)
	el.OnHover(func(in bool) { hovered.Set(in) })
	return hovered
}

func trackPress(el ui.Element) *ui.Signal[bool] {
	pressed := ui.NewSignal(false)
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed.Set(true)
			}
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
		}
	})
	return pressed
}

// ControlVariant selects the form-field surface. Both variants use the
// same Coss field face.
type ControlVariant uint8

const (
	ControlPrimary ControlVariant = iota
	ControlSecondary
)

// fieldSurface paints the field background, border and invalid/focus
// states, including the field ring, around a native editor.
func fieldSurface(e ui.Element, variant ControlVariant, invalid, disabled bool) ui.Element {
	return formstyle.Surface(e, variant == ControlSecondary, invalid, disabled)
}

// triggerSurface is fieldSurface for a button-like popup trigger, whose
// upstream CSS rings on :focus-visible rather than every focus.
func triggerSurface(e ui.Element, variant ControlVariant, invalid, disabled bool) ui.Element {
	return formstyle.SurfaceMode(e, formstyle.RingOnKeyboardFocus,
		variant == ControlSecondary, invalid, disabled)
}

// fieldText applies field typography and foreground.
func fieldText(e ui.Element) ui.Element {
	return formstyle.Text(e)
}

// fieldLabel associates a visible label with an already-built control element
// without rebuilding the control.
func fieldLabel(text string, required, invalid, disabled bool, target *ui.Element) ui.Element {
	return Label(text, LabelOptions{
		Required: required, Invalid: invalid, Disabled: disabled, Target: target,
	})
}
