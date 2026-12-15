package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func buildScreenCategories() []*categorySpec {
	return []*categorySpec{
		{ID: "screen-dashboards", Title: "Dashboards", Open: true, Pages: dashboardScreens()},
		{ID: "screen-projects", Title: "Projects", Open: true, Pages: projectScreens()},
		{ID: "screen-calendars", Title: "Calendars", Open: true, Pages: calendarScreens()},
		{ID: "screen-inbox-support", Title: "Inbox & Support", Open: true, Pages: inboxSupportScreens()},
		{ID: "screen-people", Title: "People & Operations", Open: true, Pages: peopleScreens()},
		{ID: "screen-workspace", Title: "Workspace & AI", Open: true, Pages: workspaceScreens()},
		{ID: "screen-commerce", Title: "Commerce", Open: true, Pages: commerceScreens()},
	}
}

func screenWindowFrame(height float32, content func()) ui.Element {
	tokens := kit.CurrentTokens()
	return ui.Box().
		BaseStyle(s.Width(s.Fill), s.Height(height), s.Radius(14), s.BorderWidth(1), s.Overflow(s.Clip), s.MinWidth(0)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Background), s.BorderColor(t.Border))
		})).
		Children(content)
}

func screenEmbeddedSidebar(selected *ui.Signal[string], label string, header, footer, content func()) ui.Element {
	return kit.SidebarWith(selected, label, kit.SidebarOptions{
		Borderless: true,
		FadeEdges:  true,
		Header:     header,
		Footer:     footer,
		Style:      []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
	}, content)
}

func screenSidebarHeading(text string) {
	tokens := kit.CurrentTokens()
	ui.Text(text).
		BaseStyle(s.FontSize(11), s.FontWeight(kit.TypeScale.LabelWeight), s.Padding(10, 10, 4, 10)).
		Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
}

func renderScreensOverview(state *galleryState) {
	tokens := kit.CurrentTokens()

	ui.Column().
		BaseStyle(
			s.Width(s.Fill), s.MaxWidth(1020), s.AlignSelf(s.Center),
			s.Padding(28, 32, 64, 32), s.Gap(28), s.MinWidth(0),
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
			// Header matching Screens reference layout (breadcrumb + "Screens 6" + subtitle)
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10), s.MinWidth(0)).Children(func() {
				kit.Breadcrumb(
					[]string{"MyGo UI", "Screens"},
					"Screens overview breadcrumb",
					func(idx int) {
						if idx == 0 {
							state.sidebarQuery.Set("")
							state.activeSection.Set("Components")
							state.selectPage("TreeTable")
						}
					},
				)
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(10)).Children(func() {
					ui.Text("Screens").
						BaseStyle(s.FontSize(32), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(-0.9), s.LineHeight(1.15)).Style(s.When(compact, s.FontSize(26))).
						Style(s.TextColor(func() s.Color { return tokens().Foreground })).
						Role(ui.RoleHeading).Level(1)
					ui.Text(fmt.Sprintf("%d", len(state.catalog.AllScreens))).
						BaseStyle(s.FontSize(28), s.FontWeight(kit.TypeScale.BodyWeight), s.FontFeatures("tnum"), s.LineHeight(1.15)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				})
				ui.Text("Complete app views, from a trading desk to a kanban board, shown at a real desktop size. Built from MyGo UI components.").
					BaseStyle(s.FontSize(15), s.LineHeight(1.5), s.MaxWidth(680)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			})

			for _, cat := range state.catalog.ScreenCategories {
				c := cat
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14), s.MinWidth(0)).Children(func() {
					ui.Text(c.Title).
						BaseStyle(s.FontSize(18), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(-0.3)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground })).
						Role(ui.RoleHeading).Level(2)

					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(16), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
						for _, sc := range c.Pages {
							screen := sc
							ui.ButtonBase().Role(ui.RoleButton).Label(screen.Title).
								BaseStyle(
									s.Direction(s.Vertical), s.Align(s.Stretch),
									s.Grow(1), s.Basis(380), s.MinWidth(280),
									s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip),
									s.Cursor(s.CursorPointer),
									ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
								).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									return s.Of(
										s.Background(t.Surface),
										s.BorderColor(t.Border),
										s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)),
									)
								})).
								OnClick(func() {
									state.selectScreen(screen.ID)
								}).
								Children(func() {
									renderScreenThumbCanvas(screen.ID, tokens)

									ui.Column().
										BaseStyle(s.Width(s.Fill), s.Padding(14, 18, 16, 18), s.Gap(4), s.BorderWidth(1, 0, 0, 0)).
										Style(s.Dynamic(func() s.Attr {
											return s.BorderColor(tokens().BorderSubtle)
										})).
										Children(func() {
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
												ui.Text(screen.Title).BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight)).
													Style(s.TextColor(func() s.Color { return tokens().Foreground }))
												ui.Icon(lucide.ArrowRight()).BaseStyle(s.Size(14), s.NoShrink(true)).
													Style(s.TextColor(func() s.Color { return tokens().TextMuted })).AccessHidden(true)
											})
											ui.Text(screen.Summary).BaseStyle(s.FontSize(13), s.LineHeight(1.45), s.MaxLines(2)).Style(s.When(compact, s.MaxLines(0))).
												Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										})
								})
						}
					})
				})
			}
		})
}

