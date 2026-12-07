package navigation

import (
	"strconv"

	"github.com/Cyenoch/mygoui/internal/motion"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepStatus overrides the state a step takes from its place before, at or
// after the current one.
type StepStatus uint8

const (
	// StepAuto follows StepsOptions.Current.
	StepAuto StepStatus = iota
	// StepError marks a step that failed, wherever it is.
	StepError
)

// StepsOrientation lays the steps in a row or a column.
type StepsOrientation uint8

const (
	StepsHorizontal StepsOrientation = iota
	StepsVertical
)

// StepItem is one step of a process.
type StepItem struct {
	Title       string
	Description string
	Status      StepStatus
}

// StepsOptions configures a step indicator. Current is the caller-owned
// index of the step in progress: the steps before it are completed and those
// after it upcoming; len(Items) or more completes them all. CurrentFunc supplies
// a reactive current index when set. OnSelect makes each step a button that
// reports its index.
type StepsOptions struct {
	Items       []StepItem
	Current     int
	CurrentFunc func() int
	Orientation StepsOrientation
	Label       string
	OnSelect    func(index int)
}

type stepState uint8

const (
	stepUpcoming stepState = iota
	stepCurrent
	stepCompleted
	stepFailed
)

func stepStateOf(i, current int, status StepStatus) stepState {
	switch {
	case status == StepError:
		return stepFailed
	case i < current:
		return stepCompleted
	case i == current:
		return stepCurrent
	}
	return stepUpcoming
}

// Steps shows the numbered steps of a process joined by connectors. A
// completed step shows a check in place of its number, and the current step
// is exposed as such to assistive technology. Pressable steps are each a Tab
// stop; the arrows along them move the focus, Home and End to the ends.
func Steps(o StepsOptions) ui.Element {
	c := ui.Current()
	vertical := o.Orientation == StepsVertical
	var root ui.Element
	if vertical {
		root = ui.Column().Style(s.Align(s.Stretch), s.Width(s.Fill), s.MinWidth(0))
	} else {
		root = ui.Row().Style(s.Align(s.Start), s.Gap(scale(theme.Space(2))), s.Width(s.Fill), s.MinWidth(0))
	}
	root.Role(ui.RoleList)
	if o.Label != "" {
		root.Label(o.Label)
	}
	currentOf := func() int {
		if o.CurrentFunc != nil {
			return o.CurrentFunc()
		}
		return o.Current
	}
	heads := make([]ui.Element, len(o.Items))
	root.Children(func() {
		for i, it := range o.Items {
			heads[i] = buildStep(c, o, i, it, vertical, currentOf, heads)
		}
	})
	return root
}

func buildStep(c *ui.Context, o StepsOptions, i int, it StepItem, vertical bool, currentOf func() int, heads []ui.Element) ui.Element {
	stateOf := func() stepState { return stepStateOf(i, currentOf(), it.Status) }
	last := i == len(o.Items)-1
	line := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		if stateOf() == stepCompleted {
			return t.Primary
		}
		return t.Border
	})
	connector := func(e ui.Element) ui.Element {
		return e.Style(s.Radius(1), s.Background(line.Get))
	}
	gap := scale(theme.Space(2))
	side := scale(theme.Space(6))

	itemAttrs := []s.Attr{s.Gap(gap), s.MinWidth(0)}
	if vertical {
		itemAttrs = append(itemAttrs, s.Align(s.Stretch))
	} else {
		itemAttrs = append(itemAttrs, s.Align(s.Start))
		if !last {
			itemAttrs = append(itemAttrs, s.Grow(1), s.Basis(0))
		}
	}
	item := ui.Row().Key(i).Style(itemAttrs...).Role(ui.RoleListItem)
	// A pressable step names its button; the item is only its container.
	describe := func(e ui.Element) {
		e.Label(it.Title)
		if it.Description != "" {
			e.Description(it.Description)
		}
		ui.Watch(stateOf, func(st, _ stepState) {
			if st == stepCurrent {
				e.Current(ui.CurrentStep)
			} else {
				e.Current(ui.CurrentNone)
			}
		})
	}
	if o.OnSelect == nil {
		describe(item)
	}
	var head ui.Element
	item.Children(func() {
		// pad is the room a pressable step keeps for its hover face.
		var pad float32
		headAttrs := []s.Attr{s.Direction(s.Horizontal), s.Justify(s.Start), s.Gap(gap), s.MinWidth(0), s.Shrink(1)}
		if vertical {
			headAttrs = append(headAttrs, s.Align(s.Stretch), s.Grow(1))
		} else {
			headAttrs = append(headAttrs, s.Align(s.Start))
		}
		if o.OnSelect != nil {
			pad = scale(theme.Space(1))
			headAttrs = append(headAttrs, s.Padding(pad))
			head = ui.ButtonBase().FocusRing(true).Style(
				s.Radius(theme.RadiusScale().LG),
				s.Overflow(s.Clip),
				style.DynamicBackgroundAttr(func() (s.Color, s.Color, s.Color) {
					ac := theme.ColorsFor(c).Accent
					return s.Transparent, ac, ac
				}),
			).Style(headAttrs...)
			describe(head)
			idx := i
			head.OnClick(func() { o.OnSelect(idx) })
			bindStepKeys(c, head, heads, idx, vertical)
		} else {
			head = ui.Box().Style(headAttrs...)
		}
		head.Children(func() {
			if vertical {
				rail := ui.Column().Style(s.Align(s.Center), s.Gap(scale(theme.Space(1))), s.NoShrink(true))
				rail.Children(func() {
					stepIndicator(c, i, stateOf, side)
					if !last {
						connector(ui.Box().Style(s.Width(2), s.Grow(1), s.MinHeight(scale(theme.Space(4))), s.Margin(0, 0, scale(theme.Space(1))-pad, 0)))
					}
				})
			} else {
				stepIndicator(c, i, stateOf, side)
			}
			stepText(c, it, stateOf, side, vertical && !last)
		})
		if !vertical && !last {
			// The connector sits on the indicator's center line.
			connector(ui.Box().Style(s.Height(2), s.Grow(1), s.MinWidth(scale(theme.Space(4))), s.Margin(pad+side/2-1, 0, 0, 0)))
		}
	})
	return head
}

