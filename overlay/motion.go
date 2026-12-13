package overlay

import (
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// edgeOffset is the translation that moves a panel distance out through its
// edge. Left and right follow the layout direction, as the panel's place does.
func edgeOffset(c *ui.Context, side mygoui.Side, distance float32) (float32, float32) {
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		switch side {
		case mygoui.SideLeft:
			side = mygoui.SideRight
		case mygoui.SideRight:
			side = mygoui.SideLeft
		}
	}
	switch side {
	case mygoui.SideLeft:
		return -distance, 0
	case mygoui.SideTop:
		return 0, -distance
	case mygoui.SideBottom:
		return 0, distance
	default:
		return distance, 0
	}
}

var stillOverlayTransition = ui.Transition{
	Animation:    ui.Animation{Duration: -1},
	ExitDuration: -1,
}

func edgeMotionAttr(c *ui.Context, side mygoui.Side, distance float32, duration time.Duration, ease ui.Easing) style.Attr {
	if theme.ReduceMotionFor(c) {
		return ui.Animate(&stillOverlayTransition)
	}
	x, y := edgeOffset(c, side, distance)
	enterExit := style.Of(style.Opacity(0), style.X(x), style.Y(y))
	return style.Of(
		ui.Animate(&ui.Transition{
			Opacity:   true,
			Pose:      true,
			Animation: ui.Animation{Duration: duration, Ease: ease},
		}),
		style.Enter(enterExit),
		style.Exit(enterExit),
	)
}

func responsiveDialogMotionAttr(c *ui.Context, size ui.Reader[ui.Size]) style.Attr {
	if theme.ReduceMotionFor(c) {
		return ui.Animate(&stillOverlayTransition)
	}
	m := theme.Motion()
	scale := theme.Effects().PopupScale
	dy := theme.Space(4)
	state := style.Of(style.Opacity(0), style.Scale(scale))
	if size.Peek().Width < 640 {
		state = style.Of(style.Opacity(0), style.Y(dy))
	}
	return style.Of(
		ui.Animate(&ui.Transition{
			Opacity:   true,
			Pose:      true,
			Animation: ui.Animation{Duration: m.Dialog, Ease: m.EaseTravel},
		}),
		style.Enter(state),
		style.Exit(state),
	)
}

// surfaceMotionAttr fades an overlay over d with ease using MyGo's native
// Enter/Exit transitions. Under reduced motion overlays appear and leave at once.
func surfaceMotionAttr(d time.Duration, ease ui.Easing) style.Attr {
	if theme.ReduceMotionFor(ui.Current()) {
		return ui.Animate(&stillOverlayTransition)
	}
	fade := style.Opacity(0)
	return style.Of(
		ui.Animate(&ui.Transition{
			Opacity:   true,
			Animation: ui.Animation{Duration: d, Ease: ease},
		}),
		style.Enter(fade),
		style.Exit(fade),
	)
}

func surfaceScaleMotionAttr(d time.Duration, ease ui.Easing, scale float32) style.Attr {
	if theme.ReduceMotionFor(ui.Current()) {
		return ui.Animate(&stillOverlayTransition)
	}
	state := style.Of(style.Opacity(0), style.Scale(scale))
	return style.Of(
		ui.Animate(&ui.Transition{
			Opacity:   true,
			Pose:      true,
			Animation: ui.Animation{Duration: d, Ease: ease},
		}),
		style.Enter(state),
		style.Exit(state),
	)
}
