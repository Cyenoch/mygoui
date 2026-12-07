package chart

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
)

// Point holds a numeric or Unix-time x coordinate and one measurement.
// A NaN Y is an explicit missing sample and breaks a line or area.
type Point struct {
	X, Y  float64
	Label string
}

type SeriesKind uint8

const (
	LineSeries SeriesKind = iota
	AreaSeries
	BarSeries
	ScatterSeries
	ProfitLossSeries
)

// Series belongs to the caller; ID is the stable legend identity.
type Series struct {
	ID, Label string
	Points    []Point
	Kind      SeriesKind
	Color     mygostyle.Color
}

// Domain is an explicit increasing numeric range.
type Domain struct{ Min, Max float64 }

// Axis configures native tick labels. Time interprets X as Unix seconds.
type Axis struct {
	Hidden bool
	Ticks  int
	Format func(float64) string
	Time   bool
}

// PlotContext is build-scoped scale information for custom marks. Do not retain
// it or its Context/Element inputs. X and Y return plot fractions.
type PlotContext struct {
	X, Y     native.Linear
	Selected int
}

// CartesianOptions composes lines, areas, bars and scatter on one shared axis.
// Stacked requires aligned x coordinates for the bar/area series. Horizontal
// is supported for bars. Brush filters by data X before domains are computed.
type CartesianOptions struct {
	Options
	Series              []Series
	SeriesFunc          func() []Series
	XAxis, YAxis        Axis
	XDomain, YDomain    *Domain
	Brush               *BrushState
	Stacked, Horizontal bool
	HideGrid            bool
	Background          BackgroundPattern
	Curve               native.Curve
	Annotations         []Annotation
	Build               func(PlotContext)
}

func Line(o CartesianOptions) (ui.Element, error) {
	return cartesian(o, LineSeries, true)
}

func Area(o CartesianOptions) (ui.Element, error) {
	return cartesian(o, AreaSeries, true)
}

func Bar(o CartesianOptions) (ui.Element, error) {
	return cartesian(o, BarSeries, true)
}

func Scatter(o CartesianOptions) (ui.Element, error) {
	return cartesian(o, ScatterSeries, true)
}

func ProfitLoss(o CartesianOptions) (ui.Element, error) {
	return cartesian(o, ProfitLossSeries, true)
}

func Composed(o CartesianOptions) (ui.Element, error) {
	return cartesian(o, LineSeries, false)
}

// LiveLine shows the latest count samples from each caller-updated series.
// No goroutine or clock is created. Zero count shows all supplied samples.
func LiveLine(o CartesianOptions, count int) (ui.Element, error) {
	if count < 0 {
		return ui.Element{}, fmt.Errorf("live line: sample count must be nonnegative")
	}
	baseSeries := o.Series
	baseFunc := o.SeriesFunc
	if baseFunc == nil {
		o.SeriesFunc = func() []Series {
			s := slices.Clone(baseSeries)
			for i := range s {
				if count > 0 && len(s[i].Points) > count {
					s[i].Points = s[i].Points[len(s[i].Points)-count:]
				}
			}
			return s
		}
	} else {
		o.SeriesFunc = func() []Series {
			s := slices.Clone(baseFunc())
			for i := range s {
				if count > 0 && len(s[i].Points) > count {
					s[i].Points = s[i].Points[len(s[i].Points)-count:]
				}
			}
			return s
		}
	}
	o.Series = o.SeriesFunc()
	return Line(o)
}

// Sparkline omits axes and grid and supports line, area or bar layers.
func Sparkline(o CartesianOptions) (ui.Element, error) {
	o.XAxis.Hidden, o.YAxis.Hidden, o.HideGrid = true, true, true
	if o.Height == 0 {
		o.Height = 48
	}
	return Composed(o)
}

