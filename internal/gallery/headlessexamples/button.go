package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Button() {
	saved := ui.NewSignal(false)
	face := s.Of(s.Height(40), s.PaddingX(18), s.Align(s.Center), s.Gap(8),
		s.FontWeight(s.Semibold), s.Pressed(s.Scale(.97)), s.Disabled(s.Opacity(.45)))
	ui.Row().Style(s.Gap(12), s.Wrap(true), s.Justify(s.Center)).Children(func() {
		label := func() string {
			if saved.Get() {
				return "Saved"
			}
			return "Save draft"
		}
		headless.Button(label).OnClick(func() { saved.Set(true) }).Disabled(saved.Get).
			Style(face, s.MinWidth(130), s.Justify(s.Center), s.Radius(20), s.Background(s.Hex("#5945D8")), s.TextColor(s.Hex("#FFFFFF")),
				s.Hover(s.Background(s.Hex("#4835BF")))).Children(func() {
			motion := headless.ControlMotion()
			motion.Transition.Position = true
			move := motion.Attr()
			change := ui.ContentTransition{Animation: motion.Transition.Animation, Morph: true}
			ui.Icon(func() *ui.SVG {
				if saved.Get() {
					return lucide.Check()
				}
				return lucide.Save()
			}).Style(s.Size(16), move).ContentTransition(change)
			window := ui.Current()
			ui.Show(func() bool { return window.Preferences().ReduceMotion }, func() {
				ui.Text(label)
			}, func() {
				ui.Text(label).Style(move).ContentTransition(change)
			})
		})
		headless.Button("Undo").OnClick(func() { saved.Set(false) }).
			Style(face, s.Radius(9), s.Background(s.Palette.SurfaceHover),
				s.Hover(s.Background(s.Palette.SurfacePressed))).Children(func() {
			ui.Icon(lucide.RotateCcw()).Style(s.Size(16))
			ui.Text("Undo")
		})
	})
}
