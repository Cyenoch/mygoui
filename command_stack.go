package mygoui

import (
	"github.com/Cyenoch/mygostack/action"
	"github.com/Cyenoch/mygostack/fuzzy"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// ActionPaletteOptions identifies the host action that opens the palette.
type ActionPaletteOptions struct {
	// Toggle omits the opener from results and lets its primary Cmd/Ctrl
	// shortcut close the palette while the dialog holds root keys.
	Toggle action.ID
}

// ActionPalette shows the registry's available commands grouped by category.
// The host mounts the registry with action.Mount and owns the opening shortcut.
func ActionPalette(state *command.State, r *action.Registry, opts ...ActionPaletteOptions) {
	search := &actionSearch{registry: r, matcher: fuzzy.NewMatcher()}
	if len(opts) > 0 {
		search.toggle = opts[0].Toggle
	}
	commandPalette(state, search.rank, r.PaletteChoose(), search)
}

type actionSearch struct {
	registry *action.Registry
	toggle   action.ID
	matcher  *fuzzy.Matcher
	matches  []fuzzy.FieldMatch
}

func (s *actionSearch) bindInput(input *ui.TextInputElement) {
	action.UseOverlayInput(s.registry, input, action.OverlayInputOptions{Toggle: s.toggle})
}

func (s *actionSearch) rank(query string) []paletteEntry {
	items := s.registry.CommandItems().Get()
	pattern := fuzzy.Compile(query, fuzzy.WithCrossFieldTerms(true))
	// Prefer a title match to the same match in keywords or a category.
	weights := [...]int{2, 1, 1}
	s.matches = s.matcher.SearchFieldsInto(s.matches, pattern, len(items), len(weights),
		func(field int) int { return weights[field] },
		func(i, field int) string {
			switch field {
			case 0:
				return items[i].Title
			case 1:
				return items[i].Keywords
			default:
				return s.registry.Category(action.ID(items[i].ID))
			}
		})
	ranked := make([]rankedCommand, 0, len(s.matches))
	for _, match := range s.matches {
		item := items[match.Index]
		if action.ID(item.ID) != s.toggle {
			ranked = append(ranked, rankedCommand{item: item, groupLabel: s.registry.Category(action.ID(item.ID))})
		}
	}
	return groupPaletteEntries(ranked)
}

func (s *actionSearch) titles(query *ui.Signal[string], tokens func() Tokens) func(string) ui.Element {
	pattern := ui.NewMemoFunc(func() fuzzy.Pattern {
		return fuzzy.Compile(query.Get())
	}, nil)
	return func(title string) ui.Element {
		var spans []ui.Span
		return ui.Spans(func() []ui.Span {
			spans = fuzzy.HighlightSpansInto(spans, title, pattern.Get(), style.Background(matchHighlightColor(tokens())))
			return spans
		})
	}
}
