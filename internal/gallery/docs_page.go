package gallery

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// docsEntry is one heading of a component page, as the page index lists it.
type docsEntry struct {
	ID, Title string
	Nested    bool
}

// apiSection is the reference of one type: its Go doc and one row per field.
// A section without a name holds the rows that belong to no listed type.
type apiSection struct {
	Name, Doc string
	Rows      []ComponentParam
}

// docsPageState is one component page's retained reading state: copy
// feedback, the derived reference and where its sections were last laid out.
type docsPageState struct {
	MarkdownCopied copyFeedback
	InstallCopied  copyFeedback
	ImportCopied   copyFeedback
	Index          *ui.ScrollState

	derived  bool
	api      []apiSection
	entries  []docsEntry
	imports  string
	pageRoot *ui.Element
	sections map[string]ui.Element
}

// exampleViewState is the Preview or Code choice of one example.
type exampleViewState struct{ Tab *ui.Signal[int] }

func (v *exampleViewState) tab() *ui.Signal[int] {
	if v.Tab == nil {
		v.Tab = ui.NewSignal(0)
	}
	return v.Tab
}

func docsPageOf(s *State, p ComponentPage) *docsPageState {
	doc := StateOf[docsPageState](s, "docs:"+p.ID)
	if !doc.derived {
		doc.derived = true
		doc.Index = ui.NewScrollState()
		doc.api = p.apiSections()
		doc.entries = p.entries(doc.api)
		doc.imports = p.importStatement()
		doc.sections = map[string]ui.Element{}
	}
	return doc
}

// codeTypeName matches a qualified exported name in a usage snippet.
var codeTypeName = regexp.MustCompile(`\b[a-z]+\.[A-Z]\w*`)

// paramNames splits a combined row name such as "Min, Max" into field names.
func paramNames(name string) []string {
	return strings.FieldsFunc(name, func(r rune) bool { return r == ',' || r == '/' || r == ' ' })
}

// apiSections derives the page's reference from the generated type table.
// It lists the struct the page describes most fields of among those its
// snippet names, then the named structs of the same family (MenuOptions,
// MenuItemOptions). A Params row adds its default and description to the
// first listed field it names; rows naming no field lead as their own table.
func (p ComponentPage) apiSections() []apiSection {
	described := map[string]ComponentParam{}
	for _, param := range p.Params {
		for _, name := range paramNames(param.Name) {
			described[name] = param
		}
	}
	var named []string
	primary, best := "", -1
	seen := map[string]bool{}
	for _, name := range codeTypeName.FindAllString(p.Code, -1) {
		typ, ok := apiTypes[name]
		if !ok || seen[name] || len(typ.Fields) == 0 {
			continue
		}
		seen[name] = true
		named = append(named, name)
		score := 0
		for _, field := range typ.Fields {
			if _, ok := described[field.Name]; ok {
				score++
			}
		}
		if score > best {
			primary, best = name, score
		}
	}
	var sections []apiSection
	used := map[string]bool{}
	if primary != "" {
		family := strings.TrimSuffix(primary, "Options")
		names := []string{primary}
		for _, name := range named {
			if name != primary && !strings.HasSuffix(family, ".") && strings.HasPrefix(name, family) {
				names = append(names, name)
			}
		}
		taken := map[string]bool{}
		for _, name := range names {
			typ := apiTypes[name]
			section := apiSection{Name: name, Doc: typ.Doc}
			for _, field := range typ.Fields {
				row := ComponentParam{Name: field.Name, Type: field.Type, Description: field.Doc}
				if param, ok := described[field.Name]; ok && !taken[field.Name] {
					taken[field.Name], used[param.Name] = true, true
					row.Description = param.Description
					if param.Name == field.Name {
						row.Default = param.Default
					}
				}
				section.Rows = append(section.Rows, row)
			}
			sections = append(sections, section)
		}
	}
	var rest []ComponentParam
	for _, param := range p.Params {
		if !used[param.Name] {
			rest = append(rest, param)
		}
	}
	if len(rest) > 0 {
		sections = append([]apiSection{{Rows: rest}}, sections...)
	}
	return sections
}

func (p ComponentPage) entries(api []apiSection) []docsEntry {
	entries := []docsEntry{{ID: "installation", Title: "Installation"}}
	if strings.TrimSpace(p.Code) != "" {
		entries = append(entries, docsEntry{ID: "usage", Title: "Usage"})
	}
	if len(api) > 0 {
		entries = append(entries, docsEntry{ID: "api", Title: "API Reference"})
		for _, section := range api {
			if section.Name != "" {
				entries = append(entries, docsEntry{ID: "api:" + section.Name, Title: section.Name, Nested: true})
			}
		}
	}
	if len(p.Examples) > 1 {
		entries = append(entries, docsEntry{ID: "examples", Title: "Examples"})
		for _, example := range p.Examples[1:] {
			entries = append(entries, docsEntry{ID: "example:" + example.Title, Title: example.Title, Nested: true})
		}
	}
	if len(p.Tokens) > 0 {
		entries = append(entries, docsEntry{ID: "tokens", Title: "Theme tokens"})
	}
	return entries
}

