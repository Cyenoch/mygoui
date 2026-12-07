package overlay

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TooltipOptions configures a tooltip.
type TooltipOptions struct {
	Text    string
	Content func()
	// Placement anchors the tip; SideAuto falls back above the anchor.
	Placement mygoui.Placement
	// Arrow draws a 12 DIP overlay arrow.
	Arrow bool
	Ref   *ui.Element
}

// Tooltip shows a tooltip for anchor on pointer rest or keyboard focus, and
// dismisses it with Escape or on pointer press. The native tooltip base owns
// the show timing (0.6 s rest, warm reuse within 0.4 s). Text also supplies
// the anchor's accessible description.
func Tooltip(anchor ui.Element, o TooltipOptions) ui.Element {
	if !anchor.Valid() {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	radius := theme.RadiusScale().MD
	want := resolveSide(o.Placement, mygoui.SideTop)

	desc := o.Text
	if desc == "" && o.Content != nil {
		desc = " "
	}
	ui.TooltipBase(anchor, desc, func(tip ui.Element) {
		if o.Ref != nil {
			tip.Ref(o.Ref)
		}
		side := func() mygoui.Side { return arrowSide(tip, anchor, want) }
		tip.Style(
			s.Padding(theme.Space(1), theme.Space(2)),
			s.Radius(radius),
			s.BorderWidth(theme.Hairline),
			s.Dynamic(func() s.Attr {
				sz := size.Get()
				t := theme.ColorsFor(c)
				return s.Of(
					s.MaxWidth(min(float32(320), max(float32(0), sz.Width-2*theme.Space(2)))),
					s.MaxHeight(max(float32(0), sz.Height-2*theme.Space(2))),
					s.Background(t.Popover),
					s.TextColor(t.PopoverForeground),
					s.BorderColor(t.Border),
					shadowAttr(theme.TooltipShadows(c.Theme().Dark)),
				)
			}),
			anchored.MotionAttr(want, true),
		)
		if o.Arrow {
			tip.Draw(func(p *ui.Painter, r ui.Rect) {
				sd := side()
				paintArrow(p, r, sd, theme.ColorsFor(c).Popover, arrowAlong(tip, anchor, sd))
			})
		}
		if o.Text != "" {
			tip.Label(o.Text)
		}
		tip.Children(func() {
			if o.Content != nil {
				o.Content()
				return
			}
			style.Text(ui.Text(o.Text), theme.XS()).Style(s.SingleLine(false))
		})
	})
	return ui.Element{}
}
