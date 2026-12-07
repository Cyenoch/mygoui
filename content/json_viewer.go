package content

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JSONViewerOptions configures a JSON tree. Source is the document; pass
// string(data) for bytes, converted where the data changes rather than in
// every build, or supply SourceFunc for reactive documents. Title names the
// viewer in its header, "JSON" when empty. Height is the tree's height in DIPs;
// zero makes it as high as its rows, up to 320 DIPs. ExpandDepth is how many
// levels are open when the viewer first shows a document: two when zero, only
// the root when negative. Toolbar adds a search field above the tree, with the
// number of matches and a way to step through them. OnError receives a clipboard
// failure of a copy.
type JSONViewerOptions struct {
	Source      string
	SourceFunc  func() string
	Title       string
	Height      float32
	ExpandDepth int
	Toolbar     bool
	OnError     func(error)
	// State is caller-owned expansion and scroll state; the viewer keeps
	// its own when nil.
	State *JSONViewerState
}

type jsonKey struct {
	doc uint64
	idx int
}

// JSONViewerState holds which nodes of a document are open, the row chosen
// and the scroll position. Nodes stay open by their path when Source changes.
//
// Query marks the keys and values holding it, whatever their case, and
// chooses the first of them, opening the objects and arrays above it; the
// toolbar's field writes it.
type JSONViewerState struct {
	querySig    *ui.Signal[string]
	open        *ui.Set[jsonKey]
	selectedSig *ui.Signal[jsonKey]
	rootsSig    *ui.Signal[[]jsonKey]
	errSig      *ui.Signal[string]
	matchIdxSig *ui.Signal[int]
	matchCntSig *ui.Signal[int]
	matchQrySig *ui.Signal[string]
	treeEl      *ui.TreeElement[jsonKey, jsonKey]
	searchEl    ui.Element

	docGen  uint64
	doc     *jsonDoc
	source  string
	err     error
	loaded  bool
	pending jsonExpansion
	found   jsonMatches
}

type jsonExpansion uint8

const (
	jsonExpansionKept jsonExpansion = iota
	jsonExpandAll
	jsonCollapseAll
)

func (s *JSONViewerState) init() {
	if s.querySig == nil {
		s.querySig = ui.NewSignal("")
	}
	if s.open == nil {
		s.open = ui.NewSet[jsonKey]()
	}
	if s.selectedSig == nil {
		s.selectedSig = ui.NewSignal(jsonKey{})
	}
	if s.rootsSig == nil {
		s.rootsSig = ui.NewSignalFunc([]jsonKey(nil), slices.Equal)
	}
	if s.errSig == nil {
		s.errSig = ui.NewSignal("")
	}
	if s.matchIdxSig == nil {
		s.matchIdxSig = ui.NewSignal(-1)
	}
	if s.matchCntSig == nil {
		s.matchCntSig = ui.NewSignal(0)
	}
	if s.matchQrySig == nil {
		s.matchQrySig = ui.NewSignal("")
	}
}

// Query returns the current search query.
func (s *JSONViewerState) Query() string {
	s.init()
	return s.querySig.Get()
}

// SetQuery updates the search query.
func (s *JSONViewerState) SetQuery(q string) {
	s.init()
	s.querySig.Set(q)
}

// QuerySignal returns the reactive signal holding the search query.
func (s *JSONViewerState) QuerySignal() *ui.Signal[string] {
	s.init()
	return s.querySig
}

// ExpandAll opens every object and array.
func (s *JSONViewerState) ExpandAll() {
	s.init()
	if s.doc == nil {
		s.pending = jsonExpandAll
		return
	}
	s.pending = jsonExpansionKept
	keys := make([]jsonKey, 0, len(s.doc.nodes))
	keys = append(keys, jsonKey{doc: s.docGen, idx: 0})
	for i := range s.doc.nodes {
		if i > 0 && s.doc.nodes[i].kids != nil {
			keys = append(keys, jsonKey{doc: s.docGen, idx: i})
		}
	}
	s.open.Replace(keys...)
}

