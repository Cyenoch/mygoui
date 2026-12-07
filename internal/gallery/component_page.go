package gallery

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/color"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComponentParam is one usable parameter of a component's options.
type ComponentParam struct {
	Name, Type, Default, Description string
}

// ComponentExample is one named demo under a page's Examples section, such as
// "Variants" or "With Icons". Its title and description render outside its
// own bordered panel. Examples share the page's State and StateOf buckets, so
// demos whose state must not interact need their own keys. An example's Code
// view shows the source of its Demo, read from the page files.
type ComponentExample struct {
	Title, Description string
	Demo               func(s *State)
}

// ComponentPage is one component's documentation page, shaped like a Coss
// docs page: live demos with their source, a Go usage snippet, the API of
// the option types that snippet names and the theme tokens it consumes.
// Params supply the defaults and descriptions the Go source does not carry.
type ComponentPage struct {
	ID, Title, Group, Description string
	Order                         int
	Examples                      []ComponentExample
	Code                          string
	// Import is the package the usage bar names. Empty derives the import
	// block from the qualifiers in Code. A full "import ..." statement is
	// used as it is.
	Import string
	Params []ComponentParam
	Tokens []string
}

// codeImportQualifier matches a package qualifier in a usage snippet, so the
// bar can name the packages the snippet actually uses.
var codeImportQualifier = regexp.MustCompile(`\b(mygoui|form|list|navigation|overlay|date|color|data|chart|content|theme|layout|effect|lucide|style|ui|fmt|time)\.`)

// qualifierImports maps a snippet qualifier to its module path.
var qualifierImports = map[string]string{
	"mygoui":     mygouiImportPath,
	"form":       mygouiImportPath + "/form",
	"list":       mygouiImportPath + "/list",
	"navigation": mygouiImportPath + "/navigation",
	"overlay":    mygouiImportPath + "/overlay",
	"date":       mygouiImportPath + "/date",
	"color":      mygouiImportPath + "/color",
	"data":       mygouiImportPath + "/data",
	"chart":      mygouiImportPath + "/chart",
	"content":    mygouiImportPath + "/content",
	"theme":      mygouiImportPath + "/theme",
	"layout":     mygouiImportPath + "/layout",
	"effect":     mygouiImportPath + "/effect",
	"lucide":     "github.com/Cyenoch/mygoicons/lucide",
	"style":      "github.com/egoist/mygo/style",
	"ui":         "github.com/egoist/mygo/ui",
	"fmt":        "fmt",
	"time":       "time",
}

// importStatement is the import block shown in the Usage bar and copied by
// the header action. An explicit Import wins; otherwise the block names the
// module root and every package whose qualifier appears in Code. One path
// stays on one line, several become a parenthesized block.
func (p ComponentPage) importStatement() string {
	path := strings.TrimSpace(p.Import)
	if path != "" {
		if strings.HasPrefix(path, "import ") {
			return path
		}
		return `import ` + strconv.Quote(path)
	}
	seen := map[string]bool{mygouiImportPath: true}
	paths := []string{mygouiImportPath}
	for _, match := range codeImportQualifier.FindAllStringSubmatch(p.Code, -1) {
		importPath, ok := qualifierImports[match[1]]
		if !ok || seen[importPath] {
			continue
		}
		seen[importPath] = true
		paths = append(paths, importPath)
	}
	sort.Strings(paths)
	if len(paths) == 1 {
		return `import ` + strconv.Quote(paths[0])
	}
	var b strings.Builder
	b.WriteString("import (\n")
	for _, importPath := range paths {
		b.WriteString("\t")
		b.WriteString(strconv.Quote(importPath))
		b.WriteString("\n")
	}
	b.WriteString(")")
	return b.String()
}

var (
	componentMu   sync.RWMutex
	componentByID = map[string]ComponentPage{}
)

// componentPage returns the component documentation behind a page ID.
func componentPage(id string) (ComponentPage, bool) {
	componentMu.RLock()
	defer componentMu.RUnlock()
	p, ok := componentByID[id]
	return p, ok
}

// mygouiImportPath is the module root the usage bar always names.
const mygouiImportPath = "github.com/Cyenoch/mygoui"

// RegisterComponent registers p as a gallery page. The page ID is the
// component ID, so the sidebar, search and tests address it directly.
func RegisterComponent(p ComponentPage) {
	p.Tokens = append(cossTokens(p), pageLanguageTokens[p.ID]...)
	componentMu.Lock()
	componentByID[p.ID] = p
	componentMu.Unlock()
	RegisterPage(Page{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Group:       p.Group,
		Order:       p.Order,
		Build: func(s *State) ui.Element {
			return buildComponentPage(s, p)
		},
	})
}

type copyFeedback struct {
	copied *ui.Signal[bool]
	cancel func()
}

func (f *copyFeedback) isCopied() bool {
	if f.copied == nil {
		f.copied = ui.NewSignal(false)
	}
	return f.copied.Get()
}

func (f *copyFeedback) trigger(c *ui.Context) {
	if f.copied == nil {
		f.copied = ui.NewSignal(false)
	}
	if f.cancel != nil {
		f.cancel()
	}
	f.copied.Set(true)
	f.cancel = c.After(codeCopyFeedback, func() {
		f.copied.Set(false)
		f.cancel = nil
	})
}

