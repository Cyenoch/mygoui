package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type foundationsState struct {
	LinkClicks   *ui.Signal[int]
	ActionClicks *ui.Signal[int]
	CardClicks   *ui.Signal[int]
	ListChoice   *ui.Signal[string]
	Scroll       *ui.ScrollState
	ScrollX      *ui.ScrollState
}

func (st *foundationsState) ensure() {
	if st.LinkClicks == nil {
		st.LinkClicks = ui.NewSignal(0)
	}
	if st.ActionClicks == nil {
		st.ActionClicks = ui.NewSignal(0)
	}
	if st.CardClicks == nil {
		st.CardClicks = ui.NewSignal(0)
	}
	if st.ListChoice == nil {
		st.ListChoice = ui.NewSignal("")
	}
	if st.Scroll == nil {
		st.Scroll = ui.NewScrollState()
	}
	if st.ScrollX == nil {
		st.ScrollX = ui.NewScrollState()
	}
}

// typographyHeadingsBody renders the six semantic heading levels.
func typographyHeadingsBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		for level := 1; level <= 6; level++ {
			mygoui.Typography(fmt.Sprintf("Heading %d", level), mygoui.TypographyOptions{
				Type: theme.SemanticType(int(theme.TypeH1) + level - 1),
			})
		}
	})
}

// typographyBodyBody renders the reading-length body roles.
func typographyBodyBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		mygoui.Typography("Body copy uses the default 16/24 role for reading-length text.",
			mygoui.TypographyOptions{Type: theme.TypeBody})
		mygoui.Typography("Body SM tightens supporting copy to 14/20.",
			mygoui.TypographyOptions{Type: theme.TypeBodySM})
		mygoui.Typography("Body XS is reserved for captions and metadata.",
			mygoui.TypographyOptions{Type: theme.TypeBodyXS})
	})
}

// typographyCodeProseBody renders inline code and grouped prose.
func typographyCodeProseBody() {
	mygoui.Typography("go test ./...", mygoui.TypographyOptions{
		Type: theme.TypeCode, Selectable: true,
	})
	mygoui.Prose(func() {
		mygoui.Paragraph("Prose groups paragraphs at a comfortable rhythm. Each block keeps its own "+
			"semantic role so assistive technology can navigate the outline.", false)
		mygoui.Paragraph("Inline code such as mygoui.Typography stays selectable inside flowing text.", true)
		mygoui.Code("go build ./internal/gallery ./examples/gallery")
	})
}

// surfaceVariantsBody renders the four surface elevation tokens.
func surfaceVariantsBody() {
	variants := []struct {
		name    string
		variant mygoui.SurfaceVariant
		detail  string
	}{
		{"Surface Default", mygoui.SurfaceDefault, "Primary content plane."},
		{"Surface Secondary", mygoui.SurfaceSecondary, "Nested groups and quiet panels."},
		{"Surface Tertiary", mygoui.SurfaceTertiary, "The deepest neutral plane."},
		{"Surface Transparent", mygoui.SurfaceTransparent, "Inherits the surrounding paint."},
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space8)).Children(func() {
		for _, item := range variants {
			mygoui.Surface(mygoui.SurfaceOptions{
				Variant: item.variant, Padding: theme.Space12, Radius: theme.RadiusScale().XL,
				FillWidth: true, Label: item.name,
			}, func() {
				mygoui.Typography(item.name, mygoui.TypographyOptions{Type: theme.TypeBodySM})
				mygoui.Typography(item.detail, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
			})
		}
	})
}

// surfacePaddingBody renders the padding and radius options.
func surfacePaddingBody() {
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space12)).Children(func() {
		for _, item := range []struct {
			label   string
			padding float32
			radius  float32
		}{
			{"Compact", theme.Space8, theme.RadiusScale().MD},
			{"Regular", theme.Space16, theme.RadiusScale().XL},
			{"Roomy", theme.Space24, theme.RadiusScale().XXXL},
		} {
			mygoui.Surface(mygoui.SurfaceOptions{
				Variant: mygoui.SurfaceSecondary, Padding: item.padding,
				Radius: item.radius, Label: item.label,
			}, func() {
				mygoui.Typography(item.label, mygoui.TypographyOptions{Type: theme.TypeBodySM})
			})
		}
	})
}

// separatorHorizontalBody renders every horizontal emphasis.
func separatorHorizontalBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space12)).Children(func() {
		for _, item := range []struct {
			name  string
			color mygoui.SeparatorColor
		}{
			{"Default", mygoui.SeparatorDefault},
			{"Secondary", mygoui.SeparatorSecondary},
			{"Tertiary", mygoui.SeparatorTertiary},
		} {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
				mygoui.Typography(item.name, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
				mygoui.Separator(mygoui.SeparatorOptions{Color: item.color})
			})
		}
	})
}

