package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func inboxSupportScreens() []*docPage {
	return []*docPage{
		{
			ID:       "InboxTriage",
			Title:    "Inbox triage",
			Summary:  "Three-pane customer triage workspace with unread/starred/archived queues, channel filters, ChatThread reply/note modes, and Undo archive.",
			Keywords: "inbox triage support customer chatthread unread starred archive",
			Filename: "inbox_triage.go",
			WhenToUse: []string{
				"Triage high-volume customer conversations with queue routing, quick replies, internal notes, and reversible archiving.",
			},
			Code: `kit.ChatThread(messages, kit.ChatThreadOptions{Height: 240, OnSend: sendFn})
galleryIDList(threadIDs, renderRowFn)`,
			Preview: func(_ int) { renderInboxTriageScreen() },
		},
		{
			ID:       "HelpCenter",
			Title:    "Help center",
			Summary:  "Knowledge base studio with instant article search, category filtering, MarkdownView reader, inline editor, and helpfulness voting.",
			Keywords: "help center docs knowledge base markdownview search feedback articles",
			Filename: "help_center.go",
			WhenToUse: []string{
				"Author, preview, and organize self-serve documentation with live search and reader feedback signals.",
			},
			Code: `kit.SearchInput(query, kit.InputOptions{Placeholder: "Search articles..."})
kit.MarkdownView(articleBody, kit.MarkdownOptions{})`,
			Preview: func(_ int) { renderHelpCenterScreen() },
		},
	}
}

func commerceScreens() []*docPage {
	return []*docPage{
		{
			ID:       "InvoiceStudio",
			Title:    "Invoice studio",
			Summary:  "Interactive billing studio with editable line items, currency and tax-rate controls, live WYSIWYG invoice preview, and payment recording.",
			Keywords: "invoice studio billing line items tax currency preview payment dialog",
			Filename: "invoice_studio.go",
			WhenToUse: []string{
				"Create, edit, and preview itemized customer invoices with live tax/discount calculation and payment status tracking.",
			},
			Code: `kit.Stepper(taxPct, kit.NumberOptions{Label: "Tax (%)", Min: 0, Max: 25, Step: 1})
kit.AnimatedCounter(totalDue, kit.AnimatedCounterOptions{Prefix: "$", Decimals: 2})`,
			Preview: func(_ int) { renderInvoiceStudioScreen() },
		},
	}
}

func renderInboxTriageScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	queueNav := ui.NewSignal("All open")
	channelFilter := ui.NewSignal("All")
	collapsed := ui.NewSignal(false)
	activeID := ui.NewSignal("inb-1")
	replyMode := ui.NewSignal(0) // 0=Public reply, 1=Internal note

	type inboxThread struct {
		ID       string
		Sender   string
		Company  string
		Plan     string
		MRR      string
		Subject  string
		Channel  string // Email, Chat, GitHub
		Time     string
		Unread   bool
		Starred  bool
		Archived bool
		Messages []kit.ChatMessage
	}
	threads := ui.NewSignalFunc([]inboxThread{
		{
			ID: "inb-1", Sender: "Clara Lindqvist", Company: "Nordic Freight", Plan: "Enterprise", MRR: "$2,400/mo",
			Subject: "SSO metadata XML rotation failing on eu-west", Channel: "Email", Time: "4m", Unread: true, Starred: true,
			Messages: []kit.ChatMessage{
				{ID: "im-1", Author: "Clara Lindqvist", Role: kit.ChatUser, Timestamp: "10:12", Text: "We uploaded our new Okta IdP certificate, but eu-west nodes still return 401 invalid_signature."},
				{ID: "im-2", Author: "Maya Lin", Role: kit.ChatAssistant, Timestamp: "10:15", Text: "Checking eu-west SAML cache TTL — looks like edge workers hold metadata for 15 minutes unless flushed."},
			},
		},
		{
			ID: "inb-2", Sender: "Devon Brooks", Company: "Kestrel Labs", Plan: "Growth", MRR: "$490/mo",
			Subject: "Seat overage alert after adding CI bots", Channel: "Chat", Time: "22m", Unread: true,
			Messages: []kit.ChatMessage{
				{ID: "im-3", Author: "Devon Brooks", Role: kit.ChatUser, Timestamp: "09:54", Text: "Do service accounts count toward billable seats on the Growth plan?"},
			},
		},
		{
			ID: "inb-3", Sender: "Sora Takahashi", Company: "Aether Robotics", Plan: "Scale", MRR: "$1,150/mo",
			Subject: "Webhook retry backoff headers missing v2", Channel: "GitHub", Time: "1h", Starred: true,
			Messages: []kit.ChatMessage{
				{ID: "im-4", Author: "Sora Takahashi", Role: kit.ChatUser, Timestamp: "09:10", Text: "Our receiver logs show X-Retry-Attempt is omitted on the third exponential attempt."},
			},
		},
		{
			ID: "inb-4", Sender: "Hannah Meyer", Company: "Veridian Bio", Plan: "Starter", MRR: "$49/mo",
			Subject: "Invoice PDF tax ID update for Q3", Channel: "Email", Time: "3h", Archived: true,
			Messages: []kit.ChatMessage{
				{ID: "im-5", Author: "Hannah Meyer", Role: kit.ChatUser, Timestamp: "07:05", Text: "Please add DE318492011 to our billing profile."},
				{ID: "im-6", Author: "Billing Desk", Role: kit.ChatAssistant, Timestamp: "07:20", Text: "Updated and re-issued INV-2026-09."},
			},
		},
	}, nil)
	msgSeq := 7

	visibleIDs := ui.NewMemoFunc(func() []string {
		q := queueNav.Get()
		ch := channelFilter.Get()
		var ids []string
		for _, th := range threads.Get() {
			switch q {
			case "Unread":
				if !th.Unread || th.Archived {
					continue
				}
			case "Starred":
				if !th.Starred || th.Archived {
					continue
				}
			case "Archived":
				if !th.Archived {
					continue
				}
			default:
				if th.Archived {
					continue
				}
			}
			if ch != "All" && th.Channel != ch {
				continue
			}
			ids = append(ids, th.ID)
		}
		return ids
	}, slices.Equal[[]string])

	findThread := func(id string) inboxThread {
		for _, th := range threads.Peek() {
			if th.ID == id {
				return th
			}
		}
		return inboxThread{}
	}
	currentThread := func() inboxThread {
		id := activeID.Get()
		for _, th := range threads.Get() {
			if th.ID == id {
				return th
			}
		}
		vis := visibleIDs.Get()
		if len(vis) > 0 {
			return findThread(vis[0])
		}
		return inboxThread{}
	}
	mutateThread := func(id string, fn func(*inboxThread)) {
		cur := slices.Clone(threads.Peek())
		for i := range cur {
			if cur[i].ID == id {
				fn(&cur[i])
				break
			}
		}
		threads.Set(cur)
	}
	activeMsgs := ui.NewMemoFunc(func() []kit.ChatMessage {
		return currentThread().Messages
	}, nil)

	screenAppScaffold(screenScaffoldConfig{
		Height:           660,
		SidebarWidth:     ui.NewSignal[float32](186),
		SidebarCollapsed: collapsed,
		BrandIcon:        lucide.Inbox,
		BrandName:        "Triage",
		ScrollContent:    true,
		ScrollLabel:      "Inbox triage workspace",
		TitleBar: kit.TitleBarOptions{
			Embedded: true,
			Style:    []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Leading: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					kit.SidebarToggle(collapsed, "Toggle inbox sidebar", kit.Override{})
					ui.Text(queueNav).BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			},
			Trailing: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					kit.Button(func() string {
						if currentThread().Unread {
							return "Mark read"
						}
						return "Mark unread"
					}, kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
						Disabled(func() bool { return currentThread().ID == "" }).
						OnClick(func() {
							th := currentThread()
							mutateThread(th.ID, func(it *inboxThread) { it.Unread = !it.Unread })
						})
					kit.Button(func() string {
						if currentThread().Archived {
							return "Restore"
						}
						return "Archive"
					}, kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
						Disabled(func() bool { return currentThread().ID == "" }).
						OnClick(func() {
							th := currentThread()
							prev := slices.Clone(threads.Peek())
							mutateThread(th.ID, func(it *inboxThread) { it.Archived = !it.Archived })
							win.AddToast(ui.Toast{
								Title:  "Updated " + th.Sender,
								Action: "Undo",
								OnAction: func() {
									threads.Set(prev)
								},
							})
						})
				})
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(queueNav, "Inbox queues", nil, nil, func(sidebar *kit.SidebarItems) {
				sidebar.Item("All open", "All open", kit.SidebarItemOptions{Icon: lucide.Inbox()})
				sidebar.Item("Unread", "Unread", kit.SidebarItemOptions{Icon: lucide.MailOpen()})
				sidebar.Item("Starred", "Starred", kit.SidebarItemOptions{Icon: lucide.Star()})
				sidebar.Item("Archived", "Archived", kit.SidebarItemOptions{Icon: lucide.Archive()})
			})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(12, 14), s.Gap(10), s.MinWidth(0)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(6), s.Width(s.Fill)).Children(func() {
					for _, ch := range []string{"All", "Email", "Chat", "GitHub"} {
						channel := ch
						renderPillOption(pillOption{
							Label:   channel,
							Active:  func() bool { return channelFilter.Get() == channel },
							OnClick: func() { channelFilter.Set(channel) },
						})
					}
				})

				screenSplitLayout(
					func() {
						ui.Show(func() bool { return len(visibleIDs.Get()) == 0 }, func() {
							kit.EmptyState("Queue cleared", kit.NoticeOptions{
								Description: "No conversations match this queue and channel filter.",
								Override: kit.Override{Trailing: func() {
									kit.Button("View all open", kit.ButtonOptions{Size: kit.Small}).OnClick(func() {
										queueNav.Set("All open")
										channelFilter.Set("All")
									})
								}},
							})
						}, func() {
							ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(6)).Children(func() {
								galleryIDList(visibleIDs, func(tid string) {
									initial := findThread(tid)
									live := func() inboxThread {
										for _, it := range threads.Get() {
											if it.ID == tid {
												return it
											}
										}
										return initial
									}
									ui.ButtonBase().Role(ui.RoleRadio).Label("Open "+initial.Subject).
										Checked(func() bool { return currentThread().ID == tid }).
										BaseStyle(s.Direction(s.Vertical), s.Align(s.Start), s.Width(s.Fill), s.Padding(10, 12), s.Gap(4), s.Radius(10), s.BorderWidth(1), s.Cursor(s.CursorPointer)).
										Style(s.Dynamic(func() s.Attr {
											t := tokens()
											if currentThread().ID == tid {
												return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Foreground))
											}
											return s.Of(s.Background(t.Surface), s.BorderColor(t.BorderSubtle))
										})).
										OnClick(func() {
											activeID.Set(tid)
											mutateThread(tid, func(it *inboxThread) { it.Unread = false })
										}).
										Children(func() {
											ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(6)).Children(func() {
												ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
													ui.Box().BaseStyle(s.Size(6), s.Radius(999), s.NoShrink(true)).
														Hidden(func() bool { return !live().Unread }).
														Style(s.Background(func() s.Color { return tokens().Accent }))
													ui.Text(initial.Sender).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
														Style(s.TextColor(func() s.Color { return tokens().Foreground }))
												})
												ui.Text(initial.Channel+" · "+initial.Time).BaseStyle(s.FontSize(11), s.NoShrink(true)).
													Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
											})
											ui.Text(initial.Subject).BaseStyle(s.FontSize(kit.TypeScale.SM), s.SingleLine(true), s.Width(s.Fill)).
												Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										})
								})
							})
						})
					},
					func() {
						ui.Show(func() bool { return currentThread().ID != "" }, func() {
							kit.Card("", kit.CardOptions{
								Style: []s.Attr{s.Width(s.Fill)},
							}, func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
									ui.Text(func() string { return currentThread().Subject }).
										BaseStyle(s.FontSize(kit.TypeScale.Base), s.FontWeight(kit.TypeScale.HeadingWeight), s.Grow(1), s.MinWidth(0)).
										Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									kit.Button(func() string {
										if currentThread().Starred {
											return "Starred ★"
										}
										return "Star"
									}, kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
										th := currentThread()
										mutateThread(th.ID, func(it *inboxThread) { it.Starred = !it.Starred })
									})
								})
								kit.PropertyList(func() {
									kit.KeyValue("Customer", func() string {
										th := currentThread()
										return th.Company + " (" + th.Plan + ")"
									}, kit.Override{})
									kit.Separator()
									kit.KeyValue("MRR", func() string { return currentThread().MRR }, kit.Override{})
								})
								blockSegmentedControl(replyMode, "Reply mode", "Public reply", "Internal note")
								kit.ChatThread(activeMsgs, kit.ChatThreadOptions{
									Label:       "Conversation thread",
									Height:      210,
									Placeholder: "Write a reply or internal note...",
									OnSend: func(text string) {
										trimmed := strings.TrimSpace(text)
										if trimmed == "" {
											return
										}
										th := currentThread()
										if th.ID == "" {
											return
										}
										msgSeq++
										prefix := ""
										if replyMode.Peek() == 1 {
											prefix = "[Internal note] "
										}
										mutateThread(th.ID, func(it *inboxThread) {
											it.Messages = append(slices.Clone(it.Messages), kit.ChatMessage{
												ID:        fmt.Sprintf("im-%d", msgSeq),
												Author:    "You",
												Role:      kit.ChatAssistant,
												Timestamp: "Now",
												Text:      prefix + trimmed,
											})
										})
									},
								})
							})
						})
					},
					260, 340,
				)
			})
		},
	})
}

func renderHelpCenterScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	catNav := ui.NewSignal("All articles")
	query := ui.NewSignal("")
	collapsed := ui.NewSignal(false)
	activeArticleID := ui.NewSignal("kb-1")
	editMode := ui.NewSignal(0) // 0=Reader, 1=Editor
	newOpen := ui.NewSignal(false)
	newTitle := ui.NewSignal("")
	newCat := ui.NewSignal("Getting started")
	newErr := ui.NewSignal("")

	type helpArticle struct {
		ID        string
		Category  string
		Title     string
		Summary   string
		Body      string
		Published bool
		Views     int
		YesVotes  int
		NoVotes   int
		Voted     bool
	}
	articles := ui.NewSignalFunc([]helpArticle{
		{
			ID: "kb-1", Category: "Getting started", Title: "Quickstart: connect your first workspace",
			Summary:   "Provision an API key, verify your domain, and stream your first telemetry event in under 3 minutes.",
			Body:      "## 1. Create a scoped token\n\nOpen **API keys & webhooks** and mint a `write:events` credential.\n\n## 2. Verify TLS & ingest\n\nSend a `POST /v1/events` payload with your workspace ID header. Live records appear in **Metrics dashboard** within 2 seconds.",
			Published: true, Views: 4820, YesVotes: 142, NoVotes: 4,
		},
		{
			ID: "kb-2", Category: "Billing & seats", Title: "How prorated seat upgrades are calculated",
			Summary:   "Adding seats mid-cycle bills only for remaining days and applies annual discounts automatically.",
			Body:      "## Proration rules\n\nSeats added mid-month are billed on a per-hour basis until the next invoice anchor date.\n\n- Downgrades take effect at renewal.\n- Service tokens never consume paid seats.",
			Published: true, Views: 2190, YesVotes: 88, NoVotes: 7,
		},
		{
			ID: "kb-3", Category: "API & webhooks", Title: "Verifying HMAC-SHA256 webhook signatures",
			Summary:   "Validate X-Signature-256 against the raw request body with a 5-minute replay tolerance window.",
			Body:      "## Signature header\n\nEvery webhook includes `X-Timestamp` and `X-Signature-256`.\n\nCompute HMAC-SHA256 over `<timestamp>.<raw_body>` using your signing secret and compare in constant time.",
			Published: true, Views: 3640, YesVotes: 196, NoVotes: 2,
		},
		{
			ID: "kb-4", Category: "Security", Title: "Configuring SAML 2.0 & SCIM directory sync",
			Summary:   "Draft runbook for Okta and Microsoft Entra ID group-to-role attribute mapping.",
			Body:      "## SAML attributes\n\nMap `groups` to `Admin`, `Editor`, or `Viewer` workspace roles. Enable SCIM provisioning to revoke sessions automatically upon offboarding.",
			Published: false, Views: 410, YesVotes: 18, NoVotes: 1,
		},
	}, nil)
	nextKBSeq := 5

	filteredIDs := ui.NewMemoFunc(func() []string {
		cat := catNav.Get()
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var ids []string
		for _, a := range articles.Get() {
			if cat != "All articles" && a.Category != cat {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(a.Title+" "+a.Summary+" "+a.Body), q) {
				continue
			}
			ids = append(ids, a.ID)
		}
		return ids
	}, slices.Equal[[]string])

	findArticle := func(id string) helpArticle {
		for _, a := range articles.Peek() {
			if a.ID == id {
				return a
			}
		}
		return helpArticle{}
	}
	currentArticle := func() helpArticle {
		id := activeArticleID.Get()
		for _, a := range articles.Get() {
			if a.ID == id {
				return a
			}
		}
		vis := filteredIDs.Get()
		if len(vis) > 0 {
			return findArticle(vis[0])
		}
		return helpArticle{}
	}
	currentArticlePeek := func() helpArticle {
		id := activeArticleID.Peek()
		for _, a := range articles.Peek() {
			if a.ID == id {
				return a
			}
		}
		vis := filteredIDs.Peek()
		if len(vis) > 0 {
			return findArticle(vis[0])
		}
		return helpArticle{}
	}
	mutateArticle := func(id string, fn func(*helpArticle)) {
		cur := slices.Clone(articles.Peek())
		for i := range cur {
			if cur[i].ID == id {
				fn(&cur[i])
				break
			}
		}
		articles.Set(cur)
	}

	screenAppScaffold(screenScaffoldConfig{
		Height:           660,
		SidebarWidth:     ui.NewSignal[float32](194),
		SidebarCollapsed: collapsed,
		BrandIcon:        lucide.BookOpen,
		BrandName:        "Help Center",
		ScrollContent:    true,
		ScrollLabel:      "Knowledge base",
		TitleBar: kit.TitleBarOptions{
			Embedded: true,
			Style:    []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Leading: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					kit.SidebarToggle(collapsed, "Toggle inbox sidebar", kit.Override{})
					kit.SearchInput(query, kit.InputOptions{
						Label:       "Search help articles",
						Placeholder: "Search articles...",
						Style:       []s.Attr{s.Width(210), s.MinWidth(140), s.Height(30), s.MinHeight(30)},
					})
				})
			},
			Trailing: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					blockSegmentedControl(editMode, "Article mode", "Read", "Edit")
					kit.Button("New article", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
						newTitle.Set("")
						newErr.Set("")
						newOpen.Set(true)
					})
				})
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(catNav, "Help categories", nil, nil, func(sidebar *kit.SidebarItems) {
				sidebar.Item("All articles", "All articles", kit.SidebarItemOptions{Icon: lucide.Layers()})
				screenSidebarHeading("Collections")
				sidebar.Item("Getting started", "Getting started", kit.SidebarItemOptions{Icon: lucide.Rocket()})
				sidebar.Item("Billing & seats", "Billing & seats", kit.SidebarItemOptions{Icon: lucide.CreditCard()})
				sidebar.Item("API & webhooks", "API & webhooks", kit.SidebarItemOptions{Icon: lucide.Webhook()})
				sidebar.Item("Security", "Security", kit.SidebarItemOptions{Icon: lucide.ShieldCheck()})
			})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(14, 16), s.Gap(12), s.MinWidth(0)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
					galleryIDList(filteredIDs, func(aid string) {
						art := findArticle(aid)
						ui.ButtonBase().Role(ui.RoleRadio).Label(art.Title).
							Checked(func() bool { return currentArticle().ID == aid }).
							BaseStyle(s.Direction(s.Vertical), s.Align(s.Start), s.Grow(1), s.Basis(200), s.MinWidth(180), s.Padding(10, 12), s.Gap(4), s.Radius(10), s.BorderWidth(1), s.Cursor(s.CursorPointer)).
							Style(s.Dynamic(func() s.Attr {
								t := tokens()
								if currentArticle().ID == aid {
									return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Foreground))
								}
								return s.Of(s.Background(t.Surface), s.BorderColor(t.BorderSubtle))
							})).
							OnClick(func() { activeArticleID.Set(aid) }).
							Children(func() {
								ui.Text(art.Category).BaseStyle(s.FontSize(10.5), s.FontWeight(kit.TypeScale.LabelWeight)).
									Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								ui.Text(art.Title).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true), s.Width(s.Fill)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							})
					})
				})

				ui.Show(func() bool { return currentArticle().ID == "" }, func() {
					kit.EmptyState("No matching articles", kit.NoticeOptions{
						Description: "Try another keyword or clear category filters.",
						Override: kit.Override{Trailing: func() {
							kit.Button("Reset filters", kit.ButtonOptions{Size: kit.Small}).OnClick(func() {
								query.Set("")
								catNav.Set("All articles")
							})
						}},
					})
				}, func() {
					kit.Card("", kit.CardOptions{
						Style: []s.Attr{s.Width(s.Fill)},
					}, func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
							ui.Text(func() string { return currentArticle().Title }).
								BaseStyle(s.FontSize(kit.TypeScale.Base), s.FontWeight(kit.TypeScale.HeadingWeight), s.Grow(1), s.MinWidth(0)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							kit.Button(func() string {
								if currentArticle().Published {
									return "Published"
								}
								return "Draft · Publish"
							}, kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
								art := currentArticle()
								mutateArticle(art.ID, func(a *helpArticle) { a.Published = !a.Published })
							})
						})
						ui.Text(func() string { return currentArticle().Summary }).
							BaseStyle(s.FontSize(kit.TypeScale.SM), s.LineHeight(1.45)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						kit.Separator()

						galleryKeyedView(func() string {
							return fmt.Sprintf("%s:%d", currentArticle().ID, editMode.Get())
						}, func(_ string) {
							art := currentArticlePeek()
							if editMode.Peek() == 1 {
								bodyDraft := ui.NewSignal(art.Body)
								ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
									kit.TextArea(bodyDraft, kit.InputOptions{Label: "Markdown article body"})
									kit.Button("Save article", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
										mutateArticle(art.ID, func(a *helpArticle) { a.Body = bodyDraft.Peek() })
										editMode.Set(0)
										win.AddToast(ui.Toast{Title: "Saved " + art.Title, Type: "success"})
									})
								})
								return
							}
							kit.MarkdownView(art.Body, kit.MarkdownOptions{})
						})

						kit.Separator()
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
							ui.Text(func() string {
								a := currentArticle()
								return fmt.Sprintf("%s views · %d helpful / %d not helpful", formatIntComma(a.Views), a.YesVotes, a.NoVotes)
							}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
								kit.Button("Helpful", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
									Disabled(func() bool { return currentArticle().Voted }).
									OnClick(func() {
										art := currentArticle()
										mutateArticle(art.ID, func(a *helpArticle) { a.YesVotes++; a.Voted = true })
									})
								kit.Button("Needs detail", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).
									Disabled(func() bool { return currentArticle().Voted }).
									OnClick(func() {
										art := currentArticle()
										mutateArticle(art.ID, func(a *helpArticle) { a.NoVotes++; a.Voted = true })
									})
							})
						})
					})
				})
			})
		},
	})

	kit.Dialog(newOpen, kit.ModalOptions{
		Title: "Create help article",
		Label: "New help article dialog",
		Style: []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
	}, func() {
		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(10)).Children(func() {
			kit.Field("Article title", kit.FieldOptions{}, func() {
				kit.TextInput(newTitle, kit.InputOptions{Label: "Article title", Placeholder: "Rotating webhook secrets"})
			})
			kit.Field("Category", kit.FieldOptions{}, func() {
				kit.Select(newCat, []string{"Getting started", "Billing & seats", "API & webhooks", "Security"}, kit.SelectOptions{Label: "Article category"})
			})
			renderFieldError(newErr)
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
				kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { newOpen.Set(false) })
				kit.Button("Create draft", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
					t := strings.TrimSpace(newTitle.Peek())
					if t == "" {
						newErr.Set("Enter an article title.")
						return
					}
					nextKBSeq++
					id := fmt.Sprintf("kb-%d", nextKBSeq)
					cur := slices.Clone(articles.Peek())
					cur = append([]helpArticle{{
						ID: id, Category: newCat.Peek(), Title: t,
						Summary: "New draft article.", Body: "## Overview\n\nAdd customer-facing steps here.",
						Published: false, Views: 1,
					}}, cur...)
					articles.Set(cur)
					activeArticleID.Set(id)
					editMode.Set(1)
					newOpen.Set(false)
				})
			})
		})
	})
}

