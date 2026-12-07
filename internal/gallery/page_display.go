package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type displayState struct {
	Prepared bool

	Tags        mygoui.TagGroupState
	SingleTags  mygoui.TagGroupState
	Removed     *ui.Set[string]
	progressSig *ui.Signal[float64]

	Progress    float64
	AlertClicks *ui.Signal[int]
}

func (s *displayState) prepare() {
	if s.AlertClicks == nil {
		s.AlertClicks = ui.NewSignal(0)
	}
	if s.progressSig == nil {
		s.progressSig = ui.NewSignal(s.Progress)
	}
	if s.Removed == nil {
		s.Removed = ui.NewSet[string]()
	}
	if s.Prepared {
		return
	}
	s.Prepared = true
	s.setProgress(65)
	s.Tags.Selected = map[string]bool{"go": true}
	s.SingleTags.Selected = map[string]bool{"react": true}
}

func (s *displayState) setProgress(v float64) {
	s.Progress = v
	if s.progressSig == nil {
		s.progressSig = ui.NewSignal(v)
		return
	}
	s.progressSig.Set(v)
}

var displayColors = []struct {
	label string
	color mygoui.StatusColor
}{
	{"Default", mygoui.ColorDefault},
	{"Accent", mygoui.ColorAccent},
	{"Success", mygoui.ColorSuccess},
	{"Warning", mygoui.ColorWarning},
	{"Danger", mygoui.ColorDanger},
}

// chipVariantsBody renders the four chip surface treatments.
func chipVariantsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, item := range []struct {
			label   string
			variant mygoui.ChipVariant
		}{
			{"Secondary", mygoui.ChipSecondary},
			{"Primary", mygoui.ChipPrimary},
			{"Soft", mygoui.ChipSoft},
			{"Tertiary", mygoui.ChipTertiary},
		} {
			mygoui.Chip(mygoui.ChipOptions{
				Label: item.label, Color: mygoui.ColorAccent, Variant: item.variant,
			})
		}
	})
}

// chipColorsBody renders the status color vocabulary in the soft variant.
func chipColorsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, color := range displayColors {
			mygoui.Chip(mygoui.ChipOptions{
				Label: color.label, Color: color.color, Variant: mygoui.ChipSoft,
			})
		}
	})
}

// chipSizesBody renders the three chip densities.
func chipSizesBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, item := range []struct {
			label string
			size  mygoui.ChipSize
		}{
			{"Small", mygoui.ChipSmall},
			{"Medium", mygoui.ChipMedium},
			{"Large", mygoui.ChipLarge},
		} {
			mygoui.Chip(mygoui.ChipOptions{
				Label: item.label, Size: item.size,
				Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft,
			})
		}
	})
}

// chipIconsBody renders chips with a leading icon.
func chipIconsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, item := range []struct {
			label string
			icon  *ui.SVG
			color mygoui.StatusColor
		}{
			{"New", lucide.Sparkles(), mygoui.ColorAccent},
			{"Shipped", lucide.CircleCheck(), mygoui.ColorSuccess},
			{"Pending", lucide.Clock(), mygoui.ColorWarning},
		} {
			mygoui.Chip(mygoui.ChipOptions{
				Label: item.label, Icon: item.icon, Color: item.color,
				Variant: mygoui.ChipSoft,
			})
		}
	})
}

// badgeVariantsBody renders the eight Coss badge variants.
func badgeVariantsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, item := range []struct {
			label   string
			variant mygoui.BadgeVariant
		}{
			{"Default", mygoui.BadgePrimary},
			{"Secondary", mygoui.BadgeSecondary},
			{"Outline", mygoui.BadgeOutline},
			{"Destructive", mygoui.BadgeDestructive},
			{"Error", mygoui.BadgeError},
			{"Info", mygoui.BadgeInfo},
			{"Success", mygoui.BadgeSuccess},
			{"Warning", mygoui.BadgeWarning},
		} {
			mygoui.Badge(mygoui.BadgeOptions{
				Label: item.label, Variant: item.variant,
			})
		}
	})
}