func cartesian(o CartesianOptions, kind SeriesKind, force bool) (ui.Element, error) {
	if err := checkOptions(o.Options); err != nil {
		return ui.Element{}, err
	}
	if err := validateAnnotations(o.Annotations); err != nil {
		return ui.Element{}, err
	}
	if o.Curve < native.CurveLinear || o.Curve > native.CurveStep || o.Background > BackgroundLines {
		return ui.Element{}, fmt.Errorf("chart %q: unsupported curve or background", o.Label)
	}
	resolve := func(raw []Series) ([]Series, native.Linear, native.Linear, [][]native.Segment, error) {
		cloned := slices.Clone(raw)
		oCopy := o
		oCopy.Series = cloned
		ser, err := prepareSeries(oCopy, kind, force)
		if err != nil {
			return nil, native.Linear{}, native.Linear{}, nil, err
		}
		x, y, stacks, err := cartesianScales(oCopy, ser)
		if err != nil {
			return nil, native.Linear{}, native.Linear{}, nil, err
		}
		for _, annotation := range o.Annotations {
			if annotation.Kind == Weekends {
				if err := validateWeekendDomain(x); err != nil {
					return nil, native.Linear{}, native.Linear{}, nil, err
				}
			}
		}
		return ser, x, y, stacks, nil
	}

	rawInit := o.Series
	if o.SeriesFunc != nil {
		rawInit = o.SeriesFunc()
	}
	series0, x0, y0, stacks0, err := resolve(rawInit)
	if err != nil {
		return ui.Element{}, err
	}

	c := ui.Current()
	renderPlot := func(series []Series, x, y native.Linear, stacks [][]native.Segment) ui.Element {
		ctx := PlotContext{X: x, Y: y}
		xs := seriesXs(series)
		describe := func(i int) string {
			parts := []string{}
			for _, s := range series {
				for _, pt := range s.Points {
					if pt.X == xs[i] && !math.IsNaN(pt.Y) {
						label := pt.Label
						if label == "" {
							label = axisFormat(o.XAxis, pt.X)
						}
						parts = append(parts, label+" · "+s.Label+": "+axisFormat(o.YAxis, pt.Y))
					}
				}
			}
			return strings.Join(parts, "; ")
		}
		axes := Axes(ctx, o.XAxis, o.YAxis)
		if o.Horizontal {
			axes = Axes(PlotContext{X: y, Y: x}, o.YAxis, o.XAxis)
		}
		opts := o.Options
		if o.Horizontal {
			// The bars run up the plot, so Up moves forward through them.
			count := len(xs)
			opts.navigate = func(from, dx, dy int) int { return step(from, dx-dy, count) }
		}
		barCount := 0
		for _, s := range series {
			if s.Kind == BarSeries {
				barCount++
			}
		}
		return plotFrame(opts, axes, len(xs), describe, func(area ui.Element, inner Options) {
			buffers := make([]seriesPaint, len(series))
			area.Children(func() {
				surface(inner, len(xs), describe, func(p *ui.Painter, r ui.Rect, selected int) {
					t := theme.ColorsFor(c)
					textSize := theme.ScaleFor(c, 12)
					if o.Background != BackgroundSolid {
						Background(p, r, mygostyle.Transparent, t.Border, o.Background)
					}
					if !o.HideGrid {
						gridCtx := ctx
						if o.Horizontal {
							gridCtx.X, gridCtx.Y = y, x
						}
						Grid(p, r, gridCtx, t.Border)
					}
					for _, annotation := range o.Annotations {
						drawAnnotation(p, r, ctx, annotation, t, textSize)
					}
					barIndex := 0
					for i, s := range series {
						color := s.Color
						if color == (mygostyle.Color{}) || !s.Color.IsSet() {
							color = seriesColorFor(c, i)
						}
						drawSeries(p, r, ctx, s, barIndex, barCount, o, stacks[i], color, t, &buffers[i])
						if s.Kind == BarSeries {
							barIndex++
						}
						if selected >= 0 && o.Indicator == nil && !o.Horizontal {
							for _, pt := range s.Points {
								if pt.X != xs[selected] || math.IsNaN(pt.Y) {
									continue
								}
								a := point(r, x.At(pt.X), y.At(pt.Y))
								p.Fill(ui.Rect{X: a.X - 4, Y: a.Y - 4, W: 8, H: 8}, color, 4)
							}
						}
					}
					if selected >= 0 && o.Indicator == nil {
						v := x.At(xs[selected])
						if o.Horizontal {
							p.Line(r.X, native.Y(r, v), r.X+r.W, native.Y(r, v), 1, t.Ring)
						} else {
							p.Line(native.X(r, v), r.Y, native.X(r, v), r.Y+r.H, 1, t.Ring)
						}
					}
				}, func(px, py float32) int {
					if kind == ScatterSeries && force {
						best, distance := -1, math.Inf(1)
						r := o.State.Element.Bounds()
						for _, s := range series {
							for _, pt := range s.Points {
								if math.IsNaN(pt.Y) {
									continue
								}
								dx, dy := float64((x.At(pt.X)-px)*r.W), float64((1-y.At(pt.Y)-py)*r.H)
								if d := dx*dx + dy*dy; d < distance {
									best, _ = slices.BinarySearch(xs, pt.X)
									distance = d
								}
							}
						}
						return best
					}
					if o.Horizontal {
						px = 1 - py
					}
					v := x.Invert(px)
					i, _ := slices.BinarySearch(xs, v)
					if i > 0 && (i == len(xs) || v-xs[i-1] < xs[i]-v) {
						i--
					}
					return min(len(xs)-1, i)
				})
				if o.Build != nil {
					ctx.Selected = -1
					if o.State != nil {
						ctx.Selected = o.State.Selected
					}
					o.Build(ctx)
				}
			})
		})
	}

	if o.State == nil && o.Brush == nil && o.SeriesFunc == nil {
		return renderPlot(series0, x0, y0, stacks0), nil
	}
	o.State.ensure()
	o.Brush.ensure()

	root := ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0))
	first := true
	root.Children(func() {
		ui.DynamicOn(func() uint64 {
			var key uint64
			if o.State != nil {
				key ^= o.State.filterVer.Get() * 1315423911
			}
			if o.Brush != nil {
				o.Brush.watch()
				key ^= o.Brush.ver.Get() * 2654435761
			}
			return key
		}, func(_ uint64) {
			if first {
				first = false
				renderPlot(series0, x0, y0, stacks0)
				return
			}
			hadFocus := o.State != nil && o.State.Element.Valid() && o.State.Element.Focused()
			raw := o.Series
			if o.SeriesFunc != nil {
				raw = o.SeriesFunc()
			}
			ser, x, y, stacks, err := resolve(raw)
			if err != nil {
				return
			}
			renderPlot(ser, x, y, stacks)
			if hadFocus && o.State != nil && o.State.Element.Valid() {
				o.State.Element.Focus()
			}
		})
	})
	return root, nil
}

