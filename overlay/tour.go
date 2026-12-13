package overlay

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/anchored"
	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TourStep is one stop of a tour. Anchor is the target element retained with
// .Ref(&el). A step without a built target shows its panel in the middle of the
// window without a spotlight, so the tour still goes on.
type TourStep struct {
	Anchor      *ui.Element
	Title, Body string
	// Placement is the side of the target the panel prefers, its alignment
	// along it and its gap; SideAuto prefers below. The panel takes another
	// side where it does not fit, and stays inside the window.
	Placement mygoui.Placement
}

// TourState is the caller-owned progress of a tour: whether it shows and the
// index of its current step. Keep one per tour and window.
type TourState struct {
	Open *ui.Signal[bool]
	Step *ui.Signal[int]
}

func (s *TourState) ensure() {
	if s.Open == nil {
		s.Open = ui.NewSignal(false)
	}
	if s.Step == nil {
		s.Step = ui.NewSignal(0)
	}
}

// TourOptions configures a tour.
type TourOptions struct {
	// Width is the panel's width; it defaults to 320 DIPs. The panel keeps
	// it from step to step, so only its height follows the content.
	Width float32
	// OnFinish runs after Done on the last step closed the tour; OnDismiss
	// after the close button or Escape did.
	OnFinish, OnDismiss func()
	Ref                 *ui.Element
}

const (
	tourPad     = 6
	tourDots    = 8
	tourFadeOut = 0.4
)

type tourGeometry struct {
	hole ui.Rect
	x, y float32
}

func (g tourGeometry) lerp(to tourGeometry, k float32) tourGeometry {
	mix := func(a, b float32) float32 { return a + (b-a)*k }
	return tourGeometry{
		hole: ui.Rect{X: mix(g.hole.X, to.hole.X), Y: mix(g.hole.Y, to.hole.Y), W: mix(g.hole.W, to.hole.W), H: mix(g.hole.H, to.hole.H)},
		x:    mix(g.x, to.x), y: mix(g.y, to.y),
	}
}

type tourStepPlacement struct {
	geo  tourGeometry
	side mygoui.Side
}

type tourLayerKey struct {
	leaving bool
	step    int
}

type tourView struct {
	from, shown tourGeometry
	prev        int
	focusNext   bool
}