// badgeColorsBody renders the status colors in the soft variant.
func badgeColorsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, item := range []struct {
			label   string
			variant mygoui.BadgeVariant
		}{
			{"Failed", mygoui.BadgeError}, {"Queued", mygoui.BadgeInfo},
			{"Deployed", mygoui.BadgeSuccess}, {"Pending", mygoui.BadgeWarning},
		} {
			mygoui.Badge(mygoui.BadgeOptions{
				Label: item.label, Variant: item.variant,
			})
		}
	})
}

// badgeSizesBody renders the three badge densities.
func badgeSizesBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, item := range []struct {
			label string
			size  mygoui.BadgeSize
		}{
			{"Small", mygoui.BadgeSmall},
			{"Medium", mygoui.BadgeMedium},
			{"Large", mygoui.BadgeLarge},
		} {
			mygoui.Badge(mygoui.BadgeOptions{
				Label: item.label, Size: item.size,
				Variant: mygoui.BadgeSecondary,
			})
		}
	})
}

func badgeAnchorsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space24)).Children(func() {
		mygoui.BadgeAnchor(mygoui.BadgeAnchorOptions{
			Placement: mygoui.BadgeTopRight,
			Badge:     mygoui.BadgeOptions{Label: "4", Variant: mygoui.BadgeDestructive},
		}, func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Inbox", Icon: lucide.Bell(), Variant: mygoui.ButtonOutline,
			})
		})
		mygoui.BadgeAnchor(mygoui.BadgeAnchorOptions{
			Placement: mygoui.BadgeBottomRight,
			Badge: mygoui.BadgeOptions{
				Label: "New", Variant: mygoui.BadgeSuccess, Size: mygoui.BadgeSmall,
			},
		}, func() {
			mygoui.Avatar(mygoui.AvatarOptions{Name: "Ada Lovelace"})
		})
	})
}

// avatarSizesBody renders the three avatar heights.
func avatarSizesBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space16)).Children(func() {
		mygoui.Avatar(mygoui.AvatarOptions{Name: "Ada Lovelace", Size: mygoui.AvatarSmall})
		mygoui.Avatar(mygoui.AvatarOptions{Name: "Grace Hopper", Size: mygoui.AvatarMedium})
		mygoui.Avatar(mygoui.AvatarOptions{Name: "Katherine Johnson", Size: mygoui.AvatarLarge})
	})
}

// avatarSoftBody renders the soft status fills.
func avatarSoftBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space12)).Children(func() {
		mygoui.Avatar(mygoui.AvatarOptions{
			Name: "Alan Turing", Soft: true, Color: mygoui.ColorAccent,
		})
		mygoui.Avatar(mygoui.AvatarOptions{
			Name: "Margaret Hamilton", Soft: true, Color: mygoui.ColorSuccess,
		})
		mygoui.Avatar(mygoui.AvatarOptions{
			Name: "Barbara Liskov", Soft: true, Color: mygoui.ColorWarning,
		})
	})
}

// avatarRingsBody renders the background-colored ring around avatars.
func avatarRingsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space12)).Children(func() {
		mygoui.Avatar(mygoui.AvatarOptions{Name: "Ada Lovelace", Ring: true})
		mygoui.Avatar(mygoui.AvatarOptions{
			Name: "Grace Hopper", Soft: true, Color: mygoui.ColorAccent, Ring: true,
		})
		mygoui.Avatar(mygoui.AvatarOptions{
			Name: "Alan Turing", Soft: true, Color: mygoui.ColorDanger, Ring: true,
		})
	})
}

// avatarGroupOverlapBody renders avatars overlapping with separating rings.
func avatarGroupOverlapBody() {
	mygoui.AvatarGroup(mygoui.AvatarGroupOptions{
		Size: mygoui.AvatarSmall, Ring: true,
		Avatars: []mygoui.AvatarOptions{
			{Name: "Ada Lovelace"},
			{Name: "Grace Hopper", Soft: true, Color: mygoui.ColorAccent},
			{Name: "Alan Turing", Soft: true, Color: mygoui.ColorSuccess},
			{Name: "Katherine Johnson", Soft: true, Color: mygoui.ColorWarning},
		},
	})
}