// docsCopyPill copies text and confirms in place: the label slot reserves
// the wider of its label and "Copied", so feedback does not move the row.
func docsCopyPill(fb *copyFeedback, label string, icon *ui.SVG, text func() string) {
	c := ui.Current()
	const copied = "Copied"
	ts := theme.SM()
	ts.Weight = theme.WeightMedium
	spanAttr := mygostyle.Of(
		mygostyle.Font(theme.FontFamily()),
		mygostyle.FontSize(theme.Scale(ts.Size)),
		mygostyle.FontWeight(mygostyle.Weight(ts.Weight)),
	)
	slot := float32(0)
	for _, s := range [...]string{label, copied} {
		slot = max(slot, c.ShapeText(s, spanAttr, 0).Width)
	}
	ui.DynamicOn(fb.isCopied, func(done bool) {
		shown, glyph := label, icon
		if done {
			shown, glyph = copied, lucide.Check()
		}
		mygoui.Button(mygoui.ButtonOptions{
			Label: shown, Icon: glyph, Variant: mygoui.ButtonSecondary,
			Size: theme.ButtonSmall,
			Content: func() {
				style.Text(ui.Text(shown), ts).Style(mygostyle.SingleLine(true), mygostyle.MinWidth(slot))
			},
			OnClick: func() {
				c.WriteClipboard(text())
				fb.trigger(c)
			},
		})
	})
}

// commandBar is one rounded bar of mono text with an icon-only copy control.
func commandBar(fb *copyFeedback, label, copyLabel, text string) ui.Element {
	c := ui.Current()
	ts := theme.Code()
	ts.Size = 13
	e := ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(theme.Scale(44)),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Scale(theme.Space8)),
		mygostyle.Padding(0, theme.Scale(10), 0, theme.Scale(theme.Space16)),
		mygostyle.Radius(theme.Scale(theme.Space12)),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).SurfaceSecondary }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).SurfaceSecondaryForeground }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Label(label)
	e.Children(func() {
		ui.Row().Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center)).Children(func() {
			style.Text(ui.Text(text), ts).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
				mygostyle.NoWrap(true),
			).Selectable()
		})
		copyIconButton(fb, copyLabel, func() string { return text })
	})
	return e
}

// demoMinHeight keeps short demos from collapsing the example surface.
const demoMinHeight = 160

// demoPanel is the bordered, clipped surface around one demo body. Its title
// and description are rendered outside it by exampleFrame.
func demoPanel(label string, body func()) ui.Element {
	c := ui.Current()
	panel := ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XL }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Card }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).SurfaceForeground }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Label(label)
	panel.Children(func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.MinHeight(theme.Scale(demoMinHeight)), mygostyle.Padding(theme.Scale(theme.Space24)), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(body)
	})
	return panel
}

// panel is a Coss documentation surface: 16 DIP padding, 12 DIP radius,
// a hairline border and the page surface.
func panel(body func()) ui.Element {
	c := ui.Current()
	return ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Padding(theme.Scale(theme.Space16)),
		mygostyle.Radius(theme.Scale(theme.Space12)),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Surface }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).SurfaceForeground }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Children(body)
}

// tablePanel is the docs surface around rows that carry their own vertical
// padding.
func tablePanel(body func()) ui.Element {
	side := theme.Scale(theme.Space16)
	return panel(body).Style(mygostyle.Padding(theme.Scale(theme.Space4), side, theme.Scale(theme.Space4), side))
}

// mdCell keeps a Markdown table cell on one row.
func mdCell(text string) string {
	text = strings.ReplaceAll(text, "|", "\\|")
	return strings.ReplaceAll(text, "\n", " ")
}

// codeBlockOptions describes one listing. Key names its retained scroll,
// fold, copy and highlight state. Label and CopyLabel default to "Go code"
// and "Copy code". Numbered adds the line-number gutter. Plain leaves text
// that is not Go, such as a shell command, uncoloured.
type codeBlockOptions struct {
	Key, Code        string
	Label, CopyLabel string
	Numbered, Plain  bool
}

