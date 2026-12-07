package overlay

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalSize is the modal width scale.
type ModalSize uint8

const (
	// ModalMedium is 448 DIPs wide before viewport clamping.
	ModalMedium ModalSize = iota
	// ModalSmall is max-w-sm (384 DIPs).
	ModalSmall
	// ModalLarge is max-w-lg (512 DIPs).
	ModalLarge
	// ModalExtraLarge extends the scale to max-w-xl (576 DIPs).
	ModalExtraLarge
	// ModalFull fills the window without radius or shadow.
	ModalFull
	// ModalExtraSmall is 320 DIPs wide before viewport clamping.
	ModalExtraSmall
	// ModalCover fills the space its container leaves, keeping the floating
	// surface's radius and shadow.
	ModalCover
)

// ModalOptions configures a modal.
type ModalOptions struct {
	Size        ModalSize
	Backdrop    ModalBackdrop
	Title       string
	Description string
	// Header replaces the generated title/description block.
	Header func()
	// Body is the scrollable content; Footer builds the action row directly.
	// Set ButtonOptions.FullWidth for full-width actions on narrow windows.
	Body   func()
	Footer func()
	// BodyLabel names the scroll region for assistive technology.
	BodyLabel string
	// HideClose removes the top-right close button.
	HideClose bool
	// PreventDismiss keeps the modal open on backdrop press and Escape.
	PreventDismiss bool
	// OnDismiss runs when the backdrop, Escape or the close button closed
	// the modal, after Open is set false.
	OnDismiss func()
	Ref       *ui.Element
}

// dialogRelay bridges caller open state and native DialogBase dismissal.
// Native DialogBase clears its signal on backdrop click or Escape; forwarding
// that back to open allows OnDismiss to fire strictly on dismissals rather than
// programmatic open.Set(false) closes.
func dialogRelay(open *ui.Signal[bool], onDismiss func()) (shown *ui.Signal[bool], closeFn func()) {
	shown = ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) {
		if shown.Peek() != on {
			shown.Set(on)
		}
	})
	ui.Watch(shown.Get, func(on, was bool) {
		if was && !on && open.Peek() {
			open.Set(false)
			if onDismiss != nil {
				onDismiss()
			}
		}
	})
	closeFn = func() {
		open.Set(false)
		shown.Set(false)
		if onDismiss != nil {
			onDismiss()
		}
	}
	return shown, closeFn
}

func openModalLayer(open *ui.Signal[bool], blockBackdrop, blockEscape bool, onDismiss func(), fn func(back, panel ui.Element, closeFn func())) (closeFn func()) {
	shown, closeFn := dialogRelay(open, onDismiss)
	ui.DialogBase(shown, func(back, panel ui.Element) {
		if blockBackdrop {
			back.Children(func() {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					s.ZIndex(-1),
				).KeepFocus().OnPointer(func(ui.PointerEvent) {})
			})
		}
		if blockEscape {
			panel.OverlayShortcut(0, ui.KeyEscape, func() {})
			back.OverlayShortcut(0, ui.KeyEscape, func() {})
		}
		fn(back, panel, closeFn)
	})
	return closeFn
}

// Modal shows a modal over a dimmed window while open is true. The native
// dialog base keeps the focus inside, restores it to the opener, and closes on
// backdrop press or Escape unless PreventDismiss is set.
func Modal(open *ui.Signal[bool], o ModalOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	var out ui.Element
	openModalLayer(open, o.PreventDismiss, o.PreventDismiss, o.OnDismiss, func(back, panel ui.Element, closeFn func()) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		full := o.Size == ModalFull
		radius := overlayRadius()
		if full {
			radius = 0
		}
		padOf := func(w float32) float32 {
			if full {
				return 0
			}
			if w < 640 {
				return theme.Space(4)
			}
			return theme.Space(10)
		}
		availH := func() float32 {
			sz := size.Get()
			return max(float32(0), sz.Height-2*padOf(sz.Width))
		}
		paintBackdrop(back, o.Backdrop)
		back.Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				return s.Padding(padOf(size.Get().Width))
			}),
		)

		panel.Style(
			s.Radius(radius),
			s.BorderWidth(theme.Hairline),
			s.Dynamic(func() s.Attr {
				t := theme.ColorsFor(c)
				sz := size.Get()
				pad := padOf(sz.Width)
				aw := max(float32(0), sz.Width-2*pad)
				ah := max(float32(0), sz.Height-2*pad)
				var dim s.Attr
				switch {
				case full:
					dim = s.Of(s.Width(sz.Width), s.Height(sz.Height))
				case o.Size == ModalCover:
					dim = s.Of(s.Width(aw), s.MaxWidth(aw), s.Height(ah), s.MaxHeight(ah), s.MinHeight(0))
				default:
					dim = s.Of(s.Width(min(modalWidth(o.Size), aw)), s.MaxWidth(aw), s.MaxHeight(ah), s.MinHeight(0))
				}
				return s.Of(s.Background(t.Popover), s.TextColor(t.PopoverForeground), s.BorderColor(t.Border), dim)
			}),
			surfaceScaleMotionAttr(theme.Motion().Dialog, theme.Motion().EaseTravel, theme.Effects().PopupScale),
		)
		if !full {
			panelElevation(panel)
		}
		panel.Label(o.Title)
		if o.Description != "" {
			panel.Description(o.Description)
		}
		fillPanel(panel, chrome{
			title:            o.Title,
			description:      o.Description,
			header:           o.Header,
			body:             o.Body,
			footer:           o.Footer,
			bodyLabel:        o.BodyLabel,
			hideClose:        o.HideClose,
			onClose:          closeFn,
			titleStyle:       theme.H4(),
			descriptionStyle: theme.SM(),
			padding:          theme.Space(6),
			headerGap:        theme.Space(2),
			maxHeight:        availH,
			fillHeight:       full || o.Size == ModalCover,
			corners:          func() [4]float32 { return innerCorners([4]float32{radius, radius, radius, radius}) },
		})
	})
	return out
}

// modalWidth is the maximum width for a floating size. ModalFull and ModalCover
// take the space their container leaves instead.
func modalWidth(size ModalSize) float32 {
	switch size {
	case ModalExtraSmall:
		return 320
	case ModalSmall:
		return 384
	case ModalLarge:
		return 512
	case ModalExtraLarge:
		return 576
	case ModalFull, ModalCover:
		return 0
	}
	return 448
}
