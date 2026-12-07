package overlay

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertDialogOptions configures an explicit-choice alert dialog. Backdrop
// presses do not dismiss it; Escape is its cancel choice.
type AlertDialogOptions struct {
	Status mygoui.StatusColor
	// ShowIcon displays the status icon. An explicit Icon also enables it.
	ShowIcon bool
	Icon     *ui.SVG
	// HideIcon overrides ShowIcon and Icon.
	HideIcon bool
	// Size selects the desktop width. Its zero value (ModalMedium) uses
	// 512 DIPs here; set Width to 448 for the standard ModalMedium width.
	Size ModalSize
	// Width overrides Size on desktop. Narrow alerts fill the window.
	Width       float32
	Backdrop    ModalBackdrop
	Title       string
	Description string
	Body        func()
	BodyLabel   string
	// CancelLabel defaults to the library's Close message; an empty
	// ActionLabel with no OnAction leaves the confirm action out rather
	// than fabricating one.
	CancelLabel, ActionLabel string
	OnCancel, OnAction       func()
	ActionDisabled           bool
	ActionDisabledFunc       func() bool
	Destructive              bool
	// ShowClose adds a top-right cancel control, absent by default.
	ShowClose bool
	// HideClose overrides ShowClose.
	HideClose bool
	Ref       *ui.Element
}

// AlertDialog shows an alert dialog asking for an explicit choice. Backdrop
// presses are ignored; Escape cancels, as Cancel does. Cancel receives the
// initial focus.
func AlertDialog(open *ui.Signal[bool], o AlertDialogOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	cancel := func() {
		open.Set(false)
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}
	actionDisabled := func() bool {
		if o.ActionDisabledFunc != nil {
			return o.ActionDisabledFunc()
		}
		return o.ActionDisabled
	}
	accept := func() {
		if actionDisabled() {
			return
		}
		open.Set(false)
		if o.OnAction != nil {
			o.OnAction()
		}
	}
	cancelLabel := o.CancelLabel
	if cancelLabel == "" {
		cancelLabel = locale.M().Close
	}
	showAction := o.ActionLabel != "" && o.OnAction != nil

	var out ui.Element
	openModalLayer(open, true, false, o.OnCancel, func(back, panel ui.Element, _ func()) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		paintBackdrop(back, o.Backdrop)
		availW, availH := dialogViewport(back, panel, size)

		radius := overlayRadius()
		baseWidth := modalWidth(o.Size)
		if o.Size == ModalMedium {
			baseWidth = 512
		}
		if o.Width > 0 {
			baseWidth = o.Width
		}

		panel.Role(ui.RoleAlertDialog).Style(
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				t := theme.ColorsFor(c)
				aw, ah := availW(), availH()
				width := baseWidth
				if o.Size == ModalCover || o.Size == ModalFull {
					width = aw
				}
				width = min(width, aw)
				if size.Get().Width < 640 {
					width = aw
					return s.Of(
						s.Width(width), s.MaxWidth(aw), s.MaxHeight(ah),
						s.Radius(0), s.Background(t.Popover), s.TextColor(t.PopoverForeground),
						s.BorderColor(t.Border), s.BorderWidth(theme.Hairline, 0, 0, 0),
					)
				}
				return s.Of(
					s.Width(width), s.MaxWidth(aw), s.MaxHeight(ah),
					s.Radius(radius), s.Background(t.Popover), s.TextColor(t.PopoverForeground),
					s.BorderColor(t.Border), s.BorderWidth(theme.Hairline),
				)
			}),
			responsiveDialogMotionAttr(c, size),
		)
		panelElevation(panel)
		// Alert dialogs require an explicit choice: ignore backdrop presses, and
		// treat Escape as Cancel so OnCancel runs.
		panel.Label(o.Title)
		panel.OnShortcut(0, ui.KeyEscape, cancel)
		back.OnShortcut(0, ui.KeyEscape, cancel)
		if o.Description != "" {
			panel.Description(o.Description)
		}

		var icon func()
		if !o.HideIcon && (o.ShowIcon || o.Icon != nil) {
			glyph := o.Icon
			if glyph == nil {
				glyph = mygoui.StatusIcon(o.Status)
			}
			icon = statusIcon(o.Status, glyph)
		}
		cornersAt := func() [4]float32 {
			if size.Get().Width < 640 {
				return [4]float32{}
			}
			return innerCorners([4]float32{radius, radius, radius, radius})
		}

		var cancelButton ui.Element
		fillPanel(panel, chrome{
			title:            o.Title,
			description:      o.Description,
			body:             o.Body,
			bodyLabel:        o.BodyLabel,
			icon:             icon,
			hideClose:        !o.ShowClose || o.HideClose,
			onClose:          cancel,
			centerHeader:     func() bool { return size.Get().Width < 640 },
			titleStyle:       theme.H4(),
			descriptionStyle: theme.SM(),
			padding:          theme.Space(6),
			headerGap:        theme.Space(2),
			maxHeight:        availH,
			corners:          cornersAt,
			onFixedOverflow: func() {
				if cancelButton.Valid() {
					cancelButton.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}
			},
			footer: func() {
				narrowWidth := s.Dynamic(func() s.Attr {
					if size.Get().Width < 640 {
						return s.Width(s.Fill)
					}
					return s.Attr{}
				})
				cancelButton = mygoui.Button(mygoui.ButtonOptions{
					Label:   cancelLabel,
					Variant: mygoui.ButtonGhost,
					OnClick: cancel,
				}).Style(narrowWidth)
				if showAction {
					variant := mygoui.ButtonPrimary
					if o.Destructive {
						variant = mygoui.ButtonDanger
					}
					mygoui.Button(mygoui.ButtonOptions{
						Label:        o.ActionLabel,
						Variant:      variant,
						DisabledFunc: actionDisabled,
						OnClick:      accept,
					}).Style(narrowWidth)
				}
			},
		})
		cancelButton.AutoFocus()
		cancelButton.ScrollIntoView(ui.ScrollIntoViewOptions{})
	})
	return out
}
