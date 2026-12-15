package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

var (
	densities = []struct {
		label string
		value float32
	}{
		{"Compact", 3.5},
		{"Regular", 4},
		{"Relaxed", 4.5},
	}
	revealNames = []string{"Crossfade", "Eclipse", "Split", "Rise"}
)

var mygoUIMarkSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 28 24"><rect x="2.2" y="7.8" width="4.2" height="12.4" rx="2.1" transform="rotate(-10 4.3 14)" fill="#5FA8D3"/><rect x="7.1" y="4.2" width="4.2" height="15.4" rx="2.1" transform="rotate(-4 9.2 11.9)" fill="#EE7B8B"/><rect x="11.9" y="2.4" width="4.2" height="17.2" rx="2.1" transform="rotate(2 14 11)" fill="#D4A64A"/><rect x="16.7" y="4.6" width="4.2" height="15.0" rx="2.1" transform="rotate(6 18.8 12.1)" fill="#52B256"/><rect x="21.5" y="7.6" width="4.2" height="12.4" rx="2.1" transform="rotate(11 23.6 13.8)" fill="#8A86C0"/></svg>`))

var githubMarkSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="currentColor" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0 1 12 6.844a9.59 9.59 0 0 1 2.504.337c1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.02 10.02 0 0 0 22 12.017C22 6.484 17.522 2 12 2Z"/></svg>`))

const mygoGitHubURL = "https://github.com/Cyenoch/mygoui"

func renderMyGoUIBrandMark(tokens func() kit.Tokens) {
	ui.Image(mygoUIMarkSVG).BaseStyle(s.Width(22), s.Height(19), s.NoShrink(true)).AccessHidden(true)
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
		ui.Text("MyGo").BaseStyle(
			s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight),
			s.LetterSpacing(-0.35), s.NoWrap(true),
		).Style(s.When(phone, s.FontSize(14))).Style(s.TextColor(func() s.Color { return tokens().Foreground }))
		ui.Box().
			BaseStyle(
				s.Padding(1, 5), s.Radius(6), s.BorderWidth(1),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				bg := s.Hex("#5FA8D3").Alpha(0.14)
				border := s.Hex("#8A86C0").Alpha(0.45)
				ink := s.Hex("#3B6E9C")
				if t.Dark {
					bg = s.Hex("#5FA8D3").Alpha(0.20)
					border = s.Hex("#8A86C0").Alpha(0.55)
					ink = s.Hex("#8FD0F4")
				}
				return s.Of(s.Background(bg), s.BorderColor(border), s.TextColor(ink))
			})).
			Children(func() {
				ui.Text("UI").BaseStyle(s.FontSize(10), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(0.2), s.NoWrap(true))
			})
	})
}

func renderTabs(state *galleryState) {
	tokens := kit.CurrentTokens()
	for _, section := range []string{"Components", "Blocks", "Screens", "Icons"} {
		active := func() bool { return state.activeSection.Get() == section }
		ui.ButtonBase().Role(ui.RoleTab).Label(section).Selected(active).
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
				s.Height(52), s.MinHeight(52), s.Padding(0, 6), s.NoShrink(true),
				s.BorderWidth(0, 0, 2, 0), s.Cursor(s.CursorPointer),
				s.FontWeight(kit.TypeScale.LabelWeight),
			).Style(s.When(phone, s.Height(36), s.MinHeight(36), s.Padding(0, 3))).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if active() {
					return s.Of(
						s.TextColor(t.Foreground),
						s.BorderColor(t.Foreground),
					)
				}
				return s.Of(
					s.TextColor(t.TextSecondary),
					s.BorderColor(s.Transparent),
					s.Hover(s.TextColor(t.Foreground)),
				)
			})).
			OnClick(func() {
				switch section {
				case "Blocks":
					state.activeBlock.Set("")
				case "Screens":
					state.activeScreen.Set("")
				}
				state.activeSection.Set(section)
				state.compactDrawer.Set(false)
			}).
			Children(func() {
				ui.Text(section).BaseStyle(s.FontSize(kit.TypeScale.SM), s.NoWrap(true)).Style(s.When(phone, s.FontSize(12)))
			})
	}
}

