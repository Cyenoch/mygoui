// Package chart provides native, coss-themed charts inspired by Bklit's MIT
// chart catalog. Data and interaction state belong to the calling window.
package chart

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
)

// State is window-owned inspection and legend state. Set Selected to -1 to
// start without a selection. Nil Options.State makes a chart noninteractive.
type State struct {
	Selected int
	Hidden   map[string]bool
	Element  ui.Element

	selVer    *ui.Signal[uint64]
	filterVer *ui.Signal[uint64]
}

func (s *State) ensure() {
	if s == nil {
		return
	}
	if s.selVer == nil {
		s.selVer = ui.NewSignal[uint64](0)
	}
	if s.filterVer == nil {
		s.filterVer = ui.NewSignal[uint64](0)
	}
}

func (s *State) watchSel() {
	if s != nil {
		s.ensure()
		_ = s.selVer.Get()
	}
}

func (s *State) bumpSel() {
	if s != nil {
		s.ensure()
		s.selVer.Update(func(v uint64) uint64 { return v + 1 })
	}
}

// Refresh notifies charts reading s that series visibility or caller data changed.
func (s *State) Refresh() {
	if s != nil {
		s.ensure()
		s.filterVer.Update(func(v uint64) uint64 { return v + 1 })
	}
}

// Options applies to every chart. Height is unscaled DIPs (default 240).
// Indicator draws a custom selection in plot coordinates; it replaces the
// default indicator, not the chart. Draw callbacks must only paint.
type Options struct {
	Label, Description string
	Height             float32
	State              *State
	Disabled, Loading  bool
	EmptyText          string
	OnSelect           func(int)
	OnActivate         func(int)
	Indicator          func(*ui.Painter, ui.Rect, int)
	hideReadout        bool
	// navigate maps an arrow, dx and dy in screen directions, from the
	// selection to the next one; nil steps through the data in order, Right
	// and Down forward.
	navigate func(from, dx, dy int) int
	// up, when set, is what Escape does with nothing selected, as a drilled
	// sunburst going up a level.
	up func()
	// expose sets what assistive technology reads of a chart that is not a
	// plain group, as a gauge's meter.
	expose func(ui.Element)
	// attachGesture wires plot-specific pointer/scroll/pinch handlers before
	// hover inspection, and repaintWatch triggers extra repaints.
	attachGesture func(ui.Element, *plotGesture)
	repaintWatch  func()
}

// plotGesture tracks dragging state for plots with pan/zoom gestures.
type plotGesture struct {
	last     ui.Point
	dragging bool
	// dragged marks a press that moved, which then activates nothing.
	dragged bool
}

// SeriesColor resolves a series index through the host's coss chart roles.
func SeriesColor(index int) mygostyle.Color {
	return seriesColorFor(ui.Current(), index)
}

func seriesColorFor(c *ui.Context, index int) mygostyle.Color {
	t := theme.ColorsFor(c)
	colors := [...]mygostyle.Color{t.Chart1, t.Chart2, t.Chart3, t.Chart4, t.Chart5}
	return colors[((index%len(colors))+len(colors))%len(colors)]
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func number(v float64) string { return strconv.FormatFloat(v, 'g', 5, 64) }

func checkOptions(o Options) error {
	if !finite(float64(o.Height)) || o.Height < 0 {
		return fmt.Errorf("chart %q: height must be finite and nonnegative", o.Label)
	}
	return nil
}

func chartHeight(o Options) float32 {
	h := o.Height
	if h == 0 {
		h = 240
	}
	return theme.Scale(h)
}

// surface builds one native focus stop and native text for the current value.
// Hit coordinates are fractions from the top left. Geometry is build-local.
func surface(o Options, count int, describe func(int) string,
	draw func(*ui.Painter, ui.Rect, int), hit func(float32, float32) int,
) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space(2))))
	root.Children(func() {
		area := ui.Box().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.Height(chartHeight(o)),
		).Label(o.Label).Description(o.Description).Role(ui.RoleGroup).Disabled(o.Disabled)

		active := !o.Disabled && !o.Loading && count > 0
		areaDisabled := o.Disabled
		var g *plotGesture
		if o.attachGesture != nil && active {
			g = &plotGesture{}
			o.attachGesture(area, g)
		}
		if o.State != nil {
			o.State.ensure()
			area.Ref(&o.State.Element)
			if active {
				inspect(area, o, count, hit, g, func() bool { return areaDisabled })
			}
		}
		if o.Loading {
			// A loading chart is a busy region that keeps its Tab stop.
			area.Busy(true)
			if o.State != nil && !o.Disabled {
				area.Focusable()
			}
			area.Children(func() {
				mygoui.Skeleton(mygoui.SkeletonOptions{Height: chartHeight(o)}).
					Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
			})
			return
		}
		if count == 0 {
			text := o.EmptyText
			if text == "" {
				text = locale.M().NoData
			}
			area.Style(mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
				style.Text(ui.Text(text), theme.SM()).
					Style(mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }))
			})
			return
		}
		area.Value(func() string {
			sel := -1
			if o.State != nil {
				o.State.watchSel()
				sel = o.State.Selected
			}
			switch {
			case sel >= 0 && sel < count:
				return describe(sel)
			case count == 1:
				return describe(0)
			default:
				// Without a selection the value spans the data: its first and
				// last measurements.
				return describe(0) + " – " + describe(count-1)
			}
		})
		if o.expose != nil {
			o.expose(area)
		}
		if o.State != nil && o.OnActivate != nil && !o.Disabled {
			activate := func() {
				if areaDisabled || (g != nil && g.dragged) {
					return
				}
				if i := o.State.Selected; i >= 0 && i < count {
					o.OnActivate(i)
				}
			}
			area.OnClick(activate).OnShortcut(0, ui.KeyEnter, activate)
		}
		ui.Effect(func() {
			_ = theme.Version()
			if o.State != nil {
				o.State.watchSel()
			}
			if o.repaintWatch != nil {
				o.repaintWatch()
			}
			area.Repaint()
		})
		area.FocusRing(true).Draw(func(p *ui.Painter, r ui.Rect) {
			areaDisabled = p.Disabled()
			sel := -1
			if o.State != nil {
				sel = o.State.Selected
				if sel >= count || sel < -1 {
					sel = -1
				}
			}
			p.Clip(r, 0, func() {
				draw(p, r, sel)
				if o.Indicator != nil && sel >= 0 {
					o.Indicator(p, r, sel)
				}
			})
		})
		if o.State != nil && !o.hideReadout {
			showTooltip(o.State, count, describe)
		}
	})
	return root
}

