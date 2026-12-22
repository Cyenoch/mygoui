package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygostack/selection"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Listbox() {
	motion := headless.IndicatorMotion()
	motion.Transition.ExitEase = ui.EaseOut
	formats := []string{"PNG", "JPEG", "WebP", "SVG"}
	model := selection.New[string](selection.Options{Mode: selection.Single})
	// Sync writes selection signals, so initialize them in the first UI event.
	ui.OnCleanup(ui.Current().After(0, func() {
		model.Sync(formats)
		model.SelectOnly("PNG")
	}))
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(6)).Children(func() {
		label := ui.Text("Export format").Style(s.FontSize(13), s.FontWeight(s.Medium))
		list := headless.Listbox(model)
		list.List.LabelledBy(label).Style(s.Padding(5), s.Gap(2), s.Radius(11), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.FocusWithin(s.BorderColor(s.Palette.Accent))).Children(func() {
			for _, format := range formats {
				list.Item(format, format).Style(
					s.Direction(s.Horizontal), s.Height(34), s.Cursor(s.CursorPointer),
					s.PaddingX(10), s.Radius(6), s.Align(s.Center), s.Justify(s.SpaceBetween),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.When(func() bool { return list.IsHighlighted(format) }, s.Background(s.Palette.SurfaceHover)),
				).Children(func() {
					ui.Text(format)
					list.ItemIndicator(format, func() {
						ui.Icon(lucide.Check()).AccessHidden(true).Style(s.Size(16), motion.Attr())
					})
				})
			}
		})
	})
}
