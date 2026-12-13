package navigation

import (
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/internal/touchhint"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PipsPagerOptions configures a row of pips, one per page. Index is 0-based
// and caller-owned; nil keeps it internally. MaxVisible bounds the pips built
// around the current one (default 7), however many pages there are.
type PipsPagerOptions struct {
	Index      *ui.Signal[int]
	Count      int
	MaxVisible int
	Label      string
	OnChange   func(index int)
}

// CarouselOptions configures a carousel. Index is the caller-owned 0-based
// first slide in view; nil keeps it internally. Slide builds slide index, and
// only the slides in view are built. PerView shows several slides side by
// side (default 1). Loop continues from the last slide to the first; LoopFunc
// provides reactive loop state when set.
type CarouselOptions struct {
	Index    *ui.Signal[int]
	Count    int
	Slide    func(index int)
	PerView  int
	Loop     bool
	LoopFunc func() bool
	Label    string
	OnChange func(index int)
}

type carouselNeighbourKey struct{}

type carouselState struct {
	dir        float32
	slides     ui.Element
	prevBtn    ui.Element
	nextBtn    ui.Element
	dragging   *ui.Signal[bool]
	vertical   bool
	pull       *ui.Signal[float32]
	sx, sy     float32
	lastX      float32
	lastY      float32
	lastAt     time.Time
	vel        float64
	wheelAt    time.Time
	wheelSum   float32
	wheelSpent bool
}

const (
	pipsDefaultVisible = 7

	// A drag turns a page once it carries the slides a quarter of the way,
	// or flings them faster than carouselFling DIPs a second; one that moves
	// less than carouselSlop is not yet horizontal or vertical.
	carouselFling = 500
	carouselSlop  = 6
	// A swipe on a touchpad turns one page after carouselWheelStep DIPs and
	// is over once the scrolling pauses for carouselWheelQuiet, momentum
	// included. The slides resist a pull past the ends.
	carouselWheelStep  = 48
	carouselWheelQuiet = 150 * time.Millisecond
	carouselResist     = 0.35
)

// PipsPager shows one pip per page and marks the current one. A click
// chooses a page; the pips are one focus stop whose Left and Right arrows
// move among them.
func PipsPager(o PipsPagerOptions) ui.Element {
	root := ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Role(ui.RoleGroup).FocusGroup(ui.Horizontal)
	if o.Label != "" {
		root.Label(o.Label)
	}
	index := o.Index
	if index == nil {
		index = ui.NewSignal(0)
	}
	if o.Count <= 0 {
		return root
	}
	curIndex := ui.NewMemo(func() int {
		return max(0, min(index.Get(), o.Count-1))
	})
	ui.Watch(index.Get, func(v, _ int) {
		clamped := max(0, min(v, o.Count-1))
		if clamped != v {
			index.Set(clamped)
		}
	})
	visible := ui.NewMemoFunc(func() []int {
		first, end := pipsWindow(curIndex.Get(), o.Count, o.MaxVisible)
		out := make([]int, 0, end-first)
		for i := first; i < end; i++ {
			out = append(out, i)
		}
		return out
	}, slices.Equal[[]int])

	root.Children(func() {
		ui.For(visible, func(i int) int { return i }, func(i int) {
			idx := i
			more := func() bool {
				first, end := pipsWindow(curIndex.Get(), o.Count, o.MaxVisible)
				return (idx == first && first > 0) || (idx == end-1 && end < o.Count)
			}
			pip := buildPip(idx, o.Count, func() bool { return curIndex.Get() == idx }, more).Key(idx)
			pip.OnClick(func() {
				if curIndex.Peek() == idx {
					return
				}
				index.Set(idx)
				if o.OnChange != nil {
					o.OnChange(idx)
				}
			})
		})
	})
	return root
}

// pipsWindow returns the pips to build, [first, end), centered on index.
func pipsWindow(index, count, visible int) (first, end int) {
	if visible <= 0 {
		visible = pipsDefaultVisible
	}
	if count <= visible {
		return 0, count
	}
	first = max(0, min(index-visible/2, count-visible))
	return first, first + visible
}

func buildPip(i, count int, active, more func() bool) ui.Element {
	c := ui.Current()
	side := scale(theme.Space(4))
	pip := ui.ButtonBase().Style(
		s.Width(side), s.Height(side),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Radius(side/2),
	).FocusRing(true).Label(locale.M().Page+" "+strconv.Itoa(i+1)).PositionInSet(i+1, count)
	ui.Watch(active, func(on, _ bool) {
		if on {
			pip.Current(ui.CurrentPage)
		} else {
			pip.Current(ui.CurrentNone)
		}
	})

	hovered := ui.NewSignal(false)
	pip.OnHover(func(in bool) { hovered.Set(in) })
	ink := selectionInk(active, hovered.Get,
		func() s.Color { return theme.ColorsFor(c).MutedForeground.Alpha(0.4) },
		func() s.Color { return theme.ColorsFor(c).Foreground },
		func() s.Color { return theme.ColorsFor(c).MutedForeground },
	)
	m := theme.Motion()
	dot := ui.AnimateTo(func() float32 {
		switch {
		case active():
			return theme.ScaleFor(c, theme.Space(2))
		case more():
			return theme.ScaleFor(c, theme.Space(1))
		default:
			return theme.ScaleFor(c, theme.Space(1.5))
		}
	}, ui.Animation{Duration: m.State, Ease: m.Ease})

	pip.Children(func() {
		ui.Box().Style(
			s.Width(dot.Get),
			s.Height(dot.Get),
			s.Radius(func() float32 { return dot.Get() / 2 }),
			s.Background(ink),
		)
	})
	return pip
}

// Carousel shows one slide at a time, or PerView of them, between previous
// and next buttons over a PipsPager. Left and Right step while the slides
// or the buttons have the focus; Label names the slides, which are a focus
// stop. Dragging the slides sideways or scrolling sideways over them turns
// a page, once per drag or swipe; a drag that falls short springs back, and
// a vertical one is left to the page. Slides move a slide's width as they
// come and go, and change at once under reduced motion. It never advances
// on its own.
func Carousel(o CarouselOptions) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(scale(theme.Space(2))))
	index := o.Index
	if index == nil {
		index = ui.NewSignal(0)
	}
	perView := max(o.PerView, 1)
	last := max(o.Count-perView, 0)
	current := ui.NewMemo(func() int {
		return max(0, min(index.Get(), last))
	})
	loopOf := func() bool {
		if o.LoopFunc != nil {
			return o.LoopFunc()
		}
		return o.Loop
	}
	st := &carouselState{
		dir:      1,
		dragging: ui.NewSignal(false),
		pull:     ui.NewSignal[float32](0),
	}
	ui.Watch(current.Get, func(to, from int) {
		if to > from {
			st.dir = 1
		} else if to < from {
			st.dir = -1
		}
		clamped := max(0, min(to, last))
		if index.Peek() != clamped {
			index.Set(clamped)
		}
	})

	// target is the slide a step by by goes to, if there is one.
	target := func(by int) (int, bool) {
		cur := current.Peek()
		to := cur + by
		switch {
		case to >= 0 && to <= last:
		case !loopOf():
			return cur, false
		case to < 0:
			to = last
		default:
			to = 0
		}
		return to, to != cur
	}
	goTo := func(to int) {
		cur := current.Peek()
		if to < cur {
			st.dir = -1
		} else {
			st.dir = 1
		}
		index.Set(to)
		if !loopOf() && ((to == 0 && st.prevBtn.Valid() && st.prevBtn.Focused()) ||
			(to == last && st.nextBtn.Valid() && st.nextBtn.Focused())) {
			if st.slides.Valid() {
				st.slides.Focus()
			}
		}
		if o.OnChange != nil {
			o.OnChange(to)
		}
		c.Announce(locale.M().Page + " " + strconv.Itoa(to+1))
	}
	step := func(by int) {
		if to, ok := target(by); ok {
			goTo(to)
		}
	}
	forwardOf := func() int {
		if c.Direction() == ui.RightToLeft {
			return -1
		}
		return 1
	}

	root.Children(func() {
		// The arrows step from the buttons and the slides; in the pips they
		// move the focus from pip to pip.
		row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(scale(theme.Space(2))))
		row.OnShortcut(0, ui.KeyLeft, func() { step(-forwardOf()) })
		row.OnShortcut(0, ui.KeyRight, func() { step(forwardOf()) })
		row.OnShortcut(0, ui.KeyHome, func() {
			if current.Peek() != 0 {
				goTo(0)
			}
		})
		row.OnShortcut(0, ui.KeyEnd, func() {
			if current.Peek() != last {
				goTo(last)
			}
		})
		row.Children(func() {
			carouselArrow(c, st, &st.prevBtn, locale.M().Previous, -1,
				func() bool { return !loopOf() && current.Get() <= 0 },
				func() { step(-1) })
			carouselSlides(c, o, st, current, perView, forwardOf, target, step, goTo)
			carouselArrow(c, st, &st.nextBtn, locale.M().Next, 1,
				func() bool { return !loopOf() && current.Get() >= last },
				func() { step(1) })
		})
		if last > 0 {
			pager := ui.Row().Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Gap(scale(theme.Space(2))))
			pager.Children(func() {
				PipsPager(PipsPagerOptions{Index: index, Count: last + 1, OnChange: o.OnChange})
				// Pips are a window over the pages once there are more than
				// they hold, so the position is said as well.
				if last+1 > pipsDefaultVisible {
					style.Text(ui.Text(func() string {
						return strconv.Itoa(current.Get()+1) + " / " + strconv.Itoa(last+1)
					}), theme.XS()).Style(
						s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
						s.FontFeatures("tnum"),
						s.SingleLine(true),
					).AccessHidden(true)
				}
			})
		}
	})
	return root
}