// separatorVerticalBody renders vertical rules between inline labels.
func separatorVerticalBody() {
	ui.Row().Style(s.Align(s.Center), s.Height(theme.Scale(theme.Space24)), s.Gap(theme.Space12)).Children(func() {
		mygoui.Typography("Overview", mygoui.TypographyOptions{Type: theme.TypeBodySM})
		mygoui.Separator(mygoui.SeparatorOptions{
			Orientation: mygoui.Vertical, Color: mygoui.SeparatorSecondary,
		})
		mygoui.Typography("Activity", mygoui.TypographyOptions{Type: theme.TypeBodySM})
		mygoui.Separator(mygoui.SeparatorOptions{
			Orientation: mygoui.Vertical, Color: mygoui.SeparatorTertiary,
		})
		mygoui.Typography("Settings", mygoui.TypographyOptions{Type: theme.TypeBodySM})
	})
}

// kbdChordsBody renders shortcut chords with their descriptions.
func kbdChordsBody() {
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		for _, item := range []struct {
			label string
			keys  []string
		}{
			{"Command menu", []string{"⌘", "K"}},
			{"Command palette", []string{"Ctrl", "Shift", "P"}},
			{"Dismiss", []string{"Esc"}},
		} {
			ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
				mygoui.Kbd(mygoui.KbdOptions{Keys: item.keys})
				mygoui.Typography(item.label, mygoui.TypographyOptions{
					Type: theme.TypeBodySM, Muted: true,
				})
			})
		}
	})
}

// kbdLightBody renders the background-free keycap for inline text.
func kbdLightBody() {
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
		mygoui.Typography("Press", mygoui.TypographyOptions{Type: theme.TypeBodySM})
		mygoui.Kbd(mygoui.KbdOptions{Keys: []string{"Esc"}, Light: true})
		mygoui.Typography("to close the panel.", mygoui.TypographyOptions{
			Type: theme.TypeBodySM,
		})
	})
}

// cardVariantsBody renders the four card surfaces with the same parts.
func cardVariantsBody() {
	cards := []struct {
		name        string
		variant     mygoui.CardVariant
		description string
	}{
		{"Default", mygoui.CardDefault, "Shadowed content card."},
		{"Secondary", mygoui.CardSecondary, "Quiet grouping on a page."},
		{"Tertiary", mygoui.CardTertiary, "Deeper neutral surface."},
		{"Transparent", mygoui.CardTransparent, "Composition without a fill."},
	}
	ui.Row().Style(s.Wrap(true), s.Gap(theme.Space12)).Children(func() {
		for _, item := range cards {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(theme.Scale(200))).Children(func() {
				mygoui.Card(mygoui.CardOptions{Variant: item.variant}, func() {
					mygoui.CardHeader(func() {
						mygoui.CardTitle(item.name)
						mygoui.CardDescription(item.description)
					})
					mygoui.CardContent(func() {
						mygoui.Chip(mygoui.ChipOptions{
							Label: "Live", Color: mygoui.ColorSuccess, Variant: mygoui.ChipSoft,
							Size: mygoui.ChipSmall,
						})
					}).Style(s.Padding(0, theme.Space24, theme.Space24))
				})
			})
		}
	})
}

// cardSectionsBody renders all three slots of one card.
func cardSectionsBody() {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		mygoui.Card(mygoui.CardOptions{}, func() {
			mygoui.CardHeader(func() {
				mygoui.CardTitle("Deploy preview")
				mygoui.CardDescription("Ships in about two minutes.")
			})
			mygoui.CardContent(func() {
				mygoui.Typography("Header, content and footer are separate slots, so media "+
					"and actions keep their own rhythm.", mygoui.TypographyOptions{
					Type: theme.TypeBodySM, Muted: true,
				})
			})
			mygoui.CardFooter(func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Open preview", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				})
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Dismiss", Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				})
			})
		})
	})
}

