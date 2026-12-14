package gallery

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func renderPlanBillingBlock() {
	tokens := kit.CurrentTokens()
	billingCycle := ui.NewSignal(1) // 0=Monthly, 1=Annual
	activePlan := ui.NewSignal("team")

	type planTier struct {
		ID       string
		Name     string
		Summary  string
		Monthly  float64
		Annual   float64
		Features []string
	}
	plans := []planTier{
		{
			ID: "starter", Name: "Starter", Summary: "For solo builders and prototypes",
			Monthly: 29, Annual: 23,
			Features: []string{"5 team seats", "1M monthly events", "7-day log retention"},
		},
		{
			ID: "team", Name: "Team", Summary: "For product teams in production",
			Monthly: 79, Annual: 63,
			Features: []string{"25 team seats", "15M monthly events", "90-day log retention"},
		},
		{
			ID: "enterprise", Name: "Enterprise", Summary: "Custom limits and SSO controls",
			Monthly: 249, Annual: 199,
			Features: []string{"Unlimited seats", "Dedicated edge PoPs", "SAML SSO & audit stream"},
		},
	}

	type invoiceRow struct {
		ID     string
		Date   string
		Amount string
		Status string
	}
	invoices := []invoiceRow{
		{"INV-2026-09", "Sep 01, 2026", "$63.00", "Paid"},
		{"INV-2026-08", "Aug 01, 2026", "$63.00", "Paid"},
		{"INV-2026-07", "Jul 01, 2026", "$79.00", "Paid"},
	}

	blockFrame(func() {
		blockHeaderBar("Subscription & quotas", "Switch billing cadence or compare tier allowances", func() {
			kit.SegmentedControl(billingCycle, kit.Choices{
				Label: "Billing interval",
				Style: []s.Attr{s.Height(32), s.Padding(2), s.Radius(10)},
				Items: []kit.Choice{
					{Label: "Monthly", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
					{Label: "Annual (Save 20%)", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
				},
			})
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
						ui.Column().BaseStyle(s.Gap(2)).Children(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
								ui.Text(plan.Name).BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight)).
									Style(s.TextColor(func() s.Color { return tokens().Foreground }))
								ui.Show(isCurrent, func() {
									kit.BadgeWith("Current", kit.BadgeOptions{Tone: kit.BadgeNeutral, Size: kit.Small, Pill: true})
								})
							})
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
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill)).Children(func() {
			kit.SurfaceMuted(func() {
				kit.UsageMeter(usedSeats, kit.UsageMeterOptions{Label: "Active seats", Max: 25, Unit: "seats"})
			}, s.Grow(1), s.Basis(260), s.Padding(14), s.Radius(12))
			kit.SurfaceMuted(func() {
				kit.UsageMeter(usedEvents, kit.UsageMeterOptions{Label: "Monthly events", Max: 15, Unit: "M", WarnAt: 0.80})
			}, s.Grow(1), s.Basis(260), s.Padding(14), s.Radius(12))
		})

		cols := []ui.TableColumn{
			{Title: "Invoice", MinWidth: 120},
			{Title: "Date", Width: 120},
			{Title: "Amount", Width: 90, Align: s.End},
			{Title: "Status", Width: 84, Align: s.End},
			{Title: "Receipt", Width: 94, Align: s.End},
		}
		kit.DataTable(invoices, func(r invoiceRow) string { return r.ID }, cols, func(r invoiceRow, col int) {
			switch col {
			case 0:
				ui.Text(r.ID).BaseStyle(s.Font("monospace"), s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 1:
				ui.Text(r.Date).BaseStyle(s.FontSize(kit.TypeScale.XS)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			case 2:
				ui.Text(r.Amount).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum")).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			case 3:
				kit.BadgeWith(r.Status, kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
			case 4:
				kit.Button("Download", kit.ButtonOptions{
					Variant:  kit.Ghost,
					Size:     kit.Small,
					Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 8), s.Radius(8)}},
				}).OnClick(notifyAction("Downloaded " + r.ID + ".pdf"))
			}
		}, kit.TableOptions{
			Label:     "Recent invoices",
			RowHeight: 42,
			Style:     []s.Attr{s.Width(s.Fill), s.Height(180)},
		})
	})
}

