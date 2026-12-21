package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sectionHeadingWithSubtitle(title, subtitle string, tokens func() kit.Tokens) {
	ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(6), s.MinWidth(0)).Children(func() {
		ui.Text(title).
			BaseStyle(s.FontSize(22), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(-0.5), s.LineHeight(1.25)).
			Style(s.TextColor(func() s.Color { return tokens().Foreground })).
			Role(ui.RoleHeading).Level(2)
		if subtitle != "" {
			ui.Text(subtitle).
				BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.5)).
				Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
		}
	})
}

func renderUsageSection(page *docPage, tokens func() kit.Tokens) {
	sectionHeadingWithSubtitle("Usage", "", tokens)
	filename := page.Filename
	if filename == "" {
		filename = "example.go"
	}
	kit.CodeBlock(page.Code, kit.CodeBlockOptions{
		Filename:          filename,
		Language:          "go",
		Label:             page.Title + " usage snippet",
		LineNumbers:       true,
		LineNumbersToggle: true,
		NotifyToast:       true,
	})
}

func renderExamplesSection(examples []exampleSpec, reset int, tokens func() kit.Tokens) {
	ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(20), s.MinWidth(0)).Children(func() {
		sectionHeadingWithSubtitle("Examples", "", tokens)
		for _, item := range examples {
			ex := item
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10), s.MinWidth(0)).Children(func() {
				if ex.Title != "" {
					ui.Text(ex.Title).
						BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				}
				if ex.Preview != nil {
					ui.Column().
						BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Radius(16), s.BorderWidth(1), s.Padding(20), s.Gap(12)).Style(s.When(compact, s.Padding(12))).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
						})).
						Children(func() {
							ex.Preview(reset)
						})
				}
				fn := ex.Filename
				if fn == "" {
					fn = "example.go"
				}
				kit.CodeBlock(ex.Code, kit.CodeBlockOptions{
					Filename:    fn,
					Language:    "go",
					Label:       ex.Title + " example code",
					LineNumbers: true,
					NotifyToast: true,
				})
			})
		}
	})
}

func renderMonoPill(text string, muted bool, tokens func() kit.Tokens) {
	ui.Box().
		BaseStyle(s.Padding(2, 7), s.Radius(6), s.BorderWidth(1), s.Width(s.Fit), s.MaxWidth(s.Fill)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			ink := t.TextSecondary
			if muted {
				ink = t.TextMuted
			}
			return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle), s.TextColor(ink))
		})).
		Children(func() {
			ui.Text(text).BaseStyle(s.Font("monospace"), s.FontSize(12), s.LineHeight(1.35))
		})
}

