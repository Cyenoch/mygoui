// Package motion holds the two state-change helpers components share, so
// every control that changes state in place moves alike. The timing is the
// theme's: theme.Motion().
package motion

import (
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Progress returns an animated value moving from 0 to 1 as on changes, over
// the state duration. It moves nothing on screen by itself, so it runs under
// reduced motion: use it for an opacity, a colour mix or a mark drawing in.
func Progress(on func() bool) *ui.Animated {
	m := theme.Motion()
	return ui.AnimateTo(func() float32 {
		if on() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: m.State, Ease: m.Ease, NonMotion: true})
}

// Color returns an animated colour following target over the state duration.
func Color(target func() s.Color) *ui.AnimatedColor {
	m := theme.Motion()
	return ui.AnimateColorTo(target, ui.Animation{Duration: m.State, Ease: m.Ease})
}