// Tour walks state.Step through steps over a dimmed window. A spotlight cut
// out of the dim shows the step's target; one panel beside it, pointing at
// it, holds the step's title and body, the progress, Back, and Next (Done on
// the last step). On a step change the spotlight and the panel travel
// together to the next target while the content crossfades; under reduced
// motion they move at once and the content still fades.
//
// The tour is modal: presses outside its panel, the target's included, do
// nothing, and the focus stays in the panel. Right or Enter goes on, Left
// goes back (mirrored right to left), and Escape or the close button ends
// the tour; the focus then returns to where it was. Each step scrolls its
// target into view; a target still outside the window has its spotlight
// clamped to the window's edge. A Step outside steps shows nothing.
func Tour(state *TourState, steps []TourStep, o TourOptions) ui.Element {
	if state == nil {
		panic("overlay: Tour requires a caller-owned state")
	}
	state.ensure()
	if len(steps) == 0 {
		return ui.Element{}
	}
	c := ui.Current()
	winSize := c.Size()
	last := len(steps) - 1
	active := func() bool {
		if !state.Open.Get() {
			return false
		}
		at := state.Step.Get()
		return at >= 0 && at < len(steps)
	}
	baseW := o.Width
	if baseW <= 0 {
		baseW = 320
	}

	var out ui.Element
	ui.Show(active, func() {
		ui.Overlay(func() {
			view := &tourView{prev: -1}
			m := theme.Motion()
			travel := ui.NewAnimated(1, ui.Animation{Duration: m.Roll, Ease: m.EaseTravel})
			fade := ui.NewAnimated(1, ui.Animation{Duration: m.Roll, Ease: ui.Linear, NonMotion: true})

			scrim := ui.Box().Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Left(0), mygostyle.Top(0), mygostyle.Right(0), mygostyle.Bottom(0),
				surfaceMotionAttr(m.Reveal, m.Ease),
			).Modal()

			skip := func() {
				state.Open.Set(false)
				if o.OnDismiss != nil {
					o.OnDismiss()
				}
			}
			next := func() {
				if cur := state.Step.Peek(); cur < last {
					state.Step.Set(cur + 1)
					return
				}
				state.Open.Set(false)
				if o.OnFinish != nil {
					o.OnFinish()
				}
			}
			back := func() {
				if cur := state.Step.Peek(); cur > 0 {
					nextAt := cur - 1
					view.focusNext = nextAt == 0
					state.Step.Set(nextAt)
				}
			}

			stepArrow := func(forward bool) {
				if c.Direction() == ui.RightToLeft {
					forward = !forward
				}
				if forward {
					next()
				} else {
					back()
				}
			}
			scrim.OnShortcut(0, ui.KeyEscape, skip)
			scrim.OnShortcut(0, ui.KeyRight, func() { stepArrow(true) })
			scrim.OnShortcut(0, ui.KeyEnter, next)
			scrim.OnShortcut(0, ui.KeyLeft, func() { stepArrow(false) })

			var shownGeo func() (tourGeometry, mygoui.Side)

			scrim.Draw(func(p *ui.Painter, r ui.Rect) {
				shown, _ := shownGeo()
				hole := shown.hole
				radius := min(theme.RadiusScale().MD+tourPad, min(hole.W, hole.H)/2)
				pal := theme.ColorsFor(c)
				var ring mygostyle.Color
				if c.Theme().Dark {
					ring = pal.Foreground.Alpha(0.32)
				}
				paintSpotlight(p, r, hole, radius, pal.Backdrop, ring)
			})

			scrim.Children(func() {
				ui.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Top(0), mygostyle.Right(0), mygostyle.Bottom(0)).
					KeepFocus().OnClick(func() {})
				p := ui.Column()
				out = p
				if o.Ref != nil {
					p.Ref(o.Ref)
				}
				panelSize := p.Size()
				pwOf := func() float32 {
					return min(baseW, max(float32(0), winSize.Get().Width-2*theme.Space(2)))
				}
				placement := ui.NewMemo(func() tourStepPlacement {
					sz := winSize.Get()
					pw := min(baseW, max(float32(0), sz.Width-2*theme.Space(2)))
					ph := panelSize.Get().Height
					at := max(0, min(state.Step.Get(), last))
					step := steps[at]
					var bounds ui.Rect
					if step.Anchor != nil && step.Anchor.Valid() {
						bounds = step.Anchor.Bounds()
					}
					geo, sd := tourPlace(step.Placement, bounds, pw, ph, sz.Width, sz.Height, c.Direction() == ui.RightToLeft)
					return tourStepPlacement{geo: geo, side: sd}
				})

				stepNow := state.Step.Peek()
				c.Announce(fmt.Sprintf(locale.M().StepOf, stepNow+1, len(steps)))
				if a := steps[stepNow].Anchor; a != nil && a.Valid() {
					a.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}

				ui.Watch(state.Step.Get, func(at, prev int) {
					if at < 0 || at >= len(steps) {
						return
					}
					if at != prev {
						view.from = view.shown
						travel.Jump(0)
						travel.Set(1)
						p := tourSwapContent(view, prev, at, fade.Peek())
						fade.Jump(p)
						fade.Set(1)
						c.Announce(fmt.Sprintf(locale.M().StepOf, at+1, len(steps)))
						if a := steps[at].Anchor; a != nil && a.Valid() {
							a.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
					}
				})

				shownGeo = func() (tourGeometry, mygoui.Side) {
					pl := placement.Get()
					k := travel.Get()
					shown := pl.geo
					if k < 1 {
						shown = view.from.lerp(pl.geo, k)
					}
					view.shown = shown
					return shown, pl.side
				}

				ui.Effect(func() {
					_ = pwOf()
					_, _ = shownGeo()
					_ = fade.Get()
					_ = travel.Get()
					scrim.Repaint()
				})

				p.Style(
					mygostyle.Position(mygostyle.Absolute),
					mygostyle.Padding(theme.Space(4)),
					mygostyle.Gap(theme.Space(4)),
					mygostyle.Dynamic(func() mygostyle.Attr {
						pw := pwOf()
						shown, _ := shownGeo()
						return mygostyle.Of(mygostyle.Width(pw), mygostyle.Left(shown.x), mygostyle.Top(shown.y))
					}),
				).Role(ui.RoleDialog).Label(func() string {
					return steps[max(0, min(state.Step.Get(), last))].Title
				}).Description(func() string {
					return steps[max(0, min(state.Step.Get(), last))].Body
				})
				p.OnShortcut(0, ui.KeyEscape, skip)
				p.OnShortcut(0, ui.KeyRight, func() { stepArrow(true) })
				p.OnShortcut(0, ui.KeyEnter, next)
				p.OnShortcut(0, ui.KeyLeft, func() { stepArrow(false) })
				anchored.Surface(p, theme.RadiusScale().LG)
				p.Draw(func(dp *ui.Painter, r ui.Rect) {
					shown, placed := shownGeo()
					pr := ui.Rect{X: shown.x, Y: shown.y, W: r.W, H: r.H}
					if arrow, ok := tourArrowSide(pr, shown.hole, placed); ok {
						pal := theme.ColorsFor(c)
						paintOutlinedArrow(dp, r, arrow, pal.Popover, pal.Border, tourArrowAlong(pr, shown.hole, arrow))
					}
				})
				p.Children(func() {
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Start), mygostyle.Gap(theme.Space(2))).Children(func() {
						tourContent(c, view, steps, state.Step, fade)
						mygoui.CloseButton(mygoui.CloseButtonOptions{Label: locale.M().Close, OnClick: skip}).Style(
							mygostyle.Margin(-theme.Space(1), 0, 0, 0),
							mygostyle.MarginEnd(-theme.Space(1)),
						)
					})
					tourFooter(c, view, state.Step, len(steps), back, next)
				})
			})
		})
	})
	return out
}