func renderAPITableSection(page *docPage, tokens func() kit.Tokens) {
	sectionHeadingWithSubtitle("API reference", "", tokens)
	if page.Kind != "Headless" {
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(4), s.MinWidth(0)).Children(func() {
			ui.Text(page.Title).
				BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			ui.Text(page.Summary).
				BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45)).
				Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
		})
	}
	table := ui.Column().
		BaseStyle(s.Width(s.Fill), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
		}))
	size := table.Size()
	narrow := func() bool { return size.Get().Width < 640 }
	table.Children(func() {
		ui.Row().
			BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Padding(11, 16), s.Gap(12), s.BorderWidth(0, 0, 1, 0)).Hidden(narrow).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
			})).
			Children(func() {
				ui.Text("Prop").BaseStyle(s.Width(148), s.NoShrink(true), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Text("Type").BaseStyle(s.Width(186), s.NoShrink(true), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Text("Default").BaseStyle(s.Width(112), s.NoShrink(true), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Text("Description").BaseStyle(s.Grow(1), s.MinWidth(0), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			})

		for i, r := range page.API {
			borderW := float32(1)
			if i == len(page.API)-1 {
				borderW = 0
			}
			defVal := r.Default
			if defVal == "" && page.Kind != "Headless" {
				defVal = inferGoDefault(r.Type)
			}
			ui.Row().
				BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Width(s.Fill), s.Padding(14, 16), s.Gap(12), s.BorderWidth(0, 0, borderW, 0)).Style(s.When(narrow, s.Direction(s.Vertical), s.Gap(6), s.Padding(12))).
				Style(s.Dynamic(func() s.Attr {
					return s.BorderColor(tokens().BorderSubtle)
				})).
				Children(func() {
					ui.Text(r.Name).BaseStyle(s.Width(148), s.NoShrink(true), s.Font("monospace"), s.FontSize(12.5), s.FontWeight(kit.TypeScale.LabelWeight), s.LineHeight(1.4)).Style(s.When(narrow, s.Width(s.Fill))).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Column().BaseStyle(s.Width(186), s.NoShrink(true), s.Align(s.Start), s.MinWidth(0)).Style(s.When(narrow, s.Width(s.Fill))).Children(func() {
						renderMonoPill(r.Type, false, tokens)
					})
					ui.Column().BaseStyle(s.Width(112), s.NoShrink(true), s.Align(s.Start), s.MinWidth(0)).Style(s.When(narrow, s.Width(s.Fill))).Hidden(func() bool { return narrow() && (defVal == "" || defVal == "—") }).Children(func() {
						if defVal == "" || defVal == "—" {
							ui.Text("—").BaseStyle(s.FontSize(12.5)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						} else {
							ui.Show(narrow, func() {
								label := "Default: " + defVal
								if defVal == "required" || defVal == "optional" {
									label = defVal
								}
								ui.Text(label).BaseStyle(s.FontSize(12)).Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							}, func() { renderMonoPill(defVal, true, tokens) })
						}
					})
					ui.Text(r.Description).BaseStyle(s.Grow(1), s.MinWidth(0), s.FontSize(kit.TypeScale.SM), s.LineHeight(1.48)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				})
		}
	})
}

func renderKeyboardSection(rows []keyRow, tokens func() kit.Tokens) {
	sectionHeadingWithSubtitle("Keyboard interactions", "", tokens)
	ui.Column().
		BaseStyle(s.Width(s.Fill), s.Radius(16), s.BorderWidth(1), s.Padding(16, 20), s.Gap(12)).Style(s.When(compact, s.Padding(12))).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
		})).
		Children(func() {
			for i, kr := range rows {
				if i > 0 {
					kit.Separator()
				}
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(16), s.Wrap(true)).Style(s.When(compact, s.Direction(s.Vertical), s.Align(s.Start), s.Gap(6))).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(220), s.Gap(6), s.Wrap(true), s.NoShrink(true)).Children(func() {
						for _, part := range strings.Fields(kr.Keys) {
							if part == "/" || strings.EqualFold(part, "or") {
								ui.Text("or").BaseStyle(s.FontSize(kit.TypeScale.XS)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								continue
							}
							if part == "+" {
								ui.Text("+").BaseStyle(s.FontSize(kit.TypeScale.XS)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								continue
							}
							kit.KbdText(part, kit.KbdOptions{})
						}
					})
					ui.Text(kr.Description).BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45), s.Grow(1), s.MinWidth(0)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				})
			}
		})
}

func renderBulletList(items []string, tokens func() kit.Tokens) {
	ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10), s.MinWidth(0)).Children(func() {
		for _, item := range items {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10), s.MinWidth(0)).Children(func() {
				ui.Box().BaseStyle(s.Size(4), s.Radius(2), s.Margin(8, 0, 0, 0), s.NoShrink(true)).
					Style(s.Background(func() s.Color { return tokens().TextMuted }))
				ui.Text(item).BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.55), s.Grow(1), s.MinWidth(0)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			})
		}
	})
}

func renderBulletSection(title string, items []string, tokens func() kit.Tokens) {
	sectionHeadingWithSubtitle(title, "", tokens)
	renderBulletList(items, tokens)
}

