package headlessexamples

import (
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func FindBar() {
	const notes = "Coastal trail notes: north ridge clears by noon, south cove stays foggy until sunset, and the ridge cabin keeps spare maps."
	open := ui.NewSignal(true)
	query := ui.NewSignal("ridge")
	current := ui.NewSignal(0)

	matches := ui.NewMemoFunc(func() [][2]int {
		q := strings.ToLower(query.Get())
		if q == "" {
			return nil
		}
		hay := strings.ToLower(notes)
		var out [][2]int
		for off := 0; off < len(hay); {
			i := strings.Index(hay[off:], q)
			if i < 0 {
				break
			}
			start := off + i
			out = append(out, [2]int{start, start + len(q)})
			off = start + len(q)
		}
		return out
	}, slices.Equal[[][2]int])

	find := headless.FindBar(open, query, func() int { return len(matches.Get()) }, current, headless.FindBarOptions{
		Label:            "Find in notes",
		DisableAutoFocus: true,
	})

	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(480), s.AlignSelf(s.Center), s.Gap(10)).Children(func() {
		headless.Show(func() bool { return !find.Open() }, func() {
			headless.Button("Find in notes").OnClick(func() { find.SetOpen(true) }).Style(
				headless.FadeMotion().Attr(), s.Height(34), s.PaddingX(12), s.Radius(9),
				s.Background(s.Palette.SurfaceHover), s.Hover(s.Background(s.Palette.SurfacePressed)),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).Children(func() { ui.Text("Open Find Bar") })
		})
		find.Bar(func(bar ui.Element) {
			bar.Style(s.Gap(6), s.Wrap(true))
			find.Input().Placeholder("Find text…").Style(
				s.Grow(1), s.Basis(144), s.MinWidth(80), s.Height(32), s.PaddingX(10), s.Radius(7),
				s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Focused(s.BorderColor(s.Palette.Accent)),
			)
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				find.Status().Style(s.MinWidth(48), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				step := s.Of(s.Height(32), s.PaddingX(9), s.Radius(7), s.Background(s.Palette.SurfaceHover),
					s.Hover(s.Background(s.Palette.SurfacePressed)), s.Disabled(s.Opacity(.45)))
				find.Previous("Previous").Style(step).Children(func() { ui.Text("Prev") })
				find.Next("Next").Style(step).Children(func() { ui.Text("Next") })
				find.Done("Done").Style(step).Children(func() { ui.Text("Done") })
			})
		})
		ui.Spans(func() []ui.Span {
			hits := matches.Get()
			if len(hits) == 0 {
				return []ui.Span{{Text: notes}}
			}
			active := current.Get()
			spans := make([]ui.Span, 0, len(hits)*2+1)
			pos := 0
			for i, h := range hits {
				if h[0] > pos {
					spans = append(spans, ui.Span{Text: notes[pos:h[0]]})
				}
				hl := s.Background(s.Palette.Accent.Alpha(.18))
				if i == active {
					hl = s.Of(s.Background(s.Palette.Accent.Alpha(.42)), s.FontWeight(s.Semibold))
				}
				spans = append(spans, ui.Span{Text: notes[h[0]:h[1]], Style: hl})
				pos = h[1]
			}
			if pos < len(notes) {
				spans = append(spans, ui.Span{Text: notes[pos:]})
			}
			return spans
		}).Style(s.Padding(4), s.LineHeight(1.5))
	})
}
