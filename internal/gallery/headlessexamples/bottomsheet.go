package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func BottomSheet() {
	sheet := headless.BottomSheet(ui.NewSignal(false), headless.DrawerOptions{SnapPoints: []float32{.4, .8}})
	selected := ui.NewSignal("Coastline")
	sheet.Trigger("Up next").Style(s.AlignSelf(s.Center), s.Padding(9, 16), s.Gap(12), s.Radius(10), s.Background(s.Palette.SurfaceHover)).Children(func() {
		ui.Text("Up next").Style(s.FontWeight(s.Semibold))
		ui.Text(selected).Style(s.TextColor(s.Palette.TextMuted))
	})
	sheet.Portal(func(back, panel, handle ui.Element) {
		back.Style(s.Background(s.RGBA(0, 0, 0, .32)))
		panel.Style(s.MaxWidth(420), s.Padding(0, 16, 12, 16), s.Radius(18, 18, 0, 0), s.Background(s.Palette.Surface))
		handle.Style(s.Size(90, 28)).Children(func() {
			ui.Box().Style(s.Size(36, 4), s.Radius(2), s.Background(s.Palette.TextMuted))
		})
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			sheet.Title("Up next").Style(s.FontSize(18), s.FontWeight(s.Semibold))
			sheet.Close("Done").Style(s.Padding(10)).Children(func() { ui.Text("Done") })
		})
		area := headless.ScrollArea(ui.NewScrollState(), headless.ScrollAreaOptions{Label: "Tracks", Fade: headless.ScrollFade{Size: 18}})
		area.Root.Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			area.Viewport().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				area.Content().Style(s.Gap(3)).Children(func() {
					for _, name := range []string{"First Light", "Coastline", "Blue Hour", "Night Train", "Afterglow", "Home Again", "Last Ferry", "Daybreak", "Horizon", "Offshore", "White Sands", "Out West"} {
						headless.Button(name).OnClick(func() { selected.Set(name) }).Selected(func() bool { return selected.Get() == name }).Style(s.Width(s.Fill), s.Height(42), s.Justify(s.Start), s.PaddingX(12), s.Radius(9), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Checked(s.Background(s.Palette.Selection))).Children(func() { ui.Text(name) })
					}
				})
			})
		})
	})
}