// codeBlock is one highlighted listing on the docs surface: lines that
// scroll sideways rather than wrap, an optional line-number gutter and a
// copy control floating in its top corner. Long listings can fold to six
// lines under a fade.
func codeBlock(s *State, o codeBlockOptions) {
	c := ui.Current()
	code := strings.TrimRight(o.Code, "\n")
	if strings.TrimSpace(code) == "" {
		return
	}
	label, copyLabel := o.Label, o.CopyLabel
	if label == "" {
		label = "Go code"
	}
	if copyLabel == "" {
		copyLabel = "Copy code"
	}
	st := StateOf[codeScrollState](s, "code:"+o.Key)
	if st.Scroll == nil {
		st.Scroll = ui.NewScrollState()
	}
	if st.Collapsed == nil {
		st.Collapsed = ui.NewSignal(false)
	}
	lineCount := strings.Count(code, "\n") + 1
	long := lineCount > codeCollapseLines
	pad := theme.Scale(theme.Space16)
	ui.Column().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Radius(theme.Scale(theme.Space12)),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Surface }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).SurfaceForeground }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Label(label).Children(func() {
		ui.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX), mygostyle.MinWidth(0)).TrackScroll(st.Scroll).Direction(ui.LeftToRight).Children(func() {
			ui.Column().Style(
				mygostyle.NoShrink(true),
				mygostyle.Dynamic(func() mygostyle.Attr {
					bottom := pad
					if long && st.Collapsed.Get() {
						bottom = theme.Scale(theme.Space32)
					}
					return mygostyle.Padding(pad, pad+theme.Scale(theme.ButtonHeight(theme.ButtonSmall)), bottom, pad)
				}),
			).Children(func() {
				ui.Dynamic(func() {
					t := theme.ColorsFor(c)
					if colors := goColorsOf(t); st.lines == nil || st.code != code || st.colors != colors {
						st.code, st.colors, st.lines = code, colors, st.lines[:0]
						// A tab draws one space wide; the copy keeps the source's own.
						for _, line := range strings.Split(strings.ReplaceAll(code, "\t", "    "), "\n") {
							if o.Plain {
								st.lines = append(st.lines, []ui.Span{{Text: line}})
								continue
							}
							st.lines = append(st.lines, goSpans(colors, line))
						}
					}
					visible := st.lines
					if long && st.Collapsed.Get() {
						visible = st.lines[:codeCollapseLines]
					}
					for i, spans := range visible {
						codeRow(i+1, spans, o.Numbered)
					}
				})
			})
		})
		ui.Show(func() bool { return long && st.Collapsed.Get() }, func() {
			fade := ui.Row().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Bottom(0), mygostyle.Height(theme.Scale(56)))
			fade.Draw(func(painter *ui.Painter, r ui.Rect) {
				surface := theme.ColorsFor(c).Surface
				clear := surface
				clear.A = 0
				painter.FillGradient(r, ui.LinearGradient{
					Angle: 180,
					Stops: []ui.GradientStop{{Color: clear, At: 0}, {Color: surface, At: 1}},
				}, 0)
			})
			ui.Row().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Bottom(theme.Scale(theme.Space6)), mygostyle.Justify(mygostyle.Center)).Children(func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Expand code", Icon: lucide.ChevronDown(),
					Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
					OnClick: func() { st.Collapsed.Set(false) },
				})
			})
		})
		ui.Show(func() bool { return long && !st.Collapsed.Get() }, func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Justify(mygostyle.Center), mygostyle.Padding(0, pad, theme.Scale(theme.Space12), pad)).
				Children(func() {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Collapse code", Icon: lucide.ChevronUp(),
						Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
						OnClick: func() { st.Collapsed.Set(true) },
					})
				})
		})
		// The corner control keeps its own surface, so a long line scrolls
		// under it rather than through it.
		inset := theme.Scale(theme.Space8)
		ui.Row().Style(
			mygostyle.Position(mygostyle.Absolute),
			mygostyle.Top(inset),
			mygostyle.Right(inset),
			mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().MD }),
			mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Surface }),
		).Children(func() {
			copyIconButton(&st.Copied, copyLabel, func() string { return o.Code })
		})
	})
}

// copyIconButton is an icon-only clipboard control with a tooltip. The
// accessible label names what it copies, so tests and assistive technology
// can tell several copy buttons apart.
func copyIconButton(fb *copyFeedback, label string, text func() string) {
	c := ui.Current()
	ui.DynamicOn(fb.isCopied, func(done bool) {
		shown, icon, tip := label, lucide.Copy(), "Copy"
		if done {
			shown, icon, tip = "Copied", lucide.Check(), "Copied"
		}
		mygoui.Button(mygoui.ButtonOptions{
			Label: shown, Icon: icon, IconOnly: true, Variant: mygoui.ButtonGhost,
			Size: theme.ButtonSmall, Tooltip: tip,
			OnClick: func() {
				c.WriteClipboard(text())
				fb.trigger(c)
			},
		}).Style(mygostyle.AlignSelf(mygostyle.Center))
	})
}

// codeRow is one source line: a right-aligned number in a fixed gutter when
// numbered, then the highlighted line.
func codeRow(number int, spans []ui.Span, numbered bool) {
	c := ui.Current()
	ui.Row().Style(mygostyle.Align(mygostyle.Start), mygostyle.Gap(theme.Space16), mygostyle.NoShrink(true)).Children(func() {
		if numbered {
			ts := theme.Code()
			ts.Size = 13
			label := strconv.Itoa(number)
			ui.Column().Style(mygostyle.Width(theme.Scale(24)), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.End)).Children(func() {
				style.Text(ui.Text(label), ts).
					Style(
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
						mygostyle.TextAlign(mygostyle.End),
						mygostyle.SingleLine(true),
					).
					Label("line " + label)
			})
		}
		ui.Spans(spans).
			Style(
				mygostyle.Font(theme.Mono),
				mygostyle.FontSize(theme.Scale(13)),
				mygostyle.FixedLineHeight(theme.Scale(20)),
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
			).Selectable()
	})
}

// goKeywords are the Go words a listing paints as keywords.
var goKeywords = map[string]bool{
	"package": true, "import": true, "func": true, "type": true, "struct": true,
	"var": true, "const": true, "return": true, "if": true, "else": true,
	"for": true, "range": true, "switch": true, "case": true, "default": true,
	"break": true, "continue": true, "go": true, "defer": true, "map": true,
	"interface": true, "select": true, "chan": true,
}

// goLiterals are the predeclared values painted as constants.
var goLiterals = map[string]bool{"nil": true, "true": true, "false": true, "iota": true}

// goColors are the theme roles a Go listing is painted with.
type goColors struct {
	text, comment, str, number, keyword, call, qualifier mygostyle.Color
}