func pageSlug(id string) string {
	var b strings.Builder
	for i, r := range id {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := id[i-1]
				if (prev >= 'a' && prev <= 'z') || (i+1 < len(id) && id[i+1] >= 'a' && id[i+1] <= 'z') {
					b.WriteByte('-')
				}
			}
			b.WriteRune(r + ('a' - 'A'))
		} else if r == ' ' || r == '_' {
			b.WriteByte('-')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func pageMarkdownPath(rootSection string, page *docPage) string {
	group := strings.ToLower(rootSection)
	if group == "" {
		group = "components"
	}
	return fmt.Sprintf("mygoui/%s/%s.md", group, (route{section: rootSection, id: page.ID}).slug())
}

func buildPageMarkdown(rootSection string, page *docPage) string {
	if page == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", page.Title, page.Summary)
	fmt.Fprintf(&b, "- Kind: %s (%s)\n", page.Kind, page.Category)
	fmt.Fprintf(&b, "- Reference: `%s`\n\n", pageMarkdownPath(rootSection, page))

	if strings.TrimSpace(page.Code) != "" {
		b.WriteString("## Usage\n\n```go\n")
		b.WriteString(strings.TrimSpace(page.Code))
		b.WriteString("\n```\n\n")
	}
	if len(page.Examples) > 0 {
		b.WriteString("## Examples\n\n")
		for _, ex := range page.Examples {
			if ex.Title != "" {
				fmt.Fprintf(&b, "### %s\n\n", ex.Title)
			}
			b.WriteString("```go\n")
			b.WriteString(strings.TrimSpace(ex.Code))
			b.WriteString("\n```\n\n")
		}
	}
	if len(page.API) > 0 {
		b.WriteString("## API reference\n\n| Prop | Type | Default | Description |\n| --- | --- | --- | --- |\n")
		for _, r := range page.API {
			def := r.Default
			if def == "" && page.Kind != "Headless" {
				def = inferGoDefault(r.Type)
			}
			if def == "" {
				def = "—"
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | %s |\n", r.Name, r.Type, def, r.Description)
		}
		b.WriteByte('\n')
	}
	if len(page.Keyboard) > 0 {
		b.WriteString("## Keyboard interactions\n\n")
		for _, kr := range page.Keyboard {
			fmt.Fprintf(&b, "- **%s**: %s\n", kr.Keys, kr.Description)
		}
		b.WriteByte('\n')
	}
	writeBullets := func(heading string, items []string) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(&b, "## %s\n\n", heading)
		for _, it := range items {
			fmt.Fprintf(&b, "- %s\n", it)
		}
		b.WriteByte('\n')
	}
	a11y := page.Accessibility
	if len(a11y) == 0 && page.A11yNote != "" {
		a11y = []string{page.A11yNote}
	}
	writeBullets("Accessibility", a11y)
	writeBullets("Motion", page.Motion)
	writeBullets("Responsive behavior", page.Responsive)
	writeBullets("Performance", page.Performance)
	writeBullets("Notes for AI", page.AINotes)
	return strings.TrimSpace(b.String()) + "\n"
}

func renderAINotesSection(rootSection string, page *docPage, tokens func() kit.Tokens) {
	window := ui.Current()
	sectionHeadingWithSubtitle(
		"Notes for AI",
		"Give your coding assistant the Markdown reference instead of screenshots.",
		tokens,
	)
	renderBulletList(page.AINotes, tokens)

	copied := ui.NewSignal(false)
	var cancelReset func()
	ui.OnCleanup(func() {
		if cancelReset != nil {
			cancelReset()
			cancelReset = nil
		}
	})

	refPath := pageMarkdownPath(rootSection, page)
	ui.Row().
		BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Width(s.Fill), s.Radius(14), s.BorderWidth(1), s.Padding(8, 10, 8, 16), s.Gap(12),
		).Style(s.When(compact, s.Direction(s.Vertical), s.Align(s.Start), s.Padding(12))).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
		})).
		Children(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Icon(lucide.FileText()).BaseStyle(s.Size(15), s.NoShrink(true)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted })).AccessHidden(true)
				ui.Text(refPath).BaseStyle(s.Font("monospace"), s.FontSize(12.5), s.SingleLine(true), s.MinWidth(0)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			})
			kit.Button(func() string {
				if copied.Get() {
					return "Copied"
				}
				return "Copy Markdown"
			}, kit.ButtonOptions{
				Variant: kit.Ghost,
				Size:    kit.Small,
				Override: kit.Override{
					Leading: func() {
						ui.Icon(func() *ui.SVG {
							if copied.Get() {
								return lucide.Check()
							}
							return lucide.Copy()
						}).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true)
					},
					Style: []s.Attr{s.MinHeight(32), s.Height(32), s.Padding(0, 10), s.Radius(10)},
				},
			}).OnClick(func() {
				md := buildPageMarkdown(rootSection, page)
				window.WriteClipboard(md)
				window.AddToast(ui.Toast{Title: "Copied Markdown reference"})
				copied.Set(true)
				if cancelReset != nil {
					cancelReset()
				}
				cancelReset = window.After(1800*time.Millisecond, func() {
					copied.Set(false)
				})
			})
		})

	ui.Text("Each component, block, and screen provides a complete Markdown reference for coding assistants.").
		BaseStyle(s.FontSize(kit.TypeScale.XS), s.LineHeight(1.45)).
		Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
}