// avatarGroupOverflowBody renders the overflow-count variant.
func avatarGroupOverflowBody() {
	mygoui.AvatarGroup(mygoui.AvatarGroupOptions{
		Size: mygoui.AvatarSmall, Ring: true, Total: 7,
		Avatars: []mygoui.AvatarOptions{
			{Name: "Ada Lovelace"},
			{Name: "Grace Hopper", Soft: true, Color: mygoui.ColorAccent},
			{Name: "Alan Turing", Soft: true, Color: mygoui.ColorSuccess},
		},
	})
}

// avatarGroupGridBody renders the grid arrangement.
func avatarGroupGridBody() {
	mygoui.AvatarGroup(mygoui.AvatarGroupOptions{
		Size: mygoui.AvatarSmall, Grid: true,
		Avatars: []mygoui.AvatarOptions{
			{Name: "Ada Lovelace"},
			{Name: "Grace Hopper", Soft: true, Color: mygoui.ColorAccent},
			{Name: "Alan Turing"},
			{Name: "Katherine Johnson", Soft: true, Color: mygoui.ColorDanger},
		},
	})
}

// tagIconsBody renders standalone tags with a leading icon.
func tagIconsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.Tag(mygoui.TagOptions{Key: "go", Label: "Go", Icon: lucide.Code()})
		mygoui.Tag(mygoui.TagOptions{Key: "design", Label: "Design", Icon: lucide.Sparkles()})
		mygoui.Tag(mygoui.TagOptions{Key: "review", Label: "Review", Icon: lucide.Check()})
	})
}

// tagRemovableBody renders tags that own a remove action.
func tagRemovableBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.Tag(mygoui.TagOptions{
			Key: "engineering", Label: "Engineering", Removable: true, OnRemove: func() {},
		})
		mygoui.Tag(mygoui.TagOptions{
			Key: "research", Label: "Research", Removable: true, OnRemove: func() {},
		})
	})
}

// tagDisabledBody renders the dimmed, non-interactive tag.
func tagDisabledBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.Tag(mygoui.TagOptions{Key: "active", Label: "Active"})
		mygoui.Tag(mygoui.TagOptions{Key: "archived", Label: "Archived", Disabled: true})
	})
}

