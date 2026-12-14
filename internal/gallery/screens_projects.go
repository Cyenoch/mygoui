package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func projectScreens() []*docPage {
	return []*docPage{
		{
			ID:       "KanbanBoard",
			Title:    "Kanban board",
			Summary:  "Issue tracker with project navigation, live search and priority filters, column movement, and a New issue dialog.",
			Keywords: "kanban board issues larkspur sprint backlog todo progress review dialog",
			Filename: "kanban_board.go",
			WhenToUse: []string{
				"Organize sprint cycles and multi-stage issue workflows where cards move directly between status columns.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded:     true,
	SidebarWidth: ui.NewSignal[float32](184),
	Sidebar:      func() { kit.SidebarWith(nav, "Project navigation", kit.SidebarOptions{Borderless: true}, sidebarFn) },
	TitleBar:     kit.TitleBarOptions{Embedded: true, Leading: titleFn, Trailing: newIssueBtnFn},
	Content:      func() { kit.SearchInput(query, kit.InputOptions{Placeholder: "Filter issues..."}) },
})`,
			Preview: func(_ int) { renderKanbanBoardScreen() },
		},
		{
			ID:       "ProjectOverview",
			Title:    "Project overview",
			Summary:  "Project workspace combining live milestone completion, interactive task checkboxes, Timeline, and team roster.",
			Keywords: "project overview tidewater tasks milestones progress checkbox timeline team",
			Filename: "project_overview.go",
			WhenToUse: []string{
				"Present executive project status, live milestone progress bars, interactive task checklists, and team ownership in one view.",
			},
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	Embedded:     true,
	SidebarWidth: ui.NewSignal[float32](184),
	Sidebar:      func() { kit.SidebarWith(nav, "Workspace projects", kit.SidebarOptions{Borderless: true}, sidebarFn) },
	TitleBar:     kit.TitleBarOptions{Embedded: true, Leading: breadcrumbFn, Trailing: actionsFn},
	Content:      func() { kit.ProgressWith(completionRatio, kit.ProgressOptions{Label: "Complete", ShowValue: true}); kit.Timeline(events, kit.TimelineOptions{}) },
})`,
			Preview: func(_ int) { renderProjectOverviewScreen() },
		},
	}
}

type kanbanIssue struct {
	ID       string
	Title    string
	Column   int // 0=Backlog, 1=Todo, 2=In progress, 3=In review
	Priority string
	Tag      string
	Assignee string
}

func renderKanbanBoardScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	nav := ui.NewSignal("Checkout v3")
	collapsed := ui.NewSignal(false)
	query := ui.NewSignal("")
	priorityFilter := ui.NewSignal("All")
	dialogOpen := ui.NewSignal(false)

	draftTitle := ui.NewSignal("")
	draftPriority := ui.NewSignal("High")
	draftColumn := ui.NewSignal("Todo")
	draftTag := ui.NewSignal("Backend")
	draftErr := ui.NewSignal("")
	issueSeq := 224

	colNames := []string{"Backlog", "Todo", "In progress", "In review"}
	colIcons := []func() *ui.SVG{lucide.CircleDashed, lucide.Circle, lucide.Timer, lucide.Eye}

	issues := ui.NewSignalFunc([]kanbanIssue{
		{ID: "CHK-221", Title: "Save cards for later with network tokens", Column: 0, Priority: "High", Tag: "Backend", Assignee: "Maya Lin"},
		{ID: "CHK-222", Title: "Address autocomplete for UK postcodes", Column: 0, Priority: "Medium", Tag: "Frontend", Assignee: "Alex Rivera"},
		{ID: "CHK-210", Title: "Apple Pay sheet on product pages", Column: 1, Priority: "Urgent", Tag: "Frontend", Assignee: "Sam Chen"},
		{ID: "CHK-214", Title: "Retry 3DS challenge when bank times out", Column: 1, Priority: "High", Tag: "Security", Assignee: "Chloe Nguyen"},
		{ID: "CHK-208", Title: "Split billing and shipping into separate steps", Column: 2, Priority: "High", Tag: "Frontend", Assignee: "Maya Lin"},
		{ID: "CHK-211", Title: "Idempotency keys for payment intents", Column: 2, Priority: "Urgent", Tag: "Backend", Assignee: "Daniel Kim"},
		{ID: "CHK-201", Title: "Express checkout with Shop Pay and Link", Column: 3, Priority: "Medium", Tag: "Payments", Assignee: "Sam Chen"},
		{ID: "CHK-204", Title: "Fraud score webhook from Stripe Radar", Column: 3, Priority: "High", Tag: "Security", Assignee: "Daniel Kim"},
	}, nil)

	matchesIssue := func(it kanbanIssue, q, prio string) bool {
		if prio != "All" && it.Priority != prio {
			return false
		}
		trimmed := strings.ToLower(strings.TrimSpace(q))
		if trimmed == "" {
			return true
		}
		hay := strings.ToLower(it.ID + " " + it.Title + " " + it.Tag + " " + it.Assignee)
		return strings.Contains(hay, trimmed)
	}

	moveIssue := func(id string, delta int) {
		cur := slices.Clone(issues.Peek())
		for i := range cur {
			if cur[i].ID == id {
				nextCol := cur[i].Column + delta
				if nextCol >= 0 && nextCol < len(colNames) {
					cur[i].Column = nextCol
					issues.Set(cur)
				}
				return
			}
		}
	}

	priorityTone := func(p string) kit.BadgeTone {
		switch p {
		case "Urgent":
			return kit.BadgeDanger
		case "High":
			return kit.BadgeWarning
		case "Medium":
			return kit.BadgeInfo
		default:
			return kit.BadgeNeutral
		}
	}

	submitNewIssue := func() {
		title := strings.TrimSpace(draftTitle.Peek())
		if title == "" {
			draftErr.Set("Enter an issue title.")
			return
		}
		colIdx := max(0, slices.Index(colNames, draftColumn.Peek()))
		issueSeq++
		newCard := kanbanIssue{
			ID:       fmt.Sprintf("CHK-%d", issueSeq),
			Title:    title,
			Column:   colIdx,
			Priority: draftPriority.Peek(),
			Tag:      draftTag.Peek(),
			Assignee: "Maya Lin",
		}
		cur := slices.Clone(issues.Peek())
		cur = append([]kanbanIssue{newCard}, cur...)
		issues.Set(cur)
		draftTitle.Set("")
		draftErr.Set("")
		dialogOpen.Set(false)
		win.AddToast(ui.Toast{Title: "Created " + newCard.ID + " in " + colNames[colIdx], Type: "success"})
	}

	screenWindowFrame(680, func() {
		kit.Scaffold(kit.ScaffoldOptions{
			Embedded:          true,
			FullWidthTitleBar: false,
			SidebarWidth:      ui.NewSignal[float32](174),
			SidebarLimits:     ui.SplitLimits{FirstMin: 145, FirstMax: 220, SecondMin: 260},
			SidebarCollapsed:  collapsed,
			CompactWidth:      900,
			StartBar: kit.TitleBarOptions{
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7)).Children(func() {
						ui.Icon(lucide.Kanban()).BaseStyle(s.Size(15)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground })).AccessHidden(true)
						ui.Text("Larkspur").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
				},
			},
			TitleBar: kit.TitleBarOptions{
				Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					kit.SidebarToggle(collapsed, "Toggle kanban sidebar", kit.Override{})
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text(nav).BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(func() string { return fmt.Sprintf("%d issues", len(issues.Get())) }).
							BaseStyle(s.FontSize(11.5), s.FontFeatures("tnum"), s.NoWrap(true)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					})
				},
				Trailing: func() {
					kit.Button("Share", kit.ButtonOptions{
						Variant: kit.Secondary,
						Size:    kit.Small,
						Override: kit.Override{
							Leading: func() { ui.Icon(lucide.Share2()).BaseStyle(s.Size(13)).AccessHidden(true) },
							Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Radius(9)},
						},
					}).OnClick(func() {
						win.AddToast(ui.Toast{Title: "Copied " + nav.Peek() + " board link"})
					})

					kit.Button("New issue", kit.ButtonOptions{
						Variant: kit.Primary,
						Size:    kit.Small,
						Override: kit.Override{
							Leading: func() { ui.Icon(lucide.Plus()).BaseStyle(s.Size(13)).AccessHidden(true) },
							Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Radius(9)},
						},
					}).OnClick(func() {
						draftErr.Set("")
						dialogOpen.Set(true)
					})
				},
			},
			Sidebar: func() {
				screenEmbeddedSidebar(nav, "Kanban workspace", nil, nil, func() {
					kit.SidebarItem("My issues", "My issues", kit.SidebarItemOptions{Icon: lucide.UserCheck(), Badge: "4"})
					kit.SidebarItem("Current cycle", "Current cycle", kit.SidebarItemOptions{Icon: lucide.RefreshCw()})
					kit.SidebarItem("All issues", "All issues", kit.SidebarItemOptions{Icon: lucide.Layers()})

					screenSidebarHeading("Projects")
					kit.SidebarItem("Checkout v3", "Checkout v3", kit.SidebarItemOptions{Icon: lucide.CreditCard()})
					kit.SidebarItem("iOS 4.2", "iOS 4.2", kit.SidebarItemOptions{Icon: lucide.Smartphone()})
					kit.SidebarItem("Payments API", "Payments API", kit.SidebarItemOptions{Icon: lucide.Webhook()})
					kit.SidebarItem("Design system", "Design system", kit.SidebarItemOptions{Icon: lucide.Palette()})
				})
			},
			Content: func() {
				ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(10, 10), s.Gap(10)).Children(func() {
					// Filter bar
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(8), s.Width(s.Fill), s.NoShrink(true)).Children(func() {
						kit.SearchInput(query, kit.InputOptions{
							Label:       "Filter issues",
							Placeholder: "Filter issues...",
							Style:       []s.Attr{s.Width(210), s.MinHeight(32), s.Height(32)},
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
							for _, prio := range []string{"All", "Urgent", "High", "Medium"} {
								p := prio
								renderPillOption(pillOption{
									Label:     p,
									AriaLabel: "Priority " + p,
									Active:    func() bool { return priorityFilter.Get() == p },
									OnClick:   func() { priorityFilter.Set(p) },
								})
							}
						})
					})

					// 4-column responsive board (4-up on desktop stage & fullscreen, wraps cleanly on narrow/phone)
					kit.ScrollArea(kit.ScrollAreaOptions{
						FadeEdges: true,
						FadeColor: s.Palette.Background,
						Label:     "Kanban columns",
						Style:     []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
					}, func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Stretch), s.Gap(8), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
							for colIdx, colTitle := range colNames {
								ci := colIdx
								title := colTitle
								colItems := ui.NewMemoFunc(func() []kanbanIssue {
									q := query.Get()
									pf := priorityFilter.Get()
									var out []kanbanIssue
									for _, it := range issues.Get() {
										if it.Column == ci && matchesIssue(it, q, pf) {
											out = append(out, it)
										}
									}
									return out
								}, nil)

								ui.Column().
									BaseStyle(s.Grow(1), s.Basis(158), s.MinWidth(152), s.Padding(8), s.Radius(12), s.BorderWidth(1), s.Gap(7)).
									Style(s.Dynamic(func() s.Attr {
										t := tokens()
										return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle))
									})).
									Children(func() {
										ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Padding(0, 2)).Children(func() {
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5)).Children(func() {
												ui.Icon(colIcons[ci]()).BaseStyle(s.Size(12.5)).
													Style(s.TextColor(func() s.Color { return tokens().TextSecondary })).AccessHidden(true)
												ui.Text(title).BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
													Style(s.TextColor(func() s.Color { return tokens().Foreground }))
											})
											ui.Text(func() string { return fmt.Sprintf("%d", len(colItems.Get())) }).
												BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
												Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
										})

										ui.For(colItems, func(it kanbanIssue) string { return it.ID }, func(it kanbanIssue) {
											card := it
											ui.Column().
												BaseStyle(s.Width(s.Fill), s.Padding(8), s.Radius(10), s.BorderWidth(1), s.Gap(7), s.MinWidth(0)).
												Style(s.Dynamic(func() s.Attr {
													t := tokens()
													return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
												})).
												Children(func() {
													ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(4)).Children(func() {
														ui.Text(card.ID).BaseStyle(s.Font("monospace"), s.FontSize(10.5), s.FontFeatures("tnum")).
															Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
														kit.BadgeWith(card.Priority, kit.BadgeOptions{
															Tone: priorityTone(card.Priority),
															Size: kit.Small,
															Pill: true,
														})
													})

													ui.Text(card.Title).BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.LineHeight(1.35)).
														Style(s.TextColor(func() s.Color { return tokens().Foreground }))

													ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(4), s.MinWidth(0)).Children(func() {
														ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.MinWidth(0), s.Grow(1)).Children(func() {
															kit.AvatarWith(card.Assignee, kit.AvatarOptions{Size: kit.AvatarSM})
															kit.BadgeWith(card.Tag, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small})
														})
														ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
															kit.Button("Move "+card.ID+" left", kit.ButtonOptions{
																Variant: kit.Ghost,
																Size:    kit.Small,
																Override: kit.Override{
																	Content: kit.Slot{Render: func() ui.Element {
																		return ui.Icon(lucide.ChevronLeft()).BaseStyle(s.Size(13)).AccessHidden(true)
																	}},
																	Style: []s.Attr{s.Size(22), s.MinHeight(22), s.Padding(0), s.Radius(6)},
																},
															}).Disabled(ci == 0).OnClick(func() { moveIssue(card.ID, -1) })

															kit.Button("Move "+card.ID+" right", kit.ButtonOptions{
																Variant: kit.Ghost,
																Size:    kit.Small,
																Override: kit.Override{
																	Content: kit.Slot{Render: func() ui.Element {
																		return ui.Icon(lucide.ChevronRight()).BaseStyle(s.Size(13)).AccessHidden(true)
																	}},
																	Style: []s.Attr{s.Size(22), s.MinHeight(22), s.Padding(0), s.Radius(6)},
																},
															}).Disabled(ci == len(colNames)-1).OnClick(func() { moveIssue(card.ID, 1) })
														})
													})
												})
										})
									})
							}
						})
					})
				})
			},
		})

		kit.Dialog(dialogOpen, kit.ModalOptions{
			Title:       "Create issue",
			Description: "Add a new issue directly into Checkout v3.",
			Label:       "New issue dialog",
			Style:       []s.Attr{s.Width(420)},
			Footer: func() {
				kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
					dialogOpen.Set(false)
				})
				kit.Button("Create issue", kit.ButtonOptions{Variant: kit.Primary}).OnClick(submitNewIssue)
			},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				kit.TextInput(draftTitle, kit.InputOptions{
					Label:       "Issue title",
					Placeholder: "e.g. Support SEPA direct debit fallback",
					Style:       []s.Attr{s.Width(s.Fill)},
				})
				renderFieldError(draftErr)
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(10), s.Wrap(true), s.Width(s.Fill)).Children(func() {
					kit.Select(draftColumn, colNames, kit.SelectOptions{
						Label:   "Status column",
						Trigger: kit.Override{Style: []s.Attr{s.Grow(1), s.MinWidth(130)}},
					})
					kit.Select(draftPriority, []string{"Urgent", "High", "Medium", "Low"}, kit.SelectOptions{
						Label:   "Priority",
						Trigger: kit.Override{Style: []s.Attr{s.Grow(1), s.MinWidth(120)}},
					})
				})
				kit.Select(draftTag, []string{"Backend", "Frontend", "Security", "Payments"}, kit.SelectOptions{
					Label:   "Tag",
					Trigger: kit.Override{Style: []s.Attr{s.Width(s.Fill)}},
				})
			})
		})
	})
}