// carouselArrow builds a step button whose chevron points toward side: -1
// backward, 1 forward (flipped in right-to-left layout).
func carouselArrow(c *ui.Context, _ *carouselState, ref *ui.Element, label string, side int, disabled func() bool, onClick func()) {
	icon := func() *ui.SVG {
		s := side
		if c.Direction() == ui.RightToLeft {
			s = -s
		}
		if s < 0 {
			return lucide.ChevronLeft()
		}
		return lucide.ChevronRight()
	}
	mygoui.Button(mygoui.ButtonOptions{
		Label: label, IconFunc: icon, IconOnly: true, Variant: mygoui.ButtonOutline,
		Size: theme.ButtonSmall, DisabledFunc: disabled, OnClick: onClick, Ref: ref,
	}).Style(s.AlignSelf(s.Center))
}

// carouselSlides builds the slides in view and handles pointer drag and scroll
// gestures.
func carouselSlides(c *ui.Context, o CarouselOptions, st *carouselState, current *ui.Memo[int], perView int, forwardOf func() int, target func(by int) (int, bool), step func(by int), _ func(to int)) {
	viewport := ui.Row().Style(
		s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Stretch),
		s.Overflow(s.Clip), s.Radius(theme.RadiusScale().LG),
	).Focusable().FocusRing(true).
		Role(ui.RoleGroup).RoleDescription(locale.M().Carousel).Ref(&st.slides)
	if o.Label != "" {
		viewport.Label(o.Label)
	}
	m := theme.Motion()
	pullAnim := ui.NewAnimated(0, ui.Animation{Duration: m.Reveal, Ease: m.Ease})

	viewport.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.Mods&(ui.Ctrl|ui.Cmd|ui.Alt) != 0 || math.Abs(float64(ev.DX)) <= math.Abs(float64(ev.DY)) {
			return false
		}
		now := c.Now()
		if now.Sub(st.wheelAt) > carouselWheelQuiet {
			st.wheelSum, st.wheelSpent = 0, false
		}
		st.wheelAt = now
		if st.wheelSpent {
			return true
		}
		st.wheelSum += ev.DX
		if !ev.Precise || math.Abs(float64(st.wheelSum)) >= carouselWheelStep {
			st.wheelSpent = true
			by := 1
			if st.wheelSum < 0 {
				by = -1
			}
			step(by * forwardOf())
		}
		return true
	})

	viewport.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			st.lastX, st.lastY = ev.Window.X, ev.Window.Y
			st.lastAt = c.Now()
			st.vel = 0
			st.sx, st.sy = 0, 0
			st.vertical = false
			st.dragging.Set(true)
			st.pull.Set(0)
			touchhint.Held(true)
		case ui.PointerMove:
			if !st.dragging.Peek() {
				return
			}
			dx, dy := ev.Window.X-st.lastX, ev.Window.Y-st.lastY
			st.lastX, st.lastY = ev.Window.X, ev.Window.Y
			now := c.Now()
			if dt := now.Sub(st.lastAt).Seconds(); dt > 0 {
				st.vel = float64(dx) / dt
			}
			st.lastAt = now
			st.sx += dx
			st.sy += dy
			if !st.vertical && math.Abs(float64(st.sy)) > math.Abs(float64(st.sx)) &&
				math.Abs(float64(st.sy)) > carouselSlop {
				st.vertical = true
			}
			if !st.vertical {
				nextPull := st.pull.Peek() + dx
				st.pull.Set(nextPull)
				pullAnim.Jump(carouselPulled(nextPull, forwardOf(), target))
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !st.dragging.Peek() {
				return
			}
			touchhint.Held(false)
			pull, width := st.pull.Peek(), viewport.LayoutBounds().W
			vel := st.vel
			if c.Now().Sub(st.lastAt) > 50*time.Millisecond {
				vel = 0
			}
			st.dragging.Set(false)
			st.vertical, st.sx, st.sy = false, 0, 0
			st.pull.Set(0)
			far := width > 0 && math.Abs(float64(pull)) > float64(width)/4
			flung := math.Abs(float64(pull)) > carouselSlop && math.Abs(vel) > carouselFling && (vel < 0) == (pull < 0)
			by := forwardOf()
			if pull > 0 {
				by = -forwardOf()
			}
			if ev.Kind == ui.PointerRelease && (far || flung) {
				if _, ok := target(by); ok {
					pullAnim.Jump(0)
					step(by)
					return
				}
			}
			pullAnim.Animate(0, ui.Animation{Duration: m.Reveal, Ease: m.Ease})
		}
	})
	ui.OnCleanup(func() { touchhint.Held(false) })

	viewportSize := viewport.Size()
	viewport.Children(func() {
		track := ui.Row().Style(
			s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Stretch), s.Gap(scale(theme.Space(2))),
			ui.LivePose(ui.AnimatedPose{X: pullAnim}),
		)
		slideIndices := ui.NewMemoFunc(func() []int {
			cur := current.Get()
			end := min(cur+perView, o.Count)
			out := make([]int, 0, end-cur)
			for i := cur; i < end; i++ {
				out = append(out, i)
			}
			return out
		}, slices.Equal[[]int])

		track.Children(func() {
			ui.For(slideIndices, func(i int) int { return i }, func(i int) {
				idx := i
				slide := ui.Column().Key(idx).Style(
					s.Grow(1), s.Basis(0), s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						shift := st.dir * float32(forwardOf())
						return s.Of(
							s.Enter(s.TranslatePercent(100*shift, 0), s.Translate(theme.ScaleFor(c, theme.Space(2))*shift, 0)),
							s.Exit(s.TranslatePercent(-100*shift, 0)),
						)
					}),
					ui.Animate(&ui.Transition{
						Animation: ui.Animation{Duration: m.Page, Ease: m.Ease},
						Position:  true,
						Pose:      true,
					}),
				).Role(ui.RoleGroup).RoleDescription(locale.M().Slide).PositionInSet(idx+1, o.Count)
				slide.Children(func() { o.Slide(idx) })
			})
			ui.Show(func() bool {
				return st.dragging.Get() && perView == 1 && st.pull.Get() != 0
			}, func() {
				ui.Dynamic(func() {
					pull := st.pull.Get()
					fwd := forwardOf()
					by, side := fwd, float32(1)
					if pull > 0 {
						by, side = -fwd, -1
					}
					to, ok := target(by)
					if !ok {
						return
					}
					w := viewportSize.Get().Width
					if w <= 0 {
						w = viewport.LayoutBounds().W
					}
					gap := theme.ScaleFor(c, theme.Space(2))
					slide := ui.Column().Key(carouselNeighbourKey{}).Style(
						s.Position(s.Absolute), s.Top(0),
						s.Width(w), s.Left(side*(w+gap)),
					).Role(ui.RoleGroup).PositionInSet(to+1, o.Count).AccessHidden(true)
					slide.Children(func() { o.Slide(to) })
				})
			})
		})
	})
}

// carouselPulled is how far the slides are shown pulled: the pointer's pull,
// held back where there is no slide to go to.
func carouselPulled(pull float32, forward int, target func(by int) (int, bool)) float32 {
	by := forward
	if pull > 0 {
		by = -forward
	}
	if _, ok := target(by); ok {
		return pull
	}
	return pull * carouselResist
}
