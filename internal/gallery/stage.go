package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	stageMaxWidth      float32 = 860
	previewCanvasRad   float32 = 22
	previewCanvasPad   float32 = 28
	docSectionGap      float32 = 32
	variantsCardRadius float32 = 18
)

var (
	demoRowStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Wrap(true), s.MinWidth(0),
	)
	demoColStyle = s.Of(
		s.Direction(s.Vertical), s.Gap(12), s.MinWidth(0), s.Width(s.Fill),
	)
)

func demoRow(content func()) ui.Element {
	return ui.Row().BaseStyle(demoRowStyle).Children(content)
}

func demoStack(content func()) ui.Element {
	return ui.Column().BaseStyle(demoColStyle).Children(content)
}

func demoPanel(title string, content func()) ui.Element {
	tokens := kit.CurrentTokens()
	return ui.Column().
		BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Radius(variantsCardRadius), s.BorderWidth(1), s.Padding(20), s.Gap(14)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), t.Shadows.RestingAttr())
		})).
		Children(func() {
			if title != "" {
				ui.Text(title).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			}
			if content != nil {
				content()
			}
		})
}

func demoMutedNote(text string) ui.Element {
	tokens := kit.CurrentTokens()
	return ui.Text(text).BaseStyle(s.FontSize(kit.TypeScale.XS), s.LineHeight(1.45)).
		Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
}

func notifyAction(message string) func() {
	return func() {
		ui.Current().AddToast(ui.Toast{Title: message})
	}
}

func renderDocStage(state *galleryState, page *docPage, reset int) {
	tokens := kit.CurrentTokens()

	ui.Column().
		BaseStyle(s.Width(s.Fill), s.MaxWidth(stageMaxWidth), s.AlignSelf(s.Center), s.Padding(28, 36, 64, 36), s.Gap(docSectionGap), s.MinWidth(0)).
		Children(func() {
			// 1. Header: Breadcrumb + Title + Summary + Install Bar
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12), s.MinWidth(0)).Children(func() {
				kit.Breadcrumb(
					[]string{"Components", page.Category, page.Title},
					"Component breadcrumb",
					func(idx int) {
						switch idx {
						case 0:
							state.activeSection.Set("Components")
						case 1:
							state.openCategory(page.Category)
						}
					},
				)

				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
					ui.Text(page.Title).
						BaseStyle(
							s.FontSize(32),
							s.FontWeight(kit.TypeScale.HeadingWeight),
							s.LetterSpacing(-0.9),
							s.LineHeight(1.15),
						).
						Style(s.TextColor(func() s.Color { return tokens().Foreground })).
						Role(ui.RoleHeading).Level(1)

					if page.Tag != "" {
						tone := kit.BadgeNeutral
						if page.Tag == "New" {
							tone = kit.BadgeSky
						}
						kit.BadgeWith(page.Tag, kit.BadgeOptions{Tone: tone, Pill: true})
					}
				})

				ui.Text(page.Summary).
					BaseStyle(s.FontSize(15), s.LineHeight(1.5), s.MaxWidth(680)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))

				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Wrap(true), s.Width(s.Fill), s.Margin(4, 0, 0, 0)).Children(func() {
					kit.Snippet(page.ImportCmd, kit.SnippetOptions{
						Prefix:      "$",
						Label:       "Install command",
						NotifyToast: true,
						Style:       []s.Attr{s.Grow(1), s.Basis(300)},
					})
					kit.CopyButton("Copy code", func() string { return page.Code }, kit.CopyOptions{
						NotifyToast: true,
						Button: kit.ButtonOptions{
							Variant: kit.Secondary,
							Size:    kit.Medium,
							Override: kit.Override{
								Style: []s.Attr{s.MinHeight(kit.ControlHeights.Medium), s.Height(kit.ControlHeights.Medium)},
							},
						},
					})
				})
			})

			// 2. Preview | Code Section
			previewSection := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
			state.sectionEls["preview"] = previewSection
			previewSection.Children(func() {
				renderStageTabBar(state)

				// Preview tab content (kept mounted with Hidden so interactive state survives peeking at Code)
				previewWrap := ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0)).
					Hidden(func() bool { return state.viewTab.Get() != 0 })
				previewWrap.Children(func() {
					canvas := ui.Column().
						BaseStyle(
							s.Width(s.Fill), s.MinWidth(0), s.MinHeight(240),
							s.Radius(previewCanvasRad), s.BorderWidth(1),
							s.Padding(previewCanvasPad), s.Align(s.Center), s.Justify(s.Center),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							bg := t.SurfaceMuted
							if t.Dark {
								bg = t.Background.MixOklab(t.Surface, 0.65)
							}
							return s.Of(s.Background(bg), s.BorderColor(t.Border))
						}))
					canvas.Children(func() {
						viewport := ui.Column().
							BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).
							Style(s.Dynamic(func() s.Attr {
								switch state.previewWidth.Get() {
								case 1:
									return s.MaxWidth(680)
								case 2:
									return s.MaxWidth(400)
								default:
									return s.MaxWidth(s.Fill)
								}
							}))
						viewport.Children(func() {
							if page.Preview != nil {
								page.Preview(reset)
							}
						})
					})
				})

				// Code tab content
				codeWrap := ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0)).
					Hidden(func() bool { return state.viewTab.Get() != 1 })
				codeWrap.Children(func() {
					kit.CodeBlock(page.Code, kit.CodeBlockOptions{
						Filename:          page.Filename,
						Language:          "go",
						LineNumbers:       true,
						LineNumbersToggle: true,
						NotifyToast:       true,
					})
				})
			})

			// 3. Variants & States
			if page.Variants != nil {
				varSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["variants"] = varSec
				varSec.Children(func() {
					sectionHeading("Variants & States", tokens)
					page.Variants(reset)
				})
			}

			// 4. When to use
			if len(page.WhenToUse) > 0 || len(page.WhenNotToUse) > 0 {
				whenSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["when-to-use"] = whenSec
				whenSec.Children(func() {
					sectionHeading("When to use", tokens)
					renderWhenToUse(page, tokens)
				})
			}

			// 5. API & Override
			if len(page.API) > 0 {
				apiSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["api"] = apiSec
				apiSec.Children(func() {
					sectionHeading("API & Override", tokens)
					renderAPITable(page.API, tokens)
				})
			}

			// 6. Keyboard & Accessibility
			if len(page.Keyboard) > 0 || page.A11yNote != "" {
				kbSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["keyboard"] = kbSec
				kbSec.Children(func() {
					sectionHeading("Keyboard & Accessibility", tokens)
					renderKeyboardSection(page.Keyboard, page.A11yNote, tokens)
				})
			}
		})
}

