package mygoui

import (
	"math"
	"time"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusDotOptions configures a status indicator. The default status is a
// muted dot, as for something offline. Pulse radiates a ring from the dot,
// for something live; Breathe slowly dims and restores the dot, for
// something in progress such as connecting. Both are still under reduced
// motion.
type StatusDotOptions struct {
	Status     StatusColor
	StatusFunc func() StatusColor
	Label      string
	Pulse      bool
	Breathe    bool
}

const (
	// statusDotPeriod is one ring of the pulse.
	statusDotPeriod = 2 * time.Second
	// statusDotBreath is one dimming and restoring of the dot.
	statusDotBreath = 1600 * time.Millisecond
)

// StatusDot shows a small colored dot before an optional label. A success,
// warning, danger or info dot is an image named by its status, so the status
// does not rest on colour alone. The dot takes its own size
// only: a pulse's ring grows past it, over what is around. The motion only
// repaints the dot; a still dot asks for no frames.
func StatusDot(o StatusDotOptions) ui.Element {
	c := ui.Current()
	root := ui.Row().Style(s.MinWidth(0), s.Gap(theme.Space(2)), s.Align(s.Center))
	return root.Children(func() {
		side := theme.ScaleFor(c, theme.Space(2))
		statusOf := func() StatusColor {
			if o.StatusFunc != nil {
				return o.StatusFunc()
			}
			return o.Status
		}
		dot := statusMark(ui.Box(), statusOf()).Style(s.Width(side), s.Height(side), s.NoShrink(true))
		ink := ui.AnimateColorTo(func() s.Color {
			t := theme.ColorsFor(c)
			if st := statusOf(); st != ColorDefault {
				return statusForeground(t, st)
			}
			return t.MutedForeground
		}, ui.Animation{Duration: theme.Motion().State, Ease: theme.Motion().Ease})
		ui.Effect(func() {
			_ = ink.Get()
			dot.Repaint()
		})
		dot.Draw(func(p *ui.Painter, r ui.Rect) {
			body := ink.Peek()
			still := p.ReduceMotion()
			pulse, breathe := o.Pulse && !still, o.Breathe && !still
			switch {
			case pulse:
				phase := float32(p.Now().UnixNano()%int64(statusDotPeriod)) / float32(statusDotPeriod)
				grow := ui.EaseOut(phase)
				p.Fill(centeredSquare(r, r.W*(1+grow)), body.Alpha(0.4*(1-grow)), r.W*2)
				p.AnimationFrameRate(30)
			case breathe:
				phase := float64(p.Now().UnixNano()%int64(statusDotBreath)) / float64(statusDotBreath)
				body = body.Alpha(0.65 + 0.35*float32(math.Cos(2*math.Pi*phase)+1)/2)
				p.AnimationFrameRate(30)
			}
			p.Fill(r, body, r.W)
		})
		if o.Label != "" {
			style.Text(ui.Text(o.Label), theme.SM()).Style(
				s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
				s.MinWidth(0),
			)
		}
	})
}

func centeredSquare(r ui.Rect, side float32) ui.Rect {
	return ui.Rect{X: r.X + (r.W-side)/2, Y: r.Y + (r.H-side)/2, W: side, H: side}
}
