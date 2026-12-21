package uiarc

import (
	"cmp"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
	"weak"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type CommandGroup struct {
	Label string
	Items []command.Item
}

var commandGroupRegistry struct {
	mu      sync.RWMutex
	byFirst map[weak.Pointer[command.Item]]commandGroupMeta
}

type commandGroupMeta struct {
	length int
	groups []string
}

// GroupCommands preserves catalog order, keeps item details clean, and records
// group structure for CommandPalette section headings while making groups searchable.
func GroupCommands(groups ...CommandGroup) []command.Item {
	count := 0
	for _, group := range groups {
		count += len(group.Items)
	}
	items := make([]command.Item, 0, count)
	groupLabels := make([]string, 0, count)
	for _, group := range groups {
		for _, item := range group.Items {
			if group.Label != "" {
				if item.Keywords != "" {
					item.Keywords = group.Label + " " + item.Keywords
				} else {
					item.Keywords = group.Label
				}
			}
			items = append(items, item)
			groupLabels = append(groupLabels, group.Label)
		}
	}
	if len(items) > 0 {
		wp := weak.Make(&items[0])
		commandGroupRegistry.mu.Lock()
		if commandGroupRegistry.byFirst == nil {
			commandGroupRegistry.byFirst = make(map[weak.Pointer[command.Item]]commandGroupMeta)
		}
		commandGroupRegistry.byFirst[wp] = commandGroupMeta{length: len(items), groups: groupLabels}
		commandGroupRegistry.mu.Unlock()
		runtime.AddCleanup(&items[0], func(k weak.Pointer[command.Item]) {
			commandGroupRegistry.mu.Lock()
			delete(commandGroupRegistry.byFirst, k)
			commandGroupRegistry.mu.Unlock()
		}, wp)
	}
	return items
}

func lookupCommandGroups(items []command.Item) []string {
	if len(items) == 0 {
		return nil
	}
	wp := weak.Make(&items[0])
	commandGroupRegistry.mu.RLock()
	meta, ok := commandGroupRegistry.byFirst[wp]
	commandGroupRegistry.mu.RUnlock()
	if !ok || meta.length != len(items) {
		return nil
	}
	return meta.groups
}

type paletteEntry struct {
	key        string
	isGroup    bool
	groupLabel string
	item       command.Item
}

type rankedCommand struct {
	item       command.Item
	groupLabel string
	score      int
	order      int
}

func commandEntryKey(order int, id string) string {
	if id != "" {
		return id
	}
	return "\x00item:" + strconv.Itoa(order)
}

func rankPaletteEntries(items []command.Item, query string) []paletteEntry {
	groups := lookupCommandGroups(items)
	terms := strings.Fields(query)
	queries := make([][]rune, len(terms))
	for i, term := range terms {
		queries[i] = []rune(term)
	}
	ranked := make([]rankedCommand, 0, len(items))
	for i, item := range items {
		score, ok := commandItemScore(item, queries)
		if !ok {
			continue
		}
		groupLabel := ""
		if groups != nil {
			groupLabel = groups[i]
		}
		ranked = append(ranked, rankedCommand{item: item, groupLabel: groupLabel, score: score, order: i})
	}
	if len(terms) > 0 {
		slices.SortStableFunc(ranked, func(a, b rankedCommand) int {
			if c := cmp.Compare(b.score, a.score); c != 0 {
				return c
			}
			return cmp.Compare(a.order, b.order)
		})
	}

	if groups == nil {
		entries := make([]paletteEntry, len(ranked))
		for i, rc := range ranked {
			entries[i] = paletteEntry{key: commandEntryKey(rc.order, rc.item.ID), item: rc.item}
		}
		return entries
	}
	return groupPaletteEntries(ranked)
}

func groupPaletteEntries(ranked []rankedCommand) []paletteEntry {
	// Preserve group order when unfiltered, or order groups by top match score when filtering.
	var groupOrder []string
	byGroup := make(map[string][]int)
	for i, rc := range ranked {
		if _, exists := byGroup[rc.groupLabel]; !exists {
			groupOrder = append(groupOrder, rc.groupLabel)
		}
		byGroup[rc.groupLabel] = append(byGroup[rc.groupLabel], i)
	}

	entries := make([]paletteEntry, 0, len(ranked)+len(groupOrder))
	for _, grp := range groupOrder {
		if grp != "" {
			entries = append(entries, paletteEntry{
				key:        "\x00group:" + grp,
				isGroup:    true,
				groupLabel: grp,
			})
		}
		for _, i := range byGroup[grp] {
			rc := ranked[i]
			entries = append(entries, paletteEntry{key: commandEntryKey(rc.order, rc.item.ID), item: rc.item})
		}
	}
	return entries
}

func commandItemScore(item command.Item, terms [][]rune) (int, bool) {
	if len(terms) == 0 {
		return 0, true
	}
	score := 0
	for _, q := range terms {
		a, okA := commandFuzzy(item.Title, q)
		b, okB := commandFuzzy(item.Keywords, q)
		if !okA && !okB {
			return 0, false
		}
		if okA {
			a += 500
		}
		if !okA {
			a = b
		} else if okB {
			a = max(a, b)
		}
		score += a
	}
	return score, true
}

func commandFuzzy(text string, query []rune) (int, bool) {
	if len(query) == 0 {
		return 0, true
	}
	best, found := 0, false
	var prev rune
	pos := 0
	for _, r := range text {
		if commandFoldEqual(r, query[0]) && commandWordStart(prev, r, pos) {
			if score, ok := commandFuzzyFrom(text, query, pos); ok && (!found || score > best) {
				best, found = score, true
			}
		}
		prev, pos = r, pos+1
	}
	if found {
		return best, true
	}
	return commandFuzzyFrom(text, query, 0)
}

func commandWordStart(prev, r rune, pos int) bool {
	return pos == 0 || !unicode.IsLetter(prev) && !unicode.IsDigit(prev) || unicode.IsLower(prev) && unicode.IsUpper(r)
}

func commandFuzzyFrom(text string, query []rune, start int) (int, bool) {
	n := utf8.RuneCountInString(text)
	if len(query) > n-start {
		return 0, false
	}
	score, qi, prevMatch, first, last, prev := 0, 0, -2, -1, -2, rune(0)
	pos := 0
	for _, r := range text {
		if pos >= start && qi < len(query) && commandFoldEqual(r, query[qi]) {
			if first < 0 {
				first = pos
			}
			if pos == 0 {
				score += 40
			} else if commandWordStart(prev, r, pos) {
				score += 25
			}
			if pos == prevMatch+1 {
				score += 30
			} else {
				score -= pos - prevMatch
			}
			last = pos
			prevMatch = pos
			qi++
		}
		prev, pos = r, pos+1
	}
	if qi < len(query) {
		return 0, false
	}
	if first == 0 && last == len(query)-1 {
		score += 2000
		if n == len(query) {
			score += 2000
		}
	}
	return score, true
}

func commandFoldEqual(a, b rune) bool {
	if a == b {
		return true
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
}

var (
	palettePanelFace = style.Of(
		overlayMotion,
		style.MaxWidth(style.Percent(100)), style.MaxHeight(style.Percent(100)),
		style.Radius(20), style.BorderWidth(1), style.Padding(0), style.Gap(0),
		style.Overflow(style.Clip),
		style.Enter(style.Scale(.97), style.Y(6), style.Opacity(0)),
		style.Exit(style.Scale(.98), style.Y(4), style.Opacity(0)),
	)
	paletteSearchBarFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center),
		style.Width(style.Fill), style.MinHeight(54), style.Padding(8, 14), style.Gap(10),
		style.BorderWidth(0, 0, 1, 0), style.NoShrink(true),
	)
	paletteInputFace = style.Of(
		style.Grow(1), style.MinWidth(0), style.Padding(0), style.BorderWidth(0),
		style.Background(style.Transparent), style.Cursor(style.CursorText),
		style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.BodyWeight),
	)
	paletteEscFace = style.Of(
		buttonStyle,
		style.MinWidth(28), style.Height(24), style.MinHeight(24), style.Padding(0, 7),
		style.Radius(7), style.BorderWidth(1),
		style.FontSize(TypeScale.XS), style.FontWeight(TypeScale.LabelWeight),
	)
	paletteRowFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center),
		style.MinHeight(38), style.Padding(0, 10), style.Gap(10), style.Radius(8),
	)
	paletteGroupFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center),
		style.MinHeight(30), style.Padding(8, 10, 4, 10), style.Radius(0),
	)
	paletteKbdFace = style.Of(
		style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center),
		style.MinWidth(20), style.Height(20), style.Padding(0, 5), style.Radius(5),
		style.BorderWidth(1), style.NoShrink(true),
		style.FontSize(11), style.FontWeight(TypeScale.LabelWeight),
	)
)