func renderRelatedSection(state *galleryState, relatedIDs []string, tokens func() kit.Tokens) {
	type relatedTarget struct {
		section string
		page    *docPage
	}
	var targets []relatedTarget
	for _, id := range relatedIDs {
		sec, target := state.catalog.findAny(id)
		if target != nil {
			targets = append(targets, relatedTarget{section: sec, page: target})
		}
	}
	if len(targets) == 0 {
		return
	}

	sectionHeadingWithSubtitle("Related", "", tokens)
	ui.Box().
		BaseStyle(s.Width(s.Fill), s.Gap(12), s.Columns(s.RepeatAutoFit(s.Fr(1).Min(220)))).
		Children(func() {
			for _, item := range targets {
				tSec, tPage := item.section, item.page
				kindLabel := tPage.Kind
				if tSec == "Components" && state.activeSection.Peek() == "Headless" {
					kindLabel = "UIArc"
				}
				ui.ButtonBase().Role(ui.RoleButton).Label("Open "+tPage.Title+" "+kindLabel).
					BaseStyle(
						s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.SpaceBetween),
						s.Width(s.Fill), s.MinHeight(124), s.Padding(16, 18), s.Gap(10),
						s.Radius(16), s.BorderWidth(1), s.Cursor(s.CursorPointer),
						ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
					).Style(s.When(compact, s.Padding(12))).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(
							s.Background(t.Surface),
							s.BorderColor(t.Border),
							s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
						)
					})).
					OnClick(func() {
						state.navigateTo(tSec, tPage.ID)
					}).
					Children(func() {
						ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(6), s.MinWidth(0)).Children(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Width(s.Fill)).Children(func() {
								ui.Text(tPage.Title).
									BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true), s.MinWidth(0)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Text(kindLabel).
									BaseStyle(s.FontSize(kit.TypeScale.XS), s.NoShrink(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							})
							ui.Text(tPage.Summary).
								BaseStyle(s.FontSize(13), s.LineHeight(1.45), s.MaxLines(2), s.MinWidth(0)).
								Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Width(s.Fill)).Children(func() {
							ui.Icon(lucide.ArrowRight()).BaseStyle(s.Size(14), s.NoShrink(true)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted })).AccessHidden(true)
						})
					})
			}
		})
}
