package headless

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSearchFieldEscapeClearAndUndo(t *testing.T) {
	query := ui.NewSignal("")
	other := ui.NewSignal("")
	locked := ui.NewSignal(false)
	escaped := false

	tt := ui.NewTester(func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape {
				escaped = true
				return true
			}
			return false
		}).Children(func() {
			Input(other).Label("Other")
			search := SearchField(query)
			search.Group().Children(func() {
				search.Input().ReadOnly(locked).Label("Filter")
				Show(search.HasQuery, func() {
					caption(search.Clear("Clear"), "Clear")
				})
			})
		})
	}, 360, 160)
	defer tt.Close()

	node, ok := tt.AccessByRole(ui.RoleTextField, "Filter")
	if !ok || !node.Search {
		t.Fatalf("expected searchbox field, got %+v (ok=%v)", node, ok)
	}
	if err := tt.Focus("Filter"); err != nil {
		t.Fatal(err)
	}
	tt.Type("alpha")
	tt.Key(0, ui.KeyEscape)
	if escaped || query.Peek() != "" || !tt.Focused("Filter") {
		t.Fatalf("first Escape should clear only: escaped=%v query=%q focused=%v", escaped, query.Peek(), tt.Focused("Filter"))
	}
	tt.Key(0, ui.KeyEscape)
	if !escaped {
		t.Fatal("empty SearchField swallowed Escape")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if query.Peek() != "alpha" {
		t.Fatalf("expected undo to restore alpha, got %q", query.Peek())
	}

	// Clearing from Clear button while another input has focus moves focus and clears.
	if err := tt.Focus("Other"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "" || !tt.Focused("Filter") {
		t.Fatalf("Clear button: query=%q focused=%v", query.Peek(), tt.Focused("Filter"))
	}

	// Read-only prevents clearing via both Escape and Clear button.
	query.Set("keep")
	locked.Set(true)
	tt.Frame()
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "keep" {
		t.Fatalf("read-only Clear mutated query to %q", query.Peek())
	}
	escaped = false
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "keep" || !escaped {
		t.Fatalf("read-only Escape: query=%q escaped=%v", query.Peek(), escaped)
	}

	if u, st := tt.Untracked(), tt.StaticEffects(); len(u)+len(st) != 0 {
		t.Fatalf("reactive issues: untracked=%v static=%v", u, st)
	}
}

func TestSearchFieldDisabledClear(t *testing.T) {
	query := ui.NewSignal("keep")
	tt := ui.NewTester(func() {
		search := SearchField(query)
		search.Group().Children(func() {
			search.Input().Label("Disabled Search").Disabled(true)
			caption(search.Clear("Clear"), "Clear")
		})
	}, 300, 120)
	defer tt.Close()

	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if query.Peek() != "keep" {
		t.Fatalf("disabled Clear mutated query to %q", query.Peek())
	}
}

func TestSearchFieldEscapeSurvivesCallerOnTextKey(t *testing.T) {
	query := ui.NewSignal("")
	shiftEnter := 0
	tt := ui.NewTester(func() {
		search := SearchField(query)
		ed := search.Input()
		ed.Label("Find")
		ed.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEnter && k.Mods == ui.Shift {
				shiftEnter++
				return true
			}
			return false
		})
	}, 300, 100)
	defer tt.Close()

	if err := tt.Focus("Find"); err != nil {
		t.Fatal(err)
	}
	tt.Type("needle")
	tt.Key(ui.Shift, ui.KeyEnter)
	if shiftEnter != 1 {
		t.Fatalf("expected Shift+Enter handler to run, got %d", shiftEnter)
	}
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "" {
		t.Fatalf("expected Escape to clear even after caller OnTextKey, got %q", query.Peek())
	}
}

