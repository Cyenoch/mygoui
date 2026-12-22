package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ScrollArea() {
	area := headless.ScrollArea(ui.NewScrollState(), headless.ScrollAreaOptions{
		Label: "Playlist",
		Fade:  headless.ScrollFade{Size: 28},
	})
	area.Root.Style(s.Width(s.Fill), s.MaxWidth(360), s.Direction(s.Horizontal)).Children(func() {
		area.Viewport().Focusable().Style(s.Height(144), s.Grow(1), s.Radius(8),
			s.Focused(s.Background(s.Palette.SurfaceHover))).Children(func() {
			area.Content().Style(s.Padding(0, 14, 0, 8)).Children(func() {
				for _, song := range []struct{ title, duration string }{
					{"First Light", "3:42"}, {"Coastline", "4:16"}, {"Blue Hour", "2:58"},
					{"Night Train", "3:25"}, {"Afterglow", "4:03"}, {"Home Again", "3:12"},
					{"Last Ferry", "4:38"}, {"Daybreak", "3:55"},
				} {
					ui.Row().Style(s.Height(36), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text(song.title)
						ui.Text(song.duration).Style(s.TextColor(s.Palette.TextMuted))
					})
				}
			})
		})
		bar := area.Scrollbar(ui.Vertical)
		bar.Root.Style(s.Width(12)).Children(func() {
			bar.Thumb().Style(s.Width(4), s.InsetStart(4), s.Radius(2), s.Background(s.Palette.Scrollbar))
		})
	})
}