func renderStageTabBar(state *galleryState) {
	tokens := kit.CurrentTokens()

	tabBtn := func(idx int, label string, icon func() *ui.SVG) {
		active := func() bool { return state.viewTab.Get() == idx }
		ui.ButtonBase().Role(ui.RoleTab).Label(label).Selected(active).
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
				s.MinHeight(38), s.Padding(0, 4, 8, 4), s.Cursor(s.CursorPointer),
				s.BorderWidth(0, 0, 2, 0),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if active() {
					return s.Of(
						s.TextColor(t.Foreground),
						s.FontWeight(kit.TypeScale.LabelWeight),
						s.BorderColor(t.Foreground),
					)
				}
				return s.Of(
					s.TextColor(t.TextMuted),
					s.FontWeight(kit.TypeScale.BodyWeight),
					s.BorderColor(s.Transparent),
					s.Hover(s.TextColor(t.Foreground)),
				)
			})).
			OnClick(func() { state.viewTab.Set(idx) }).
			Children(func() {
				ui.Icon(icon()).BaseStyle(s.Size(15), s.NoShrink(true)).AccessHidden(true)
				ui.Text(label).BaseStyle(s.FontSize(kit.TypeScale.SM), s.NoWrap(true))
			})
	}

	widthBtn := func(idx int, label string, icon func() *ui.SVG) {
		active := func() bool { return state.previewWidth.Get() == idx }
		ui.ButtonBase().Role(ui.RoleRadio).Label("Viewport "+label).Checked(active).
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
				s.MinHeight(28), s.Height(28), s.Padding(0, 8), s.Radius(8),
				s.Cursor(s.CursorPointer),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if active() {
					return s.Of(
						s.Background(t.Surface),
						s.TextColor(t.Foreground),
						s.BorderWidth(1),
						s.BorderColor(t.Border),
						t.Shadows.RestingAttr(),
					)
				}
				return s.Of(
					s.Background(s.Transparent),
					s.TextColor(t.TextMuted),
					s.BorderWidth(1),
					s.BorderColor(s.Transparent),
					s.Hover(s.TextColor(t.Foreground)),
				)
			})).
			OnClick(func() { state.previewWidth.Set(idx) }).
			Children(func() {
				ui.Icon(icon()).BaseStyle(s.Size(13), s.NoShrink(true)).AccessHidden(true)
				ui.Text(label).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"), s.NoWrap(true))
			})
	}

	ui.Row().
		BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill),
			s.Gap(12), s.Wrap(true), s.BorderWidth(0, 0, 1, 0),
		).
		Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().Border) })).
		Children(func() {
			ui.Row().Role(ui.RoleTabList).BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(18)).Children(func() {
				tabBtn(0, "Preview", lucide.Eye)
				tabBtn(1, "Code", lucide.Code2)
			})
			ui.Spacer()
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Wrap(true), s.Padding(0, 0, 8, 0)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
					kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeGreen, Size: 7})
					ui.Text("Live · keyboard ready").BaseStyle(s.FontSize(kit.TypeScale.XS), s.NoWrap(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})

				ui.Row().
					BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.Padding(2), s.Radius(10), s.BorderWidth(1)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
					})).
					Hidden(func() bool { return state.viewTab.Get() != 0 }).
					Children(func() {
						widthBtn(0, "Full", lucide.Monitor)
						widthBtn(1, "680", lucide.Tablet)
						widthBtn(2, "400", lucide.Smartphone)
					})

				kit.Button("Reset", kit.ButtonOptions{
					Variant: kit.Ghost,
					Size:    kit.Small,
					Override: kit.Override{
						Leading: func() { ui.Icon(lucide.RotateCcw()).BaseStyle(s.Size(13)) },
						Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Padding(0, 10), s.Radius(10)},
					},
				}).OnClick(func() {
					state.resetNonce.Set(state.resetNonce.Peek() + 1)
				})
			})
		})
}

