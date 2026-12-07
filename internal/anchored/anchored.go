// Package anchored maps typed placements onto MyGo's native anchor engine.
// It owns no state and performs no measurement.
package anchored

import (
	"github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// defaultOffset matches the coss popover and picker positioners.
const defaultOffset = 4

// Side is the requested side of p, or fallback when it is unset.
func Side(p mygoui.Placement, fallback mygoui.Side) mygoui.Side {
	if p.Side == mygoui.SideAuto {
		return fallback
	}
	return p.Side
}

// Placement converts a typed Placement onto MyGo's native ui.Placement,
// falling back to the component-appropriate side when the caller leaves it unset.
func Placement(p mygoui.Placement, fallback mygoui.Side) ui.Placement {
	side := Side(p, fallback)
	offset := p.Offset
	if offset == 0 {
		offset = defaultOffset
	}
	align := s.Center
	switch p.Align {
	case mygoui.AlignStart:
		align = s.Start
	case mygoui.AlignEnd:
		align = s.End
	}
	uiSide := ui.SideBottom
	switch side {
	case mygoui.SideTop:
		uiSide = ui.SideTop
	case mygoui.SideRight:
		uiSide = ui.SideRight
	case mygoui.SideLeft:
		uiSide = ui.SideLeft
	}
	return ui.Placement{Side: uiSide, Align: align, Offset: offset}
}

// Attach places a panel beside anchor using p and fallback.
func Attach(anchor ui.Element, p mygoui.Placement, fallback mygoui.Side, fn func(panel ui.Element)) {
	ui.AttachTo(anchor, Placement(p, fallback), fn)
}