// CollapseAll closes every object and array below the root.
func (s *JSONViewerState) CollapseAll() {
	s.init()
	if s.doc == nil {
		s.pending = jsonCollapseAll
		return
	}
	s.pending = jsonExpansionKept
	s.open.Replace(jsonKey{doc: s.docGen, idx: 0})
}

// Err returns the parse error from the last source load, if any.
func (s *JSONViewerState) Err() error { return s.err }

// FocusSearch focuses the toolbar's search field, as Cmd+F (Ctrl+F) does
// inside the viewer, for a Find command of the window.
func (s *JSONViewerState) FocusSearch() {
	if s.searchEl.Valid() {
		s.searchEl.Focus()
	}
}

type jsonKind uint8

const (
	jsonObject jsonKind = iota
	jsonArray
	jsonString
	jsonNumber
	jsonKeyword
)

// jsonNode is one value of a document. A scalar's text, and a container's,
// is source[from:to].
type jsonNode struct {
	key      string // member name in an object
	kind     jsonKind
	parent   int // -1 for the root
	index    int // position among its siblings
	from, to int
	// kids are the node's children in document order; nil for a scalar and
	// for an empty object or array, which shows no arrow.
	kids []int
}

type jsonDoc struct {
	source string
	nodes  []jsonNode
}

// parseJSON reads one JSON value into nodes in document order, keeping the
// order of object members.
func parseJSON(source string) (*jsonDoc, error) {
	dec := json.NewDecoder(strings.NewReader(source))
	dec.UseNumber()
	doc := &jsonDoc{source: source}
	var open []int // the containers being read, innermost last
	key, keyed := "", false
	for {
		from := jsonValueStart(source, int(dec.InputOffset()))
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) && len(doc.nodes) > 0 && len(open) == 0 {
			return doc, nil
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				err = io.ErrUnexpectedEOF
			}
			return nil, fmt.Errorf("content: invalid JSON at byte %d: %w", dec.InputOffset(), err)
		}
		if len(doc.nodes) > 0 && len(open) == 0 {
			return nil, fmt.Errorf("content: invalid JSON at byte %d: data after the document", from)
		}
		to := int(dec.InputOffset())
		parent := -1
		if len(open) > 0 {
			parent = open[len(open)-1]
		}
		if delim, ok := tok.(json.Delim); ok && (delim == '}' || delim == ']') {
			doc.nodes[parent].to = to
			open = open[:len(open)-1]
			continue
		}
		if name, ok := tok.(string); ok && parent >= 0 && doc.nodes[parent].kind == jsonObject && !keyed {
			key, keyed = name, true
			continue
		}
		node := jsonNode{key: key, parent: parent, from: from, to: to}
		key, keyed = "", false
		at := len(doc.nodes)
		if parent >= 0 {
			node.index = len(doc.nodes[parent].kids)
			doc.nodes[parent].kids = append(doc.nodes[parent].kids, at)
		}
		switch v := tok.(type) {
		case json.Delim:
			node.kind = jsonArray
			if v == '{' {
				node.kind = jsonObject
			}
			open = append(open, at)
		case string:
			node.kind = jsonString
		case json.Number:
			node.kind = jsonNumber
		default: // true, false and null
			node.kind = jsonKeyword
		}
		doc.nodes = append(doc.nodes, node)
	}
}

// jsonValueStart skips the white space and separators before a token.
func jsonValueStart(source string, at int) int {
	for at < len(source) && strings.IndexByte(" \t\r\n,:", source[at]) >= 0 {
		at++
	}
	return at
}

func (s *JSONViewerState) childrenOf(k jsonKey) []jsonKey {
	if s.doc == nil || k.doc != s.docGen || k.idx < 0 || k.idx >= len(s.doc.nodes) {
		return nil
	}
	kids := s.doc.nodes[k.idx].kids
	if kids == nil {
		return nil
	}
	out := make([]jsonKey, len(kids))
	for i, kid := range kids {
		out[i] = jsonKey{doc: s.docGen, idx: kid}
	}
	return out
}