// buildComponentPage is one component's document: its lead example, how to
// install and use it, its reference, the remaining examples and its tokens.
func buildComponentPage(s *State, p ComponentPage) ui.Element {
	doc := docsPageOf(s, p)
	doc.pageRoot = &s.docRoot
	return ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space40))).
		Children(func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space24))).Children(func() {
				docsActions(s, doc, p)
				if len(p.Examples) > 0 {
					exampleFrame(s, doc, p, p.Examples[0], true)
				}
			})
			for _, entry := range doc.entries {
				if entry.Nested {
					continue
				}
				docsSection(doc, entry, func() {
					switch entry.ID {
					case "installation":
						codeBlock(s, codeBlockOptions{
							Key: p.ID + ":install", Code: installCommand,
							Label: "Install command", CopyLabel: "Copy install command", Plain: true,
						})
					case "usage":
						codeBlock(s, codeBlockOptions{
							Key: p.ID + ":import", Code: doc.imports,
							Label: "Usage import", CopyLabel: "Copy import line",
						})
						codeBlock(s, codeBlockOptions{Key: p.ID, Code: p.Code})
					case "api":
						for _, section := range doc.api {
							apiReference(s, doc, section)
						}
					case "examples":
						for _, example := range p.Examples[1:] {
							exampleFrame(s, doc, p, example, false)
						}
					case "tokens":
						tokenCards(s, p.Tokens)
					}
				})
			}
		})
}

// docsActions are the page-level actions under the title.
func docsActions(s *State, doc *docsPageState, p ComponentPage) {
	c := ui.Current()
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(theme.Space8), mygostyle.Align(mygostyle.Center)).Children(func() {
		if len(doc.api) > 0 {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "API Reference", Icon: lucide.BookOpen(),
				Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				OnClick: func() { scrollToSection(s, doc, "api") },
			})
		}
		docsCopyPill(&doc.MarkdownCopied, "Copy Markdown", lucide.FileText(),
			func() string { return markdownDoc(p) })
		if url := sourceURL(p.ID); url != "" {
			mygoui.Link(mygoui.LinkOptions{
				Label: referenceLabel(p.ID), Icon: lucide.ExternalLink(),
				OnClick: func() { c.OpenURL(url) },
			}).Style(mygostyle.AlignSelf(mygostyle.Center))
		}
	})
}

// docsSectionInset is the space kept above a section the reader jumps to.
const docsSectionInset = 16

func (doc *docsPageState) sectionTop(id string) (float32, bool) {
	sec, ok := doc.sections[id]
	if !ok || !sec.Valid() || doc.pageRoot == nil || !doc.pageRoot.Valid() {
		return 0, false
	}
	sr, rr := sec.LayoutBounds(), doc.pageRoot.LayoutBounds()
	if sr.W <= 0 || rr.W <= 0 {
		return 0, false
	}
	return sr.Y - rr.Y, true
}

// scrollToSection brings a section's heading to the top of the content.
func scrollToSection(s *State, doc *docsPageState, id string) {
	top, ok := doc.sectionTop(id)
	if !ok {
		return
	}
	s.Content.ScrollTo(0, max(0, top-theme.Scale(docsSectionInset)))
}

// docsSection is a headed part of the page. It records where the content
// holds it, which the page index reads to follow and move the reader.
func docsSection(doc *docsPageState, entry docsEntry, body func()) {
	section := ui.Column().Key("section:"+entry.ID).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space12)))
	doc.sections[entry.ID] = section
	heading := theme.TypeH4
	if entry.Nested {
		heading = theme.TypeH5
	}
	section.Children(func() {
		mygoui.Typography(entry.Title, mygoui.TypographyOptions{Type: heading})
		body()
	})
}

// apiReference is one type of the reference: its name, Go doc and fields.
func apiReference(s *State, doc *docsPageState, section apiSection) {
	if section.Name == "" {
		apiTable(s, section.Rows)
		return
	}
	docsSection(doc, docsEntry{ID: "api:" + section.Name, Title: section.Name, Nested: true}, func() {
		if section.Doc != "" {
			mygoui.Typography(section.Doc, mygoui.TypographyOptions{Type: theme.TypeBodySM, Muted: true})
		}
		apiTable(s, section.Rows)
	})
}

