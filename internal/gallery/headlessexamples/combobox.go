package headlessexamples

import (
	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Combobox() {
	items := []string{"LHR · London", "JFK · New York", "HND · Tokyo", "CDG · Paris"}
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(320), s.Gap(6)).Children(func() {
		label := ui.Text("Airport").Style(s.FontSize(13), s.FontWeight(s.Medium))
		picker := headless.Combobox(ui.NewSignal(""), nil, nil, headless.ComboboxOptions[string]{
			AutoHighlight: true,
		})
		picker.Input.Placeholder("Search by city or code").LabelledBy(label).Style(
			s.Height(38), s.PaddingX(11), s.Radius(9), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Focused(s.BorderColor(s.Palette.Accent)))
		picker.Popup(func(panel ui.Element) {
			panel.Style(s.Padding(5), s.Radius(11), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			ui.Column().Style(s.Gap(2), headless.FadeMotion().Attr()).Children(func() {
				type Match = headless.FilteredItem[string]
				matches := func() []Match {
					return picker.Filtered(items, func(value string) string { return value })
				}
				ui.For(matches, func(item Match) string { return item.Value }, func(item Match) {
					picker.Item(item.Value, item.Label).Style(
						s.Direction(s.Horizontal), s.Height(34), s.Cursor(s.CursorPointer),
						s.PaddingX(10), s.Radius(6), s.Align(s.Center), s.Justify(s.SpaceBetween),
						s.When(func() bool { return picker.IsHighlighted(item.Value) }, s.Background(s.Palette.SurfaceHover)),
					).Children(func() {
						ui.Spans(headless.HighlightSpans(item.Label, item.Ranges, s.FontWeight(s.Bold)))
						picker.ItemIndicator(item.Value, func() {
							ui.Icon(lucide.Check()).AccessHidden(true).Style(s.Size(16), headless.IndicatorMotion().Attr())
						})
					})
				})
				picker.Empty(func() { ui.Text("No matches").Style(s.Padding(8), s.TextColor(s.Palette.TextMuted)) })
			})
		}, ui.Placement{Offset: 5, MatchWidth: true})
	})
}
