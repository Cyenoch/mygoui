package gallery

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderPlanBillingBlock() {
	tokens := kit.CurrentTokens()
	billingCycle := ui.NewSignal(1) // 0=Monthly, 1=Annual
	activePlan := ui.NewSignal("team")
	billingEmail := ui.NewSignal("finance@acme.dev")
	cardLast4 := ui.NewSignal("4242")
	paymentOpen := ui.NewSignal(false)
	editEmail := ui.NewSignal(billingEmail.Peek())
	editCard := ui.NewSignal(cardLast4.Peek())
	paymentErr := ui.NewSignal("")

	type planTier struct {
		ID       string
		Name     string
		Summary  string
		Monthly  float64
		Annual   float64
		SeatsMax float64
		EventMax float64
		Features []string
	}
	plans := []planTier{
		{
			ID: "starter", Name: "Starter", Summary: "For solo builders and prototypes",
			Monthly: 29, Annual: 23, SeatsMax: 5, EventMax: 1,
			Features: []string{"5 team seats", "1M monthly events", "7-day log retention"},
		},
		{
			ID: "team", Name: "Team", Summary: "For product teams in production",
			Monthly: 79, Annual: 63, SeatsMax: 25, EventMax: 15,
			Features: []string{"25 team seats", "15M monthly events", "90-day log retention"},
		},
		{
			ID: "enterprise", Name: "Enterprise", Summary: "Custom limits and SSO controls",
			Monthly: 249, Annual: 199, SeatsMax: 200, EventMax: 100,
			Features: []string{"200 team seats", "100M monthly events", "SAML SSO & audit stream"},
		},
	}

	findPlan := func(id string) planTier {
		for _, p := range plans {
			if p.ID == id {
				return p
			}
		}
		return plans[1]
	}

	type invoiceRow struct {
		ID     string
		Date   string
		Amount string
		Status string
		Plan   string
	}
	invoices := []invoiceRow{
		{"INV-2026-09", "Sep 01, 2026", "$63.00", "Paid", "Team (Annual)"},
		{"INV-2026-08", "Aug 01, 2026", "$63.00", "Paid", "Team (Annual)"},
		{"INV-2026-07", "Jul 01, 2026", "$79.00", "Paid", "Team (Monthly)"},
	}
	selectedInvoice := ui.NewSignal(invoiceRow{})
	invoiceOpen := ui.NewSignal(false)

	blockFrame(func() {
		blockHeaderBar("Subscription & quotas", "Switch billing cadence or compare tier allowances", func() {
			kit.Button("Billing details", kit.ButtonOptions{
				Variant: kit.Secondary,
				Size:    kit.Small,
			}).OnClick(func() {
				editEmail.Set(billingEmail.Peek())
				editCard.Set(cardLast4.Peek())
				paymentErr.Set("")
				paymentOpen.Set(true)
			})
			blockSegmentedControl(billingCycle, "Billing interval", "Monthly", "Annual (Save 20%)")
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			for _, pl := range plans {
				plan := pl
				isCurrent := func() bool { return activePlan.Get() == plan.ID }
				priceVal := func() float64 {
					if billingCycle.Get() == 1 {
						return plan.Annual
					}
					return plan.Monthly
				}
				ui.Column().
					BaseStyle(
						s.Position(s.Relative),
						s.Grow(1), s.Basis(200), s.MinWidth(180),
						s.Padding(16), s.Gap(12), s.Radius(14), s.BorderWidth(1),
						ui.Animate(&ui.Transition{Animation: kit.MotionTokens().Spring.Snappy, Colors: true}),
					).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						if isCurrent() {
							return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Foreground))
						}
						return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
					})).
					Children(func() {
						ui.Box().
							BaseStyle(s.Position(s.Absolute), s.Top(12), s.InsetEnd(12)).
							Hidden(func() bool { return !isCurrent() }).
							Children(func() {
								kit.BadgeWith("Current", kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
							})

						ui.Column().BaseStyle(s.Gap(2), s.Padding(0, 68, 0, 0)).Children(func() {
							ui.Text(plan.Name).BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight), s.SingleLine(true)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Text(plan.Summary).BaseStyle(s.FontSize(kit.TypeScale.XS)).
								Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
						})

						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(4)).Children(func() {
							kit.AnimatedCounter(priceVal, kit.AnimatedCounterOptions{
								Prefix: "$",
							})
							ui.Text("/ mo").BaseStyle(s.FontSize(kit.TypeScale.XS)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						})

						ui.Column().BaseStyle(s.Gap(6), s.Grow(1)).Children(func() {
							for _, feat := range plan.Features {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
									ui.Icon(lucide.Check()).BaseStyle(s.Size(13), s.NoShrink(true)).
										Style(s.TextColor(func() s.Color { return tokens().Success })).AccessHidden(true)
									ui.Text(feat).BaseStyle(s.FontSize(kit.TypeScale.XS)).
										Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
								})
							}
						})

						kit.Button(func() string {
							if isCurrent() {
								return "Current plan"
							}
							return "Select " + plan.Name
						}, kit.ButtonOptions{
							Variant: kit.Secondary,
							Size:    kit.Small,
							Override: kit.Override{
								Style: []s.Attr{s.Width(s.Fill)},
							},
						}).Disabled(isCurrent).OnClick(func() {
							activePlan.Set(plan.ID)
							ui.Current().AddToast(ui.Toast{Title: "Switched workspace plan to " + plan.Name})
						})
					})
			}
		})

		usedSeats := ui.NewSignal(19.0)
		usedEvents := ui.NewSignal(12.6)
		galleryKeyedView(activePlan.Get, func(planID string) {
			pl := findPlan(planID)
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill)).Children(func() {
				kit.SurfaceMuted(func() {
					kit.UsageMeter(usedSeats, kit.UsageMeterOptions{Label: "Active seats", Max: pl.SeatsMax, Unit: "seats", WarnAt: 0.80, DangerAt: 0.95})
				}, s.Grow(1), s.Basis(260), s.Padding(14), s.Radius(12))
				kit.SurfaceMuted(func() {
					kit.UsageMeter(usedEvents, kit.UsageMeterOptions{Label: "Monthly events", Max: pl.EventMax, Unit: "M", WarnAt: 0.80, DangerAt: 0.95})
				}, s.Grow(1), s.Basis(260), s.Padding(14), s.Radius(12))
			})
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				ui.Text(func() string {
					return "Visa ending in " + cardLast4.Get() + " · Invoices sent to " + billingEmail.Get()
				}).
					BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				kit.BadgeWith(func() string { return findPlan(activePlan.Get()).Name + " active" }, kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
			})
		}, s.Width(s.Fill), s.Padding(10, 14), s.Radius(10))

		cols := []ui.TableColumn{
			{Title: "Invoice", MinWidth: 120},
			{Title: "Date", Width: 120},
			{Title: "Amount", Width: 90, Align: s.End},
			{Title: "Status", Width: 84, Align: s.End},
			{Title: "Receipt", Width: 108, Align: s.End},
		}
		invoiceIDs := make([]string, len(invoices))
		for i, inv := range invoices {
			invoiceIDs[i] = inv.ID
		}
		galleryStaticIDTable(invoiceIDs, cols, func(invID string, col int) {
			var row invoiceRow
			for _, r := range invoices {
				if r.ID == invID {
					row = r
					break
				}
			}
			switch col {
			case 0:
				ui.Text(row.ID).BaseStyle(s.Font("monospace"), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 1:
				ui.Text(row.Date).BaseStyle(s.FontSize(kit.TypeScale.XS)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			case 2:
				ui.Text(row.Amount).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 3:
				kit.BadgeWith(row.Status, kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
			case 4:
				kit.Button("Download", kit.ButtonOptions{
					Variant:  kit.Ghost,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8)}},
				}).Label("Receipt " + row.ID).OnClick(func() {
					selectedInvoice.Set(row)
					invoiceOpen.Set(true)
				})
			}
		}, kit.TableOptions{
			Label:     "Recent invoices",
			RowHeight: 42,
			Style:     []s.Attr{s.Width(s.Fill), s.Height(180)},
		})

		kit.Dialog(invoiceOpen, kit.ModalOptions{
			Title: "Invoice receipt",
			Label: "Invoice receipt preview",
			Style: []s.Attr{s.Width(420), s.MaxWidth(s.Percent(92))},
			Footer: func() {
				kit.Button("Copy receipt", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
					inv := selectedInvoice.Peek()
					txt := fmt.Sprintf("Invoice %s\nDate: %s\nPlan: %s\nAmount: %s\nBilled to: %s", inv.ID, inv.Date, inv.Plan, inv.Amount, billingEmail.Peek())
					ui.Current().WriteClipboardThen(txt, func(_ error) {
						ui.Current().AddToast(ui.Toast{Title: "Copied receipt " + inv.ID, Type: "success"})
					})
				})
				kit.Button("Close", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() { invoiceOpen.Set(false) })
			},
		}, func() {
			galleryKeyedView(func() string { return selectedInvoice.Get().ID }, func(_ string) {
				inv := selectedInvoice.Peek()
				kit.PropertyList(func() {
					kit.KeyValue("Invoice ID", inv.ID, kit.Override{})
					kit.Separator()
					kit.KeyValue("Issued", inv.Date, kit.Override{})
					kit.Separator()
					kit.KeyValue("Subscription", inv.Plan, kit.Override{})
					kit.Separator()
					kit.KeyValue("Payment method", func() string { return "Visa •••• " + cardLast4.Get() }, kit.Override{})
					kit.Separator()
					kit.KeyValue("Billing email", billingEmail, kit.Override{})
					kit.Separator()
					kit.KeyValue("Total paid", inv.Amount, kit.Override{})
				})
			})
		})

		kit.Dialog(paymentOpen, kit.ModalOptions{
			Title:       "Billing details",
			Description: "Update invoice recipient email and default payment card.",
			Label:       "Billing details dialog",
			Style:       []s.Attr{s.Width(400), s.MaxWidth(s.Percent(92))},
			Footer: func() {
				kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { paymentOpen.Set(false) })
				kit.Button("Save billing", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
					em := strings.TrimSpace(editEmail.Peek())
					digits := strings.TrimSpace(editCard.Peek())
					if !strings.Contains(em, "@") || len(digits) != 4 {
						paymentErr.Set("Enter a valid billing email and 4-digit card suffix.")
						return
					}
					paymentErr.Set("")
					billingEmail.Set(em)
					cardLast4.Set(digits)
					paymentOpen.Set(false)
					ui.Current().AddToast(ui.Toast{Title: "Updated billing details", Type: "success"})
				})
			},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				kit.Field("Billing email", kit.FieldOptions{}, func() {
					kit.TextInput(editEmail, kit.InputOptions{Label: "Billing email"})
				})
				kit.Field("Card last 4 digits", kit.FieldOptions{}, func() {
					kit.TextInput(editCard, kit.InputOptions{Label: "Card last 4"})
				})
				renderFieldError(paymentErr)
			})
		})
	})
}

