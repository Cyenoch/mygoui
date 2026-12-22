package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ResizableGroup() {
	panel := func(name string) func() {
		return func() {
			box := ui.Column().Style(s.Height(s.Fill), s.Width(s.Fill), s.Padding(10), s.Gap(6))
			size := box.Size()
			box.Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Semibold))
				ui.Text(func() string { return fmt.Sprintf("%.0f dp", size.Get().Width) })
			})
		}
	}
	headless.ResizableGroup(false, []headless.ResizablePanel{
		{Size: ui.NewSignal[float32](120), Min: 76, Reset: 120, Content: panel("Files")},
		{Size: ui.NewSignal[float32](180), Min: 84, Reset: 180, Content: panel("Editor")},
	}, 86, panel("Preview")).Style(s.Width(s.Fill), s.Height(132), s.Grow(0))
}