func renderScreenThumbCanvas(screenID string, tokens func() kit.Tokens) {
	ui.Box().
		BaseStyle(s.Width(s.Fill), s.Height(228), s.Padding(12, 12, 0, 12), s.Overflow(s.Clip)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			bg := t.SurfaceMuted.MixOklab(t.Background, 0.45)
			if t.Dark {
				bg = t.Background.MixOklab(t.Surface, 0.32)
			}
			return s.Background(bg)
		})).
		Children(func() {
			ui.Column().
				BaseStyle(s.Width(s.Fill), s.Height(s.Fill), s.Radius(10, 10, 0, 0), s.BorderWidth(1, 1, 0, 1), s.Overflow(s.Clip)).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.Background(t.Background), s.BorderColor(t.Border))
				})).
				Children(func() {
					switch screenID {
					case "MetricsDashboard":
						renderThumbMetrics(tokens)
					case "MarketTerminal":
						renderThumbMarket(tokens)
					case "KanbanBoard":
						renderThumbKanban(tokens)
					case "ProjectOverview":
						renderThumbProject(tokens)
					case "GanttTimeline":
						renderThumbGantt(tokens)
					case "WeekCalendar":
						renderThumbCalendar(tokens)
					case "InboxTriage":
						renderThumbInbox(tokens)
					case "HelpCenter":
						renderThumbHelpCenter(tokens)
					case "TeamDirectory":
						renderThumbDirectory(tokens)
					case "AIWorkbench":
						renderThumbAIWorkbench(tokens)
					case "InvoiceStudio":
						renderThumbInvoice(tokens)
					default:
						renderThumbSettings(tokens)
					}
				})
		})
}

func thumbSidebarShell(site string, items []string, activeIdx int, footer string, tokens func() kit.Tokens, body func()) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Column().
			BaseStyle(s.Width(96), s.Height(s.Fill), s.Padding(10, 8), s.Gap(4), s.BorderWidth(0, 1, 0, 0), s.NoShrink(true)).
			Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().BorderSubtle) })).
			Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Padding(0, 4, 6, 4)).Children(func() {
					ui.Box().BaseStyle(s.Size(7), s.Radius(999)).
						Style(s.Background(func() s.Color { return tokens().Foreground }))
					ui.Text(site).BaseStyle(s.FontSize(9), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
				for i, label := range items {
					idx := i
					ui.Box().
						BaseStyle(s.Width(s.Fill), s.Padding(3, 6), s.Radius(5)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							if idx == activeIdx {
								return s.Of(s.Background(t.SurfaceMuted), s.TextColor(t.Foreground))
							}
							return s.Of(s.Background(s.Transparent), s.TextColor(t.TextMuted))
						})).
						Children(func() {
							ui.Text(label).BaseStyle(s.FontSize(8.5), s.SingleLine(true))
						})
				}
				ui.Spacer()
				if footer != "" {
					ui.Text(footer).BaseStyle(s.FontSize(8), s.FontFeatures("tnum"), s.SingleLine(true), s.Padding(0, 4)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}
			})
		ui.Column().BaseStyle(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Padding(10, 12), s.Gap(8)).Children(body)
	})
}