// path returns the JSONPath of node i, as $.items[0].name.
func (d *jsonDoc) path(i int) string {
	if i == 0 {
		return "$"
	}
	n := &d.nodes[i]
	parent := d.path(n.parent)
	switch {
	case d.nodes[n.parent].kind == jsonArray:
		return parent + "[" + strconv.Itoa(n.index) + "]"
	case jsonIdentifier(n.key):
		return parent + "." + n.key
	}
	return parent + "[" + strconv.Quote(n.key) + "]"
}

func jsonIdentifier(key string) bool {
	if key == "" || !identStart(key[0]) {
		return false
	}
	for i := 1; i < len(key); i++ {
		if !identStart(key[i]) && !digit(key[i]) {
			return false
		}
	}
	return true
}

// value returns what copying node i writes: a string's characters, and
// the JSON text of any other value.
func (d *jsonDoc) value(i int) string {
	n := &d.nodes[i]
	text := d.source[n.from:n.to]
	if n.kind != jsonString {
		return text
	}
	var s string
	// The decoder accepted this token, so it unquotes.
	_ = json.Unmarshal([]byte(text), &s)
	return s
}

// load parses source when it changed. A document that does not parse keeps
// the last good one's open nodes for the next that does.
func (s *JSONViewerState) load(source string, depth int) {
	if s.loaded && s.source == source {
		return
	}
	s.source, s.loaded = source, true
	doc, err := parseJSON(source)
	s.err = err
	if err != nil {
		s.errSig.Set(err.Error())
		return
	}
	s.errSig.Set("")
	previous := s.doc
	s.docGen++
	s.doc = doc
	s.selectedSig.Set(jsonKey{})
	if previous == nil {
		s.openLevels(depth)
		s.applyExpansion()
		s.rootsSig.Set([]jsonKey{{doc: s.docGen, idx: 0}})
		return
	}
	open := make(map[string]struct{}, s.open.PeekLen())
	for _, k := range s.open.PeekKeys() {
		if k.idx >= 0 && k.idx < len(previous.nodes) {
			open[previous.path(k.idx)] = struct{}{}
		}
	}
	var nextOpen []jsonKey
	for i := range doc.nodes {
		// The root stays in the set while it has no children, so that it
		// is open again once a later document gives it some.
		if i > 0 && doc.nodes[i].kids == nil {
			continue
		}
		if _, ok := open[doc.path(i)]; ok {
			nextOpen = append(nextOpen, jsonKey{doc: s.docGen, idx: i})
		}
	}
	s.open.Replace(nextOpen...)
	s.applyExpansion()
	s.rootsSig.Set([]jsonKey{{doc: s.docGen, idx: 0}})
}

// openLevels opens the root and the objects and arrays above depth levels.
func (s *JSONViewerState) openLevels(depth int) {
	var open []jsonKey
	open = append(open, jsonKey{doc: s.docGen, idx: 0})
	levels := make([]int, len(s.doc.nodes))
	for i := 1; i < len(levels); i++ {
		levels[i] = levels[s.doc.nodes[i].parent] + 1
		if levels[i] < depth && s.doc.nodes[i].kids != nil {
			open = append(open, jsonKey{doc: s.docGen, idx: i})
		}
	}
	s.open.Replace(open...)
}

// applyExpansion carries out a pending ExpandAll or CollapseAll requested before build.
func (s *JSONViewerState) applyExpansion() {
	pending := s.pending
	s.pending = jsonExpansionKept
	if pending == jsonExpansionKept || s.doc == nil {
		return
	}
	if pending == jsonCollapseAll {
		s.open.Replace(jsonKey{doc: s.docGen, idx: 0})
		return
	}
	s.ExpandAll()
}

// jsonDefaultMaxHeight bounds a tree without a Height, so that it stays
// virtualized however many nodes are open.
const jsonDefaultMaxHeight = 320

// jsonSelectedMaxLines bounds how many lines the chosen string wraps to;
// copying still takes all of it.
const jsonSelectedMaxLines = 30

