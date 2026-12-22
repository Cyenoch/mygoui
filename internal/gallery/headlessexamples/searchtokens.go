package headlessexamples

import (
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func SearchTokens() {
	filters := ui.NewSignalFunc([]string{"unread"}, slices.Equal[[]string])
	messages := []struct{ subject, tags string }{{"Release plan", "unread work"}, {"Boarding pass", "travel"}, {"Design review", "unread work flagged"}, {"Hotel confirmation", "unread travel"}}
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(410), s.AlignSelf(s.Center), s.Gap(8)).Children(func() {
		search := headless.SearchTokens(filters, nil, headless.SearchTokensOptions{Suggestions: func() []string { return []string{"unread", "work", "travel", "flagged"} }})
		anchor := search.Group().Style(s.Gap(6), s.Padding(6), s.Wrap(true), s.Align(s.Center), s.Radius(10), s.Background(s.Palette.SurfaceHover))
		search.Input.Label("Filter messages").Placeholder("Filter messages").Style(s.Basis(122), s.MinWidth(96), s.Height(30), s.Grow(1))
		anchor.Children(func() {
			ui.For(filters, func(v string) string { return v }, func(term string) {
				search.Token(term, term).Style(s.Align(s.Center), s.MaxWidth(s.Fill), s.Padding(3, 6), s.Radius(6), s.Background(s.Palette.SurfacePressed)).Children(func() {
					ui.Text(term).Style(s.MinWidth(0), s.SingleLine(true))
					search.TokenRemove(term, "Remove "+term).Style(s.Size(22)).Children(func() { ui.Text("×") })
				})
			})
		})
		search.Popup(anchor, func(p ui.Element) { p.Style(s.Padding(5), s.Background(s.Palette.Surface), s.Radius(10)) }, func(item ui.Element, value string) {
			item.Style(s.Padding(8), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Focused(s.Background(s.Palette.Selection))).Children(func() { ui.Text(value) })
		}, ui.Placement{MatchWidth: true, Offset: 4})
		matches := ui.NewMemoFunc(func() []string {
			var rows []string
			for _, m := range messages {
				include := true
				for _, term := range filters.Get() {
					if !strings.Contains(strings.ToLower(m.subject+" "+m.tags), strings.ToLower(term)) {
						include = false
						break
					}
				}
				if include {
					rows = append(rows, m.subject)
				}
			}
			return rows
		}, slices.Equal[[]string])
		ui.For(matches, func(name string) string { return name }, func(name string) { ui.Text(name).Style(headless.DisclosureMotion().Attr(), s.Padding(6)) })
		headless.Show(func() bool { return len(matches.Get()) == 0 }, func() { ui.Text("No matches").Role(ui.RoleStatus) })
	})
}