// cardInteractiveBody renders a card that is one native action.
func cardInteractiveBody(st *foundationsState) {
	st.ensure()
	mygoui.Card(mygoui.CardOptions{
		Variant: mygoui.CardSecondary, Label: "Open project details",
		OnClick: func() { st.CardClicks.Set(st.CardClicks.Peek() + 1) },
	}, func() {
		mygoui.CardHeader(func() {
			mygoui.CardTitle("Project Atlas")
			mygoui.CardDescription("Click anywhere on the card.")
		})
	})
	ui.DynamicOn(st.CardClicks.Get, func(n int) {
		mygoui.Typography(fmt.Sprintf("Card activations: %d", n), mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// linkIconBody renders the leading-icon link.
func linkIconBody(st *foundationsState) {
	st.ensure()
	mygoui.Link(mygoui.LinkOptions{
		Label: "Documentation", Icon: lucide.ArrowRight(),
		OnClick: func() { st.LinkClicks.Set(st.LinkClicks.Peek() + 1) },
	})
}

// linkTooltipBody renders a link with its hover hint.
func linkTooltipBody() {
	mygoui.Link(mygoui.LinkOptions{
		Label: "Release notes", Tooltip: "Open the component docs",
	})
}

// linkDisabledBody renders the dimmed, non-activating link.
func linkDisabledBody() {
	mygoui.Link(mygoui.LinkOptions{Label: "Disabled link", Disabled: true})
}

// linkButtonBasicBody renders the inline text action.
func linkButtonBasicBody(st *foundationsState) {
	st.ensure()
	mygoui.LinkButton(mygoui.LinkButtonOptions{
		Label: "View all", OnClick: func() { st.LinkClicks.Set(st.LinkClicks.Peek() + 1) },
	})
}

// linkButtonIconBody renders the inline action with a trailing icon.
func linkButtonIconBody() {
	mygoui.LinkButton(mygoui.LinkButtonOptions{
		Label: "Continue", Icon: lucide.ChevronRight(),
	})
}

// linkButtonDisabledBody renders the dimmed inline action.
func linkButtonDisabledBody() {
	mygoui.LinkButton(mygoui.LinkButtonOptions{Label: "Unavailable", Disabled: true})
}

// listRowsBody renders plain actionable rows with a chevron.
func listRowsBody(st *foundationsState) {
	st.ensure()
	mygoui.ListGroup(mygoui.ListGroupOptions{}, func() {
		mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
			Title: "Ada Lovelace", Description: "Owner", Chevron: true,
			OnClick: func() { st.ListChoice.Set("Ada Lovelace") },
		})
		mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
			Title: "Security", Description: "Managed by your organization", Chevron: true,
			OnClick: func() { st.ListChoice.Set("Security") },
		})
	})
	ui.DynamicOn(st.ListChoice.Get, func(choice string) {
		if choice == "" {
			choice = "None"
		}
		mygoui.Typography("Selected row: "+choice, mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// listPrefixBody renders rows with a leading icon slot.
func listPrefixBody() {
	c := ui.Current()
	mygoui.ListGroup(mygoui.ListGroupOptions{}, func() {
		mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
			Title: "Members", Description: "Twelve people",
			Prefix: func() {
				ui.Icon(lucide.Users()).Style(
					s.Width(theme.Scale(theme.IconMD)),
					s.Height(theme.Scale(theme.IconMD)),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
				)
			},
		})
		mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
			Title: "Alerts", Description: "Four unread updates",
			Prefix: func() {
				ui.Icon(lucide.Bell()).Style(
					s.Width(theme.Scale(theme.IconMD)),
					s.Height(theme.Scale(theme.IconMD)),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
				)
			},
		})
	})
}

// listSuffixBody renders rows with a trailing badge.
func listSuffixBody() {
	mygoui.ListGroup(mygoui.ListGroupOptions{}, func() {
		mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
			Title: "Notifications", Description: "Four unread updates", Chevron: true,
			Suffix: func() {
				mygoui.Chip(mygoui.ChipOptions{
					Label: "4", Color: mygoui.ColorAccent, Variant: mygoui.ChipPrimary,
					Size: mygoui.ChipSmall,
				})
			},
		})
		mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
			Title: "Deployments", Description: "Two running", Chevron: true,
			Suffix: func() {
				mygoui.Chip(mygoui.ChipOptions{
					Label: "2", Color: mygoui.ColorSuccess, Variant: mygoui.ChipSoft,
					Size: mygoui.ChipSmall,
				})
			},
		})
	})
}

// listDisabledBody renders a row that cannot be activated.
func listDisabledBody() {
	c := ui.Current()
	mygoui.ListGroup(mygoui.ListGroupOptions{}, func() {
		mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
			Title: "Delete workspace", Description: "Unavailable for owners", Disabled: true,
			Prefix: func() {
				ui.Icon(lucide.Trash2()).Style(
					s.Width(theme.Scale(theme.IconMD)),
					s.Height(theme.Scale(theme.IconMD)),
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Muted }),
				)
			},
			OnClick: func() {},
		})
	})
}

// emptyTextBody renders the placeholder Coss shows without content.
func emptyTextBody() {
	ui.Column().Style(s.Align(s.Center)).Children(func() {
		mygoui.EmptyState(mygoui.EmptyStateOptions{})
	})
}