func renderMobileTabs(state *galleryState) {
	tokens := kit.CurrentTokens()
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Padding(0, 8), s.Justify(s.SpaceBetween), s.NoShrink(true), s.BorderWidth(0, 0, 1, 0)).
		Style(s.BorderColor(func() s.Color { return tokens().Border })).
		Children(func() { renderTabs(state) })
}

func renderTopBar(state *galleryState) {
	tokens := kit.CurrentTokens()
	winSize := ui.Current().Size()
	isCompact := func() bool { return winSize.Get().Width < 780 }
	isNarrowBar := func() bool { return winSize.Get().Width < 900 }

	sidebarVisuallyClosed := func() bool {
		if isCompact() {
			return !state.compactDrawer.Get()
		}
		return state.sidebarCollapsed.Get()
	}

	kit.TitleBar(kit.TitleBarOptions{
		Label:     "Gallery navigation",
		Style:     []s.Attr{s.When(phone, s.Padding(0, 8), s.Gap(4))},
		MinHeight: 52,
		Leading: func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).
				Style(s.When(phone, s.Gap(4))).
				Hidden(func() bool { return state.activeSection.Get() == "Icons" }).
				Children(func() {
					kit.Button("Toggle sidebar", kit.ButtonOptions{
						Variant: kit.Ghost,
						Size:    kit.Small,
						Override: kit.Override{
							Content: kit.Slot{
								Render: func() ui.Element {
									return ui.Icon(func() *ui.SVG {
										if phone() {
											return lucide.Menu()
										}
										if sidebarVisuallyClosed() {
											return lucide.PanelLeftOpen()
										}
										return lucide.PanelLeftClose()
									}).BaseStyle(s.Size(16), s.NoShrink(true))
								},
							},
							Style: []s.Attr{
								s.Size(34), s.MinHeight(34), s.Padding(0), s.Radius(10), s.AlignSelf(s.Center),
								s.When(phone, s.Size(30), s.MinHeight(30)),
							},
						},
					}).OnClick(func() {
						if isCompact() {
							state.compactDrawer.Set(!state.compactDrawer.Peek())
							return
						}
						state.sidebarCollapsed.Set(!state.sidebarCollapsed.Peek())
					})
				})

			ui.ButtonBase().Role(ui.RoleButton).Label("MyGo UI Home").
				BaseStyle(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7),
					s.MinHeight(34), s.Padding(0, 8, 0, 4), s.Radius(10),
					s.NoShrink(true), s.Cursor(s.CursorPointer),
				).
				Style(s.When(phone, s.Gap(5), s.Padding(0, 4, 0, 2), s.MinHeight(30))).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.TextColor(t.Foreground), s.Hover(s.Background(t.SurfaceMuted)))
				})).
				OnClick(func() {
					state.sidebarQuery.Set("")
					state.activeSection.Set("Components")
					state.selectPage("TreeTable")
				}).
				Children(func() {
					renderMyGoUIBrandMark(tokens)
				})

			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true)).
				Style(s.Dynamic(func() s.Attr {
					if isCompact() {
						return s.Of(s.Gap(4), s.Margin(0, 0, 0, 2))
					}
					if isNarrowBar() {
						return s.Of(s.Gap(8), s.Margin(0, 0, 0, 4))
					}
					return s.Of(s.Gap(16), s.Margin(0, 0, 0, 10))
				})).
				Children(func() {
					renderTabs(state)
				}).Hidden(phone)
		},
		Trailing: func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).
				Style(s.When(phone, s.Gap(4))).
				Children(func() {
					// Search trigger: [🔍 Search    ⌘K]
					ui.ButtonBase().Role(ui.RoleButton).Label("Search").
						BaseStyle(
							s.Direction(s.Horizontal), s.Align(s.Center),
							s.Height(34), s.MinHeight(34), s.Padding(0, 8, 0, 10), s.Gap(8),
							s.Radius(10), s.BorderWidth(1), s.AlignSelf(s.Center),
							s.NoShrink(true), s.Cursor(s.CursorPointer),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							w := float32(200)
							h := float32(34)
							pad := s.Padding(0, 8, 0, 10)
							if phone() {
								w, h = 30, 30
								pad = s.Padding(0)
							} else if isCompact() {
								w = 84
							} else if isNarrowBar() {
								w = 148
							}
							bg := t.Surface
							if t.Dark {
								bg = t.SurfaceMuted
							}
							attrs := []s.Attr{
								s.Width(w), s.Height(h), s.MinHeight(h), pad,
								s.Background(bg),
								s.BorderColor(t.Border),
								s.TextColor(t.TextMuted),
								s.Hover(s.BorderColor(t.BorderStrong), s.TextColor(t.TextSecondary)),
							}
							if phone() {
								attrs = append(attrs, s.Justify(s.Center), s.Gap(0))
							}
							return s.Of(attrs...)
						})).
						OnClick(func() {
							state.palette.Open.Set(true)
						}).
						Children(func() {
							ui.Icon(lucide.Search()).BaseStyle(s.Size(14), s.NoShrink(true)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted })).AccessHidden(true)
							ui.Text("Search").Hidden(phone).BaseStyle(s.FontSize(13), s.NoWrap(true)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							ui.Spacer().Hidden(phone)
							ui.Row().BaseStyle(s.Align(s.Center), s.NoShrink(true)).
								Hidden(isCompact).
								Children(func() {
									kit.KbdSubtle(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})
								})
						})

					// Single Appearance Popover trigger
					appearanceBtn := ui.ButtonBase().Role(ui.RoleButton).Label("Appearance").
						BaseStyle(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
							s.Height(34), s.MinHeight(34), s.Radius(10), s.BorderWidth(1),
							s.AlignSelf(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							pad := s.Padding(0, 11)
							gap := s.Gap(7)
							w := s.Width(s.Auto)
							h := float32(34)
							if phone() {
								h = 30
								w = s.Width(30)
								pad = s.Padding(0)
								gap = s.Gap(0)
							} else if isCompact() {
								w = s.Width(34)
								pad = s.Padding(0)
								gap = s.Gap(0)
							}
							return s.Of(
								w, s.Height(h), s.MinHeight(h), pad, gap,
								s.Background(t.Surface),
								s.BorderColor(t.Border),
								s.TextColor(t.Foreground),
								s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
							)
						})).
						OnClick(func() {
							state.appearanceOpen.Set(!state.appearanceOpen.Peek())
						}).
						Children(func() {
							ui.Icon(lucide.SlidersHorizontal()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true)
							ui.Text("Appearance").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight), s.NoWrap(true)).
								Hidden(isCompact)
						})

					renderAppearancePopover(appearanceBtn, state)

					kit.ThemeSwitch(state.appearance, kit.Override{
						Style: []s.Attr{
							s.Size(34), s.MinHeight(34), s.Radius(10), s.AlignSelf(s.Center),
							s.When(phone, s.Size(30), s.MinHeight(30)),
						},
					})

					githubBtn := ui.ButtonBase().Role(ui.RoleButton).Label("GitHub").
						BaseStyle(
							s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
							s.Size(34), s.MinHeight(34), s.Radius(10), s.BorderWidth(1),
							s.AlignSelf(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
						).
						Style(s.When(phone, s.Size(30), s.MinHeight(30))).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(
								s.Background(t.Surface),
								s.BorderColor(t.Border),
								s.TextColor(t.Foreground),
								s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
							)
						})).
						OnClick(func() {
							ui.Current().OpenURL(mygoGitHubURL)
						}).
						Children(func() {
							ui.Icon(githubMarkSVG).BaseStyle(s.Size(15), s.NoShrink(true)).AccessHidden(true)
						})
					kit.Tooltip(githubBtn, "GitHub", kit.Override{})
				})
		},
	})
	ui.Show(phone, func() { renderMobileTabs(state) })
}