func renderRevenueWaterfallBlock() {
	tokens := kit.CurrentTokens()
	quarter := ui.NewSignal(1) // 0=Q1, 1=Q2, 2=Q3
	categoryFilter := ui.NewSignal("All")

	type mrrMovement struct {
		Account  string
		Category string
		Delta    string
		Reason   string
	}
	type waterfallQuarter struct {
		Label     string
		Start     string
		Net       string
		Delta     string
		Ending    string
		Quick     string
		GrossRet  string
		Expansion string
		Bars      []kit.BarDatum
		Movements []mrrMovement
	}
	quarters := []waterfallQuarter{
		{
			Label: "Q1 2026", Start: "€148.0k", Net: "+€14.2k", Delta: "+9.6%", Ending: "€162.2k",
			Quick: "3.9x", GrossRet: "96.8%", Expansion: "€6.4k",
			Bars: []kit.BarDatum{
				{Label: "Start", Value: 148.0},
				{Label: "New", Value: 12.1},
				{Label: "Expansion", Value: 6.4},
				{Label: "Reactiv.", Value: 1.4},
				{Label: "Contract.", Value: -2.6},
				{Label: "Churn", Value: -3.1},
				{Label: "Ending", Value: 162.2},
			},
			Movements: []mrrMovement{
				{"Helios Robotics", "New", "+€7.5k", "Annual Enterprise signup"},
				{"Kestrel Systems", "Expansion", "+€4.2k", "Added 45 engineering seats"},
				{"Vesper Media", "Contract.", "-€1.8k", "Downsized staging cluster"},
				{"Orbit Retail", "Churn", "-€3.1k", "Consolidated billing"},
			},
		},
		{
			Label: "Q2 2026", Start: "€162.2k", Net: "+€22.1k", Delta: "+13.6%", Ending: "€184.3k",
			Quick: "4.8x", GrossRet: "97.6%", Expansion: "€9.8k",
			Bars: []kit.BarDatum{
				{Label: "Start", Value: 162.2},
				{Label: "New", Value: 16.4},
				{Label: "Expansion", Value: 9.8},
				{Label: "Reactiv.", Value: 1.7},
				{Label: "Contract.", Value: -2.4},
				{Label: "Churn", Value: -3.4},
				{Label: "Ending", Value: 184.3},
			},
			Movements: []mrrMovement{
				{"Northstar Labs", "New", "+€9.2k", "Global SAML rollout"},
				{"Boreal Analytics", "Expansion", "+€6.4k", "Upgraded to 100M event tier"},
				{"Cinder AI", "Reactiv.", "+€1.7k", "Resumed production cluster"},
				{"Quartz Logistics", "Contract.", "-€2.4k", "Seasonal seat reduction"},
				{"SignalCraft", "Churn", "-€3.4k", "Acquired by parent org"},
			},
		},
		{
			Label: "Q3 2026", Start: "€184.3k", Net: "+€25.6k", Delta: "+13.9%", Ending: "€209.9k",
			Quick: "5.2x", GrossRet: "98.1%", Expansion: "€11.5k",
			Bars: []kit.BarDatum{
				{Label: "Start", Value: 184.3},
				{Label: "New", Value: 18.2},
				{Label: "Expansion", Value: 11.5},
				{Label: "Reactiv.", Value: 1.9},
				{Label: "Contract.", Value: -2.2},
				{Label: "Churn", Value: -3.8},
				{Label: "Ending", Value: 209.9},
			},
			Movements: []mrrMovement{
				{"Aether Cloud", "New", "+€11.4k", "Multi-region deployment"},
				{"Northstar Labs", "Expansion", "+€7.1k", "Added compliance pack"},
				{"Foundry Labs", "Reactiv.", "+€1.9k", "Renewed annual contract"},
				{"DeltaOps", "Churn", "-€3.8k", "Project sunset"},
			},
		},
	}

	curQ := func() waterfallQuarter {
		return quarters[max(0, min(len(quarters)-1, quarter.Get()))]
	}

	movementRows := ui.NewMemoFunc(func() []mrrMovement {
		q := curQ()
		f := categoryFilter.Get()
		var out []mrrMovement
		for _, m := range q.Movements {
			if f == "All" || m.Category == f {
				out = append(out, m)
			}
		}
		return out
	}, nil)

	blockFrame(func() {
		blockHeaderBar("MRR bridge & movements", "Compare starting, expansion, contraction, and ending recurring revenue", func() {
			blockSegmentedControl(quarter, "Fiscal quarter", "Q1 2026", "Q2 2026", "Q3 2026")
		})

		galleryStatStrip([]galleryStatItem{
			{Label: "Starting MRR", Value: func() string { return curQ().Start }, Basis: 170},
			{Label: "Net new MRR", Value: func() string { return curQ().Net }, Delta: "+13.6%", Trend: kit.BadgeSuccess, Basis: 170},
			{Label: "Ending MRR", Value: func() string { return curQ().Ending }, Basis: 170},
		})

		galleryKeyedView(func() string {
			return fmt.Sprintf("q:%d", max(0, min(2, quarter.Get())))
		}, func(_ string) {
			qd := quarters[max(0, min(2, quarter.Peek()))]
			kit.BarChart(qd.Bars, kit.BarChartOptions{
				Title:    qd.Label + " MRR components",
				Subtitle: "Positive inflows vs negative contraction & churn (€k)",
				Unit:     "€k",
				Height:   210,
			})
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			for _, cat := range []string{"All", "New", "Expansion", "Reactiv.", "Contract.", "Churn"} {
				c := cat
				renderPillOption(pillOption{
					Label:   c,
					Active:  func() bool { return categoryFilter.Get() == c },
					OnClick: func() { categoryFilter.Set(c) },
				})
			}
		})

		cols := []ui.TableColumn{
			{Title: "Account", MinWidth: 130},
			{Title: "Driver", Width: 96},
			{Title: "MRR delta", Width: 92, Align: s.End},
			{Title: "Notes", MinWidth: 160},
		}
		movementIDs := ui.NewMemoFunc(func() []string {
			rows := movementRows.Get()
			out := make([]string, len(rows))
			for i, m := range rows {
				out[i] = m.Account + "|" + m.Category
			}
			return out
		}, slices.Equal[[]string])
		galleryIDTable(movementIDs, cols, func(key string, col int) {
			var m mrrMovement
			for _, row := range movementRows.Peek() {
				if row.Account+"|"+row.Category == key {
					m = row
					break
				}
			}
			switch col {
			case 0:
				ui.Text(m.Account).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 1:
				tone := kit.BadgeSuccess
				if m.Category == "Contract." || m.Category == "Churn" {
					tone = kit.BadgeDanger
				} else if m.Category == "Reactiv." {
					tone = kit.BadgeInfo
				}
				kit.BadgeWith(m.Category, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
			case 2:
				ui.Text(m.Delta).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 3:
				ui.Text(m.Reason).BaseStyle(s.FontSize(kit.TypeScale.XS), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			}
		}, kit.TableOptions{
			Label:     "MRR movement ledger",
			RowHeight: 40,
			Style:     []s.Attr{s.Width(s.Fill), s.Height(185)},
			Empty: func() {
				kit.EmptyState("No movements in this category", kit.NoticeOptions{
					Override: kit.Override{Trailing: func() {
						kit.Button("Show all", kit.ButtonOptions{Size: kit.Small}).OnClick(func() { categoryFilter.Set("All") })
					}},
				})
			},
		})

		kit.PropertyList(func() {
			kit.KeyValue("SaaS quick ratio", func() string { return curQ().Quick }, kit.Override{})
			kit.Separator()
			kit.KeyValue("Gross dollar retention", func() string { return curQ().GrossRet }, kit.Override{})
			kit.Separator()
			kit.KeyValue("Expansion MRR", func() string { return curQ().Expansion }, kit.Override{})
		})
	})
}

type teamMemberRow struct {
	ID     string
	Name   string
	Email  string
	Role   string
	Status string
}

func renderTeamAccessBlock() {
	tokens := kit.CurrentTokens()
	roles := []string{"Owner", "Admin", "Member", "Viewer"}

	members := ui.NewSignalFunc([]teamMemberRow{
		{"m-1", "Elena Rostova", "elena@acme.dev", "Owner", "Active"},
		{"m-2", "Marcus Chen", "marcus@acme.dev", "Admin", "Active"},
		{"m-3", "Sora Takahashi", "sora@acme.dev", "Member", "Active"},
		{"m-4", "Devon Brooks", "devon@acme.dev", "Viewer", "Invited"},
	}, nil)

	query := ui.NewSignal("")
	filters := ui.NewSignalFunc([]kit.FilterChip(nil), nil)
	inviteOpen := ui.NewSignal(false)
	inviteEmail := ui.NewSignal("")
	inviteRole := ui.NewSignal("Member")
	inviteErr := ui.NewSignal("")
	nextSeq := 5

	selectedIDs := ui.NewSet[string]()
	bulkRole := ui.NewSignal("Member")

	filtered := ui.NewMemoFunc(func() []teamMemberRow {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		active := filters.Get()
		list := members.Get()
		out := make([]teamMemberRow, 0, len(list))
		for _, m := range list {
			if q != "" && !strings.Contains(strings.ToLower(m.Name+" "+m.Email+" "+m.Role), q) {
				continue
			}
			matched := true
			for _, f := range active {
				if f.ID == "role" && m.Role != f.Value {
					matched = false
				}
				if f.ID == "status" && m.Status != f.Value {
					matched = false
				}
			}
			if matched {
				out = append(out, m)
			}
		}
		return out
	}, nil)

	updateRole := func(id, nextRole string) {
		list := slices.Clone(members.Peek())
		for i := range list {
			if list[i].ID == id {
				list[i].Role = nextRole
				break
			}
		}
		members.Set(list)
		ui.Current().AddToast(ui.Toast{Title: "Updated role to " + nextRole})
	}

	removeMember := func(id, name string) {
		selectedIDs.Delete(id)
		list := slices.DeleteFunc(slices.Clone(members.Peek()), func(m teamMemberRow) bool { return m.ID == id })
		members.Set(list)
		ui.Current().AddToast(ui.Toast{Title: "Removed " + name + " from workspace"})
	}

	blockFrame(func() {
		blockHeaderBar("Workspace members", "Manage roles, pending invitations, and access removal", func() {
			kit.Button("Invite member", kit.ButtonOptions{
				Variant: kit.Primary,
				Size:    kit.Small,
				Override: kit.Override{
					Leading: func() { ui.Icon(lucide.Plus()).BaseStyle(s.Size(14)).AccessHidden(true) },
				},
			}).OnClick(func() {
				inviteEmail.Set("")
				inviteErr.Set("")
				inviteOpen.Set(true)
			})
		})

		kit.FilterToolbar(filters, kit.FilterToolbarOptions{
			Label:  "Team filters",
			Query:  query,
			Search: kit.InputOptions{Label: "Search members", Placeholder: "Filter by name or email..."},
			Fields: []kit.FilterField{
				{ID: "role", Label: "Role", Options: []kit.FilterOption{{Value: "Owner"}, {Value: "Admin"}, {Value: "Member"}, {Value: "Viewer"}}},
				{ID: "status", Label: "Status", Options: []kit.FilterOption{{Value: "Active"}, {Value: "Invited"}}},
			},
			ResultCount: func() string { return fmt.Sprintf("%d members", len(filtered.Get())) },
		})

		ui.Show(func() bool { return selectedIDs.Len() > 0 }, func() {
			kit.SurfaceMuted(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d selected", selectedIDs.Len()) }).
						BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum")).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
						kit.Select(bulkRole, roles[1:], kit.SelectOptions{
							Label:   "Bulk role",
							Trigger: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.MinWidth(0), s.Width(116)}},
							OnChange: func(nextRole string) {
								list := slices.Clone(members.Peek())
								changed := 0
								for i := range list {
									if selectedIDs.PeekHas(list[i].ID) && list[i].Role != "Owner" {
										list[i].Role = nextRole
										changed++
									}
								}
								members.Set(list)
								selectedIDs.Clear()
								if changed > 0 {
									ui.Current().AddToast(ui.Toast{Title: fmt.Sprintf("Updated %d member roles to %s", changed, nextRole)})
								}
							},
						})
						kit.Button("Clear", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { selectedIDs.Clear() })
					})
				})
			}, s.Width(s.Fill), s.Padding(8, 12), s.Radius(10))
		})

		cols := []ui.TableColumn{
			{Title: "Member", MinWidth: 180},
			{Title: "Role", Width: 140, MinWidth: 136},
			{Title: "Status", Width: 92},
			{Title: "Actions", Width: 176, MinWidth: 168, Align: s.End},
		}
		filteredIDs := ui.NewMemoFunc(func() []string {
			rows := filtered.Get()
			out := make([]string, len(rows))
			for i, m := range rows {
				out[i] = m.ID
			}
			return out
		}, slices.Equal[[]string])
		tableViewport(600, func() {
			tbl := galleryIDTable(filteredIDs, cols, func(memberID string, col int) {
				var row teamMemberRow
				for _, m := range filtered.Peek() {
					if m.ID == memberID {
						row = m
						break
					}
				}
				switch col {
				case 0:
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
						status := kit.AvatarOnline
						if row.Status != "Active" {
							status = kit.AvatarOffline
						}
						kit.AvatarWith(row.Name, kit.AvatarOptions{Size: kit.AvatarSM, Status: status})
						ui.Column().BaseStyle(s.MinWidth(0), s.Gap(1)).Children(func() {
							ui.Text(row.Name).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Text(row.Email).BaseStyle(s.FontSize(kit.TypeScale.XS), s.SingleLine(true)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						})
					})
				case 1:
					roleSig := ui.NewSignal(row.Role)
					kit.Select(roleSig, roles, kit.SelectOptions{
						Label:   "Role for " + row.Name,
						Trigger: kit.Override{Style: []s.Attr{s.MinHeight(30), s.Height(30), s.MinWidth(0), s.Width(s.Fill)}},
						OnChange: func(next string) {
							if next != row.Role {
								updateRole(row.ID, next)
							}
						},
					})
				case 2:
					tone := kit.BadgeSuccess
					if row.Status != "Active" {
						tone = kit.BadgeWarning
					}
					kit.BadgeWith(row.Status, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
				case 3:
					if row.Role == "Owner" {
						ui.Text("Locked").BaseStyle(s.FontSize(kit.TypeScale.XS)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						return
					}
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4)).Children(func() {
						if row.Status == "Invited" {
							kit.Button("Resend", kit.ButtonOptions{
								Variant:  kit.Ghost,
								Size:     kit.Small,
								Override: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Padding(0, 6), s.Radius(8)}},
							}).Label("Resend " + row.Name).OnClick(func() {
								ui.Current().AddToast(ui.Toast{Title: "Resent invite to " + row.Email, Type: "success"})
							})
						}
						popOpen := ui.NewSignal(false)
						btn := kit.Button("Remove", kit.ButtonOptions{
							Variant:  kit.Ghost,
							Size:     kit.Small,
							Override: kit.Override{Style: []s.Attr{s.MinHeight(28), s.Height(28), s.Padding(0, 8), s.Radius(8)}},
						}).OnClick(func() { popOpen.Set(true) })
						kit.Popconfirm(btn, popOpen, kit.PopconfirmOptions{
							Title:        "Remove " + row.Name + "?",
							Description:  "They will immediately lose access to this workspace.",
							ConfirmLabel: "Remove",
							Destructive:  true,
							OnConfirm:    func() { removeMember(row.ID, row.Name) },
						})
					})
				}
			}, kit.TableOptions{
				Label:     "Team members",
				RowHeight: 54,
				Style:     []s.Attr{s.Width(s.Fill), s.Height(250)},
				Empty: func() {
					kit.EmptyState("No matching members", kit.NoticeOptions{
						Description: "Clear active search or role filters to view all workspace members.",
						Override: kit.Override{Trailing: func() {
							kit.Button("Clear filters", kit.ButtonOptions{Size: kit.Small}).OnClick(func() {
								query.Set("")
								filters.Set(nil)
							})
						}},
					})
				},
			})
			tbl.SelectMany(selectedIDs)
		})

		kit.Dialog(inviteOpen, kit.ModalOptions{
			Title:       "Invite team member",
			Description: "Send a workspace invitation with an assigned RBAC role.",
			Label:       "Invite member dialog",
			Style:       []s.Attr{s.Width(420), s.MaxWidth(s.Percent(92))},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				kit.Field("Email address", kit.FieldOptions{}, func() {
					kit.TextInput(inviteEmail, kit.InputOptions{
						Label:       "Invite email",
						Placeholder: "alex@company.dev",
					})
				})
				renderFieldError(inviteErr)
				kit.Field("Role", kit.FieldOptions{}, func() {
					kit.Select(inviteRole, roles[1:], kit.SelectOptions{Label: "Invite role"})
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
					kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
						inviteOpen.Set(false)
					})
					kit.Button("Send invite", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
						addr := strings.TrimSpace(inviteEmail.Peek())
						localPart, domainPart, ok := strings.Cut(addr, "@")
						if !ok || localPart == "" || !strings.Contains(domainPart, ".") {
							inviteErr.Set("Enter a valid email address.")
							return
						}
						inviteErr.Set("")
						runes := []rune(localPart)
						name := strings.ToUpper(string(runes[:1])) + string(runes[1:])
						nextSeq++
						cur := slices.Clone(members.Peek())
						cur = append(cur, teamMemberRow{
							ID:     fmt.Sprintf("m-%d", nextSeq),
							Name:   name,
							Email:  addr,
							Role:   inviteRole.Peek(),
							Status: "Invited",
						})
						members.Set(cur)
						inviteOpen.Set(false)
						ui.Current().AddToast(ui.Toast{Title: "Invitation sent to " + addr})
					})
				})
			})
		})
	})
}