// tagGroupSingleBody renders single selection with its chosen key.
func tagGroupSingleBody(st *displayState) {
	st.prepare()
	selected := ui.NewSignal("None")
	for _, key := range []string{"react", "vue", "svelte"} {
		if st.SingleTags.IsSelected(key) {
			selected.Set(key)
			break
		}
	}
	mygoui.TagGroup(mygoui.TagGroupOptions{
		Label: "Single selection", Description: "Pick one framework.",
		Selection: mygoui.TagSelectSingle, State: &st.SingleTags,
		OnChange: func(keys []string) {
			if len(keys) == 0 {
				selected.Set("None")
				return
			}
			selected.Set(keys[0])
		},
	}, []mygoui.TagOptions{
		{Key: "react", Label: "React"},
		{Key: "vue", Label: "Vue"},
		{Key: "svelte", Label: "Svelte"},
	})
	ui.DynamicOn(selected.Get, func(sel string) {
		mygoui.Typography("Selected: "+sel, mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// tagGroupMultiBody renders multiple selection with a count.
func tagGroupMultiBody(st *displayState) {
	st.prepare()
	count := ui.NewSignal(len(st.Tags.Selected))
	mygoui.TagGroup(mygoui.TagGroupOptions{
		Label: "Multiple selection", Description: "Choose any combination.",
		Selection: mygoui.TagSelectMultiple, Size: mygoui.TagSmall,
		Variant: mygoui.TagSurface, State: &st.Tags,
		OnChange: func(keys []string) { count.Set(len(keys)) },
	}, []mygoui.TagOptions{
		{Key: "go", Label: "Go", Icon: lucide.Code()},
		{Key: "rust", Label: "Rust", Icon: lucide.Code()},
		{Key: "swift", Label: "Swift", Icon: lucide.Code()},
		{Key: "kotlin", Label: "Kotlin", Icon: lucide.Code()},
	})
	ui.DynamicOn(count.Get, func(n int) {
		mygoui.Typography(fmt.Sprintf("Selected: %d tags", n),
			mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true})
	})
}

// tagGroupRemovableBody renders removal backed by the caller's list.
func tagGroupRemovableBody(st *displayState) {
	st.prepare()
	removable := []mygoui.TagOptions{
		{Key: "design", Label: "Design"},
		{Key: "engineering", Label: "Engineering"},
		{Key: "research", Label: "Research"},
		{Key: "operations", Label: "Operations"},
	}
	visibleTags := func() []mygoui.TagOptions {
		tags := make([]mygoui.TagOptions, 0, len(removable))
		for _, tag := range removable {
			if st.Removed.Has(tag.Key) {
				continue
			}
			tag.Removable = true
			key := tag.Key
			tag.OnRemove = func() { st.Removed.Add(key) }
			tags = append(tags, tag)
		}
		return tags
	}
	mygoui.TagGroup(mygoui.TagGroupOptions{
		Label: "Removable", Description: "Removing a tag updates the caller's list.",
		Selection: mygoui.TagSelectNone,
		TagsFunc:  visibleTags,
	}, nil)
	ui.Show(func() bool { return st.Removed.Len() >= len(removable) }, func() {
		mygoui.Typography("All tags removed.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
	ui.Show(func() bool { return st.Removed.Len() > 0 }, func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Restore tags", Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
			Icon: lucide.Plus(), OnClick: func() { st.Removed.Clear() },
		})
	})
}

// alertStatusBody renders one callout per status color.
func alertStatusBody() {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space12)).Children(func() {
		for _, color := range displayColors {
			mygoui.Alert(mygoui.AlertOptions{
				Title:       color.label + " alert",
				Description: "This is the " + color.label + " status surface and foreground.",
				Status:      color.color,
			})
		}
	})
}

// alertActionBody renders a callout with a real recovery action.
func alertActionBody(st *displayState) {
	st.prepare()
	mygoui.Alert(mygoui.AlertOptions{
		Title:       "Deploy failed",
		Description: "The last build stopped before publishing.",
		Status:      mygoui.ColorDanger,
		Action: func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Retry deploy", Variant: mygoui.ButtonSecondary,
				Size: theme.ButtonSmall, Icon: lucide.Zap(),
				OnClick: func() { st.AlertClicks.Set(st.AlertClicks.Peek() + 1) },
			})
		},
	})
	ui.DynamicOn(st.AlertClicks.Get, func(n int) {
		mygoui.Typography(fmt.Sprintf("Retries: %d", n), mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// alertStatusIconBody renders a callout with its status glyph.
func alertStatusIconBody() {
	mygoui.Alert(mygoui.AlertOptions{
		Title:       "Build complete",
		Description: "Artifacts are ready to review.",
		Status:      mygoui.ColorSuccess,
		ShowIcon:    true,
	})
}

// alertIconBody renders a callout with a custom icon.
func alertIconBody() {
	mygoui.Alert(mygoui.AlertOptions{
		Title:       "Release is live",
		Description: "A custom icon appears without enabling the status glyph.",
		Status:      mygoui.ColorAccent,
		Icon:        lucide.Rocket(),
	})
}

// spinnerSizesBody renders the four spinner sizes.
func spinnerSizesBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space24)).Children(func() {
		for _, item := range []struct {
			label string
			size  mygoui.SpinnerSize
		}{
			{"Small", mygoui.SpinnerSmall},
			{"Medium", mygoui.SpinnerMedium},
			{"Large", mygoui.SpinnerLarge},
			{"Extra large", mygoui.SpinnerExtraLarge},
		} {
			ui.Column().Style(style.Align(style.Center), style.Gap(theme.Space4)).Children(func() {
				mygoui.Spinner(mygoui.SpinnerOptions{
					Size: item.size, Label: item.label + " loading",
				})
				mygoui.Typography(item.label, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
			})
		}
	})
}

// spinnerColorsBody renders the status color vocabulary.
func spinnerColorsBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space24)).Children(func() {
		for _, color := range displayColors {
			ui.Column().Style(style.Align(style.Center), style.Gap(theme.Space4)).Children(func() {
				mygoui.Spinner(mygoui.SpinnerOptions{
					Color: color.color, Label: color.label + " loading",
				})
				mygoui.Typography(color.label, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
			})
		}
	})
}