func sectionHeading(title string, tokens func() kit.Tokens) {
	ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Text(title).
			BaseStyle(s.FontSize(20), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(-0.4)).
			Style(s.TextColor(func() s.Color { return tokens().Foreground })).
			Role(ui.RoleHeading).Level(2)
		kit.Separator()
	})
}

func renderWhenToUse(page *docPage, tokens func() kit.Tokens) {
	bulletList := func(heading string, items []string, positive bool) {
		if len(items) == 0 {
			return
		}
		ui.Column().
			BaseStyle(s.Grow(1), s.Basis(280), s.MinWidth(0), s.Padding(18), s.Radius(16), s.BorderWidth(1), s.Gap(10)).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
			})).
			Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					icon := lucide.CircleCheck
					if !positive {
						icon = lucide.CircleMinus
					}
					ui.Icon(icon()).BaseStyle(s.Size(15)).Style(s.TextColor(func() s.Color {
						t := tokens()
						if positive {
							return t.Success
						}
						return t.TextMuted
					}))
					ui.Text(heading).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
				for _, item := range items {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Children(func() {
						ui.Text("•").BaseStyle(s.FontSize(kit.TypeScale.SM)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						ui.Text(item).BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45), s.Grow(1), s.MinWidth(0)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					})
				}
			})
	}

	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(14), s.Wrap(true), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
		bulletList("Recommended", page.WhenToUse, true)
		bulletList("Avoid when", page.WhenNotToUse, false)
	})
}

func renderAPITable(rows []apiRow, tokens func() kit.Tokens) {
	ui.Column().
		BaseStyle(s.Width(s.Fill), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
		})).
		Children(func() {
			// Header
			ui.Row().
				BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Padding(10, 16), s.Gap(12), s.BorderWidth(0, 0, 1, 0)).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
				})).
				Children(func() {
					ui.Text("Symbol / Option").BaseStyle(s.Width(170), s.NoShrink(true), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Text("Type").BaseStyle(s.Width(180), s.NoShrink(true), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Text("Description").BaseStyle(s.Grow(1), s.MinWidth(0), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})

			for i, r := range rows {
				borderW := float32(1)
				if i == len(rows)-1 {
					borderW = 0
				}
				ui.Row().
					BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Width(s.Fill), s.Padding(12, 16), s.Gap(12), s.BorderWidth(0, 0, borderW, 0)).
					Style(s.Dynamic(func() s.Attr {
						return s.BorderColor(tokens().BorderSubtle)
					})).
					Children(func() {
						ui.Text(r.Name).BaseStyle(s.Width(170), s.NoShrink(true), s.Font("monospace"), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(r.Type).BaseStyle(s.Width(180), s.NoShrink(true), s.Font("monospace"), s.FontSize(12)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						ui.Text(r.Description).BaseStyle(s.Grow(1), s.MinWidth(0), s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					})
			}
		})
}

func renderKeyboardSection(rows []keyRow, a11yNote string, tokens func() kit.Tokens) {
	ui.Column().
		BaseStyle(s.Width(s.Fill), s.Radius(16), s.BorderWidth(1), s.Padding(16), s.Gap(12)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
		})).
		Children(func() {
			for i, kr := range rows {
				if i > 0 {
					kit.Separator()
				}
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
					ui.Text(kr.Description).BaseStyle(s.FontSize(kit.TypeScale.SM), s.Grow(1), s.MinWidth(0)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
						for _, part := range strings.Split(kr.Keys, " ") {
							if part == "/" {
								ui.Text("/").BaseStyle(s.FontSize(kit.TypeScale.XS)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								continue
							}
							kit.KbdText(part, kit.KbdOptions{})
						}
					})
				})
			}
			if a11yNote != "" {
				if len(rows) > 0 {
					kit.Separator()
				}
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Children(func() {
					ui.Icon(lucide.Accessibility()).BaseStyle(s.Size(15), s.Margin(2, 0, 0, 0), s.NoShrink(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Text(a11yNote).BaseStyle(s.FontSize(kit.TypeScale.XS), s.LineHeight(1.45), s.Grow(1), s.MinWidth(0)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})
			}
		})
}

func formatIntComma(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}