func renderWorkspaceSettingsBlock() {
	tokens := kit.CurrentTokens()
	win := ui.Current()

	savedName := ui.NewSignal("Acme Production")
	savedRegion := ui.NewSignal("us-east-1 (Virginia)")
	savedSSO := ui.NewSignal(true)
	savedAudit := ui.NewSignal(true)
	savedDomains := ui.NewSignalFunc([]string{"acme.dev", "acme.io"}, slices.Equal[[]string])

	name := ui.NewSignal(savedName.Peek())
	region := ui.NewSignal(savedRegion.Peek())
	enforceSSO := ui.NewSignal(savedSSO.Peek())
	auditStream := ui.NewSignal(savedAudit.Peek())
	domains := ui.NewSignalFunc(slices.Clone(savedDomains.Peek()), slices.Equal[[]string])

	isDirty := ui.NewMemo(func() bool {
		return name.Get() != savedName.Get() ||
			region.Get() != savedRegion.Get() ||
			enforceSSO.Get() != savedSSO.Get() ||
			auditStream.Get() != savedAudit.Get() ||
			!slices.Equal(domains.Get(), savedDomains.Get())
	})

	wsNameErr := ui.NewMemo(func() string {
		if len(strings.TrimSpace(name.Get())) < 2 {
			return "Workspace name must be at least 2 characters."
		}
		return ""
	})
	domainErr := ui.NewMemo(func() string {
		for _, d := range domains.Get() {
			trimmed := strings.TrimSpace(d)
			if trimmed == "" || !strings.Contains(trimmed, ".") || strings.Contains(trimmed, " ") {
				return fmt.Sprintf("Invalid domain %q (example: acme.dev).", d)
			}
		}
		return ""
	})

	blockFrame(func() {
		kit.SettingsSection("General", kit.CardOptions{
			Description: "Workspace identity, primary compute region, and verified signup domains",
		}, func() {
			kit.Field("Workspace name", kit.FieldOptions{
				Description: "Visible across CLI, audit logs, and billing receipts.",
			}, func() {
				kit.TextInput(name, kit.InputOptions{Label: "Workspace name", Placeholder: "Workspace name"})
			})
			ui.Show(func() bool { return wsNameErr.Get() != "" }, func() {
				ui.Text(wsNameErr).BaseStyle(s.FontSize(kit.TypeScale.XS)).Style(s.TextColor(func() s.Color { return tokens().Danger }))
			})
			kit.Field("Primary region", kit.FieldOptions{}, func() {
				kit.Select(region, []string{"us-east-1 (Virginia)", "eu-west-1 (Dublin)", "ap-northeast-1 (Tokyo)"}, kit.SelectOptions{
					Label: "Primary region",
				})
			})
			kit.Field("Allowed domains", kit.FieldOptions{
				Description: "Type a domain and press Enter to add.",
			}, func() {
				kit.TagInput(domains, []string{"acme.dev", "acme.io", "acme.co.uk", "internal.acme"}, kit.InputOptions{
					Label:       "Allowed domains",
					Placeholder: "Add verified domain...",
				})
			})
			ui.Show(func() bool { return domainErr.Get() != "" }, func() {
				ui.Text(domainErr).BaseStyle(s.FontSize(kit.TypeScale.XS)).Style(s.TextColor(func() s.Color { return tokens().Danger }))
			})
		})

		kit.SettingsSection("Security & telemetry", kit.CardOptions{
			Description: "Authentication enforcement and real-time event streaming",
		}, func() {
			kit.Switch(enforceSSO, "Enforce SAML single sign-on for all members", kit.CheckOptions{})
			kit.Switch(auditStream, "Stream security audit events to webhook sink", kit.CheckOptions{})
		})

		// Dirty-state save bar (constant single-line status, disabled when clean or invalid)
		ui.Row().
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
				s.Width(s.Fill), s.Padding(12, 16), s.Radius(12), s.BorderWidth(1), s.Gap(10),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if isDirty.Get() {
					return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong))
				}
				return s.Of(s.Background(t.Surface), s.BorderColor(t.BorderSubtle))
			})).
			Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Box().BaseStyle(s.Size(7), s.Radius(999), s.NoShrink(true)).Style(s.Background(func() s.Color {
						t := tokens()
						if isDirty.Get() {
							return t.Warning
						}
						return t.Success
					}))
					ui.Text(func() string {
						if isDirty.Get() {
							return "Unsaved changes"
						}
						return "All changes saved"
					}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true), s.Grow(1), s.MinWidth(0)).
						Style(s.TextColor(func() s.Color {
							t := tokens()
							if isDirty.Get() {
								return t.Foreground
							}
							return t.TextSecondary
						}))
				})

				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
					kit.Button("Discard", kit.ButtonOptions{
						Variant: kit.Ghost,
						Size:    kit.Small,
					}).Disabled(func() bool { return !isDirty.Get() }).OnClick(func() {
						name.Set(savedName.Peek())
						region.Set(savedRegion.Peek())
						enforceSSO.Set(savedSSO.Peek())
						auditStream.Set(savedAudit.Peek())
						domains.Set(slices.Clone(savedDomains.Peek()))
					})

					canSave := func() bool { return isDirty.Get() && wsNameErr.Get() == "" && domainErr.Get() == "" }
					ui.Show(canSave, func() {
						kit.ConfirmMorph("Save changes", func(_ context.Context) error {
							win.Post(func() {
								savedName.Set(name.Peek())
								savedRegion.Set(region.Peek())
								savedSSO.Set(enforceSSO.Peek())
								savedAudit.Set(auditStream.Peek())
								savedDomains.Set(slices.Clone(domains.Peek()))
								win.AddToast(ui.Toast{Title: "Workspace settings saved"})
							})
							return nil
						}, kit.ConfirmMorphOptions{
							Prompt:       "Apply settings?",
							ConfirmLabel: "Save",
							DoneLabel:    "Saved",
							Size:         kit.Small,
						})
					}, func() {
						kit.Button("Save changes", kit.ButtonOptions{
							Variant: kit.Primary,
							Size:    kit.Small,
						}).Disabled(true)
					})
				})
			})
	})
}

