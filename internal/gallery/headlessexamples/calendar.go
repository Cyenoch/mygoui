package headlessexamples

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Calendar() {
	day := ui.NewSignal(ui.Current().Now())
	cal := headless.Calendar(day, "Publish date")
	calendarMonth(cal.CalendarGrid)
}

// Use the same month layout for the standalone and popup calendars.
func calendarMonth(grid headless.CalendarGrid) {
	month := grid.Month(0)
	grid.Root.Style(s.Width(238), s.MinWidth(0), s.Gap(3)).Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			nav := func(label, glyph string, move func()) {
				headless.Button(label).OnClick(move).Style(s.Size(30), s.Radius(9),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).
					Children(func() { ui.Text(glyph).Style(s.FontSize(19)) })
			}
			nav("Previous month", "‹", grid.Previous)
			ui.Text(grid.Title).Style(s.Grow(1), s.TextAlign(s.Center), s.FontWeight(s.Semibold))
			nav("Next month", "›", grid.Next)
		})
		ui.Row().Children(func() {
			for col := range 7 {
				ui.Text(func() string { return month.Weekday(col) }).Role(ui.RoleColumnHeader).
					Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.TextColor(s.Palette.TextMuted), s.FontSize(11))
			}
		})
		for week := range 6 {
			ui.Row().Style(s.Height(30)).Role(ui.RoleRow).Children(func() {
				for col := range 7 {
					cell := month.Cell(week*7 + col)
					cell.Button().Style(s.Grow(1), s.Basis(0), s.Height(30), s.Radius(9),
						s.Disabled(s.Opacity(.35)),
						s.When(func() bool { return !cell.State().InMonth }, s.TextColor(s.Palette.TextMuted)),
						s.When(func() bool { return cell.State().InRange }, s.Background(s.Palette.Selection)),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
						s.BorderWidth(1), s.BorderColor(s.Transparent),
						s.When(func() bool { return cell.State().AtCursor }, s.BorderColor(s.Palette.Text)),
						s.Focused(s.BorderColor(s.Palette.Text))).Children(func() { ui.Text(cell.Number) })
				}
			})
		}
	})

}
