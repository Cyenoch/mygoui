package headlessexamples

import (
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ToggleGroup() {
	views := []string{"List", "Grid", "Board"}
	model := selection.New[string](selection.Options{Mode: selection.Single, DisallowEmpty: true})
	// Sync writes selection signals, so initialize them in the first UI event.
	ui.OnCleanup(ui.Current().After(0, func() {
		model.Sync(views)
	}))
	group := headless.ToggleGroup(model, "Project view", ui.Horizontal)
	group.Root.Style(s.AlignSelf(s.Start), s.Gap(4), s.Padding(4), s.Radius(12),
		s.Background(s.Palette.SurfaceHover)).Children(func() {
		for _, view := range views {
			group.Item(view, view).Style(s.Padding(7, 12), s.Radius(8), s.Hover(s.Background(s.Palette.SurfacePressed)),
				s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))).Children(func() {
				ui.Text(view)
			})
		}
	})
}
