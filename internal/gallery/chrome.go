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

func renderTopBar(state *galleryState) {
	tokens := kit.CurrentTokens()
	winSize := ui.Current().Size()
	isCompact := func() bool { return winSize.Get().Width < 780 }
	isNarrowBar := func() bool { return winSize.Get().Width < 900 }

	navTab := func(section, label string) {
		active := func() bool { return state.activeSection.Get() == section }
		ui.ButtonBase().Role(ui.RoleTab).Label(label).Selected(active).
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
				s.Height(52), s.MinHeight(52), s.Padding(0, 6), s.NoShrink(true),
				s.BorderWidth(0, 0, 2, 0), s.Cursor(s.CursorPointer),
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
					s.TextColor(t.TextSecondary),
					s.FontWeight(kit.TypeScale.BodyWeight),
					s.BorderColor(s.Transparent),
					s.Hover(s.TextColor(t.Foreground)),
				)
			})).
			OnClick(func() {
				state.activeSection.Set(section)
			}).
			Children(func() {
				ui.Text(label).BaseStyle(s.FontSize(kit.TypeScale.SM), s.NoWrap(true))
			})
	}

	kit.TitleBar(kit.TitleBarOptions{
		Label:     "Gallery navigation",
		MinHeight: 52,
		Leading: func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).
				Hidden(func() bool { return state.activeSection.Get() != "Components" }).
				Children(func() {
					kit.SidebarToggle(state.sidebarCollapsed, "Toggle sidebar", kit.Override{
						Style: []s.Attr{s.Size(34), s.MinHeight(34), s.Radius(10), s.AlignSelf(s.Center)},
					})
				})

			ui.ButtonBase().Role(ui.RoleButton).Label("mygoui Home").
				BaseStyle(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
					s.MinHeight(34), s.Padding(0, 8, 0, 4), s.Radius(10),
					s.NoShrink(true), s.Cursor(s.CursorPointer),
				).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.TextColor(t.Foreground), s.Hover(s.Background(t.SurfaceMuted)))
				})).
				OnClick(func() {
					state.activeSection.Set("Components")
					state.selectPage("TreeTable")
				}).
				Children(func() {
					ui.Icon(lucide.Layers()).BaseStyle(s.Size(17), s.NoShrink(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground })).AccessHidden(true)
					ui.Text("mygoui").BaseStyle(
						s.FontSize(15), s.FontWeight(kit.TypeScale.LabelWeight),
						s.LetterSpacing(-0.3), s.NoWrap(true),
					)
				})

			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true)).
				Style(s.Dynamic(func() s.Attr {
					if isNarrowBar() {
						return s.Of(s.Gap(8), s.Margin(0, 0, 0, 4))
					}
					return s.Of(s.Gap(16), s.Margin(0, 0, 0, 10))
				})).
				Children(func() {
					navTab("Components", "Components")
					navTab("Blocks", "Blocks")
					navTab("Icons", "Icons")
				})
		},
		Trailing: func() {
			// uiarc-style Search trigger: [🔍 Search    ⌘K]
			searchBtn := ui.ButtonBase().Role(ui.RoleButton).Label("Search").
				BaseStyle(
					s.Direction(s.Horizontal), s.Align(s.Center),
					s.Height(34), s.MinHeight(34), s.Padding(0, 8, 0, 10), s.Gap(8),
					s.Radius(10), s.BorderWidth(1), s.AlignSelf(s.Center),
					s.NoShrink(true), s.Cursor(s.CursorPointer),
				).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					w := float32(200)
					if isCompact() {
						w = 104
					} else if isNarrowBar() {
						w = 148
					}
					bg := t.Surface
					if t.Dark {
						bg = t.SurfaceMuted
					}
					return s.Of(
						s.Width(w),
						s.Background(bg),
						s.BorderColor(t.Border),
						s.TextColor(t.TextMuted),
						s.Hover(s.BorderColor(t.BorderStrong), s.TextColor(t.TextSecondary)),
					)
				})).
				OnClick(func() {
					state.palette.Open.Set(true)
				}).
				Children(func() {
					ui.Icon(lucide.Search()).BaseStyle(s.Size(14), s.NoShrink(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted })).AccessHidden(true)
					ui.Text("Search").BaseStyle(s.FontSize(13), s.NoWrap(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Spacer()
					ui.Row().BaseStyle(s.Align(s.Center), s.NoShrink(true)).
						Hidden(isCompact).
						Children(func() {
							kit.KbdSubtle(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})
						})
				})
			_ = searchBtn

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
					if isCompact() {
						pad = s.Padding(0)
						gap = s.Gap(0)
					}
					w := s.Width(s.Auto)
					if isCompact() {
						w = s.Width(34)
					}
					return s.Of(
						w, pad, gap,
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
				},
			})
		},
	})
}