func renderRevenueWaterfallBlock() {
	quarter := ui.NewSignal(1) // 0=Q1, 1=Q2, 2=Q3
	type waterfallQuarter struct {
		Label     string
		Start     string
		Net       string
		Ending    string
		Quick     string
		GrossRet  string
		Expansion string
		Bars      []kit.BarDatum
	}
	quarters := []waterfallQuarter{
		{
			Label: "Q1 2026", Start: "€148.0k", Net: "+€14.2k", Ending: "€162.2k",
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
		},
		{
			Label: "Q2 2026", Start: "€162.2k", Net: "+€22.1k", Ending: "€184.3k",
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
		},
		{
			Label: "Q3 2026", Start: "€184.3k", Net: "+€25.6k", Ending: "€209.9k",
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
		},
	}

	curQ := func() waterfallQuarter {
		return quarters[max(0, min(len(quarters)-1, quarter.Get()))]
	}

	blockFrame(func() {
		blockHeaderBar("MRR bridge & movements", "Compare starting, expansion, contraction, and ending recurring revenue", func() {
			kit.SegmentedControl(quarter, kit.Choices{
				Label: "Fiscal quarter",
				Style: []s.Attr{s.Height(32), s.Padding(2), s.Radius(10)},
				Items: []kit.Choice{
					{Label: "Q1 2026", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
					{Label: "Q2 2026", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
					{Label: "Q3 2026", Override: kit.Override{Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)}}},
				},
			})
		})

		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill)).Children(func() {
			kit.StatCard("Starting MRR", func() string { return curQ().Start }, kit.StatOptions{
				Card: kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(170), s.Padding(14)}},
			})
			kit.StatCard("Net new MRR", func() string { return curQ().Net }, kit.StatOptions{
				Trend: kit.BadgeSuccess,
				Card:  kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(170), s.Padding(14)}},
			})
			kit.StatCard("Ending MRR", func() string { return curQ().Ending }, kit.StatOptions{
				Card: kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(170), s.Padding(14)}},
			})
		})

		for qi, q := range quarters {
			idx := qi
			qd := q
			ui.Show(func() bool { return quarter.Get() == idx }, func() {
				kit.BarChart(qd.Bars, kit.BarChartOptions{
					Title:    qd.Label + " MRR components",
					Subtitle: "Positive inflows vs negative contraction & churn (€k)",
					Unit:     "€k",
					Height:   210,
				})
			})
		}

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

		cols := []ui.TableColumn{
			{Title: "Member", MinWidth: 180},
			{Title: "Role", Width: 128},
			{Title: "Status", Width: 92},
			{Title: "Actions", Width: 86, Align: s.End},
		}
		kit.DataTable(filtered, func(m teamMemberRow) string { return m.ID }, cols, func(m teamMemberRow, col int) {
			row := m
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
				ui.Watch(roleSig.Get, func(next, prev string) {
					if next != prev && next != row.Role {
						updateRole(row.ID, next)
					}
				})
				kit.Select(roleSig, roles, kit.SelectOptions{
					Label:   "Role for " + row.Name,
					Trigger: kit.Override{Style: []s.Attr{s.MinHeight(30), s.Height(30), s.Width(116)}},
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
			}
		}, kit.TableOptions{
			Label:     "Team members",
			RowHeight: 54,
			Style:     []s.Attr{s.Width(s.Fill), s.Height(250)},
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
						if !strings.Contains(addr, "@") {
							inviteErr.Set("Enter a valid email address.")
							return
						}
						inviteErr.Set("")
						localPart, _, _ := strings.Cut(addr, "@")
						name := strings.ToUpper(localPart[:1]) + localPart[1:]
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

	blockFrame(func() {
		kit.SettingsSection("General", kit.CardOptions{
			Description: "Workspace identity, primary compute region, and verified signup domains",
		}, func() {
			kit.Field("Workspace name", kit.FieldOptions{
				Description: "Visible across CLI, audit logs, and billing receipts.",
			}, func() {
				kit.TextInput(name, kit.InputOptions{Label: "Workspace name", Placeholder: "Workspace name"})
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
		})

		kit.SettingsSection("Security & telemetry", kit.CardOptions{
			Description: "Authentication enforcement and real-time event streaming",
		}, func() {
			kit.Switch(enforceSSO, "Enforce SAML single sign-on for all members", kit.CheckOptions{})
			kit.Switch(auditStream, "Stream security audit events to webhook sink", kit.CheckOptions{})
		})

		// Dirty-state save bar
		ui.Row().
			BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
				s.Width(s.Fill), s.Padding(12, 16), s.Radius(12), s.BorderWidth(1), s.Wrap(true), s.Gap(10),
			).
			Style(s.Dynamic(func() s.Attr {
				t := tokens()
				if isDirty.Get() {
					return s.Of(s.Background(t.SurfaceMuted), s.BorderColor(t.BorderStrong))
				}
				return s.Of(s.Background(t.Surface), s.BorderColor(t.BorderSubtle))
			})).
			Children(func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Show(isDirty.Get, func() {
						kit.BadgeWith("Unsaved changes", kit.BadgeOptions{Tone: kit.BadgeWarning, Size: kit.Small, Pill: true})
					}, func() {
						kit.BadgeWith("All changes saved", kit.BadgeOptions{Tone: kit.BadgeSuccess, Size: kit.Small, Pill: true})
					})
				})

				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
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

					kit.ConfirmMorph("Save changes", func(_ context.Context) error {
						savedName.Set(name.Peek())
						savedRegion.Set(region.Peek())
						savedSSO.Set(enforceSSO.Peek())
						auditStream.Set(auditStream.Peek())
						savedDomains.Set(slices.Clone(domains.Peek()))
						ui.Current().AddToast(ui.Toast{Title: "Workspace settings saved"})
						return nil
					}, kit.ConfirmMorphOptions{
						Prompt:       "Apply settings?",
						ConfirmLabel: "Save",
						DoneLabel:    "Saved",
						Size:         kit.Small,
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

	steps := []kit.StepItem{
		{ID: "signin", Title: "Account", Description: "Credentials"},
		{ID: "verify", Title: "Verify", Description: "6-digit code"},
		{ID: "setup", Title: "Workspace", Description: "Preferences"},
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
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End), s.Width(s.Fill)).Children(func() {
						kit.Button("Continue", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
							if !strings.Contains(strings.TrimSpace(email.Peek()), "@") || len(password.Peek()) < 8 {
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
					ui.Show(func() bool { return otpErr.Get() != "" }, func() {
						ui.Text(otpErr).BaseStyle(s.FontSize(kit.TypeScale.XS)).
							Style(s.TextColor(func() s.Color { return tokens().Danger }))
					})
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
						kit.Button("Fill demo code", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
							otpCode.Set("482910")
							otpErr.Set("")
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
							step.Set(0)
						})
					},
				})
			})
		}, s.Width(s.Fill), s.Padding(18), s.Radius(14))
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
	}
}
