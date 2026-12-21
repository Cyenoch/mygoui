package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Toolbar() {
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(false)
	ui.Column().Style(s.AlignSelf(s.Start), s.Gap(12)).Children(func() {
		bar := headless.Toolbar("Text formatting")
		bar.Root.Style(s.AlignSelf(s.Start), s.Gap(4), s.Padding(4), s.Radius(12),
			s.Background(s.Palette.SurfaceHover)).Children(func() {
			button := s.Of(s.Padding(7, 12), s.Radius(8), s.Hover(s.Background(s.Palette.SurfacePressed)),
				s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
			bar.Toggle(bold, "Bold").Style(button).Children(func() { ui.Text("Bold") })
			bar.Toggle(italic, "Italic").Style(button).Children(func() { ui.Text("Italic") })
			bar.Button("Clear", func() {
				bold.Set(false)
				italic.Set(false)
			}).Style(button).Children(func() { ui.Text("Clear") })
		})
		ui.Text("Field notes").Style(s.PaddingX(8), s.FontSize(18),
			s.When(bold, s.FontWeight(s.Bold)), s.When(italic, s.Italic(true)))
	})
}