// skeletonShapesBody renders circle and bar placeholders.
func skeletonShapesBody() {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space12)).Children(func() {
		mygoui.Skeleton(mygoui.SkeletonOptions{Circle: true, Width: 40, Height: 40})
		ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(theme.Space8)).Children(func() {
			mygoui.Skeleton(mygoui.SkeletonOptions{Height: 12})
			mygoui.Skeleton(mygoui.SkeletonOptions{Width: 180, Height: 12})
		})
	})
}

// skeletonAnimationsBody renders one bar per animation mode.
func skeletonAnimationsBody() {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space12)).Children(func() {
		for _, item := range []struct {
			label     string
			animation mygoui.SkeletonAnimation
		}{
			{"Shimmer", mygoui.SkeletonShimmer},
			{"Pulse", mygoui.SkeletonPulse},
			{"None", mygoui.SkeletonNone},
		} {
			ui.Column().Style(style.Gap(theme.Space4)).Children(func() {
				mygoui.Typography(item.label, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
				mygoui.Skeleton(mygoui.SkeletonOptions{
					Width: 220, Height: 12, Animation: item.animation,
				})
			})
		}
	})
}

// skeletonGroupBody renders a synchronized group with per-shape animation off.
func skeletonGroupBody(animation mygoui.SkeletonAnimation) {
	mygoui.SkeletonGroup(mygoui.SkeletonGroupOptions{Animation: animation}, func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space12)).Children(func() {
			mygoui.Skeleton(mygoui.SkeletonOptions{
				Circle: true, Width: 40, Height: 40, Animation: mygoui.SkeletonNone,
			})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.Gap(theme.Space8)).Children(func() {
				mygoui.Skeleton(mygoui.SkeletonOptions{Height: 12, Animation: mygoui.SkeletonNone})
				mygoui.Skeleton(mygoui.SkeletonOptions{
					Width: 200, Height: 12, Animation: mygoui.SkeletonNone,
				})
			})
		})
	})
}

// progressBarBody renders the interactive determinate bar and its controls.
func progressBarBody(st *displayState) {
	st.prepare()
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space12)).Children(func() {
		mygoui.ProgressBar(mygoui.ProgressOptions{
			Label: "Upload progress", ValueFunc: st.progressSig.Get, Max: 100, ShowOutput: true,
			Color: mygoui.IndicatorAccent,
		})
		ui.Row().Style(style.Wrap(true), style.Gap(theme.Space8)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Advance", Variant: mygoui.ButtonSecondary, Size: theme.ButtonSmall,
				Icon: lucide.Plus(),
				OnClick: func() {
					if st.Progress >= 100 {
						st.setProgress(0)
					} else {
						st.setProgress(st.Progress + 10)
					}
				},
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Reset", Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				OnClick: func() { st.setProgress(0) },
			})
		})
	})
}

// progressSizesBody renders the three bar heights and their colors.
func progressSizesBody() {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space12)).Children(func() {
		for _, item := range []struct {
			label string
			value float64
			size  mygoui.ProgressSize
			color mygoui.IndicatorColor
		}{
			{"Small", 30, mygoui.ProgressSmall, mygoui.IndicatorSuccess},
			{"Medium", 55, mygoui.ProgressMedium, mygoui.IndicatorWarning},
			{"Large", 80, mygoui.ProgressLarge, mygoui.IndicatorDanger},
		} {
			mygoui.ProgressBar(mygoui.ProgressOptions{
				Label: item.label, Value: item.value, Max: 100, Size: item.size,
				Color: item.color, ShowOutput: true,
			})
		}
	})
}

