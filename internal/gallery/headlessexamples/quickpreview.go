package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func QuickPreview() {
	names := []string{"Brief", "Palette", "Notes"}
	notes := map[string]string{"Brief": "Create an illustrated guide to the North Coast.", "Palette": "Sea glass, slate and warm sand.", "Notes": "Photograph the pier at first light."}
	selected := ui.NewSignal(names[0])
	open := ui.NewSignal(false)
	row := ui.Row().Style(s.AlignSelf(s.Center), s.Gap(6), s.Wrap(true))
	scope := headless.NewFocusScope(row, ui.Horizontal)
	row.Children(func() {
		for _, name := range names {
			entry := scope.Item(headless.Button(name)).OnClick(func() { selected.Set(name); open.Set(true) })
			entry.Style(s.Radius(9), s.Padding(10, 12), s.Background(s.Palette.SurfaceHover), s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text(name) })
		}
	})
	headless.QuickPreview(row, func() []string { return names }, selected, open, func(panel ui.Element, key string) {
		panel.Label(key).Style(s.Width(s.Percent(90)), s.MaxWidth(360), s.Padding(24), s.Gap(15), s.Radius(14), s.Background(s.Palette.Surface), s.Shadow(s.BoxShadow{Y: 6, Blur: 24, Color: s.RGBA(0, 0, 0, .25)}))
		ui.Text(key).Style(s.FontSize(20), s.FontWeight(s.Semibold))
		ui.Text(notes[key])
		ui.Button("Close").Style(s.AlignSelf(s.End)).OnClick(func() { open.Set(false) })
	})
}
