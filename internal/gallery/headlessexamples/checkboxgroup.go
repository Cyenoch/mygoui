package headlessexamples

import (
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func CheckboxGroup() {
	files := []string{"Photos", "Videos", "Documents"}
	model := selection.New[string]()
	// Sync writes selection signals, so initialize them in the first UI event.
	ui.OnCleanup(ui.Current().After(0, func() {
		model.Sync(files)
		model.Select("Photos")
	}))
	group := headless.CheckboxGroup(model, "Backup")
	group.Root.Style(s.AlignSelf(s.Start)).Children(func() {
		option := func(el ui.Element, label string, mark func() string) {
			checked := func() bool { return mark() != "" }
			el.Style(s.Align(s.Center), s.Gap(9), s.Padding(7, 9),
				s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				ui.Box().Style(headless.ControlMotion().Attr(), s.Size(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
					s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted),
					s.When(checked, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))).Children(func() {
					ui.DynamicOn(mark, func(symbol string) {
						if symbol != "" {
							ui.Text(symbol).AccessHidden(true).Style(headless.IndicatorMotion().Attr(),
								s.TextColor(s.Palette.AccentText), s.FontWeight(s.Semibold))
						}
					})
				})
				ui.Text(label)
			})
		}
		option(group.Parent("All files"), "All files", func() string {
			switch model.CheckState() {
			case selection.Checked:
				return "✓"
			case selection.Indeterminate:
				return "−"
			default:
				return ""
			}
		})
		ui.Column().Style(s.PaddingLeft(18)).Children(func() {
			for _, file := range files {
				option(group.Item(file, file), file, func() string {
					if model.IsSelected(file) {
						return "✓"
					}
					return ""
				})
			}
		})
	})
}
