package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Progress() {
	tasks := []struct {
		title string
		done  *ui.Signal[bool]
	}{
		{"Write draft", ui.NewSignal(true)},
		{"Add photos", ui.NewSignal(false)},
		{"Review copy", ui.NewSignal(false)},
	}
	count := ui.NewMemo(func() float64 {
		var n float64
		for _, task := range tasks {
			if task.done.Get() {
				n++
			}
		}
		return n
	})
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(360), s.Gap(10)).Children(func() {
		total := float64(len(tasks))
		progress := headless.Progress(count, "", headless.ProgressOptions{Max: total})
		// The label and fill share one clock, including on reversal.
		motion := headless.ProgressMotion()
		motion.Transition.Width = false
		percent := headless.AnimatedNumber(func() float64 { return count.Get() * 100 / total }, motion.Transition.Animation)
		progress.Root.Style(s.Gap(10)).Children(func() {
			ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
				progress.Label("Newsletter").Style(s.FontWeight(600))
				ui.Text(func() string {
					return fmt.Sprintf("%.0f%%", percent())
				}).Style(s.TextColor(s.Palette.TextMuted))
			})
			progress.Track().Style(s.Height(6), s.Radius(3), s.Background(s.Palette.SurfacePressed)).Children(func() {
				progress.Indicator().Style(motion.Attr(),
					s.Width(func() s.Length { return s.Percent(float32(percent())) }),
					s.Height(6), s.Radius(3), s.Background(s.Palette.Accent))
			})
		})
		for _, task := range tasks {
			ui.Checkbox(task.done, task.title)
		}
	})
}