func goColorsOf(t theme.Palette) goColors {
	return goColors{
		text: t.Foreground, comment: t.Muted, str: t.Success, number: t.Warning,
		keyword: t.Destructive, call: t.Info, qualifier: t.MutedForeground,
	}
}

// goSpans splits one line into highlight spans: comments italic, strings,
// numbers and predeclared values, keywords, called functions and the
// package qualifiers before a selector. A blank line keeps its height.
func goSpans(colors goColors, line string) []ui.Span {
	if line == "" {
		return []ui.Span{{Text: " "}}
	}
	// A source line usually splits into a handful of tokens.
	spans := make([]ui.Span, 0, 8)
	add := func(text string, color mygostyle.Color, italic bool) {
		if text != "" {
			spans = append(spans, ui.Span{Text: text, Style: mygostyle.Of(mygostyle.TextColor(color), mygostyle.Italic(italic))})
		}
	}
	identStart := func(b byte) bool {
		return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	identPart := func(b byte) bool {
		return identStart(b) || b >= '0' && b <= '9'
	}
	for i := 0; i < len(line); {
		if strings.HasPrefix(line[i:], "//") {
			add(line[i:], colors.comment, true)
			break
		}
		if strings.HasPrefix(line[i:], "/*") {
			j := len(line)
			if end := strings.Index(line[i+2:], "*/"); end >= 0 {
				j = i + 2 + end + 2
			}
			add(line[i:j], colors.comment, true)
			i = j
			continue
		}
		ch := line[i]
		switch {
		case ch == '"' || ch == '`' || ch == '\'':
			j := i + 1
			for j < len(line) {
				if ch != '`' && line[j] == '\\' {
					j += 2
					continue
				}
				if line[j] == ch {
					j++
					break
				}
				j++
			}
			j = min(j, len(line))
			add(line[i:j], colors.str, false)
			i = j
		case ch >= '0' && ch <= '9':
			j := i + 1
			for j < len(line) && (identPart(line[j]) || line[j] == '.') {
				j++
			}
			add(line[i:j], colors.number, false)
			i = j
		case identStart(ch):
			j := i + 1
			for j < len(line) && identPart(line[j]) {
				j++
			}
			word, next := line[i:j], byte(0)
			if j < len(line) {
				next = line[j]
			}
			member := i > 0 && line[i-1] == '.'
			switch {
			case member && next == '(', !member && next == '(' && !goKeywords[word]:
				add(word, colors.call, false)
			case member:
				add(word, colors.text, false)
			case goKeywords[word]:
				add(word, colors.keyword, false)
			case goLiterals[word]:
				add(word, colors.number, false)
			case next == '.':
				add(word, colors.qualifier, false)
			default:
				add(word, colors.text, false)
			}
			i = j
		default:
			j := i + 1
			for j < len(line) && !identPart(line[j]) && line[j] != '"' && line[j] != '`' &&
				line[j] != '\'' && !strings.HasPrefix(line[j:], "//") && !strings.HasPrefix(line[j:], "/*") {
				j++
			}
			add(line[i:j], colors.text, false)
			i = j
		}
	}
	return spans
}

// codeScrollState is one listing's retained state: its horizontal scroll so
// long lines do not truncate, its fold, its copy feedback, and its highlighted
// lines until the code or the theme's colours change.
type codeScrollState struct {
	Scroll    *ui.ScrollState
	Copied    copyFeedback
	Collapsed *ui.Signal[bool]

	code   string
	colors goColors
	lines  [][]ui.Span
}

// codeCopyFeedback is how long the copy button shows "Copied".
const codeCopyFeedback = 1500 * time.Millisecond

// codeCollapseLines is where a long snippet folds: six source lines stay
// visible until the reader expands it.
const codeCollapseLines = 6

// apiTable lists a component's parameters. Above 760 DIP of page width it
// keeps the Name/Type/Default/Description table; below it stacks one block
// per parameter so long values stay readable.
func apiTable(s *State, params []ComponentParam) {
	if len(params) == 0 {
		return
	}
	c := ui.Current()
	available := func() float32 {
		return pageWidthFor(c, s) - 2*theme.ScaleFor(c, theme.Space16)
	}
	ui.DynamicOn(func() bool { return pageWidthFor(c, s) < theme.ScaleFor(c, 600) }, func(narrow bool) {
		if narrow {
			apiStacked(params)
			return
		}
		tablePanel(func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
				apiRow(ComponentParam{Name: "Prop", Type: "Type", Default: "Default", Description: "Description"}, true, available)
				for _, param := range params {
					mygoui.Separator(mygoui.SeparatorOptions{Color: mygoui.SeparatorSecondary})
					apiRow(param, false, available)
				}
			})
		})
	})
}

// apiStacked is the narrow-width API: the name beside its wrapping code pills,
// then the description below, so long values stay readable without columns.
func apiStacked(params []ComponentParam) {
	c := ui.Current()
	tablePanel(func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
			for i, param := range params {
				if i > 0 {
					mygoui.Separator(mygoui.SeparatorOptions{Color: mygoui.SeparatorSecondary})
				}
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space6), mygostyle.Padding(theme.Space8, 0, theme.Space8, 0)).Children(func() {
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Align(mygostyle.Start), mygostyle.Gap(theme.Space6)).Children(func() {
						apiParamName(param.Name)
						if param.Type != "" {
							codePill(param.Type, func() mygostyle.Color { return theme.ColorsFor(c).Foreground })
						}
						if param.Default != "" {
							codePill(param.Default, func() mygostyle.Color { return defaultInk(c, param.Default) })
						}
					})
					apiDescription(param.Description)
				})
			}
		})
	})
}