func thumbCard(tokens func() kit.Tokens, content func(), attrs ...s.Attr) ui.Element {
	return ui.Column().
		BaseStyle(s.BorderWidth(1), s.Radius(7)).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			return s.Of(s.Background(t.Surface), s.BorderColor(t.BorderSubtle))
		})).
		Style(attrs...).
		Children(content)
}

func thumbPillBar(title string, pills []string, tokens func() kit.Tokens) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
		ui.Text(title).BaseStyle(s.FontSize(9.5), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
			Style(s.TextColor(func() s.Color { return tokens().Foreground }))
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(4), s.NoShrink(true)).Children(func() {
			for _, p := range pills {
				item := p
				thumbCard(tokens, func() {
					ui.Text(item).BaseStyle(s.FontSize(7.5), s.NoWrap(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}, s.Padding(2, 6), s.Radius(5))
			}
		})
	})
}

func renderThumbMetrics(tokens func() kit.Tokens) {
	thumbSidebarShell("halden.io", []string{"Overview", "Pages", "Sources", "Locations", "Goals"}, 0, "Online · 142", tokens, func() {
		thumbPillBar("Overview", []string{"30d", "Compare", "Export"}, tokens)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(5)).Children(func() {
			kpis := []struct{ l, v string }{
				{"Visitors", "55,333"},
				{"Views", "161k"},
				{"Signups", "1,926"},
				{"Bounce", "41.9%"},
			}
			for _, k := range kpis {
				kpi := k
				thumbCard(tokens, func() {
					ui.Text(kpi.l).BaseStyle(s.FontSize(7.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Text(kpi.v).BaseStyle(s.FontSize(9.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum"), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				}, s.Grow(1), s.Basis(0), s.Padding(5, 6), s.Radius(6), s.Gap(2))
			}
		})
		thumbCard(tokens, func() {
			kit.Sparkline([]float64{28, 34, 31, 39, 44, 41, 49, 53, 50, 58, 64, 62, 71}, kit.SparklineOptions{
				Label: "Metrics thumbnail sparkline",
				Tone:  kit.BadgeSky,
				Area:  true,
				Style: []s.Attr{s.Width(s.Fill), s.Height(62)},
			})
		}, s.Width(s.Fill), s.Height(78), s.Padding(6, 8))
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(6)).Children(func() {
			for _, grp := range []struct{ title, a, b string }{
				{"Top pages", "/pricing", "/docs"},
				{"Referrers", "Direct", "GitHub"},
				{"Countries", "US", "DE"},
			} {
				g := grp
				thumbCard(tokens, func() {
					ui.Text(g.title).BaseStyle(s.FontSize(7.5), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					ui.Text(g.a).BaseStyle(s.FontSize(7.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Text(g.b).BaseStyle(s.FontSize(7.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}, s.Grow(1), s.Basis(0), s.Padding(5, 7), s.Radius(6), s.Gap(3))
			}
		})
	})
}

func renderThumbMarket(tokens func() kit.Tokens) {
	thumbSidebarShell("Individual", []string{"Trade", "NVDA +1.79%", "AAPL -0.71%", "MSFT +1.28%", "AMZN +1.76%"}, 1, "$97,034.95", tokens, func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
			ui.Column().BaseStyle(s.Grow(1), s.Gap(6), s.MinWidth(0)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(6)).Children(func() {
					ui.Text("$212.04").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Text("+1.79%").BaseStyle(s.FontSize(8.5), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().Success }))
				})
				thumbCard(tokens, func() {
					kit.Sparkline([]float64{176, 184, 179, 192, 188, 201, 196, 208, 204, 212}, kit.SparklineOptions{
						Label: "Market thumbnail sparkline",
						Tone:  kit.BadgeGreen,
						Area:  true,
						Style: []s.Attr{s.Width(s.Fill), s.Height(92)},
					})
				}, s.Width(s.Fill), s.Height(112), s.Padding(8))
			})
			thumbCard(tokens, func() {
				ui.Text("Trade NVDA").BaseStyle(s.FontSize(8.5), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				ui.Text("Buy · Market").BaseStyle(s.FontSize(7.5)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Text("10 shares").BaseStyle(s.FontSize(8), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				ui.Spacer()
				ui.Box().BaseStyle(s.Width(s.Fill), s.Height(20), s.Radius(5), s.Align(s.Center), s.Justify(s.Center)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.Background(t.Foreground), s.TextColor(t.Background))
					})).
					Children(func() {
						ui.Text("Buy 10 NVDA").BaseStyle(s.FontSize(7.5), s.FontWeight(kit.TypeScale.LabelWeight))
					})
			}, s.Width(98), s.Padding(7), s.Gap(5), s.NoShrink(true))
		})
	})
}

func renderThumbKanban(tokens func() kit.Tokens) {
	thumbSidebarShell("Larkspur", []string{"My issues", "Current cycle", "Checkout v3", "iOS 4.2", "Payments API"}, 2, "16 issues", tokens, func() {
		thumbPillBar("Checkout v3", []string{"Filter", "+ New issue"}, tokens)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Grow(1), s.Gap(6)).Children(func() {
			cols := []struct {
				name  string
				cards []string
			}{
				{"Backlog", []string{"CHK-221", "CHK-224"}},
				{"Todo", []string{"CHK-210", "CHK-214"}},
				{"In progress", []string{"CHK-208", "CHK-211"}},
				{"In review", []string{"CHK-201"}},
			}
			for _, col := range cols {
				ui.Column().
					BaseStyle(s.Grow(1), s.Basis(0), s.Padding(5), s.Radius(7), s.BorderWidth(1), s.Gap(4)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle))
					})).
					Children(func() {
						ui.Text(col.name).BaseStyle(s.FontSize(7.5), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						for _, id := range col.cards {
							cardID := id
							thumbCard(tokens, func() {
								ui.Text(cardID).BaseStyle(s.FontSize(7), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								ui.Box().BaseStyle(s.Width(s.Percent(82)), s.Height(4), s.Radius(2)).
									Style(s.Background(func() s.Color { return tokens().BorderStrong }))
								ui.Box().BaseStyle(s.Width(s.Percent(52)), s.Height(4), s.Radius(2)).
									Style(s.Background(func() s.Color { return tokens().BorderSubtle }))
							}, s.Width(s.Fill), s.Padding(5), s.Radius(5), s.Gap(3))
						}
					})
			}
		})
	})
}

