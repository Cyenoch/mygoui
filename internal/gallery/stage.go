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

type pillOption struct {
	Label     string
	AriaLabel string
	Active    func() bool
	OnClick   func()
	Height    float32
	PaddingX  float32
	FontSize  float32
	IdleMuted bool
}

func renderPillOption(opt pillOption) ui.Element {
	tokens := kit.CurrentTokens()
	height := opt.Height
	if height <= 0 {
		height = 26
	}
	padX := opt.PaddingX
	if padX <= 0 {
		padX = 10
	}
	fontSize := opt.FontSize
	if fontSize <= 0 {
		fontSize = kit.TypeScale.XS
	}
	aria := opt.AriaLabel
	if aria == "" {
		aria = opt.Label
	}
	return ui.ButtonBase().Role(ui.RoleRadio).Label(aria).Checked(opt.Active).
		BaseStyle(
			s.MinHeight(height), s.Height(height), s.Padding(0, padX), s.Radius(999),
			s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center),
			s.NoShrink(true), s.Cursor(s.CursorPointer),
		).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			if opt.Active() {
				return s.Of(s.Background(t.Foreground), s.BorderColor(t.Foreground), s.TextColor(t.Background))
			}
			idleBg := t.Surface
			if opt.IdleMuted {
				idleBg = t.SurfaceMuted
			}
			return s.Of(
				s.Background(idleBg), s.BorderColor(t.Border), s.TextColor(t.TextSecondary),
				s.Hover(s.TextColor(t.Foreground), s.BorderColor(t.BorderStrong)),
			)
		})).
		OnClick(opt.OnClick).
		Children(func() {
			ui.Text(opt.Label).BaseStyle(s.FontSize(fontSize), s.FontWeight(kit.TypeScale.LabelWeight), s.NoWrap(true))
		})
}

