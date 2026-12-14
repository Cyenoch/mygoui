package gallery

import (
	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func buildBlockEntries() []*blockEntry {
	return []*blockEntry{
		{
			ID:       "StatCardMetrics",
			Title:    "StatCard Metrics",
			Summary:  "KPI metric strip with semantic delta pills, tabular-nums values, and PropertyList summary metadata.",
			Keywords: "statcard metrics dashboard kpi propertylist",
			Filename: "metrics_block.go",
			Code: `ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(14), s.Wrap(true)).Children(func() {
	kit.StatCard("Monthly active users", "48,920", kit.StatOptions{
		Delta:   "+14.2%",
		Caption: "vs. previous 30 days",
	})
	kit.StatCard("Median response", "19 ms", kit.StatOptions{
		Delta:   "-4.8%",
		Trend:   kit.BadgeSuccess,
		Caption: "Global edge p50",
	})
})`,
			Render: func() {
				demoStack(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(14), s.Wrap(true), s.Width(s.Fill)).Children(func() {
						kit.StatCard("Monthly active", "48,920", kit.StatOptions{
							Delta:   "+14.2%",
							Caption: "30-day rolling window",
							Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(200)}},
						})
						kit.StatCard("Edge latency", "19 ms", kit.StatOptions{
							Delta:   "-4.8%",
							Trend:   kit.BadgeSuccess,
							Caption: "Global p50 across 24 PoPs",
							Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(200)}},
						})
						kit.StatCard("Error budget", "99.98%", kit.StatOptions{
							Delta:   "Nominal",
							Trend:   kit.BadgeNeutral,
							Caption: "0 Sev-1 incidents",
							Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(200)}},
						})
					})
					kit.PropertyList(func() {
						kit.KeyValue("Primary accent", "Neutral", kit.Override{})
						kit.Separator()
						kit.KeyValue("Motion preset", "Spring.Smooth", kit.Override{})
						kit.Separator()
						kit.KeyValue("Runtime", "MyGo v1.0.0-beta.13", kit.Override{})
					})
				})
			},
		},
		{
			ID:       "MasterDetailBlock",
			Title:    "MasterDetail",
			Summary:  "Searchable collection list paired with a resizable split detail reader and empty selection fallback.",
			Keywords: "master detail inbox split reader search",
			Filename: "master_detail_block.go",
			Code: `kit.MasterDetail(width, kit.Collection[int, int]{
	Items:    itemsFn,
	Key:      keyFn,
	Name:     nameFn,
	Selected: selected,
	Query:    query,
}, kit.DetailOptions{
	Present: func() bool { return selected.Get() >= 0 },
	Empty:   "Select a thread",
	Content: detailFn,
})`,
			Render: func() {
				type msg struct{ subject, author, body string }
				msgs := []msg{
					{"Design tokens alignment", "Nathan", "Switched Gallery default accent to Neutral and unified 52px TitleBar chrome."},
					{"TreeTable spend totals", "Olivia", "Added tri-state parent/child cascade and leaf spend rollups in the footer."},
					{"Release candidate checks", "Daniel", "Verified zero Untracked reads, race tests, and WebAssembly build output."},
				}
				selected := ui.NewSignal(0)
				kit.MasterDetail(ui.NewSignal[float32](230), kit.Collection[int, int]{
					Items:    func() []int { return []int{0, 1, 2} },
					Key:      func(i int) int { return i },
					Name:     func(i int) string { return msgs[i].subject },
					Selected: selected,
					Query:    ui.NewSignal(""),
					Search:   kit.InputOptions{Label: "Search inbox", Placeholder: "Filter messages..."},
					List:     kit.ListOptions{Label: "Inbox"},
					Empty:    "No matching threads",
					Style:    []s.Attr{s.PaddingEnd(12)},
				}, kit.DetailOptions{
					Split:   kit.SplitOptions{Style: []s.Attr{s.Height(290), s.Grow(0)}},
					Present: func() bool { return selected.Get() >= 0 },
					Empty:   "Select a thread to read",
					Content: func() {
						ui.Column().BaseStyle(s.Padding(18), s.Gap(12)).Children(func() {
							ui.Text(func() string {
								idx := max(0, min(len(msgs)-1, selected.Get()))
								return msgs[idx].subject
							}).BaseStyle(s.FontSize(18), s.FontWeight(kit.TypeScale.HeadingWeight))
							ui.Text(func() string {
								idx := max(0, min(len(msgs)-1, selected.Get()))
								return "From " + msgs[idx].author
							}).BaseStyle(s.FontSize(kit.TypeScale.XS))
							ui.Text(func() string {
								idx := max(0, min(len(msgs)-1, selected.Get()))
								return msgs[idx].body
							}).BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.5))
							kit.Button("Archive thread", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() {
								selected.Set(-1)
							})
						})
					},
				}).Limits(ui.SplitLimits{FirstMin: 160, SecondMin: 220})
			},
		},
		{
			ID:       "SettingsShellBlock",
			Title:    "SettingsShell",
			Summary:  "Resizable navigation sidebar paired with SettingsSection preference cards.",
			Keywords: "settings shell preferences sidebar cards",
			Filename: "settings_shell_block.go",
			Code: `kit.SettingsShell(width, selected, kit.SettingsOptions{
	Label: "Workspace preferences",
}, navFn, bodyFn)`,
			Render: func() {
				selected := ui.NewSignal("General")
				autoSave := ui.NewSignal(true)
				cloudSync := ui.NewSignal(false)
				digest := ui.NewSignal(true)
				desktop := ui.NewSignal(true)
				kit.SettingsShell(ui.NewSignal[float32](184), selected, kit.SettingsOptions{
					Label: "Preferences",
					Split: kit.SplitOptions{Style: []s.Attr{s.Height(270), s.Grow(0)}},
				}, func() {
					kit.SidebarItem("General", "General", kit.SidebarItemOptions{Icon: lucide.Settings()})
					kit.SidebarItem("Notifications", "Notifications", kit.SidebarItemOptions{Icon: lucide.Bell()})
				}, func() {
					ui.Show(func() bool { return selected.Get() == "General" }, func() {
						kit.SettingsSection("General", kit.CardOptions{Description: "Local workspace defaults"}, func() {
							kit.Switch(autoSave, "Auto-save edits", kit.CheckOptions{})
							kit.Switch(cloudSync, "Encrypted cloud sync", kit.CheckOptions{})
						})
					})
					ui.Show(func() bool { return selected.Get() == "Notifications" }, func() {
						kit.SettingsSection("Notifications", kit.CardOptions{Description: "Delivery channels"}, func() {
							kit.Switch(digest, "Weekly digest email", kit.CheckOptions{})
							kit.Switch(desktop, "Native desktop alerts", kit.CheckOptions{})
						})
					})
				}).Limits(ui.SplitLimits{FirstMin: 140, SecondMin: 240})
			},
		},
		{
			ID:       "FilterableCollectionBlock",
			Title:    "FilterableCollection",
			Summary:  "Paired SearchInput + VirtualList with reactive substring filtering and match highlights.",
			Keywords: "filterable collection search list highlight",
			Filename: "filterable_collection_block.go",
			Code: `kit.FilterableCollection(kit.Collection[string, string]{
	Items:    itemsFn,
	Key:      keyFn,
	Name:     nameFn,
	Selected: selected,
	Query:    query,
})`,
			Render: func() {
				entries := []string{
					"TreeTable · Hierarchical spend rollup",
					"TitleBar · Native traffic light clearance",
					"ToastStack · 3-card spring deck",
					"CodeBlock · mygo/ui/syntax highlighter",
					"ScrollArea · Dynamic edge-fade masks",
					"CommandPalette · Fuzzy Cmd+K switcher",
				}
				selected := ui.NewSignal(entries[0])
				query := ui.NewSignal("")
				kit.FilterableCollection(kit.Collection[string, string]{
					Items:    func() []string { return entries },
					Key:      func(v string) string { return v },
					Name:     func(v string) string { return v },
					Selected: selected,
					Query:    query,
					Search:   kit.InputOptions{Label: "Search capabilities", Placeholder: "Filter capabilities..."},
					List:     kit.ListOptions{Label: "Capabilities", Style: []s.Attr{s.Height(210)}},
					Empty:    "No matching capability",
				})
			},
		},
		{
			ID:       "ConfirmFlowBlock",
			Title:    "ConfirmFlow",
			Summary:  "Destructive or high-impact button wired directly to an AlertDialog confirmation gate.",
			Keywords: "confirm flow alert dialog destructive",
			Filename: "confirm_flow_block.go",
			Code: `kit.ConfirmFlow("Purge build cache", kit.ConfirmOptions{
	Title:       "Purge all build caches?",
	Message:     "Next compilation will rebuild dependencies from source.",
	Confirm:     "Purge cache",
	Cancel:      "Keep cache",
	Destructive: true,
	Trigger:     kit.ButtonOptions{Variant: kit.Danger},
}, purgeCacheFn)`,
			Render: func() {
				demoRow(func() {
					kit.ConfirmFlow("Purge build cache", kit.ConfirmOptions{
						Title:       "Purge all build caches?",
						Message:     "Cold builds may take an extra 15–30 seconds.",
						Confirm:     "Purge cache",
						Cancel:      "Cancel",
						Destructive: true,
						Trigger:     kit.ButtonOptions{Variant: kit.Danger},
					}, notifyAction("Build cache purged"))
					kit.ConfirmFlow("Publish release", kit.ConfirmOptions{
						Title:   "Publish v0.5.0?",
						Message: "This promotes the staged artifact to production.",
						Confirm: "Publish",
						Cancel:  "Cancel",
						Trigger: kit.ButtonOptions{Variant: kit.Primary},
					}, notifyAction("Published v0.5.0"))
				})
			},
		},
		{
			ID:       "ScaffoldTitleBarBlock",
			Title:    "Scaffold + TitleBar",
			Summary:  "Full-height sidebar seamlessly sharing the 52px TitleBar band with automatic traffic-light inset yielding.",
			Keywords: "scaffold titlebar sidebar desktop shell",
			Filename: "scaffold_titlebar_block.go",
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	SidebarCollapsed: collapsed,
	TitleBar: kit.TitleBarOptions{
		Title: "Workspace",
		Leading: func() { kit.SidebarToggle(collapsed, "Toggle", kit.Override{}) },
	},
	Sidebar: sidebarFn,
	Content: contentFn,
})`,
			Render: func() {
				collapsed := ui.NewSignal(false)
				selected := ui.NewSignal("Deployments")
				ui.Box().BaseStyle(s.Width(s.Fill), s.Height(280), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
					Style(s.Dynamic(func() s.Attr { return s.BorderColor(kit.CurrentTokens()().Border) })).
					Children(func() {
						kit.Scaffold(kit.ScaffoldOptions{
							Embedded:         true,
							SidebarCollapsed: collapsed,
							TitleBar: kit.TitleBarOptions{
								Title:     "Production Cluster",
								MinHeight: 44,
								Leading: func() {
									kit.SidebarToggle(collapsed, "Toggle preview sidebar", kit.Override{})
								},
								Trailing: func() {
									kit.BadgeWith("Live", kit.BadgeOptions{Tone: kit.BadgeSuccess, Dot: true, Pill: true})
								},
							},
							Sidebar: func() {
								kit.Sidebar(selected, "Cluster navigation", func() {
									kit.SidebarItem("Deployments", "Deployments", kit.SidebarItemOptions{Icon: lucide.Rocket()})
									kit.SidebarItem("Nodes", "Nodes", kit.SidebarItemOptions{Icon: lucide.Server()})
									kit.SidebarItem("Logs", "Logs", kit.SidebarItemOptions{Icon: lucide.Terminal()})
								}, s.Width(s.Fill))
							},
							Content: func() {
								ui.Column().BaseStyle(s.Padding(20), s.Gap(8)).Children(func() {
									ui.Text(func() string { return "Viewing " + selected.Get() }).
										BaseStyle(s.FontSize(kit.TypeScale.Base), s.FontWeight(kit.TypeScale.LabelWeight))
									demoMutedNote("Sidebar top edge clears traffic lights while content TitleBar claims space smoothly on collapse.")
								})
							},
							StatusBar: func() {
								kit.StatusBar("Shell status", func() {
									ui.Text("us-east-1")
									ui.Spacer()
									ui.Text("Healthy · 12 nodes")
								})
							},
						})
					})
			},
		},
	}
}

func renderBlocksView(state *galleryState) {
	tokens := kit.CurrentTokens()
	clear(state.blockEls)
	kit.ScrollArea(kit.ScrollAreaOptions{
		Label:     "Blocks showcase",
		FadeEdges: true,
		Style:     []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
	}, func() {
		ui.Column().
			BaseStyle(s.Width(s.Fill), s.MaxWidth(980), s.AlignSelf(s.Center), s.Padding(32, 36, 64, 36), s.Gap(28), s.MinWidth(0)).
			Children(func() {
				kit.PageHeaderWith("Blocks", kit.PageHeaderOptions{
					Breadcrumb:    []string{"mygoui", "Blocks"},
					BreadcrumbFor: "Blocks breadcrumb",
					Description:   "Pre-composed desktop and application patterns built from core mygoui primitives.",
				})

				for _, block := range state.catalog.Blocks {
					b := block
					showCode := ui.NewSignal(false)
					cardEl := ui.Column().
						BaseStyle(s.Width(s.Fill), s.Radius(20), s.BorderWidth(1), s.Overflow(s.Clip), s.MinWidth(0)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), t.Shadows.RestingAttr())
						}))
					state.blockEls[b.ID] = cardEl
					if state.targetBlock.Peek() == b.ID {
						cardEl.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
					}
					cardEl.Children(func() {
						// Block header
						ui.Row().
							BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(16, 20), s.Gap(12), s.Wrap(true), s.BorderWidth(0, 0, 1, 0)).
							Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().BorderSubtle) })).
							Children(func() {
								ui.Column().BaseStyle(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
									ui.Text(b.Title).BaseStyle(s.FontSize(17), s.FontWeight(kit.TypeScale.HeadingWeight)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									ui.Text(b.Summary).BaseStyle(s.FontSize(kit.TypeScale.SM)).
										Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
								})
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
									kit.Button(func() string {
										if showCode.Get() {
											return "Preview"
										}
										return "Code"
									}, kit.ButtonOptions{
										Variant: kit.Secondary,
										Size:    kit.Small,
										Override: kit.Override{
											Leading: func() {
												ui.Icon(func() *ui.SVG {
													if showCode.Get() {
														return lucide.Eye()
													}
													return lucide.Code2()
												}).BaseStyle(s.Size(14))
											},
											Style: []s.Attr{s.MinHeight(32), s.Height(32)},
										},
									}).OnClick(func() { showCode.Set(!showCode.Peek()) })
								})
							})

						// Block body
						ui.Box().BaseStyle(s.Padding(20), s.Width(s.Fill), s.MinWidth(0)).
							Hidden(showCode.Get).
							Children(func() {
								if b.Render != nil {
									b.Render()
								}
							})
						ui.Box().BaseStyle(s.Padding(20), s.Width(s.Fill), s.MinWidth(0)).
							Hidden(func() bool { return !showCode.Get() }).
							Children(func() {
								kit.CodeBlock(b.Code, kit.CodeBlockOptions{
									Filename:          b.Filename,
									Language:          "go",
									LineNumbers:       true,
									LineNumbersToggle: true,
									NotifyToast:       true,
								})
							})
					})
				}
			})
	})
}
