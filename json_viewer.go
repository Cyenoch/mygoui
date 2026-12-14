package mygoui

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type jsonNodeKind uint8

const (
	jsonObject jsonNodeKind = iota
	jsonArray
	jsonString
	jsonNumber
	jsonBool
	jsonNull
)

type jsonNode struct {
	Path         string
	Key          string
	Index        int // >= 0 for array elements, -1 otherwise
	Level        int
	Kind         jsonNodeKind
	Value        any
	DisplayValue string
	ChildCount   int
	Children     []*jsonNode
}

type jsonRow struct {
	Node    *jsonNode
	Open    bool
	Matched bool
}

// JSONViewerOptions configures JSONViewer.
type JSONViewerOptions struct {
	RootName           string
	DefaultExpandDepth int
	Collapsed          bool
	HideToolbar        bool
	HideSearch         bool
	HidePathBar        bool
	MaxHeight          float32
	Label              string
	Query              *ui.Signal[string]
	OnCopy             func(kind, path, text string)
	Style              []s.Attr
}

func normalizeJSONInput(data any) (any, error) {
	switch v := data.(type) {
	case nil:
		return nil, nil
	case string:
		var parsed any
		if err := json.Unmarshal([]byte(v), &parsed); err != nil {
			return nil, err
		}
		return parsed, nil
	case []byte:
		var parsed any
		if err := json.Unmarshal(v, &parsed); err != nil {
			return nil, err
		}
		return parsed, nil
	case json.RawMessage:
		var parsed any
		if err := json.Unmarshal(v, &parsed); err != nil {
			return nil, err
		}
		return parsed, nil
	case map[string]any, []any, bool, float64, float32, int, int64:
		return v, nil
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		var parsed any
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return nil, err
		}
		return parsed, nil
	}
}

func isJSONIdent(key string) bool {
	if key == "" {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLetter {
			return false
		}
		if !isLetter && !isDigit {
			return false
		}
	}
	return true
}

func childJSONPath(parent, key string, index int) string {
	if index >= 0 {
		return parent + "[" + strconv.Itoa(index) + "]"
	}
	if isJSONIdent(key) {
		return parent + "." + key
	}
	b, _ := json.Marshal(key)
	return parent + "[" + string(b) + "]"
}

func buildJSONTree(val any, path, key string, index, level int) *jsonNode {
	node := &jsonNode{
		Path:  path,
		Key:   key,
		Index: index,
		Level: level,
		Value: val,
	}
	switch v := val.(type) {
	case nil:
		node.Kind = jsonNull
		node.DisplayValue = "null"
	case bool:
		node.Kind = jsonBool
		node.DisplayValue = strconv.FormatBool(v)
	case string:
		node.Kind = jsonString
		node.DisplayValue = `"` + v + `"`
	case float64:
		node.Kind = jsonNumber
		node.DisplayValue = strconv.FormatFloat(v, 'g', -1, 64)
	case float32:
		node.Kind = jsonNumber
		node.DisplayValue = strconv.FormatFloat(float64(v), 'g', -1, 32)
	case int:
		node.Kind = jsonNumber
		node.DisplayValue = strconv.Itoa(v)
	case int64:
		node.Kind = jsonNumber
		node.DisplayValue = strconv.FormatInt(v, 10)
	case []any:
		node.Kind = jsonArray
		node.ChildCount = len(v)
		node.DisplayValue = formatJSONSummary(jsonArray, len(v))
		node.Children = make([]*jsonNode, len(v))
		for i, item := range v {
			node.Children[i] = buildJSONTree(item, childJSONPath(path, "", i), "", i, level+1)
		}
	case map[string]any:
		node.Kind = jsonObject
		node.ChildCount = len(v)
		node.DisplayValue = formatJSONSummary(jsonObject, len(v))
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		node.Children = make([]*jsonNode, len(keys))
		for i, k := range keys {
			node.Children[i] = buildJSONTree(v[k], childJSONPath(path, k, -1), k, -1, level+1)
		}
	default:
		node.Kind = jsonString
		node.DisplayValue = fmt.Sprint(v)
	}
	return node
}