func renderAppearancePopover(anchor ui.Element, state *galleryState) {
	tokens := kit.CurrentTokens()
	app := state.appearance

	boolToMode := func(dark bool) int {
		if dark {
			return 1
		}
		return 0
	}
	spacingToIdx := func(sp float32) int {
		for i, d := range densities {
			if d.value == sp {
				return i
			}
		}
		return 1
	}

	modeIdx := ui.NewSignal(boolToMode(app.Dark.Peek()))
	ui.Watch(app.Dark.Get, func(dark, _ bool) {
		want := boolToMode(dark)
		if modeIdx.Peek() != want {
			modeIdx.Set(want)
		}
	})
	ui.Watch(modeIdx.Get, func(idx, _ int) {
		want := idx == 1
		if app.Dark.Peek() != want {
			app.Dark.Set(want)
		}
	})

	densityIdx := ui.NewSignal(spacingToIdx(app.Spacing.Peek()))
	ui.Watch(app.Spacing.Get, func(sp, _ float32) {
		want := spacingToIdx(sp)
		if densityIdx.Peek() != want {
			densityIdx.Set(want)
		}
	})
	ui.Watch(densityIdx.Get, func(idx, _ int) {
		if idx >= 0 && idx < len(densities) {
			want := densities[idx].value
			if app.Spacing.Peek() != want {
				app.Spacing.Set(want)
			}
		}
	})

	compactSegmentStyle := []s.Attr{
		s.Grow(1), s.Basis(0), s.MinHeight(30), s.Height(30), s.Padding(0, 10), s.Radius(10),
		s.FontSize(12),
	}

	kit.Popover(anchor, state.appearanceOpen, kit.PopoverOptions{
		Placement: ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6},
		Style:     []s.Attr{s.Width(300), s.Padding(16), s.Gap(14)},
	}, func() {
		// Header
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
			ui.Text("Appearance").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			kit.Button("Reset", kit.ButtonOptions{
				Variant: kit.Ghost,
				Size:    kit.Small,
				Override: kit.Override{
					Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8)},
				},
			}).Label("Reset appearance").OnClick(func() {
				app.Accent.Set(kit.Neutral)
				app.Spacing.Set(4)
				app.Reveal.Set(kit.Crossfade)
				app.ReduceMotion.Set(false)
			})
		})

		kit.Separator()

		// Theme Mode
		ui.Column().BaseStyle(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("Theme").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			kit.SegmentedControl(modeIdx, kit.Choices{
				Label: "Theme mode",
				Style: []s.Attr{s.Width(s.Fill), s.Radius(13)},
				Items: []kit.Choice{
					{Label: "Light", Override: kit.Override{
						Leading: func() { ui.Icon(lucide.Sun()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true) },
						Style:   compactSegmentStyle,
					}},
					{Label: "Dark", Override: kit.Override{
						Leading: func() { ui.Icon(lucide.Moon()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true) },
						Style:   compactSegmentStyle,
					}},
				},
			})
		})

		// Accent 8-dot grid
		ui.Column().BaseStyle(s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
				ui.Text("Accent").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Text(func() string { return app.Accent.Get().String() }).
					BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				for accent := kit.Neutral; accent <= kit.Rose; accent++ {
					a := accent
					selected := func() bool { return app.Accent.Get() == a }
					ui.ButtonBase().Role(ui.RoleRadio).Label(a.String()).Checked(selected).
						BaseStyle(
							s.Size(26), s.Radius(999), s.Align(s.Center), s.Justify(s.Center),
							s.BorderWidth(2), s.Cursor(s.CursorPointer),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							p := kit.Palette(t.Dark, a)
							fill := p.Control.On
							border := s.Transparent
							if selected() {
								border = t.Foreground
							}
							return s.Of(
								s.Background(fill),
								s.BorderColor(border),
								s.Hover(s.Scale(1.08)),
							)
						})).
						OnClick(func() { app.Accent.Set(a) }).
						Children(func() {
							ui.Show(selected, func() {
								ui.Icon(lucide.Check()).BaseStyle(s.Size(13), s.NoShrink(true)).
									Style(s.TextColor(func() s.Color {
										p := kit.Palette(tokens().Dark, a)
										return p.Control.Glyph
									})).AccessHidden(true)
							})
						})
				}
			})
		})

		// Density
		ui.Column().BaseStyle(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("Density").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			densityItems := make([]kit.Choice, len(densities))
			for i, d := range densities {
				densityItems[i] = kit.Choice{
					Label:    d.label,
					Override: kit.Override{Style: compactSegmentStyle},
				}
			}
			kit.SegmentedControl(densityIdx, kit.Choices{
				Label: "Density",
				Style: []s.Attr{s.Width(s.Fill), s.Radius(13)},
				Items: densityItems,
			})
		})

		// Reveal Transition
		ui.Column().BaseStyle(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("Theme transition").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Wrap(true)).Children(func() {
				for i, name := range revealNames {
					r := kit.Reveal(i)
					renderPillOption(pillOption{
						Label:     name,
						IdleMuted: true,
						Active:    func() bool { return app.Reveal.Get() == r },
						OnClick:   func() { app.Reveal.Set(r) },
					})
				}
			})
		})

		kit.Separator()

		// Reduce motion
		kit.Switch(app.ReduceMotion, "Reduce motion", kit.CheckOptions{})
	})
}

