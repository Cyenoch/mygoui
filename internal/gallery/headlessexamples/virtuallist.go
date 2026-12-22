package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func VirtualList() {
	files := make([]int, 10000)
	for i := range files {
		files[i] = i + 1
	}
	label := func(id int) string { return fmt.Sprintf("Capture %05d.raw", id) }
	chosen := selection.New[int]()
	ui.Column().Style(s.Gap(8)).Children(func() {
		headless.VirtualList(files, func(id int) int { return id }, func(id int, row ui.ListRow) {
			row.Element().Style(s.Justify(s.Center), s.Padding(0, 8), s.Radius(6),
				s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.Background(s.Palette.Accent.Alpha(.18))))
			ui.Text(label(id))
		}, headless.CollectionOptions[int, int]{Label: "Captures", ItemLabel: label, Multiple: chosen}).
			RowHeight(32).Style(s.Height(192))
		ui.Text(func() string { return fmt.Sprintf("%d of %d selected", chosen.Count(), len(files)) })
	})
}
