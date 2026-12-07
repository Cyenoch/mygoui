package overlay

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TeachingTipOptions configures an anchored coach mark.
type TeachingTipOptions struct {
	Title, Body string
	// Footer builds the action row under the body.
	Footer func()
	// Placement anchors the tip; SideAuto places it below the anchor.
	Placement mygoui.Placement
	// Width defaults to 320 DIPs.
	Width float32
	// HideClose removes the close button, leaving dismissal to Escape and
	// the footer's controls.
	HideClose bool
	// OnDismiss runs after the close button or Escape closed the tip.
	OnDismiss func()
	Ref       *ui.Element
}

// TeachingTip points a note with an arrow at its anchor while open is true.
// Without a built anchor it floats at the bottom center of the window instead,
// without an arrow. It is non-modal and takes no focus: the window stays
// usable, an outside press leaves it open, and its controls follow the anchor
// in the Tab order. Its close button, or Escape while focus is inside it, sets
// open to false; closing with focus inside returns it to the anchor.
func TeachingTip(anchor ui.Element, open *ui.Signal[bool], o TeachingTipOptions) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	var panel ui.Element

	dismiss := func() {
		hadFocus := panel.Valid() && panel.FocusWithin()
		open.Set(false)
		if o.OnDismiss != nil {
			o.OnDismiss()
		}
		if hadFocus && anchor.Valid() {
			anchor.Focus()
		}
	}

	ui.Watch(open.Get, func(on, was bool) {
		if was && !on && panel.Valid() && panel.FocusWithin() && anchor.Valid() {
			anchor.Focus()
		}
	})

	baseW := o.Width
	if baseW <= 0 {
		baseW = 320
	}

	buildPanel := func(el ui.Element, attached bool) {
		panel = el
		if o.Ref != nil {
			el.Ref(o.Ref)
		}
		el.Style(
			s.Direction(s.Vertical),
			s.Gap(theme.Space(3)),
			s.Padding(theme.Space(4)),
			s.Dynamic(func() s.Attr {
				w := min(baseW, max(float32(0), size.Get().Width-2*theme.Space(2)))
				return s.Width(w)
			}),
		).Role(ui.RoleDialog)
		switch {
		case o.Title == "":
			el.Label(o.Body)
		case o.Body == "":
			el.Label(o.Title)
		default:
			el.Label(o.Title).Description(o.Body)
		}
		anchored.Surface(el, theme.RadiusScale().LG)
		el.OnShortcut(0, ui.KeyEscape, dismiss)
		if attached {
			want := resolveSide(o.Placement, mygoui.SideBottom)
			side := func() mygoui.Side { return arrowSide(el, anchor, want) }
			el.Style(s.Dynamic(func() s.Attr {
				return anchored.MotionAttr(side(), false)
			}))
			el.Draw(func(p *ui.Painter, r ui.Rect) {
				sd := side()
				t := theme.ColorsFor(c)
				paintOutlinedArrow(p, r, sd, t.Popover, t.Border, arrowAlong(el, anchor, sd))
			})
		} else {
			el.Style(
				s.Position(s.Absolute),
				s.Bottom(theme.Space(4)),
				s.Dynamic(func() s.Attr {
					w := size.Get().Width
					pw := min(baseW, max(float32(0), w-2*theme.Space(2)))
					return s.Left((w - pw) / 2)
				}),
				anchored.MotionAttr(mygoui.SideTop, false),
			)
		}
		el.Children(func() {
			teachingTipHeader(o, dismiss)
			if o.Body != "" {
				style.Text(ui.Text(o.Body), theme.SM()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
				)
			}
			if o.Footer != nil {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.End), s.Gap(theme.Space(2))).Children(o.Footer)
			}
		})
	}

	ui.Show(open.Get, func() {
		if anchor.Valid() {
			place := o.Placement
			if place.Offset == 0 {
				place.Offset = arrowOffset
			}
			anchored.Attach(anchor, place, mygoui.SideBottom, func(p ui.Element) {
				buildPanel(p, true)
			})
			return
		}
		ui.Overlay(func() {
			buildPanel(ui.Column(), false)
		})
	})
	return panel
}

func teachingTipHeader(o TeachingTipOptions, dismiss func()) {
	if o.Title == "" && o.HideClose {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Justify(s.End), s.Gap(theme.Space(2))).Children(func() {
		if o.Title != "" {
			style.Text(ui.Text(o.Title), theme.SM()).Style(
				s.FontWeight(theme.WeightSemibold),
				s.Grow(1),
				s.Basis(0),
				s.MinWidth(0),
			).Role(ui.RoleHeading).Level(3)
		}
		if !o.HideClose {
			// Pull the button into the padding so its glyph lines up with
			// the text edge.
			mygoui.CloseButton(mygoui.CloseButtonOptions{Label: locale.M().Close, OnClick: dismiss}).Style(
				s.Margin(-theme.Space(1), 0, 0, 0),
				s.MarginEnd(-theme.Space(1)),
			)
		}
	})
}