// seriesXs returns the distinct X coordinates of series in increasing order.
// Each series is already increasing, and usually shares the X of the first.
func seriesXs(series []Series) []float64 {
	var xs []float64
	for i, s := range series {
		if i > 0 && sameXs(xs, s.Points) {
			continue
		}
		xs = mergeXs(xs, s.Points)
	}
	return xs
}

func sameXs(xs []float64, points []Point) bool {
	if len(xs) != len(points) {
		return false
	}
	for i, pt := range points {
		if pt.X != xs[i] {
			return false
		}
	}
	return true
}

// mergeXs merges increasing xs and the increasing X of points, once each.
func mergeXs(xs []float64, points []Point) []float64 {
	out := make([]float64, 0, len(xs)+len(points))
	i, j := 0, 0
	for i < len(xs) || j < len(points) {
		switch {
		case j == len(points) || (i < len(xs) && xs[i] < points[j].X):
			out = append(out, xs[i])
			i++
		case i == len(xs) || points[j].X < xs[i]:
			out = append(out, points[j].X)
			j++
		default:
			out = append(out, xs[i])
			i++
			j++
		}
	}
	return out
}

func prepareSeries(o CartesianOptions, kind SeriesKind, force bool) ([]Series, error) {
	if o.Brush != nil && (!finite(o.Brush.From) || !finite(o.Brush.To) || o.Brush.To < o.Brush.From) {
		return nil, fmt.Errorf("chart %q: invalid brush domain", o.Label)
	}
	result := make([]Series, 0, len(o.Series))
	ids := make(map[string]bool, len(o.Series))
	for si, input := range o.Series {
		if input.ID == "" || ids[input.ID] {
			return nil, fmt.Errorf("chart %q: series %d needs a unique nonempty ID", o.Label, si)
		}
		ids[input.ID] = true
		s := input
		if force {
			s.Kind = kind
		}
		if s.Kind > ProfitLossSeries || (o.Horizontal && s.Kind != BarSeries) {
			return nil, fmt.Errorf("chart %q: unsupported series kind/orientation for %q", o.Label, s.ID)
		}
		// The caller's points are read, never copied: a build runs per frame.
		for i, pt := range input.Points {
			if !finite(pt.X) || math.IsInf(pt.Y, 0) || (i > 0 && pt.X <= input.Points[i-1].X) {
				return nil, fmt.Errorf("chart %q: series %q point %d needs finite increasing X and finite or missing Y", o.Label, s.ID, i)
			}
		}
		if o.Brush != nil {
			from, _ := slices.BinarySearchFunc(s.Points, o.Brush.From, func(pt Point, x float64) int { return cmp.Compare(pt.X, x) })
			to, found := slices.BinarySearchFunc(s.Points, o.Brush.To, func(pt Point, x float64) int { return cmp.Compare(pt.X, x) })
			if found {
				to++
			}
			s.Points = s.Points[from:max(from, to)]
		}
		if o.State == nil || !o.State.Hidden[s.ID] {
			result = append(result, s)
		}
	}
	return result, nil
}

