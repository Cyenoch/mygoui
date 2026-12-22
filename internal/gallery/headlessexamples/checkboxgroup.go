package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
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
		markStyle := s.Of(s.Attach(s.AnchorCenter, s.AnchorCenter), s.Size(16), s.TextColor(s.Palette.AccentText))
		option := func(el ui.Element, label string, checked func() bool, indicator func()) {
			el.Style(s.Align(s.Center), s.Gap(9), s.Padding(7, 9),
				s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				ui.Box().Style(headless.ControlMotion().Attr(), s.Size(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center),
					s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted),
					s.When(checked, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))).Children(indicator)
				ui.Text(label)
			})
		}
		option(group.Parent("All files"), "All files", func() bool { return model.CheckState() != selection.Unchecked }, func() {
			motion := headless.IndicatorMotion()
			motion.Transition.AfterExits = true
			ui.DynamicOn(model.CheckState, func(state selection.CheckState) {
				switch state {
				case selection.Checked:
					ui.Icon(lucide.Check()).AccessHidden(true).Style(markStyle, motion.Attr())
				case selection.Indeterminate:
					ui.Icon(lucide.Minus()).AccessHidden(true).Style(markStyle, motion.Attr())
				}
			})
		})
		ui.Column().Style(s.PaddingLeft(18)).Children(func() {
			for _, file := range files {
				checked := func() bool { return model.IsSelected(file) }
				option(group.Item(file, file), file, checked, func() {
					headless.Show(checked, func() {
						ui.Icon(lucide.Check()).AccessHidden(true).Style(markStyle, headless.IndicatorMotion().Attr())
					})
				})
			}
		})
	})
}