// JSONViewer shows a JSON document as a tree whose objects and arrays open
// and close, building only the rows in view. Members keep the document's
// order. A closed object or array previews what it holds; the row chosen
// wraps its string in full, and Copy (Cmd or Ctrl and C) writes its value.
// A row's context menu copies its value or its path; a double click opens
// or closes it; the header expands or collapses every node and copies the
// document. The tree is MyGo's native tree: the arrows, Left and Right
// open and close nodes.
//
// Source that is not one valid JSON value returns the error, which the
// viewer shows in place of the tree.
func JSONViewer(o JSONViewerOptions) (ui.Element, error) {
	c := ui.Current()
	title := o.Title
	if title == "" {
		title = "JSON"
	}
	st := o.State
	if st == nil {
		st = &JSONViewerState{}
	}
	st.init()

	depth := o.ExpandDepth
	switch {
	case depth == 0:
		depth = 2
	case depth < 0:
		depth = 1
	}
	srcOf := func() string {
		if o.SourceFunc != nil {
			return o.SourceFunc()
		}
		return o.Source
	}

	st.load(srcOf(), depth)
	st.syncMatches()

	root := ui.Column().Style(
		mygostyle.AlignSelf(mygostyle.Stretch),
		mygostyle.MinWidth(0),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Radius(func() float32 { return theme.RadiusScale().XL }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Code }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).CodeForeground }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Role(ui.RoleGroup).Label(title)

	if o.SourceFunc != nil || st.querySig != nil {
		type jsonSyncKey struct {
			src   string
			query string
		}
		ui.Watch(func() jsonSyncKey {
			return jsonSyncKey{src: srcOf(), query: st.querySig.Get()}
		}, func(k, _ jsonSyncKey) {
			st.load(k.src, depth)
			st.syncMatches()
		})
	}

	root.OnShortcut(ui.Cmd, ui.KeyC, func() {
		if st.err != nil {
			return
		}
		// The search field keeps its own copy, so only the tree's copy is
		// the chosen row's.
		if i, ok := st.chosen(); ok && !st.searchEl.Focused() {
			c.WriteClipboardThen(st.doc.value(i), func(err error) {
				if err != nil && o.OnError != nil {
					o.OnError(err)
				}
			})
		}
	})
	if o.Toolbar {
		root.OnShortcut(ui.Cmd, ui.KeyF, func() {
			if st.err == nil {
				st.FocusSearch()
			}
		})
	}

	root.Children(func() {
		jsonViewerHeader(title, st, &o)
		ui.Show(func() bool { return st.errSig.Get() != "" }, func() {
			jsonViewerError(st.errSig)
		})
		ui.Show(func() bool { return st.errSig.Get() == "" }, func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
				if o.Toolbar {
					jsonToolbar(st)
				}
				jsonViewerTree(title, st, &o)
			})
		})
	})
	return root, st.err
}

func jsonViewerHeader(title string, st *JSONViewerState, o *JSONViewerOptions) {
	c := ui.Current()
	m := locale.M()
	ts := theme.XS()
	ts.Weight = theme.WeightMedium
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(theme.Scale(40)),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Scale(theme.Space(1))),
		mygostyle.Padding(0, theme.Scale(10), 0, theme.Scale(theme.Space(4))),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.BorderWidth(0, 0, theme.Hairline, 0),
	).Children(func() {
		style.Text(ui.Text(title), ts).Style(
			mygostyle.Grow(1),
			mygostyle.MinWidth(0),
			mygostyle.SingleLine(true),
		).Unselectable()
		action := func(label string, icon *ui.SVG, do func()) {
			mygoui.Button(mygoui.ButtonOptions{
				Label: label, Icon: icon, IconOnly: true,
				Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				DisabledFunc: func() bool { return st.errSig.Get() != "" },
				OnClick:      do,
			})
		}
		// A button keeps its own alignment, so the row around them
		// centers them in the header.
		ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Gap(theme.Scale(theme.Space(1)))).Children(func() {
			action(m.ExpandAll, lucide.ChevronsUpDown(), st.ExpandAll)
			action(m.CollapseAll, lucide.ChevronsDownUp(), st.CollapseAll)
			CopyButton(CopyButtonOptions{
				TextFunc: func() string {
					if o.SourceFunc != nil {
						return o.SourceFunc()
					}
					return o.Source
				},
				Label:   copyLabel(title),
				Size:    theme.ButtonSmall,
				OnError: o.OnError,
			})
		})
	})
}