// apiParamName paints a parameter's name as compact mono medium ink.
func apiParamName(name string) {
	c := ui.Current()
	ts := theme.Code()
	ts.Size = 13
	ts.Weight = theme.WeightMedium
	style.Text(ui.Text(name), ts).Style(mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }))
}

// apiDescription paints a parameter's supporting copy.
func apiDescription(description string) {
	mygoui.Typography(description, mygoui.TypographyOptions{
		Type: theme.TypeBodySM, Muted: true,
	})
}

func apiRow(p ComponentParam, header bool, available func() float32) {
	c := ui.Current()
	// Wide columns: Prop 20%, Type 30%, Default 18%, Description the rest.
	gaps := float32(3 * theme.Space12)
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Start), mygostyle.Gap(theme.Space12), mygostyle.Padding(theme.Space8, 0, theme.Space8, 0)).Children(func() {
		ui.Column().Style(mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(available() * 0.20) }), mygostyle.NoShrink(true), mygostyle.MinWidth(0)).Children(func() {
			if header {
				apiHeaderText(p.Name)
				return
			}
			apiParamName(p.Name)
		})
		ui.Column().Style(mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(available() * 0.30) }), mygostyle.NoShrink(true), mygostyle.MinWidth(0)).Children(func() {
			if header {
				apiHeaderText(p.Type)
				return
			}
			codePill(p.Type, func() mygostyle.Color { return theme.ColorsFor(c).Foreground })
		})
		ui.Column().Style(mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(available() * 0.18) }), mygostyle.NoShrink(true), mygostyle.MinWidth(0)).Children(func() {
			if header {
				apiHeaderText(p.Default)
				return
			}
			codePill(p.Default, func() mygostyle.Color { return defaultInk(c, p.Default) })
		})
		ui.Column().Style(
			mygostyle.Width(func() mygostyle.Length {
				avail := available()
				return mygostyle.Px(max(0, avail-avail*0.20-avail*0.30-avail*0.18-gaps))
			}),
			mygostyle.NoShrink(true),
			mygostyle.MinWidth(0),
		).
			Children(func() {
				if header {
					apiHeaderText(p.Description)
					return
				}
				apiDescription(p.Description)
			})
	})
}

func apiHeaderText(text string) {
	mygoui.Typography(text, mygoui.TypographyOptions{
		Type: theme.TypeBodyXS, Weight: theme.WeightMedium, Muted: true,
	})
}

// codePill is an inline-code chip: 12/16 mono on the Default background. It
// hugs its value, wraps onto more lines rather than ellipsizing when the
// column is narrow, stays selectable and carries the full value in a tooltip.
func codePill(text string, ink func() mygostyle.Color) ui.Element {
	if text == "" {
		return ui.Row()
	}
	c := ui.Current()
	ts := theme.XS()
	ts.Mono = true
	e := ui.Row().Style(
		mygostyle.MinWidth(0),
		mygostyle.MaxWidth(mygostyle.Percent(100)),
		mygostyle.AlignSelf(mygostyle.Start),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Padding(theme.Space2, theme.Space6, theme.Space2, theme.Space6),
		mygostyle.Radius(theme.Scale(6)),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Default }),
	)
	e.Children(func() {
		style.Text(ui.Text(text), ts).Style(
			mygostyle.MaxWidth(mygostyle.Percent(100)),
			mygostyle.TextColor(ink),
		).Selectable()
	})
	e.Tooltip(text)
	return e
}

// defaultInk paints literal defaults in the warning color and everything
// else in the foreground.
func defaultInk(c *ui.Context, value string) mygostyle.Color {
	t := theme.ColorsFor(c)
	switch value {
	case "true", "false", "nil", "":
		return t.Warning
	}
	if value[0] >= '0' && value[0] <= '9' || value[0] == '"' {
		return t.Warning
	}
	return t.Foreground
}

