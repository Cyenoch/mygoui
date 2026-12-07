package anchored

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SurfaceAttr builds the coss popup face style attributes: popover fill and
// text, hairline border, radius and overlay elevation.
func SurfaceAttr(radius float32) s.Attr {
	c := ui.Current()
	return s.Of(
		s.Radius(radius),
		s.Background(func() s.Color { return theme.ColorsFor(c).Popover }),
		s.TextColor(func() s.Color { return theme.ColorsFor(c).PopoverForeground }),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.Shadow(func() []s.BoxShadow {
			return style.BoxShadows(theme.OverlayShadows(c.Theme().Dark))
		}),
	)
}

// Surface paints the coss popup face: popover fill and text, hairline
// border, radius and overlay elevation.
func Surface(panel ui.Element, radius float32) ui.Element {
	return panel.Style(SurfaceAttr(radius))
}

// Still gives e a transition that shows every change at once.
func Still(e ui.Element) ui.Element {
	return e.Style(ui.Animate(&ui.Transition{
		Animation:    ui.Animation{Duration: -1},
		ExitDuration: -1,
	}))
}

var stillTransition = ui.Transition{
	Animation:    ui.Animation{Duration: -1},
	ExitDuration: -1,
}

// MotionAttr returns enter/exit animation attributes for a popup placed on
// side. Under reduced motion overlays appear and leave at once (Still Overlay Rule).
func MotionAttr(side mygoui.Side, zoomOut bool) s.Attr {
	c := ui.Current()
	if theme.ReduceMotionFor(c) {
		return ui.Animate(&stillTransition)
	}
	m, scale := theme.Motion(), theme.Effects().PopupScale
	x, y := origin(side)
	exit := s.Exit(s.Opacity(0))
	if zoomOut {
		exit = s.Exit(s.Opacity(0), s.Scale(scale))
	}
	return s.Of(
		s.Origin(x, y),
		s.Enter(s.Opacity(0), s.Scale(scale)),
		exit,
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.Popup, Ease: m.Ease},
			Opacity:   true,
			Pose:      true,
			Flip:      true,
		}),
	)
}

// Motion applies enter/exit popup motion to panel.
func Motion(panel ui.Element, side mygoui.Side, zoomOut bool) ui.Element {
	return panel.Style(MotionAttr(side, zoomOut))
}

// origin is the point of a panel on side that faces its anchor.
func origin(side mygoui.Side) (x, y float32) {
	switch side {
	case mygoui.SideTop:
		return 0.5, 1
	case mygoui.SideLeft:
		return 1, 0.5
	case mygoui.SideRight:
		return 0, 0.5
	}
	return 0.5, 0
}
