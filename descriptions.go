package mygoui

import (
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DescriptionsItem is one labelled value. Content replaces the Value text
// with caller-built content, as a badge or a link. Span is the number of
// columns the item takes; values below one take one.
type DescriptionsItem struct {
	Label, Value string
	Content      func()
	Span         int
}

// DescriptionsOptions configures a grid of labelled values. Columns is the
// number of items in a row, three when zero; the grid drops to fewer when
// its width leaves a column less than MinColumnWidth, 200 DIPs when zero.
// Bordered draws the values as a ruled table with the labels in aligned,
// tinted columns; otherwise each label sits above its value. A value that
// is empty shows a muted dash. Values wrap; Truncate cuts each at one line
// and shows the whole in a tooltip. Each item is a group named by its label.
type DescriptionsOptions struct {
	Title          string
	Items          []DescriptionsItem
	Columns        int
	MinColumnWidth float32
	Bordered       bool
	Truncate       bool
	// Loading keeps the labels and shows a skeleton bar in place of each
	// value, for a record whose values have not arrived.
	Loading bool
}

// Descriptions lays read-only label and value pairs out in rows of Columns
// items. The item ending a row takes the columns left in it, so a row is
// never ragged. Below 320 DIPs a column a bordered table stacks each label
// over its value. It builds every item: page a record of unbounded length.
func Descriptions(o DescriptionsOptions) ui.Element {
	c := ui.Current()
	want := o.Columns
	if want <= 0 {
		want = 3
	}
	minWidth := theme.ScaleFor(c, descriptionsMinColumnWidth)
	if o.MinColumnWidth > 0 {
		minWidth = o.MinColumnWidth
	}
	stackBelow := theme.ScaleFor(c, descriptionsStackWidth)
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(3))).Role(ui.RoleGroup).Label(o.Title).Busy(o.Loading)

	rootSize := root.Size()
	type shapeKey struct {
		columns int
		stacked bool
	}
	shape := ui.NewMemo(func() shapeKey {
		cols, st := descriptionShape(want, rootSize.Get().Width, minWidth, stackBelow)
		return shapeKey{columns: cols, stacked: st && o.Bordered}
	})
	labelMax := func() float32 {
		limit := theme.ScaleFor(c, 160)
		w := rootSize.Get().Width
		if w > 0 {
			cols := shape.Get().columns
			return min(limit, w/float32(cols)*0.4)
		}
		return limit
	}

	return root.Children(func() {
		if o.Title != "" {
			style.Text(ui.Text(o.Title), theme.H6()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }))
		}
		grid := func() {
			ui.DynamicOn(shape.Get, func(sh shapeKey) {
				l := descriptionsLayout{
					columns: sh.columns, loading: o.Loading, truncate: o.Truncate,
					stacked: sh.stacked, labelMax: labelMax,
				}
				if o.Bordered {
					descriptionsTable(o.Items, l)
				} else {
					descriptionsGrid(o.Items, l)
				}
			})
		}
		if o.Loading {
			SkeletonGroup(SkeletonGroupOptions{}, grid).Style(s.Gap(0))
		} else {
			grid()
		}
	})
}

const (
	// descriptionsMinColumnWidth is the narrowest a column gets before the
	// grid drops a column.
	descriptionsMinColumnWidth = 200
	// descriptionsStackWidth is the column width under which a table puts a
	// label over its value instead of beside it.
	descriptionsStackWidth = 320
)

type descriptionsLayout struct {
	columns  int
	labelMax func() float32
	loading  bool
	truncate bool
	stacked  bool
}

// descriptionShape is the columns the width leaves and whether a table
// stacks its labels over the values.
func descriptionShape(want int, width, minWidth, stackBelow float32) (columns int, stacked bool) {
	if width <= 0 {
		return want, false
	}
	columns = min(want, max(1, int(width/minWidth)))
	return columns, width/float32(columns) < stackBelow
}

// descriptionSpans calls place with the columns each item takes: its own
// span, or all that is left of the row when the next item does not fit.
func descriptionSpans(items []DescriptionsItem, columns int, place func(i, span int)) {
	column := 0
	for i := range items {
		span, left := descriptionSpan(items[i], columns), columns-column
		if i == len(items)-1 || descriptionSpan(items[i+1], columns) > left-span {
			span = left
		}
		place(i, span)
		column = (column + span) % columns
	}
}

func descriptionSpan(it DescriptionsItem, columns int) int {
	return min(max(it.Span, 1), columns)
}

func descriptionsGrid(items []DescriptionsItem, l descriptionsLayout) {
	c := ui.Current()
	columns := l.columns
	ui.Box().Style(s.Columns(s.Repeat(columns, s.Fr(1))), s.Width(s.Fill), s.MinWidth(0), s.GapX(theme.Space(6)), s.GapY(theme.Space(4))).Children(func() {
		descriptionSpans(items, columns, func(i, span int) {
			it := items[i]
			ui.Column().Key(i).Style(s.ColumnSpan(span), s.MinWidth(0), s.Gap(theme.Space(0.5)), s.Align(s.Start)).Role(ui.RoleGroup).Label(it.Label).Children(func() {
				style.Text(ui.Text(it.Label), theme.XS()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
					s.MinWidth(0),
				)
				descriptionValue(c, it, l, i)
			})
		})
	})
}

