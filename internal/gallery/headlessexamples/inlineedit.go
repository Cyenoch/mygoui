package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func InlineEdit() {
	name := ui.NewSignal("Launch assets")
	edit := headless.InlineEdit(name, headless.InlineEditOptions{
		Label: "Layer name", Placeholder: "Name this layer", BlurAction: headless.InlineBlurCancel,
	})
	box := s.Of(s.Width(202), s.Height(38), s.PaddingX(10), s.Radius(9), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)))
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("Layer name").Style(s.FontSize(13), s.FontWeight(s.Medium))
		ui.Show(edit.Editing, func() {
			edit.Input().Style(box, s.Background(s.Palette.Surface))
		}, func() {
			edit.Trigger().Style(box, s.Justify(s.Start), s.Hover(s.Background(s.Palette.SurfaceHover))).
				Children(func() { ui.Text(edit.Text).Style(s.SingleLine(true), s.MinWidth(0)) })
		})
	})

}
