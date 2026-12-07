package data

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultLoadingRows = 5

// skeletonWidths varies the placeholder bars so a column does not read as a
// barcode.
var skeletonWidths = [...]float32{60, 85, 45, 70}

func loadingRows(n int) int {
	if n <= 0 {
		return defaultLoadingRows
	}
	return n
}

func tableCorner(o TableOptions) float32 {
	if o.Variant == TableSecondary {
		return theme.RadiusScale().XL
	}
	return 0
}

// buildSkeletonCell builds a placeholder cell with the real cell's box, so
// rows and columns keep the table's metrics.
func (tl *tableLayout) buildSkeletonCell(row, col int) {
	c := ui.Current()
	attrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Height(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.FixedLineHeight(theme.ScaleFor(c, theme.Space(5))),
		mygostyle.Padding(theme.ScaleFor(c, theme.Space(1)), 0, theme.ScaleFor(c, theme.Space(1)), 0),
		mygostyle.Justify(mygostyle.Center),
	}
	switch cellColumn(tl, col).Align {
	case mygostyle.Center:
		attrs = append(attrs, mygostyle.Align(mygostyle.Center))
	case mygostyle.End:
		attrs = append(attrs, mygostyle.Align(mygostyle.End))
	}
	cell := ui.Box().Style(attrs...)
	switch {
	case row > 0:
		cell.Draw(tl.cellPaint(row, col, mygostyle.Color{}, mygostyle.Color{}, tl.colors.Border, false))
	case tl.o.Variant == TableSecondary:
		cell.Draw(tl.cellPaint(row, col, mygostyle.Color{}, mygostyle.Color{}, mygostyle.Color{}, false))
	}
	cell.Children(func() {
		w := skeletonWidths[(row+2*col)%len(skeletonWidths)]
		bar := ui.Box().Style(mygostyle.Width(mygostyle.Percent(w)), mygostyle.MinWidth(0))
		bar.Children(func() {
			mygoui.Skeleton(mygoui.SkeletonOptions{Height: theme.ScaleFor(c, 12), Animation: mygoui.SkeletonNone})
		})
	})
}

func secondaryRowTheme(original *ui.Theme, cellSelection bool) *ui.Theme {
	rowTheme := *original
	rowTheme.SurfaceHover = mygostyle.Transparent
	rowTheme.SurfacePressed = mygostyle.Transparent
	rowTheme.Accent = mygostyle.Transparent
	rowTheme.InactiveAccent = mygostyle.Transparent
	// The card already owns its top edge; the native header divider would
	// draw a second square rule immediately above its corners.
	rowTheme.Border = mygostyle.Transparent
	if cellSelection {
		rowTheme.AccentText = mygostyle.Transparent
	}
	return &rowTheme
}

// buildSkeletonEntries returns placeholder row entries for first-load skeletons.
func buildSkeletonEntries(n int) []tableRowEntry {
	entries := make([]tableRowEntry, n)
	for i := range n {
		entries[i] = tableRowEntry{pos: i, under: i, key: skeletonKey(i)}
	}
	return entries
}

type skeletonKey int