// emptyDefaultBody renders the placeholder without a recovery action.
func emptyDefaultBody() {
	ui.Column().Style(s.Align(s.Center)).Children(func() {
		mygoui.EmptyState(mygoui.EmptyStateOptions{
			Title: "No saved searches", Description: "Searches you save appear here.",
			Icon: lucide.Search(),
		})
	})
}

// emptyActionBody renders the placeholder with a real recovery action.
func emptyActionBody(st *foundationsState) {
	st.ensure()
	ui.Column().Style(s.Align(s.Center)).Children(func() {
		mygoui.EmptyState(mygoui.EmptyStateOptions{
			Title: "No saved searches", Description: "Searches you save appear here.",
			Icon: lucide.Search(),
			Action: func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Create search", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
					Icon: lucide.Plus(), OnClick: func() { st.ActionClicks.Set(st.ActionClicks.Peek() + 1) },
				})
			},
		})
	})
	ui.DynamicOn(st.ActionClicks.Get, func(n int) {
		mygoui.Typography(fmt.Sprintf("Searches created: %d", n), mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// scrollShadowVerticalBody renders the vertically fading viewport.
func scrollShadowVerticalBody(st *foundationsState) {
	st.ensure()
	c := ui.Current()
	ui.DynamicOn(func() s.Color { return theme.ColorsFor(c).SurfaceSecondary }, func(surface s.Color) {
		mygoui.ScrollShadow(st.Scroll, mygoui.ScrollShadowOptions{
			Orientation: mygoui.ScrollShadowVertical, Height: theme.Scale(180),
			Surface: surface, Label: "Scrollable activity",
		}, func() {
			ui.Column().Style(s.Gap(theme.Space8), s.Padding(theme.Space4)).Children(func() {
				for i := 1; i <= 12; i++ {
					ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
						ui.Box().Style(
							s.Width(theme.Scale(6)),
							s.Height(theme.Scale(6)),
							s.Radius(theme.Scale(3)),
							s.Background(func() s.Color { return theme.ColorsFor(c).Accent }),
						)
						mygoui.Typography(fmt.Sprintf("Build #%d finished successfully", i),
							mygoui.TypographyOptions{Type: theme.TypeBodySM})
					})
				}
			})
		})
	})
}

// scrollShadowHorizontalBody renders the horizontally fading viewport.
func scrollShadowHorizontalBody(st *foundationsState) {
	st.ensure()
	c := ui.Current()
	ui.DynamicOn(func() s.Color { return theme.ColorsFor(c).SurfaceSecondary }, func(surface s.Color) {
		mygoui.ScrollShadow(st.ScrollX, mygoui.ScrollShadowOptions{
			Orientation: mygoui.ScrollShadowHorizontal, Height: theme.Scale(96),
			Surface: surface, Label: "Scrollable environments",
		}, func() {
			ui.Row().Style(s.Gap(theme.Space8), s.Padding(theme.Space4)).Children(func() {
				for i := 1; i <= 8; i++ {
					mygoui.Surface(mygoui.SurfaceOptions{
						Variant: mygoui.SurfaceDefault, Padding: theme.Space12,
						Radius: theme.RadiusScale().XL, Label: fmt.Sprintf("Environment %d", i),
					}, func() {
						ui.Column().Style(s.Width(theme.Scale(140)), s.Gap(theme.Space4)).Children(func() {
							mygoui.Typography(fmt.Sprintf("Environment %d", i),
								mygoui.TypographyOptions{Type: theme.TypeBodySM})
							mygoui.Typography("Healthy", mygoui.TypographyOptions{
								Type: theme.TypeBodyXS, Muted: true,
							})
						})
					})
				}
			})
		})
	})
}

// headerListBody renders a section label above its rows.
func headerListBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		mygoui.Header(mygoui.HeaderOptions{Text: "Workspace"})
		mygoui.ListGroup(mygoui.ListGroupOptions{}, func() {
			mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
				Title: "Members", Description: "Twelve people", Chevron: true,
			})
			mygoui.ListGroupItem(mygoui.ListGroupItemOptions{
				Title: "Billing", Description: "Annual plan", Chevron: true,
			})
		})
	})
}

// headerSectionsBody renders several labelled sections in one column.
func headerSectionsBody() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space16)).Children(func() {
		for _, section := range []struct {
			label string
			rows  []string
		}{
			{"Account", []string{"Profile", "Sessions"}},
			{"Organization", []string{"Members", "Billing"}},
		} {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
				mygoui.Header(mygoui.HeaderOptions{Text: section.label})
				mygoui.ListGroup(mygoui.ListGroupOptions{}, func() {
					for _, row := range section.rows {
						mygoui.ListGroupItem(mygoui.ListGroupItemOptions{Title: row, Chevron: true})
					}
				})
			})
		}
	})
}