func renderThumbProject(tokens func() kit.Tokens) {
	thumbSidebarShell("Tidewater", []string{"Home", "My tasks", "Checkout", "Mobile 3.0", "Partner API"}, 2, "On track", tokens, func() {
		thumbPillBar("Checkout redesign", []string{"Overview", "Tasks"}, tokens)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(6)).Children(func() {
			for _, st := range []struct{ k, v string }{
				{"Complete", "40%"},
				{"Open tasks", "12"},
				{"Launch", "30 days"},
			} {
				stat := st
				thumbCard(tokens, func() {
					ui.Text(stat.k).BaseStyle(s.FontSize(7.5)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Text(stat.v).BaseStyle(s.FontSize(10), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				}, s.Grow(1), s.Basis(0), s.Padding(6, 7), s.Radius(6), s.Gap(2))
			}
		})
		thumbCard(tokens, func() {
			for i, task := range []string{"Apple Pay express flow", "Idempotency keys v3", "Address autocomplete"} {
				done := i == 0
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Box().BaseStyle(s.Size(8), s.Radius(2), s.BorderWidth(1)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							if done {
								return s.Of(s.Background(t.Success), s.BorderColor(t.Success))
							}
							return s.Of(s.Background(s.Transparent), s.BorderColor(t.BorderStrong))
						}))
					ui.Text(task).BaseStyle(s.FontSize(8), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				})
			}
		}, s.Width(s.Fill), s.Padding(7), s.Gap(5))
	})
}

