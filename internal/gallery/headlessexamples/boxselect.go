package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func BoxSelect() {
	pages := make([]int, 36)
	for i := range pages {
		pages[i] = i + 1
	}
	model := selection.New[int]()
	label := func(n int) string { return fmt.Sprintf("Page %02d", n) }
	ui.Column().Style(s.Gap(8)).Children(func() {
		box := headless.BoxSelect(model).AutoScroll(ui.NewScrollState())
		grid := headless.VirtualGrid(pages, func(n int) int { return n }, func(n int, r ui.ListRow) {
			box.Item(n, r.Element())
			r.Element().Style(s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.SurfaceHover), s.Checked(s.Background(s.Palette.Accent.Alpha(.24))))
			ui.Text(label(n)).Style(s.FontSize(12))
		}, headless.CollectionOptions[int, int]{Label: "Pages", ItemLabel: label, Multiple: model}).
			CellSize(72, 44).Style(s.Height(194), s.Gap(6))
		box.Attach(grid.Element, func(p *ui.Painter, rect ui.Rect) {
			p.Fill(rect, s.Palette.Accent.Alpha(.16), 4)
		})
		ui.Text(func() string { return fmt.Sprintf("%d pages selected", model.Count()) })
	})
}