// extent is the running range of the values added to it, skipping NaN.
type extent struct{ lo, hi float64 }

func newExtent() extent { return extent{math.Inf(1), math.Inf(-1)} }

func (e *extent) add(values ...float64) {
	for _, v := range values {
		if !math.IsNaN(v) {
			e.lo, e.hi = min(e.lo, v), max(e.hi, v)
		}
	}
}

func cartesianScales(o CartesianOptions, series []Series) (native.Linear, native.Linear, [][]native.Segment, error) {
	xe, ye := newExtent(), newExtent()
	ye.add(0)
	var values [][]float64
	if o.Stacked {
		values = make([][]float64, len(series))
	}
	for i, s := range series {
		if o.Stacked {
			if i > 0 && len(s.Points) != len(series[0].Points) {
				return native.Linear{}, native.Linear{}, nil, fmt.Errorf("chart %q: stacked series must have aligned X coordinates", o.Label)
			}
			if s.Kind != BarSeries && s.Kind != AreaSeries {
				return native.Linear{}, native.Linear{}, nil, fmt.Errorf("chart %q: stacking requires bar or area series", o.Label)
			}
			values[i] = make([]float64, len(s.Points))
		}
		for j, pt := range s.Points {
			if o.Stacked {
				if i > 0 && pt.X != series[0].Points[j].X {
					return native.Linear{}, native.Linear{}, nil, fmt.Errorf("chart %q: stacked series must have aligned X coordinates", o.Label)
				}
				values[i][j] = pt.Y
			}
			xe.add(pt.X)
			ye.add(pt.Y)
		}
	}
	for _, a := range o.Annotations {
		if a.Kind == ProjectionLine {
			xe.add(a.X1, a.X2)
			ye.add(a.Y1, a.Y2)
		}
		if a.Kind == Band {
			for i, pt := range a.Points {
				xe.add(pt.X)
				ye.add(pt.Y, a.Upper[i].Y)
			}
		}
	}
	stacks := make([][]native.Segment, len(series))
	if o.Stacked {
		stacks = native.Stack(values, native.StackStandard)
		for _, stack := range stacks {
			for _, v := range stack {
				if !finite(v.Lo) || !finite(v.Hi) {
					return native.Linear{}, native.Linear{}, nil, fmt.Errorf("chart %q: stacked values overflow", o.Label)
				}
				ye.add(v.Lo, v.Hi)
			}
		}
	}
	x, err := scaleExtent(xe, o.XDomain)
	if err != nil {
		return x, native.Linear{}, nil, err
	}
	if o.XDomain == nil && xe.lo < xe.hi {
		step := math.Inf(1)
		for _, s := range series {
			if s.Kind == BarSeries {
				for i := 1; i < len(s.Points); i++ {
					step = min(step, s.Points[i].X-s.Points[i-1].X)
				}
			}
		}
		if finite(step) {
			x.Lo -= step / 2
			x.Hi += step / 2
		}
	}
	y, err := scaleExtent(ye, o.YDomain)
	return x, y, stacks, err
}

func scale(values []float64, domain *Domain) (native.Linear, error) {
	e := newExtent()
	e.add(values...)
	return scaleExtent(e, domain)
}

func scaleExtent(e extent, domain *Domain) (native.Linear, error) {
	lo, hi := e.lo, e.hi
	if lo > hi {
		lo, hi = 0, 1
	}
	if lo == hi {
		lo, hi = lo-0.5, hi+0.5
	}
	if domain != nil {
		lo, hi = domain.Min, domain.Max
		if !finite(lo) || !finite(hi) || hi <= lo {
			return native.Linear{}, fmt.Errorf("chart: domain must be finite and increasing")
		}
	}
	if !finite(lo) || !finite(hi) || !finite(hi-lo) || hi <= lo {
		return native.Linear{}, fmt.Errorf("chart: numeric extent is not representable")
	}
	return native.NewLinear(lo, hi), nil
}

