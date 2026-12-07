package chart

import (
	"fmt"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
)

// Cell identifies a bin by zero-based column and row. Missing cells are empty.
type Cell struct {
	Column, Row int
	Value       float64
	Label       string
}

type HeatmapOptions struct {
	Options
	Columns, Rows []string
	Cells         []Cell
	// Thresholds are the four increasing boundaries between five color levels.
	// Nil derives equally spaced thresholds from the nonnegative values.
	Thresholds []float64
}

func Heatmap(o HeatmapOptions) (ui.Element, error) {
	if err := checkOptions(o.Options); err != nil {
		return ui.Element{}, err
	}
	// cellAt indexes the cells by row and column, -1 where none is.
	cellAt := make([]int, len(o.Columns)*len(o.Rows))
	for i := range cellAt {
		cellAt[i] = -1
	}
	hi := 0.0
	for i, v := range o.Cells {
		inside := v.Column >= 0 && v.Column < len(o.Columns) && v.Row >= 0 && v.Row < len(o.Rows)
		if !inside || cellAt[v.Row*len(o.Columns)+v.Column] >= 0 || !finite(v.Value) || v.Value < 0 {
			return ui.Element{}, fmt.Errorf("heatmap: invalid, duplicate or out-of-range cell %d", i)
		}
		cellAt[v.Row*len(o.Columns)+v.Column] = i
		hi = max(hi, v.Value)
	}
	thresholds := o.Thresholds
	if thresholds == nil {
		thresholds = []float64{0, hi * .25, hi * .5, hi * .75}
	} else {
		if len(thresholds) != 4 {
			return ui.Element{}, fmt.Errorf("heatmap: four level thresholds are required")
		}
		for i, v := range thresholds {
			if !finite(v) || v < 0 || (i > 0 && v <= thresholds[i-1]) {
				return ui.Element{}, fmt.Errorf("heatmap: thresholds must be finite, nonnegative and increasing")
			}
		}
	}
	t := theme.Colors()
	levels := []s.Color{t.MutedBackground, t.MutedBackground.Mix(t.Chart1, .25), t.MutedBackground.Mix(t.Chart1, .5), t.MutedBackground.Mix(t.Chart1, .75), t.Chart1}
	level := func(v float64) int {
		if v == 0 {
			return 0
		}
		for i, limit := range thresholds {
			if v <= limit {
				return i
			}
		}
		return 4
	}
	// The arrows move across columns and rows, row 0 at the bottom, passing
	// over missing cells.
	o.navigate = func(from, dx, dy int) int {
		if from < 0 {
			return step(from, dx+dy, len(o.Cells))
		}
		column, row := o.Cells[from].Column+dx, o.Cells[from].Row-dy
		for column >= 0 && column < len(o.Columns) && row >= 0 && row < len(o.Rows) {
			if i := cellAt[row*len(o.Columns)+column]; i >= 0 {
				return i
			}
			column, row = column+dx, row-dy
		}
		return -1
	}
	x, y := native.NewBand(o.Columns...), native.NewBand(o.Rows...)
	describe := func(i int) string {
		v := o.Cells[i]
		return fmt.Sprintf("%s · %s: %s", o.Columns[v.Column], o.Rows[v.Row], number(v.Value))
	}
	return plotFrame(o.Options, native.Axes{
		Bottom: x.Ticks(), Left: y.Ticks(), Label: Axes(PlotContext{}, Axis{}, Axis{}).Label,
	}, len(o.Cells), describe, func(area ui.Element, inner Options) {
		area.Children(func() {
			surface(inner, len(o.Cells), describe, func(p *ui.Painter, r ui.Rect, selected int) {
				w, h := r.W/float32(max(1, len(o.Columns))), r.H/float32(max(1, len(o.Rows)))
				for i, cell := range o.Cells {
					box := ui.Rect{X: r.X + float32(cell.Column)*w + 2, Y: r.Y + r.H - float32(cell.Row+1)*h + 2, W: max(0, w-4), H: max(0, h-4)}
					p.Fill(box, levels[level(cell.Value)], 2)
					if i == selected {
						p.Border(box, t.Ring, 2, 2)
					}
				}
			}, func(px, py float32) int {
				column := min(len(o.Columns)-1, int(px*float32(len(o.Columns))))
				row := min(len(o.Rows)-1, int((1-py)*float32(len(o.Rows))))
				return cellAt[row*len(o.Columns)+column]
			})
		})
	}), nil
}
