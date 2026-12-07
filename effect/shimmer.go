package effect

import (
	"time"

	"github.com/Cyenoch/mygoui/internal/fx"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

// ShimmerOptions configures Shimmer. The zero value sweeps a highlight band.
// The loop and the band's strength are the theme's (Effects.ShimmerPeriod,
// ShimmerPeak and ShimmerPeakDark).
type ShimmerOptions struct {
	// Pulse fades the content to half and back instead of sweeping a band.
	Pulse bool
}

// Shimmer passes one highlight across e and its children while it is
// applied: use it on placeholders that stand for loading content, and stop
// applying it when the content arrives. The band is placed in the window,
// so every shimmering region moves as one.
//
// Shimmer marks e busy (Element.Busy) for assistive technology, whether
// or not the band moves; the caller names the region.
//
// Under reduced motion, high contrast or a theme period that is not
// positive, without a GPU or above the layer limit, e is drawn at rest and
// asks for no frames, as it is when Shimmer is not applied. Shimmer takes
// e's effect.
func Shimmer(e ui.Element, o ShimmerOptions) ui.Element {
	return applyShimmer(e, o, false)
}

func applyShimmer(e ui.Element, o ShimmerOptions, forced bool) ui.Element {
	c := ui.Current()
	e.Busy(true)
	installed := false
	var loop *ui.FrameLoop
	sh := &shimmer{
		pulse:  o.Pulse,
		forced: forced,
		animate: func() {
			c.Post(func() {
				if installed && loop != nil && !loop.Running() {
					loop.Start()
				}
			})
		},
	}
	loop = ui.OnFrame(func(ui.Frame) bool {
		if !installed || !sh.painted {
			sh.started = false
			return false
		}
		sh.painted = false
		e.Repaint()
		return true
	})
	loop.Stop()
	size := c.Size()
	ui.Effect(func() {
		sz := size.Get()
		tokens := theme.Effects()
		rm := theme.ReduceMotion()
		hc := c.Preferences().HighContrast
		dark := c.Theme().Dark
		if tokens.ShimmerPeriod <= 0 || rm || hc {
			if installed {
				installed = false
				loop.Stop()
				e.Effect(nil)
			}
			return
		}
		peak := tokens.ShimmerPeak
		if dark {
			peak = tokens.ShimmerPeakDark
		}
		sh.width, sh.height = sz.Width, sz.Height
		sh.period, sh.peak = tokens.ShimmerPeriod, peak
		if !installed {
			installed = true
			e.Effect(sh)
		} else {
			e.Repaint()
		}
	})
	ui.OnCleanup(func() {
		installed = false
		loop.Stop()
	})
	return e
}

type shimmer struct {
	shader        fx.Shimmer
	width, height float32
	period        time.Duration
	peak          float32
	pulse         bool
	// forced makes a headless frame run the shader, for tests.
	forced  bool
	animate func()
	started bool
	painted bool
}

func (s *shimmer) EffectMargin() ui.Point { return ui.Point{} }

func (s *shimmer) PaintEffect(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point) {
	if !gpu(p, s.forced) {
		fx.Plain(p, box, content, inset)
		return
	}
	s.painted = true
	s.shader.Paint(p, box, content, inset, s.width, s.height, fx.Phase(p.Now(), s.period), s.peak, s.pulse)
	if !s.started && s.animate != nil {
		s.started = true
		s.animate()
	}
}