func tourSwapContent(view *tourView, oldStep, newStep int, p float32) float32 {
	oldShown, newShown := tourFade(p)
	switch {
	case view.prev < 0 || p >= 1:
		view.prev, p = oldStep, 0
	case oldShown > 0:
	default:
		view.prev, p = oldStep, tourFadeOut*(1-newShown)
	}
	if view.prev == newStep {
		oldShown, _ = tourFade(p)
		view.prev, p = -1, tourFadeOut+(1-tourFadeOut)*oldShown
	}
	return p
}

func tourFade(p float32) (out, in float32) {
	return 1 - min(1, p/tourFadeOut), max(0, (p-tourFadeOut)/(1-tourFadeOut))
}

func tourContent(c *ui.Context, view *tourView, steps []TourStep, stepSig *ui.Signal[int], fade *ui.Animated) {
	stack := ui.Box().Style(
		mygostyle.Grow(1),
		mygostyle.Basis(0),
		mygostyle.MinWidth(0),
		mygostyle.Overflow(mygostyle.Clip),
		ui.Animate(&ui.Transition{Size: true, Animation: ui.Animation{Duration: theme.Motion().Reveal, Ease: theme.Motion().EaseTravel}}),
	)
	stack.Children(func() {
		ui.Dynamic(func() {
			at := max(0, min(stepSig.Get(), len(steps)-1))
			if view.prev >= 0 && view.prev < len(steps) {
				tourLayer(c, steps[view.prev], true).Key(tourLayerKey{leaving: true, step: view.prev}).Style(
					ui.LiveOpacity(func() float32 {
						p := fade.Get()
						if p >= 1 {
							return 0
						}
						out, _ := tourFade(p)
						return out
					}),
				)
			}
			tourLayer(c, steps[at], false).Key(tourLayerKey{leaving: false, step: at}).Style(
				ui.LiveOpacity(func() float32 {
					if view.prev < 0 {
						return 1
					}
					p := fade.Get()
					if p >= 1 {
						view.prev = -1
						return 1
					}
					_, in := tourFade(p)
					return in
				}),
			)
		})
	})
}

