package overlay

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopconfirmOptions configures an anchored confirmation bubble.
type PopconfirmOptions struct {
	Title, Description string
	// ConfirmLabel and CancelLabel default to the library's Confirm and
	// Cancel messages.
	ConfirmLabel, CancelLabel string
	// Destructive marks the bubble with a warning glyph, gives the confirm
	// button the danger face and puts the initial focus on Cancel, so Enter
	// does not confirm by accident; otherwise Confirm has it.
	Destructive bool
	// Loading shows the confirm button pending while the confirmed work runs,
	// and holds the bubble: Cancel is off, and Escape and an outside press do
	// not close it.
	Loading     bool
	LoadingFunc func() bool
	// OnConfirm runs after the confirm button closed the bubble, which it
	// may keep open by setting open back to true and Loading. OnCancel runs
	// after the cancel button, Escape or an outside press closed it.
	OnConfirm, OnCancel func()
	// Placement anchors the bubble; SideAuto places it below the anchor.
	Placement mygoui.Placement
	// Width defaults to 280 DIPs.
	Width float32
	Ref   *ui.Element
}

// arrowOffset is the default gap of a panel with an arrow: the arrow and the
// usual 4 DIPs between its tip and the anchor.
const arrowOffset = arrowHeight + 4

// Popconfirm asks for confirmation of an inline action in a popover at its
// anchor while open is true. Like a popover it is non-modal: Escape or an
// outside press cancels, and the press reaches what is under the pointer.
func Popconfirm(anchor ui.Element, open *ui.Signal[bool], o PopconfirmOptions) ui.Element {
	if open == nil || !anchor.Valid() {
		return ui.Element{}
	}
	c := ui.Current()
	loading := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	width := o.Width
	if width <= 0 {
		width = 280
	}
	placement := o.Placement
	if placement.Offset == 0 {
		placement.Offset = arrowOffset
	}

	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) {
		if shown.Peek() != on {
			shown.Set(on)
		}
	})
	ui.Watch(shown.Get, func(on, was bool) {
		if was && !on {
			if loading() {
				shown.Set(true)
				return
			}
			if open.Peek() {
				open.Set(false)
				if o.OnCancel != nil {
					o.OnCancel()
				}
			}
		}
	})
	cancel := func() {
		if loading() {
			return
		}
		open.Set(false)
		shown.Set(false)
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}
	confirm := func() {
		open.Set(false)
		if o.OnConfirm != nil {
			o.OnConfirm()
		}
		if !open.Peek() && !loading() {
			shown.Set(false)
		}
	}

	size := c.Size()
	want := resolveSide(placement, mygoui.SideBottom)
	place := anchored.Placement(placement, mygoui.SideBottom)
	radius := theme.RadiusScale().LG
	var out ui.Element
	ui.PopoverBase(anchor, shown, func(panel ui.Element) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		side := func() mygoui.Side { return arrowSide(panel, anchor, want) }
		anchored.Surface(panel, radius)
		panel.Style(
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				sz := size.Get()
				aw := max(float32(0), sz.Width-2*theme.Space(2))
				ah := max(float32(0), sz.Height-2*theme.Space(2))
				return s.Of(s.MaxWidth(aw), s.MaxHeight(ah), s.Width(min(width, aw)), s.MinWidth(min(width, aw)))
			}),
			s.Dynamic(func() s.Attr {
				return anchored.MotionAttr(side(), false)
			}),
		)
		panel.Draw(func(p *ui.Painter, r ui.Rect) {
			sd := side()
			t := theme.ColorsFor(c)
			paintOutlinedArrow(p, r, sd, t.Popover, t.Border, arrowAlong(panel, anchor, sd))
		})
		panel.TabStop(false).FocusRing(false)
		if o.Title != "" {
			panel.Label(o.Title)
		}
		if o.Description != "" {
			panel.Description(o.Description)
		}
		panel.OnShortcut(0, ui.KeyEscape, cancel)
		var focusButton ui.Element
		popoverContent(PopoverOptions{
			Title: o.Title, Description: o.Description,
			Header: func() { popconfirmHeader(o) },
			Footer: func() {
				cancelButton := popconfirmButton(o.CancelLabel, locale.M().Cancel, mygoui.ButtonOutline, loading, nil, cancel)
				variant := mygoui.ButtonPrimary
				if o.Destructive {
					variant = mygoui.ButtonDanger
				}
				confirmButton := popconfirmButton(o.ConfirmLabel, locale.M().Confirm, variant, nil, loading, confirm)
				focusButton = confirmButton
				if o.Destructive {
					focusButton = cancelButton
				}
			},
		})
		focusButton.AutoFocus()
	}, place)
	return out
}

func popconfirmHeader(o PopconfirmOptions) {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(theme.Space(2))).Children(func() {
		if o.Destructive {
			iconSz := theme.ScaleFor(c, theme.IconMD)
			ui.Icon(lucide.TriangleAlert()).Style(
				s.Width(iconSz),
				s.Height(iconSz),
				s.NoShrink(true),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Destructive }),
				s.Margin(theme.Space(0.5), 0, 0, 0),
			)
		}
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
			if o.Title != "" {
				style.Text(ui.Text(o.Title), theme.SM()).Style(s.FontWeight(theme.WeightSemibold)).
					Role(ui.RoleHeading).Level(3)
			}
			if o.Description != "" {
				style.Text(ui.Text(o.Description), theme.SM()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
				)
			}
		})
	})
}

func popconfirmButton(label, fallback string, variant mygoui.ButtonVariant, disabledFunc, loadingFunc func() bool, onClick func()) ui.Element {
	if label == "" {
		label = fallback
	}
	return mygoui.Button(mygoui.ButtonOptions{
		Label: label, Variant: variant, Size: theme.ButtonSmall,
		DisabledFunc: disabledFunc, LoadingFunc: loadingFunc, OnClick: onClick,
	})
}