func renderAppearancePopover(anchor ui.Element, state *galleryState) {
	tokens := kit.CurrentTokens()
	app := state.appearance

	traySegment := func(label string, active func() bool, leading func() *ui.SVG, onClick func()) {
		ui.ButtonBase().Role(ui.RoleRadio).Label(label).Checked(active).
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
				s.Grow(1), s.Basis(0), s.MinHeight(30), s.Height(30), s.Padding(0, 10), s.Gap(6),
				s.Radius(10), s.BorderWidth(1), s.Cursor(s.CursorPointer),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if active() {
					return s.Of(
						s.Background(t.Surface),
						s.BorderColor(t.Border),
						s.TextColor(t.Foreground),
						s.FontWeight(kit.TypeScale.LabelWeight),
						t.Shadows.RestingAttr(),
					)
				}
				return s.Of(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(t.TextSecondary),
					s.FontWeight(kit.TypeScale.BodyWeight),
					s.Hover(s.TextColor(t.Foreground)),
				)
			})).
			OnClick(onClick).
			Children(func() {
				if leading != nil {
					ui.Icon(leading()).BaseStyle(s.Size(14), s.NoShrink(true)).AccessHidden(true)
				}
				ui.Text(label).BaseStyle(s.FontSize(12), s.NoWrap(true))
			})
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
			ui.Row().
				BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Padding(3), s.Gap(2), s.Radius(13), s.BorderWidth(1)).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
				})).
				Children(func() {
					traySegment("Light", func() bool { return !app.Dark.Get() }, lucide.Sun, func() { app.Dark.Set(false) })
					traySegment("Dark", func() bool { return app.Dark.Get() }, lucide.Moon, func() { app.Dark.Set(true) })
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
			ui.Row().
				BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Padding(3), s.Gap(2), s.Radius(13), s.BorderWidth(1)).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
				})).
				Children(func() {
					for _, d := range densities {
						entry := d
						traySegment(entry.label, func() bool { return app.Spacing.Get() == entry.value }, nil, func() {
							app.Spacing.Set(entry.value)
						})
					}
				})
		})

		// Reveal Transition
		ui.Column().BaseStyle(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("Theme transition").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Wrap(true)).Children(func() {
				for i, name := range revealNames {
					r := kit.Reveal(i)
					active := func() bool { return app.Reveal.Get() == r }
					ui.ButtonBase().Role(ui.RoleRadio).Label(name).Checked(active).
						BaseStyle(
							s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(999),
							s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
						).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							if active() {
								return s.Of(s.Background(t.Foreground), s.BorderColor(t.Foreground), s.TextColor(t.Background))
							}
							return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border), s.TextColor(t.TextSecondary), s.Hover(s.TextColor(t.Foreground)))
						})).
						OnClick(func() { app.Reveal.Set(r) }).
						Children(func() {
							ui.Text(name).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight))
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
	tokens := kit.CurrentTokens()

	filterPill := func(name string) {
		active := func() bool { return state.sidebarFilter.Get() == name }
		ui.ButtonBase().Role(ui.RoleRadio).Label("Filter "+name).Checked(active).
			BaseStyle(
				s.MinHeight(24), s.Height(24), s.Padding(0, 10), s.Radius(999),
				s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if active() {
					return s.Of(
						s.Background(t.Foreground),
						s.BorderColor(t.Foreground),
						s.TextColor(t.Background),
					)
				}
				return s.Of(
					s.Background(t.SurfaceMuted),
					s.BorderColor(t.Border),
					s.TextColor(t.TextSecondary),
					s.Hover(s.TextColor(t.Foreground), s.BorderColor(t.BorderStrong)),
				)
			})).
			OnClick(func() { state.sidebarFilter.Set(name) }).
			Children(func() {
				ui.Text(name).BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight))
			})
	}

	kit.SidebarWith(state.activePage, "Components directory", kit.SidebarOptions{
		Borderless: borderless,
		FadeEdges:  true,
		Style:      []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
		Header: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(12, 12, 8, 12), s.Gap(8)).Children(func() {
				kit.SearchInput(state.sidebarQuery, kit.InputOptions{
					Label:       "Filter components",
					Placeholder: "Name or use case",
					Style:       []s.Attr{s.MinHeight(34), s.Height(34)},
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
					filterPill("All")
					filterPill("Core")
					filterPill("New")
					ui.Spacer()
					ui.Text(func() string {
						q := state.sidebarQuery.Get()
						f := state.sidebarFilter.Get()
						total := 0
						for _, cat := range state.catalog.Categories {
							total += len(visiblePagesInCategory(cat, q, f))
						}
						return fmt.Sprintf("%d", total)
					}).BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})
			})
		},
		Footer: func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(10, 14), s.Gap(8)).Children(func() {
				ui.Text("v0.5.0 · MyGo beta.13").BaseStyle(s.FontSize(11), s.SingleLine(true), s.MinWidth(0)).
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
		for _, cat := range state.catalog.Categories {
			c := cat
			openSig := state.sectionOpen[c.ID]
			// Always show sections that have visible items; hide empty sections during filtering.
			hasVisible := func() bool {
				return len(visiblePagesInCategory(c, state.sidebarQuery.Get(), state.sidebarFilter.Get())) > 0
			}
			sec := kit.SidebarSectionWith(c.Title, kit.SidebarSectionOptions{
				Open: openSig,
				CountFunc: func() string {
					return fmt.Sprintf("%d", len(visiblePagesInCategory(c, state.sidebarQuery.Get(), state.sidebarFilter.Get())))
				},
			}, func() {
				for _, page := range c.Pages {
					p := page
					var itemOpts kit.SidebarItemOptions
					if p.Tag == "New" {
						itemOpts.Trailing = func() {
							kit.BadgeWith("New", kit.BadgeOptions{Tone: kit.BadgeSky, Pill: true})
						}
					}
					kit.SidebarItem(p.ID, p.Title, itemOpts).Hidden(func() bool {
						return !p.matches(state.sidebarQuery.Get(), state.sidebarFilter.Get())
					})
				}
			})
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
				{ID: "action:blocks", Title: "Open Blocks showcase", Keywords: "blocks masterdetail settingsshell statcard"},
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
	blockItems := make([]command.Item, 0, len(state.catalog.Blocks))
	for _, b := range state.catalog.Blocks {
		blockItems = append(blockItems, command.Item{
			ID:       "block:" + b.ID,
			Title:    b.Title,
			Keywords: "blocks " + b.Keywords,
		})
	}
	groups = append(groups, kit.CommandGroup{Label: "Blocks", Items: blockItems})

	kit.CommandPalette(state.palette, kit.GroupCommands(groups...), func(id string) {
		switch {
		case id == "action:theme":
			state.appearance.Dark.Set(!state.appearance.Dark.Peek())
		case id == "action:neutral":
			state.appearance.Accent.Set(kit.Neutral)
		case id == "action:blocks":
			state.activeSection.Set("Blocks")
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
			state.activeSection.Set("Blocks")
		case strings.HasPrefix(id, "page:"):
			pageID := strings.TrimPrefix(id, "page:")
			state.sidebarQuery.Set("")
			state.sidebarFilter.Set("All")
			state.activeSection.Set("Components")
			state.selectPage(pageID)
		}
	})
}