func jsonViewerError(errSig *ui.Signal[string]) {
	c := ui.Current()
	ts := theme.Code()
	ts.Size, ts.LineHeight = codeFontSize, codeLineHeight
	style.Text(ui.Text(errSig), ts).Style(
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).DestructiveForeground }),
		mygostyle.Padding(theme.Scale(theme.Space(4))),
	).Selectable().Role(ui.RoleAlert)
}

func jsonViewerTree(title string, st *JSONViewerState, o *JSONViewerOptions) {
	c := ui.Current()
	ts := theme.Code()
	ts.Size, ts.LineHeight = codeFontSize, codeLineHeight
	rows := jsonRows{ts: ts, st: st, onError: o.OnError}

	// The native tree fills its chosen row with the theme's accent, the
	// primary colour here: a quiet wash reads as the place of the keys
	// without burying the syntax colours.
	ui.Themed(func() *ui.Theme {
		quiet := *c.Theme()
		t := theme.ColorsFor(c)
		quiet.Accent = t.CodeForeground.Alpha(0.08)
		quiet.InactiveAccent = quiet.Accent
		quiet.AccentText = t.CodeForeground
		return &quiet
	}).Style(mygostyle.Background(mygostyle.Transparent), mygostyle.AlignSelf(mygostyle.Stretch), mygostyle.MinWidth(0)).Children(func() {
		// JSON reads left to right in a right-to-left interface too.
		treeAttrs := []mygostyle.Attr{
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.Padding(theme.Scale(theme.Space(2))),
		}
		if o.Height > 0 {
			treeAttrs = append(treeAttrs, mygostyle.Height(o.Height))
		} else {
			treeAttrs = append(treeAttrs, mygostyle.MaxHeight(jsonDefaultMaxHeight))
		}
		st.treeEl = ui.Tree(st.rootsSig, func(k jsonKey) jsonKey { return k }, st.childrenOf, func(k jsonKey, r ui.TreeRow) {
			rows.build(k, r)
		}).Expanded(st.open).
			Select(st.selectedSig).
			Label(title).
			OnActivate(func(k jsonKey) {
				if st.doc != nil && k.doc == st.docGen && k.idx < len(st.doc.nodes) && len(st.doc.nodes[k.idx].kids) > 0 {
					st.open.Toggle(k)
				}
			}).
			Style(treeAttrs...)
		st.treeEl.Direction(ui.LeftToRight)
	})
}

// chosen returns the node index of the chosen row, if any.
func (s *JSONViewerState) chosen() (int, bool) {
	if s.doc == nil {
		return 0, false
	}
	k := s.selectedSig.Peek()
	if k.doc != s.docGen || k.idx < 0 || k.idx >= len(s.doc.nodes) {
		return 0, false
	}
	return k.idx, true
}

// jsonRows builds tree rows.
type jsonRows struct {
	ts      theme.TextStyle
	st      *JSONViewerState
	onError func(error)
}

// text builds text with the search's matches highlighted reactively.
func (r *jsonRows) text(s string, colorFn func() mygostyle.Color, extraAttrs ...mygostyle.Attr) {
	ui.Dynamic(func() {
		q := r.st.matchQrySig.Get()
		attrs := make([]mygostyle.Attr, 0, 1+len(extraAttrs))
		attrs = append(attrs, mygostyle.TextColor(colorFn))
		attrs = append(attrs, extraAttrs...)
		if q == "" {
			style.Text(ui.Text(s), r.ts).Style(attrs...)
			return
		}
		style.Text(mygoui.Highlight(mygoui.HighlightOptions{
			Text: s, Queries: []string{q}, IgnoreCase: true,
		}), r.ts).Style(attrs...)
	})
}