func renderAuthOnboardingBlock() {
	tokens := kit.CurrentTokens()
	step := ui.NewSignal(0)
	email := ui.NewSignal("alex@acme.dev")
	password := ui.NewSignal("correct-horse-battery")
	otpCode := ui.NewSignal("")
	wsName := ui.NewSignal("Acme Core")
	teamSize := ui.NewSignal("11–50 engineers")

	step1Err := ui.NewSignal("")
	otpErr := ui.NewSignal("")
	wsErr := ui.NewSignal("")
	resendCount := ui.NewSignal(0)

	steps := []kit.StepItem{
		{ID: "signin", Title: "Account", Description: "Credentials"},
		{ID: "verify", Title: "Verify", Description: "6-digit code"},
		{ID: "setup", Title: "Workspace", Description: "Preferences"},
	}

	pwStrength := func() (label string, ratio float32, tone func(kit.Tokens) s.Color) {
		n := len(password.Get())
		switch {
		case n >= 14:
			return "Strong", 1.0, func(t kit.Tokens) s.Color { return t.Success }
		case n >= 8:
			return "Fair", 0.6, func(t kit.Tokens) s.Color { return t.Warning }
		default:
			return "Weak", 0.28, func(t kit.Tokens) s.Color { return t.Danger }
		}
	}

	blockFrame(func() {
		kit.Steps(steps, step, kit.StepsOptions{
			Label: "Onboarding progress",
			OnSelect: func(idx int) {
				if idx < step.Peek() {
					step.Set(idx)
				}
			},
		})

		kit.SurfaceMuted(func() {
			// Step 0: Sign in
			ui.Show(func() bool { return step.Get() == 0 }, func() {
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
					ui.Text("Sign in to continue").BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					kit.Field("Work email", kit.FieldOptions{}, func() {
						kit.TextInput(email, kit.InputOptions{Label: "Work email", Placeholder: "name@company.com"})
					})
					renderFieldError(step1Err)
					kit.Field("Password", kit.FieldOptions{}, func() {
						kit.PasswordInput(password, kit.PasswordOptions{InputOptions: kit.InputOptions{Label: "Password", Placeholder: "Minimum 8 characters"}})
					})
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
						ui.Box().BaseStyle(s.Grow(1), s.Height(4), s.Radius(999), s.Overflow(s.Clip)).
							Style(s.Background(func() s.Color { return tokens().Border })).
							Children(func() {
								ui.Box().BaseStyle(s.Height(s.Fill), s.Radius(999)).
									Style(s.Dynamic(func() s.Attr {
										_, r, col := pwStrength()
										return s.Of(s.Width(s.Percent(r*100)), s.Background(col(tokens())))
									}))
							})
						ui.Text(func() string {
							lbl, _, _ := pwStrength()
							return lbl
						}).BaseStyle(s.FontSize(11), s.FontWeight(kit.TypeScale.LabelWeight), s.NoShrink(true)).
							Style(s.TextColor(func() s.Color {
								_, _, col := pwStrength()
								return col(tokens())
							}))
					})
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
						kit.Button("Use Passkey / SSO", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
							step1Err.Set("")
							otpErr.Set("")
							step.Set(2)
							ui.Current().AddToast(ui.Toast{Title: "Verified with Passkey", Type: "success"})
						})
						kit.Button("Continue", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
							local, dom, ok := strings.Cut(strings.TrimSpace(email.Peek()), "@")
							if !ok || local == "" || !strings.Contains(dom, ".") || len(password.Peek()) < 8 {
								step1Err.Set("Provide a valid work email and an 8+ character password.")
								return
							}
							step1Err.Set("")
							step.Set(1)
						})
					})
				})
			})

			// Step 1: 6-digit OTP verification
			ui.Show(func() bool { return step.Get() == 1 }, func() {
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(14)).Children(func() {
					ui.Column().BaseStyle(s.Gap(4)).Children(func() {
						ui.Text("Verify your email").BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(func() string { return "Enter the 6-digit code sent to " + email.Get() }).
							BaseStyle(s.FontSize(kit.TypeScale.XS)).
							Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
					})
					kit.OTPInput(otpCode, kit.OTPInputOptions{
						Label:  "Verification code",
						Length: 6,
						Groups: []int{3, 3},
					})
					renderFieldError(otpErr)
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6)).Children(func() {
							kit.Button("Fill demo code", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
								otpCode.Set("482910")
								otpErr.Set("")
							})
							kit.Button(func() string {
								if n := resendCount.Get(); n > 0 {
									return fmt.Sprintf("Resend (%d)", n)
								}
								return "Resend code"
							}, kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
								resendCount.Set(resendCount.Peek() + 1)
								ui.Current().AddToast(ui.Toast{Title: "Sent fresh code to " + email.Peek()})
							})
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Children(func() {
							kit.Button("Back", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { step.Set(0) })
							kit.Button("Verify code", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
								if len(strings.TrimSpace(otpCode.Peek())) != 6 {
									otpErr.Set("Enter all 6 verification digits (or click Fill demo code).")
									return
								}
								otpErr.Set("")
								step.Set(2)
							})
						})
					})
				})
			})

			// Step 2: Workspace setup
			ui.Show(func() bool { return step.Get() == 2 }, func() {
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
					ui.Text("Configure workspace").BaseStyle(s.FontSize(16), s.FontWeight(kit.TypeScale.HeadingWeight)).
						Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					kit.Field("Workspace name", kit.FieldOptions{}, func() {
						kit.TextInput(wsName, kit.InputOptions{Label: "Onboarding workspace name", Placeholder: "Acme Core"})
					})
					renderFieldError(wsErr)
					kit.Field("Team size", kit.FieldOptions{}, func() {
						kit.Select(teamSize, []string{"1–10 engineers", "11–50 engineers", "51–250 engineers", "250+ engineers"}, kit.SelectOptions{
							Label: "Team size",
						})
					})
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
						kit.Button("Back", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { step.Set(1) })
						kit.Button("Launch workspace", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
							if strings.TrimSpace(wsName.Peek()) == "" {
								wsErr.Set("Workspace name cannot be empty.")
								return
							}
							wsErr.Set("")
							step.Set(3)
						})
					})
				})
			})

			// Step 3: Complete
			ui.Show(func() bool { return step.Get() >= 3 }, func() {
				kit.Result(kit.ResultOptions{
					Tone:        kit.SuccessTone,
					Title:       "Workspace ready",
					Description: "Verified " + email.Peek() + " and provisioned " + wsName.Peek() + ".",
					Actions: func() {
						kit.Button("Restart flow", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							otpCode.Set("")
							resendCount.Set(0)
							step.Set(0)
						})
					},
				})
			})
		}, s.Width(s.Fill), s.MinHeight(290), s.Padding(18), s.Radius(14))
	})
}

