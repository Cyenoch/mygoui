package list

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/busy"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const defaultLoadingRows = 5

// skeletonWidths varies the placeholder bars so rows do not read as a
// barcode.
var skeletonWidths = [...]float32{60, 85, 45, 70}

// treeSkeletonDepths indents placeholder rows at three depths, so they read
// as a tree.
var treeSkeletonDepths = [...]float32{0, 1, 2, 2, 1, 0}

func treeSkeletonIndent(i int) float32 {
	return treeSkeletonDepths[i%len(treeSkeletonDepths)] * theme.Space(4)
}

// buildSkeletonRows builds n placeholder rows of the given height inside the
// list being built, one shimmer sweep for all of them. indent gives a row's
// extra start padding in DIPs before scaling.
func buildSkeletonRows(n int, height, padX float32, indent func(i int) float32) {
	if n <= 0 {
		n = defaultLoadingRows
	}
	mygoui.SkeletonGroup(mygoui.SkeletonGroupOptions{}, func() {
		for i := range n {
			row := ui.Row().Style(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Height(height),
				s.PaddingStart(padX+theme.Scale(indent(i))),
				s.PaddingEnd(padX),
			)
			row.Children(func() {
				bar := ui.Box().Style(s.Width(s.Percent(skeletonWidths[i%len(skeletonWidths)])), s.MinWidth(0))
				bar.Children(func() {
					mygoui.Skeleton(mygoui.SkeletonOptions{Height: theme.Scale(12), Animation: mygoui.SkeletonNone})
				})
			})
		}
	}).Style(s.Gap(0))
}

// refreshing takes input while loading is true and paints the progress bar
// along the top edge of host. It returns the animation progress for dimming rows.
func refreshing(host, inputTarget ui.Element, loading func() bool) *ui.Animated {
	shown := busy.Show(loading)
	inputTarget.IgnoreInput(loading)
	host.Children(func() {
		ui.Show(func() bool { return loading() || shown.Get() > 0 }, func() {
			busy.Line(shown, 0)
		})
	})
	return shown
}