type projectTask struct {
	ID       string
	Title    string
	Assignee string
	Due      string
	Done     *ui.Signal[bool]
}

func renderProjectOverviewScreen() {
	tokens := kit.CurrentTokens()
	nav := ui.NewSignal("Checkout redesign")
	collapsed := ui.NewSignal(false)
	tab := ui.NewSignal(0) // 0=Overview, 1=Tasks, 2=Activity

	tasks := []projectTask{
		{ID: "t-1", Title: "Ship Apple Pay express checkout sheet", Assignee: "Jasmine Brooks", Due: "Nov 18", Done: ui.NewSignal(true)},
		{ID: "t-2", Title: "Verify idempotency keys across retry queue", Assignee: "Daniel Kim", Due: "Nov 22", Done: ui.NewSignal(true)},
		{ID: "t-3", Title: "Add Shop Pay & Link saved wallet autofill", Assignee: "Marcus Chen", Due: "Nov 28", Done: ui.NewSignal(false)},
		{ID: "t-4", Title: "Roll out postcode validation in UK & DE", Assignee: "Chloe Nguyen", Due: "Dec 03", Done: ui.NewSignal(false)},
		{ID: "t-5", Title: "Run final load test at 3x Black Friday RPS", Assignee: "Hannah Walsh", Due: "Dec 09", Done: ui.NewSignal(false)},
	}

	doneCount := ui.NewMemo(func() int {
		n := 0
		for _, t := range tasks {
			if t.Done.Get() {
				n++
			}
		}
		return n
	})
	openCount := ui.NewMemo(func() int { return len(tasks) - doneCount.Get() })
	completeRatio := ui.NewMemo(func() float64 {
		return float64(doneCount.Get()) / float64(len(tasks))
	})
	completePct := ui.NewMemo(func() int {
		return int(completeRatio.Get()*100 + 0.5)
	})

	events := []kit.TimelineItem{
		{ID: "ev-1", Actor: "Jasmine Brooks", Title: "Updated launch readiness checklist", Description: "Confirmed Stripe Radar webhook latency < 45ms", Time: "18m ago", Tone: kit.TimelineSuccess, Icon: lucide.CheckCircle2()},
		{ID: "ev-2", Actor: "Daniel Kim", Title: "Merged idempotency-v3 PR #418", Description: "Added collision guard on payment_intent retries", Time: "2h ago", Tone: kit.TimelineInfo, Icon: lucide.GitMerge()},
		{ID: "ev-3", Actor: "Marcus Chen", Title: "Attached Shop Pay wallet QA trace", Description: "Verified 1-click return flow on iOS Safari", Time: "5h ago", Tone: kit.TimelineNeutral, Icon: lucide.Paperclip()},
		{ID: "ev-4", Actor: "Chloe Nguyen", Title: "Flagged UK postcode edge case", Description: "Added fallback parser for BFPO postal codes", Time: "Yesterday", Tone: kit.TimelineWarning, Icon: lucide.AlertTriangle()},
	}

	team := []struct {
		Name  string
		Role  string
		Tasks int
	}{
		{"Jasmine Brooks", "Design lead", 2},
		{"Marcus Chen", "Product designer", 2},
		{"Daniel Kim", "Staff engineer", 4},
		{"Chloe Nguyen", "Data analyst", 2},
		{"Hannah Walsh", "QA lead", 2},
	}

	screenWindowFrame(680, func() {
		kit.Scaffold(kit.ScaffoldOptions{
			Embedded:          true,
			FullWidthTitleBar: false,
			SidebarWidth:      ui.NewSignal[float32](194),
			SidebarLimits:     ui.SplitLimits{FirstMin: 160, FirstMax: 240, SecondMin: 260},
			SidebarCollapsed:  collapsed,
			CompactWidth:      900,
			StartBar: kit.TitleBarOptions{
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7)).Children(func() {
						ui.Icon(lucide.Compass()).BaseStyle(s.Size(15)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground })).AccessHidden(true)
						ui.Text("Tidewater").BaseStyle(s.FontSize(13), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
				},
			},
			TitleBar: kit.TitleBarOptions{
				Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
				Embedded:  true,
				MinHeight: 46,
				Leading: func() {
					kit.SidebarToggle(collapsed, "Toggle project sidebar", kit.Override{})
					ui.Text(nav).BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				},
				Trailing: func() {
					kit.Button("Share", kit.ButtonOptions{
						Variant: kit.Secondary,
						Size:    kit.Small,
						Override: kit.Override{
							Leading: func() { ui.Icon(lucide.Share2()).BaseStyle(s.Size(13)).AccessHidden(true) },
							Style:   []s.Attr{s.MinHeight(30), s.Height(30), s.Radius(9)},
						},
					}).OnClick(notifyAction("Shared Checkout redesign brief"))
				},
			},
			Sidebar: func() {
				screenEmbeddedSidebar(nav, "Tidewater workspace", nil, nil, func() {
					kit.SidebarItem("Home", "Home", kit.SidebarItemOptions{Icon: lucide.Home()})
					kit.SidebarItem("My tasks", "My tasks", kit.SidebarItemOptions{Icon: lucide.CheckSquare(), Badge: "5"})
					kit.SidebarItem("Inbox", "Inbox", kit.SidebarItemOptions{Icon: lucide.Inbox(), Badge: "3"})

					screenSidebarHeading("Projects")
					kit.SidebarItem("Checkout redesign", "Checkout redesign", kit.SidebarItemOptions{Icon: lucide.Sparkles()})
					kit.SidebarItem("Mobile app 3.0", "Mobile app 3.0", kit.SidebarItemOptions{Icon: lucide.Smartphone()})
					kit.SidebarItem("Partner API", "Partner API", kit.SidebarItemOptions{Icon: lucide.Plug()})
					kit.SidebarItem("Brand refresh", "Brand refresh", kit.SidebarItemOptions{Icon: lucide.Layers()})
				})
			},
			Content: func() {
				kit.ScrollArea(kit.ScrollAreaOptions{
					FadeEdges: true,
					FadeColor: s.Palette.Background,
					Label:     "Project overview workspace",
					Style:     []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
				}, func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Start), s.Width(s.Fill), s.Padding(16), s.Gap(16), s.MinWidth(0)).Children(func() {
						// Main column
						ui.Column().BaseStyle(s.Grow(1), s.Basis(430), s.MinWidth(260), s.Gap(14)).Children(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(10)).Children(func() {
								blockSegmentedControl(tab, "Project sections", "Overview", "Tasks", "Activity")
								kit.BadgeWith("On track", kit.BadgeOptions{Tone: kit.BadgeSuccess, Pill: true, Dot: true})
							})

							ui.Column().BaseStyle(s.Gap(4)).Children(func() {
								ui.Text("Checkout redesign").
									BaseStyle(s.FontSize(20), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(-0.4)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Text("One-page checkout with saved cards, Apple Pay, and postcode autocomplete targeting +4% conversion.").
									BaseStyle(s.FontSize(13), s.LineHeight(1.45)).
									Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
							})

							// 3 live stat cards
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(10), s.Width(s.Fill)).Children(func() {
								kit.Surface(func() {
									ui.Text("Complete").BaseStyle(s.FontSize(11.5)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									ui.Text(func() string { return fmt.Sprintf("%d%%", completePct.Get()) }).
										BaseStyle(s.FontSize(22), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum")).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									kit.Progress(completeRatio, "Project completion")
								}, s.Grow(1), s.Basis(130), s.Padding(12), s.Gap(6), s.Radius(11))

								kit.StatCard("Open tasks", func() string {
									return fmt.Sprintf("%d", openCount.Get())
								}, kit.StatOptions{
									Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(130), s.Padding(12)}},
									Caption: "in current milestone",
								})

								kit.StatCard("Until launch", "30 days", kit.StatOptions{
									Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(130), s.Padding(12)}},
									Caption: "Target Sat, Dec 12",
								})
							})

							// Milestone checklist (Overview or Tasks tab)
							ui.Show(func() bool { return tab.Get() == 0 || tab.Get() == 1 }, func() {
								kit.Surface(func() {
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
										ui.Text("Milestone tasks").BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										ui.Text(func() string { return fmt.Sprintf("%d / %d completed", doneCount.Get(), len(tasks)) }).
											BaseStyle(s.FontSize(11.5), s.FontFeatures("tnum")).
											Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
									})
									ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
										for _, tsk := range tasks {
											task := tsk
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Padding(6, 8), s.Radius(8), s.Gap(8)).
												Style(s.Dynamic(func() s.Attr {
													t := tokens()
													return s.Of(s.Background(t.SurfaceMuted))
												})).
												Children(func() {
													kit.Checkbox(task.Done, task.Title, kit.CheckOptions{
														Override: kit.Override{Style: []s.Attr{s.Grow(1), s.MinWidth(0)}},
													})
													ui.Text(task.Due).BaseStyle(s.FontSize(11), s.FontFeatures("tnum"), s.NoShrink(true)).
														Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
												})
										}
									})
								}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))
							})

							// Activity Timeline (Overview or Activity tab)
							ui.Show(func() bool { return tab.Get() == 0 || tab.Get() == 2 }, func() {
								kit.Surface(func() {
									ui.Text("Activity").BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									kit.Timeline(events, kit.TimelineOptions{Label: "Project activity"})
								}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))
							})
						})

						// Right metadata column
						ui.Column().BaseStyle(s.Grow(1), s.Basis(210), s.MinWidth(190), s.MaxWidth(280), s.Gap(12)).Children(func() {
							kit.Surface(func() {
								ui.Text("Team").BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
									for _, m := range team {
										member := m
										ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0)).Children(func() {
												kit.AvatarWith(member.Name, kit.AvatarOptions{Size: kit.AvatarSM})
												ui.Column().BaseStyle(s.MinWidth(0), s.Grow(1)).Children(func() {
													ui.Text(member.Name).BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
														Style(s.TextColor(func() s.Color { return tokens().Foreground }))
													ui.Text(member.Role).BaseStyle(s.FontSize(10.5), s.SingleLine(true)).
														Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
												})
											})
											ui.Text(fmt.Sprintf("%d", member.Tasks)).BaseStyle(s.FontSize(11.5), s.FontFeatures("tnum"), s.NoShrink(true)).
												Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
										})
									}
								})
							}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))

							kit.PropertyList(func() {
								kit.KeyValue("Status", "On track", kit.Override{})
								kit.Separator()
								kit.KeyValue("Target", "Dec 12, 2026", kit.Override{})
								kit.Separator()
								kit.KeyValue("Cycle", "Q4 Release", kit.Override{})
								kit.Separator()
								kit.KeyValue("Lead", "Jasmine Brooks", kit.Override{})
							}, s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(12))
						})
					})
				})
			},
		})
	})
}
