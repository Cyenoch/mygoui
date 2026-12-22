package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func InputGroup() {
	slug := ui.NewSignal("studio")
	group := headless.InputGroup("Workspace address")
	group.Root.Style(s.Width(s.Fill), s.MaxWidth(300), s.Align(s.Center), s.PaddingX(10), s.Gap(6), s.Height(40),
		s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(s.Palette.Accent))).Children(func() {
		ui.Text("teams/").Style(s.TextColor(s.Palette.TextMuted))
		group.Editor(headless.Input(slug)).
			Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(34))
		group.Action("Reset address", func() { slug.Set("studio") }).
			Style(s.Padding(4, 6), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).
			Children(func() { ui.Text("Reset").Style(s.FontSize(12)) })
	})

}
