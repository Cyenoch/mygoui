package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Tooltip() {
	saved := ui.NewSignal(false)
	button := ui.Button(func() string {
		if saved.Get() {
			return "Saved"
		}
		return "Save"
	}).Style(s.AlignSelf(s.Center)).OnClick(func() { saved.Set(!saved.Peek()) })
	hint := ui.NewMemo(func() string {
		if saved.Get() {
			return "Remove from reading list"
		}
		return "Add to reading list"
	})
	headless.Tooltip(button, hint, func(tip ui.Element) {
		tip.Style(s.Background(s.Palette.Inverse), s.Padding(7, 10), s.Radius(7))
		ui.Text(hint).Style(headless.TooltipMotion().Attr(), s.TextColor(s.Palette.InverseText), s.FontSize(13))
	})
}