// exampleFrame is one live example. One whose source the page files spell
// out shows it behind a Code tab. The lead example opens the page untitled;
// the others are indexed sections.
func exampleFrame(s *State, doc *docsPageState, p ComponentPage, example ComponentExample, lead bool) {
	view := StateOf[exampleViewState](s, "example:"+p.ID+":"+example.Title)
	code := exampleSource(p.ID, example.Title)
	body := func() {
		if example.Description != "" && !lead {
			mygoui.Typography(example.Description, mygoui.TypographyOptions{Type: theme.TypeBodySM, Muted: true})
		}
		if code != "" {
			tab := view.tab()
			viewTabs(tab, "Example view: "+example.Title)
			ui.DynamicOn(tab.Get, func(t int) {
				if t == 1 {
					codeBlock(s, codeBlockOptions{Key: p.ID + ":" + example.Title, Code: code, Numbered: true})
					return
				}
				demoPanel("Example panel: "+example.Title, func() {
					if example.Demo != nil {
						example.Demo(s)
					}
				})
			})
			return
		}
		demoPanel("Example panel: "+example.Title, func() {
			if example.Demo != nil {
				example.Demo(s)
			}
		})
	}
	if lead {
		ui.Column().Key(example.Title).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(theme.Scale(theme.Space12))).Children(body)
		return
	}
	docsSection(doc, docsEntry{ID: "example:" + example.Title, Title: example.Title, Nested: true}, body)
}

var viewTabLabels = [...]string{"Preview", "Code"}

// viewTabs switches one example between its live preview and its source.
func viewTabs(selected *ui.Signal[int], label string) {
	c := ui.Current()
	parts := ui.SegmentedBase(selected)
	parts.Group.Key("view").Style(
		mygostyle.AlignSelf(mygostyle.Start),
		mygostyle.MinWidth(0),
		mygostyle.MaxWidth(mygostyle.Percent(100)),
		mygostyle.Wrap(true),
		mygostyle.Padding(func() float32 { return theme.ScaleFor(c, 2) }),
		mygostyle.Gap(func() float32 { return theme.ScaleFor(c, 2) }),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().LG }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).MutedBackground }),
	).Label(label).
		Children(func() {
			for i, text := range viewTabLabels {
				hovered := ui.NewSignal(false)
				segment := parts.Segment().Style(
					mygostyle.NoShrink(true),
					mygostyle.Height(func() float32 { return theme.ScaleFor(c, 30) }),
					mygostyle.PaddingX(func() float32 { return theme.ScaleFor(c, 10) }),
					mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().MD }),
					mygostyle.Dynamic(func() mygostyle.Attr {
						if selected.Get() != i {
							return mygostyle.Of()
						}
						t := theme.ColorsFor(c)
						face := t.Background
						if c.Theme().Dark {
							face = t.Input
						}
						return mygostyle.Of(
							mygostyle.Background(face),
							mygostyle.Shadow(style.BoxShadows(theme.SurfaceShadows(c.Theme().Dark))),
						)
					}),
				).FocusRing(true).Label(text).OnHover(hovered.Set)
				segment.Children(func() {
					style.Text(ui.Text(text), theme.SM()).Style(
						mygostyle.FontWeight(mygostyle.Weight(theme.WeightMedium)),
						mygostyle.TextColor(func() mygostyle.Color {
							t := theme.ColorsFor(c)
							switch {
							case selected.Get() == i:
								return t.Foreground
							case hovered.Get():
								return t.MutedForeground
							default:
								return t.MutedForeground.Alpha(0.72)
							}
						}),
						mygostyle.SingleLine(true),
					)
				})
			}
		})
}

// docsIndexReach is how far below the content's top edge a heading still
// counts as the section being read: just past where a jump leaves it.
const docsIndexReach = docsSectionInset + 8

// activeSection is the last section whose heading has passed the top of the
// content, or the last section once the content is scrolled to its end.
func activeSection(c *ui.Context, s *State, doc *docsPageState) string {
	if len(doc.entries) == 0 {
		return ""
	}
	y, maxY := s.Content.Y(), s.Content.MaxY()
	if maxY > 0 && y >= maxY-1 {
		return doc.entries[len(doc.entries)-1].ID
	}
	line := y + theme.ScaleFor(c, docsIndexReach)
	active := ""
	for _, entry := range doc.entries {
		if top, ok := doc.sectionTop(entry.ID); ok && top <= line {
			active = entry.ID
		}
	}
	return active
}