// tokenRoles explains what each theme token is for, so a token card is
// self-explanatory rather than a bare name.
var tokenRoles = map[string]string{
	"Primary":                    "Primary action fill; neutral by default.",
	"PrimaryForeground":          "Text and icons on a Primary fill.",
	"Secondary":                  "Low-emphasis control fill.",
	"SecondaryForeground":        "Text and icons on a Secondary fill.",
	"Card":                       "Card and panel background.",
	"CardForeground":             "Text and icons on a Card.",
	"Popover":                    "Floating menu and popover background.",
	"PopoverForeground":          "Text and icons inside a Popover.",
	"MutedBackground":            "Quiet background; CSS --muted.",
	"MutedForeground":            "Secondary text; CSS --muted-foreground.",
	"Destructive":                "Destructive action fill.",
	"DestructiveForeground":      "Destructive status text.",
	"Input":                      "Input outline at rest.",
	"Ring":                       "Keyboard focus ring.",
	"Chart1":                     "First chart series.",
	"Chart2":                     "Second chart series.",
	"Chart3":                     "Third chart series.",
	"Chart4":                     "Fourth chart series.",
	"Chart5":                     "Fifth chart series.",
	"Sidebar":                    "Sidebar background.",
	"SidebarForeground":          "Sidebar supporting text.",
	"SidebarPrimary":             "Sidebar primary action fill.",
	"SidebarPrimaryForeground":   "Text on a SidebarPrimary fill.",
	"SidebarAccent":              "Selected or hovered navigation row.",
	"SidebarAccentForeground":    "Text on a SidebarAccent fill.",
	"SidebarBorder":              "Sidebar boundary and separators.",
	"SidebarRing":                "Sidebar keyboard focus ring.",
	"Code":                       "Code block background.",
	"CodeForeground":             "Code block text.",
	"CodeHighlight":              "Highlighted source line.",
	"Accent":                     "Subtle hover and interaction fill.",
	"AccentForeground":           "Text and icons on an Accent fill.",
	"AccentHover":                "Accent fill under the pointer.",
	"AccentSoft":                 "Selected or softly highlighted surface.",
	"AccentSoftForeground":       "Text on an AccentSoft surface.",
	"AccentSoftHover":            "AccentSoft fill under the pointer.",
	"Backdrop":                   "Dims the page behind a modal.",
	"Background":                 "Window background behind every surface.",
	"BackgroundInverse":          "Canvas turned over for contrast, as tooltips use.",
	"BackgroundSecondary":        "Quiet alternative canvas, one step from Background.",
	"BackgroundTertiary":         "Third canvas level for grouped background regions.",
	"Border":                     "Outlines that separate surfaces and controls.",
	"BorderSecondary":            "Stronger surface outline for emphasis.",
	"BorderTertiary":             "Strongest surface outline.",
	"Danger":                     "Destructive actions and invalid state.",
	"DangerForeground":           "Text and icons on a Danger fill.",
	"DangerHover":                "Danger fill under the pointer.",
	"DangerSoft":                 "Destructive action at low emphasis.",
	"DangerSoftForeground":       "Text on a DangerSoft surface.",
	"DangerSoftHover":            "DangerSoft fill under the pointer.",
	"Default":                    "Neutral control surface, chips and keycaps.",
	"DefaultForeground":          "Text and icons on the neutral Default surface.",
	"DefaultHover":               "Neutral surface under the pointer.",
	"DefaultSoft":                "Quiet neutral fill for secondary controls.",
	"DefaultSoftForeground":      "Text on a DefaultSoft surface.",
	"DefaultSoftHover":           "DefaultSoft fill under the pointer.",
	"FieldBackground":            "Input and text-field fill.",
	"FieldBorder":                "Native derived input outline.",
	"FieldBorderHover":           "Input outline under the pointer.",
	"FieldBorderFocus":           "Input outline while focused.",
	"FieldFocus":                 "Input fill while focused.",
	"FieldForeground":            "Text typed into a field.",
	"FieldHover":                 "Input fill under the pointer.",
	"FieldPlaceholder":           "Placeholder text inside an empty field.",
	"Focus":                      "Ring around the focused control.",
	"Foreground":                 "Primary body and heading text.",
	"Info":                       "Informational status color.",
	"InfoForeground":             "Informational status text.",
	"InfoHover":                  "Info fill under the pointer.",
	"InfoSoft":                   "Informational status at low emphasis.",
	"InfoSoftForeground":         "Text on an InfoSoft surface.",
	"InfoSoftHover":              "InfoSoft fill under the pointer.",
	"Link":                       "Inline link text.",
	"Muted":                      "Secondary and supporting text.",
	"Overlay":                    "Popover, menu and tooltip surface.",
	"OverlayForeground":          "Text on the Overlay surface.",
	"Scrollbar":                  "Scrollbar thumb.",
	"Segment":                    "Selected segment in a control.",
	"SegmentForeground":          "Text on a Segment.",
	"Selection":                  "Selected row and selected-text fill.",
	"Separator":                  "Divider rule between sections.",
	"SeparatorSecondary":         "Stronger divider rule.",
	"SeparatorTertiary":          "Strongest divider rule.",
	"Success":                    "Positive status and valid state.",
	"SuccessForeground":          "Positive status text.",
	"SuccessHover":               "Success fill under the pointer.",
	"SuccessSoft":                "Positive status fill at low emphasis.",
	"SuccessSoftForeground":      "Text on a SuccessSoft surface.",
	"SuccessSoftHover":           "SuccessSoft fill under the pointer.",
	"Surface":                    "Base card and panel fill.",
	"SurfaceForeground":          "Text on a Surface.",
	"SurfaceHover":               "Surface fill under the pointer.",
	"SurfaceSecondary":           "Secondary panel, section and input surface.",
	"SurfaceSecondaryForeground": "Text on a SurfaceSecondary surface.",
	"SurfaceShadows":             "Elevation shadow layers for cards and overlays.",
	"SurfaceTertiary":            "Tertiary, quietest surface.",
	"SurfaceTertiaryForeground":  "Text on a SurfaceTertiary surface.",
	"Warning":                    "Caution status and attention state.",
	"WarningForeground":          "Caution status text.",
	"WarningHover":               "Warning fill under the pointer.",
	"WarningSoft":                "Caution status fill at low emphasis.",
	"WarningSoftForeground":      "Text on a WarningSoft surface.",
	"WarningSoftHover":           "WarningSoft fill under the pointer.",
}