func showTooltip(st *State, count int, describe func(int) string) {
	if st == nil || count <= 0 {
		return
	}
	ui.Show(func() bool {
		st.watchSel()
		return st.Selected >= 0 && st.Selected < count
	}, func() {
		tooltipFunc(func() string {
			st.watchSel()
			if st.Selected >= 0 && st.Selected < count {
				return describe(st.Selected)
			}
			return ""
		})
	})
}

// Keep the readout outside Plot's central grid cell, so axes always match the
// drawing's height rather than growing around a newly selected tooltip.
func plotFrame(o Options, axes native.Axes, count int, describe func(int) string,
	build func(ui.Element, Options),
) ui.Element {
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space(2)))
	root.Children(func() {
		inner := o
		inner.hideReadout = true
		native.Plot(axes, func(area ui.Element) { build(area, inner) }).Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.Gap(theme.Space(3)),
			mygostyle.Padding(theme.Space(2), theme.Space(4)),
		)
		if o.State != nil && !o.Disabled && !o.Loading {
			showTooltip(o.State, count, describe)
		}
	})
	return root
}

// step moves from a selection by delta through count measurements in
// order, stopping at the ends; from nothing, forward takes the first and
// back the last.
func step(from, delta, count int) int {
	if from < 0 {
		if delta > 0 {
			return 0
		}
		return count - 1
	}
	return max(0, min(count-1, from+delta))
}

func inspect(area ui.Element, o Options, count int, hit func(float32, float32) int, g *plotGesture, isDisabled func() bool) {
	area.Focusable()
	st := o.State
	if st.Selected >= count || st.Selected < -1 {
		st.Selected = -1
	}
	var ptrChosen bool
	choose := func(index int) {
		ptrChosen = false
		if st.Selected == index {
			return
		}
		st.Selected = index
		st.bumpSel()
		if o.OnSelect != nil {
			o.OnSelect(index)
		}
	}
	area.OnPointerMove(func(x, y float32) {
		if isDisabled() || (g != nil && g.dragging) {
			return
		}
		r := area.Bounds()
		if r.W <= 0 || r.H <= 0 {
			return
		}
		idx := hit(x/r.W, y/r.H)
		ptrChosen = idx >= 0
		if st.Selected != idx {
			st.Selected = idx
			st.bumpSel()
			if o.OnSelect != nil {
				o.OnSelect(idx)
			}
		}
	})
	area.OnHover(func(in bool) {
		if !in && ptrChosen {
			ptrChosen = false
			if st.Selected != -1 {
				st.Selected = -1
				st.bumpSel()
				if o.OnSelect != nil {
					o.OnSelect(-1)
				}
			}
		}
	})
	arrow := func(dx, dy int) {
		if o.navigate != nil {
			if next := o.navigate(st.Selected, dx, dy); next >= 0 {
				choose(next)
			}
			return
		}
		choose(step(st.Selected, dx+dy, count))
	}
	page := max(1, count/10)
	area.OnKey(func(e ui.KeyEvent) bool {
		if isDisabled() {
			return false
		}
		switch e.Key {
		case ui.KeyRight:
			arrow(1, 0)
			return true
		case ui.KeyLeft:
			arrow(-1, 0)
			return true
		case ui.KeyDown:
			arrow(0, 1)
			return true
		case ui.KeyUp:
			arrow(0, -1)
			return true
		case ui.KeyPageDown:
			choose(step(st.Selected, page, count))
			return true
		case ui.KeyPageUp:
			choose(step(st.Selected, -page, count))
			return true
		case ui.KeyHome:
			choose(0)
			return true
		case ui.KeyEnd:
			choose(count - 1)
			return true
		case ui.KeyEscape:
			if st.Selected >= 0 {
				choose(-1)
				return true
			}
			if o.up != nil {
				o.up()
				return true
			}
			return false
		}
		return false
	})
}