// descriptionsTable rules the cells with the grid's own background showing
// through one-hairline gaps, so shared edges are never drawn twice. A value
// cell is the group named by its label.
func descriptionsTable(items []DescriptionsItem, l descriptionsLayout) {
	c := ui.Current()
	columns := l.columns
	tracks := make([]s.Track, 0, 2*columns)
	for range columns {
		tracks = append(tracks, s.FitContent(), s.Fr(1))
	}
	ui.Box().Style(
		s.Columns(s.Tracks(tracks...)),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.Hairline),
		s.Background(func() s.Color { return theme.ColorsFor(c).Border }),
		s.BorderWidth(theme.Hairline),
		s.BorderColor(func() s.Color { return theme.ColorsFor(c).Border }),
		s.Radius(theme.RadiusScale().LG),
		s.Overflow(s.Clip),
	).Children(func() {
		descriptionSpans(items, columns, func(i, span int) {
			it := items[i]
			if l.stacked {
				// One cell per item: its label over its value, rule between.
				ui.Column().Key(i).Style(s.ColumnSpan(2*span), s.MinWidth(0), s.Gap(theme.Hairline)).
					Role(ui.RoleGroup).Label(it.Label).Children(func() {
					descriptionsLabelCell(c, it, l, 2*i, 1)
					descriptionsValueCell(c, it, l, 2*i+1, 1)
				})
				return
			}
			descriptionsLabelCell(c, it, l, 2*i, 1)
			descriptionsValueCell(c, it, l, 2*i+1, 2*span-1)
		})
	})
}

func descriptionsLabelCell(c *ui.Context, it DescriptionsItem, l descriptionsLayout, key, span int) {
	ui.Row().Key(key).Style(
		s.ColumnSpan(span),
		s.MinWidth(0),
		s.Padding(theme.Space(2), theme.Space(3)),
		s.Align(s.Start),
		s.Background(func() s.Color {
			t := theme.ColorsFor(c)
			return t.MutedBackground.Over(t.Background)
		}),
	).Children(func() {
		attrs := []s.Attr{
			s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
			s.MinWidth(0),
		}
		if !l.stacked {
			attrs = append(attrs, s.MaxWidth(func() s.Length { return s.Px(l.labelMax()) }))
		}
		style.Text(ui.Text(it.Label), theme.SM()).Style(attrs...)
	})
}

func descriptionsValueCell(c *ui.Context, it DescriptionsItem, l descriptionsLayout, key, span int) {
	attrs := []s.Attr{
		s.ColumnSpan(span),
		s.MinWidth(0),
		s.Padding(theme.Space(2), theme.Space(3)),
		s.Align(s.Start),
		s.Background(func() s.Color { return theme.ColorsFor(c).Background }),
	}
	if l.stacked {
		attrs = append(attrs, s.Grow(1))
	}
	cell := ui.Row().Key(key).Style(attrs...)
	if !l.stacked {
		cell.Role(ui.RoleGroup).Label(it.Label)
	}
	cell.Children(func() { descriptionValue(c, it, l, key/2) })
}

// loadingBarWidths vary the placeholder widths by index, so a column of
// them does not read as a barcode.
var loadingBarWidths = [...]float32{96, 128, 72, 112}

// loadingBar is a skeleton bar inside a box of one line of style, so the
// placeholder takes the height of the text it stands for.
func loadingBar(line theme.TextStyle, width float32) {
	c := ui.Current()
	ui.Row().Style(
		s.Height(func() s.Length { return s.Px(line.LineHeight * theme.TextScaleFor(c)) }),
		s.Align(s.Center),
		s.MinWidth(0),
	).Children(func() {
		Skeleton(SkeletonOptions{
			Width: theme.ScaleFor(c, width), Height: line.LineHeight * theme.TextScaleFor(c) * 0.7, Animation: SkeletonNone,
		}).Style(s.Shrink(1), s.MinWidth(0))
	})
}

func descriptionValue(c *ui.Context, it DescriptionsItem, l descriptionsLayout, i int) {
	if l.loading {
		loadingBar(theme.SM(), loadingBarWidths[i%len(loadingBarWidths)])
		return
	}
	if it.Content != nil {
		it.Content()
		return
	}
	if it.Value == "" {
		style.Text(ui.Text("\u2014"), theme.SM()).Style(s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }))
		return
	}
	value := style.Text(ui.Text(it.Value), theme.SM()).Style(
		s.TextColor(func() s.Color { return theme.ColorsFor(c).Foreground }),
		s.MinWidth(0),
	).Selectable()
	if l.truncate {
		value.Style(s.SingleLine(true)).Tooltip(it.Value)
	}
}
