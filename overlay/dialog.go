package overlay

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DialogOptions configures a responsive or edge-aligned native modal panel.
type DialogOptions struct {
	// Placement.Side selects the window edge. SideAuto places the dialog
	// above center on desktop and against the bottom on narrow windows.
	// Align is ignored. Edge dialogs span the edge like a sheet.
	Placement mygoui.Placement
	Backdrop  ModalBackdrop
	Width     float32
	// Inset floats an edge-aligned dialog 16 DIPs from the window on widths
	// of 640 DIPs or more.
	Inset       bool
	Title       string
	Description string
	// Footer builds actions directly; use ButtonOptions.FullWidth on narrow windows.
	Header, Body, Footer func()
	BodyLabel            string
	HideClose            bool
	PreventDismiss       bool
	OnDismiss            func()
	Ref                  *ui.Element
}

// Dialog shows a modal panel with heading, body, footer and close control.
// It keeps and restores focus through the native modal dialog base.
func Dialog(open *ui.Signal[bool], o DialogOptions) ui.Element {
	return dialog(open, o, sheetMode{})
}

func dialog(open *ui.Signal[bool], o DialogOptions, mode sheetMode) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	slide := mode.slide
	side := resolveSide(o.Placement, mygoui.SideAuto)

	baseWidth := func() float32 {
		if mode.widthFunc != nil {
			if w := mode.widthFunc(); w > 0 {
				return w
			}
		}
		if o.Width > 0 {
			return o.Width
		}
		if side == mygoui.SideLeft || side == mygoui.SideRight {
			return 448
		}
		return 512
	}
	insetOf := func(w float32) float32 {
		if o.Inset && w >= 640 && side != mygoui.SideAuto {
			return theme.Space(4)
		}
		return 0
	}

	var out ui.Element
	openModalLayer(open, o.PreventDismiss, o.PreventDismiss, o.OnDismiss, func(back, panel ui.Element, closeFn func()) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		paintBackdrop(back, o.Backdrop)

		var availW, availH func() float32
		switch side {
		case mygoui.SideLeft, mygoui.SideRight:
			just := s.End
			if side == mygoui.SideLeft {
				just = s.Start
			}
			back.Style(
				s.Direction(s.Horizontal),
				s.Justify(just),
				s.Align(s.Stretch),
				s.Dynamic(func() s.Attr { return s.Padding(insetOf(size.Get().Width)) }),
			)
			availH = func() float32 {
				sz := size.Get()
				return max(float32(0), sz.Height-2*insetOf(sz.Width))
			}
		case mygoui.SideTop, mygoui.SideBottom:
			just := s.End
			if side == mygoui.SideTop {
				just = s.Start
			}
			back.Style(
				s.Direction(s.Vertical),
				s.Justify(just),
				s.Align(s.Stretch),
				s.Dynamic(func() s.Attr { return s.Padding(insetOf(size.Get().Width)) }),
			)
			availH = func() float32 {
				return max(float32(0), size.Get().Height-theme.Space(12))
			}
		default:
			availW, availH = dialogViewport(back, panel, size)
		}

		radius := overlayRadius()
		cornersAt := func() [4]float32 {
			w := size.Get().Width
			if insetOf(w) > 0 || side == mygoui.SideAuto && w >= 640 {
				return innerCorners([4]float32{radius, radius, radius, radius})
			}
			return [4]float32{}
		}

		var motionAttr s.Attr
		if slide {
			motionAttr = edgeMotionAttr(c, side, theme.Space(8), theme.Motion().Dialog, theme.Motion().EaseTravel)
		} else if side == mygoui.SideAuto {
			motionAttr = responsiveDialogMotionAttr(c, size)
		} else {
			motionAttr = surfaceMotionAttr(theme.Motion().Dialog, theme.Motion().EaseTravel)
		}

		panel.Style(
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				t := theme.ColorsFor(c)
				sz := size.Get()
				w, h := sz.Width, sz.Height
				inset := insetOf(w)
				bw := baseWidth()

				var attrs []s.Attr
				attrs = append(attrs,
					s.Background(t.Popover),
					s.TextColor(t.PopoverForeground),
					s.BorderColor(t.Border),
					s.BorderWidth(theme.Hairline),
				)
				switch side {
				case mygoui.SideLeft, mygoui.SideRight:
					cw := min(bw, max(float32(0), w-theme.Space(12)))
					attrs = append(attrs, s.Width(min(cw, max(float32(0), w-2*inset))), s.Height(max(float32(0), h-2*inset)))
					if inset > 0 {
						attrs = append(attrs, s.Radius(radius))
					} else {
						attrs = append(attrs, s.Radius(0))
					}
				case mygoui.SideTop, mygoui.SideBottom:
					attrs = append(attrs, s.Width(s.Fill), s.MaxHeight(max(float32(0), h-theme.Space(12))))
					if inset > 0 {
						attrs = append(attrs, s.Radius(radius))
					} else {
						attrs = append(attrs, s.Radius(0))
					}
				default:
					aw := availW()
					ah := availH()
					if w < 640 {
						attrs = append(attrs, s.Width(aw), s.MaxWidth(aw), s.MaxHeight(ah), s.Radius(0), s.BorderWidth(theme.Hairline, 0, 0, 0))
					} else {
						attrs = append(attrs, s.Width(min(bw, aw)), s.MaxWidth(aw), s.MaxHeight(ah), s.Radius(radius))
					}
				}
				return s.Of(attrs...)
			}),
			motionAttr,
		)
		panelElevation(panel)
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
			fillHeight:       side == mygoui.SideLeft || side == mygoui.SideRight,
			flush:            mode.flush,
			corners:          cornersAt,
		})
	})
	return out
}
