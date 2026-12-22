package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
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
		ganttTimelinePage(),
	}
}

type kanbanIssue struct {
	ID       string
	Project  string
	Title    string
	Column   int // 0=Backlog, 1=Todo, 2=In progress, 3=In review
	Priority string
	Tag      string
	Assignee string
	Notes    string
	Subtasks []string
	Comments []string
}

type kanbanDragPhase uint8

const (
	kanbanDragIdle kanbanDragPhase = iota
	kanbanDragPending
	kanbanDragActive
)

type kanbanDropTarget struct {
	Valid   bool
	LaneIdx int
	CardIdx int
	LineY   float32
}

func sampleKanbanIssues() []kanbanIssue {
	return []kanbanIssue{
		{ID: "CHK-221", Project: "Checkout v3", Title: "Save cards for later with network tokens", Column: 0, Priority: "High", Tag: "Backend", Assignee: "Maya Lin", Notes: "Integrate Visa/MC network token provisioning with vault rotation.", Subtasks: []string{"Tokenize PAN on submit", "Verify fallback on expired cryptogram"}},
		{ID: "CHK-222", Project: "Checkout v3", Title: "Address autocomplete for UK postcodes", Column: 0, Priority: "Medium", Tag: "Frontend", Assignee: "Alex Rivera", Notes: "Support BFPO and Royal Mail PAF edge formats."},
		{ID: "CHK-210", Project: "Checkout v3", Title: "Apple Pay sheet on product pages", Column: 1, Priority: "Urgent", Tag: "Frontend", Assignee: "Sam Chen", Notes: "Bypass cart screen for single-SKU express buy."},
		{ID: "CHK-214", Project: "Checkout v3", Title: "Retry 3DS challenge when bank times out", Column: 1, Priority: "High", Tag: "Security", Assignee: "Chloe Nguyen", Notes: "Surface crisp recovery modal if ACS iframe exceeds 15s."},
		{ID: "CHK-208", Project: "Checkout v3", Title: "Split billing and shipping into separate steps", Column: 2, Priority: "High", Tag: "Frontend", Assignee: "Maya Lin", Notes: "Keep single-page feel while reducing cognitive load."},
		{ID: "CHK-211", Project: "Checkout v3", Title: "Idempotency keys for payment intents", Column: 2, Priority: "Urgent", Tag: "Backend", Assignee: "Daniel Kim", Notes: "Deduplicate client retries within 24h window."},
		{ID: "CHK-201", Project: "Checkout v3", Title: "Express checkout with Shop Pay and Link", Column: 3, Priority: "Medium", Tag: "Payments", Assignee: "Sam Chen", Notes: "Ready for release flag rollout at 25% traffic."},
		{ID: "CHK-204", Project: "Checkout v3", Title: "Fraud score webhook from Stripe Radar", Column: 3, Priority: "High", Tag: "Security", Assignee: "Daniel Kim", Notes: "Persist risk evaluation before capture."},
		{ID: "IOS-104", Project: "iOS 4.2", Title: "Dynamic Island live order tracker", Column: 0, Priority: "High", Tag: "Frontend", Assignee: "Maya Lin"},
		{ID: "IOS-108", Project: "iOS 4.2", Title: "Passkey biometric sign-in sheet", Column: 1, Priority: "Urgent", Tag: "Security", Assignee: "Sam Chen"},
		{ID: "IOS-112", Project: "iOS 4.2", Title: "Reduce cold launch Metal shader compile", Column: 2, Priority: "Medium", Tag: "Backend", Assignee: "Daniel Kim"},
		{ID: "PAY-301", Project: "Payments API", Title: "SEPA instant webhook signature v2", Column: 1, Priority: "Urgent", Tag: "Payments", Assignee: "Maya Lin"},
		{ID: "PAY-309", Project: "Payments API", Title: "Rate limit burst tokens for sandbox", Column: 2, Priority: "Medium", Tag: "Backend", Assignee: "Chloe Nguyen"},
		{ID: "DS-402", Project: "Design system", Title: "Oklab contrast tokens for data tables", Column: 1, Priority: "High", Tag: "Frontend", Assignee: "Alex Rivera"},
		{ID: "DS-407", Project: "Design system", Title: "Spring collapse motion for Scaffold", Column: 3, Priority: "Medium", Tag: "Frontend", Assignee: "Maya Lin"},
	}
}

func renderKanbanBoardScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	nav := ui.NewSignal("Checkout v3")
	collapsed := ui.NewSignal(false)
	query := ui.NewSignal("")
	priorityFilter := ui.NewSignal("All")
	dialogOpen := ui.NewSignal(false)
	shareOpen := ui.NewSignal(false)
	detailOpen := ui.NewSignal(false)
	selectedCardID := ui.NewSignal("")

	draftTitle := ui.NewSignal("")
	draftPriority := ui.NewSignal("High")
	draftColumn := ui.NewSignal("Todo")
	draftTag := ui.NewSignal("Backend")
	draftAssignee := ui.NewSignal("Maya Lin")
	draftErr := ui.NewSignal("")
	newComment := ui.NewSignal("")
	issueSeq := 224

	colNames := []string{"Backlog", "Todo", "In progress", "In review"}
	colIcons := []func() *ui.SVG{lucide.CircleDashed, lucide.Circle, lucide.Timer, lucide.Eye}

	issues := ui.NewSignalFunc(sampleKanbanIssues(), nil)

	// Explicit Drag & Drop state machine (zero Layout Shift, zero implicit bool combos)
	dragPhase := ui.NewSignal(kanbanDragIdle)
	dragSrcID := ui.NewSignal("")
	dragTarget := ui.NewSignal(kanbanDropTarget{})
	dragPointerWin := ui.NewSignal(ui.Point{})
	dragGrabOffset := ui.NewSignal(ui.Point{})
	dragCardSize := ui.NewSignal(ui.Size{Width: 264, Height: 108})
	var dragStartWin ui.Point
	var dragSrcLane, dragSrcIdx int
	var lastPointerWin ui.Point

	boardScroll := ui.NewScrollState()
	var boardScrollEl ui.Element
	laneScrolls := [4]*ui.ScrollState{ui.NewScrollState(), ui.NewScrollState(), ui.NewScrollState(), ui.NewScrollState()}
	var laneBoxEls [4]ui.Element
	var laneListEls [4]ui.Element
	cardEls := map[string]ui.Element{}

	matchesView := func(it kanbanIssue, activeNav string) bool {
		switch activeNav {
		case "My issues":
			return it.Assignee == "Maya Lin"
		case "Current cycle":
			return it.Project == "Checkout v3" || it.Priority == "Urgent"
		case "All issues":
			return true
		default:
			return it.Project == activeNav
		}
	}

	matchesIssue := func(it kanbanIssue, activeNav, q, prio string) bool {
		if !matchesView(it, activeNav) {
			return false
		}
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

	visibleColumnIssues := func(ci int) []kanbanIssue {
		activeNav := nav.Peek()
		q := query.Peek()
		pf := priorityFilter.Peek()
		var out []kanbanIssue
		for _, it := range issues.Peek() {
			if it.Column == ci && matchesIssue(it, activeNav, q, pf) {
				out = append(out, it)
			}
		}
		return out
	}

	recomputeDropTarget := func(winPt ui.Point) {
		bestLane := -1
		bestDist := float32(1e9)
		for ci := range colNames {
			el := laneBoxEls[ci]
			if !el.Valid() {
				continue
			}
			b := el.Bounds()
			if winPt.X >= b.X && winPt.X <= b.X+b.W {
				bestLane = ci
				break
			}
			cx := b.X + b.W*0.5
			if d := float32(math.Abs(float64(winPt.X - cx))); d < bestDist {
				bestDist = d
				bestLane = ci
			}
		}
		if bestLane < 0 {
			dragTarget.Set(kanbanDropTarget{})
			return
		}
		listEl := laneListEls[bestLane]
		var listTop float32
		if listEl.Valid() {
			listTop = listEl.Bounds().Y
		}
		colCards := visibleColumnIssues(bestLane)
		insertIdx := len(colCards)
		targetWinY := listTop + 6
		const gapHalf = float32(4)
		for i, card := range colCards {
			cel := cardEls[card.ID]
			if !cel.Valid() {
				continue
			}
			cb := cel.Bounds()
			if winPt.Y < cb.Y+cb.H*0.5 {
				insertIdx = i
				targetWinY = cb.Y - gapHalf
				break
			}
			targetWinY = cb.Y + cb.H + gapHalf
		}
		if len(colCards) == 0 {
			insertIdx = 0
			targetWinY = listTop + 8
		}
		lineY := max(float32(2), targetWinY-listTop)
		dragTarget.Set(kanbanDropTarget{
			Valid:   true,
			LaneIdx: bestLane,
			CardIdx: insertIdx,
			LineY:   lineY,
		})
	}

	var autoScrollLoop *ui.FrameLoop
	cancelDrag := func() {
		if autoScrollLoop != nil {
			autoScrollLoop.Stop()
		}
		dragPhase.Set(kanbanDragIdle)
		dragSrcID.Set("")
		dragTarget.Set(kanbanDropTarget{})
	}

	commitDrop := func() {
		tgt := dragTarget.Peek()
		srcID := dragSrcID.Peek()
		cancelDrag()
		if !tgt.Valid || srcID == "" {
			return
		}
		all := slices.Clone(issues.Peek())
		srcAllIdx := slices.IndexFunc(all, func(it kanbanIssue) bool { return it.ID == srcID })
		if srcAllIdx < 0 {
			return
		}
		moved := all[srcAllIdx]
		all = slices.Delete(all, srcAllIdx, srcAllIdx+1)
		moved.Column = tgt.LaneIdx

		// Find exact global insertion index corresponding to tgt.CardIdx among visible cards in tgt.LaneIdx
		dstVisIdx := tgt.CardIdx
		if tgt.LaneIdx == dragSrcLane && dstVisIdx > dragSrcIdx {
			dstVisIdx--
		}
		activeNav := nav.Peek()
		q := query.Peek()
		pf := priorityFilter.Peek()
		insertGlobal := len(all)
		seenInLane := 0
		for i, it := range all {
			if it.Column == tgt.LaneIdx && matchesIssue(it, activeNav, q, pf) {
				if seenInLane == dstVisIdx {
					insertGlobal = i
					break
				}
				seenInLane++
			}
		}
		if dstVisIdx == 0 && seenInLane == 0 {
			// Insert before any hidden cards or at start for empty visible column
			insertGlobal = 0
		}
		all = slices.Insert(all, insertGlobal, moved)
		issues.Set(all)
		win.Announce(fmt.Sprintf("Moved %s to %s", moved.ID, colNames[tgt.LaneIdx]))
	}

	autoScrollLoop = ui.OnFrame(func(f ui.Frame) bool {
		if dragPhase.Peek() != kanbanDragActive {
			return false
		}
		dt := min(float32(0.05), float32(f.Delta.Seconds()))
		if dt <= 0 {
			dt = 0.016
		}
		scrolled := false
		if boardScrollEl.Valid() {
			b := boardScrollEl.Bounds()
			const hEdge = float32(44)
			const maxSpeed = float32(480)
			var vx float32
			if lastPointerWin.X < b.X+hEdge {
				t := min(1, max(0, (b.X+hEdge-lastPointerWin.X)/hEdge))
				vx = -maxSpeed * t
			} else if lastPointerWin.X > b.X+b.W-hEdge {
				t := min(1, max(0, (lastPointerWin.X-(b.X+b.W-hEdge))/hEdge))
				vx = maxSpeed * t
			}
			if vx != 0 && boardScroll.MaxX() > 0 {
				nextX := max(0, min(boardScroll.MaxX(), boardScroll.X()+vx*dt))
				if nextX != boardScroll.X() {
					boardScroll.ScrollTo(nextX, 0)
					scrolled = true
				}
			}
		}
		tgt := dragTarget.Peek()
		if tgt.Valid && tgt.LaneIdx >= 0 && tgt.LaneIdx < len(laneBoxEls) {
			lel := laneBoxEls[tgt.LaneIdx]
			ls := laneScrolls[tgt.LaneIdx]
			if lel.Valid() && ls.MaxY() > 0 {
				b := lel.Bounds()
				const vEdge = float32(36)
				const maxVSpeed = float32(360)
				var vy float32
				if lastPointerWin.Y < b.Y+48+vEdge {
					t := min(1, max(0, (b.Y+48+vEdge-lastPointerWin.Y)/vEdge))
					vy = -maxVSpeed * t
				} else if lastPointerWin.Y > b.Y+b.H-vEdge {
					t := min(1, max(0, (lastPointerWin.Y-(b.Y+b.H-vEdge))/vEdge))
					vy = maxVSpeed * t
				}
				if vy != 0 {
					nextY := max(0, min(ls.MaxY(), ls.Y()+vy*dt))
					if nextY != ls.Y() {
						ls.ScrollTo(0, nextY)
						scrolled = true
					}
				}
			}
		}
		if scrolled {
			recomputeDropTarget(lastPointerWin)
		}
		return dragPhase.Peek() == kanbanDragActive
	})
	autoScrollLoop.Stop()

	ui.Shortcut(0, ui.KeyEscape, func() {
		if dragPhase.Peek() != kanbanDragIdle {
			cancelDrag()
			win.Announce("Drag cancelled")
		}
	})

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

	moveIssueToColumn := func(id string, targetCol int) {
		cur := slices.Clone(issues.Peek())
		for i := range cur {
			if cur[i].ID == id && targetCol >= 0 && targetCol < len(colNames) {
				cur[i].Column = targetCol
				issues.Set(cur)
				return
			}
		}
	}

	reorderIssueWithinColumn := func(id string, delta int) {
		cur := slices.Clone(issues.Peek())
		idx := slices.IndexFunc(cur, func(it kanbanIssue) bool { return it.ID == id })
		if idx < 0 {
			return
		}
		col := cur[idx].Column
		swapIdx := -1
		if delta < 0 {
			for i := idx - 1; i >= 0; i-- {
				if cur[i].Column == col {
					swapIdx = i
					break
				}
			}
		} else {
			for i := idx + 1; i < len(cur); i++ {
				if cur[i].Column == col {
					swapIdx = i
					break
				}
			}
		}
		if swapIdx >= 0 {
			cur[idx], cur[swapIdx] = cur[swapIdx], cur[idx]
			issues.Set(cur)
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
		proj := nav.Peek()
		prefix := "CHK"
		switch proj {
		case "iOS 4.2":
			prefix = "IOS"
		case "Payments API":
			prefix = "PAY"
		case "Design system":
			prefix = "DS"
		default:
			proj = "Checkout v3"
		}
		newCard := kanbanIssue{
			ID:       fmt.Sprintf("%s-%d", prefix, issueSeq),
			Project:  proj,
			Title:    title,
			Column:   colIdx,
			Priority: draftPriority.Peek(),
			Tag:      draftTag.Peek(),
			Assignee: draftAssignee.Peek(),
		}
		cur := slices.Clone(issues.Peek())
		cur = append([]kanbanIssue{newCard}, cur...)
		issues.Set(cur)
		draftTitle.Set("")
		draftErr.Set("")
		dialogOpen.Set(false)
		win.AddToast(ui.Toast{Title: "Created " + newCard.ID + " in " + colNames[colIdx], Type: "success"})
	}

	findIssue := func(id string) (kanbanIssue, bool) {
		for _, it := range issues.Peek() {
			if it.ID == id {
				return it, true
			}
		}
		return kanbanIssue{}, false
	}

	totalVisibleCount := func() int {
		activeNav := nav.Get()
		q := query.Get()
		pf := priorityFilter.Get()
		n := 0
		for _, it := range issues.Get() {
			if matchesIssue(it, activeNav, q, pf) {
				n++
			}
		}
		return n
	}

	screenAppScaffold(screenScaffoldConfig{
		Height:           680,
		SidebarWidth:     ui.NewSignal[float32](174),
		SidebarLimits:    ui.SplitLimits{FirstMin: 145, FirstMax: 220, SecondMin: 260},
		SidebarCollapsed: collapsed,
		BrandIcon:        lucide.Kanban,
		BrandName:        "Larkspur",
		TitleBar: kit.TitleBarOptions{
			Style:     []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Embedded:  true,
			MinHeight: 46,
			Leading: func() {
				kit.SidebarToggle(collapsed, "Toggle kanban sidebar", kit.Override{})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(nav).BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Text(func() string { return fmt.Sprintf("%d issues", totalVisibleCount()) }).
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
				}).OnClick(func() { shareOpen.Set(true) })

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
			screenEmbeddedSidebar(nav, "Kanban workspace", nil, nil, func(sidebar *kit.SidebarItems) {
				sidebar.Item("My issues", "My issues", kit.SidebarItemOptions{Icon: lucide.UserCheck(), Badge: "4"})
				sidebar.Item("Current cycle", "Current cycle", kit.SidebarItemOptions{Icon: lucide.RefreshCw()})
				sidebar.Item("All issues", "All issues", kit.SidebarItemOptions{Icon: lucide.Layers()})

				screenSidebarHeading("Projects")
				sidebar.Item("Checkout v3", "Checkout v3", kit.SidebarItemOptions{Icon: lucide.CreditCard()})
				sidebar.Item("iOS 4.2", "iOS 4.2", kit.SidebarItemOptions{Icon: lucide.Smartphone()})
				sidebar.Item("Payments API", "Payments API", kit.SidebarItemOptions{Icon: lucide.Webhook()})
				sidebar.Item("Design system", "Design system", kit.SidebarItemOptions{Icon: lucide.Palette()})
			})
		},
		Content: func() {
			ui.Watch(nav.Get, func(_, _ string) {
				boardScroll.ScrollTo(0, 0)
			})
			ui.Column().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(10, 12), s.Gap(10)).Children(func() {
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

				// Horizontal scrolling Kanban lanes with opaque GPU FadeEdges (fixed 284px column width, zero Wrap)
				boardScrollEl = kit.ScrollArea(kit.ScrollAreaOptions{
					Label:       "Kanban columns",
					Orientation: kit.ScrollHorizontal,
					FadeEdges:   true,
					FadeColor:   s.Palette.Background,
					FadeSize:    28,
					State:       boardScroll,
					Style:       []s.Attr{s.Width(s.Fill), s.Grow(1), s.MinHeight(0)},
				}, func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12), s.Width(s.Fit), s.Height(s.Fill), s.Padding(4, 2, 12, 2)).Children(func() {
						for colIdx, colTitle := range colNames {
							ci := colIdx
							title := colTitle
							colItems := ui.NewMemoFunc(func() []kanbanIssue {
								activeNav := nav.Get()
								q := query.Get()
								pf := priorityFilter.Get()
								var out []kanbanIssue
								for _, it := range issues.Get() {
									if it.Column == ci && matchesIssue(it, activeNav, q, pf) {
										out = append(out, it)
									}
								}
								return out
							}, nil)

							isDropLane := func() bool {
								t := dragTarget.Get()
								return dragPhase.Get() == kanbanDragActive && t.Valid && t.LaneIdx == ci
							}

							laneBoxEls[ci] = ui.Column().
								BaseStyle(s.Width(284), s.NoShrink(true), s.Height(s.Fill), s.Padding(10), s.Radius(12), s.BorderWidth(1.5), s.Gap(8)).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									if isDropLane() {
										return s.Of(s.Background(t.SurfaceMuted.MixOklab(t.Control.On, 0.06)), s.BorderColor(t.Control.On))
									}
									return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderSubtle))
								})).
								Children(func() {
									// Column header
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Padding(0, 2), s.NoShrink(true)).Children(func() {
										ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
											ui.Icon(colIcons[ci]()).BaseStyle(s.Size(13)).
												Style(s.TextColor(func() s.Color { return tokens().TextSecondary })).AccessHidden(true)
											ui.Text(title).BaseStyle(s.FontSize(12.5), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
												Style(s.TextColor(func() s.Color { return tokens().Foreground }))
											ui.Text(func() string { return fmt.Sprintf("%d", len(colItems.Get())) }).
												BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
												Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
										})
										kit.Button("Add to "+title, kit.ButtonOptions{
											Variant: kit.Ghost,
											Size:    kit.Small,
											Override: kit.Override{
												Content: kit.Slot{Render: func() ui.Element {
													return ui.Icon(lucide.Plus()).BaseStyle(s.Size(13)).AccessHidden(true)
												}},
												Style: []s.Attr{s.Size(24), s.MinHeight(24), s.Padding(0), s.Radius(6)},
											},
										}).OnClick(func() {
											draftColumn.Set(title)
											draftErr.Set("")
											dialogOpen.Set(true)
										})
									})

									// Lane vertical ScrollArea with FadeColorFunc matching SurfaceMuted
									kit.ScrollArea(kit.ScrollAreaOptions{
										Label:       title + " cards",
										Orientation: kit.ScrollVertical,
										FadeEdges:   true,
										FadeColorFunc: func() s.Color {
											return tokens().SurfaceMuted
										},
										FadeSize: 18,
										State:    laneScrolls[ci],
										Style:    []s.Attr{s.Grow(1), s.Width(s.Fill), s.MinHeight(0)},
									}, func() {
										laneListEls[ci] = ui.Column().
											BaseStyle(s.Position(s.Relative), s.Width(s.Fill), s.MinHeight(140), s.Gap(8), s.Padding(2, 0, 10, 0)).
											Children(func() {
												ui.Show(func() bool { return len(colItems.Get()) == 0 }, func() {
													ui.Box().
														BaseStyle(s.Width(s.Fill), s.MinHeight(104), s.Radius(10), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(12)).
														Style(s.Dynamic(func() s.Attr {
															t := tokens()
															return s.Of(s.BorderColor(t.BorderSubtle), s.TextColor(t.TextMuted))
														})).
														Children(func() {
															ui.Text("Drop issues here").BaseStyle(s.FontSize(11.5))
														})
												})

												colIDs := ui.NewMemoFunc(func() []string {
													items := colItems.Get()
													out := make([]string, len(items))
													for i, it := range items {
														out[i] = it.ID
													}
													return out
												}, slices.Equal[[]string])
												galleryIDList(colIDs, func(cardID string) {
													card, ok := findIssue(cardID)
													if !ok {
														return
													}
													liveCard := func() kanbanIssue {
														for _, it := range issues.Get() {
															if it.ID == cardID {
																return it
															}
														}
														return card
													}
													isDragSrc := func() bool {
														return dragPhase.Get() == kanbanDragActive && dragSrcID.Get() == card.ID
													}
													cardEl := ui.Column().
														Role(ui.RoleButton).
														Label(card.ID+" "+card.Title).
														BaseStyle(s.Width(s.Fill), s.Padding(10), s.Radius(10), s.BorderWidth(1), s.Gap(8), s.MinWidth(0), s.Cursor(s.CursorPointer)).
														Style(s.Dynamic(func() s.Attr {
															t := tokens()
															if selectedCardID.Get() == card.ID && detailOpen.Get() {
																return s.Of(s.Background(t.Surface), s.BorderColor(t.Control.On))
															}
															return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.Hover(s.BorderColor(t.BorderStrong)))
														})).
														Style(ui.LiveOpacity(func() float32 {
															if isDragSrc() {
																return 0.28
															}
															return 1
														}))
													cardEls[card.ID] = cardEl
													ui.OnCleanup(func() {
														if cardEls[card.ID] == cardEl {
															delete(cardEls, card.ID)
														}
													})

													cardEl.OnPointer(func(ev ui.PointerEvent) {
														switch ev.Kind {
														case ui.PointerPress:
															if ev.Button != 0 {
																return
															}
															cb := cardEl.Bounds()
															dragStartWin = ev.Window
															lastPointerWin = ev.Window
															dragSrcID.Set(card.ID)
															dragSrcLane = ci
															colCards := visibleColumnIssues(ci)
															dragSrcIdx = max(0, slices.IndexFunc(colCards, func(x kanbanIssue) bool { return x.ID == card.ID }))
															dragGrabOffset.Set(ui.Point{X: ev.Window.X - cb.X, Y: ev.Window.Y - cb.Y})
															dragCardSize.Set(ui.Size{Width: cb.W, Height: cb.H})
															dragPointerWin.Set(ev.Window)
															dragPhase.Set(kanbanDragPending)
														case ui.PointerMove:
															lastPointerWin = ev.Window
															p := dragPhase.Peek()
															if p == kanbanDragPending {
																dx := ev.Window.X - dragStartWin.X
																dy := ev.Window.Y - dragStartWin.Y
																if math.Hypot(float64(dx), float64(dy)) >= 4 {
																	dragPhase.Set(kanbanDragActive)
																	recomputeDropTarget(ev.Window)
																	autoScrollLoop.Start()
																}
															} else if p == kanbanDragActive {
																dragPointerWin.Set(ev.Window)
																recomputeDropTarget(ev.Window)
															}
														case ui.PointerRelease:
															p := dragPhase.Peek()
															if p == kanbanDragPending {
																cancelDrag()
																selectedCardID.Set(card.ID)
																detailOpen.Set(true)
															} else if p == kanbanDragActive {
																commitDrop()
															}
														case ui.PointerCancel:
															cancelDrag()
														}
													})

													cardEl.Children(func() {
														ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(4)).Children(func() {
															ui.Text(card.ID).BaseStyle(s.Font("monospace"), s.FontSize(10.5), s.FontFeatures("tnum")).
																Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
															kit.BadgeWith(card.Priority, kit.BadgeOptions{
																Tone: priorityTone(card.Priority),
																Size: kit.Small,
																Pill: true,
															})
														})

														ui.Text(func() string { return liveCard().Title }).BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.FontSize(12.5), s.FontWeight(kit.TypeScale.LabelWeight), s.LineHeight(1.35)).
															Style(s.TextColor(func() s.Color { return tokens().Foreground }))

														ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(4), s.MinWidth(0)).Children(func() {
															ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Grow(1)).Children(func() {
																kit.AvatarWith(card.Assignee, kit.AvatarOptions{Size: kit.AvatarSM})
																kit.BadgeWith(card.Tag, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small})
															})
															ui.Icon(lucide.GripVertical()).BaseStyle(s.Size(13), s.NoShrink(true)).
																Style(s.TextColor(func() s.Color { return tokens().TextMuted })).AccessHidden(true)
														})
													})
												})

												// 0-px Layout Shift insertion indicator line (absolute top relative to laneListEl)
												ui.Row().
													BaseStyle(s.Position(s.Absolute), s.Left(4), s.Right(4), s.ZIndex(10), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(0)).
													Style(s.Top(func() float32 { return dragTarget.Get().LineY })).
													Hidden(func() bool { return !isDropLane() }).
													PassThrough(true).IgnoreInput(true).AccessHidden(true).
													Children(func() {
														ui.Box().BaseStyle(s.Size(7), s.Radius(999), s.NoShrink(true)).
															Style(s.Background(func() s.Color { return tokens().Control.On }))
														ui.Box().BaseStyle(s.Grow(1), s.Height(2), s.Radius(999)).
															Style(s.Background(func() s.Color { return tokens().Control.On }))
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

	// Floating Ghost Card Overlay via ui.Overlay + LivePose
	ui.Overlay(func() {
		ui.Box().
			BaseStyle(s.Position(s.Absolute), s.Top(0), s.Left(0)).
			Style(ui.LivePose(func() s.Transform {
				p := dragPointerWin.Get()
				off := dragGrabOffset.Get()
				pose := s.Transform{
					X:      p.X - off.X,
					Y:      p.Y - off.Y,
					ScaleX: 1.02,
					ScaleY: 1.02,
					Rotate: -1.5,
				}
				if win.Preferences().ReduceMotion {
					pose.ScaleX, pose.ScaleY, pose.Rotate = 1, 1, 0
				}
				return pose
			})).
			Hidden(func() bool { return dragPhase.Get() != kanbanDragActive }).
			PassThrough(true).IgnoreInput(true).AccessHidden(true).
			Children(func() {
				galleryKeyedView(dragSrcID.Get, func(id string) {
					src, ok := findIssue(id)
					if !ok {
						return
					}
					sz := dragCardSize.Peek()
					ui.Column().
						BaseStyle(s.Width(max(220, sz.Width)), s.Padding(10), s.Radius(10), s.BorderWidth(1.5), s.Gap(8)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.SurfaceRaised), s.BorderColor(t.Control.On), t.Shadows.FloatingAttr())
						})).
						Children(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
								ui.Text(src.ID).BaseStyle(s.Font("monospace"), s.FontSize(10.5), s.FontFeatures("tnum")).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								kit.BadgeWith(src.Priority, kit.BadgeOptions{Tone: priorityTone(src.Priority), Size: kit.Small, Pill: true})
							})
							ui.Text(src.Title).BaseStyle(s.Width(s.Fill), s.FontSize(12.5), s.FontWeight(kit.TypeScale.LabelWeight), s.LineHeight(1.35)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
								kit.AvatarWith(src.Assignee, kit.AvatarOptions{Size: kit.AvatarSM})
								kit.BadgeWith(src.Tag, kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small})
							})
						})
				})
			})
	})

	// Card Detail & Edit Drawer
	kit.Drawer(detailOpen, kit.ModalOptions{
		Title: "Issue details",
		Label: "Kanban issue drawer",
		Style: []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
	}, func() {
		galleryKeyedView(selectedCardID.Get, func(id string) {
			card, ok := findIssue(id)
			if !ok {
				return
			}
			updateIssue := func(fn func(*kanbanIssue)) {
				cur := slices.Clone(issues.Peek())
				for i := range cur {
					if cur[i].ID == card.ID {
						fn(&cur[i])
						break
					}
				}
				issues.Set(cur)
			}
			titleSig := ui.NewSignal(card.Title)
			colSig := ui.NewSignal(colNames[card.Column])
			prioSig := ui.NewSignal(card.Priority)
			assgSig := ui.NewSignal(card.Assignee)
			notesSig := ui.NewSignal(card.Notes)

			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
					ui.Text(card.ID).BaseStyle(s.Font("monospace"), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight)).
						Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(4)).Children(func() {
						kit.Button("Move up", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { reorderIssueWithinColumn(card.ID, -1) })
						kit.Button("Move down", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { reorderIssueWithinColumn(card.ID, 1) })
					})
				})

				kit.Field("Title", kit.FieldOptions{}, func() {
					kit.TextInput(titleSig, kit.InputOptions{Label: "Edit issue title"}).OnSubmit(func() {
						if v := strings.TrimSpace(titleSig.Peek()); v != "" {
							updateIssue(func(it *kanbanIssue) { it.Title = v })
						}
					})
				})

				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(10), s.Wrap(true), s.Width(s.Fill)).Children(func() {
					kit.Select(colSig, colNames, kit.SelectOptions{
						Label:   "Issue status",
						Trigger: kit.Override{Style: []s.Attr{s.Grow(1), s.MinWidth(130)}},
						OnChange: func(next string) {
							if idx := slices.Index(colNames, next); idx >= 0 {
								moveIssueToColumn(card.ID, idx)
							}
						},
					})
					kit.Select(prioSig, []string{"Urgent", "High", "Medium", "Low"}, kit.SelectOptions{
						Label:   "Issue priority",
						Trigger: kit.Override{Style: []s.Attr{s.Grow(1), s.MinWidth(120)}},
						OnChange: func(next string) {
							updateIssue(func(it *kanbanIssue) { it.Priority = next })
						},
					})
				})

				kit.Field("Assignee", kit.FieldOptions{}, func() {
					kit.Select(assgSig, []string{"Maya Lin", "Alex Rivera", "Sam Chen", "Chloe Nguyen", "Daniel Kim"}, kit.SelectOptions{
						Label: "Issue assignee",
						OnChange: func(next string) {
							updateIssue(func(it *kanbanIssue) { it.Assignee = next })
						},
					})
				})

				kit.Field("Description", kit.FieldOptions{}, func() {
					kit.TextArea(notesSig, kit.InputOptions{Label: "Issue description"}).Lines(3, 6)
				})

				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
					kit.Button("Apply title & notes", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
						updateIssue(func(it *kanbanIssue) {
							if v := strings.TrimSpace(titleSig.Peek()); v != "" {
								it.Title = v
							}
							it.Notes = notesSig.Peek()
						})
						win.AddToast(ui.Toast{Title: "Updated " + card.ID, Type: "success"})
					})
					kit.Button("Delete issue", kit.ButtonOptions{Variant: kit.Danger, Size: kit.Small}).OnClick(func() {
						deleted := card
						cur := slices.DeleteFunc(slices.Clone(issues.Peek()), func(it kanbanIssue) bool { return it.ID == deleted.ID })
						issues.Set(cur)
						detailOpen.Set(false)
						win.AddToast(ui.Toast{
							ID:     "del-" + deleted.ID,
							Title:  "Deleted " + deleted.ID,
							Action: "Undo",
							OnAction: func() {
								issues.Set(append([]kanbanIssue{deleted}, issues.Peek()...))
							},
						})
					})
				})

				kit.Separator()
				ui.Text("Activity & comments").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				for _, cm := range card.Comments {
					ui.Text(cm).BaseStyle(s.FontSize(kit.TypeScale.XS), s.Padding(6, 8), s.Radius(8)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.SurfaceMuted), s.TextColor(t.TextSecondary))
						}))
				}
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Width(s.Fill)).Children(func() {
					kit.TextInput(newComment, kit.InputOptions{Label: "Add comment", Placeholder: "Leave a comment...", Style: []s.Attr{s.Grow(1)}})
					kit.Button("Post", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
						c := strings.TrimSpace(newComment.Peek())
						if c == "" {
							return
						}
						updateIssue(func(it *kanbanIssue) { it.Comments = append(slices.Clone(it.Comments), "Maya Lin: "+c) })
						newComment.Set("")
					})
				})
			})
		})
	})

	kit.Dialog(shareOpen, kit.ModalOptions{
		Title:       "Share board",
		Description: "Invite teammates or copy a direct link to this project board.",
		Label:       "Share kanban dialog",
		Style:       []s.Attr{s.Width(380)},
		Footer: func() {
			kit.Button("Close", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { shareOpen.Set(false) })
			kit.Button("Copy board link", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
				url := "https://app.larkspur.dev/boards/" + pageSlug(nav.Peek())
				win.WriteClipboardThen(url, func(_ error) {
					shareOpen.Set(false)
					win.AddToast(ui.Toast{Title: "Copied board link", Type: "success"})
				})
			})
		},
	}, func() {
		kit.PropertyList(func() {
			kit.KeyValue("Project", nav, kit.Override{})
			kit.Separator()
			kit.KeyValue("Access", "Workspace members · Can edit", kit.Override{})
		})
	})

	kit.Dialog(dialogOpen, kit.ModalOptions{
		Title:       "Create issue",
		Description: "Add a new issue directly into the active project.",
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
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(10), s.Wrap(true), s.Width(s.Fill)).Children(func() {
				kit.Select(draftTag, []string{"Backend", "Frontend", "Security", "Payments"}, kit.SelectOptions{
					Label:   "Tag",
					Trigger: kit.Override{Style: []s.Attr{s.Grow(1), s.MinWidth(130)}},
				})
				kit.Select(draftAssignee, []string{"Maya Lin", "Alex Rivera", "Sam Chen", "Chloe Nguyen", "Daniel Kim"}, kit.SelectOptions{
					Label:   "Assignee",
					Trigger: kit.Override{Style: []s.Attr{s.Grow(1), s.MinWidth(130)}},
				})
			})
		})
	})
}