func axisFormat(a Axis, v float64) string {
	if a.Format != nil {
		return a.Format(v)
	}
	if a.Time {
		return time.Unix(int64(v), 0).UTC().Format("Jan 02")
	}
	return number(v)
}

// Axes returns styled native axes for a custom Plot as well as built-in charts.
func Axes(ctx PlotContext, x, y Axis) native.Axes {
	ticks := func(s native.Linear, a Axis) []native.Tick {
		if a.Hidden {
			return nil
		}
		n := a.Ticks
		if n <= 0 {
			n = 4
		}
		s.Format = func(v float64) string { return axisFormat(a, v) }
		return s.Ticks(n)
	}
	c := ui.Current()
	return native.Axes{Left: ticks(ctx.Y, y), Bottom: ticks(ctx.X, x),
		Label: func(_ native.Side, tick native.Tick) {
			style.Text(ui.Text(tick.Label), theme.XS()).Style(
				mygostyle.SingleLine(true),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }),
			)
		}}
}

// seriesPaint keeps one series' paint buffers between frames, so painting
// it again refills them instead of allocating.
type seriesPaint struct {
	path                      ui.Path
	xs, ys, low, thinX, thinY []float32
}

func drawSeries(p *ui.Painter, r ui.Rect, ctx PlotContext, s Series, index, count int,
	o CartesianOptions, stack []native.Segment, color mygostyle.Color, t theme.Palette, buf *seriesPaint,
) {
	xs, ys, low := buf.xs[:0], buf.ys[:0], buf.low[:0]
	for i, pt := range s.Points {
		x, y, lo := ctx.X.At(pt.X), ctx.Y.At(pt.Y), ctx.Y.At(0)
		if len(stack) > 0 {
			y, lo = ctx.Y.At(stack[i].Hi), ctx.Y.At(stack[i].Lo)
			if math.IsNaN(pt.Y) {
				y, lo = float32(math.NaN()), float32(math.NaN())
			}
		}
		xs, ys, low = append(xs, x), append(ys, y), append(low, lo)
	}
	buf.xs, buf.ys, buf.low = xs, ys, low
	switch s.Kind {
	case AreaSeries:
		if columns := max(1, int(r.W)); len(xs) > int(r.W)*4 {
			if len(stack) == 0 {
				// Unstacked areas share one baseline, so the outline can thin.
				buf.thinX, buf.thinY = native.MinMax(buf.thinX, buf.thinY, xs, ys, columns)
				xs, ys = buf.thinX, buf.thinY
				low = low[:len(xs)]
			} else {
				xs, low, ys = thinBand(xs, low, ys, columns)
			}
		}
		p.FillPath(native.Area(r, xs, low, ys, o.Curve), color.Alpha(0.18))
		p.StrokePath(native.LineInto(&buf.path, r, xs, ys, o.Curve), 2, color)
	case LineSeries:
		drawX, drawY := xs, ys
		if len(xs) > int(r.W)*4 {
			buf.thinX, buf.thinY = native.MinMax(buf.thinX, buf.thinY, xs, ys, max(1, int(r.W)))
			drawX, drawY = buf.thinX, buf.thinY
		}
		p.StrokePath(native.LineInto(&buf.path, r, drawX, drawY, o.Curve), 2, color)
		if len(xs) == 1 {
			a := point(r, xs[0], ys[0])
			p.Fill(ui.Rect{X: a.X - 3, Y: a.Y - 3, W: 6, H: 6}, color, 3)
		}
	case ProfitLossSeries:
		drawProfitLoss(p, r, xs, ys, ctx.Y.At(0), t)
	case ScatterSeries:
		for i := range xs {
			if !math.IsNaN(s.Points[i].Y) {
				a := point(r, xs[i], ys[i])
				p.Fill(ui.Rect{X: a.X - 4, Y: a.Y - 4, W: 8, H: 8}, color, 4)
			}
		}
	case BarSeries:
		step := float32(1)
		for i := 1; i < len(xs); i++ {
			step = min(step, xs[i]-xs[i-1])
		}
		width, offset := step*0.7, float32(0)
		if !o.Stacked {
			width /= float32(max(1, count))
			offset = width * (float32(index) - float32(count-1)/2)
		}
		for i := range xs {
			if math.IsNaN(s.Points[i].Y) {
				continue
			}
			a, b := point(r, xs[i]+offset-width/2, low[i]), point(r, xs[i]+offset+width/2, ys[i])
			if o.Horizontal {
				a, b = point(r, low[i], xs[i]+offset-width/2), point(r, ys[i], xs[i]+offset+width/2)
			}
			p.Fill(ui.Rect{X: min(a.X, b.X), Y: min(a.Y, b.Y), W: max(1, abs(a.X-b.X)), H: max(1, abs(a.Y-b.Y))}, color, 2)
		}
	}
}

