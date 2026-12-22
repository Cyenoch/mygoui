package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func calendarScreens() []*docPage {
	return []*docPage{
		{
			ID:       "WeekCalendar",
			Title:    "Week calendar",
			Summary:  "Desktop scheduling workspace with mini Calendar picker, calendar layer toggles, 5-day time grid, RSVP drawer, and event creation dialog.",
			Keywords: "week calendar schedule meetings time grid rsvp dialog calendar",
			Filename: "week_calendar.go",
			WhenToUse: []string{
				"Present multi-day team schedules with layer filtering, inline event creation, and invitation responses.",
			},
			Code: `kit.Calendar(selectedDate, "Jump to date")
kit.Drawer(eventDrawerOpen, kit.ModalOptions{Title: "Event details"}, detailFn)
kit.Dialog(newEventOpen, kit.ModalOptions{Title: "New event"}, formFn)`,
			Preview: func(_ int) { renderWeekCalendarScreen() },
		},
	}
}

func peopleScreens() []*docPage {
	return []*docPage{
		{
			ID:       "TeamDirectory",
			Title:    "Team directory",
			Summary:  "Organization directory with office timezone and department filters, Cards/Table toggle, member profile Drawer, and Invite dialog.",
			Keywords: "team directory people org office timezone avatar table drawer invite",
			Filename: "team_directory.go",
			WhenToUse: []string{
				"Browse distributed team members by office timezone and department with quick profile inspection and onboarding invites.",
			},
			Code: `kit.AvatarWith(member.Name, kit.AvatarOptions{Size: kit.AvatarMD, Status: kit.AvatarOnline})
galleryIDTable(memberIDs, cols, cellFn, kit.TableOptions{Label: "Team directory"})`,
			Preview: func(_ int) { renderTeamDirectoryScreen() },
		},
	}
}

func ganttTimelinePage() *docPage {
	return &docPage{
		ID:       "GanttTimeline",
		Title:    "Gantt timeline",
		Summary:  "Project roadmap application with horizontal GPU FadeEdges timeline, zoom scale switcher, Timeline/List toggle, and task schedule Drawer.",
		Keywords: "gantt timeline roadmap schedule dependencies milestones drawer",
		Filename: "gantt_timeline.go",
		WhenToUse: []string{
			"Coordinate multi-week engineering milestones, task dependencies, and schedule adjustments across projects.",
		},
		Code: `galleryHorizontalScroll("Gantt timeline grid", s.Palette.Background, barsFn)
kit.Drawer(drawerOpen, kit.ModalOptions{Title: "Task schedule"}, editorFn)`,
		Preview: func(_ int) { renderGanttTimelineScreen() },
	}
}

func renderGanttTimelineScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	nav := ui.NewSignal("Checkout v3")
	collapsed := ui.NewSignal(false)
	zoomMode := ui.NewSignal(1) // 0=Days, 1=Weeks, 2=Months
	viewMode := ui.NewSignal(0) // 0=Timeline, 1=List
	drawerOpen := ui.NewSignal(false)
	newTaskOpen := ui.NewSignal(false)
	selectedTaskID := ui.NewSignal("g-1")
	draftTitle := ui.NewSignal("")
	draftOwner := ui.NewSignal("Maya Lin")
	draftErr := ui.NewSignal("")

	type ganttTask struct {
		ID       string
		Project  string
		Title    string
		Owner    string
		StartW   int // 0..7
		SpanW    int // 1..4
		Progress float64
		Dep      string
		Status   string // On track, At risk, Done
	}
	tasks := ui.NewSignalFunc([]ganttTask{
		{"g-1", "Checkout v3", "Express Apple Pay token bridge", "Maya Lin", 0, 3, 100, "—", "Done"},
		{"g-2", "Checkout v3", "Idempotency key middleware v3", "Liam Chen", 1, 3, 75, "g-1", "On track"},
		{"g-3", "Checkout v3", "3DS2 challenge fallback flow", "Elena Vance", 3, 3, 45, "g-2", "At risk"},
		{"g-4", "Checkout v3", "Load test 12k RPS canary", "Samir Patel", 5, 2, 15, "g-3", "On track"},
		{"g-5", "iOS 4.2", "SwiftUI sheet transition polish", "Noah Kim", 0, 2, 100, "—", "Done"},
		{"g-6", "iOS 4.2", "Passkey sign-in biometrics", "Maya Lin", 2, 3, 60, "g-5", "On track"},
		{"g-7", "iOS 4.2", "TestFlight external beta", "Elena Vance", 5, 2, 0, "g-6", "On track"},
		{"g-8", "Platform Q4", "Zero-downtime shard rebalance", "Samir Patel", 1, 4, 55, "—", "At risk"},
		{"g-9", "Platform Q4", "OpenTelemetry span compression", "Liam Chen", 4, 3, 30, "g-8", "On track"},
	}, nil)
	nextTaskSeq := 10

	projectTaskIDs := ui.NewMemoFunc(func() []string {
		proj := nav.Get()
		var ids []string
		for _, t := range tasks.Get() {
			if t.Project == proj {
				ids = append(ids, t.ID)
			}
		}
		return ids
	}, slices.Equal[[]string])

	findTask := func(id string) ganttTask {
		for _, t := range tasks.Peek() {
			if t.ID == id {
				return t
			}
		}
		return ganttTask{}
	}
	updateTask := func(id string, fn func(*ganttTask)) {
		cur := slices.Clone(tasks.Peek())
		for i := range cur {
			if cur[i].ID == id {
				fn(&cur[i])
				break
			}
		}
		tasks.Set(cur)
	}

	colHeadersFor := func(z int) []string {
		switch z {
		case 0:
			return []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun", "Mon+"}
		case 2:
			return []string{"Oct", "Nov", "Dec", "Jan", "Feb", "Mar", "Apr", "May"}
		default:
			return []string{"W1", "W2", "W3", "W4", "W5", "W6", "W7", "W8"}
		}
	}

	screenAppScaffold(screenScaffoldConfig{
		Height:           660,
		SidebarWidth:     ui.NewSignal[float32](188),
		SidebarCollapsed: collapsed,
		BrandIcon:        lucide.GanttChart,
		BrandName:        "Roadmap",
		ScrollContent:    true,
		ScrollLabel:      "Gantt workspace",
		TitleBar: kit.TitleBarOptions{
			Embedded: true,
			Style:    []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Leading: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					kit.SidebarToggle(collapsed, "Toggle roadmap sidebar", kit.Override{})
					ui.Text(nav).BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			},
			Trailing: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					blockSegmentedControl(zoomMode, "Timeline scale", "Days", "Weeks", "Months")
					blockSegmentedControl(viewMode, "View mode", "Timeline", "List")
					kit.Button("New task", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
						draftTitle.Set("")
						draftErr.Set("")
						newTaskOpen.Set(true)
					})
				})
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(nav, "Roadmap projects", nil, func(*kit.SidebarItems) {
				ui.Text(func() string {
					return fmt.Sprintf("%d milestones", len(projectTaskIDs.Get()))
				}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			}, func(sidebar *kit.SidebarItems) {
				screenSidebarHeading("Active roadmaps")
				sidebar.Item("Checkout v3", "Checkout v3", kit.SidebarItemOptions{Icon: lucide.CreditCard()})
				sidebar.Item("iOS 4.2", "iOS 4.2", kit.SidebarItemOptions{Icon: lucide.Smartphone()})
				sidebar.Item("Platform Q4", "Platform Q4", kit.SidebarItemOptions{Icon: lucide.Server()})
			})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(14, 16), s.Gap(12), s.MinWidth(0)).Children(func() {
				galleryStatStrip([]galleryStatItem{
					{
						Label:   "Tasks in scope",
						Value:   func() string { return fmt.Sprintf("%d", len(projectTaskIDs.Get())) },
						Caption: "Click any bar to adjust schedule",
						Basis:   160,
					},
					{
						Label: "Avg completion",
						Value: func() string {
							ids := projectTaskIDs.Get()
							if len(ids) == 0 {
								return "0%"
							}
							var sum float64
							for _, id := range ids {
								sum += findTask(id).Progress
							}
							return fmt.Sprintf("%.0f%%", sum/float64(len(ids)))
						},
						Caption: "Weighted by active tasks",
						Basis:   160,
					},
					{
						Label: "At risk",
						Value: func() string {
							n := 0
							for _, id := range projectTaskIDs.Get() {
								if findTask(id).Status == "At risk" {
									n++
								}
							}
							return fmt.Sprintf("%d", n)
						},
						Caption: "Flagged dependencies",
						Basis:   160,
					},
				})

				galleryKeyedView(func() string {
					return fmt.Sprintf("%s:%d:%d", nav.Get(), viewMode.Get(), zoomMode.Get())
				}, func(_ string) {
					if viewMode.Peek() == 1 {
						cols := []ui.TableColumn{
							{Title: "Task", MinWidth: 180, Sortable: true},
							{Title: "Owner", Width: 112},
							{Title: "Window", Width: 88},
							{Title: "Progress", Width: 84, Align: s.End},
							{Title: "Status", Width: 92},
						}
						galleryIDTable(projectTaskIDs, cols, func(id string, col int) {
							t := findTask(id)
							switch col {
							case 0:
								ui.ButtonBase().Role(ui.RoleButton).Label("Edit "+t.Title).
									BaseStyle(s.Width(s.Fill), s.Align(s.Start), s.Cursor(s.CursorPointer)).
									OnClick(func() {
										selectedTaskID.Set(id)
										drawerOpen.Set(true)
									}).
									Children(func() {
										ui.Text(t.Title).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									})
							case 1:
								ui.Text(t.Owner).BaseStyle(s.FontSize(kit.TypeScale.XS)).Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
							case 2:
								ui.Text(fmt.Sprintf("W%d–W%d", t.StartW+1, t.StartW+t.SpanW)).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							case 3:
								ui.Text(fmt.Sprintf("%.0f%%", t.Progress)).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							case 4:
								tone := kit.BadgeSuccess
								if t.Status == "At risk" {
									tone = kit.BadgeWarning
								} else if t.Status == "On track" {
									tone = kit.BadgeSky
								}
								kit.BadgeWith(t.Status, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
							}
						}, kit.TableOptions{Label: "Roadmap task list", RowHeight: 44, Style: []s.Attr{s.Width(s.Fill), s.Height(250)}})
						return
					}

					cols := colHeadersFor(zoomMode.Peek())
					galleryHorizontalScroll("Gantt schedule lanes", s.Palette.Background, func() {
						ui.Column().BaseStyle(s.MinWidth(680), s.Width(s.Fill), s.Radius(12), s.BorderWidth(1), s.Overflow(s.Clip)).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
							})).
							Children(func() {
								ui.Row().
									BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8, 12), s.BorderWidth(0, 0, 1, 0), s.Gap(8)).
									Style(s.Dynamic(func() s.Attr {
										t := tokens()
										return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
									})).
									Children(func() {
										ui.Text("Deliverable").BaseStyle(s.Width(196), s.NoShrink(true), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
											Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
										for i, h := range cols {
											idx := i
											ui.Text(h).BaseStyle(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
												Style(s.TextColor(func() s.Color {
													if idx == 2 {
														return tokens().Accent
													}
													return tokens().TextMuted
												}))
										}
									})

								galleryIDList(projectTaskIDs, func(taskID string) {
									live := func() ganttTask {
										for _, it := range tasks.Get() {
											if it.ID == taskID {
												return it
											}
										}
										return findTask(taskID)
									}
									initial := findTask(taskID)
									ui.Row().
										BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8, 12), s.Gap(8), s.BorderWidth(0, 0, 1, 0)).
										Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().BorderSubtle) })).
										Children(func() {
											ui.Column().BaseStyle(s.Width(196), s.NoShrink(true), s.MinWidth(0), s.Gap(2)).Children(func() {
												ui.Text(initial.Title).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
													Style(s.TextColor(func() s.Color { return tokens().Foreground }))
												ui.Text(initial.Owner).BaseStyle(s.FontSize(11), s.SingleLine(true)).
													Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
											})
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.Basis(0), s.Height(30)).Children(func() {
												ui.Box().Style(s.Grow(func() float32 { return float32(max(0, live().StartW)) }), s.Basis(0))
												ui.ButtonBase().Role(ui.RoleButton).Label("Inspect "+initial.Title).
													BaseStyle(s.Height(26), s.Radius(7), s.BorderWidth(1), s.Overflow(s.Clip), s.Cursor(s.CursorPointer), s.Align(s.Start), s.Justify(s.Center), s.Padding(0, 8)).
													Style(
														s.Grow(func() float32 { return float32(max(1, live().SpanW)) }),
														s.Basis(0),
														s.Dynamic(func() s.Attr {
															t := tokens()
															cur := live()
															bg := t.Accent.Alpha(0.18)
															bd := t.Accent.Alpha(0.55)
															if cur.Status == "At risk" {
																bg = t.Warning.Alpha(0.20)
																bd = t.Warning
															} else if cur.Status == "Done" {
																bg = t.Success.Alpha(0.20)
																bd = t.Success
															}
															return s.Of(s.Background(bg), s.BorderColor(bd))
														}),
													).
													OnClick(func() {
														selectedTaskID.Set(taskID)
														drawerOpen.Set(true)
													}).
													Children(func() {
														ui.Text(func() string {
															return fmt.Sprintf("%.0f%%", live().Progress)
														}).BaseStyle(s.FontSize(11), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum"), s.SingleLine(true)).
															Style(s.TextColor(func() s.Color { return tokens().Foreground }))
													})
												ui.Box().Style(s.Grow(func() float32 { return float32(max(0, 8-live().StartW-live().SpanW)) }), s.Basis(0))
											})
										})
								})
							})
					})
				})
			})
		},
	})

	kit.Drawer(drawerOpen, kit.ModalOptions{
		Title: "Task schedule",
		Label: "Task schedule drawer",
		Style: []s.Attr{s.Width(380), s.MaxWidth(s.Percent(92))},
	}, func() {
		galleryKeyedView(func() string {
			t := findTask(selectedTaskID.Get())
			return fmt.Sprintf("%s:%d:%d:%.0f:%s", t.ID, t.StartW, t.SpanW, t.Progress, t.Status)
		}, func(_ string) {
			t := findTask(selectedTaskID.Peek())
			if t.ID == "" {
				return
			}
			progSig := ui.NewSignal(t.Progress)
			statusSig := ui.NewSignal(t.Status)
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Text(t.Title).BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				kit.PropertyList(func() {
					kit.KeyValue("Owner", t.Owner, kit.Override{})
					kit.Separator()
					kit.KeyValue("Window", fmt.Sprintf("W%d – W%d (%dw)", t.StartW+1, t.StartW+t.SpanW, t.SpanW), kit.Override{})
					kit.Separator()
					kit.KeyValue("Dependency", t.Dep, kit.Override{})
				})
				kit.Field("Completion (%)", kit.FieldOptions{}, func() {
					kit.Slider(progSig, kit.NumberOptions{Label: "Task completion", Min: 0, Max: 100, Step: 5})
				})
				kit.Field("Status", kit.FieldOptions{}, func() {
					kit.Select(statusSig, []string{"On track", "At risk", "Done"}, kit.SelectOptions{Label: "Task status"})
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Wrap(true)).Children(func() {
					kit.Button("Shift -1w", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
						Disabled(t.StartW <= 0).
						OnClick(func() {
							updateTask(t.ID, func(gt *ganttTask) {
								if gt.StartW > 0 {
									gt.StartW--
								}
							})
						})
					kit.Button("Shift +1w", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
						Disabled(t.StartW+t.SpanW >= 8).
						OnClick(func() {
							updateTask(t.ID, func(gt *ganttTask) {
								if gt.StartW+gt.SpanW < 8 {
									gt.StartW++
								}
							})
						})
				})
				kit.Button("Apply changes", kit.ButtonOptions{
					Variant:  kit.Primary,
					Override: kit.Override{Style: []s.Attr{s.Width(s.Fill)}},
				}).OnClick(func() {
					updateTask(t.ID, func(gt *ganttTask) {
						gt.Progress = progSig.Peek()
						gt.Status = statusSig.Peek()
					})
					drawerOpen.Set(false)
					win.AddToast(ui.Toast{Title: "Updated " + t.Title, Type: "success"})
				})
			})
		})
	})

	kit.Dialog(newTaskOpen, kit.ModalOptions{
		Title: "New roadmap task",
		Label: "New roadmap task dialog",
		Style: []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
	}, func() {
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
			kit.Field("Task title", kit.FieldOptions{}, func() {
				kit.TextInput(draftTitle, kit.InputOptions{Label: "Task title", Placeholder: "API rate limit audit"})
			})
			kit.Field("Owner", kit.FieldOptions{}, func() {
				kit.Select(draftOwner, []string{"Maya Lin", "Liam Chen", "Elena Vance", "Samir Patel"}, kit.SelectOptions{Label: "Task owner"})
			})
			renderFieldError(draftErr)
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
				kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { newTaskOpen.Set(false) })
				kit.Button("Add task", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
					title := strings.TrimSpace(draftTitle.Peek())
					if title == "" {
						draftErr.Set("Enter a task title.")
						return
					}
					nextTaskSeq++
					cur := slices.Clone(tasks.Peek())
					cur = append(cur, ganttTask{
						ID: fmt.Sprintf("g-%d", nextTaskSeq), Project: nav.Peek(), Title: title,
						Owner: draftOwner.Peek(), StartW: 2, SpanW: 2, Progress: 0, Dep: "—", Status: "On track",
					})
					tasks.Set(cur)
					newTaskOpen.Set(false)
				})
			})
		})
	})
}

func renderWeekCalendarScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	selectedDate := ui.NewSignal(time.Date(2026, 10, 14, 0, 0, 0, 0, time.UTC))
	collapsed := ui.NewSignal(false)
	viewMode := ui.NewSignal(0) // 0=Week, 1=Agenda
	weekOffset := ui.NewSignal(0)
	showEng := ui.NewSignal(true)
	showProd := ui.NewSignal(true)
	showFocus := ui.NewSignal(true)
	detailOpen := ui.NewSignal(false)
	createOpen := ui.NewSignal(false)
	activeEventID := ui.NewSignal("ev-1")
	draftTitle := ui.NewSignal("")
	draftDay := ui.NewSignal("Wed")
	draftHour := ui.NewSignal("14:00")
	draftCal := ui.NewSignal("Engineering")
	draftErr := ui.NewSignal("")

	type calEvent struct {
		ID       string
		Title    string
		Day      string // Mon..Fri
		Hour     string // 09:00..16:00
		Duration string
		Calendar string // Engineering, Product, Focus
		RSVP     string // Accepted, Tentative, Declined
		Location string
	}
	events := ui.NewSignalFunc([]calEvent{
		{"ev-1", "Architecture sync", "Mon", "10:00", "60m", "Engineering", "Accepted", "Room 4B / Meet"},
		{"ev-2", "Deep work: WASM budget", "Tue", "09:00", "120m", "Focus", "Accepted", "No meetings"},
		{"ev-3", "Design crit: Screens", "Wed", "11:00", "45m", "Product", "Tentative", "Figma Live"},
		{"ev-4", "Incident retro", "Thu", "14:00", "60m", "Engineering", "Accepted", "Huddle #ops"},
		{"ev-5", "Q4 roadmap lock", "Fri", "10:00", "60m", "Product", "Accepted", "Main stage"},
	}, nil)
	nextEvSeq := 6

	visibleEvents := ui.NewMemoFunc(func() []string {
		var ids []string
		for _, ev := range events.Get() {
			if (ev.Calendar == "Engineering" && showEng.Get()) ||
				(ev.Calendar == "Product" && showProd.Get()) ||
				(ev.Calendar == "Focus" && showFocus.Get()) {
				ids = append(ids, ev.ID)
			}
		}
		return ids
	}, slices.Equal[[]string])

	findEvent := func(id string) calEvent {
		for _, ev := range events.Peek() {
			if ev.ID == id {
				return ev
			}
		}
		return calEvent{}
	}
	calColor := func(cal string, t kit.Tokens) s.Color {
		switch cal {
		case "Product":
			return t.Accent
		case "Focus":
			return t.Success
		default:
			return t.Info
		}
	}

	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri"}
	hours := []string{"09:00", "10:00", "11:00", "13:00", "14:00", "15:00"}

	screenAppScaffold(screenScaffoldConfig{
		Height:           660,
		SidebarWidth:     ui.NewSignal[float32](320),
		SidebarLimits:    ui.SplitLimits{FirstMin: 248, FirstMax: 360, SecondMin: 260},
		SidebarCollapsed: collapsed,
		BrandIcon:        lucide.CalendarDays,
		BrandName:        "Calendar",
		ScrollContent:    true,
		ScrollLabel:      "Calendar schedule",
		TitleBar: kit.TitleBarOptions{
			Embedded: true,
			Style:    []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Leading: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
					kit.SidebarToggle(collapsed, "Toggle roadmap sidebar", kit.Override{})
					kit.Button("Today", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() { weekOffset.Set(0) })
					kit.Button("Prev week", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small, Override: kit.Override{Content: kit.Slot{Render: func() ui.Element {
						return ui.Icon(lucide.ChevronLeft()).BaseStyle(s.Size(14)).AccessHidden(true)
					}}}}).OnClick(func() { weekOffset.Set(weekOffset.Peek() - 1) })
					kit.Button("Next week", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small, Override: kit.Override{Content: kit.Slot{Render: func() ui.Element {
						return ui.Icon(lucide.ChevronRight()).BaseStyle(s.Size(14)).AccessHidden(true)
					}}}}).OnClick(func() { weekOffset.Set(weekOffset.Peek() + 1) })
					ui.Text(func() string {
						start := time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC).AddDate(0, 0, weekOffset.Get()*7)
						end := start.AddDate(0, 0, 4)
						return fmt.Sprintf("%s %d–%d", start.Format("Jan"), start.Day(), end.Day())
					}).BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.NoWrap(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			},
			Trailing: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					blockSegmentedControl(viewMode, "Calendar view", "Week", "Agenda")
					kit.Button("New event", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
						draftTitle.Set("")
						draftErr.Set("")
						createOpen.Set(true)
					})
				})
			},
		},
		Sidebar: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(10), s.Gap(12)).Children(func() {
				kit.Calendar(selectedDate, "Mini month calendar")
				kit.Separator()
				ui.Text("Calendars").BaseStyle(s.FontSize(11), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				kit.Checkbox(showEng, "Engineering", kit.CheckOptions{})
				kit.Checkbox(showProd, "Product", kit.CheckOptions{})
				kit.Checkbox(showFocus, "Focus time", kit.CheckOptions{})
			})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(14, 16), s.Gap(12), s.MinWidth(0)).Children(func() {
				galleryKeyedView(func() string {
					return fmt.Sprintf("v:%d:%d:%v:%v:%v:%d", viewMode.Get(), len(visibleEvents.Get()), showEng.Get(), showProd.Get(), showFocus.Get(), weekOffset.Get())
				}, func(_ string) {
					if viewMode.Peek() == 1 {
						ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
							galleryIDList(visibleEvents, func(evID string) {
								ev := findEvent(evID)
								kit.SurfaceMuted(func() {
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
										ui.Column().BaseStyle(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
											ui.Text(ev.Title).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
												Style(s.TextColor(func() s.Color { return tokens().Foreground }))
											ui.Text(fmt.Sprintf("%s · %s (%s) · %s", ev.Day, ev.Hour, ev.Duration, ev.Location)).
												BaseStyle(s.FontSize(kit.TypeScale.XS)).Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										})
										kit.BadgeWith(ev.RSVP, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
										kit.Button("Inspect", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
											activeEventID.Set(evID)
											detailOpen.Set(true)
										})
									})
								}, s.Width(s.Fill), s.Padding(10, 12), s.Radius(10))
							})
						})
						return
					}

					galleryHorizontalScroll("Week calendar grid", s.Palette.Background, func() {
						ui.Column().BaseStyle(s.MinWidth(660), s.Width(s.Fill), s.Radius(12), s.BorderWidth(1), s.Overflow(s.Clip)).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
							})).
							Children(func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8, 10), s.BorderWidth(0, 0, 1, 0), s.Gap(6)).
									Style(s.Dynamic(func() s.Attr {
										t := tokens()
										return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
									})).
									Children(func() {
										ui.Text("Time").BaseStyle(s.Width(52), s.NoShrink(true), s.FontSize(kit.TypeScale.XS)).
											Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
										for _, d := range days {
											ui.Text(d).BaseStyle(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
												Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										}
									})
								for _, hr := range hours {
									hour := hr
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.MinHeight(68), s.BorderWidth(0, 0, 1, 0), s.Gap(6), s.Padding(4, 10)).
										Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().BorderSubtle) })).
										Children(func() {
											ui.Text(hour).BaseStyle(s.Width(52), s.NoShrink(true), s.FontSize(11), s.FontFeatures("tnum")).
												Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
											for _, d := range days {
												day := d
												var slotEvents []calEvent
												for _, id := range visibleEvents.Peek() {
													ev := findEvent(id)
													if ev.Day == day && ev.Hour == hour {
														slotEvents = append(slotEvents, ev)
													}
												}
												ui.Column().BaseStyle(s.Grow(1), s.Basis(0), s.Gap(4)).Children(func() {
													if len(slotEvents) == 0 {
														ui.ButtonBase().Role(ui.RoleButton).Label(fmt.Sprintf("Schedule at %s %s", day, hour)).
															BaseStyle(s.Width(s.Fill), s.Height(58), s.Radius(6), s.Cursor(s.CursorPointer)).
															Style(s.Dynamic(func() s.Attr {
																return s.Hover(s.Background(tokens().SurfaceMuted))
															})).
															OnClick(func() {
																draftDay.Set(day)
																draftHour.Set(hour)
																draftTitle.Set("")
																draftErr.Set("")
																createOpen.Set(true)
															})
													} else {
														for _, ev := range slotEvents {
															e := ev
															ui.ButtonBase().Role(ui.RoleButton).Label(e.Title).
																BaseStyle(s.Direction(s.Vertical), s.Align(s.Start), s.Width(s.Fill), s.Padding(6, 8), s.Radius(7), s.BorderWidth(1), s.Gap(2), s.Cursor(s.CursorPointer)).
																Style(s.Dynamic(func() s.Attr {
																	t := tokens()
																	c := calColor(e.Calendar, t)
																	return s.Of(s.Background(c.Alpha(0.16)), s.BorderColor(c.Alpha(0.55)))
																})).
																OnClick(func() {
																	activeEventID.Set(e.ID)
																	detailOpen.Set(true)
																}).
																Children(func() {
																	ui.Text(e.Title).BaseStyle(s.FontSize(11.5), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true), s.Width(s.Fill)).
																		Style(s.TextColor(func() s.Color { return tokens().Foreground }))
																	ui.Text(e.Duration+" · "+e.RSVP).BaseStyle(s.FontSize(10), s.SingleLine(true)).
																		Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
																})
														}
													}
												})
											}
										})
								}
							})
					})
				})
			})
		},
	})

	kit.Drawer(detailOpen, kit.ModalOptions{
		Title: "Event details",
		Label: "Calendar event details",
		Style: []s.Attr{s.Width(360), s.MaxWidth(s.Percent(92))},
	}, func() {
		galleryKeyedView(func() string {
			e := findEvent(activeEventID.Get())
			return e.ID + ":" + e.RSVP
		}, func(_ string) {
			e := findEvent(activeEventID.Peek())
			if e.ID == "" {
				return
			}
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Text(e.Title).BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				kit.PropertyList(func() {
					kit.KeyValue("When", fmt.Sprintf("%s · %s (%s)", e.Day, e.Hour, e.Duration), kit.Override{})
					kit.Separator()
					kit.KeyValue("Calendar", e.Calendar, kit.Override{})
					kit.Separator()
					kit.KeyValue("Location", e.Location, kit.Override{})
					kit.Separator()
					kit.KeyValue("Your RSVP", e.RSVP, kit.Override{})
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8)).Children(func() {
					for _, resp := range []string{"Accepted", "Tentative", "Declined"} {
						r := resp
						kit.Button(r, kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							cur := slices.Clone(events.Peek())
							for i := range cur {
								if cur[i].ID == e.ID {
									cur[i].RSVP = r
									break
								}
							}
							events.Set(cur)
						})
					}
				})
				kit.Button("Delete event", kit.ButtonOptions{Variant: kit.Danger, Size: kit.Small}).OnClick(func() {
					prev := slices.Clone(events.Peek())
					events.Set(slices.DeleteFunc(slices.Clone(prev), func(it calEvent) bool { return it.ID == e.ID }))
					detailOpen.Set(false)
					win.AddToast(ui.Toast{
						Title:  "Removed " + e.Title,
						Action: "Undo",
						OnAction: func() {
							events.Set(prev)
						},
					})
				})
			})
		})
	})

	kit.Dialog(createOpen, kit.ModalOptions{
		Title: "New calendar event",
		Label: "New calendar event dialog",
		Style: []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
	}, func() {
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
			kit.Field("Title", kit.FieldOptions{}, func() {
				kit.TextInput(draftTitle, kit.InputOptions{Label: "Event title", Placeholder: "API design review"})
			})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Column().BaseStyle(s.Grow(1), s.Basis(0)).Children(func() {
					kit.Field("Day", kit.FieldOptions{}, func() {
						kit.Select(draftDay, days, kit.SelectOptions{Label: "Event day"})
					})
				})
				ui.Column().BaseStyle(s.Grow(1), s.Basis(0)).Children(func() {
					kit.Field("Time", kit.FieldOptions{}, func() {
						kit.Select(draftHour, hours, kit.SelectOptions{Label: "Event time"})
					})
				})
			})
			kit.Field("Calendar", kit.FieldOptions{}, func() {
				kit.Select(draftCal, []string{"Engineering", "Product", "Focus"}, kit.SelectOptions{Label: "Event calendar"})
			})
			renderFieldError(draftErr)
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
				kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { createOpen.Set(false) })
				kit.Button("Create event", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
					t := strings.TrimSpace(draftTitle.Peek())
					if t == "" {
						draftErr.Set("Enter an event title.")
						return
					}
					nextEvSeq++
					cur := slices.Clone(events.Peek())
					cur = append(cur, calEvent{
						ID: fmt.Sprintf("ev-%d", nextEvSeq), Title: t, Day: draftDay.Peek(), Hour: draftHour.Peek(),
						Duration: "45m", Calendar: draftCal.Peek(), RSVP: "Accepted", Location: "Meet link",
					})
					events.Set(cur)
					createOpen.Set(false)
				})
			})
		})
	})
}

func renderTeamDirectoryScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	officeNav := ui.NewSignal("All offices")
	deptFilter := ui.NewSignal("All")
	query := ui.NewSignal("")
	viewMode := ui.NewSignal(0) // 0=Cards, 1=Table
	collapsed := ui.NewSignal(false)
	profileOpen := ui.NewSignal(false)
	inviteOpen := ui.NewSignal(false)
	selectedMemberID := ui.NewSignal("tm-1")
	inviteName := ui.NewSignal("")
	inviteRole := ui.NewSignal("Staff Engineer")
	inviteOffice := ui.NewSignal("San Francisco")
	inviteErr := ui.NewSignal("")

	type teamMember struct {
		ID         string
		Name       string
		Role       string
		Department string
		Office     string
		LocalTime  string
		Status     string // Active, Remote, OOO
		ReportsTo  string
		Skills     []string
	}
	members := ui.NewSignalFunc([]teamMember{
		{"tm-1", "Maya Lin", "Principal Systems Engineer", "Engineering", "San Francisco", "09:40 PST", "Active", "CTO", []string{"Go", "WASM", "GPU"}},
		{"tm-2", "Liam Chen", "Staff Backend Engineer", "Engineering", "Berlin", "18:40 CET", "Remote", "Maya Lin", []string{"Postgres", "gRPC", "Sharding"}},
		{"tm-3", "Elena Vance", "Lead Product Designer", "Design", "San Francisco", "09:40 PST", "Active", "VP Design", []string{"Design Systems", "Motion", "Figma"}},
		{"tm-4", "Kenji Sato", "Site Reliability Lead", "Operations", "Tokyo", "01:40 JST", "OOO", "VP Infra", []string{"Kubernetes", "eBPF", "Prometheus"}},
		{"tm-5", "Amara Okafor", "Security Architect", "Engineering", "Berlin", "18:40 CET", "Active", "Maya Lin", []string{"SSO", "WebAuthn", "Crypto"}},
		{"tm-6", "Noah Kim", "iOS & Mobile Lead", "Engineering", "Tokyo", "01:40 JST", "Remote", "Maya Lin", []string{"SwiftUI", "Metal", "Accessibility"}},
	}, nil)
	nextMemberSeq := 7

	filteredIDs := ui.NewMemoFunc(func() []string {
		off := officeNav.Get()
		dept := deptFilter.Get()
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var ids []string
		for _, m := range members.Get() {
			if off != "All offices" && m.Office != off {
				continue
			}
			if dept != "All" && m.Department != dept {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(m.Name+" "+m.Role+" "+m.Department), q) {
				continue
			}
			ids = append(ids, m.ID)
		}
		return ids
	}, slices.Equal[[]string])

	findMember := func(id string) teamMember {
		for _, m := range members.Peek() {
			if m.ID == id {
				return m
			}
		}
		return teamMember{}
	}

	screenAppScaffold(screenScaffoldConfig{
		Height:           660,
		SidebarWidth:     ui.NewSignal[float32](194),
		SidebarCollapsed: collapsed,
		BrandIcon:        lucide.Users,
		BrandName:        "Directory",
		ScrollContent:    true,
		ScrollLabel:      "Team directory list",
		TitleBar: kit.TitleBarOptions{
			Embedded: true,
			Style:    []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Leading: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					kit.SidebarToggle(collapsed, "Toggle roadmap sidebar", kit.Override{})
					ui.Text(officeNav).BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			},
			Trailing: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					blockSegmentedControl(viewMode, "Directory layout", "Cards", "Table")
					kit.Button("Invite member", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
						inviteName.Set("")
						inviteErr.Set("")
						inviteOpen.Set(true)
					})
				})
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(officeNav, "Office locations", nil, func(*kit.SidebarItems) {
				ui.Text(func() string {
					return fmt.Sprintf("%d matching people", len(filteredIDs.Get()))
				}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			}, func(sidebar *kit.SidebarItems) {
				sidebar.Item("All offices", "All offices", kit.SidebarItemOptions{Icon: lucide.Globe()})
				screenSidebarHeading("Hubs & timezones")
				sidebar.Item("San Francisco", "San Francisco (PST)", kit.SidebarItemOptions{Icon: lucide.Building2()})
				sidebar.Item("Berlin", "Berlin (CET)", kit.SidebarItemOptions{Icon: lucide.Building2()})
				sidebar.Item("Tokyo", "Tokyo (JST)", kit.SidebarItemOptions{Icon: lucide.Building2()})
			})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(14, 16), s.Gap(12), s.MinWidth(0)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Width(s.Fill)).Children(func() {
					kit.SearchInput(query, kit.InputOptions{
						Label:       "Search team",
						Placeholder: "Search name or role...",
						Style:       []s.Attr{s.Grow(1), s.Basis(210), s.MinWidth(160)},
					})
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(6)).Children(func() {
						for _, d := range []string{"All", "Engineering", "Design", "Operations"} {
							dept := d
							renderPillOption(pillOption{
								Label:   dept,
								Active:  func() bool { return deptFilter.Get() == dept },
								OnClick: func() { deptFilter.Set(dept) },
							})
						}
					})
				})

				galleryKeyedView(func() string {
					return fmt.Sprintf("dir:%d", viewMode.Get())
				}, func(_ string) {
					if viewMode.Peek() == 1 {
						cols := []ui.TableColumn{
							{Title: "Member", MinWidth: 160, Sortable: true},
							{Title: "Role", MinWidth: 150},
							{Title: "Office", Width: 112},
							{Title: "Status", Width: 88},
						}
						galleryIDTable(filteredIDs, cols, func(id string, col int) {
							m := findMember(id)
							switch col {
							case 0:
								ui.ButtonBase().Role(ui.RoleButton).Label("Open "+m.Name).
									BaseStyle(s.Width(s.Fill), s.Align(s.Start), s.Cursor(s.CursorPointer)).
									OnClick(func() {
										selectedMemberID.Set(id)
										profileOpen.Set(true)
									}).
									Children(func() {
										ui.Text(m.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									})
							case 1:
								ui.Text(m.Role).BaseStyle(s.FontSize(kit.TypeScale.XS), s.SingleLine(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
							case 2:
								ui.Text(m.Office).BaseStyle(s.FontSize(kit.TypeScale.XS)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							case 3:
								tone := kit.BadgeSuccess
								if m.Status == "OOO" {
									tone = kit.BadgeWarning
								} else if m.Status == "Remote" {
									tone = kit.BadgeSky
								}
								kit.BadgeWith(m.Status, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
							}
						}, kit.TableOptions{Label: "Team members table", RowHeight: 44, Style: []s.Attr{s.Width(s.Fill), s.Height(290)}})
						return
					}

					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill)).Children(func() {
						galleryIDList(filteredIDs, func(id string) {
							m := findMember(id)
							ui.ButtonBase().Role(ui.RoleButton).Label("Profile "+m.Name).
								BaseStyle(s.Direction(s.Vertical), s.Align(s.Start), s.Grow(1), s.Basis(230), s.MinWidth(200), s.Padding(14), s.Gap(10), s.Radius(12), s.BorderWidth(1), s.Cursor(s.CursorPointer)).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong)))
								})).
								OnClick(func() {
									selectedMemberID.Set(id)
									profileOpen.Set(true)
								}).
								Children(func() {
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Width(s.Fill)).Children(func() {
										kit.AvatarWith(m.Name, kit.AvatarOptions{Size: kit.AvatarMD})
										ui.Column().BaseStyle(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
											ui.Text(m.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
												Style(s.TextColor(func() s.Color { return tokens().Foreground }))
											ui.Text(m.Role).BaseStyle(s.FontSize(11.5), s.SingleLine(true)).
												Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										})
									})
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
										ui.Text(m.Office+" · "+m.LocalTime).BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
											Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
										kit.BadgeWith(m.Status, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
									})
								})
						})
					})
				})
			})
		},
	})

	kit.Drawer(profileOpen, kit.ModalOptions{
		Title: "Member profile",
		Label: "Team member profile drawer",
		Style: []s.Attr{s.Width(360), s.MaxWidth(s.Percent(92))},
	}, func() {
		galleryKeyedView(func() string {
			m := findMember(selectedMemberID.Get())
			return m.ID + ":" + m.Status
		}, func(_ string) {
			m := findMember(selectedMemberID.Peek())
			if m.ID == "" {
				return
			}
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12)).Children(func() {
					kit.AvatarWith(m.Name, kit.AvatarOptions{Size: kit.AvatarMD})
					ui.Column().BaseStyle(s.Gap(2)).Children(func() {
						ui.Text(m.Name).BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(m.Role).BaseStyle(s.FontSize(kit.TypeScale.XS)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					})
				})
				kit.PropertyList(func() {
					kit.KeyValue("Department", m.Department, kit.Override{})
					kit.Separator()
					kit.KeyValue("Office", m.Office+" ("+m.LocalTime+")", kit.Override{})
					kit.Separator()
					kit.KeyValue("Reports to", m.ReportsTo, kit.Override{})
					kit.Separator()
					kit.KeyValue("Availability", m.Status, kit.Override{})
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(6)).Children(func() {
					for _, st := range []string{"Active", "Remote", "OOO"} {
						status := st
						kit.Button("Set "+status, kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							cur := slices.Clone(members.Peek())
							for i := range cur {
								if cur[i].ID == m.ID {
									cur[i].Status = status
									break
								}
							}
							members.Set(cur)
						})
					}
				})
			})
		})
	})

	kit.Dialog(inviteOpen, kit.ModalOptions{
		Title: "Invite team member",
		Label: "Invite team member dialog",
		Style: []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
	}, func() {
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
			kit.Field("Full name", kit.FieldOptions{}, func() {
				kit.TextInput(inviteName, kit.InputOptions{Label: "Member name", Placeholder: "Jordan Alvarez"})
			})
			kit.Field("Role", kit.FieldOptions{}, func() {
				kit.TextInput(inviteRole, kit.InputOptions{Label: "Member role", Placeholder: "Staff Engineer"})
			})
			kit.Field("Office", kit.FieldOptions{}, func() {
				kit.Select(inviteOffice, []string{"San Francisco", "Berlin", "Tokyo"}, kit.SelectOptions{Label: "Member office"})
			})
			renderFieldError(inviteErr)
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
				kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { inviteOpen.Set(false) })
				kit.Button("Send invite", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
					n := strings.TrimSpace(inviteName.Peek())
					if n == "" {
						inviteErr.Set("Enter a member name.")
						return
					}
					nextMemberSeq++
					cur := slices.Clone(members.Peek())
					cur = append(cur, teamMember{
						ID: fmt.Sprintf("tm-%d", nextMemberSeq), Name: n, Role: inviteRole.Peek(),
						Department: "Engineering", Office: inviteOffice.Peek(), LocalTime: "Local",
						Status: "Active", ReportsTo: "Maya Lin",
					})
					members.Set(cur)
					inviteOpen.Set(false)
					win.AddToast(ui.Toast{Title: "Invited " + n + " to directory", Type: "success"})
				})
			})
		})
	})
}