func renderPricingCalculatorBlock() {
	tokens := kit.CurrentTokens()
	cadence := ui.NewSignal(1) // 0=Monthly, 1=Annual (-20%)
	seats := ui.NewSignal(18.0)
	eventsM := ui.NewSignal(12.0)
	addSSO := ui.NewSignal(false)
	addAudit := ui.NewSignal(false)
	addSLA := ui.NewSignal(false)
	checkoutOpen := ui.NewSignal(false)
	chosenTier := ui.NewSignal("Growth")

	type tierSpec struct {
		ID       string
		Name     string
		Base     float64
		SeatCost float64
		MaxSeats float64
		MaxEvM   float64
		Summary  string
	}
	tiers := []tierSpec{
		{"starter", "Starter", 19, 8, 5, 2, "Up to 5 seats · 2M events/mo"},
		{"growth", "Growth", 59, 12, 40, 25, "Up to 40 seats · 25M events/mo"},
		{"scale", "Scale", 149, 15, 200, 100, "Up to 200 seats · 100M events/mo"},
	}

	addonsMonthlyPeek := func() float64 {
		var sum float64
		if addSSO.Peek() {
			sum += 49
		}
		if addAudit.Peek() {
			sum += 79
		}
		if addSLA.Peek() {
			sum += 99
		}
		return sum
	}
	addonsMonthly := func() float64 {
		var sum float64
		if addSSO.Get() {
			sum += 49
		}
		if addAudit.Get() {
			sum += 79
		}
		if addSLA.Get() {
			sum += 99
		}
		return sum
	}
	recommendedTier := func() string {
		sVal, eVal := seats.Get(), eventsM.Get()
		if sVal <= 5 && eVal <= 2 && !addSSO.Get() && !addAudit.Get() && !addSLA.Get() {
			return "Starter"
		}
		if sVal <= 40 && eVal <= 25 && !addSLA.Get() {
			return "Growth"
		}
		return "Scale"
	}
	tierMonthlyPeek := func(tr tierSpec) float64 {
		sVal := max(1, seats.Peek())
		eVal := max(1, eventsM.Peek())
		total := tr.Base + sVal*tr.SeatCost + eVal*2.5 + addonsMonthlyPeek()
		if cadence.Peek() == 1 {
			total *= 0.8
		}
		return total
	}
	tierMonthly := func(tr tierSpec) float64 {
		sVal := max(1, seats.Get())
		eVal := max(1, eventsM.Get())
		total := tr.Base + sVal*tr.SeatCost + eVal*2.5 + addonsMonthly()
		if cadence.Get() == 1 {
			total *= 0.8
		}
		return total
	}
	findTier := func(name string) tierSpec {
		for _, tr := range tiers {
			if tr.Name == name {
				return tr
			}
		}
		return tiers[1]
	}

	blockFrame(func() {
		blockHeaderBar("Pricing calculator", "Estimate monthly or annual spend by seats, event volume, and compliance add-ons", func() {
			blockSegmentedControl(cadence, "Billing cadence", "Monthly", "Annual (-20%)")
		})

		kit.SurfaceMuted(func() {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(16), s.Width(s.Fill)).Children(func() {
				ui.Column().BaseStyle(s.Grow(1), s.Basis(220), s.MinWidth(180), s.Gap(6)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
						ui.Text("Team seats").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(func() string { return fmt.Sprintf("%d seats", int(seats.Get())) }).
							BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
					kit.Slider(seats, kit.NumberOptions{Label: "Team seats", Min: 1, Max: 120, Step: 1})
				})
				ui.Column().BaseStyle(s.Grow(1), s.Basis(220), s.MinWidth(180), s.Gap(6)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
						ui.Text("Monthly events").BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
						ui.Text(func() string { return fmt.Sprintf("%dM events", int(eventsM.Get())) }).
							BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"), s.FontWeight(kit.TypeScale.LabelWeight)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground }))
					})
					kit.Slider(eventsM, kit.NumberOptions{Label: "Monthly events", Min: 1, Max: 100, Step: 1})
				})
			})
			kit.Separator()
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(16), s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				kit.Switch(addSSO, "SAML SSO (+$49/mo)", kit.CheckOptions{})
				kit.Switch(addAudit, "Audit stream (+$79/mo)", kit.CheckOptions{})
				kit.Switch(addSLA, "24/7 SLA (+$99/mo)", kit.CheckOptions{})
			})
		}, s.Width(s.Fill), s.Padding(14), s.Gap(12), s.Radius(12))

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
			for _, tr := range tiers {
				tier := tr
				isRec := func() bool { return recommendedTier() == tier.Name }
				overCap := func() bool { return seats.Get() > tier.MaxSeats || eventsM.Get() > tier.MaxEvM }
				kit.Card(tier.Name, kit.CardOptions{
					Description: tier.Summary,
					Style:       []s.Attr{s.Grow(1), s.Basis(210), s.MinWidth(190)},
					Heading: kit.Override{
						Trailing: func() {
							ui.Show(isRec, func() {
								kit.BadgeWith("Recommended", kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
							})
						},
					},
				}, func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Baseline), s.Gap(4)).Children(func() {
						kit.AnimatedCounter(func() float64 { return tierMonthly(tier) }, kit.AnimatedCounterOptions{
							Prefix:   "$",
							Decimals: 0,
							TextStyle: []s.Attr{
								s.FontSize(26), s.FontWeight(kit.TypeScale.HeadingWeight),
								s.FontFeatures("tnum"), s.LetterSpacing(-0.6),
							},
						})
						ui.Text("/mo").BaseStyle(s.FontSize(kit.TypeScale.XS)).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					})
					ui.Text(func() string {
						if overCap() {
							return "Exceeds included tier cap"
						}
						return "Fits current workload"
					}).BaseStyle(s.FontSize(kit.TypeScale.XS)).
						Style(s.TextColor(func() s.Color {
							if overCap() {
								return tokens().Warning
							}
							return tokens().TextSecondary
						}))
					kit.Button(func() string {
						if isRec() {
							return "Continue with " + tier.Name
						}
						return "Choose " + tier.Name
					}, kit.ButtonOptions{
						Variant:  kit.Primary,
						Size:     kit.Small,
						Override: kit.Override{Style: []s.Attr{s.Width(s.Fill)}},
					}).OnClick(func() {
						chosenTier.Set(tier.Name)
						checkoutOpen.Set(true)
					})
				})
			}
		})

		kit.Dialog(checkoutOpen, kit.ModalOptions{
			Title: "Quote summary",
			Label: "Pricing quote summary",
			Style: []s.Attr{s.Width(420), s.MaxWidth(s.Percent(92))},
		}, func() {
			galleryKeyedView(func() string {
				return fmt.Sprintf("%s:%d:%d:%d", chosenTier.Get(), int(seats.Get()), int(eventsM.Get()), cadence.Get())
			}, func(_ string) {
				tr := findTier(chosenTier.Peek())
				sVal, eVal := seats.Peek(), eventsM.Peek()
				cadLabel := "Monthly"
				if cadence.Peek() == 1 {
					cadLabel = "Annual (20% off)"
				}
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
					kit.PropertyList(func() {
						kit.KeyValue("Plan tier", tr.Name, kit.Override{})
						kit.Separator()
						kit.KeyValue("Cadence", cadLabel, kit.Override{})
						kit.Separator()
						kit.KeyValue("Seats", fmt.Sprintf("%d × $%.0f", int(sVal), tr.SeatCost), kit.Override{})
						kit.Separator()
						kit.KeyValue("Events", fmt.Sprintf("%dM × $2.50", int(eVal)), kit.Override{})
						kit.Separator()
						kit.KeyValue("Estimated total", fmt.Sprintf("$%.0f / mo", tierMonthlyPeek(tr)), kit.Override{})
					})
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
						kit.Button("Close", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { checkoutOpen.Set(false) })
						kit.Button("Confirm quote", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
							checkoutOpen.Set(false)
							ui.Current().AddToast(ui.Toast{Title: fmt.Sprintf("Locked %s quote ($%.0f/mo)", tr.Name, tierMonthlyPeek(tr)), Type: "success"})
						})
					})
				})
			})
		})
	})
}