func TestSearchTokensEntryRemovalClearAndEscape(t *testing.T) {
	tokens := ui.NewSignalFunc([]string{"status:open"}, slices.Equal[[]string])
	query := ui.NewSignal("")
	submits := 0
	escaped := 0

	tt := ui.NewTester(func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape {
				escaped++
				return true
			}
			return false
		}).Children(func() {
			st := SearchTokens(tokens, query, SearchTokensOptions{
				OnSubmit: func() { submits++ },
			})
			st.Group().Style(s.Width(320), s.Gap(4)).Children(func() {
				ui.For(tokens, func(v string) string { return v }, func(tok string) {
					st.Token(tok, tok).Children(func() {
						ui.Text(tok)
						caption(st.TokenRemove(tok, "Remove "+tok), "x")
					})
				})
				st.Input.Label("Search tokens").Style(s.Grow(1), s.MinWidth(60))
				Show(func() bool { return st.HasTokens() || st.HasQuery() }, func() {
					caption(st.Clear("Clear all"), "Clear all")
				})
			})
		})
	}, 420, 180)
	defer tt.Close()

	field, ok := tt.AccessByRole(ui.RoleTextField, "Search tokens")
	if !ok || !field.Search || field.AutoComplete != ui.AutoCompleteNone {
		t.Fatalf("expected free-form search textfield, got %+v (ok=%v)", field, ok)
	}
	if err := tt.Focus("Search tokens"); err != nil {
		t.Fatal(err)
	}
	// Comma splitting + trim + dedup.
	tt.Type(" go , status:open , rust,")
	if !slices.Equal(tokens.Peek(), []string{"status:open", "go", "rust"}) || query.Peek() != "" {
		t.Fatalf("after comma entry: tokens=%v query=%q", tokens.Peek(), query.Peek())
	}
	// Enter commits draft.
	tt.Type("author:ada")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(tokens.Peek(), []string{"status:open", "go", "rust", "author:ada"}) {
		t.Fatalf("after Enter commit: tokens=%v", tokens.Peek())
	}
	// Enter on empty triggers OnSubmit.
	tt.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("expected empty Enter to submit, got %d", submits)
	}
	// Backspace on empty removes last token.
	tt.Key(0, ui.KeyBackspace)
	if !slices.Equal(tokens.Peek(), []string{"status:open", "go", "rust"}) {
		t.Fatalf("after Backspace: tokens=%v", tokens.Peek())
	}
	// TokenRemove keeps focus in Input.
	if err := tt.Click("Remove go"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tokens.Peek(), []string{"status:open", "rust"}) || !tt.Focused("Search tokens") {
		t.Fatalf("after TokenRemove: tokens=%v focused=%v", tokens.Peek(), tt.Focused("Search tokens"))
	}
	// Escape clears non-empty query before bubbling.
	tt.Type("draft")
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "" || escaped != 0 {
		t.Fatalf("first Escape should clear draft: query=%q escaped=%d", query.Peek(), escaped)
	}
	tt.Key(0, ui.KeyEscape)
	if escaped != 1 {
		t.Fatalf("second Escape should bubble: escaped=%d", escaped)
	}
	// Clear button clears both tokens and query, preserving undo for query.
	tt.Type("next")
	if err := tt.Click("Clear all"); err != nil {
		t.Fatal(err)
	}
	if len(tokens.Peek()) != 0 || query.Peek() != "" || !tt.Focused("Search tokens") {
		t.Fatalf("after Clear all: tokens=%v query=%q focused=%v", tokens.Peek(), query.Peek(), tt.Focused("Search tokens"))
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if query.Peek() != "next" {
		t.Fatalf("expected undo to restore query 'next', got %q", query.Peek())
	}

	if u, st := tt.Untracked(), tt.StaticEffects(); len(u)+len(st) != 0 {
		t.Fatalf("reactive issues: untracked=%v static=%v", u, st)
	}
}

