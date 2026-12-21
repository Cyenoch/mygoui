package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Input() {
	name := ui.NewSignal("Coastal trails")
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(6)).Children(func() {
		label := ui.Text("Playlist name").Style(s.FontSize(13), s.FontWeight(s.Medium))
		headless.Input(name).Placeholder("Untitled playlist").LabelledBy(label).Style(
			s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)),
		)
	})
}