func renderNotificationMatrixBlock() {
	tokens := kit.CurrentTokens()
	filterCat := ui.NewSignal("All")

	type notifRule struct {
		ID       string
		Event    string
		Category string
		InApp    bool
		Email    bool
		Slack    bool
		Webhook  bool
		Muted    bool
	}
	defaults := []notifRule{
		{"dep-fail", "Deployment failed", "Releases", true, true, true, true, false},
		{"dep-ok", "Deployment succeeded", "Releases", true, false, true, false, false},
		{"sec-alert", "New SSH key or token", "Security", true, true, true, true, false},
		{"quota-warn", "Usage crossed 85%", "Billing", true, true, false, true, false},
		{"pr-review", "PR review requested", "Workflow", true, false, true, false, false},
		{"digest", "Weekly summary digest", "Workflow", false, true, false, false, true},
	}
	rules := ui.NewSignalFunc(slices.Clone(defaults), nil)
	saved := ui.NewSignalFunc(slices.Clone(defaults), nil)

	isDirty := func() bool {
		return !slices.Equal(rules.Get(), saved.Get())
	}
	ruleIDs := ui.NewMemoFunc(func() []string {
		cat := filterCat.Get()
		var ids []string
		for _, r := range rules.Get() {
			if cat == "All" || r.Category == cat {
				ids = append(ids, r.ID)
			}
		}
		return ids
	}, slices.Equal[[]string])

	findRule := func(list []notifRule, id string) (notifRule, int) {
		for i, r := range list {
			if r.ID == id {
				return r, i
			}
		}
		return notifRule{}, -1
	}
	toggleCell := func(id string, ch int) {
		cur := slices.Clone(rules.Peek())
		_, idx := findRule(cur, id)
		if idx < 0 {
			return
		}
		switch ch {
		case 0:
			cur[idx].InApp = !cur[idx].InApp
		case 1:
			cur[idx].Email = !cur[idx].Email
		case 2:
			cur[idx].Slack = !cur[idx].Slack
		case 3:
			cur[idx].Webhook = !cur[idx].Webhook
		case 4:
			cur[idx].Muted = !cur[idx].Muted
		}
		rules.Set(cur)
	}
	toggleColumn := func(ch int) {
		cur := slices.Clone(rules.Peek())
		vis := ruleIDs.Peek()
		allOn := true
		for _, id := range vis {
			r, _ := findRule(cur, id)
			var on bool
			switch ch {
			case 0:
				on = r.InApp
			case 1:
				on = r.Email
			case 2:
				on = r.Slack
			case 3:
				on = r.Webhook
			}
			if !on {
				allOn = false
				break
			}
		}
		for _, id := range vis {
			_, idx := findRule(cur, id)
			if idx < 0 {
				continue
			}
			switch ch {
			case 0:
				cur[idx].InApp = !allOn
			case 1:
				cur[idx].Email = !allOn
			case 2:
				cur[idx].Slack = !allOn
			case 3:
				cur[idx].Webhook = !allOn
			}
		}
		rules.Set(cur)
	}

	blockFrame(func() {
		blockHeaderBar("Notification matrix", "Configure delivery channels per event and bulk-toggle columns", func() {
			kit.Select(filterCat, []string{"All", "Releases", "Security", "Billing", "Workflow"}, kit.SelectOptions{
				Label:   "Event category",
				Trigger: kit.Override{Style: []s.Attr{s.MinWidth(130), s.Height(30), s.MinHeight(30)}},
			})
			kit.Button("Mute non-critical", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
				cur := slices.Clone(rules.Peek())
				for i := range cur {
					if cur[i].Category != "Security" {
						cur[i].Muted = true
					}
				}
				rules.Set(cur)
			})
			kit.Button("Reset defaults", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
				rules.Set(slices.Clone(defaults))
			})
		})

		galleryHorizontalScroll("Notification permission matrix", s.Palette.Surface, func() {
			ui.Column().BaseStyle(s.MinWidth(600), s.Width(s.Fill), s.Radius(12), s.BorderWidth(1), s.Overflow(s.Clip)).
				Style(s.Dynamic(func() s.Attr { return s.BorderColor(tokens().Border) })).
				Children(func() {
					ui.Row().
						BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8, 12), s.Gap(8), s.BorderWidth(0, 0, 1, 0)).
						Style(s.Dynamic(func() s.Attr {
							t := tokens()
							return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.Border))
						})).
						Children(func() {
							ui.Text("Event").BaseStyle(s.Grow(1), s.Basis(200), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
							for chIdx, chName := range []string{"In-app", "Email", "Slack", "Webhook"} {
								ci := chIdx
								kit.Button(chName, kit.ButtonOptions{
									Variant: kit.Ghost,
									Size:    kit.Small,
									Override: kit.Override{
										Style: []s.Attr{s.Width(80), s.MinHeight(24), s.Height(24), s.Padding(0, 4), s.FontSize(kit.TypeScale.XS)},
									},
								}).Label("Toggle all " + chName).OnClick(func() { toggleColumn(ci) })
							}
							ui.Text("Status").BaseStyle(s.Width(76), s.TextAlign(s.End), s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						})

					galleryIDList(ruleIDs, func(ruleID string) {
						rowRule := func() notifRule {
							r, _ := findRule(rules.Get(), ruleID)
							return r
						}
						initial, _ := findRule(rules.Peek(), ruleID)
						ui.Row().
							BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8, 12), s.Gap(8), s.BorderWidth(0, 0, 1, 0)).
							Style(s.Dynamic(func() s.Attr {
								return s.BorderColor(tokens().BorderSubtle)
							})).
							Children(func() {
								ui.Column().BaseStyle(s.Grow(1), s.Basis(200), s.MinWidth(0), s.Gap(2)).Children(func() {
									ui.Text(initial.Event).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight), s.SingleLine(true)).
										Style(s.TextColor(func() s.Color {
											if rowRule().Muted {
												return tokens().TextMuted
											}
											return tokens().Foreground
										}))
									ui.Text(initial.Category).BaseStyle(s.FontSize(11)).
										Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
								})
								for chIdx := 0; chIdx < 4; chIdx++ {
									ci := chIdx
									ui.Box().BaseStyle(s.Width(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
										ui.ButtonBase().Role(ui.RoleCheckBox).
											Label(fmt.Sprintf("%s channel %d", initial.Event, ci)).
											Checked(func() bool {
												r := rowRule()
												switch ci {
												case 0:
													return r.InApp
												case 1:
													return r.Email
												case 2:
													return r.Slack
												default:
													return r.Webhook
												}
											}).
											BaseStyle(s.Size(20), s.Radius(5), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
											Style(s.Dynamic(func() s.Attr {
												r := rowRule()
												var on bool
												switch ci {
												case 0:
													on = r.InApp
												case 1:
													on = r.Email
												case 2:
													on = r.Slack
												default:
													on = r.Webhook
												}
												t := tokens()
												if on && !r.Muted {
													return s.Of(s.Background(t.Foreground), s.BorderColor(t.Foreground), s.TextColor(t.Background))
												}
												if on && r.Muted {
													return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong), s.TextColor(t.TextMuted))
												}
												return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
											})).
											OnClick(func() { toggleCell(ruleID, ci) }).
											Children(func() {
												ui.Icon(lucide.Check()).BaseStyle(s.Size(12)).Hidden(func() bool {
													r := rowRule()
													switch ci {
													case 0:
														return !r.InApp
													case 1:
														return !r.Email
													case 2:
														return !r.Slack
													default:
														return !r.Webhook
													}
												}).AccessHidden(true)
											})
									})
								}
								ui.Box().BaseStyle(s.Width(76), s.Align(s.End)).Children(func() {
									kit.Button(func() string {
										if rowRule().Muted {
											return "Muted"
										}
										return "Active"
									}, kit.ButtonOptions{
										Variant: kit.Ghost,
										Size:    kit.Small,
										Override: kit.Override{
											Style: []s.Attr{s.MinHeight(24), s.Height(24), s.Padding(0, 8), s.Radius(999)},
										},
									}).OnClick(func() { toggleCell(ruleID, 4) })
								})
							})
					})
				})
		})

		galleryDirtyBar(galleryDirtyBarConfig{
			IsDirty:   isDirty,
			CleanText: "Notification preferences synced",
			DirtyText: "Pending matrix updates",
			OnDiscard: func() { rules.Set(slices.Clone(saved.Peek())) },
			OnSave: func() {
				prev := slices.Clone(saved.Peek())
				saved.Set(slices.Clone(rules.Peek()))
				ui.Current().AddToast(ui.Toast{
					Title:  "Notification preferences saved",
					Action: "Undo",
					OnAction: func() {
						rules.Set(prev)
						saved.Set(prev)
					},
				})
			},
		})
	})
}