func renderThumbAIWorkbench(tokens func() kit.Tokens) {
	thumbSidebarShell("AI Workbench", []string{"Latency trace", "WAL lock", "Wasm size", "Focus ring"}, 0, "Hydrogen 4", tokens, func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
			ui.Column().BaseStyle(s.Grow(1), s.Gap(6)).Children(func() {
				thumbPillBar("Checkout latency trace", []string{"Hydrogen 4"}, tokens)
				ui.Box().BaseStyle(s.Width(s.Fill), s.Padding(6, 8), s.Radius(6), s.BorderWidth(1)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle))
					})).
					Children(func() {
						ui.Text("Why did p95 climb after deploy?").BaseStyle(s.FontSize(8), s.SingleLine(true)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
				thumbCard(tokens, func() {
					ui.Text("Edge probes bypassed connection pool.").BaseStyle(s.FontSize(8), s.MaxLines(2)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				}, s.Width(s.Fill), s.Padding(7, 8), s.Radius(6))
			})
			thumbCard(tokens, func() {
				ui.Text("Tool trace").BaseStyle(s.FontSize(8), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				ui.Text("trace_query: 42ms").BaseStyle(s.Font("monospace"), s.FontSize(7.5)).
					Style(s.TextColor(func() s.Color { return tokens().Success }))
				ui.Text("diff_read: 18ms").BaseStyle(s.Font("monospace"), s.FontSize(7.5)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Spacer()
				ui.Text("42K / 128K tok").BaseStyle(s.FontSize(7.5), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			}, s.Width(96), s.Padding(7), s.Gap(5), s.NoShrink(true))
		})
	})
}

func renderThumbSettings(tokens func() kit.Tokens) {
	thumbSidebarShell("Preferences", []string{"General", "Appearance", "Shortcuts", "Notifications", "Privacy"}, 2, "Saved", tokens, func() {
		thumbPillBar("Shortcuts", []string{"Search"}, tokens)
		thumbCard(tokens, func() {
			for _, row := range []struct{ label, kbd string }{
				{"Quick command", "Cmd+K"},
				{"Toggle inspector", "Cmd+I"},
				{"New workspace", "Cmd+Shift+N"},
			} {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
					ui.Text(row.label).BaseStyle(s.FontSize(8)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					ui.Box().BaseStyle(s.Padding(2, 5), s.Radius(4), s.BorderWidth(1)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle))
						})).
						Children(func() {
							ui.Text(row.kbd).BaseStyle(s.Font("monospace"), s.FontSize(7)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						})
				})
			}
		}, s.Width(s.Fill), s.Padding(8), s.Gap(7))
	})
}