// progressIndeterminateBody renders the looping unknown-total bar.
func progressIndeterminateBody() {
	mygoui.ProgressBar(mygoui.ProgressOptions{
		Label: "Indexing documents", Indeterminate: true, Size: mygoui.ProgressLarge,
		Color: mygoui.IndicatorAccent,
	})
}

// progressCircleDeterminateBody renders a ring with centered output.
func progressCircleDeterminateBody(st *displayState) {
	st.prepare()
	mygoui.ProgressCircle(mygoui.ProgressCircleOptions{
		Label: "Sync progress", ValueFunc: st.progressSig.Get, Max: 100,
		Size: mygoui.ProgressLarge, ShowOutput: true, Color: mygoui.IndicatorAccent,
	})
}

// progressCircleSizesBody renders the three ring diameters.
func progressCircleSizesBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space24)).Children(func() {
		for _, item := range []struct {
			label string
			size  mygoui.ProgressSize
			value float64
		}{
			{"Small", mygoui.ProgressSmall, 25},
			{"Medium", mygoui.ProgressMedium, 50},
			{"Large", mygoui.ProgressLarge, 75},
		} {
			ui.Column().Style(style.Align(style.Center), style.Gap(theme.Space4)).Children(func() {
				mygoui.ProgressCircle(mygoui.ProgressCircleOptions{
					Label: item.label + " progress", Value: item.value, Max: 100,
					Size: item.size, Color: mygoui.IndicatorSuccess,
				})
				mygoui.Typography(item.label, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
			})
		}
	})
}

// progressCircleIndeterminateBody renders the spinning unknown-total ring.
func progressCircleIndeterminateBody() {
	mygoui.ProgressCircle(mygoui.ProgressCircleOptions{
		Label: "Loading sync", Indeterminate: true,
		Size: mygoui.ProgressLarge, Color: mygoui.IndicatorWarning,
	})
}

// meterQuantitiesBody renders quantities with different ranges.
func meterQuantitiesBody(st *displayState) {
	st.prepare()
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space16)).Children(func() {
		mygoui.Meter(mygoui.MeterOptions{
			Label: "Storage used", ValueFunc: st.progressSig.Get, Max: 100,
			ShowOutput: true, Color: mygoui.IndicatorWarning,
		})
		mygoui.Meter(mygoui.MeterOptions{
			Label: "Seats assigned", Value: 8, Max: 12,
			ShowOutput: true, Size: mygoui.ProgressLarge, Color: mygoui.IndicatorSuccess,
		})
		mygoui.Meter(mygoui.MeterOptions{
			Label: "Request budget", Value: 92, Max: 100,
			ShowOutput: true, Size: mygoui.ProgressSmall, Color: mygoui.IndicatorDanger,
		})
	})
}

// meterColorsBody renders one value per indicator color.
func meterColorsBody() {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space16)).Children(func() {
		for _, item := range []struct {
			label string
			color mygoui.IndicatorColor
		}{
			{"Accent", mygoui.IndicatorAccent},
			{"Success", mygoui.IndicatorSuccess},
			{"Warning", mygoui.IndicatorWarning},
			{"Danger", mygoui.IndicatorDanger},
		} {
			mygoui.Meter(mygoui.MeterOptions{
				Label: item.label, Value: 65, Max: 100,
				ShowOutput: true, Color: item.color,
			})
		}
	})
}

// meterOutputBody renders a meter whose output text overrides the percentage.
func meterOutputBody() {
	mygoui.Meter(mygoui.MeterOptions{
		Label: "Seats assigned", Value: 8, Max: 12, ShowOutput: true,
		OutputText: "8 of 12 seats", Color: mygoui.IndicatorAccent,
	})
}
