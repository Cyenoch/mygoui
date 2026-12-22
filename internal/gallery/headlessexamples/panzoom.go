package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

func PanZoom() {
	z := ui.NewSignal(mobile.Zoom{Scale: 1})
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(8)).Children(func() {
		headless.PanZoom("Trail map", z, mobile.ZoomOptions{Max: 5}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Icon(lucide.MapPinned()).Style(s.Size(96), s.TextColor(s.Palette.Accent))
			})
		}).Style(s.Height(164), s.Radius(12), s.Background(s.Palette.Surface), s.Focused(s.Background(s.Palette.SurfaceHover)))
		ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%.0f%%", z.Get().Scale*100) })
			ui.Button("Reset").OnClick(func() { z.Set(mobile.Zoom{Scale: 1}) })
		})
	})
}
