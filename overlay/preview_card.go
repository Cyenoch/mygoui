package overlay

import (
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PreviewCardState is the caller-owned open state of a preview. Keep one state
// per anchor and window.
type PreviewCardState struct {
	Open *ui.Signal[bool]
}

func (s *PreviewCardState) ensure() {
	if s.Open == nil {
		s.Open = ui.NewSignal(false)
	}
}

// PreviewCardOptions describes rich content shown beside an anchor.
type PreviewCardOptions struct {
	Placement mygoui.Placement
	Width     float32
	Label     string
	Body      func()
	Ref       *ui.Element
}

// PreviewCard opens for pointer hover or focus and keeps its interactive
// content open while the pointer or focus moves into it. Escape and an
// outside press dismiss it through MyGo's native preview card base.
func PreviewCard(anchor ui.Element, state *PreviewCardState, o PreviewCardOptions) ui.Element {
	if state == nil {
		panic("overlay: PreviewCard requires a caller-owned state")
	}
	state.ensure()
	ui.OnCleanup(func() { state.Open.Set(false) })
	if !anchor.Valid() {
		return ui.Element{}
	}
	c := ui.Current()
	size := c.Size()
	width := o.Width
	if width <= 0 {
		width = 256
	}
	place := anchored.Placement(o.Placement, mygoui.SideBottom)
	if place.Offset == 0 {
		place.Offset = 4
	}
	want := resolveSide(o.Placement, mygoui.SideBottom)
	radius := theme.RadiusScale().LG
	var out ui.Element
	ui.PreviewCardBase(anchor, func(panel ui.Element) {
		out = panel
		if o.Ref != nil {
			panel.Ref(o.Ref)
		}
		side := func() mygoui.Side { return arrowSide(panel, anchor, want) }
		_ = side
		anchored.Surface(panel, radius)
		panel.Style(
			s.MinHeight(0),
			s.FontSize(theme.ScaleFor(c, theme.SM().Size)),
			s.Dynamic(func() s.Attr {
				sz := size.Get()
				aw := max(float32(0), sz.Width-2*theme.Space(2))
				ah := max(float32(0), sz.Height-2*theme.Space(2))
				return s.Of(s.MaxWidth(aw), s.MaxHeight(ah), s.Width(min(width, aw)), s.MinWidth(min(width, aw)))
			}),
			anchored.MotionAttr(want, true),
		)
		if o.Label != "" {
			panel.Label(o.Label)
		}
		popoverContent(PopoverOptions{Body: o.Body})
	}, ui.PreviewCardOptions{
		Placement:  place,
		Delay:      -1,
		CloseDelay: 150 * time.Millisecond,
		Open:       state.Open,
	})
	return out
}