// paletteColor resolves a token name to the matching theme.Palette field, so
// the gallery shows the colors the library actually ships. It reports false
// for tokens that are not palette colors, such as shadows. The name switch is
// one hash lookup per card build; reflection here allocated and scanned every
// field for each of tens of cards on every frame.
func paletteColor(p *theme.Palette, token string) (mygostyle.Color, bool) {
	switch token {
	case "Primary":
		return p.Primary, true
	case "PrimaryForeground":
		return p.PrimaryForeground, true
	case "Secondary":
		return p.Secondary, true
	case "SecondaryForeground":
		return p.SecondaryForeground, true
	case "Card":
		return p.Card, true
	case "CardForeground":
		return p.CardForeground, true
	case "Popover":
		return p.Popover, true
	case "PopoverForeground":
		return p.PopoverForeground, true
	case "MutedBackground":
		return p.MutedBackground, true
	case "MutedForeground":
		return p.MutedForeground, true
	case "Destructive":
		return p.Destructive, true
	case "DestructiveForeground":
		return p.DestructiveForeground, true
	case "Input":
		return p.Input, true
	case "Ring":
		return p.Ring, true
	case "Chart1":
		return p.Chart1, true
	case "Chart2":
		return p.Chart2, true
	case "Chart3":
		return p.Chart3, true
	case "Chart4":
		return p.Chart4, true
	case "Chart5":
		return p.Chart5, true
	case "Sidebar":
		return p.Sidebar, true
	case "SidebarForeground":
		return p.SidebarForeground, true
	case "SidebarPrimary":
		return p.SidebarPrimary, true
	case "SidebarPrimaryForeground":
		return p.SidebarPrimaryForeground, true
	case "SidebarAccent":
		return p.SidebarAccent, true
	case "SidebarAccentForeground":
		return p.SidebarAccentForeground, true
	case "SidebarBorder":
		return p.SidebarBorder, true
	case "SidebarRing":
		return p.SidebarRing, true
	case "Code":
		return p.Code, true
	case "CodeForeground":
		return p.CodeForeground, true
	case "CodeHighlight":
		return p.CodeHighlight, true
	case "Accent":
		return p.Accent, true
	case "AccentForeground":
		return p.AccentForeground, true
	case "AccentHover":
		return p.AccentHover, true
	case "AccentSoft":
		return p.AccentSoft, true
	case "AccentSoftForeground":
		return p.AccentSoftForeground, true
	case "AccentSoftHover":
		return p.AccentSoftHover, true
	case "Backdrop":
		return p.Backdrop, true
	case "Background":
		return p.Background, true
	case "BackgroundInverse":
		return p.BackgroundInverse, true
	case "BackgroundSecondary":
		return p.BackgroundSecondary, true
	case "BackgroundTertiary":
		return p.BackgroundTertiary, true
	case "Border":
		return p.Border, true
	case "BorderSecondary":
		return p.BorderSecondary, true
	case "BorderTertiary":
		return p.BorderTertiary, true
	case "Danger":
		return p.Danger, true
	case "DangerForeground":
		return p.DangerForeground, true
	case "DangerHover":
		return p.DangerHover, true
	case "DangerSoft":
		return p.DangerSoft, true
	case "DangerSoftForeground":
		return p.DangerSoftForeground, true
	case "DangerSoftHover":
		return p.DangerSoftHover, true
	case "Default":
		return p.Default, true
	case "DefaultForeground":
		return p.DefaultForeground, true
	case "DefaultHover":
		return p.DefaultHover, true
	case "DefaultSoft":
		return p.DefaultSoft, true
	case "DefaultSoftForeground":
		return p.DefaultSoftForeground, true
	case "DefaultSoftHover":
		return p.DefaultSoftHover, true
	case "FieldBackground":
		return p.FieldBackground, true
	case "FieldBorder":
		return p.FieldBorder, true
	case "FieldBorderFocus":
		return p.FieldBorderFocus, true
	case "FieldBorderHover":
		return p.FieldBorderHover, true
	case "FieldFocus":
		return p.FieldFocus, true
	case "FieldForeground":
		return p.FieldForeground, true
	case "FieldHover":
		return p.FieldHover, true
	case "FieldPlaceholder":
		return p.FieldPlaceholder, true
	case "Focus":
		return p.Focus, true
	case "Foreground":
		return p.Foreground, true
	case "Info":
		return p.Info, true
	case "InfoForeground":
		return p.InfoForeground, true
	case "InfoHover":
		return p.InfoHover, true
	case "InfoSoft":
		return p.InfoSoft, true
	case "InfoSoftForeground":
		return p.InfoSoftForeground, true
	case "InfoSoftHover":
		return p.InfoSoftHover, true
	case "Link":
		return p.Link, true
	case "Muted":
		return p.Muted, true
	case "Overlay":
		return p.Overlay, true
	case "OverlayForeground":
		return p.OverlayForeground, true
	case "Scrollbar":
		return p.Scrollbar, true
	case "Segment":
		return p.Segment, true
	case "SegmentForeground":
		return p.SegmentForeground, true
	case "Selection":
		return p.Selection, true
	case "Separator":
		return p.Separator, true
	case "SeparatorSecondary":
		return p.SeparatorSecondary, true
	case "SeparatorTertiary":
		return p.SeparatorTertiary, true
	case "Success":
		return p.Success, true
	case "SuccessForeground":
		return p.SuccessForeground, true
	case "SuccessHover":
		return p.SuccessHover, true
	case "SuccessSoft":
		return p.SuccessSoft, true
	case "SuccessSoftForeground":
		return p.SuccessSoftForeground, true
	case "SuccessSoftHover":
		return p.SuccessSoftHover, true
	case "Surface":
		return p.Surface, true
	case "SurfaceForeground":
		return p.SurfaceForeground, true
	case "SurfaceHover":
		return p.SurfaceHover, true
	case "SurfaceSecondary":
		return p.SurfaceSecondary, true
	case "SurfaceSecondaryForeground":
		return p.SurfaceSecondaryForeground, true
	case "SurfaceTertiary":
		return p.SurfaceTertiary, true
	case "SurfaceTertiaryForeground":
		return p.SurfaceTertiaryForeground, true
	case "Warning":
		return p.Warning, true
	case "WarningForeground":
		return p.WarningForeground, true
	case "WarningHover":
		return p.WarningHover, true
	case "WarningSoft":
		return p.WarningSoft, true
	case "WarningSoftForeground":
		return p.WarningSoftForeground, true
	case "WarningSoftHover":
		return p.WarningSoftHover, true
	}
	return mygostyle.Color{}, false
}