func renderReleaseReadinessBlock() {
	tokens := kit.CurrentTokens()
	win := ui.Current()
	selectedRelease := ui.NewSignal("v0.6.0-rc2")
	activeGateID := ui.NewSignal("wasm-size")
	shipDialogOpen := ui.NewSignal(false)
	releaseNotes := ui.NewSignal("Batch 3 gallery expansion + checkerboard icon plates")
	shippedReleases := ui.NewSignalFunc(map[string]bool{}, nil)
	var stopRerun func()
	ui.OnCleanup(func() {
		if stopRerun != nil {
			stopRerun()
		}
	})

	type gateItem struct {
		ID      string
		Release string
		Title   string
		Owner   string
		Status  string // Passed, Failed, Pending, Running
		Detail  string
	}
	gates := ui.NewSignalFunc([]gateItem{
		{"ci-tests", "v0.6.0-rc2", "Go & race test suite", "CI Runner", "Passed", "All 142 tests passed with -race enabled (18.4s)."},
		{"wasm-size", "v0.6.0-rc2", "WASM gzip size budget (< 12 MB)", "Build Bot", "Failed", "Current gzip 12.14 MB exceeds 12.00 MB soft cap by 140 KB; re-run after trimming unused symbols."},
		{"sast-scan", "v0.6.0-rc2", "Security & dependency audit", "SecOps", "Passed", "go mod verify & govulncheck reported 0 advisories."},
		{"db-mig", "v0.6.0-rc2", "Schema migration dry-run", "Maya Lin", "Passed", "024_indexes.sql verified idempotent on staging snapshot."},
		{"signoff", "v0.6.0-rc2", "Release lead sign-off", "Elena Vance", "Pending", "Requires manual confirmation after blocking gates pass."},
		{"hf-ci", "v0.5.9-hotfix", "Hotfix regression tests", "CI Runner", "Passed", "Targeted regression suite passed in 6.2s."},
		{"hf-sign", "v0.5.9-hotfix", "On-call lead sign-off", "Samir Patel", "Passed", "Approved for immediate rollout."},
	}, nil)

	releaseGates := ui.NewMemoFunc(func() []string {
		rel := selectedRelease.Get()
		var ids []string
		for _, g := range gates.Get() {
			if g.Release == rel {
				ids = append(ids, g.ID)
			}
		}
		return ids
	}, slices.Equal[[]string])

	setGateStatus := func(id, status, detail string) {
		cur := slices.Clone(gates.Peek())
		for i := range cur {
			if cur[i].ID == id {
				cur[i].Status = status
				if detail != "" {
					cur[i].Detail = detail
				}
				break
			}
		}
		gates.Set(cur)
	}
	statsFor := func() (passed, blockers int, ratio float64) {
		rel := selectedRelease.Get()
		total := 0
		for _, g := range gates.Get() {
			if g.Release != rel {
				continue
			}
			total++
			if g.Status == "Passed" {
				passed++
			} else {
				blockers++
			}
		}
		if total > 0 {
			ratio = float64(passed) / float64(total)
		}
		return passed, blockers, ratio
	}
	activeGate := func() gateItem {
		id := activeGateID.Get()
		for _, g := range gates.Get() {
			if g.ID == id && g.Release == selectedRelease.Get() {
				return g
			}
		}
		for _, g := range gates.Get() {
			if g.Release == selectedRelease.Get() {
				return g
			}
		}
		return gateItem{}
	}

	blockFrame(func() {
		blockHeaderBar("Release readiness", "Verify automated gates, resolve blockers, and sign off production ship", func() {
			kit.Select(selectedRelease, []string{"v0.6.0-rc2", "v0.5.9-hotfix"}, kit.SelectOptions{
				Label:   "Target release",
				Trigger: kit.Override{Style: []s.Attr{s.MinWidth(148), s.Height(30), s.MinHeight(30)}},
			})
			kit.Button(func() string {
				if shippedReleases.Get()[selectedRelease.Get()] {
					return "Shipped"
				}
				_, blockers, _ := statsFor()
				if blockers > 0 {
					return fmt.Sprintf("Blocked (%d)", blockers)
				}
				return "Ship release"
			}, kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).
				Disabled(func() bool {
					if shippedReleases.Get()[selectedRelease.Get()] {
						return true
					}
					_, blockers, _ := statsFor()
					return blockers > 0
				}).
				OnClick(func() { shipDialogOpen.Set(true) })
		})

		kit.ProgressWith(func() float64 {
			_, _, r := statsFor()
			return r * 100
		}, kit.ProgressOptions{Label: "Gate completion", ShowValue: true})

		ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8)).Children(func() {
			galleryIDList(releaseGates, func(gateID string) {
				var initial gateItem
				for _, g := range gates.Peek() {
					if g.ID == gateID {
						initial = g
						break
					}
				}
				liveGate := func() gateItem {
					for _, g := range gates.Get() {
						if g.ID == gateID {
							return g
						}
					}
					return initial
				}
				ui.Row().
					BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Padding(10, 12), s.Radius(10), s.BorderWidth(1), s.Gap(10), s.Wrap(true)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						if activeGate().ID == gateID {
							return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong))
						}
						return s.Of(s.Background(t.Surface), s.BorderColor(t.BorderSubtle))
					})).
					Children(func() {
						ui.Column().BaseStyle(s.Grow(1), s.Basis(200), s.MinWidth(0), s.Gap(2)).Children(func() {
							ui.Text(initial.Title).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight)).
								Style(s.TextColor(func() s.Color { return tokens().Foreground }))
							ui.Text("Owner: " + initial.Owner).BaseStyle(s.FontSize(11.5)).
								Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
						})
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
							galleryKeyedView(func() string { return liveGate().Status }, func(st string) {
								tone := kit.BadgeSuccess
								if st == "Failed" {
									tone = kit.BadgeDanger
								} else if st == "Pending" {
									tone = kit.BadgeWarning
								} else if st == "Running" {
									tone = kit.BadgeSky
								}
								kit.BadgeWith(st, kit.BadgeOptions{Tone: tone, Size: kit.Small, Pill: true})
							})
							kit.Button("Inspect", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
								activeGateID.Set(gateID)
							})
							ui.Show(func() bool { return liveGate().Status != "Passed" }, func() {
								kit.Button(func() string {
									if liveGate().Status == "Pending" {
										return "Approve"
									}
									if liveGate().Status == "Running" {
										return "Running..."
									}
									return "Re-run"
								}, kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).
									Disabled(func() bool { return liveGate().Status == "Running" }).
									OnClick(func() {
										activeGateID.Set(gateID)
										if liveGate().Status == "Pending" {
											setGateStatus(gateID, "Passed", "Signed off by release lead.")
											return
										}
										setGateStatus(gateID, "Running", "Re-running verification check...")
										if stopRerun != nil {
											stopRerun()
										}
										stopRerun = win.After(150*time.Millisecond, func() {
											setGateStatus(gateID, "Passed", "Verified green on re-run: gzip 10.62 MB (< 12.00 MB budget).")
										})
									})
							})
						})
					})
			})
		})

		kit.SurfaceMuted(func() {
			ui.Text(func() string {
				g := activeGate()
				return fmt.Sprintf("Gate detail · %s (%s)", g.Title, g.Status)
			}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontWeight(kit.TypeScale.LabelWeight)).
				Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			ui.Text(func() string { return activeGate().Detail }).
				BaseStyle(s.FontSize(kit.TypeScale.XS), s.LineHeight(1.45)).
				Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
		}, s.Width(s.Fill), s.Padding(12), s.Gap(4), s.Radius(10))

		kit.Dialog(shipDialogOpen, kit.ModalOptions{
			Title: "Confirm production release",
			Label: "Ship release confirmation",
			Style: []s.Attr{s.Width(420), s.MaxWidth(s.Percent(92))},
		}, func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("All verification gates passed for %s. Add release notes to publish.", selectedRelease.Get())
				}).BaseStyle(s.FontSize(kit.TypeScale.SM)).Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
				kit.Field("Release notes", kit.FieldOptions{}, func() {
					kit.TextArea(releaseNotes, kit.InputOptions{Label: "Release notes", Placeholder: "Summary of changes..."})
				})
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
					kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() { shipDialogOpen.Set(false) })
					kit.Button("Confirm & ship", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small}).OnClick(func() {
						next := map[string]bool{}
						for k, v := range shippedReleases.Peek() {
							next[k] = v
						}
						rel := selectedRelease.Peek()
						next[rel] = true
						shippedReleases.Set(next)
						shipDialogOpen.Set(false)
						win.AddToast(ui.Toast{Title: "Shipped " + rel + " to production", Type: "success"})
					})
				})
			})
		})
	})
}

