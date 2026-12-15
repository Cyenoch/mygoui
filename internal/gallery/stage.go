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

var (
	iosSignalSVG  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 12"><rect x="1" y="8" width="2.8" height="3.5" rx="1" fill="currentColor"/><rect x="5" y="6" width="2.8" height="5.5" rx="1" fill="currentColor"/><rect x="9" y="3.5" width="2.8" height="8" rx="1" fill="currentColor"/><rect x="13" y="1" width="2.8" height="10.5" rx="1" fill="currentColor"/></svg>`))
	iosWifiSVG    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 12"><path d="M8 9.2a1.25 1.25 0 1 1 0 2.5 1.25 1.25 0 0 1 0-2.5Zm-3.1-1.9a4.5 4.5 0 0 1 6.2 0 .8.8 0 0 1-1.1 1.15 2.9 2.9 0 0 0-4 0A.8.8 0 0 1 4.9 7.3Zm-2.5-2.5a7.9 7.9 0 0 1 11.2 0 .8.8 0 0 1-1.12 1.14 6.3 6.3 0 0 0-8.96 0A.8.8 0 0 1 2.4 4.8ZM.3 2.4a10.9 10.9 0 0 1 15.4 0 .8.8 0 0 1-1.12 1.14 9.3 9.3 0 0 0-13.16 0A.8.8 0 0 1 .3 2.4Z" fill="currentColor"/></svg>`))
	iosBatterySVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 26 12"><rect x="0.8" y="1.2" width="21" height="9.6" rx="2.6" fill="none" stroke="currentColor" stroke-opacity="0.42" stroke-width="1.2"/><rect x="2.4" y="2.8" width="16.2" height="6.4" rx="1.4" fill="currentColor"/><path d="M23 4.2a1.4 1.4 0 0 1 1.3 1.4v0.8A1.4 1.4 0 0 1 23 7.8Z" fill="currentColor" fill-opacity="0.45"/></svg>`))
)

