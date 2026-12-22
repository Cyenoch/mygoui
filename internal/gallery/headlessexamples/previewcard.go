package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func PreviewCard() {
	open := ui.NewSignal(false)
	author := ui.Button("@maya").Style(s.AlignSelf(s.Center)).Description("Maya Chen, product designer in Portland, OR").OnClick(func() { open.Set(!open.Peek()) })
	headless.PreviewCard(author, func(panel ui.Element) {
		panel.Style(s.Padding(14), s.Background(s.Palette.Surface), s.Radius(12),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
		ui.Column().Style(s.Gap(5), headless.FadeMotion().Attr()).Children(func() {
			ui.Text("Maya Chen").Style(s.FontWeight(s.Semibold))
			ui.Text("Product designer").Style(s.TextColor(s.Palette.TextMuted))
			ui.Text("Portland, OR")
		})
	}, headless.PreviewCardOptions{Open: open, Placement: ui.Placement{Offset: 6}})
}
