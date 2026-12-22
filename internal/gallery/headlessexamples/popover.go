package headlessexamples

import (
	"time"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Popover() {
	ui.Column().Style(s.Align(s.Start), s.Gap(12)).Children(func() {
		mode := ui.NewSignal(0)
		ui.Segmented(mode, "Default", "Spring", "Off").Label("Popover motion")
		wrap := ui.NewSignal(true)
		numbers := ui.NewSignal(false)
		popover := headless.Popover(ui.NewSignal(false), headless.PopoverOptions{Placement: ui.Placement{Offset: 6}})
		trigger := popover.Trigger("Editor options").Style(s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
			s.Focused(s.Background(s.Palette.Selection)))
		trigger.Children(func() { ui.Text("Editor options") })
		popover.Attach(trigger, func(panel ui.Element) {
			fade := headless.FadeMotion()
			content := fade.Attr()
			switch mode.Peek() {
			case 1:
				motion := headless.PopupMotion()
				motion.Transition.Animation = ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: .15}}
				motion.Transition.ExitDuration = 180 * time.Millisecond
				motion.Apply(panel)
				fade.Transition.ExitDuration = motion.Transition.ExitDuration
				content = fade.Attr()
			case 2:
				panel.Style(ui.Animate(nil))
				content = ui.Animate(nil)
			}
			panel.Style(s.Padding(14), s.Background(s.Palette.Surface), s.Radius(12),
				s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
			// MyGo removes direct layer children without an exit before the panel fades.
			ui.Column().Style(s.Gap(12), content).Children(func() {
				popover.Title("Editor options").Style(s.FontWeight(s.Semibold))
				ui.Checkbox(wrap, "Wrap lines")
				ui.Checkbox(numbers, "Line numbers")
			})
		})
	})
}
