package mygoui

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fadeTransition fades an element in as it appears and out as it leaves. It
// moves nothing, so it also runs under reduced motion.
func fadeTransition() s.Attr {
	m := theme.Motion()
	return s.Of(
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.State, Ease: m.Ease},
			Opacity:   true,
		}),
	)
}

// appearTransition fades a message in as the caller starts building it, and
// its colors as the status changes. It has no exit: a leaving copy takes no
// room, so it would lie under the siblings that move up at once.
func appearTransition() s.Attr {
	m := theme.Motion()
	return s.Of(
		s.Enter(s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: m.State, Ease: m.Ease},
			Opacity:   true,
			Colors:    true,
		}),
	)
}

// stateIcon is a glyph that stands for a state: one that changes crossfades
// with the one it replaces. The key is the glyph, which the icon packages
// hand out as one shared value.
func stateIcon(glyph *ui.SVG) ui.Element {
	return ui.Icon(glyph).Key(glyph).Style(fadeTransition())
}