// thinBand keeps, per pixel column, the points holding the extremes of both
// edges of a stacked band, the ends of each defined run and one missing sample
// between runs. Both edges keep the same points, so the band stays closed and
// meets the bands beside it. It compacts xs, lo and hi in place: every kept
// index is at or after the slot it moves to.
func thinBand(xs, lo, hi []float32, columns int) ([]float32, []float32, []float32) {
	n, out := len(xs), 0
	keep := func(i int) {
		xs[out], lo[out], hi[out] = xs[i], lo[i], hi[i]
		out++
	}
	column := func(i int) int { return int(math.Floor(float64(xs[i]) * float64(columns))) }
	missing := func(i int) bool { return math.IsNaN(float64(hi[i])) }
	runStart := true
	for i := 0; i < n; {
		if missing(i) {
			keep(i)
			for i < n && missing(i) {
				i++
			}
			runStart = true
			continue
		}
		col := column(i)
		minLo, maxLo, minHi, maxHi := i, i, i, i
		j := i + 1
		for ; j < n && !missing(j) && column(j) == col; j++ {
			if lo[j] < lo[minLo] {
				minLo = j
			}
			if lo[j] > lo[maxLo] {
				maxLo = j
			}
			if hi[j] < hi[minHi] {
				minHi = j
			}
			if hi[j] > hi[maxHi] {
				maxHi = j
			}
		}
		picks := [6]int{minLo, maxLo, minHi, maxHi}
		k := 4
		if runStart {
			picks[k] = i
			k++
		}
		if j == n || missing(j) {
			picks[k] = j - 1
			k++
		}
		slices.Sort(picks[:k])
		for m, pick := range picks[:k] {
			if m == 0 || pick != picks[m-1] {
				keep(pick)
			}
		}
		runStart = false
		i = j
	}
	return xs[:out], lo[:out], hi[:out]
}

// drawProfitLoss strokes gains and losses as one path each, split where the
// line crosses zero, the plot fraction y0. Dense lines thin as Line does.
func drawProfitLoss(p *ui.Painter, r ui.Rect, xs, ys []float32, y0 float32, t theme.Palette) {
	if len(xs) > int(r.W)*4 {
		xs, ys = native.MinMax(nil, nil, xs, ys, max(1, int(r.W)))
	}
	var paths [2]ui.Path // gains, losses
	var ends [2]ui.Point
	var drawn [2]bool
	add := func(loss bool, a, b ui.Point) {
		k := 0
		if loss {
			k = 1
		}
		if !drawn[k] || ends[k] != a {
			paths[k].MoveTo(a.X, a.Y)
		}
		paths[k].LineTo(b.X, b.Y)
		ends[k], drawn[k] = b, true
	}
	for i := 1; i < len(xs); i++ {
		ya, yb := ys[i-1], ys[i]
		if math.IsNaN(float64(ya)) || math.IsNaN(float64(yb)) {
			continue
		}
		pa, pb := point(r, xs[i-1], ya), point(r, xs[i], yb)
		lossA, lossB := ya < y0, yb < y0
		if lossA == lossB {
			add(lossA, pa, pb)
			continue
		}
		mid := point(r, xs[i-1]+(xs[i]-xs[i-1])*(y0-ya)/(yb-ya), y0)
		add(lossA, pa, mid)
		add(lossB, mid, pb)
	}
	if drawn[0] {
		p.StrokePath(&paths[0], 2, t.Success)
	}
	if drawn[1] {
		p.StrokePath(&paths[1], 2, t.Destructive)
	}
}

func abs(v float32) float32 { return float32(math.Abs(float64(v))) }
