package content

import (
	"strings"
	"unicode/utf8"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// jsonMatches are the nodes of a document whose key or scalar holds a query,
// found again only when the document or the query changes.
type jsonMatches struct {
	doc     *jsonDoc
	query   string // trimmed
	nodes   []int
	current int // index in nodes; -1 for none
}

// syncMatches finds the matches of Query. A new query chooses the first and
// shows it; a new document under the same query keeps the match the user is
// on, clamped to the new count, and leaves the selection and the scroll be.
func (s *JSONViewerState) syncMatches() {
	f := &s.found
	query := strings.TrimSpace(s.querySig.Peek())
	if s.doc == nil || f.doc == s.doc && f.query == query {
		return
	}
	queryChanged := f.query != query
	was := f.current
	f.doc, f.query, f.nodes, f.current = s.doc, query, f.nodes[:0], -1
	s.matchQrySig.Set(query)
	if query == "" {
		s.matchCntSig.Set(0)
		s.matchIdxSig.Set(-1)
		return
	}
	lower := strings.ToLower(query)
	for i := range s.doc.nodes {
		if s.doc.matches(i, lower) {
			f.nodes = append(f.nodes, i)
		}
	}
	s.matchCntSig.Set(len(f.nodes))
	if len(f.nodes) == 0 {
		s.matchIdxSig.Set(-1)
		return
	}
	if queryChanged {
		f.current = 0
		s.matchIdxSig.Set(0)
		s.reveal(f.nodes[0])
		return
	}
	f.current = min(max(was, 0), len(f.nodes)-1)
	s.matchIdxSig.Set(f.current)
}

// matches reports whether node i's key, or its text when it is a scalar,
// holds lower.
func (d *jsonDoc) matches(i int, lower string) bool {
	n := &d.nodes[i]
	if containsFold(n.key, lower) {
		return true
	}
	return n.kind != jsonObject && n.kind != jsonArray && containsFold(d.source[n.from:n.to], lower)
}

// step chooses the match d places after the current one, wrapping around.
func (s *JSONViewerState) step(d int) {
	f := &s.found
	if len(f.nodes) == 0 {
		return
	}
	f.current = (f.current + d + len(f.nodes)) % len(f.nodes)
	s.matchIdxSig.Set(f.current)
	s.reveal(f.nodes[f.current])
}

// reveal opens the nodes above node i, chooses its row and scrolls it into
// the middle of the tree.
func (s *JSONViewerState) reveal(i int) {
	nodes := s.doc.nodes
	for p := nodes[i].parent; p >= 0; p = nodes[p].parent {
		s.open.Add(jsonKey{doc: s.docGen, idx: p})
	}
	// Nodes are in document order, so the row of i is the number of nodes
	// before it that show.
	shown := make([]bool, i+1)
	row := 0
	for j := 0; j <= i; j++ {
		p := nodes[j].parent
		shown[j] = p < 0 || shown[p] && s.open.PeekHas(jsonKey{doc: s.docGen, idx: p})
		if shown[j] && j < i {
			row++
		}
	}
	s.selectedSig.Set(jsonKey{doc: s.docGen, idx: i})
	if s.treeEl == nil {
		return
	}
	// A long string wraps over many lines once chosen: its top shows, with
	// its key.
	align := mygostyle.Center
	if n := &nodes[i]; n.kind == jsonString && n.to-n.from > 200 {
		align = mygostyle.Start
	}
	s.treeEl.ScrollTo(row, align)
}

// jsonToolbar is the search field, the number of matches and the buttons
// stepping through them.
func jsonToolbar(st *JSONViewerState) {
	c := ui.Current()
	m := locale.M()
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Scale(theme.Space(2))),
		mygostyle.Padding(theme.Scale(theme.Space(1.5)), theme.Scale(theme.Space(2))),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.BorderWidth(0, 0, theme.Hairline, 0),
	).Children(func() {
		searchField(st.querySig, &st.searchEl, func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter {
				return false
			}
			if k.Mods&ui.Shift != 0 {
				st.step(-1)
			} else {
				st.step(1)
			}
			return true
		})
		// A button keeps its own alignment, so the row around them
		// centers them against the field.
		ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Scale(theme.Space(1)))).Children(func() {
			ui.Show(func() bool { return st.matchQrySig.Get() != "" }, func() {
				ts := theme.Code()
				ts.Size, ts.LineHeight = codeFontSize-1, codeLineHeight
				style.Text(ui.Text(func() string {
					at := 0
					if cur := st.matchIdxSig.Get(); cur >= 0 {
						at = cur + 1
					}
					return groupDigits(at) + " / " + groupDigits(st.matchCntSig.Get())
				}), ts).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
					mygostyle.NoShrink(true),
					mygostyle.MarginEnd(theme.Scale(theme.Space(1))),
				).Key("count").Unselectable().Role(ui.RoleStatus)
			})
			noMatches := func() bool { return st.matchCntSig.Get() == 0 }
			mygoui.Button(mygoui.ButtonOptions{
				Label: m.Previous, Icon: lucide.ChevronUp(), IconOnly: true, Variant: mygoui.ButtonGhost,
				Size: theme.ButtonSmall, DisabledFunc: noMatches, OnClick: func() { st.step(-1) },
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: m.Next, Icon: lucide.ChevronDown(), IconOnly: true, Variant: mygoui.ButtonGhost,
				Size: theme.ButtonSmall, DisabledFunc: noMatches, OnClick: func() { st.step(1) },
			})
		})
	})
}

// jsonPreviewLimit is about how many bytes of members a closed container's
// preview shows before it ends in an ellipsis.
const jsonPreviewLimit = 72

// jsonBriefRunes is how many characters of a string a preview shows.
const jsonBriefRunes = 24

// preview writes a non-empty container's members on one line, as
// {name: "Ada", tags: […]}.
func (d *jsonDoc) preview(i int) string {
	n := &d.nodes[i]
	open, end := byte('{'), byte('}')
	if n.kind == jsonArray {
		open, end = '[', ']'
	}
	var b strings.Builder
	b.WriteByte(open)
	for k, kid := range n.kids {
		if k > 0 {
			if b.Len() >= jsonPreviewLimit {
				b.WriteString(", …")
				break
			}
			b.WriteString(", ")
		}
		if n.kind == jsonObject {
			b.WriteString(d.nodes[kid].key)
			b.WriteString(": ")
		}
		b.WriteString(d.brief(kid))
	}
	b.WriteByte(end)
	return b.String()
}

// brief is a member in a preview: a scalar's text, a long string cut, and
// a container as {…} or [], whichever it holds.
func (d *jsonDoc) brief(i int) string {
	n := &d.nodes[i]
	switch n.kind {
	case jsonObject, jsonArray:
		open, end := "{", "}"
		if n.kind == jsonArray {
			open, end = "[", "]"
		}
		if len(n.kids) == 0 {
			return open + end
		}
		return open + "…" + end
	case jsonString:
		text := d.source[n.from:n.to]
		at := 0
		for range jsonBriefRunes + 1 {
			if at >= len(text)-1 {
				return text
			}
			_, w := utf8.DecodeRuneInString(text[at:])
			at += w
		}
		return text[:at] + `…"`
	}
	return d.source[n.from:n.to]
}