// tokenCards shows a component's theme tokens as cards: the live swatch, its
// name and hex, the light and dark variants and what the token is for. The
// three palettes are resolved once for every card in the section.
func tokenCards(s *State, tokens []string) {
	if len(tokens) == 0 {
		return
	}
	c := ui.Current()
	gap := float32(theme.Space12)
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(gap)).Children(func() {
		for _, token := range tokens {
			ui.Dynamic(func() {
				width := pageWidthFor(c, s)
				two := width >= theme.ScaleFor(c, 600)
				cardWidth := width
				if two {
					cardWidth = (width - gap) / 2
				}
				current, light, dark := theme.ColorsFor(c), theme.ColorsForMode(false), theme.ColorsForMode(true)
				tokenCard(&current, &light, &dark, token, cardWidth, two)
			})
		}
	})
}

// tokenCard is one token: a current-mode swatch with its mono name and hex,
// L/D variants and the token's role. Unknown tokens say so instead of
// inventing a color.
func tokenCard(t, lightPalette, darkPalette *theme.Palette, token string, width float32, grid bool) {
	light, lightOK := paletteColor(lightPalette, token)
	dark, darkOK := paletteColor(darkPalette, token)
	current, currentOK := paletteColor(t, token)
	known := lightOK && darkOK && currentOK

	role := tokenRoles[token]
	if role == "" {
		if known {
			role = "Theme palette color."
		} else {
			role = "Custom token supplied by the app."
		}
	}
	tip := token + ": " + role
	if known {
		tip += " (L " + color.FormatHex(light) + ", D " + color.FormatHex(dark) + ")"
	}

	sizeAttr := mygostyle.Width(mygostyle.Fill)
	if grid {
		sizeAttr = mygostyle.Of(mygostyle.Width(width), mygostyle.NoShrink(true))
	}
	card := ui.Column().Style(
		mygostyle.Gap(theme.Space8),
		mygostyle.MinWidth(0),
		mygostyle.Padding(theme.Scale(theme.Space12)),
		mygostyle.Radius(theme.Scale(theme.Space12)),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Background(t.SurfaceSecondary),
		mygostyle.TextColor(t.SurfaceSecondaryForeground),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(t.Border),
		sizeAttr,
	).Label("token card " + token).Tooltip(tip)
	card.Children(func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Space8)).Children(func() {
			if known {
				color.ColorSwatch(color.ColorSwatchOptions{
					Color: current, Size: color.SwatchLG, Shape: color.SwatchSquare,
					Label: token + " current swatch",
				})
			}
			ui.Column().Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinWidth(0), mygostyle.Gap(theme.Space2)).Children(func() {
				ts := theme.XS()
				ts.Mono = true
				ts.Weight = theme.WeightMedium
				style.Text(ui.Text(token), ts).Style(mygostyle.TextColor(t.Foreground))
				if known {
					ts := theme.XS()
					ts.Mono = true
					style.Text(ui.Text(color.FormatHex(current)), ts).
						Style(mygostyle.TextColor(t.Muted)).Selectable()
				} else if value, ok := languageValue(token); ok {
					ts := theme.XS()
					ts.Mono = true
					style.Text(ui.Text(value), ts).Style(mygostyle.TextColor(t.Muted)).Selectable()
				} else {
					mygoui.Typography("custom token", mygoui.TypographyOptions{
						Type: theme.TypeBodyXS, Muted: true,
					})
				}
			})
		})
		if known {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(theme.Space12), mygostyle.Align(mygostyle.Center)).Children(func() {
				tokenMode(t, "L", light)
				tokenMode(t, "D", dark)
			})
		}
		mygoui.Typography(role, mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// tokenMode is one light or dark swatch with its letter and hex value.
func tokenMode(t *theme.Palette, label string, value mygostyle.Color) {
	ui.Row().Style(mygostyle.Gap(theme.Space4), mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true)).Children(func() {
		ts := theme.XS()
		ts.Mono = true
		ts.Weight = theme.WeightMedium
		style.Text(ui.Text(label), ts).Style(mygostyle.TextColor(t.Muted))
		color.ColorSwatch(color.ColorSwatchOptions{
			Color: value, Size: color.SwatchXS, Shape: color.SwatchSquare,
			Label: label + " mode swatch",
		})
		ts = theme.XS()
		ts.Mono = true
		style.Text(ui.Text(color.FormatHex(value)), ts).
			Style(mygostyle.TextColor(t.Muted)).Selectable()
	})
}