func renderInvoiceStudioScreen() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	statusFilter := ui.NewSignal("All")
	collapsed := ui.NewSignal(false)
	activeInvID := ui.NewSignal("inv-104")
	exportOpen := ui.NewSignal(false)

	type invoiceLine struct {
		ID    string
		Desc  string
		Qty   float64
		Price float64
	}
	type invoiceDoc struct {
		ID       string
		Number   string
		Client   string
		Status   string // Draft, Sent, Overdue, Paid
		Currency string // USD, EUR, GBP
		TaxPct   float64
		Discount float64
		Lines    []invoiceLine
	}
	invoices := ui.NewSignalFunc([]invoiceDoc{
		{
			ID: "inv-104", Number: "INV-2026-104", Client: "Nordic Freight AB", Status: "Draft", Currency: "USD", TaxPct: 8, Discount: 100,
			Lines: []invoiceLine{
				{"li-1", "Enterprise Platform License", 1, 1800},
				{"li-2", "Dedicated EU Region Cluster", 2, 450},
				{"li-3", "SAML SSO & Audit Stream", 1, 149},
			},
		},
		{
			ID: "inv-103", Number: "INV-2026-103", Client: "Kestrel Labs Inc.", Status: "Sent", Currency: "USD", TaxPct: 0, Discount: 0,
			Lines: []invoiceLine{
				{"li-4", "Growth Plan (25 seats)", 1, 490},
				{"li-5", "Overage events (12M)", 12, 15},
			},
		},
		{
			ID: "inv-102", Number: "INV-2026-102", Client: "Veridian Bio GmbH", Status: "Overdue", Currency: "EUR", TaxPct: 19, Discount: 0,
			Lines: []invoiceLine{
				{"li-6", "Scale Telemetry Tier", 1, 980},
			},
		},
		{
			ID: "inv-101", Number: "INV-2026-101", Client: "Aether Robotics", Status: "Paid", Currency: "USD", TaxPct: 8, Discount: 50,
			Lines: []invoiceLine{
				{"li-7", "Scale Telemetry Tier", 1, 1150},
			},
		},
	}, nil)
	nextInvSeq := 105
	nextLineSeq := 8

	filteredIDs := ui.NewMemoFunc(func() []string {
		st := statusFilter.Get()
		var ids []string
		for _, inv := range invoices.Get() {
			if st == "All" || inv.Status == st {
				ids = append(ids, inv.ID)
			}
		}
		return ids
	}, slices.Equal[[]string])

	findInv := func(id string) invoiceDoc {
		for _, inv := range invoices.Peek() {
			if inv.ID == id {
				return inv
			}
		}
		return invoiceDoc{}
	}
	currentInv := func() invoiceDoc {
		id := activeInvID.Get()
		for _, inv := range invoices.Get() {
			if inv.ID == id {
				return inv
			}
		}
		vis := filteredIDs.Get()
		if len(vis) > 0 {
			return findInv(vis[0])
		}
		return invoiceDoc{}
	}
	currentInvPeek := func() invoiceDoc {
		id := activeInvID.Peek()
		for _, inv := range invoices.Peek() {
			if inv.ID == id {
				return inv
			}
		}
		vis := filteredIDs.Peek()
		if len(vis) > 0 {
			return findInv(vis[0])
		}
		return invoiceDoc{}
	}
	mutateInv := func(id string, fn func(*invoiceDoc)) {
		cur := slices.Clone(invoices.Peek())
		for i := range cur {
			if cur[i].ID == id {
				fn(&cur[i])
				break
			}
		}
		invoices.Set(cur)
	}
	currencySym := func(cur string) string {
		switch cur {
		case "EUR":
			return "€"
		case "GBP":
			return "£"
		default:
			return "$"
		}
	}
	calcTotals := func(inv invoiceDoc) (sub, tax, total float64) {
		for _, l := range inv.Lines {
			sub += l.Qty * l.Price
		}
		net := max(0, sub-inv.Discount)
		tax = net * (inv.TaxPct / 100.0)
		total = net + tax
		return sub, tax, total
	}
	activeLineIDs := ui.NewMemoFunc(func() []string {
		inv := currentInv()
		out := make([]string, len(inv.Lines))
		for i, l := range inv.Lines {
			out[i] = l.ID
		}
		return out
	}, slices.Equal[[]string])

	screenAppScaffold(screenScaffoldConfig{
		Height:           660,
		SidebarWidth:     ui.NewSignal[float32](194),
		SidebarCollapsed: collapsed,
		BrandIcon:        lucide.Receipt,
		BrandName:        "Invoices",
		ScrollContent:    true,
		ScrollLabel:      "Invoice studio workspace",
		TitleBar: kit.TitleBarOptions{
			Embedded: true,
			Style:    []s.Attr{s.When(phone, s.Wrap(true), s.Padding(8), s.Gap(6))},
			Leading: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					kit.SidebarToggle(collapsed, "Toggle inbox sidebar", kit.Override{})
					ui.Text(func() string {
						inv := currentInv()
						if inv.ID == "" {
							return "Invoice studio"
						}
						return inv.Number
					}).BaseStyle(s.FontSize(14), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
				})
			},
			Trailing: func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					kit.Button("Export", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
						Disabled(func() bool { return currentInv().ID == "" }).
						OnClick(func() { exportOpen.Set(true) })
					kit.Button(func() string {
						if currentInv().Status == "Paid" {
							return "Paid ✓"
						}
						return "Mark paid"
					}, kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
						Disabled(func() bool { return currentInv().ID == "" || currentInv().Status == "Paid" }).
						OnClick(func() {
							inv := currentInv()
							mutateInv(inv.ID, func(d *invoiceDoc) { d.Status = "Paid" })
							win.AddToast(ui.Toast{Title: "Recorded payment for " + inv.Number, Type: "success"})
						})
				})
			},
		},
		Sidebar: func() {
			screenEmbeddedSidebar(statusFilter, "Invoice status filter", nil, func(*kit.SidebarItems) {
				kit.Button("+ New draft", kit.ButtonOptions{
					Variant:  kit.Secondary,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.Width(s.Fill)}},
				}).OnClick(func() {
					id := fmt.Sprintf("inv-%d", nextInvSeq)
					num := fmt.Sprintf("INV-2026-%d", nextInvSeq)
					nextInvSeq++
					nextLineSeq++
					cur := slices.Clone(invoices.Peek())
					cur = append([]invoiceDoc{{
						ID: id, Number: num, Client: "Acme Workspace", Status: "Draft", Currency: "USD", TaxPct: 8,
						Lines: []invoiceLine{{fmt.Sprintf("li-%d", nextLineSeq), "Platform Subscription", 1, 299}},
					}}, cur...)
					invoices.Set(cur)
					activeInvID.Set(id)
					statusFilter.Set("All")
				})
			}, func(sidebar *kit.SidebarItems) {
				sidebar.Item("All", "All invoices", kit.SidebarItemOptions{Icon: lucide.Layers()})
				sidebar.Item("Draft", "Draft", kit.SidebarItemOptions{Icon: lucide.FilePen()})
				sidebar.Item("Sent", "Sent", kit.SidebarItemOptions{Icon: lucide.Send()})
				sidebar.Item("Overdue", "Overdue", kit.SidebarItemOptions{Icon: lucide.TriangleAlert()})
				sidebar.Item("Paid", "Paid", kit.SidebarItemOptions{Icon: lucide.CircleCheck()})
			})
		},
		Content: func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12), s.MinWidth(0)).Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(6), s.Width(s.Fill)).Children(func() {
					galleryIDList(filteredIDs, func(invID string) {
						inv := findInv(invID)
						renderPillOption(pillOption{
							Label:   inv.Number + " · " + inv.Client,
							Active:  func() bool { return currentInv().ID == invID },
							OnClick: func() { activeInvID.Set(invID) },
						})
					})
				})

				ui.Show(func() bool { return currentInv().ID != "" }, func() {
					screenSplitLayout(
						func() {
							galleryKeyedView(func() string {
								inv := currentInv()
								return fmt.Sprintf("%s:%s:%.0f:%.0f:%d", inv.ID, inv.Currency, inv.TaxPct, inv.Discount, len(inv.Lines))
							}, func(_ string) {
								inv := currentInvPeek()
								clientSig := ui.NewSignal(inv.Client)
								curSig := ui.NewSignal(inv.Currency)
								taxSig := ui.NewSignal(inv.TaxPct)
								discSig := ui.NewSignal(inv.Discount)

								kit.Card("Invoice editor", kit.CardOptions{Style: []s.Attr{s.Width(s.Fill)}}, func() {
									kit.Field("Customer", kit.FieldOptions{}, func() {
										kit.TextInput(clientSig, kit.InputOptions{Label: "Customer name"}).OnSubmit(func() {
											mutateInv(inv.ID, func(d *invoiceDoc) { d.Client = clientSig.Peek() })
										})
									})
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
										ui.Column().BaseStyle(s.Grow(1), s.Basis(110)).Children(func() {
											kit.Field("Currency", kit.FieldOptions{}, func() {
												kit.Select(curSig, []string{"USD", "EUR", "GBP"}, kit.SelectOptions{Label: "Currency"}).OnChange(func() {
													mutateInv(inv.ID, func(d *invoiceDoc) { d.Currency = curSig.Peek() })
												})
											})
										})
										ui.Column().BaseStyle(s.Grow(1), s.Basis(136)).Children(func() {
											kit.Field("Tax rate", kit.FieldOptions{}, func() {
												ui.Watch(taxSig.Get, func(v, prev float64) {
													if v != prev {
														mutateInv(inv.ID, func(d *invoiceDoc) { d.TaxPct = v })
													}
												})
												kit.NumberInput(taxSig, kit.NumberOptions{Label: "Tax rate", Min: 0, Max: 25, Step: 1, Suffix: "%"})
											})
										})
										ui.Column().BaseStyle(s.Grow(1), s.Basis(148)).Children(func() {
											kit.Field("Discount", kit.FieldOptions{}, func() {
												ui.Watch(discSig.Get, func(v, prev float64) {
													if v != prev {
														mutateInv(inv.ID, func(d *invoiceDoc) { d.Discount = v })
													}
												})
												kit.NumberInput(discSig, kit.NumberOptions{Label: "Discount amount", Min: 0, Max: 500, Step: 25, Prefix: currencySym(inv.Currency)})
											})
										})
									})

									kit.Separator()
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
										ui.Text("Line items").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
											Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										kit.Button("+ Add item", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
											nextLineSeq++
											mutateInv(inv.ID, func(d *invoiceDoc) {
												d.Lines = append(slices.Clone(d.Lines), invoiceLine{
													ID: fmt.Sprintf("li-%d", nextLineSeq), Desc: "Custom engineering hours", Qty: 2, Price: 180,
												})
											})
										})
									})

									ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(6)).Children(func() {
										galleryIDList(activeLineIDs, func(lineID string) {
											var line invoiceLine
											for _, l := range inv.Lines {
												if l.ID == lineID {
													line = l
													break
												}
											}
											qtySig := ui.NewSignal(line.Qty)
											kit.SurfaceMuted(func() {
												ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
													ui.Column().BaseStyle(s.Grow(1), s.Basis(140), s.MinWidth(0)).Children(func() {
														ui.Text(line.Desc).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
															Style(s.TextColor(func() s.Color { return tokens().Foreground }))
														ui.Text(fmt.Sprintf("%d × %s%.2f", int(line.Qty), currencySym(inv.Currency), line.Price)).
															BaseStyle(s.FontSize(11), s.FontFeatures("tnum")).
															Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
													})
													ui.Watch(qtySig.Get, func(v, prev float64) {
														if v != prev {
															mutateInv(inv.ID, func(d *invoiceDoc) {
																d.Lines = slices.Clone(d.Lines)
																for i := range d.Lines {
																	if d.Lines[i].ID == lineID {
																		d.Lines[i].Qty = v
																		break
																	}
																}
															})
														}
													})
													kit.NumberInput(qtySig, kit.NumberOptions{Label: "Quantity", Min: 1, Max: 99, Step: 1, Style: []s.Attr{s.Width(116), s.NoShrink(true)}})
													kit.Button("Remove", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
														mutateInv(inv.ID, func(d *invoiceDoc) {
															d.Lines = slices.DeleteFunc(slices.Clone(d.Lines), func(l invoiceLine) bool { return l.ID == lineID })
														})
													})
												})
											}, s.Width(s.Fill), s.Padding(8, 10), s.Radius(8))
										})
									})
								})
							})
						},
						func() {
							kit.Card("Live invoice preview", kit.CardOptions{
								Style: []s.Attr{s.Width(s.Fill)},
								Heading: kit.Override{
									Trailing: func() {
										galleryKeyedView(func() string { return currentInv().Status }, func(st string) {
											tone := kit.BadgeNeutral
											if st == "Paid" {
												tone = kit.BadgeSuccess
											} else if st == "Overdue" {
												tone = kit.BadgeDanger
											} else if st == "Sent" {
												tone = kit.BadgeSky
											}
											kit.BadgeWith(st, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
										})
									},
								},
							}, func() {
								kit.PropertyList(func() {
									kit.KeyValue("Invoice #", func() string { return currentInv().Number }, kit.Override{})
									kit.Separator()
									kit.KeyValue("Billed to", func() string { return currentInv().Client }, kit.Override{})
									kit.Separator()
									kit.KeyValue("Subtotal", func() string {
										inv := currentInv()
										sub, _, _ := calcTotals(inv)
										return fmt.Sprintf("%s%.2f", currencySym(inv.Currency), sub)
									}, kit.Override{})
									kit.Separator()
									kit.KeyValue("Discount", func() string {
										inv := currentInv()
										return fmt.Sprintf("-%s%.2f", currencySym(inv.Currency), inv.Discount)
									}, kit.Override{})
									kit.Separator()
									kit.KeyValue("Tax", func() string {
										inv := currentInv()
										_, tax, _ := calcTotals(inv)
										return fmt.Sprintf("%s%.2f (%.0f%%)", currencySym(inv.Currency), tax, inv.TaxPct)
									}, kit.Override{})
								})
								kit.SurfaceMuted(func() {
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
										ui.Text("Total due").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
											Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
										ui.Text(func() string {
											inv := currentInv()
											_, _, total := calcTotals(inv)
											return fmt.Sprintf("%s%.2f %s", currencySym(inv.Currency), total, inv.Currency)
										}).BaseStyle(s.FontSize(20), s.FontWeight(kit.TypeScale.HeadingWeight), s.FontFeatures("tnum")).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
									})
								}, s.Width(s.Fill), s.Padding(10, 12), s.Radius(10))
							})
						},
						350, 260,
					)
				})
			})
		},
	})

	kit.Dialog(exportOpen, kit.ModalOptions{
		Title: "Invoice summary",
		Label: "Invoice export summary",
		Style: []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
	}, func() {
		galleryKeyedView(func() string {
			inv := currentInv()
			return fmt.Sprintf("%s:%d:%.0f:%.0f", inv.ID, len(inv.Lines), inv.TaxPct, inv.Discount)
		}, func(_ string) {
			inv := currentInvPeek()
			sub, tax, total := calcTotals(inv)
			sym := currencySym(inv.Currency)
			summary := fmt.Sprintf("%s · %s\nSubtotal: %s%.2f\nDiscount: -%s%.2f\nTax (%.0f%%): %s%.2f\nTotal due: %s%.2f %s",
				inv.Number, inv.Client, sym, sub, sym, inv.Discount, inv.TaxPct, sym, tax, sym, total, inv.Currency)
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				kit.CodeBlock(summary, kit.CodeBlockOptions{Filename: inv.Number + ".txt", Language: "text", NotifyToast: true})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Width(s.Fill)).Children(func() {
					kit.Button("Done", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() { exportOpen.Set(false) })
				})
			})
		})
	})
}