func bindStepKeys(c *ui.Context, el ui.Element, heads []ui.Element, i int, vertical bool) {
	n := len(heads)
	move := func(step int) {
		j := ((i+step)%n + n) % n
		if heads[j].Valid() {
			heads[j].Focus()
		}
	}
	if vertical {
		el.OnShortcut(0, ui.KeyDown, func() { move(1) })
		el.OnShortcut(0, ui.KeyUp, func() { move(-1) })
	} else {
		el.OnShortcut(0, ui.KeyRight, func() {
			if c.Direction() == ui.RightToLeft {
				move(-1)
			} else {
				move(1)
			}
		})
		el.OnShortcut(0, ui.KeyLeft, func() {
			if c.Direction() == ui.RightToLeft {
				move(1)
			} else {
				move(-1)
			}
		})
	}
	el.OnShortcut(0, ui.KeyHome, func() {
		if n > 0 && heads[0].Valid() {
			heads[0].Focus()
		}
	})
	el.OnShortcut(0, ui.KeyEnd, func() {
		if n > 0 && heads[n-1].Valid() {
			heads[n-1].Focus()
		}
	})
}

func stepIndicator(c *ui.Context, i int, stateOf func() stepState, side float32) {
	dot := ui.Box().Style(
		s.Width(side), s.Height(side),
		s.Radius(side/2), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
	bg := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		switch stateOf() {
		case stepCurrent, stepCompleted:
			return t.Primary
		case stepFailed:
			return t.Destructive
		}
		return t.MutedBackground
	})
	fg := motion.Color(func() s.Color {
		t := theme.ColorsFor(c)
		switch stateOf() {
		case stepCurrent, stepCompleted:
			return t.PrimaryForeground
		case stepFailed:
			return s.RGB(255, 255, 255)
		}
		return t.MutedForeground
	})
	dot.Style(s.Background(bg.Get), s.TextColor(fg.Get))
	tick := motion.Progress(func() bool { return stateOf() == stepCompleted })
	cross := motion.Progress(func() bool { return stateOf() == stepFailed })
	glyph := scale(theme.IconSM)
	path := &ui.Path{}
	ui.Effect(func() {
		_ = tick.Get()
		_ = cross.Get()
		_ = stateOf()
		_ = theme.ColorsFor(c)
		dot.Repaint()
	})
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		tk, cr := tick.Peek(), cross.Peek()
		if tk <= 0 && cr <= 0 {
			return
		}
		st := stateOf()
		t := theme.ColorsFor(c)
		box := ui.Rect{X: r.X + (r.W-glyph)/2, Y: r.Y + (r.H-glyph)/2, W: glyph, H: glyph}
		drawCheck(p, path, box, tk, st == stepCompleted, 2, t.PrimaryForeground)
		drawCross(p, path, box, cr, st == stepFailed, 2, s.RGB(255, 255, 255))
	})
	dot.Children(func() {
		numOpacity := func() float32 { return max(0, 1-max(tick.Get(), cross.Get())) }
		ui.Show(func() bool { return numOpacity() > 0 }, func() {
			style.Text(ui.Text(strconv.Itoa(i+1)), theme.XS()).Style(
				s.FontWeight(theme.WeightMedium),
				s.FontFeatures("tnum"),
				ui.LiveOpacity(numOpacity),
			)
		})
	})
}

func stepText(c *ui.Context, it StepItem, stateOf func() stepState, side float32, spaced bool) {
	if it.Title == "" && it.Description == "" {
		return
	}
	title := theme.SM()
	// Center a one-line title on the indicator.
	top := max(0, (side-theme.Scale(title.LineHeight))/2)
	pad := s.Padding(top, 0, 0, 0)
	if spaced {
		pad = s.Padding(top, 0, scale(theme.Space(4)), 0)
	}
	body := ui.Column().Style(s.MinWidth(0), s.Shrink(1), s.Gap(scale(theme.Space(0.5))), pad)
	body.Children(func() {
		if it.Title != "" {
			style.Text(ui.Text(it.Title), title).Style(
				s.FontWeight(theme.WeightMedium),
				s.TextColor(func() s.Color {
					t := theme.ColorsFor(c)
					switch stateOf() {
					case stepUpcoming:
						return t.MutedForeground
					case stepFailed:
						return t.Destructive
					}
					return t.Foreground
				}),
			)
		}
		if it.Description != "" {
			style.Text(ui.Text(it.Description), theme.XS()).Style(
				s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			)
		}
	})
}
