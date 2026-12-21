package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Slider() {
	volume := headless.Slider(ui.NewSignal(65.0), "", headless.SliderOptions{
		Step: 1, Format: func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
	})
	volume.Root.Style(s.Width(s.Fill), s.MaxWidth(360), s.Padding(0, 10)).Children(func() {
		volume.Control.Style(s.Height(36), s.Justify(s.Center), s.Radius(8),
			s.Focused(s.Background(s.Palette.SurfaceHover))).Children(func() {
			volume.Track().Style(s.Height(6), s.Radius(3), s.Background(s.Palette.SurfacePressed)).Children(func() {
				volume.Indicator().Style(s.Height(6), s.Radius(3), s.Background(s.Palette.Accent))
				volume.Thumb().Style(s.Width(18), s.Height(18), s.Top(-6), s.Radius(9),
					s.Background(s.Palette.Accent), s.BorderWidth(2), s.BorderColor(s.Palette.Background))
			})
		})
		ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
			volume.Label("Volume").Style(s.FontWeight(600))
			volume.Value().Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}
