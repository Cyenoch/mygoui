package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func NewMotionGroup() {
	motion := headless.NewMotionGroup(false, headless.PositionMotion().Transition.Animation)
	ui.Column().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Box().Style(s.Width(208), s.Height(56), s.Radius(16), s.Background(s.Palette.SurfaceHover), s.Padding(8)).Children(func() {
			ui.Box().Style(s.Size(40), s.Radius(12), s.Background(s.Palette.Accent), ui.LivePose(func() s.Transform {
				return s.Transform{X: motion.Range(0, 152), Rotate: motion.Range(0, 90)}
			}), ui.LiveOpacity(func() float32 { return .45 + .55*motion.Progress() }))
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button("Start").OnClick(func() { motion.Set(false) })
			ui.Button("Half").OnClick(func() { motion.Jump(.5) })
			ui.Button("End").OnClick(func() { motion.Set(true) })
			ui.Button("Cancel").OnClick(motion.Cancel)
		})
	})
}