// docsIndex lists the page's sections beside the content, marks the one
// being read and scrolls to the one the reader picks.
func docsIndex(s *State, p ComponentPage) {
	c := ui.Current()
	doc := docsPageOf(s, p)
	active := func() string { return activeSection(c, s, doc) }
	pad := docsPadding()
	ui.Column().Key("index:"+p.ID).Style(mygostyle.Width(theme.Scale(docsIndexWidth)), mygostyle.NoShrink(true), mygostyle.Height(mygostyle.Fill), mygostyle.Padding(pad, pad, 0, 0), mygostyle.Gap(theme.Scale(theme.Space8))).Children(func() {
		mygoui.Typography("On this page", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Weight: theme.WeightMedium,
		})
		mygoui.ScrollArea(doc.Index, mygoui.ScrollAreaOptions{
			Axis: mygoui.ScrollVertical, Label: "Page index",
		}, func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
				for _, entry := range doc.entries {
					indexRow(entry, func() bool { return active() == entry.ID }, func() {
						scrollToSection(s, doc, entry.ID)
					})
				}
			})
		}).Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinHeight(0))
	})
}

// indexRow is one index link; the section being read takes the foreground.
func indexRow(entry docsEntry, isActive func() bool, onClick func()) {
	c := ui.Current()
	ts := theme.SM()
	start := float32(0)
	if entry.Nested {
		ts = theme.XS()
		start = theme.Scale(theme.Space12)
	}
	hovered := ui.NewSignal(false)
	row := ui.ButtonBase().Key(entry.ID).Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(theme.Scale(28)),
		mygostyle.Padding(0, 0, 0, start),
		mygostyle.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().SM }),
		mygostyle.Justify(mygostyle.Start),
		mygostyle.Align(mygostyle.Center),
		mygostyle.NoShrink(true),
	).FocusRing(true).Role(ui.RoleButton).Checked(isActive).
		Description(func() string {
			if isActive() {
				return locale.M().Selected
			}
			return ""
		}).
		Label("Section: " + entry.Title).
		OnHover(hovered.Set)
	row.Children(func() {
		style.Text(ui.Text(entry.Title), ts).Style(
			mygostyle.TextColor(func() mygostyle.Color {
				t := theme.ColorsFor(c)
				if isActive() || hovered.Get() {
					return t.Foreground
				}
				return t.MutedForeground
			}),
			mygostyle.FontWeight(func() mygostyle.Weight {
				if isActive() {
					return mygostyle.Weight(theme.WeightMedium)
				}
				return mygostyle.Weight(ts.Weight)
			}),
			mygostyle.SingleLine(true),
		)
	})
	row.OnClick(onClick)
}

// markdownDoc renders a component page as a Markdown document for the
// "Copy Markdown" action.
func markdownDoc(p ComponentPage) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n", p.Title, p.Description)
	if url := sourceURL(p.ID); url != "" {
		fmt.Fprintf(&b, "\n[%s](%s)\n", referenceLabel(p.ID), url)
	} else {
		b.WriteString("\nNative addition.\n")
	}
	fmt.Fprintf(&b, "\n## Installation\n\n```sh\n%s\n```\n", installCommand)
	if code := strings.TrimSpace(p.Code); code != "" {
		fmt.Fprintf(&b, "\n## Usage\n\n```go\n%s\n\n%s\n```\n", p.importStatement(), code)
	}
	if api := p.apiSections(); len(api) > 0 {
		b.WriteString("\n## API Reference\n")
		for _, section := range api {
			if section.Name != "" {
				fmt.Fprintf(&b, "\n### %s\n", section.Name)
				if section.Doc != "" {
					fmt.Fprintf(&b, "\n%s\n", section.Doc)
				}
			}
			b.WriteString("\n| Prop | Type | Default | Description |\n| --- | --- | --- | --- |\n")
			for _, row := range section.Rows {
				fmt.Fprintf(&b, "| %s | %s | %s | %s |\n",
					mdCell(row.Name), mdCell(row.Type), mdCell(row.Default), mdCell(row.Description))
			}
		}
	}
	if len(p.Examples) > 1 {
		b.WriteString("\n## Examples\n")
		for _, example := range p.Examples[1:] {
			fmt.Fprintf(&b, "\n### %s\n", example.Title)
			if example.Description != "" {
				fmt.Fprintf(&b, "\n%s\n", example.Description)
			}
			if code := exampleSource(p.ID, example.Title); code != "" {
				fmt.Fprintf(&b, "\n```go\n%s\n```\n", code)
			}
		}
	}
	if len(p.Tokens) > 0 {
		b.WriteString("\n## Theme tokens\n\n")
		for _, token := range p.Tokens {
			role := tokenRoles[token]
			if role == "" {
				role = "Theme token."
			}
			fmt.Fprintf(&b, "- `%s` — %s\n", token, role)
		}
	}
	return b.String()
}
