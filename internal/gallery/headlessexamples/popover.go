package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Popover() {
	wrap := ui.NewSignal(true)
	numbers := ui.NewSignal(false)
	popover := headless.Popover(ui.NewSignal(false), headless.PopoverOptions{Placement: ui.Placement{Offset: 6}})
	trigger := popover.Trigger("Editor options").Style(s.Padding(9, 14), s.Radius(9), s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Focused(s.Background(s.Palette.Selection)))
	trigger.Children(func() { ui.Text("Editor options") })
	popover.Attach(trigger, func(panel ui.Element) {
		panel.Style(s.Padding(14), s.Gap(12), s.Background(s.Palette.Surface), s.Radius(12),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, .2)}))
		popover.Title("Editor options").Style(s.FontWeight(s.Semibold))
		ui.Checkbox(wrap, "Wrap lines")
		ui.Checkbox(numbers, "Line numbers")
	})
}