// Tooltip is a native, wrapping selection readout. Unlike a DOM overlay it
// participates in layout and cannot be clipped by a short native viewport.
func Tooltip(text string) ui.Element {
	return tooltipFunc(func() string { return text })
}

func tooltipFunc(text func() string) ui.Element {
	c := ui.Current()
	return style.Text(ui.Text(text), theme.XS()).Style(
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).PopoverForeground }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Popover }),
		mygostyle.Padding(theme.Space(2), theme.Space(3)),
		mygostyle.Radius(theme.RadiusScale().MD),
	).Role(ui.RoleStatus)
}

// LegendItem identifies a series. ID must match the series ID to filter it.
type LegendItem struct {
	ID, Label string
	Color     mygostyle.Color
}

// Legend uses native toggles; nil state gives a read-only legend.
func Legend(state *State, items []LegendItem, disabled bool) ui.Element {
	c := ui.Current()
	return ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(theme.Space(2))).Children(func() {
		for i, item := range items {
			idx := i
			it := item
			dotColor := func() mygostyle.Color {
				if it.Color != (mygostyle.Color{}) {
					return it.Color
				}
				return seriesColorFor(c, idx)
			}
			ui.Row().Key(it.ID).Style(mygostyle.Gap(theme.Space(1.5)), mygostyle.Align(mygostyle.Center)).Children(func() {
				ui.Box().Style(mygostyle.Width(8), mygostyle.Height(8), mygostyle.Radius(2), mygostyle.Background(dotColor))
				if state == nil {
					style.Text(ui.Text(it.Label), theme.XS())
					return
				}
				state.ensure()
				visible := ui.NewSignal(!state.Hidden[it.ID])
				mygoui.ToggleButton(mygoui.ToggleButtonOptions{
					Label: it.Label, Selected: visible, Disabled: disabled,
					Size: theme.ButtonSmall, Variant: mygoui.ToggleGhost,
					OnChange: func(on bool) {
						if state.Hidden == nil {
							state.Hidden = map[string]bool{}
						}
						state.Hidden[it.ID] = !on
						state.Selected = -1
						state.bumpSel()
						state.Refresh()
					}})
			})
		}
	})
}

// BrushState is an inclusive data-coordinate viewport, not a copy of samples.
type BrushState struct {
	From, To  float64
	low, high *ui.Signal[float64]
	ver       *ui.Signal[uint64]
}

func (s *BrushState) ensure() {
	if s == nil {
		return
	}
	if s.low == nil {
		s.low = ui.NewSignal(s.From)
	}
	if s.high == nil {
		s.high = ui.NewSignal(s.To)
	}
	if s.ver == nil {
		s.ver = ui.NewSignal[uint64](0)
	}
}

func (s *BrushState) watch() {
	if s != nil {
		s.ensure()
		_ = s.low.Get()
		_ = s.high.Get()
		_ = s.ver.Get()
	}
}

// Set updates the brush bounds and notifies reactive charts.
func (s *BrushState) Set(from, to float64) {
	if s == nil {
		return
	}
	s.ensure()
	s.From, s.To = from, to
	s.low.Set(from)
	s.high.Set(to)
	s.ver.Update(func(v uint64) uint64 { return v + 1 })
}

// Brush selects an ordered domain through a native two-thumb range slider.
func Brush(state *BrushState, min, max float64, disabled bool) (ui.Element, error) {
	if state == nil || !finite(min) || !finite(max) || max <= min {
		return ui.Element{}, fmt.Errorf("chart brush: state and a finite increasing domain are required")
	}
	if !finite(state.From) || !finite(state.To) {
		return ui.Element{}, fmt.Errorf("chart brush: selection must be finite")
	}
	state.ensure()
	ui.Watch(func() [2]float64 {
		return [2]float64{state.low.Get(), state.high.Get()}
	}, func(v, _ [2]float64) {
		state.From, state.To = v[0], v[1]
		state.ver.Update(func(n uint64) uint64 { return n + 1 })
	})
	return form.Slider(form.SliderOptions{
		Label: locale.M().Range, State: form.SliderState{Low: state.low, High: state.high},
		Min: min, Max: max, Disabled: disabled, HideOutput: true,
	}), nil
}

func line(p *ui.Painter, a, b ui.Point, width float32, color mygostyle.Color) {
	p.StrokePolyline([][2]float32{{a.X, a.Y}, {b.X, b.Y}}, width, color)
}

func point(r ui.Rect, x, y float32) ui.Point {
	return ui.Point{X: native.X(r, x), Y: native.Y(r, y)}
}