func TestSearchTokensFuzzySuggestionsAndEscapeOrder(t *testing.T) {
	tokens := ui.NewSignalFunc([]string{"author:ada"}, slices.Equal[[]string])
	query := ui.NewSignal("")
	escaped := 0
	all := []string{"author:ada", "status:open", "status:closed", "label:performance"}

	tt := ui.NewTester(func() {
		ui.Column().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape {
				escaped++
				return true
			}
			return false
		}).Children(func() {
			st := SearchTokens(tokens, query, SearchTokensOptions{
				Suggestions: func() []string { return all },
			})
			anchor := st.Group().Style(s.Width(320)).Children(func() {
				st.Input.Label("Filter").Style(s.Grow(1))
			})
			st.Popup(anchor, func(panel ui.Element) {
				panel.Style(s.Background(s.Palette.Surface))
			}, func(row ui.Element, value string) {
				row.Children(func() { ui.Text(value) })
			})
		})
	}, 420, 260)
	defer tt.Close()

	node, ok := tt.AccessByRole(ui.RoleComboBox, "Filter")
	if !ok || !node.Search || node.AutoComplete != ui.AutoCompleteList {
		t.Fatalf("expected searchable combobox, got %+v (ok=%v)", node, ok)
	}
	if err := tt.Focus("Filter"); err != nil {
		t.Fatal(err)
	}
	// Fuzzy match "lperf" finds "label:performance".
	tt.Type("lperf")
	if !tt.HasText("label:performance") || tt.HasText("author:ada") {
		t.Fatalf("unexpected fuzzy suggestions: %q", tt.Texts())
	}
	// Escape #1 closes popup, leaves query intact.
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("label:performance") || query.Peek() != "lperf" || escaped != 0 {
		t.Fatalf("Escape #1: texts=%q query=%q escaped=%d", tt.Texts(), query.Peek(), escaped)
	}
	// Escape #2 clears query.
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "" || escaped != 0 {
		t.Fatalf("Escape #2: query=%q escaped=%d", query.Peek(), escaped)
	}
	// Escape #3 bubbles.
	tt.Key(0, ui.KeyEscape)
	if escaped != 1 {
		t.Fatalf("Escape #3 should bubble: escaped=%d", escaped)
	}
	// Choose via Enter.
	tt.Type("stopn")
	if !tt.HasText("status:open") {
		t.Fatalf("expected fuzzy match status:open, got %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(tokens.Peek(), []string{"author:ada", "status:open"}) || query.Peek() != "" {
		t.Fatalf("after Enter pick: tokens=%v query=%q", tokens.Peek(), query.Peek())
	}
}

func TestSearchTokensExternalFilterAndCustomSeparator(t *testing.T) {
	tokens := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	query := ui.NewSignal("")
	tt := ui.NewTester(func() {
		st := SearchTokens(tokens, query, SearchTokensOptions{
			ExternalFilter: true,
			Separator:      ";",
			Suggestions:    func() []string { return []string{"zeta", "alpha"} },
		})
		anchor := st.Group().Style(s.Width(300)).Children(func() {
			st.Input.Label("Tags").Style(s.Grow(1))
		})
		st.Popup(anchor, func(panel ui.Element) {}, func(row ui.Element, value string) {
			row.Children(func() { ui.Text(value) })
		})
	}, 400, 220)
	defer tt.Close()

	if err := tt.Focus("Tags"); err != nil {
		t.Fatal(err)
	}
	tt.Type("x;y")
	if !slices.Equal(tokens.Peek(), []string{"x"}) || query.Peek() != "y" {
		t.Fatalf("custom separator failed: tokens=%v query=%q", tokens.Peek(), query.Peek())
	}
	texts := tt.Texts()
	if zi, ai := slices.Index(texts, "zeta"), slices.Index(texts, "alpha"); zi < 0 || ai < zi {
		t.Fatalf("ExternalFilter did not preserve caller order: %q", texts)
	}
}