func formatJSONSummary(kind jsonNodeKind, count int) string {
	if kind == jsonArray {
		if count == 1 {
			return "[1 item]"
		}
		return "[" + strconv.Itoa(count) + " items]"
	}
	if count == 1 {
		return "{1 key}"
	}
	return "{" + strconv.Itoa(count) + " keys}"
}

func collectBranchesToDepth(node *jsonNode, depth int, out map[string]bool) {
	if node == nil || (node.Kind != jsonObject && node.Kind != jsonArray) {
		return
	}
	if node.Level < depth {
		out[node.Path] = true
		for _, ch := range node.Children {
			collectBranchesToDepth(ch, depth, out)
		}
	}
}

func collectAllBranches(node *jsonNode, out map[string]bool) {
	if node == nil || (node.Kind != jsonObject && node.Kind != jsonArray) {
		return
	}
	out[node.Path] = true
	for _, ch := range node.Children {
		collectAllBranches(ch, out)
	}
}

func searchJSONTree(node *jsonNode, needle string, matched, ancestors map[string]bool) bool {
	if node == nil {
		return false
	}
	hit := false
	if node.Key != "" && strings.Contains(strings.ToLower(node.Key), needle) {
		hit = true
	}
	if node.Kind != jsonObject && node.Kind != jsonArray && strings.Contains(strings.ToLower(node.DisplayValue), needle) {
		hit = true
	}
	if hit {
		matched[node.Path] = true
	}
	childHit := false
	for _, ch := range node.Children {
		if searchJSONTree(ch, needle, matched, ancestors) {
			childHit = true
		}
	}
	if childHit {
		ancestors[node.Path] = true
	}
	return hit || childHit
}

func jsonCopyPayload(node *jsonNode) string {
	if node == nil {
		return ""
	}
	if node.Kind == jsonString {
		if str, ok := node.Value.(string); ok {
			return str
		}
	}
	if node.Kind == jsonObject || node.Kind == jsonArray {
		raw, err := json.MarshalIndent(node.Value, "", "  ")
		if err == nil {
			return string(raw)
		}
	}
	return node.DisplayValue
}

func jsonValueColor(kind jsonNodeKind, t Tokens) s.Color {
	switch kind {
	case jsonString:
		return t.Foreground.MixOklab(t.Tones.Green, .86)
	case jsonNumber:
		return t.Foreground.MixOklab(t.Tones.Sky, .88)
	case jsonBool:
		mix := float32(.76)
		if t.Dark {
			mix = .90
		}
		return t.Foreground.MixOklab(t.Tones.Amber, mix)
	default:
		return t.TextMuted
	}
}

func jsonNodeTypeName(kind jsonNodeKind) string {
	switch kind {
	case jsonObject:
		return "object"
	case jsonArray:
		return "array"
	case jsonString:
		return "string"
	case jsonNumber:
		return "number"
	case jsonBool:
		return "boolean"
	default:
		return "null"
	}
}

