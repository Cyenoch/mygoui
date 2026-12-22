package headlessexamples

import (
	"fmt"
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TimePicker() {
	clock := ui.NewSignal(time.Date(2026, time.June, 1, 9, 30, 0, 0, time.Local))
	ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
		ui.Text("Daily reminder").Style(s.FontWeight(s.Medium))
		picker := headless.TimePicker(clock, "Daily reminder")
		picker.Input.Style(s.Padding(8, 12), s.Radius(9))
		ui.Row().Style(s.Gap(6)).Children(func() {
			for _, hour := range []int{9, 12, 17} {
				label := fmt.Sprintf("%02d:00", hour)
				picker.Preset(label, hour, 0).Style(s.Padding(6, 10), s.Radius(8), s.Background(s.Palette.SurfaceHover),
					s.Checked(s.Background(s.Palette.Selection)), s.Focused(s.Background(s.Palette.SurfacePressed))).
					Children(func() { ui.Text(label) })
			}
		})
	})

}