func commerceBlocks() []*docPage {
	return []*docPage{
		{
			ID:       "PlanBilling",
			Title:    "Plan & billing",
			Summary:  "Monthly/Annual AnimatedCounter pricing cards, quota UsageMeters, and recent invoices DataTable.",
			Keywords: "plan billing pricing animatedcounter usagemeter invoices commerce",
			Filename: "plan_billing.go",
			WhenToUse: []string{
				"Present transparent self-serve plan selection alongside real-time quota consumption and downloadable invoice history.",
			},
			Code: `kit.SegmentedControl(billingCycle, kit.Choices{Items: []kit.Choice{{Label: "Monthly"}, {Label: "Annual (Save 20%)"}}})
kit.AnimatedCounter(priceVal, kit.AnimatedCounterOptions{Prefix: "$"})
kit.UsageMeter(19.0, kit.UsageMeterOptions{Label: "Active seats", Max: 25, Unit: "seats"})`,
			Preview: func(_ int) { renderPlanBillingBlock() },
		},
		{
			ID:       "RevenueWaterfall",
			Title:    "Revenue waterfall",
			Summary:  "Quarterly MRR bridge with net new inflows, contraction/churn BarChart, and unit-economics PropertyList.",
			Keywords: "revenue waterfall mrr arr finance barchart propertylist",
			Filename: "revenue_waterfall.go",
			WhenToUse: []string{
				"Break down ending recurring revenue into new, expansion, reactivation, contraction, and churn movements.",
			},
			Code: `kit.BarChart(bars, kit.BarChartOptions{Title: "Q2 2026 MRR components", Unit: "€k"})
kit.PropertyList(func() { kit.KeyValue("SaaS quick ratio", "4.8x", kit.Override{}) })`,
			Preview: func(_ int) { renderRevenueWaterfallBlock() },
		},
		{
			ID:       "PricingCalculator",
			Title:    "Pricing calculator",
			Summary:  "Interactive seat and event-volume sliders, add-on switches, live AnimatedCounter tier pricing, and quote confirmation dialog.",
			Keywords: "pricing calculator slider seats usage animatedcounter billing quote",
			Filename: "pricing_calculator.go",
			WhenToUse: []string{
				"Help prospective teams model monthly or annual costs from usage sliders and compliance add-ons before checkout.",
			},
			Code: `kit.Slider(seats, kit.NumberOptions{Label: "Team seats", Min: 1, Max: 120, Step: 1})
kit.AnimatedCounter(monthlyCost, kit.AnimatedCounterOptions{Prefix: "$"})`,
			Preview: func(_ int) { renderPricingCalculatorBlock() },
		},
	}
}

func workspaceBlocks() []*docPage {
	return []*docPage{
		{
			ID:       "TeamAccess",
			Title:    "Team & access",
			Summary:  "Searchable member directory with inline role Select, Popconfirm removal, and Invite member Dialog.",
			Keywords: "team access rbac members invite dialog popconfirm filtertoolbar",
			Filename: "team_access.go",
			WhenToUse: []string{
				"Manage workspace member invitations, live role updates, and guarded access revocation in one view.",
			},
			Code: `kit.FilterToolbar(filters, kit.FilterToolbarOptions{Query: query, Fields: fields})
kit.DataTable(filtered, keyFn, cols, cellFn, kit.TableOptions{Label: "Team members"})
kit.Dialog(inviteOpen, kit.ModalOptions{Title: "Invite team member"}, formFn)`,
			Preview: func(_ int) { renderTeamAccessBlock() },
		},
		{
			ID:       "WorkspaceSettings",
			Title:    "Workspace settings",
			Summary:  "Form-validated SettingsSection cards with TagInput domains, switches, and dirty-state ConfirmMorph save bar.",
			Keywords: "workspace settings form field taginput switch confirmmorph dirty",
			Filename: "workspace_settings.go",
			WhenToUse: []string{
				"Provide structured workspace configuration with explicit unsaved-change tracking and one-click discard or save.",
			},
			Code: `kit.SettingsSection("General", kit.CardOptions{}, fieldsFn)
kit.TagInput(domains, suggestions, kit.InputOptions{Label: "Allowed domains"})
kit.ConfirmMorph("Save changes", saveFn, kit.ConfirmMorphOptions{DoneLabel: "Saved"})`,
			Preview: func(_ int) { renderWorkspaceSettingsBlock() },
		},
		{
			ID:       "AuthOnboarding",
			Title:    "Auth & onboarding",
			Summary:  "Three-step authentication and workspace setup wizard featuring inline validation and 6-digit OTPInput.",
			Keywords: "auth onboarding steps otpinput verification wizard",
			Filename: "auth_onboarding.go",
			WhenToUse: []string{
				"Guide new users through credential verification, 6-digit OTP entry, and initial workspace provisioning in one cohesive surface.",
			},
			Code: `kit.Steps(steps, step, kit.StepsOptions{Label: "Onboarding progress"})
kit.OTPInput(otpCode, kit.OTPInputOptions{Length: 6, Groups: []int{3, 3}})`,
			Preview: func(_ int) { renderAuthOnboardingBlock() },
		},
		{
			ID:       "NotificationMatrix",
			Title:    "Notification matrix",
			Summary:  "Event-by-channel permission grid with bulk column toggles, per-row muting, and dirty-state save bar with Undo.",
			Keywords: "notification matrix preferences permissions channels slack email webhook",
			Filename: "notification_matrix.go",
			WhenToUse: []string{
				"Present granular event-to-channel routing permissions with bulk column toggling and explicit save/discard controls.",
			},
			Code: `kit.Button("Mute non-critical", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small})
galleryDirtyBar(dirtyCfg)`,
			Preview: func(_ int) { renderNotificationMatrixBlock() },
		},
		{
			ID:       "ReleaseReadiness",
			Title:    "Release readiness",
			Summary:  "Pre-flight deployment checklist with gate status badges, blocker inspection, re-run remediation, and guarded ship dialog.",
			Keywords: "release readiness checklist gates blocker deploy progress dialog",
			Filename: "release_readiness.go",
			WhenToUse: []string{
				"Enforce automated and manual release checks before unlocking production deployment sign-off.",
			},
			Code: `kit.ProgressWith(completionPct, kit.ProgressOptions{Label: "Gate completion", ShowValue: true})
kit.Dialog(shipDialogOpen, kit.ModalOptions{Title: "Confirm production release"}, formFn)`,
			Preview: func(_ int) { renderReleaseReadinessBlock() },
		},
	}
}