// JSONViewer renders a collapsible, searchable virtualized JSON tree with semantic
// light/dark colors, match highlighting, expand/collapse controls, and value/path copying.
func JSONViewer(data any, options JSONViewerOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()

	parsed, parseErr := normalizeJSONInput(data)
	if parseErr != nil {
		return Alert("Invalid JSON", NoticeOptions{
			Tone:        ErrorTone,
			Description: parseErr.Error(),
		})
	}

	rootName := options.RootName
	if rootName == "" {
		rootName = "root"
	}
	expandDepth := options.DefaultExpandDepth
	if options.Collapsed {
		expandDepth = 0
	} else if expandDepth == 0 {
		expandDepth = 1
	}
	maxH := options.MaxHeight
	if maxH <= 0 {
		maxH = 340
	}

	treeRoot := buildJSONTree(parsed, rootName, rootName, -1, 0)
	fullPretty := jsonCopyPayload(treeRoot)

	initialExpanded := map[string]bool{}
	collectBranchesToDepth(treeRoot, expandDepth, initialExpanded)
	expanded := ui.NewSignalFunc(initialExpanded, maps.Equal)

	query := options.Query
	if query == nil {
		query = ui.NewSignal("")
	}
	selectedPath := ui.NewSignal(rootName)
	selectedType := ui.NewSignal(jsonNodeTypeName(treeRoot.Kind))

	searchTerms := ui.NewMemoFunc(func() []string {
		q := strings.TrimSpace(query.Get())
		if q == "" {
			return nil
		}
		return []string{q}
	}, slices.Equal)
	hl := newMatchHighlight(searchTerms.Get, tokens)

	visibleRows := ui.NewMemoFunc(func() []jsonRow {
		exp := expanded.Get()
		needle := strings.ToLower(strings.TrimSpace(query.Get()))
		var matched, ancestors map[string]bool
		if needle != "" {
			matched = map[string]bool{}
			ancestors = map[string]bool{}
			searchJSONTree(treeRoot, needle, matched, ancestors)
		}

		var rows []jsonRow
		var walk func(n *jsonNode)
		walk = func(n *jsonNode) {
			isBranch := n.Kind == jsonObject || n.Kind == jsonArray
			isOpen := isBranch && (exp[n.Path] || (ancestors != nil && ancestors[n.Path]))
			rows = append(rows, jsonRow{
				Node:    n,
				Open:    isOpen,
				Matched: matched != nil && matched[n.Path],
			})
			if isOpen {
				for _, ch := range n.Children {
					walk(ch)
				}
			}
		}
		walk(treeRoot)
		return rows
	}, nil)

	matchCount := ui.NewMemo(func() int {
		n := 0
		for _, r := range visibleRows.Get() {
			if r.Matched {
				n++
			}
		}
		return n
	})

	togglePath := func(n *jsonNode) {
		selectedPath.Set(n.Path)
		selectedType.Set(jsonNodeTypeName(n.Kind))
		if n.Kind != jsonObject && n.Kind != jsonArray {
			return
		}
		next := maps.Clone(expanded.Peek())
		if next[n.Path] {
			delete(next, n.Path)
		} else {
			next[n.Path] = true
		}
		expanded.Set(next)
	}

	root := ui.Column().BaseStyle(
		s.Width(s.Fill), s.MinWidth(0), s.Radius(Radii.Panel), s.BorderWidth(1), s.Overflow(s.Clip),
	).Style(s.Dynamic(func() s.Attr {
		t := tokens()
		return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.TextColor(t.Foreground), t.Shadows.RestingAttr())
	})).Style(options.Style...)
	if options.Label != "" {
		root.Role(ui.RoleGroup).Label(options.Label)
	}

	return root.Children(func() {
		if !options.HideToolbar {
			ui.Row().BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.MinHeight(46),
				s.Padding(6, 10), s.Gap(6), s.BorderWidth(0, 0, 1, 0),
			).Style(s.Dynamic(func() s.Attr {
				return s.BorderColor(tokens().BorderSubtle)
			})).Children(func() {
				if !options.HideSearch {
					SearchInput(query, InputOptions{
						Label:       "Search JSON",
						Placeholder: "Search keys or values...",
						Style:       []s.Attr{s.Grow(1), s.MinHeight(34), s.Height(34), s.Radius(12)},
					})
				} else {
					ui.Spacer()
				}
				ui.Show(func() bool { return strings.TrimSpace(query.Get()) != "" }, func() {
					ui.Text(func() string {
						n := matchCount.Get()
						if n == 1 {
							return "1 match"
						}
						return strconv.Itoa(n) + " matches"
					}).BaseStyle(s.FontSize(TypeScale.XS), s.FontFeatures("tnum"), s.NoWrap(true), s.Padding(0, 4)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})

				ui.ButtonBase().Label("Expand all").
					BaseStyle(shellIconButtonFace, s.Size(30), s.Radius(10)).
					Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
					OnClick(func() {
						all := map[string]bool{}
						collectAllBranches(treeRoot, all)
						expanded.Set(all)
					}).
					Children(func() { ui.Icon(lucide.ChevronsUpDown()).BaseStyle(s.Size(15)).AccessHidden(true) })

				ui.ButtonBase().Label("Collapse all").
					BaseStyle(shellIconButtonFace, s.Size(30), s.Radius(10)).
					Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
					OnClick(func() {
						expanded.Set(map[string]bool{})
					}).
					Children(func() { ui.Icon(lucide.ChevronsDownUp()).BaseStyle(s.Size(15)).AccessHidden(true) })

				CopyButton("", func() string { return fullPretty }, CopyOptions{
					Button: ButtonOptions{
						Variant: Ghost,
						Size:    Small,
						Override: Override{
							Style: []s.Attr{s.Size(30), s.MinHeight(30), s.Radius(10)},
						},
					},
				}).Label("Copy JSON")
			})
		}

		list := VirtualList(visibleRows, func(r jsonRow) string { return r.Node.Path }, func(initial jsonRow, row ui.ListRow) {
			n := initial.Node
			isBranch := n.Kind == jsonObject || n.Kind == jsonArray
			isOpen := func() bool {
				for _, r := range visibleRows.Get() {
					if r.Node.Path == n.Path {
						return r.Open
					}
				}
				return false
			}

			row.Element().Group().
				OnClick(func() { togglePath(n) }).
				Children(func() {
					if n.Level > 0 {
						ui.Box().BaseStyle(s.Width(float32(n.Level)*16), s.NoShrink(true))
					}
					if isBranch {
						rotatingIcon(lucide.ChevronRight, 13, isOpen, 90, tokens)
					} else {
						ui.Box().BaseStyle(s.Width(13), s.NoShrink(true))
					}

					if n.Index >= 0 {
						ui.Text("["+strconv.Itoa(n.Index)+"]").BaseStyle(
							s.Font(monoFontFamily), s.FontSize(codeBlockFontSize), s.FontFeatures("tnum"), s.NoShrink(true),
						).Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					} else if n.Key != "" {
						ui.Text(n.Key).BaseStyle(
							s.Font(monoFontFamily), s.FontSize(codeBlockFontSize), s.FontWeight(TypeScale.LabelWeight),
							s.SingleLine(true), s.MaxWidth(220),
						).HighlightText(hl).Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					}

					ui.Text(":").BaseStyle(s.Font(monoFontFamily), s.FontSize(codeBlockFontSize), s.MarginLeft(-4), s.NoShrink(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))

					if isBranch {
						ui.Text(n.DisplayValue).BaseStyle(
							s.FontSize(TypeScale.XS), s.FontFeatures("tnum"), s.NoWrap(true),
						).Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					} else {
						ui.Text(n.DisplayValue).BaseStyle(
							s.Font(monoFontFamily), s.FontSize(codeBlockFontSize), s.SingleLine(true), s.MinWidth(0),
						).HighlightText(hl).Style(s.TextColor(func() s.Color { return jsonValueColor(n.Kind, tokens()) }))
					}

					ui.Spacer()

					ui.ButtonBase().KeepFocus().Label("Copy value of "+n.Path).
						BaseStyle(shellIconButtonFace, s.Size(24), s.Radius(7)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(
								shellIconColors(t),
								s.Opacity(0),
								s.GroupHover(s.Opacity(1)),
								s.Focused(s.Opacity(1)),
							)
						})).
						OnClick(func() {
							payload := jsonCopyPayload(n)
							window.WriteClipboard(payload)
							if options.OnCopy != nil {
								options.OnCopy("value", n.Path, payload)
							}
						}).
						Children(func() { ui.Icon(lucide.Copy()).BaseStyle(s.Size(12)).AccessHidden(true) })
				})
		}, ListOptions{
			Label:      "JSON tree",
			RowHeight:  30,
			Borderless: true,
			Style:      []s.Attr{s.Width(s.Fill), s.Height(maxH), s.Radius(0), s.Padding(6)},
		})
		list.OnActivate(func(r jsonRow) { togglePath(r.Node) })

		if !options.HidePathBar {
			ui.Row().BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill),
				s.Padding(6, 8, 6, 14), s.Gap(8), s.BorderWidth(1, 0, 0, 0),
			).Style(s.Dynamic(func() s.Attr {
				return s.BorderColor(tokens().BorderSubtle)
			})).Children(func() {
				ui.Text(selectedPath).BaseStyle(
					s.Font(monoFontFamily), s.FontSize(TypeScale.XS), s.SingleLine(true), s.Grow(1), s.MinWidth(0),
				).Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				BadgeWith(selectedType, BadgeOptions{Size: Small})
				CopyButton("", selectedPath.Peek, CopyOptions{
					Button: ButtonOptions{
						Variant: Ghost,
						Size:    Small,
						Override: Override{
							Style: []s.Attr{s.Size(26), s.MinHeight(26), s.Radius(8)},
						},
					},
				}).Label("Copy path")
			})
		}
	})
}
