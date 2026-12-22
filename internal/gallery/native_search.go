package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func searchPages() []*docPage {
	return []*docPage{
		headlessPage("SearchTokens", "Search Tokens", examples.SearchTokens,
			"Filter messages with removable terms and live suggestions.",
			[]apiRow{{"tokens", "*ui.Signal[[]string]", "—", "Committed filter values."}, {"query", "*ui.Signal[string]", "nil", "Text still being edited."}, {"opts", "...SearchTokensOptions", "optional", "Customize suggestions, separators, matching and submission."}},
			"Give every remove button a name that includes its token.", keyRow{"Enter", "Commit a term."}, keyRow{"Backspace", "Remove the last term when the field is empty."}),
		headlessPage("FindBar", "Find Bar", examples.FindBar,
			"Step through matches inside a view with keyboard shortcuts, live count and Escape dismissal.",
			[]apiRow{
				{"open", "*ui.Signal[bool]", "—", "Controls whether the find bar is mounted."},
				{"query", "*ui.Signal[string]", "—", "Stores the current search text."},
				{"matches", "func() int", "—", "Counts matches reactively for the current query."},
				{"current", "*ui.Signal[int]", "internal", "Tracks the zero-based active match index, clamped to match bounds."},
				{"opts", "...FindBarOptions", "optional", "Set an accessible toolbar label or disable autofocus on open."},
			},
			"The bar exposes RoleToolbar and the match summary exposes RoleStatus for live announcements.",
			keyRow{"Enter / Shift+Enter", "Move to the next or previous match."},
			keyRow{"Cmd+G / F3", "Jump to the next match (add Shift for previous)."},
			keyRow{"Escape", "Close the find bar."},
		),
	}
}
