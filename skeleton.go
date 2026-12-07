package mygoui

import (
	"github.com/Cyenoch/mygoui/effect"
	"github.com/Cyenoch/mygoui/internal/fx"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkeletonAnimation selects placeholder motion; shimmer is the COSS default.
type SkeletonAnimation uint8

const (
	SkeletonShimmer SkeletonAnimation = iota
	SkeletonPulse
	SkeletonNone
)

// SkeletonOptions reserves the shape of loading content.
type SkeletonOptions struct {
	Width, Height float32
	Radius        float32
	Circle        bool
	Animation     SkeletonAnimation
}

// Skeleton paints a muted placeholder with a paint-only shimmer or pulse.
// Reduced motion and high contrast keep it still.
func Skeleton(o SkeletonOptions) ui.Element {
	c := ui.Current()
	height := o.Height
	if height <= 0 {
		height = theme.Scale(theme.IconMD)
	}
	radius := o.Radius
	if radius <= 0 {
		radius = theme.RadiusScale().SM
	}
	if o.Circle {
		radius = height / 2
	}
	attrs := []s.Attr{
		s.Height(height),
		s.NoShrink(true),
		s.Radius(radius),
		s.Overflow(s.Clip),
	}
	if o.Width > 0 {
		attrs = append(attrs, s.Width(o.Width))
	} else {
		attrs = append(attrs, s.Width(s.Fill))
	}
	e := ui.Box().Style(attrs...).Role(ui.RoleNone)
	tokens := theme.Effects()
	period := tokens.ShimmerPeriod
	if o.Animation == SkeletonNone || period <= 0 {
		return e.Style(s.Background(func() s.Color { return theme.ColorsFor(c).MutedBackground }))
	}
	fillMemo := ui.NewMemo(func() s.Color { return theme.ColorsFor(c).MutedBackground })
	if o.Animation == SkeletonPulse {
		ui.Effect(func() {
			_ = fillMemo.Get()
			e.Repaint()
		})
		// The fill loses alpha as a SkeletonGroup's content does.
		return e.Draw(func(p *ui.Painter, r ui.Rect) {
			fill := fillMemo.Peek()
			if p.ReduceMotion() || p.Preferences().HighContrast {
				p.Fill(r, fill, radius)
				return
			}
			p.Fill(r, fill.Alpha(1-fx.Pulse(fx.Phase(p.Now(), period))), radius)
			p.AnimationFrameRate(60)
		})
	}
	winSize := c.Size()
	e = e.Style(s.Background(fillMemo))
	ui.Effect(func() {
		_ = fillMemo.Get()
		_ = winSize.Get()
		e.Repaint()
	})
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || p.ReduceMotion() || p.Preferences().HighContrast {
			return
		}
		peak := tokens.ShimmerPeak
		if p.Theme().Dark {
			peak = tokens.ShimmerPeakDark
		}
		stops := []ui.GradientStop{
			{Color: s.Transparent, At: 0.4},
			{Color: s.RGBA(255, 255, 255, peak), At: 0.5},
			{Color: s.Transparent, At: 0.6},
		}
		ws := winSize.Peek()
		box := skeletonGradientBox(ws.Width, ws.Height, fx.Phase(p.Now(), period))
		p.Clip(r, radius, func() {
			p.FillGradient(box, ui.LinearGradient{Angle: 120, Stops: stops}, 0)
		})
		p.AnimationFrameRate(60)
	})
	return e
}

func skeletonGradientBox(width, height, phase float32) ui.Rect {
	return ui.Rect{X: (-1.5 + 2*phase) * width, W: 2 * width, H: height}
}

// SkeletonGroupOptions coordinates placeholder animation.
type SkeletonGroupOptions struct {
	Animation SkeletonAnimation
}

// SkeletonGroup lays out placeholders, as a busy group named by the locale's
// Loading, and animates the entire rendered subtree
// together through effect.Shimmer. Skeletons inside a group should use
// SkeletonNone. Without a GPU, above MyGo's 8192-pixel effect layer, under
// reduced motion and under high contrast the group rests; embedded web
// views do not show through it while it animates.
func SkeletonGroup(o SkeletonGroupOptions, body func()) ui.Element {
	e := ui.Column().Style(s.Gap(theme.Space(2)), s.Width(s.Fill), s.Overflow(s.Clip)).
		Role(ui.RoleGroup).Label(locale.M().Loading).Busy(true)
	e.Children(body)
	if o.Animation == SkeletonNone {
		return e
	}
	return effect.Shimmer(e, effect.ShimmerOptions{Pulse: o.Animation == SkeletonPulse})
}