func renderThumbGantt(tokens func() kit.Tokens) {
	thumbSidebarShell("Roadmap", []string{"Checkout v3", "iOS 4.2", "Platform Q4"}, 0, "4 tasks", tokens, func() {
		thumbPillBar("Checkout v3", []string{"Weeks", "Timeline"}, tokens)
		thumbCard(tokens, func() {
			bars := []struct {
				name string
				left float32
				w    float32
			}{
				{"Apple Pay", 0, 38},
				{"Idempotency", 18, 42},
				{"3DS2 flow", 38, 38},
				{"Canary test", 64, 28},
			}
			for _, b := range bars {
				bar := b
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Width(s.Fill)).Children(func() {
					ui.Text(bar.name).BaseStyle(s.Width(54), s.FontSize(7.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					ui.Box().BaseStyle(s.Grow(1), s.Height(12)).Children(func() {
						ui.Box().BaseStyle(s.Margin(0, 0, 0, bar.left), s.Width(bar.w), s.Height(10), s.Radius(3)).
							Style(s.Background(func() s.Color { return tokens().Accent.Alpha(0.55) }))
					})
				})
			}
		}, s.Width(s.Fill), s.Padding(8), s.Gap(7))
	})
}

func renderThumbCalendar(tokens func() kit.Tokens) {
	thumbSidebarShell("Calendar", []string{"Engineering", "Product", "Focus time"}, 0, "5 events", tokens, func() {
		thumbPillBar("Oct 12–16", []string{"Week", "+ New"}, tokens)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Grow(1), s.Gap(5)).Children(func() {
			for i, d := range []string{"Mon", "Tue", "Wed", "Thu", "Fri"} {
				idx := i
				day := d
				thumbCard(tokens, func() {
					ui.Text(day).BaseStyle(s.FontSize(7.5), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					if idx%2 == 0 {
						ui.Box().BaseStyle(s.Width(s.Fill), s.Height(24), s.Radius(4)).
							Style(s.Background(func() s.Color { return tokens().Accent.Alpha(0.32) }))
					} else {
						ui.Box().BaseStyle(s.Width(s.Fill), s.Height(14)).Children(func() {})
						ui.Box().BaseStyle(s.Width(s.Fill), s.Height(26), s.Radius(4)).
							Style(s.Background(func() s.Color { return tokens().Success.Alpha(0.30) }))
					}
				}, s.Grow(1), s.Basis(0), s.Padding(5), s.Gap(4))
			}
		})
	})
}

func renderThumbInbox(tokens func() kit.Tokens) {
	thumbSidebarShell("Triage", []string{"All open", "Unread", "Starred", "Archived"}, 0, "4 threads", tokens, func() {
		thumbPillBar("All open", []string{"Mark read", "Archive"}, tokens)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Grow(1), s.Gap(6)).Children(func() {
			thumbCard(tokens, func() {
				for _, sender := range []string{"Clara Lindqvist", "Devon Brooks", "Sora Takahashi"} {
					ui.Text(sender).BaseStyle(s.FontSize(7.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				}
			}, s.Grow(1), s.Basis(0), s.Padding(7), s.Gap(6))
			thumbCard(tokens, func() {
				ui.Text("Nordic Freight · Enterprise").BaseStyle(s.FontSize(7.5), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				ui.Box().BaseStyle(s.Width(s.Fill), s.Height(22), s.Radius(4)).
					Style(s.Background(func() s.Color { return tokens().SurfaceMuted }))
			}, s.Grow(1), s.Basis(0), s.Padding(7), s.Gap(6))
		})
	})
}

func renderThumbHelpCenter(tokens func() kit.Tokens) {
	thumbSidebarShell("Help Center", []string{"All articles", "Getting started", "Billing", "API"}, 0, "4 docs", tokens, func() {
		thumbPillBar("Knowledge base", []string{"Read", "Edit"}, tokens)
		thumbCard(tokens, func() {
			ui.Text("Quickstart: connect your workspace").BaseStyle(s.FontSize(8.5), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
				Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			ui.Text("Provision an API key, verify your domain, and stream telemetry.").BaseStyle(s.FontSize(7.5), s.MaxLines(2)).
				Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
		}, s.Width(s.Fill), s.Padding(8), s.Gap(4))
	})
}

func renderThumbDirectory(tokens func() kit.Tokens) {
	thumbSidebarShell("Directory", []string{"All offices", "San Francisco", "Berlin", "Tokyo"}, 0, "6 people", tokens, func() {
		thumbPillBar("All offices", []string{"Cards", "Table"}, tokens)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(6)).Children(func() {
			for _, p := range []struct{ name, role string }{
				{"Maya Lin", "Principal Eng"},
				{"Liam Chen", "Staff Backend"},
			} {
				person := p
				thumbCard(tokens, func() {
					ui.Text(person.name).BaseStyle(s.FontSize(8), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Text(person.role).BaseStyle(s.FontSize(7.5), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}, s.Grow(1), s.Basis(0), s.Padding(7), s.Gap(3))
			}
		})
	})
}

func renderThumbInvoice(tokens func() kit.Tokens) {
	thumbSidebarShell("Invoices", []string{"All", "Draft", "Sent", "Overdue", "Paid"}, 1, "+ Draft", tokens, func() {
		thumbPillBar("INV-2026-104", []string{"Export", "Mark paid"}, tokens)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Grow(1), s.Gap(6)).Children(func() {
			thumbCard(tokens, func() {
				ui.Text("Nordic Freight AB").BaseStyle(s.FontSize(8), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				ui.Text("3 line items · 8% tax").BaseStyle(s.FontSize(7.5)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			}, s.Grow(1), s.Basis(0), s.Padding(7), s.Gap(4))
			thumbCard(tokens, func() {
				ui.Text("Total due").BaseStyle(s.FontSize(7.5)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				ui.Text("$2,968.92").BaseStyle(s.FontSize(10), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			}, s.Width(86), s.Padding(7), s.Gap(4), s.NoShrink(true))
		})
	})
}
