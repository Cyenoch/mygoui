package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TextMorph() {
	saved := ui.NewSignal(false)
	ui.Row().Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Gap(14)).Children(func() {
		headless.TextMorph(func() string {
			if saved.Get() {
				return "Saved"
			}
			return "Unsaved changes"
		}, headless.PositionMotion().Transition.Animation, func(el ui.Element) {
			el.Style(s.FontWeight(s.Semibold))
		})
		ui.Button("Toggle").OnClick(func() { saved.Set(!saved.Peek()) })
	})
}
