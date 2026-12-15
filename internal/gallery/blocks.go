package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func buildBlockCategories() []*categorySpec {
	return []*categorySpec{
		{ID: "block-analytics", Title: "Analytics", Open: true, Pages: analyticsBlocks()},
		{ID: "block-commerce", Title: "Commerce & Finance", Open: true, Pages: commerceBlocks()},
		{ID: "block-workspace", Title: "Workspace & Team", Open: false, Pages: workspaceBlocks()},
		{ID: "block-ai-dev", Title: "AI & Developer", Open: false, Pages: aiDeveloperBlocks()},
		{ID: "block-desktop", Title: "Desktop Chrome", Open: false, Pages: desktopBlocks()},
	}
}

func blockFrame(content func()) ui.Element {
	return kit.Surface(content, s.Width(s.Fill), s.Padding(20), s.Gap(16), s.When(compact, s.Padding(12), s.Gap(12)), s.Radius(16), s.MinWidth(0))
}

func renderFieldError(errSig *ui.Signal[string]) {
	tokens := kit.CurrentTokens()
	ui.Show(func() bool { return errSig.Get() != "" }, func() {
		ui.Text(errSig).BaseStyle(s.FontSize(kit.TypeScale.XS)).
			Style(s.TextColor(func() s.Color { return tokens().Danger }))
	})
}

func blockSegmentedControl(selected *ui.Signal[int], label string, items ...string) ui.Element {
	choices := make([]kit.Choice, len(items))
	for i, item := range items {
		choices[i] = kit.Choice{
			Label: item,
			Override: kit.Override{
				Style: []s.Attr{s.MinHeight(26), s.Height(26), s.Padding(0, 10), s.Radius(8), s.FontSize(kit.TypeScale.XS)},
			},
		}
	}
	return kit.SegmentedControl(selected, kit.Choices{
		Label: label,
		Style: []s.Attr{s.Height(32), s.Padding(2), s.Radius(10)},
		Items: choices,
	})
}

func blockHeaderBar(title, subtitle string, trailing func()) ui.Element {
	tokens := kit.CurrentTokens()
	return ui.Row().BaseStyle(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Width(s.Fill), s.Gap(12), s.Wrap(true), s.MinWidth(0),
	).Children(func() {
		ui.Column().BaseStyle(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			if title != "" {
				ui.Text(title).BaseStyle(s.FontSize(kit.TypeScale.Base), s.FontWeight(kit.TypeScale.HeadingWeight)).
					Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			}
			if subtitle != "" {
				ui.Text(subtitle).BaseStyle(s.FontSize(kit.TypeScale.XS)).
					Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
			}
		})
		if trailing != nil {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true), s.MinWidth(0), s.MaxWidth(s.Fill)).Children(trailing)
		}
	})
}

// renderDeltaInline paints a crisp directional trend arrow and tabular-nums delta value.
func renderDeltaInline(delta func() string, dir func() int, positive func() bool, tokens func() kit.Tokens) ui.Element {
	col := func() s.Color {
		t := tokens()
		if dir() == 0 {
			return t.TextMuted
		}
		if positive() {
			return t.Success
		}
		return t.Danger
	}
	return ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
		ui.Icon(func() *ui.SVG {
			switch dir() {
			case 1:
				return lucide.TrendingUp()
			case -1:
				return lucide.TrendingDown()
			default:
				return lucide.ArrowRight()
			}
		}).BaseStyle(s.Size(13), s.NoShrink(true)).Style(s.TextColor(col)).AccessHidden(true)
		ui.Text(delta).BaseStyle(s.FontSize(12), s.FontWeight(kit.TypeScale.LabelWeight), s.FontFeatures("tnum"), s.NoWrap(true)).
			Style(s.TextColor(col))
	})
}

func renderBlocksOverview(state *galleryState) {
	tokens := kit.CurrentTokens()

	ui.Column().
		BaseStyle(
			s.Width(s.Fill), s.MaxWidth(stageMaxWidth), s.AlignSelf(s.Center),
			s.Padding(28, 36, 64, 36), s.Gap(28), s.MinWidth(0),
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
			kit.PageHeaderWith("Blocks", kit.PageHeaderOptions{
				Breadcrumb:    []string{"MyGo UI", "Blocks"},
				BreadcrumbFor: "Blocks overview breadcrumb",
				OnBreadcrumb: func(idx int) {
					if idx == 0 {
						state.sidebarQuery.Set("")
						state.activeSection.Set("Components")
						state.selectPage("TreeTable")
					}
				},
				Description: fmt.Sprintf("%d interactive Web & Desktop application blocks built from core MyGo UI primitives and M0 tokens.", len(state.catalog.AllBlocks)),
				Override: kit.Override{
					Trailing: func() {
						kit.BadgeWith(fmt.Sprintf("%d blocks", len(state.catalog.AllBlocks)), kit.BadgeOptions{
							Tone: kit.BadgeNeutral,
							Pill: true,
						})
					},
				},
			})

			for _, cat := range state.catalog.BlockCategories {
				c := cat
				ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(12), s.MinWidth(0)).Children(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill)).Children(func() {
						ui.Text(c.Title).
							BaseStyle(s.FontSize(18), s.FontWeight(kit.TypeScale.HeadingWeight), s.LetterSpacing(-0.3)).
							Style(s.TextColor(func() s.Color { return tokens().Foreground })).
							Role(ui.RoleHeading).Level(2)
						ui.Text(fmt.Sprintf("%d", len(c.Pages))).
							BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum")).
							Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
					})

					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
						for _, blk := range c.Pages {
							b := blk
							ui.ButtonBase().Role(ui.RoleButton).Label(b.Title).
								BaseStyle(
									s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.SpaceBetween),
									s.Grow(1), s.Basis(300), s.MinWidth(240), s.Padding(18), s.Gap(10),
									s.Radius(14), s.BorderWidth(1), s.Cursor(s.CursorPointer),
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
									state.selectBlock(b.ID)
								}).
								Children(func() {
									ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Width(s.Fill), s.Gap(8)).Children(func() {
										ui.Text(b.Title).BaseStyle(s.FontSize(15), s.FontWeight(kit.TypeScale.HeadingWeight)).
											Style(s.TextColor(func() s.Color { return tokens().Foreground }))
										ui.Icon(lucide.ArrowRight()).BaseStyle(s.Size(14), s.NoShrink(true)).
											Style(s.TextColor(func() s.Color { return tokens().TextMuted })).AccessHidden(true)
									})
									ui.Text(b.Summary).BaseStyle(s.FontSize(kit.TypeScale.XS), s.LineHeight(1.45), s.MaxLines(2)).
										Style(s.TextColor(func() s.Color { return tokens().TextSecondary }))
								})
						}
					})
				})
			}
		})
}
