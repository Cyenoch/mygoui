package headlessexamples

import (
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Switch() {
	on := ui.NewSignal(true)
	headless.Switch(on, "Auto-save drafts").Style(s.AlignSelf(s.Start),
		s.Align(s.Center), s.Gap(9), s.Padding(7, 9),
		s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
		ui.Row().Style(headless.ControlMotion().Attr(), s.Size(38, 22), s.Padding(3), s.Radius(11), s.Background(s.Palette.TextMuted),
			s.When(on, s.Justify(s.End), s.Background(s.Palette.Accent))).Children(func() {
			thumb := headless.PositionMotion()
			thumb.Transition.Animation = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut, Oklab: true}
			ui.Box().Style(thumb.Attr(), s.Size(16), s.Radius(8), s.Background(s.Palette.Background),
				s.When(on, s.Background(s.Palette.AccentText)))
		})
		ui.Text("Auto-save drafts")
	})
}