func renderSidebar(state *galleryState, borderless bool) {
	if !borderless {
		clear(state.sidebarSectionEl)
	}
	ui.Show(func() bool { return state.activeSection.Get() == "Components" }, func() {
		renderCatalogSidebar(state, state.catalog.Categories, state.activePage, state.sidebarQuery, "Components directory", "Filter components", false, borderless)
	})
	ui.Show(func() bool { return state.activeSection.Get() == "Blocks" }, func() {
		renderCatalogSidebar(state, state.catalog.BlockCategories, state.activeBlock, state.blockQuery, "Blocks directory", "Filter blocks", true, borderless)
	})
	ui.Show(func() bool { return state.activeSection.Get() == "Screens" }, func() {
		renderCatalogSidebar(state, state.catalog.ScreenCategories, state.activeScreen, state.screenQuery, "Screens directory", "Filter screens", true, borderless)
	})

}

func renderCatalogSidebar(
	state *galleryState,
	cats []*categorySpec,
	selected *ui.Signal[string],
	query *ui.Signal[string],
	ariaLabel string,
	placeholder string,
	hasOverview bool,
	borderless bool,
) ui.Element {
	tokens := kit.CurrentTokens()
	return kit.SidebarWith(selected, ariaLabel, kit.SidebarOptions{
		Borderless: borderless,
		FadeEdges:  true,
		Style:      []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
		Header: func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Padding(12, 12, 8, 12), s.Gap(8)).Children(func() {
				kit.SearchInput(query, kit.InputOptions{
					Label:       placeholder,
					Placeholder: placeholder,
					Style:       []s.Attr{s.Grow(1), s.MinWidth(0), s.MinHeight(34), s.Height(34)},
				})
				ui.Text(func() string {
					q := query.Get()
					total := 0
					for _, cat := range cats {
						total += len(visiblePagesInCategory(cat, q))
					}
					return fmt.Sprintf("%d", total)
				}).BaseStyle(s.FontSize(11), s.FontFeatures("tnum"), s.NoShrink(true)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			})
		},
		Footer: func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(10, 14), s.Gap(8)).Children(func() {
				ui.Text("v0.5.11 · MyGo beta.13").BaseStyle(s.FontSize(11), s.SingleLine(true), s.MinWidth(0)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Show(func() bool { return state.zoomPct() != 100 }, func() {
					ui.ButtonBase().Label("Reset zoom").
						BaseStyle(s.Padding(2, 6), s.Radius(6), s.Cursor(s.CursorPointer)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.SurfaceMuted), s.TextColor(t.TextSecondary), s.Hover(s.TextColor(t.Foreground)))
						})).
						OnClick(func() { state.setZoom(1) }).
						Children(func() {
							ui.Text(func() string { return fmt.Sprintf("%d%%", state.zoomPct()) }).
								BaseStyle(s.FontSize(11), s.FontFeatures("tnum"))
						})
				})
			})
		},
	}, func() {
		if hasOverview {
			// Overview shortcut row at top of Blocks/Screens directory (10px inset via SidebarItem).
			kit.SidebarItem("", "Overview", kit.SidebarItemOptions{}).Hidden(func() bool {
				return strings.TrimSpace(query.Get()) != ""
			})
		}
		for _, cat := range cats {
			c := cat
			openSig := state.sectionOpen[c.ID]
			// Always show sections that have visible items; hide empty sections during filtering.
			hasVisible := func() bool {
				return len(visiblePagesInCategory(c, query.Get())) > 0
			}
			sec := kit.SidebarSectionWith(c.Title, kit.SidebarSectionOptions{
				Open: openSig,
				CountFunc: func() string {
					return fmt.Sprintf("%d", len(visiblePagesInCategory(c, query.Get())))
				},
			}, func() {
				for _, page := range c.Pages {
					p := page
					kit.SidebarItem(p.ID, p.Title, kit.SidebarItemOptions{}).Hidden(func() bool {
						return !p.matches(query.Get())
					})
				}
			})
			if !borderless {
				state.sidebarSectionEl[c.ID] = sec
			}
			sec.Hidden(func() bool { return !hasVisible() })
		}
	})
}