func tourLayer(c *ui.Context, s TourStep, leaving bool) ui.Element {
	l := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space(1)))
	if leaving {
		l.Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Top(0), mygostyle.Right(0)).AccessHidden(true)
	}
	l.Children(func() {
		if s.Title != "" {
			style.Text(ui.Text(s.Title), theme.SM()).Style(mygostyle.FontWeight(theme.WeightSemibold)).
				Role(ui.RoleHeading).Level(2)
		}
		if s.Body != "" {
			style.Text(ui.Text(s.Body), theme.SM()).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
			)
		}
	})
	return l
}

func tourFooter(c *ui.Context, view *tourView, stepSig *ui.Signal[int], count int, back, next func()) {
	m := locale.M()
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space(2))).Children(func() {
		tourProgress(c, stepSig, count).Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0))
		ui.Show(func() bool { return stepSig.Get() > 0 }, func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: m.Back, Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall, OnClick: back,
			})
		})
		var forwardEl ui.Element
		initialFocus := true
		ui.Dynamic(func() {
			hadFocus := forwardEl.Valid() && forwardEl.Focused()
			label := m.Next
			if stepSig.Get() == count-1 {
				label = m.Done
			}
			forward := mygoui.Button(mygoui.ButtonOptions{
				Label: label, Size: theme.ButtonSmall, OnClick: next,
			})
			forwardEl = forward
			if initialFocus || hadFocus || view.focusNext {
				initialFocus = false
				view.focusNext = false
				forward.AutoFocus()
			}
		})
		ui.Watch(stepSig.Get, func(at, _ int) {
			if at == 0 && view.focusNext {
				view.focusNext = false
			}
		})
	})
}

func tourProgress(c *ui.Context, stepSig *ui.Signal[int], count int) ui.Element {
	labelOf := func() string { return fmt.Sprintf(locale.M().StepOf, stepSig.Get()+1, count) }
	if count > tourDots {
		return style.Text(ui.Text(func() string {
			return strconv.Itoa(stepSig.Get()+1) + " / " + strconv.Itoa(count)
		}), theme.XS()).Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
		).ContentTransition(ui.ContentTransition{}).Label(labelOf)
	}
	row := ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space(1))).Role(ui.RoleImage).Label(labelOf)
	row.Children(func() {
		for i := range count {
			w := ui.NewAnimated(6, ui.Animation{Duration: theme.Motion().Reveal, Ease: theme.Motion().EaseTravel})
			ui.Watch(stepSig.Get, func(at, _ int) {
				if at == i {
					w.Set(16)
				} else {
					w.Set(6)
				}
			})
			dotColor := motion.Color(func() mygostyle.Color {
				t := theme.ColorsFor(c)
				if stepSig.Get() == i {
					return t.Primary
				}
				return t.MutedForeground.Alpha(0.3)
			})
			ui.Box().Style(
				mygostyle.NoShrink(true),
				mygostyle.Height(6),
				mygostyle.Radius(3),
				mygostyle.Width(w.Get),
				mygostyle.Background(dotColor.Get),
			)
		}
	})
	return row
}

func tourPlace(placement mygoui.Placement, r ui.Rect, pw, ph, w, h float32, rtl bool) (tourGeometry, mygoui.Side) {
	hole, ok := tourHole(r, w, h)
	if !ok {
		return tourGeometry{hole: ui.Rect{X: w / 2, Y: h / 2}, x: (w - pw) / 2, y: (h - ph) / 2}, mygoui.SideAuto
	}
	gap := placement.Offset
	if gap == 0 {
		gap = arrowOffset
	}
	margin := float32(theme.Space(2))
	room := map[mygoui.Side]float32{
		mygoui.SideBottom: h - margin - (hole.Y + hole.H + gap) - ph,
		mygoui.SideTop:    hole.Y - gap - margin - ph,
		mygoui.SideRight:  w - margin - (hole.X + hole.W + gap) - pw,
		mygoui.SideLeft:   hole.X - gap - margin - pw,
	}
	side := resolveSide(placement, mygoui.SideBottom)
	if room[side] < 0 {
		best := side
		for _, other := range tourFallbacks(side) {
			if room[other] >= 0 {
				best = other
				break
			}
			if room[other] > room[best] {
				best = other
			}
		}
		side = best
	}
	align := placement.Align
	if rtl && align != mygoui.AlignCenter {
		align = mygoui.AlignStart + mygoui.AlignEnd - align
	}
	var x, y float32
	switch side {
	case mygoui.SideTop, mygoui.SideBottom:
		x = tourAlign(hole.X, hole.W, pw, align)
		y = hole.Y + hole.H + gap
		if side == mygoui.SideTop {
			y = hole.Y - gap - ph
		}
	default:
		y = tourAlign(hole.Y, hole.H, ph, placement.Align)
		x = hole.X + hole.W + gap
		if side == mygoui.SideLeft {
			x = hole.X - gap - pw
		}
	}
	x = max(margin, min(x, w-margin-pw))
	y = max(margin, min(y, h-margin-ph))
	return tourGeometry{hole: hole, x: x, y: y}, side
}