func renderDocStage(state *galleryState, rootSection string, page *docPage, reset int) {
	tokens := kit.CurrentTokens()
	clear(state.sectionEls)

	stageW := stageMaxWidth
	stagePadX := float32(36)
	canvasPad := previewCanvasPad
	if rootSection == "Screens" {
		stageW = 1004
		stagePadX = 24
		canvasPad = 14
	}

	ui.Column().
		BaseStyle(
			s.Width(s.Fill), s.MaxWidth(stageW), s.AlignSelf(s.Center),
			s.Padding(28, stagePadX, 64, stagePadX), s.Gap(docSectionGap), s.MinWidth(0),
			ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
			s.Enter(s.Opacity(0), s.Y(6)),
			s.Exit(s.Opacity(0)),
		).
		Children(func() {
			// 1. Header: Interactive Breadcrumb + Title + Summary (clean, zero CLI/badge noise)
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12), s.MinWidth(0)).Children(func() {
				kit.Breadcrumb(
					[]string{rootSection, page.Category, page.Title},
					rootSection+" breadcrumb",
					func(idx int) {
						switch idx {
						case 0:
							switch rootSection {
							case "Blocks":
								state.blockQuery.Set("")
								state.activeSection.Set("Blocks")
								state.selectBlock("")
							case "Screens":
								state.screenQuery.Set("")
								state.activeSection.Set("Screens")
								state.selectScreen("")
							default:
								state.sidebarQuery.Set("")
								state.activeSection.Set("Components")
								state.selectPage("TreeTable")
							}
						case 1:
							state.openCategoryAndSelectFirst(rootSection, page.Category)
						}
					},
				)

				ui.Text(page.Title).
					BaseStyle(
						s.FontSize(32),
						s.FontWeight(kit.TypeScale.HeadingWeight),
						s.LetterSpacing(-0.9),
						s.LineHeight(1.15),
					).
					Style(s.TextColor(func() s.Color { return tokens().Foreground })).
					Role(ui.RoleHeading).Level(1)

				ui.Text(page.Summary).
					BaseStyle(s.FontSize(15), s.LineHeight(1.5), s.MaxWidth(680)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			})

			// 2. Preview | Code Section
			previewSection := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
			state.sectionEls["preview"] = previewSection
			previewSection.Children(func() {
				renderStageTabBar(state)

				// Preview tab content (kept mounted with Hidden so interactive state survives peeking at Code)
				previewWrap := ui.Column().BaseStyle(
					s.Width(s.Fill), s.MinWidth(0),
					ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
				).
					Style(s.Dynamic(func() s.Attr {
						if state.viewTab.Get() == 0 {
							return s.Of(s.Opacity(1), s.Y(0))
						}
						return s.Of(s.Opacity(0), s.Y(4))
					})).
					Hidden(func() bool { return state.viewTab.Get() != 0 })
				previewWrap.Children(func() {
					canvas := ui.Column().
						BaseStyle(
							s.Width(s.Fill), s.MinWidth(0), s.MinHeight(240),
							s.Radius(previewCanvasRad), s.BorderWidth(1),
							s.Padding(canvasPad), s.Align(s.Center), s.Justify(s.Center),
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
						// Outer bezel (renders double-layered rounded phone frame when Phone viewport is active)
						outerFrame := ui.Column().
							BaseStyle(
								s.AlignSelf(s.Center), s.MinWidth(0),
								ui.Animate(&ui.Transition{
									Animation: kit.MotionTokens().Spring.Smooth,
									Size:      true,
									Radius:    true,
									Colors:    true,
								}),
							).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								if state.previewWidth.Get() == 1 {
									return s.Of(
										s.Width(390), s.MaxWidth(390), s.MinHeight(640),
										s.Radius(44), s.BorderWidth(1), s.Padding(8),
										s.Background(t.Surface), s.BorderColor(t.Border),
									)
								}
								return s.Of(
									s.Width(s.Fill), s.MaxWidth(s.Fill), s.MinHeight(0),
									s.Radius(0), s.BorderWidth(0), s.Padding(0),
									s.Background(s.Transparent), s.BorderColor(s.Transparent),
								)
							}))
						outerFrame.Children(func() {
							// Concentric inner screen (r = 44 - 8 = 36)
							innerScreen := ui.Column().
								BaseStyle(
									s.Width(s.Fill), s.MinWidth(0), s.Gap(14),
									ui.Animate(&ui.Transition{
										Animation: kit.MotionTokens().Spring.Smooth,
										Size:      true,
										Radius:    true,
										Colors:    true,
									}),
								).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									if state.previewWidth.Get() == 1 {
										return s.Of(
											s.Grow(1), s.MinHeight(622),
											s.Radius(36), s.BorderWidth(1), s.Padding(24, 18),
											s.Justify(s.Center),
											s.Background(t.Background), s.BorderColor(t.Border),
										)
									}
									return s.Of(
										s.MinHeight(0),
										s.Radius(0), s.BorderWidth(0), s.Padding(0),
										s.Background(s.Transparent), s.BorderColor(s.Transparent),
									)
								}))
							innerScreen.Children(func() {
								if page.Preview != nil {
									page.Preview(reset)
								}
							})
						})
					})
				})

				// Code tab content
				ui.Show(func() bool { return state.viewTab.Get() == 1 }, func() {
					ui.Column().BaseStyle(
						s.Width(s.Fill), s.MinWidth(0),
						ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Opacity: true, Pose: true}),
						s.Enter(s.Opacity(0), s.Y(4)),
						s.Exit(s.Opacity(0)),
					).Children(func() {
						kit.CodeBlock(page.Code, kit.CodeBlockOptions{
							Filename:          page.Filename,
							Language:          "go",
							LineNumbers:       true,
							LineNumbersToggle: true,
							NotifyToast:       true,
						})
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

	tabChoice := func(label string, icon func() *ui.SVG) kit.Choice {
		return kit.Choice{
			Label: label,
			Override: kit.Override{
				Leading: func() { ui.Icon(icon()).BaseStyle(s.Size(15), s.NoShrink(true)).AccessHidden(true) },
				Style:   []s.Attr{s.MinHeight(38), s.Height(38), s.Padding(0, 4, 8, 4)},
			},
		}
	}
	vpIconChoice := func(ariaLabel string, icon func() *ui.SVG) kit.Choice {
		return kit.Choice{
			Label: ariaLabel,
			Override: kit.Override{
				Content: kit.Slot{
					Render: func() ui.Element {
						return ui.Icon(icon()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true)
					},
				},
				Style: []s.Attr{s.Size(28), s.MinHeight(28), s.Padding(0), s.Radius(8)},
			},
		}
	}

	ui.Row().
		BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill),
			s.Gap(12), s.Wrap(true),
		).
		Children(func() {
			kit.TabsUnderline(state.viewTab, kit.Choices{
				Label: "Documentation view",
				Style: []s.Attr{s.BorderWidth(0), s.Gap(18), s.AlignSelf(s.End)},
				Items: []kit.Choice{
					tabChoice("Preview", lucide.Eye),
					tabChoice("Code", lucide.Code2),
				},
			})
			ui.Spacer()
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true), s.Padding(0, 0, 4, 0)).Children(func() {
				ui.Text(func() string {
					switch state.activeSection.Get() {
					case "Blocks":
						return "Live block · sample data"
					case "Screens":
						return "Live screen · desktop size"
					default:
						return "Live · keyboard ready"
					}
				}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.NoWrap(true)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))

				kit.SegmentedControl(state.previewWidth, kit.Choices{
					Label: "Preview viewport",
					Style: []s.Attr{s.Padding(2), s.Radius(10), s.AlignSelf(s.Center)},
					Items: []kit.Choice{
						vpIconChoice("Desktop viewport", lucide.Scan),
						vpIconChoice("Phone viewport", lucide.Smartphone),
					},
				}).Hidden(func() bool { return state.viewTab.Get() != 0 })

				kit.Button("Fullscreen preview", kit.ButtonOptions{
					Variant: kit.Ghost,
					Size:    kit.Small,
					Override: kit.Override{
						Content: kit.Slot{
							Render: func() ui.Element {
								return ui.Icon(lucide.Maximize2()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true)
							},
						},
						Style: []s.Attr{s.Size(30), s.MinHeight(30), s.Padding(0), s.Radius(8)},
					},
				}).Tooltip("Fullscreen preview").OnClick(func() {
					state.fullscreenOpen.Set(true)
				}).Hidden(func() bool { return state.viewTab.Get() != 0 })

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

func renderFullscreenPreviewDialog(state *galleryState) {
	kit.Dialog(state.fullscreenOpen, kit.ModalOptions{
		Title: "Fullscreen preview",
		Label: "Fullscreen preview",
		Style: []s.Attr{s.Width(s.Percent(92)), s.MaxWidth(1220), s.MaxHeight(s.Percent(90))},
	}, func() {
		var p *docPage
		var pad float32 = 28
		switch state.activeSection.Peek() {
		case "Blocks":
			p = state.catalog.findBlock(ui.Untrack(state.activeBlock.Get))
		case "Screens":
			p = state.catalog.findScreen(ui.Untrack(state.activeScreen.Get))
			pad = 16
		default:
			p = state.catalog.find(ui.Untrack(state.activePage.Get))
		}
		reset := ui.Untrack(state.resetNonce.Get)
		kit.ScrollArea(kit.ScrollAreaOptions{
			Label:     "Fullscreen preview canvas",
			FadeEdges: true,
			Style:     []s.Attr{s.Width(s.Fill), s.MaxHeight(760)},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(pad), s.Gap(16)).Children(func() {
				if p != nil && p.Preview != nil {
					p.Preview(reset)
				}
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
