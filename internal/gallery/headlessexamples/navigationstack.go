package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func NavigationStack() {
	router := ui.NewRouter("/notes")
	stack := headless.NavigationStack(router, "Note history", func(route *ui.Route) {
		route.Page().Style(s.Padding(8), s.Gap(8), s.Background(s.Palette.Background))
		if route.Match("/notes") {
			route.Title("Notes")
			ui.Button("Open draft").Style(s.AlignSelf(s.Start)).OnClick(func() { router.Push("/notes/draft") })
			return
		}
		route.Title("Draft")
		ui.TextArea(ui.NewSignal("Kyoto itinerary")).Label("Draft text").
			Style(s.MinWidth(0), s.Height(92))
	})
	stack.Root.Style(s.Height(168), s.Width(s.Fill))
	if stack.Bar.Valid() {
		stack.Bar.Style(s.Gap(4), s.Padding(4), s.Radius(8), s.Background(s.Palette.SurfaceHover))
		stack.Title.Style(s.Padding(6))
	}
}