func (r *jsonRows) build(k jsonKey, tr ui.TreeRow) {
	c := ui.Current()
	st := r.st
	doc := st.doc
	if doc == nil || k.doc != st.docGen || k.idx >= len(doc.nodes) {
		return
	}
	i := k.idx
	n := &doc.nodes[i]
	wrapped := func() bool {
		sel := st.selectedSig.Get()
		return sel == k && n.kind == jsonString
	}
	row := ui.Row().Style(
		mygostyle.Grow(1),
		mygostyle.Basis(0),
		mygostyle.MinWidth(0),
		mygostyle.Gap(theme.Scale(theme.Space(2))),
		mygostyle.Dynamic(func() mygostyle.Attr {
			if wrapped() {
				return mygostyle.Align(mygostyle.Start)
			}
			return mygostyle.Align(mygostyle.Center)
		}),
	)
	row.ContextMenu(func(m *ui.Menu) {
		msg := locale.M()
		copied := func(err error) {
			if err != nil && r.onError != nil {
				r.onError(err)
			}
		}
		m.Item(msg.CopyValue).OnClick(func() {
			c.WriteClipboardThen(doc.value(i), copied)
		})
		m.Item(msg.CopyPath).OnClick(func() {
			c.WriteClipboardThen(doc.path(i), copied)
		})
	})
	row.Children(func() {
		muted := func() mygostyle.Color { return theme.ColorsFor(c).Muted }
		switch {
		case n.parent < 0:
		case doc.nodes[n.parent].kind == jsonArray:
			style.Text(ui.Text(strconv.Itoa(n.index)), r.ts).Style(
				mygostyle.TextColor(muted),
				mygostyle.NoShrink(true),
			)
		default:
			ui.Row().Style(mygostyle.NoShrink(true), mygostyle.MaxWidth(mygostyle.Percent(50))).Children(func() {
				r.text(n.key, func() mygostyle.Color { return theme.ColorsFor(c).CodeForeground },
					mygostyle.MinWidth(0), mygostyle.SingleLine(true))
				style.Text(ui.Text(":"), r.ts).Style(
					mygostyle.TextColor(muted),
					mygostyle.NoShrink(true),
				)
			})
		}
		switch n.kind {
		case jsonObject, jsonArray:
			r.container(doc, k, tr)
		default:
			inkFn := func() mygostyle.Color {
				pal := theme.ColorsFor(c)
				sc := syntaxColorsOf(pal)
				switch n.kind {
				case jsonNumber:
					return sc.number
				case jsonKeyword:
					return pal.InfoForeground
				default:
					return sc.str
				}
			}
			r.text(doc.source[n.from:n.to], inkFn,
				mygostyle.Grow(1),
				mygostyle.Basis(0),
				mygostyle.MinWidth(0),
				mygostyle.Dynamic(func() mygostyle.Attr {
					if wrapped() {
						return mygostyle.MaxLines(jsonSelectedMaxLines)
					}
					return mygostyle.SingleLine(true)
				}),
			)
		}
	})
}

// container shows an object or array: its braces when empty, its opening
// brace while open, and what it holds while closed, with the count last.
func (r *jsonRows) container(doc *jsonDoc, k jsonKey, tr ui.TreeRow) {
	c := ui.Current()
	i := k.idx
	n := &doc.nodes[i]
	muted := func() mygostyle.Color { return theme.ColorsFor(c).Muted }
	if len(n.kids) == 0 {
		style.Text(ui.Text(doc.brief(i)), r.ts).Style(
			mygostyle.TextColor(muted),
			mygostyle.Grow(1),
			mygostyle.Basis(0),
			mygostyle.MinWidth(0),
			mygostyle.SingleLine(true),
		)
		return
	}
	preview := doc.preview(i)
	openBrace := preview[:1]
	style.Text(ui.Text(func() string {
		if r.st.open.Has(k) {
			return openBrace
		}
		return preview
	}), r.ts).Style(
		mygostyle.TextColor(muted),
		mygostyle.Grow(1),
		mygostyle.Basis(0),
		mygostyle.MinWidth(0),
		mygostyle.SingleLine(true),
	)
	count := r.ts
	count.Size--
	style.Text(ui.Text(strconv.Itoa(len(n.kids))), count).Style(
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted.Alpha(0.6) }),
		mygostyle.NoShrink(true),
	)
}
