package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func SplitPane() {
	share := ui.NewSignal[float32](40)
	headless.SplitPane(share, headless.SplitOptions{
		Percent: true, Reset: 40, Limits: ui.SplitLimits{FirstMin: 90, SecondMin: 90},
		Style: []s.Attr{s.Width(s.Fill), s.Height(124), s.Grow(0)},
	}, func() {
		ui.Text(func() string { return fmt.Sprintf("Source · %.0f%%", share.Get()) }).Style(s.Padding(12))
	}, func() {
		ui.Text("Preview").Style(s.Padding(12))
	})
}