// CommandPalette binds Cmd/Ctrl+K for the component's lifetime and renders a uiarc-styled
// modal command palette with real group headers, frameless search header, and neutral selection.
func CommandPalette[Items ui.ListValue[command.Item]](state *command.State, items Items, choose func(string)) {
	readItems := readListValue[command.Item](items)
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { state.Open.Set(true) })
	commandPalette(state, func(q string) []paletteEntry {
		return rankPaletteEntries(readItems(), q)
	}, choose, nil)
}

func commandPalette(state *command.State, rank func(string) []paletteEntry, choose func(string), actions *actionSearch) {
	tokens := CurrentTokens()
	ui.Watch(state.Open.Get, func(open, _ bool) {
		if !open {
			state.Query.Set("")
		}
	})

	headless.Dialog(state.Open).Portal(func(backdrop, panel ui.Element) {
		backdrop.Style(dialogBackdrop)
		label := state.Label
		if label == "" {
			label = "Command palette"
		}
		placeholder := state.Placeholder
		if placeholder == "" {
			placeholder = "Search commands"
		}
		emptyText := state.EmptyText
		if emptyText == "" {
			emptyText = "No results"
		}
		width := state.Width
		if width <= 0 {
			width = 560
		}
		height := state.Height
		if height <= 0 {
			height = 320
		}

		panel.BaseStyle(palettePanelFace, style.Width(width)).
			Style(style.Dynamic(func() style.Attr { return overlaySurfaceColors(tokens()) })).
			Label(label)

		shownEntries := ui.NewSignalFunc[[]paletteEntry](nil, nil).OwnedWrite()
		chosen := ui.NewSignal("").OwnedWrite()
		var list *ui.ListElement[paletteEntry, string]
		var input *ui.TextInputElement

		selectableIndexOf := func(entries []paletteEntry, key string) int {
			if key == "" {
				return -1
			}
			for idx, e := range entries {
				if !e.isGroup && !e.item.Disabled && e.key == key {
					return idx
				}
			}
			return -1
		}

		firstSelectable := func(entries []paletteEntry) (int, string) {
			for idx, e := range entries {
				if !e.isGroup && !e.item.Disabled {
					return idx, e.key
				}
			}
			return -1, ""
		}

		var prevQuery string
		firstBuild := true
		ui.Effect(func() {
			q := state.Query.Get()
			entries := rank(q)
			ui.Untrack(func() struct{} {
				shownEntries.Set(entries)
				curID := chosen.Peek()
				nextIdx := -1
				nextID := ""
				if !firstBuild && q == prevQuery {
					if idx := selectableIndexOf(entries, curID); idx >= 0 {
						nextIdx, nextID = idx, curID
					}
				}
				if nextID == "" {
					nextIdx, nextID = firstSelectable(entries)
				}
				chosen.Set(nextID)
				if list != nil && nextIdx >= 0 && (firstBuild || q != prevQuery) {
					list.ScrollTo(nextIdx, 0)
				}
				prevQuery = q
				firstBuild = false
				return struct{}{}
			})
		})

		pick := func(key string) {
			entries := shownEntries.Peek()
			idx := selectableIndexOf(entries, key)
			if idx < 0 {
				return
			}
			id := entries[idx].item.ID
			state.Open.Set(false)
			if choose != nil {
				choose(id)
			}
		}

		step := func(steps int) {
			entries := shownEntries.Peek()
			if len(entries) == 0 {
				return
			}
			cur := selectableIndexOf(entries, chosen.Peek())
			delta := 1
			count := steps
			if steps < 0 {
				delta = -1
				count = -steps
			}
			for range count {
				for idx := cur + delta; idx >= 0 && idx < len(entries); idx += delta {
					if !entries[idx].isGroup && !entries[idx].item.Disabled {
						cur = idx
						break
					}
				}
			}
			if cur >= 0 && cur < len(entries) && !entries[cur].isGroup && !entries[cur].item.Disabled {
				chosen.Set(entries[cur].key)
				if list != nil {
					list.ScrollTo(cur, 0)
				}
			}
		}

		jumpEdge := func(last bool) {
			entries := shownEntries.Peek()
			if last {
				for idx := len(entries) - 1; idx >= 0; idx-- {
					if !entries[idx].isGroup && !entries[idx].item.Disabled {
						chosen.Set(entries[idx].key)
						if list != nil {
							list.ScrollTo(idx, 0)
						}
						return
					}
				}
				return
			}
			if idx, key := firstSelectable(entries); idx >= 0 {
				chosen.Set(key)
				if list != nil {
					list.ScrollTo(idx, 0)
				}
			}
		}

		var title func(string) ui.Element
		if actions != nil {
			title = actions.titles(state.Query, tokens)
		} else {
			hl := newMatchHighlight(func() []string { return strings.Fields(state.Query.Get()) }, tokens)
			title = func(text string) ui.Element { return ui.Text(text).HighlightText(hl) }
		}

		// Top 54px frameless search header.
		searchBar := ui.Row().BaseStyle(paletteSearchBarFace).
			Style(style.Dynamic(func() style.Attr {
				t := tokens()
				return style.Of(style.Background(t.SurfaceRaised), style.BorderColor(t.BorderSubtle))
			}))
		searchBar.Children(func() {
			ui.Icon(lucide.Search()).BaseStyle(style.Size(18), style.NoShrink(true)).
				Style(style.TextColor(func() style.Color {
					t := tokens()
					if state.Query.Get() != "" {
						return t.Foreground
					}
					return t.TextMuted
				})).AccessHidden(true)

			input = headless.Input(state.Query).Placeholder(placeholder).OnSubmit(func() {
				if id := chosen.Peek(); id != "" {
					pick(id)
				}
			})
			input.AutoComplete(ui.AutoCompleteList)
			input.BaseStyle(paletteInputFace).
				Style(style.Dynamic(func() style.Attr {
					t := tokens()
					return style.Of(style.TextColor(t.Foreground), style.PlaceholderColor(t.TextMuted))
				})).
				Label(label).Role(ui.RoleComboBox).
				HasPopup(ui.PopupListBox).
				Expanded(state.Open).Focus()

			ui.Show(func() bool { return state.Query.Get() != "" }, func() {
				headless.Button("Clear search").KeepFocus().
					BaseStyle(shellIconButtonFace, style.Size(24), style.HitSlop(4), style.Radius(7)).
					Style(style.Dynamic(func() style.Attr { return shellIconColors(tokens()) })).
					OnClick(func() { input.ReplaceText(0, math.MaxInt, "") }).
					Children(func() { ui.Icon(lucide.X()).BaseStyle(style.Size(14)) })
			})

			headless.Button("Close").KeepFocus().TabStop(false).
				BaseStyle(paletteEscFace).
				Style(style.Dynamic(func() style.Attr {
					t := tokens()
					return style.Of(
						style.Background(style.Transparent), style.BorderColor(t.BorderSubtle), style.TextColor(t.TextMuted),
						style.Hover(style.Background(t.SurfaceMuted), style.TextColor(t.Foreground)),
					)
				})).
				OnClick(func() { state.Open.Set(false) }).
				Children(func() { ui.Text("ESC") })
		})

		searchBar.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyDown:
				step(1)
			case ui.KeyUp:
				step(-1)
			case ui.KeyPageDown:
				step(8)
			case ui.KeyPageUp:
				step(-8)
			case ui.KeyHome:
				jumpEdge(false)
			case ui.KeyEnd:
				jumpEdge(true)
			default:
				return false
			}
			return true
		})
		if actions != nil {
			actions.bindInput(input)
		}

		list = ui.List(shownEntries, func(e paletteEntry) string { return e.key }, func(entry paletteEntry, row ui.ListRow) {
			if entry.isGroup {
				row.Element().FocusRing(false).Style(paletteGroupFace).
					Style(style.Background(func() style.Color { return tokens().SurfaceRaised }))
				ui.Text(entry.groupLabel).BaseStyle(
					style.FontSize(TypeScale.XS), style.FontWeight(TypeScale.LabelWeight), style.SingleLine(true),
				).Style(style.TextColor(func() style.Color { return tokens().TextMuted })).Role(ui.RoleHeading).Level(3)
				return
			}
			it := entry.item
			row.Element().
				Disabled(it.Disabled).
				OnHover(func(in bool) {
					if in && !it.Disabled {
						chosen.Set(entry.key)
					}
				}).
				OnClick(func() { pick(entry.key) })
			if it.Detail != "" {
				row.Element().Description(it.Detail)
			}
			ui.Effect(func() {
				if row.Selected() {
					input.ActiveDescendant(row.Element())
				}
			})

			ui.Icon(lucide.Command()).BaseStyle(style.Size(15), style.NoShrink(true)).
				Style(style.TextColor(func() style.Color {
					t := tokens()
					if row.Selected() {
						return t.Foreground
					}
					return t.TextMuted
				})).AccessHidden(true)

			ui.Row().BaseStyle(style.Direction(style.Horizontal), style.Grow(1), style.MinWidth(0), style.Align(style.Baseline), style.Gap(8)).Children(func() {
				title(it.Title).BaseStyle(
					style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.BodyWeight), style.SingleLine(true),
				).Style(style.TextColor(func() style.Color { return tokens().Foreground }))
				if it.Detail != "" {
					ui.Text(it.Detail).BaseStyle(
						style.FontSize(TypeScale.XS), style.SingleLine(true), style.MinWidth(0),
					).Style(style.TextColor(func() style.Color { return tokens().TextSecondary }))
				}
			})

			if it.Shortcut.Key != ui.KeyUnknown {
				ui.Row().BaseStyle(paletteKbdFace).
					Style(style.Dynamic(func() style.Attr {
						t := tokens()
						return style.Of(style.Background(t.Surface), style.BorderColor(t.Border), style.TextColor(t.TextMuted))
					})).
					Children(func() {
						ui.Text(it.Shortcut.String()).BaseStyle(style.FontSize(11), style.FontWeight(TypeScale.LabelWeight), style.NoWrap(true))
					})
			}
		}).Select(chosen).RowLabel(func(e paletteEntry) string {
			if e.isGroup {
				return e.groupLabel
			}
			return e.item.Title
		})

		// Apply selection color before RowStyle: SelectionColor re-applies internal rowStyle in mygo.
		list.SelectionColor(neutralRowHoverBg).SelectionTextColor(style.Palette.Text)
		list.RowStyle(paletteRowFace)
		list.Header(func(e paletteEntry) bool { return e.isGroup })
		list.EstimatedRowHeight(38)
		list.KeepFocus()
		list.Label(label).Style(style.Height(height), style.MinHeight(0), style.Padding(0, 8, 6, 8), style.BorderWidth(0), style.Background(style.Transparent))
		list.Hidden(func() bool { return len(shownEntries.Get()) == 0 })

		input.Controls(list.Element)
		ui.Effect(func() {
			if chosen.Get() == "" {
				input.ActiveDescendant(ui.Element{})
			}
		})

		ui.Show(func() bool { return len(shownEntries.Get()) == 0 }, func() {
			ui.Column().BaseStyle(
				style.Width(style.Fill), style.Padding(28, 16),
				style.Align(style.Center), style.Justify(style.Center), style.Gap(6),
			).Role(ui.RoleStatus).Children(func() {
				ui.Icon(lucide.Search()).BaseStyle(style.Size(20)).Style(style.TextColor(func() style.Color { return tokens().TextMuted })).AccessHidden(true)
				ui.Text(emptyText).BaseStyle(style.FontSize(TypeScale.SM), style.FontWeight(TypeScale.LabelWeight)).
					Style(style.TextColor(func() style.Color { return tokens().Foreground }))
				ui.Text("Try a different search or clear the query.").BaseStyle(style.FontSize(TypeScale.XS)).
					Style(style.TextColor(func() style.Color { return tokens().TextSecondary }))
			})
		})
	})
}
