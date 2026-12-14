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

func phone() bool   { return ui.Current().Size().Get().Width < 640 }
func compact() bool { return ui.Current().Size().Get().Width < 600 }

func pageSpacing() s.Attr {
	return s.Dynamic(func() s.Attr {
		switch w := ui.Current().Size().Get().Width; {
		case w < 600:
			return s.Of(s.Padding(14, 12), s.Gap(20))
		case w < 1024:
			return s.Of(s.Padding(22, 24, 40, 24), s.Gap(24))
		default:
			return s.Of()
		}
	})
}

// Keep fixed columns reachable without widening the documentation stage.
func tableViewport(minWidth float32, content func()) {
	view := ui.ScrollView().BaseStyle(s.Width(s.Fill), s.Overflow(s.ScrollX))
	size := view.Size()
	view.Children(func() {
		ui.Column().BaseStyle(s.NoShrink(true)).Style(s.Width(func() float32 { return max(minWidth, size.Get().Width) })).Children(content)
	})
}

func demoRow(content func()) ui.Element {
	return ui.Row().BaseStyle(demoRowStyle).Children(content)
}

func demoStack(content func()) ui.Element {
	return ui.Column().BaseStyle(demoColStyle).Children(content)
}

func demoPanel(title string, content func()) ui.Element {
	tokens := kit.CurrentTokens()
	return ui.Column().
		BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Radius(variantsCardRadius), s.BorderWidth(1), s.Padding(20), s.Gap(14)).Style(s.When(compact, s.Padding(12))).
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
			ui.Animate(&ui.Transition{
				Animation:    kit.MotionTokens().Spring.Responsive,
				Opacity:      true,
				Pose:         true,
				ExitDuration: kit.MotionTokens().Duration.Instant,
				ExitEase:     kit.MotionTokens().Ease.Exit,
			}),
			s.Enter(s.Opacity(0), s.Y(6)),
			s.Exit(s.Opacity(0)),
		).Style(pageSpacing()).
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
					).Style(s.When(compact, s.FontSize(26))).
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
					ui.Animate(&ui.Transition{
						Animation:    kit.MotionTokens().Spring.Responsive,
						Opacity:      true,
						Pose:         true,
						ExitDuration: kit.MotionTokens().Duration.Instant,
						ExitEase:     kit.MotionTokens().Ease.Exit,
					}),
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
						).Style(s.When(compact, s.Padding(11), s.MinHeight(148))).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							if compact() && rootSection != "Components" {
								return s.Of(s.BorderWidth(0), s.Padding(0), s.MinHeight(0))
							}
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
						ui.Animate(&ui.Transition{
							Animation:    kit.MotionTokens().Spring.Responsive,
							Opacity:      true,
							Pose:         true,
							ExitDuration: kit.MotionTokens().Duration.Instant,
							ExitEase:     kit.MotionTokens().Ease.Exit,
						}),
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

			// 3. Usage (example.go CodeBlock)
			if strings.TrimSpace(page.Code) != "" {
				usageSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["usage"] = usageSec
				usageSec.Children(func() {
					renderUsageSection(page, tokens)
				})
			}

			// 4. Examples
			if len(page.Examples) > 0 {
				exSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["examples"] = exSec
				exSec.Children(func() {
					renderExamplesSection(page.Examples, reset, tokens)
				})
			}

			// 5. Variants & States
			if page.Variants != nil {
				varSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["variants"] = varSec
				varSec.Children(func() {
					sectionHeadingWithSubtitle("Variants & States", "", tokens)
					page.Variants(reset)
				})
			}

			// 6. When to use
			if len(page.WhenToUse) > 0 || len(page.WhenNotToUse) > 0 {
				whenSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["when-to-use"] = whenSec
				whenSec.Children(func() {
					sectionHeadingWithSubtitle("When to use", "", tokens)
					renderWhenToUse(page, tokens)
				})
			}

			// 7. API reference
			if len(page.API) > 0 {
				apiSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["api"] = apiSec
				apiSec.Children(func() {
					renderAPITableSection(page, tokens)
				})
			}

			// 8. Keyboard interactions
			if len(page.Keyboard) > 0 {
				kbSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["keyboard"] = kbSec
				kbSec.Children(func() {
					renderKeyboardSection(page.Keyboard, tokens)
				})
			}

			// 9. Accessibility
			a11yItems := page.Accessibility
			if len(a11yItems) == 0 && page.A11yNote != "" {
				a11yItems = []string{page.A11yNote}
			}
			if len(a11yItems) > 0 {
				a11ySec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["accessibility"] = a11ySec
				a11ySec.Children(func() {
					renderBulletSection("Accessibility", a11yItems, tokens)
				})
			}

			// 10. Motion
			if len(page.Motion) > 0 {
				motSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["motion"] = motSec
				motSec.Children(func() {
					renderBulletSection("Motion", page.Motion, tokens)
				})
			}

			// 11. Responsive behavior
			if len(page.Responsive) > 0 {
				respSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["responsive"] = respSec
				respSec.Children(func() {
					renderBulletSection("Responsive behavior", page.Responsive, tokens)
				})
			}

			// 12. Performance
			if len(page.Performance) > 0 {
				perfSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["performance"] = perfSec
				perfSec.Children(func() {
					renderBulletSection("Performance", page.Performance, tokens)
				})
			}

			// 13. Notes for AI
			if len(page.AINotes) > 0 {
				aiSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["ai-notes"] = aiSec
				aiSec.Children(func() {
					renderAINotesSection(rootSection, page, tokens)
				})
			}

			// 14. Related
			if len(page.Related) > 0 {
				relSec := ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0))
				state.sectionEls["related"] = relSec
				relSec.Children(func() {
					renderRelatedSection(state, page.Related, tokens)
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
				}).Hidden(phone).BaseStyle(s.FontSize(kit.TypeScale.XS), s.NoWrap(true)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))

				kit.SegmentedControl(state.previewWidth, kit.Choices{
					Label: "Preview viewport",
					Style: []s.Attr{s.Padding(2), s.Radius(10), s.AlignSelf(s.Center)},
					Items: []kit.Choice{
						vpIconChoice("Desktop viewport", lucide.Scan),
						vpIconChoice("Phone viewport", lucide.Smartphone),
					},
				}).Hidden(func() bool { return phone() || state.viewTab.Get() != 0 })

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
		Style: []s.Attr{s.Width(s.Percent(92)), s.MaxWidth(1220), s.MaxHeight(s.Percent(90)), s.When(compact, s.Width(s.Fill), s.MaxHeight(s.Fill))},
	}, func() {
		var p *docPage
		pad := float32(28)
		switch state.activeSection.Peek() {
		case "Blocks":
			p = state.catalog.findBlock(state.activeBlock.Peek())
		case "Screens":
			p = state.catalog.findScreen(state.activeScreen.Peek())
			pad = 16
		default:
			p = state.catalog.find(state.activePage.Peek())
		}
		if p != nil && p.Preview != nil {
			ui.Column().Role(ui.RoleGroup).Label("Fullscreen preview canvas").BaseStyle(s.Width(s.Fill), s.Padding(pad), s.Gap(16)).Style(s.When(compact, s.Padding(0))).Children(func() { p.Preview(state.resetNonce.Peek()) })
		}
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