func tourFallbacks(side mygoui.Side) []mygoui.Side {
	switch side {
	case mygoui.SideTop:
		return []mygoui.Side{mygoui.SideBottom, mygoui.SideRight, mygoui.SideLeft}
	case mygoui.SideLeft:
		return []mygoui.Side{mygoui.SideRight, mygoui.SideBottom, mygoui.SideTop}
	case mygoui.SideRight:
		return []mygoui.Side{mygoui.SideLeft, mygoui.SideBottom, mygoui.SideTop}
	}
	return []mygoui.Side{mygoui.SideTop, mygoui.SideRight, mygoui.SideLeft}
}

func tourAlign(start, length, size float32, align mygoui.Align) float32 {
	switch align {
	case mygoui.AlignStart:
		return start
	case mygoui.AlignEnd:
		return start + length - size
	}
	return start + (length-size)/2
}

func tourHole(r ui.Rect, w, h float32) (ui.Rect, bool) {
	if r.W <= 0 || r.H <= 0 {
		return ui.Rect{}, false
	}
	x0, y0 := max(0, r.X-tourPad), max(0, r.Y-tourPad)
	x1, y1 := min(w, r.X+r.W+tourPad), min(h, r.Y+r.H+tourPad)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, true
}

func tourArrowSide(panel, hole ui.Rect, placed mygoui.Side) (mygoui.Side, bool) {
	if hole.W < 1 || hole.H < 1 || panel.H <= 0 {
		return 0, false
	}
	gaps := map[mygoui.Side]float32{
		mygoui.SideBottom: panel.Y - (hole.Y + hole.H),
		mygoui.SideTop:    hole.Y - (panel.Y + panel.H),
		mygoui.SideRight:  panel.X - (hole.X + hole.W),
		mygoui.SideLeft:   hole.X - (panel.X + panel.W),
	}
	if gaps[placed] >= arrowHeight {
		return placed, true
	}
	best, gap := mygoui.SideAuto, float32(math.Inf(-1))
	for _, side := range []mygoui.Side{mygoui.SideBottom, mygoui.SideTop, mygoui.SideRight, mygoui.SideLeft} {
		if gaps[side] > gap {
			best, gap = side, gaps[side]
		}
	}
	return best, gap >= arrowHeight
}

func tourArrowAlong(panel, hole ui.Rect, side mygoui.Side) float32 {
	size, center, start := panel.W, hole.X+hole.W/2, panel.X
	if side == mygoui.SideLeft || side == mygoui.SideRight {
		size, center, start = panel.H, hole.Y+hole.H/2, panel.Y
	}
	margin := (arrowWidth/2 + theme.RadiusScale().LG) / size
	if margin >= 0.5 {
		return 0.5
	}
	return min(1-margin, max(margin, (center-start)/size))
}

func paintSpotlight(p *ui.Painter, r, hole ui.Rect, radius float32, color, ring mygostyle.Color) {
	if hole.W < 1 || hole.H < 1 {
		p.Fill(r, color, 0)
		return
	}
	band := 2 * (r.W + r.H)
	outer := ui.Rect{X: hole.X - band, Y: hole.Y - band, W: hole.W + 2*band, H: hole.H + 2*band}
	p.Clip(r, 0, func() { p.Border(outer, color, band, radius+band) })
	if ring.A > 0 {
		p.Border(hole, ring, 1, radius)
	}
}
