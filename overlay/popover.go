package overlay

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverOptions configures an anchored popover.
type PopoverOptions struct {
	Title, Description string
	// Placement anchors the panel with mygoui.Placement. SideAuto falls
	// back to below the anchor; a zero Offset uses 4 DIPs.
	Placement mygoui.Placement
	// Arrow draws a 12 DIP arrow at the anchor-facing edge.
	Arrow bool
	// Width fixes the panel width; zero sizes it to its content. WidthFunc
	// resolves it dynamically (for example when scaling with TextScale). The
	// panel is capped to the window and its content scrolls when it is too tall.
	Width     float32
	WidthFunc func() float32
	// MinWidth keeps small popovers usable; zero uses 180 DIPs.
	MinWidth float32
	// Header, Body and Footer build the popover's sections.
	Header, Body, Footer func()
	// Label names the popup; Title is the fallback.
	Label string
	// Flyout opens the popover as a native flyout of the host's window, so it
	// can extend beyond the window. The flyout has no arrow and no motion of
	// its own; without a fixed Width it is at most 400 DIPs wide.
	Flyout *mygoui.FlyoutHost
	Ref    *ui.Element
	// shrinkOnExit also shrinks the panel to 98% as it fades out.
	shrinkOnExit bool
	// hover leaves focus untouched, for a card opened by hover.
	hover bool
}

// flyoutMaxWidth caps a content-sized flyout popover, which has no window
// width to fit.
const flyoutMaxWidth = 400

// Popover shows an anchored popover while open is true. It is non-modal: the
// press that dismisses it reaches what is under the pointer, and Escape or an
// outside press sets open to false. As it opens, focus moves into the panel,
// from which Tab reaches its controls, unless the anchor is a field holding
// focus; Escape returns focus to the anchor, and focus moving past the panel
// and its anchor closes it, without closing when the window becomes inactive.
func Popover(anchor ui.Element, open *ui.Signal[bool], o PopoverOptions) ui.Element {
	if open == nil || !anchor.Valid() {
		return ui.Element{}
	}
	c := ui.Current()
	label := o.Label
	if label == "" {
		label = o.Title
	}
	widthOf := func() float32 {
		if o.WidthFunc != nil {
			return o.WidthFunc()
		}
		return o.Width
	}
	flyoutBounds := func() (minW, maxW float32) {
		if w := widthOf(); w > 0 {
			return w, w
		}
		minW = o.MinWidth
		if minW == 0 {
			minW = 180
		}
		return minW, flyoutMaxWidth
	}
	if anchored.Flyout(o.Flyout, anchor, open, anchored.FlyoutSpec{
		Placement: o.Placement, Fallback: mygoui.SideBottom, Label: label,
		Bounds: flyoutBounds,
		Body:   func() { popoverContent(o) },
	}) {
		return ui.Element{}
	}

	size := c.Size()
	want := resolveSide(o.Placement, mygoui.SideBottom)
	place := anchored.Placement(o.Placement, mygoui.SideBottom)
	if place.Offset == 0 {
		place.Offset = 4
	}
	radius := theme.RadiusScale().LG
	var out ui.Element
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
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
				attrs := []s.Attr{s.MaxWidth(aw), s.MaxHeight(ah)}
				mw := o.MinWidth
				if w := widthOf(); w > 0 {
					attrs = append(attrs, s.Width(min(w, aw)))
					if mw == 0 {
						mw = w
					}
				} else if mw == 0 {
					mw = 180
				}
				if mw > 0 {
					attrs = append(attrs, s.MinWidth(min(mw, aw)))
				}
				return s.Of(attrs...)
			}),
			anchored.MotionAttr(want, o.shrinkOnExit),
		)
		if o.Arrow {
			panel.Draw(func(p *ui.Painter, r ui.Rect) {
				sd := side()
				t := theme.ColorsFor(c)
				paintOutlinedArrow(p, r, sd, t.Popover, t.Border, arrowAlong(panel, anchor, sd))
			})
		}
		if label != "" {
			panel.Label(label)
		}
		if o.Description != "" {
			panel.Description(o.Description)
		}
		popoverContent(o)
		if !o.hover {
			panel.TabStop(false).FocusRing(false)
			if !anchor.FocusWithin() || !c.FocusTakesText() {
				panel.AutoFocus()
			}
			panel.OnFocusLeave(func() {
				if !anchor.FocusWithin() && c.WindowActive().Peek() {
					open.Set(false)
				}
			})
		}
	}, place)
	return out
}

// popoverContent is the scrollable header, body and footer of a popover.
func popoverContent(o PopoverOptions) {
	c := ui.Current()
	ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(theme.Space(4))).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(3))).Children(func() {
			if o.Header != nil || o.Title != "" || o.Description != "" {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
					if o.Header != nil {
						o.Header()
						return
					}
					if o.Title != "" {
						style.Text(ui.Text(o.Title), theme.LG()).Style(s.FontWeight(theme.WeightSemibold)).
							Role(ui.RoleHeading).Level(3)
					}
					if o.Description != "" {
						style.Text(ui.Text(o.Description), theme.SM()).Style(
							s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
						)
					}
				})
			}
			if o.Body != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(o.Body)
			}
			if o.Footer != nil {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(theme.Space(2))).Children(o.Footer)
			}
		})
	})
}