func TestFindBarLifecycleShortcutsAndClamping(t *testing.T) {
	open := ui.NewSignal(false)
	query := ui.NewSignal("")
	current := ui.NewSignal(0)
	doc := "the cat sat on the mat with the hat"
	matches := func() int {
		if q := query.Get(); q != "" {
			return strings.Count(doc, q)
		}
		return 0
	}

	tt := ui.NewTester(func() {
		find := FindBar(open, query, matches, current)
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.Shortcut(ui.Cmd, ui.KeyF, func() { find.SetOpen(true) })
			find.Bar(func(bar ui.Element) {
				find.Input().Style(s.Width(160))
				find.Status()
				caption(find.Previous("Previous"), "Prev")
				caption(find.Next("Next"), "Next")
				caption(find.Done("Done"), "Done")
			})
			ui.Text(doc)
		})
	}, 600, 240)
	defer tt.Close()

	tt.Key(ui.Cmd, ui.KeyF)
	if !open.Peek() || !tt.Focused("Find") {
		t.Fatalf("Cmd+F failed: open=%v focused=%v", open.Peek(), tt.Focused("Find"))
	}
	tt.Type("the")
	if !tt.HasText("1 of 3") {
		t.Fatalf("expected '1 of 3', got %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if current.Peek() != 2 || !tt.HasText("3 of 3") {
		t.Fatalf("Enter twice: current=%d texts=%q", current.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if current.Peek() != 0 {
		t.Fatalf("wrap forward failed: %d", current.Peek())
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	if current.Peek() != 2 {
		t.Fatalf("Shift+Enter wrap backward failed: %d", current.Peek())
	}

	nextKey, nextMod := ui.KeyF3, ui.Modifiers(0)
	if runtime.GOOS == "darwin" {
		nextKey, nextMod = ui.KeyG, ui.Cmd
	}
	tt.Key(nextMod, nextKey)
	if current.Peek() != 0 {
		t.Fatalf("next shortcut failed: %d", current.Peek())
	}
	tt.Key(ui.Shift|nextMod, nextKey)
	if current.Peek() != 2 {
		t.Fatalf("prev shortcut failed: %d", current.Peek())
	}

	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if current.Peek() != 0 {
		t.Fatalf("Next button failed: %d", current.Peek())
	}

	// Fewer matches clamp current.
	current.Set(2)
	query.Set("the c")
	tt.Frame()
	if current.Peek() != 0 || !tt.HasText("1 of 1") {
		t.Fatalf("clamp failed: current=%d texts=%q", current.Peek(), tt.Texts())
	}

	// Escape closes.
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape left FindBar open")
	}

	// Rapid reopen mid-exit focuses and selects previous query.
	tt.Advance(20 * time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("xyz")
	if query.Peek() != "xyz" {
		t.Fatalf("reopen did not replace previous query: %q", query.Peek())
	}
	if !tt.HasText("No matches") {
		t.Fatalf("expected 'No matches', got %q", tt.Texts())
	}
	if n, ok := tt.AccessByRole(ui.RoleStatus, "No matches"); !ok {
		t.Fatalf("missing RoleStatus node: %+v", n)
	}
	if _, ok := tt.AccessByRole(ui.RoleToolbar, "Find"); !ok {
		t.Fatal("missing RoleToolbar node")
	}
	if n, ok := tt.AccessByRole(ui.RoleButton, "Next"); !ok || !n.Disabled {
		t.Fatalf("expected Next disabled with zero matches: %+v (ok=%v)", n, ok)
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Fatal("Done left FindBar open")
	}
	if u, st := tt.Untracked(), tt.StaticEffects(); len(u)+len(st) != 0 {
		t.Fatalf("reactive issues: untracked=%v static=%v", u, st)
	}
}

func TestFindBarDisableAutoFocusAndCustomStatus(t *testing.T) {
	open := ui.NewSignal(true)
	query := ui.NewSignal("go")
	other := ui.NewSignal("")
	tt := ui.NewTester(func() {
		find := FindBar(open, query, func() int {
			if query.Get() == "go" {
				return 2
			}
			return 0
		}, nil, FindBarOptions{Label: "Find notes", DisableAutoFocus: true})
		ui.Column().Children(func() {
			Input(other).Label("Editor").AutoFocus()
			find.Bar(func(ui.Element) {
				find.Input()
				find.Status(func(cur, total int, q string) string {
					if total == 0 {
						return "none"
					}
					return string(rune('1'+cur)) + "/" + string(rune('0'+total)) + ":" + q
				})
			})
		})
	}, 400, 140)
	defer tt.Close()

	if !tt.Focused("Editor") {
		t.Fatal("DisableAutoFocus stole focus from Editor")
	}
	if !tt.HasText("1/2:go") {
		t.Fatalf("custom status missing: %q", tt.Texts())
	}
}

func TestFindReplaceUsesEditorRuneOffsets(t *testing.T) {
	text := ui.NewSignal("山🌙 水🌙")
	query := ui.NewSignal("🌙")
	var find FindReplaceParts
	var editor *ui.TextAreaElement
	tt := ui.NewTester(func() {
		editor = ui.TextArea(text)
		find = FindReplace(ui.NewSignal(true), query, text.Get)
	}, 320, 180)
	defer tt.Close()
	apply := func(a, b int, value string) { editor.ReplaceText(a, b, value) }
	find.Step(1)
	if find.Replace("夜", false, apply) != 1 || text.Peek() != "山🌙 水夜" {
		t.Fatalf("wrong single edit: %q", text.Peek())
	}
	query.Set("山")
	tt.Frame()
	if find.Replace("林山", true, apply) != 1 || text.Peek() != "林山🌙 水夜" {
		t.Fatalf("wrong replacement: %q", text.Peek())
	}
}

func TestSearchTokensSeparatorChanges(t *testing.T) {
	for _, tc := range []struct{ prefix, input, want string }{
		{"go", ",", "go|"},
		{"", "go,rust,tail", "go,rust|tail"},
		{"", "go,", "go|"},
		{"go", ",go", "go|go"},
	} {
		t.Run(tc.prefix+"+"+tc.input, func(t *testing.T) {
			tokens := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
			query := ui.NewSignal("")
			var changes []string
			tt := ui.NewTester(func() {
				st := SearchTokens(tokens, query)
				st.Input.Label("Filter")
				st.Input.OnChange(func() {
					changes = append(changes, strings.Join(tokens.Peek(), ",")+"|"+query.Peek())
				})
			}, 320, 120)
			defer tt.Close()
			if err := tt.Focus("Filter"); err != nil {
				t.Fatal(err)
			}
			if tc.prefix != "" {
				tt.Type(tc.prefix)
			}
			changes = nil
			tt.Type(tc.input)
			if !slices.Equal(changes, []string{tc.want}) {
				t.Errorf("separator changes = %q, want [%q]", changes, tc.want)
			}
			tt.Type("x")
			if !slices.Equal(changes, []string{tc.want, tc.want + "x"}) {
				t.Errorf("continued typing = %q", changes)
			}
		})
	}
}

func TestSearchTokensSuggestionChanges(t *testing.T) {
	tokens := ui.NewSignalFunc([]string{"old"}, slices.Equal[[]string])
	query := ui.NewSignal("")
	var changes []string
	tt := ui.NewTesterWith(func() {
		st := SearchTokens(tokens, query, SearchTokensOptions{
			Suggestions:      func() []string { return []string{"old", "first", "first", "second", "abc"} },
			DisableSeparator: true,
			Limit:            1,
		})
		st.Input.OnChange(func() {
			changes = append(changes, strings.Join(tokens.Peek(), ",")+"|"+query.Peek())
		})
		anchor := st.Group().Style(s.Width(320)).Children(func() {
			st.Input.Label("Filter").Style(s.Grow(1))
			caption(st.Clear("Clear"), "Clear")
		})
		st.Popup(anchor, func(ui.Element) {}, func(row ui.Element, value string) {
			row.Children(func() { ui.Text(value) })
		})
	}, 420, 260, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if err := tt.Focus("Filter"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ab")
	if !tt.HasText("abc") || tt.HasText("first") {
		t.Fatalf("filtered suggestions = %q", tt.Texts())
	}
	changes = nil
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(changes, []string{"old,abc|"}) {
		t.Errorf("pick changes = %q", changes)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if query.Peek() != "ab" || !slices.Equal(tokens.Peek(), []string{"old", "abc"}) {
		t.Errorf("undo pick: query=%q tokens=%v", query.Peek(), tokens.Peek())
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if query.Peek() != "" {
		t.Fatalf("redo pick query = %q", query.Peek())
	}
	tt.Type("draft")
	changes = nil
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(changes, []string{"old,abc,draft|"}) {
		t.Errorf("free-form changes = %q", changes)
	}
	tt.Type("x")
	changes = nil
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changes, []string{"|"}) {
		t.Errorf("clear changes = %q", changes)
	}
	if tt.HasText("old") {
		t.Fatal("clearing the query reopened suggestions")
	}
	tt.Type("ab")
	changes = nil
	if err := tt.Click("abc"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changes, []string{"abc|"}) {
		t.Errorf("click changes = %q", changes)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if query.Peek() != "ab" {
		t.Errorf("undo click query = %q", query.Peek())
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if query.Peek() != "" {
		t.Fatalf("redo click query = %q", query.Peek())
	}
	changes = nil
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changes, []string{"|"}) {
		t.Errorf("tokens-only clear changes = %q", changes)
	}
}

func TestSearchTokensTriggerSuggestions(t *testing.T) {
	tokens := ui.NewSignalFunc([]string{"old"}, slices.Equal[[]string])
	var changes []string
	tt := ui.NewTesterWith(func() {
		st := SearchTokens(tokens, nil, SearchTokensOptions{
			Suggestions: func() []string { return []string{"old", "a", "a", "b", "c"} },
			Limit:       2,
		})
		st.Input.OnChange(func() {
			changes = append(changes, strings.Join(tokens.Peek(), ",")+"|"+st.Query())
		})
		anchor := st.Group().Style(s.Width(320)).Children(func() {
			st.Input.Label("Filter").Style(s.Grow(1))
			caption(st.Trigger("Show"), "Show")
		})
		st.Popup(anchor, func(ui.Element) {}, func(row ui.Element, value string) {
			row.Children(func() { ui.Text(value) })
		})
	}, 420, 260, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	if err := tt.Click("Show"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("a") || !tt.HasText("b") || tt.HasText("old") || tt.HasText("c") {
		t.Fatalf("trigger suggestions = %q", tt.Texts())
	}
	tokens.Set([]string{"a"})
	tt.Frame()
	if !tt.HasText("old") || !tt.HasText("b") || tt.HasText("a") || tt.HasText("c") {
		t.Fatalf("updated suggestions = %q", tt.Texts())
	}
	if err := tt.Click("b"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changes, []string{"a,b|"}) {
		t.Errorf("empty draft pick changes = %q", changes)
	}
}

func TestSearchTokensLockedOperations(t *testing.T) {
	for name, opts := range map[string]SearchTokensOptions{
		"readonly": {ReadOnly: true},
		"disabled": {Disabled: true},
	} {
		t.Run(name, func(t *testing.T) {
			tokens := ui.NewSignalFunc([]string{"old"}, slices.Equal[[]string])
			query := ui.NewSignal("ab")
			var st *SearchTokensParts
			tt := ui.NewTester(func() {
				st = SearchTokens(tokens, query, opts)
				st.Group().Children(func() {
					caption(st.Clear("Clear"), "Clear")
					caption(st.TokenRemove("old", "Remove"), "Remove")
					caption(st.Trigger("Show"), "Show")
				})
			}, 420, 120)
			defer tt.Close()
			if st.Add("abc") || st.Remove("old") || st.RemoveLast() {
				t.Fatal("locked token operation succeeded")
			}
			st.ClearTokens()
			for _, label := range []string{"Clear", "Remove", "Show"} {
				if button, ok := tt.AccessByRole(ui.RoleButton, label); !ok || !button.Disabled {
					t.Errorf("%s should be disabled", label)
				}
			}
			if !slices.Equal(tokens.Peek(), []string{"old"}) || query.Peek() != "ab" {
				t.Fatalf("locked tokens=%q query=%q", tokens.Peek(), query.Peek())
			}
		})
	}
}

func TestFindReplaceClampsWithoutBar(t *testing.T) {
	text := ui.NewSignal("aaa")
	var find FindReplaceParts
	tt := ui.NewTester(func() {
		find = FindReplace(ui.NewSignal(true), ui.NewSignal("a"), text.Get)
	}, 320, 120)
	defer tt.Close()
	find.Step(2)
	if find.Current() != 2 {
		t.Fatal("expected third match")
	}
	text.Set("aa")
	tt.Frame()
	if got := find.Current(); got != 1 {
		t.Errorf("after shrink current = %d, want 1", got)
	}
	find.Step(1)
	if got := find.Current(); got != 0 {
		t.Errorf("after wrap current = %d, want 0", got)
	}
}
