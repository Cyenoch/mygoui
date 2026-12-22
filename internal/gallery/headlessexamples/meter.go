package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Meter() {
	videos := ui.NewSignal(true)
	used := ui.NewMemo(func() float64 {
		if videos.Get() {
			return 15
		}
		return 8
	})
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(360), s.Gap(10)).Children(func() {
		meter := headless.Meter(used, "", headless.MeterOptions{
			Max:       20,
			Format:    func(v float64) string { return fmt.Sprintf("%.0f of 20 GB", v) },
			ValueText: func(text string, _ float64) string { return text },
		})
		meter.Root.Style(s.Gap(10)).Children(func() {
			ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
				meter.Label("Backup size").Style(s.FontWeight(600))
				meter.Value().Style(s.TextColor(s.Palette.TextMuted)).ContentTransition(ui.ContentTransition{
					Numeric: true, Animation: headless.ProgressMotion().Transition.Animation,
				})
			})
			meter.Track().Style(s.Height(10), s.Radius(5), s.Background(s.Palette.SurfacePressed)).Children(func() {
				meter.Indicator().Style(s.Height(10), s.Radius(5), s.Background(s.Palette.Accent))
			})
		})
		ui.Checkbox(videos, "Include videos")
	})
}