func renderInspector(state *galleryState) {
	tokens := kit.CurrentTokens()
	window := ui.Current()

	scrollAnim := func() []ui.Animation {
		if state.appearance.ReduceMotion.Peek() || ui.Untrack(window.Preferences).ReduceMotion {
			return nil
		}
		return []ui.Animation{{Duration: kit.MotionTokens().Duration.Standard, Ease: kit.MotionTokens().Ease.Standard}}
	}

	ui.Column().
		BaseStyle(
			s.Width(188), s.MinWidth(188), s.MaxWidth(188), s.Height(s.Fill),
			s.NoShrink(true), s.Padding(28, 18, 24, 8), s.Gap(14),
		).
		Children(func() {
			ui.Text("On this page").
				BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().Foreground }))

			ui.Column().
				BaseStyle(s.Width(s.Fill), s.BorderWidth(0, 0, 0, 1)).
				Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().Border) })).
				Children(func() {
					for _, sec := range standardSections {
						entry := sec
						active := func() bool { return state.activeAnchor.Get() == entry.ID }
						ui.ButtonBase().Role(ui.RoleLink).Label(entry.Title).
							BaseStyle(
								s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill),
								s.Padding(5, 8, 5, 12), s.Margin(0, 0, 0, -1),
								s.BorderWidth(0, 0, 0, 2), s.Cursor(s.CursorPointer),
							).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								if active() {
									return s.Of(
										s.BorderColor(t.Foreground),
										s.TextColor(t.Foreground),
										s.FontWeight(kit.TypeScale.LabelWeight),
									)
								}
								return s.Of(
									s.BorderColor(s.Transparent),
									s.TextColor(t.TextMuted),
									s.FontWeight(kit.TypeScale.BodyWeight),
									s.Hover(s.TextColor(t.Foreground)),
								)
							})).
							OnClick(func() {
								state.activeAnchor.Set(entry.ID)
								el := state.sectionEls[entry.ID]
								if el.Valid() && state.scrollHost.Valid() {
									_, ey := el.LocalToWindow(0, 0)
									_, sy := state.scrollHost.LocalToWindow(0, 0)
									targetY := max(0, state.scrollState.Y()+(ey-sy)-20)
									state.scrollState.ScrollTo(0, targetY, scrollAnim()...)
								}
							}).
							Children(func() {
								ui.Text(entry.Title).BaseStyle(s.FontSize(13), s.SingleLine(true))
							}).
							Hidden(func() bool {
								var active *docPage
								switch state.activeSection.Get() {
								case "Blocks":
									active = state.catalog.findBlock(state.activeBlock.Get())
								case "Screens":
									active = state.catalog.findScreen(state.activeScreen.Get())
								default:
									active = state.catalog.find(state.activePage.Get())
								}
								return !active.hasSection(entry.ID)
							})
					}
				})

			kit.Separator()

			ui.ButtonBase().Role(ui.RoleButton).Label("Back to top").
				BaseStyle(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6),
					s.Padding(4, 2), s.Cursor(s.CursorPointer),
				).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.TextColor(t.TextMuted), s.Hover(s.TextColor(t.Foreground)))
				})).
				OnClick(func() {
					state.activeAnchor.Set("preview")
					state.scrollState.ScrollTo(0, 0, scrollAnim()...)
				}).
				Children(func() {
					ui.Text("Back to top").BaseStyle(s.FontSize(12))
					ui.Icon(lucide.ArrowUp()).BaseStyle(s.Size(13), s.NoShrink(true)).AccessHidden(true)
				})
		})
}

