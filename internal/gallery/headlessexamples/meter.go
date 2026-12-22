package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Meter() {
	const capacity = 20
	videos := ui.NewSignal(true)
	used := ui.NewMemo(func() float64 {
		if videos.Get() {
			return 15
		}
		return 8
	})
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(360), s.Gap(10)).Children(func() {
		// The label and fill share one clock, including on reversal.
		motion := headless.ProgressMotion()
		motion.Transition.Width = false
		displayed := headless.AnimatedNumber(used.Get, motion.Transition.Animation)
		format := func(v float64) string { return fmt.Sprintf("%.0f of %d GB", v, capacity) }
		meter := headless.Meter(used, "", headless.MeterOptions{
			Max:       capacity,
			Format:    format,
			ValueText: func(text string, _ float64) string { return text },
		})
		meter.Root.Style(s.Gap(10)).Children(func() {
			ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
				meter.Label("Backup size").Style(s.FontWeight(600))
				ui.Text(func() string { return format(displayed()) }).Style(s.TextColor(s.Palette.TextMuted))
			})
			meter.Track().Style(s.Height(10), s.Radius(5), s.Background(s.Palette.SurfacePressed)).Children(func() {
				meter.Indicator().Style(motion.Attr(),
					s.Width(func() s.Length { return s.Percent(float32(displayed() * 100 / capacity)) }),
					s.Height(10), s.Radius(5), s.Background(s.Palette.Accent))
			})
		})
		ui.Checkbox(videos, "Include videos")
	})
}