type projectTask struct {
	ID       string
	Project  string
	Title    string
	Assignee string
	Due      string
	Done     *ui.Signal[bool]
}

func renderProjectOverviewScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	nav := ui.NewSignal("Checkout redesign")
	collapsed := ui.NewSignal(false)
	tab := ui.NewSignal(0) // 0=Overview, 1=Tasks, 2=Activity
	shareOpen := ui.NewSignal(false)
	newTaskTitle := ui.NewSignal("")
	newUpdateText := ui.NewSignal("")
	taskSeq := 12

	type projectMeta struct {
		Name    string
		Summary string
		Target  string
		Days    string
		Cycle   string
		Lead    string
		Status  *ui.Signal[string]
	}
	projects := map[string]projectMeta{
		"Checkout redesign": {
			Name: "Checkout redesign", Summary: "One-page checkout with saved cards, Apple Pay, and postcode autocomplete targeting +4% conversion.",
			Target: "Dec 12, 2026", Days: "30 days", Cycle: "Q4 Release", Lead: "Jasmine Brooks", Status: ui.NewSignal("On track"),
		},
		"Mobile app 3.0": {
			Name: "Mobile app 3.0", Summary: "Native passkey onboarding, offline cart sync, and Dynamic Island order progress.",
			Target: "Jan 18, 2027", Days: "44 days", Cycle: "Q1 Launch", Lead: "Marcus Chen", Status: ui.NewSignal("At risk"),
		},
		"Partner API": {
			Name: "Partner API", Summary: "Idempotent webhook delivery v2, OAuth client credentials, and per-tenant rate quotas.",
			Target: "Dec 28, 2026", Days: "19 days", Cycle: "Q4 Release", Lead: "Daniel Kim", Status: ui.NewSignal("On track"),
		},
		"Brand refresh": {
			Name: "Brand refresh", Summary: "Unified Oklab design tokens, five-color MyGo UI mark, and marketing docs redesign.",
			Target: "Nov 30, 2026", Days: "8 days", Cycle: "Q4 Sprint", Lead: "Chloe Nguyen", Status: ui.NewSignal("On track"),
		},
	}

	tasks := ui.NewSignalFunc([]projectTask{
		{ID: "t-1", Project: "Checkout redesign", Title: "Ship Apple Pay express checkout sheet", Assignee: "Jasmine Brooks", Due: "Nov 18", Done: ui.NewSignal(true)},
		{ID: "t-2", Project: "Checkout redesign", Title: "Verify idempotency keys across retry queue", Assignee: "Daniel Kim", Due: "Nov 22", Done: ui.NewSignal(true)},
		{ID: "t-3", Project: "Checkout redesign", Title: "Add Shop Pay & Link saved wallet autofill", Assignee: "Marcus Chen", Due: "Nov 28", Done: ui.NewSignal(false)},
		{ID: "t-4", Project: "Checkout redesign", Title: "Roll out postcode validation in UK & DE", Assignee: "Chloe Nguyen", Due: "Dec 03", Done: ui.NewSignal(false)},
		{ID: "t-5", Project: "Checkout redesign", Title: "Run final load test at 3x Black Friday RPS", Assignee: "Hannah Walsh", Due: "Dec 09", Done: ui.NewSignal(false)},
		{ID: "t-6", Project: "Mobile app 3.0", Title: "Adopt WebAuthn passkey prompt on iOS 19", Assignee: "Marcus Chen", Due: "Dec 14", Done: ui.NewSignal(true)},
		{ID: "t-7", Project: "Mobile app 3.0", Title: "Measure cold launch shader cache warm time", Assignee: "Daniel Kim", Due: "Dec 20", Done: ui.NewSignal(false)},
		{ID: "t-8", Project: "Partner API", Title: "Publish OpenAPI 3.1 webhook schema", Assignee: "Daniel Kim", Due: "Dec 11", Done: ui.NewSignal(true)},
		{ID: "t-9", Project: "Partner API", Title: "Add per-tenant token bucket limiter", Assignee: "Jasmine Brooks", Due: "Dec 15", Done: ui.NewSignal(false)},
		{ID: "t-10", Project: "Brand refresh", Title: "Ship light & dark hero collage assets", Assignee: "Chloe Nguyen", Due: "Nov 26", Done: ui.NewSignal(true)},
		{ID: "t-11", Project: "Brand refresh", Title: "Audit WCAG contrast across 8 accent palettes", Assignee: "Jasmine Brooks", Due: "Nov 29", Done: ui.NewSignal(false)},
	}, nil)

	events := ui.NewSignalFunc([]kit.TimelineItem{
		{ID: "ev-1", Actor: "Jasmine Brooks", Title: "Updated launch readiness checklist", Description: "Confirmed Stripe Radar webhook latency < 45ms", Time: "18m ago", Tone: kit.TimelineSuccess, Icon: lucide.CheckCircle2()},
		{ID: "ev-2", Actor: "Daniel Kim", Title: "Merged idempotency-v3 PR #418", Description: "Added collision guard on payment_intent retries", Time: "2h ago", Tone: kit.TimelineInfo, Icon: lucide.GitMerge()},
		{ID: "ev-3", Actor: "Marcus Chen", Title: "Attached Shop Pay wallet QA trace", Description: "Verified 1-click return flow on iOS Safari", Time: "5h ago", Tone: kit.TimelineNeutral, Icon: lucide.Paperclip()},
		{ID: "ev-4", Actor: "Chloe Nguyen", Title: "Flagged UK postcode edge case", Description: "Added fallback parser for BFPO postal codes", Time: "Yesterday", Tone: kit.TimelineWarning, Icon: lucide.AlertTriangle()},
	}, nil)

	metaFor := func(cur string) projectMeta {
		if m, ok := projects[cur]; ok {
			return m
		}
		return projects["Checkout redesign"]
	}
	activeMeta := func() projectMeta { return metaFor(nav.Get()) }

	visibleTasks := ui.NewMemoFunc(func() []projectTask {
		cur := nav.Get()
		all := tasks.Get()
		var out []projectTask
		for _, t := range all {
			switch cur {
			case "Home", "Inbox":
				out = append(out, t)
			case "My tasks":
				if t.Assignee == "Jasmine Brooks" {
					out = append(out, t)
				}
			default:
				if t.Project == cur {
					out = append(out, t)
				}
			}
		}
		return out
	}, nil)

	doneCount := ui.NewMemo(func() int {
		n := 0
		for _, t := range visibleTasks.Get() {
			if t.Done.Get() {
				n++
			}
		}
		return n
	})
	openCount := ui.NewMemo(func() int { return len(visibleTasks.Get()) - doneCount.Get() })
	completeRatio := ui.NewMemo(func() float64 {
		vt := visibleTasks.Get()
		if len(vt) == 0 {
			return 0
		}
		return float64(doneCount.Get()) / float64(len(vt))
	})
	completePct := ui.NewMemo(func() int {
		return int(completeRatio.Get()*100 + 0.5)
	})

	teamMembers := []struct{ Name, Role string }{
		{"Jasmine Brooks", "Design lead"},
		{"Marcus Chen", "Product designer"},
		{"Daniel Kim", "Staff engineer"},
		{"Chloe Nguyen", "Data analyst"},
		{"Hannah Walsh", "QA lead"},
	}

	openTasksFor := func(member string) int {
		n := 0
		for _, t := range visibleTasks.Get() {
			if t.Assignee == member && !t.Done.Get() {
				n++
			}
		}
		return n
	}

	screenAppScaffold(screenScaffoldConfig{
		Height:           680,
		SidebarWidth:     ui.NewSignal[float32](194),
		SidebarLimits:    ui.SplitLimits{FirstMin: 160, FirstMax: 240, SecondMin: 260},
		SidebarCollapsed: collapsed,
		ScrollContent:    true,
		ScrollLabel:      "Project overview workspace",
		BrandIcon:        lucide.Compass,
		BrandName:        "Tidewater",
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
				}).OnClick(func() { shareOpen.Set(true) })
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(nav, "Tidewater workspace", nil, nil, func(sidebar *kit.SidebarItems) {
				sidebar.Item("Home", "Home", kit.SidebarItemOptions{Icon: lucide.Home()})
				sidebar.Item("My tasks", "My tasks", kit.SidebarItemOptions{Icon: lucide.CheckSquare(), Badge: "3"})
				sidebar.Item("Inbox", "Inbox", kit.SidebarItemOptions{
					Icon: lucide.Inbox(),
					Trailing: func() {
						kit.BadgeWith(func() string { return fmt.Sprintf("%d", len(events.Get())) }, kit.BadgeOptions{
							Tone: kit.BadgeNeutral,
							Size: kit.Small,
							Pill: true,
						})
					},
				})

				screenSidebarHeading("Projects")
				sidebar.Item("Checkout redesign", "Checkout redesign", kit.SidebarItemOptions{Icon: lucide.Sparkles()})
				sidebar.Item("Mobile app 3.0", "Mobile app 3.0", kit.SidebarItemOptions{Icon: lucide.Smartphone()})
				sidebar.Item("Partner API", "Partner API", kit.SidebarItemOptions{Icon: lucide.Plug()})
				sidebar.Item("Brand refresh", "Brand refresh", kit.SidebarItemOptions{Icon: lucide.Layers()})
			})
		},
		Content: func() {
			screenSplitLayout(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Width(s.Fill), s.Gap(10)).Children(func() {
					blockSegmentedControl(tab, "Project sections", "Overview", "Tasks", "Activity")
					galleryKeyedView(nav.Get, func(cur string) {
						kit.Select(metaFor(cur).Status, []string{"On track", "At risk", "Off track"}, kit.SelectOptions{
							Label:   "Project health",
							Trigger: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Width(118)}},
						})
					})
				})

				ui.Column().BaseStyle(s.Gap(4)).Children(func() {
					ui.Text(func() string {
						cur := nav.Get()
						if cur == "Home" || cur == "My tasks" || cur == "Inbox" {
							return cur
						}
						return activeMeta().Name
					}).BaseStyle(s.FontSize(20), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(-0.4)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Text(func() string {
						switch nav.Get() {
						case "Home":
							return "Portfolio pulse across all 4 active product initiatives."
						case "My tasks":
							return "Tasks assigned directly to Jasmine Brooks across active milestones."
						case "Inbox":
							return "Recent milestone reviews, merged PRs, and team status notes."
						default:
							return activeMeta().Summary
						}
					}).BaseStyle(s.FontSize(13), s.LineHeight(1.45)).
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

					galleryKeyedView(nav.Get, func(cur string) {
						m := metaFor(cur)
						kit.StatCard("Until launch", func() string { return m.Days }, kit.StatOptions{
							Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(130), s.Padding(12)}},
							Caption: "Target " + m.Target,
						})
					})
				})

				// Milestone checklist (Overview or Tasks tab)
				ui.Show(func() bool { return tab.Get() == 0 || tab.Get() == 1 }, func() {
					kit.Surface(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
							ui.Text("Milestone tasks").BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Text(func() string { return fmt.Sprintf("%d / %d completed", doneCount.Get(), len(visibleTasks.Get())) }).
								BaseStyle(s.FontSize(11.5), s.FontFeatures("tnum")).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						})
						visibleTaskIDs := ui.NewMemoFunc(func() []string {
							items := visibleTasks.Get()
							out := make([]string, len(items))
							for i, t := range items {
								out[i] = t.ID
							}
							return out
						}, slices.Equal[[]string])
						ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
							galleryIDList(visibleTaskIDs, func(taskID string) {
								var task projectTask
								for _, t := range visibleTasks.Peek() {
									if t.ID == taskID {
										task = t
										break
									}
								}
								if task.ID == "" {
									return
								}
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
							})
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
							kit.TextInput(newTaskTitle, kit.InputOptions{Label: "Add task", Placeholder: "Add milestone task...", Style: []s.Attr{s.Grow(1)}})
							kit.Button("Add task", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
								title := strings.TrimSpace(newTaskTitle.Peek())
								if title == "" {
									return
								}
								taskSeq++
								proj := activeMeta().Name
								tasks.Set(append(slices.Clone(tasks.Peek()), projectTask{
									ID: fmt.Sprintf("t-%d", taskSeq), Project: proj, Title: title, Assignee: "Jasmine Brooks", Due: "Dec 14", Done: ui.NewSignal(false),
								}))
								newTaskTitle.Set("")
							})
						})
					}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))
				})

				// Activity Timeline (Overview or Activity tab)
				ui.Show(func() bool { return tab.Get() == 0 || tab.Get() == 2 }, func() {
					kit.Surface(func() {
						ui.Text("Activity").BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
							kit.TextInput(newUpdateText, kit.InputOptions{Label: "Post status update", Placeholder: "Share a milestone update...", Style: []s.Attr{s.Grow(1)}})
							kit.Button("Post update", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
								msg := strings.TrimSpace(newUpdateText.Peek())
								if msg == "" {
									return
								}
								taskSeq++
								next := append([]kit.TimelineItem{{
									ID: fmt.Sprintf("ev-%d", taskSeq), Actor: "Jasmine Brooks", Title: msg, Description: "Posted to " + activeMeta().Name, Time: "Just now", Tone: kit.TimelineInfo, Icon: lucide.MessageSquare(),
								}}, events.Peek()...)
								events.Set(next)
								newUpdateText.Set("")
							})
						})
						galleryKeyedView(func() string {
							return fmt.Sprintf("ev:%d", len(events.Get()))
						}, func(_ string) {
							kit.Timeline(events.Peek(), kit.TimelineOptions{Label: "Project activity"})
						})
					}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))
				})
			}, func() {
				kit.Surface(func() {
					ui.Text("Team").BaseStyle(s.FontSize(13.5), s.FontWeight(kit.TypeScale.HeadingWeight)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
						for _, m := range teamMembers {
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
								ui.Text(func() string { return fmt.Sprintf("%d", openTasksFor(member.Name)) }).
									BaseStyle(s.FontSize(11.5), s.FontFeatures("tnum"), s.NoShrink(true)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							})
						}
					})
				}, s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(12))

				kit.PropertyList(func() {
					kit.KeyValue("Status", func() string { return activeMeta().Status.Get() }, kit.Override{})
					kit.Separator()
					kit.KeyValue("Target", func() string { return activeMeta().Target }, kit.Override{})
					kit.Separator()
					kit.KeyValue("Cycle", func() string { return activeMeta().Cycle }, kit.Override{})
					kit.Separator()
					kit.KeyValue("Lead", func() string { return activeMeta().Lead }, kit.Override{})
				}, s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Radius(12))
			}, 430, 210)
		},
	})

	kit.Dialog(shareOpen, kit.ModalOptions{
		Title: "Share project brief",
		Label: "Share project dialog",
		Style: []s.Attr{s.Width(380)},
		Footer: func() {
			kit.Button("Close", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { shareOpen.Set(false) })
			kit.Button("Copy project link", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
				url := "https://app.tidewater.dev/projects/" + pageSlug(activeMeta().Name)
				win.WriteClipboardThen(url, func(_ error) {
					shareOpen.Set(false)
					win.AddToast(ui.Toast{Title: "Copied " + activeMeta().Name + " brief link", Type: "success"})
				})
			})
		},
	}, func() {
		kit.PropertyList(func() {
			kit.KeyValue("Project", func() string { return activeMeta().Name }, kit.Override{})
			kit.Separator()
			kit.KeyValue("Lead", func() string { return activeMeta().Lead }, kit.Override{})
			kit.Separator()
			kit.KeyValue("Permissions", "Workspace read & comment", kit.Override{})
		})
	})
}