// Keep fixed columns reachable without widening the documentation stage.
func tableViewport(minWidth float32, content func()) {
	host := ui.Box().BaseStyle(s.Width(s.Fill), s.MinWidth(0))
	size := host.Size()
	host.Children(func() {
		kit.ScrollArea(kit.ScrollAreaOptions{
			Label:       "Table horizontal viewport",
			Orientation: kit.ScrollHorizontal,
			FadeEdges:   true,
			FadeColor:   s.Palette.Surface,
			FadeSize:    24,
			Style:       []s.Attr{s.Width(s.Fill)},
		}, func() {
			ui.Column().BaseStyle(s.NoShrink(true)).Style(s.Width(func() float32 { return max(minWidth, size.Get().Width) })).Children(content)
		})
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

func renderIPhone18ProMaxFrame(tokens func() kit.Tokens, rootSection string, page *docPage, reset int) {
	hardwareSideBtn := func(sideRight bool, top, h float32) {
		attrs := []s.Attr{
			s.Position(s.Absolute), s.Top(top), s.Width(3.5), s.Height(h), s.Radius(2),
			s.BorderWidth(0.5), s.NoShrink(true),
		}
		if sideRight {
			attrs = append(attrs, s.Right(0.5))
		} else {
			attrs = append(attrs, s.Left(0.5))
		}
		ui.Box().BaseStyle(attrs...).Style(s.Dynamic(func() s.Attr {
			t := tokens()
			if t.Dark {
				return s.Of(s.Background(s.Hex("#52525b")), s.BorderColor(s.Hex("#71717a")))
			}
			return s.Of(s.Background(s.Hex("#c4c4ca")), s.BorderColor(s.Hex("#a1a1aa")))
		}))
	}

	contentPad := float32(14)
	scrollPadTop, scrollPadBot := float32(8), float32(16)
	switch rootSection {
	case "Screens":
		contentPad, scrollPadTop, scrollPadBot = 0, 0, 0
	case "Blocks":
		contentPad = 10
	}

	ui.Box().
		Role(ui.RoleGroup).
		Label("iPhone 18 Pro Max preview frame").
		BaseStyle(s.Position(s.Relative), s.AlignSelf(s.Center), s.Padding(0, 4), s.MinWidth(0)).
		Children(func() {
			// Left physical buttons: Action button + Volume Up + Volume Down
			hardwareSideBtn(false, 148, 24)
			hardwareSideBtn(false, 192, 48)
			hardwareSideBtn(false, 252, 48)
			// Right physical button: Side / Power button
			hardwareSideBtn(true, 208, 76)

			// Outer metallic dual-ring titanium chassis (inner OLED 382×828 = 19.5:9 Pro Max ratio; R_outer = 42 + 6 + 5 = 53)
			ui.Column().
				BaseStyle(
					s.Width(404), s.MaxWidth(404), s.Height(850),
					s.Radius(53), s.BorderWidth(1.5), s.Padding(5),
					s.NoShrink(true),
					ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Smooth, Colors: true}),
				).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					if t.Dark {
						return s.Of(
							s.Background(s.Hex("#2e2e34")),
							s.BorderColor(s.Hex("#585862")),
							t.Shadows.FloatingAttr(),
						)
					}
					return s.Of(
						s.Background(s.Hex("#dcdce2")),
						s.BorderColor(s.Hex("#b4b4be")),
						t.Shadows.FloatingAttr(),
					)
				})).
				Children(func() {
					// Inner dark glass bezel ring (r = 42 + 6 = 48)
					ui.Column().
						BaseStyle(
							s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
							s.Radius(48), s.BorderWidth(1), s.Padding(6),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							if t.Dark {
								return s.Of(s.Background(s.Hex("#09090b")), s.BorderColor(s.Hex("#3f3f46")))
							}
							return s.Of(s.Background(s.Hex("#18181b")), s.BorderColor(s.Hex("#52525b")))
						})).
						Children(func() {
							// Inner OLED display screen (382×828, r = 42)
							ui.Column().
								BaseStyle(
									s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
									s.Radius(42), s.Overflow(s.Clip),
								).
								Style(s.Background(func() s.Color { return tokens().Background })).
								Children(func() {
									// Top iOS Status Bar: 9:41 | Dynamic Island | Signal + Wi-Fi + Battery
									ui.Row().
										BaseStyle(
											s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
											s.Width(s.Fill), s.Height(46), s.Padding(10, 20, 6, 20), s.NoShrink(true),
										).
										Children(func() {
											ui.Box().BaseStyle(s.Width(64), s.Align(s.Start), s.Justify(s.Center)).Children(func() {
												ui.Text("9:41").BaseStyle(
													s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight),
													s.FontFeatures("tnum"), s.NoWrap(true),
												).Style(s.TextColor(func() s.Color { return tokens().Foreground }))
											})

											// Dynamic Island capsule (~28% of 382px screen width)
											ui.Row().
												BaseStyle(
													s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End),
													s.Width(106), s.Height(26), s.Padding(0, 9), s.Radius(999),
													s.BorderWidth(1), s.NoShrink(true),
												).
												Style(s.Dynamic(func() s.Attr {
													return s.Of(s.Background(s.Hex("#09090b")), s.BorderColor(s.Hex("#27272a")))
												})).
												Children(func() {
													ui.Box().BaseStyle(s.Size(9), s.Radius(999), s.Align(s.Center), s.Justify(s.Center)).
														Style(s.Background(s.Hex("#181828"))).
														Children(func() {
															ui.Box().BaseStyle(s.Size(3.5), s.Radius(999)).
																Style(s.Background(s.Hex("#3b4a7a")))
														})
												})

											// Signal bars + Wi-Fi + Battery
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End), s.Width(64), s.Gap(5), s.NoShrink(true)).
												Style(s.TextColor(func() s.Color { return tokens().Foreground })).
												Children(func() {
													ui.Icon(iosSignalSVG).BaseStyle(s.Width(15), s.Height(10), s.NoShrink(true)).AccessHidden(true)
													ui.Icon(iosWifiSVG).BaseStyle(s.Width(14), s.Height(10.5), s.NoShrink(true)).AccessHidden(true)
													ui.Icon(iosBatterySVG).BaseStyle(s.Width(22), s.Height(10.5), s.NoShrink(true)).AccessHidden(true)
												})
										})

									// Safe-area clipped scrollable viewport
									kit.ScrollArea(kit.ScrollAreaOptions{
										Label:       "Phone preview viewport",
										Orientation: kit.ScrollVertical,
										FadeEdges:   true,
										FadeColor:   s.Palette.Background,
										FadeSize:    14,
										Style:       []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
									}, func() {
										ui.Column().BaseStyle(
											s.Width(s.Fill), s.MinWidth(0),
											s.Padding(scrollPadTop, contentPad, scrollPadBot, contentPad), s.Gap(12),
										).Children(func() {
											if page.Preview != nil {
												page.Preview(reset)
											}
										})
									})

									// Bottom Home Indicator safe area
									ui.Row().BaseStyle(
										s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
										s.Width(s.Fill), s.Height(22), s.NoShrink(true),
									).Children(func() {
										ui.Box().BaseStyle(s.Width(128), s.Height(4.5), s.Radius(999)).
											Style(s.Background(func() s.Color { return tokens().Foreground.Alpha(0.32) }))
									})
								})
						})
				})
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
					ui.Show(func() bool { return state.previewWidth.Get() == 1 }, func() {
						// Phone viewport: no outer stage card border or backdrop — center iPhone 18 Pro Max cleanly on page background.
						ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Padding(6, 0), s.Align(s.Center)).Children(func() {
							renderIPhone18ProMaxFrame(tokens, rootSection, page, reset)
						})
					}, func() {
						if rootSection == "Components" {
							// Atomic components retain their single-layer preview stage card.
							ui.Column().
								BaseStyle(
									s.Width(s.Fill), s.MinWidth(0), s.MinHeight(240),
									s.Radius(previewCanvasRad), s.BorderWidth(1),
									s.Padding(canvasPad), s.Align(s.Center), s.Justify(s.Center),
								).Style(s.When(compact, s.Padding(11), s.MinHeight(148))).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									bg := t.SurfaceMuted
									if t.Dark {
										bg = t.Background.MixOklab(t.Surface, 0.65)
									}
									return s.Of(s.Background(bg), s.BorderColor(t.Border))
								})).
								Children(func() {
									ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
										if page.Preview != nil {
											page.Preview(reset)
										}
									})
								})
						} else {
							// Blocks & Screens already render self-contained cards/scaffolds — lay them directly without a redundant stage border.
							ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Gap(14)).Children(func() {
								if page.Preview != nil {
									page.Preview(reset)
								}
							})
						}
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
					isPhone := state.previewWidth.Get() == 1 || state.window.Size().Get().Width < 640
					switch state.activeSection.Get() {
					case "Blocks":
						if isPhone {
							return "Live block · iPhone 18 Pro Max"
						}
						return "Live block · sample data"
					case "Screens":
						if isPhone {
							return "Live screen · iPhone 18 Pro Max"
						}
						return "Live screen · desktop size"
					default:
						if isPhone {
							return "Live · iPhone 18 Pro Max"
						}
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