func renderCommandPalette(state *galleryState) {
	groups := []kit.CommandGroup{
		{
			Label: "Actions",
			Items: []command.Item{
				{ID: "action:theme", Title: "Toggle Light / Dark mode", Keywords: "theme dark light appearance"},
				{ID: "action:neutral", Title: "Reset accent to Neutral", Keywords: "accent neutral default"},
				{ID: "action:blocks", Title: "Open Blocks showcase", Keywords: "blocks kpi drilldown uptime metric account billing waterfall team settings auth copilot deployments webhooks desktop shell notifications"},
				{ID: "action:screens", Title: "Open Screens showcase", Keywords: "screens full app desktop dashboard market terminal trading kanban project overview ai workbench settings"},
				{ID: "action:icons", Title: "Browse Lucide Icons", Keywords: "icons lucide svg catalog"},
				{ID: "action:sidebar", Title: "Toggle component sidebar", Keywords: "sidebar collapse drawer"},
				{ID: "action:zoom-in", Title: "Zoom In (Cmd+=)", Keywords: "zoom scale larger"},
				{ID: "action:zoom-out", Title: "Zoom Out (Cmd+-)", Keywords: "zoom scale smaller"},
				{ID: "action:zoom-reset", Title: "Reset Zoom to 100% (Cmd+0)", Keywords: "zoom reset 100"},
			},
		},
	}

	// Accent presets
	accentItems := make([]command.Item, 0, 8)
	for accent := kit.Neutral; accent <= kit.Rose; accent++ {
		accentItems = append(accentItems, command.Item{
			ID:       fmt.Sprintf("accent:%d", accent),
			Title:    "Accent: " + accent.String(),
			Keywords: "theme color accent " + strings.ToLower(accent.String()),
		})
	}
	groups = append(groups, kit.CommandGroup{Label: "Accent", Items: accentItems})

	// All component categories
	for _, cat := range state.catalog.Categories {
		items := make([]command.Item, 0, len(cat.Pages))
		for _, p := range cat.Pages {
			items = append(items, command.Item{
				ID:       "page:" + p.ID,
				Title:    p.Title,
				Keywords: strings.ToLower(p.Category + " " + p.Summary + " " + p.Keywords),
			})
		}
		groups = append(groups, kit.CommandGroup{Label: cat.Title, Items: items})
	}

	// Blocks
	blockItems := make([]command.Item, 0, len(state.catalog.AllBlocks))
	for _, b := range state.catalog.AllBlocks {
		blockItems = append(blockItems, command.Item{
			ID:       "block:" + b.ID,
			Title:    b.Title,
			Keywords: "blocks " + strings.ToLower(b.Category+" "+b.Summary+" "+b.Keywords),
		})
	}
	groups = append(groups, kit.CommandGroup{Label: "Blocks", Items: blockItems})

	// Screens
	screenItems := make([]command.Item, 0, len(state.catalog.AllScreens))
	for _, sc := range state.catalog.AllScreens {
		screenItems = append(screenItems, command.Item{
			ID:       "screen:" + sc.ID,
			Title:    sc.Title,
			Keywords: "screens " + strings.ToLower(sc.Category+" "+sc.Summary+" "+sc.Keywords),
		})
	}
	groups = append(groups, kit.CommandGroup{Label: "Screens", Items: screenItems})

	kit.CommandPalette(state.palette, kit.GroupCommands(groups...), func(id string) {
		switch {
		case id == "action:theme":
			state.appearance.Dark.Set(!state.appearance.Dark.Peek())
		case id == "action:neutral":
			state.appearance.Accent.Set(kit.Neutral)
		case id == "action:blocks":
			state.activeBlock.Set("")
			state.activeSection.Set("Blocks")
		case id == "action:screens":
			state.activeScreen.Set("")
			state.activeSection.Set("Screens")
		case id == "action:icons":
			state.activeSection.Set("Icons")
		case id == "action:sidebar":
			state.sidebarCollapsed.Set(!state.sidebarCollapsed.Peek())
		case id == "action:zoom-in":
			state.stepZoom(1)
		case id == "action:zoom-out":
			state.stepZoom(-1)
		case id == "action:zoom-reset":
			state.setZoom(1)
		case strings.HasPrefix(id, "accent:"):
			var idx int
			if _, err := fmt.Sscanf(id, "accent:%d", &idx); err == nil && idx >= int(kit.Neutral) && idx <= int(kit.Rose) {
				state.appearance.Accent.Set(kit.Accent(idx))
			}
		case strings.HasPrefix(id, "block:"):
			blockID := strings.TrimPrefix(id, "block:")
			state.blockQuery.Set("")
			state.activeSection.Set("Blocks")
			state.selectBlock(blockID)
		case strings.HasPrefix(id, "screen:"):
			screenID := strings.TrimPrefix(id, "screen:")
			state.screenQuery.Set("")
			state.activeSection.Set("Screens")
			state.selectScreen(screenID)
		case strings.HasPrefix(id, "page:"):
			pageID := strings.TrimPrefix(id, "page:")
			state.sidebarQuery.Set("")
			state.activeSection.Set("Components")
			state.selectPage(pageID)
		}
	})
}
