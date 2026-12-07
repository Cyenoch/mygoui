package gallery

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type buttonsState struct {
	Ready bool

	Loading    *ui.Signal[bool]
	LoadingOn  *ui.Signal[bool]
	Clicks     *ui.Signal[int]
	LastAction *ui.Signal[string]

	DefaultOff *ui.Signal[bool]
	DefaultOn  *ui.Signal[bool]
	GhostOff   *ui.Signal[bool]
	GhostOn    *ui.Signal[bool]

	BoldOn     *ui.Signal[bool]
	ItalicOn   *ui.Signal[bool]
	BookmarkOn *ui.Signal[bool]

	AlignLeft   *ui.Signal[bool]
	AlignCenter *ui.Signal[bool]
	AlignRight  *ui.Signal[bool]

	OverflowOn *ui.Signal[bool]
	FiltersOn  *ui.Signal[bool]

	GridOn *ui.Signal[bool]
	ListOn *ui.Signal[bool]

	CloseClicks *ui.Signal[int]
	Presses     *ui.Signal[int]
}

func (s *buttonsState) prepare() {
	if s.Ready {
		return
	}
	s.Ready = true
	s.Loading = ui.NewSignal(false)
	s.LoadingOn = ui.NewSignal(false)
	s.Clicks = ui.NewSignal(0)
	s.LastAction = ui.NewSignal("None")
	s.DefaultOff = ui.NewSignal(false)
	s.DefaultOn = ui.NewSignal(true)
	s.GhostOff = ui.NewSignal(false)
	s.GhostOn = ui.NewSignal(true)
	s.BoldOn = ui.NewSignal(true)
	s.ItalicOn = ui.NewSignal(false)
	s.BookmarkOn = ui.NewSignal(false)
	s.AlignLeft = ui.NewSignal(false)
	s.AlignCenter = ui.NewSignal(true)
	s.AlignRight = ui.NewSignal(false)
	s.OverflowOn = ui.NewSignal(false)
	s.FiltersOn = ui.NewSignal(false)
	s.GridOn = ui.NewSignal(false)
	s.ListOn = ui.NewSignal(true)
	s.CloseClicks = ui.NewSignal(0)
	s.Presses = ui.NewSignal(0)
}

func (s *buttonsState) hit(label string) {
	s.Clicks.Set(s.Clicks.Peek() + 1)
	s.LastAction.Set(label)
}

// buttonVariantsBody renders one button per Coss variant and the shared
// activation feedback.
func buttonVariantsBody(st *buttonsState) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
			variants := []struct {
				label   string
				variant mygoui.ButtonVariant
			}{
				{"Default", mygoui.ButtonPrimary},
				{"Secondary", mygoui.ButtonSecondary},
				{"Outline", mygoui.ButtonOutline},
				{"Ghost", mygoui.ButtonGhost},
				{"Destructive", mygoui.ButtonDanger},
				{"Destructive outline", mygoui.ButtonDestructiveOutline},
				{"Link", mygoui.ButtonLink},
			}
			for _, item := range variants {
				label, variant := item.label, item.variant
				mygoui.Button(mygoui.ButtonOptions{
					Label: label, Variant: variant,
					OnClick: func() { st.hit(label) },
				})
			}
		})
		ui.Dynamic(func() {
			clicks := st.Clicks.Get()
			last := st.LastAction.Get()
			ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
				mygoui.Chip(mygoui.ChipOptions{
					Label: fmt.Sprintf("Actions fired %d", clicks),
					Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft, Size: mygoui.ChipSmall,
				})
				mygoui.Typography("Last action: "+last, mygoui.TypographyOptions{
					Type: theme.TypeBodyXS, Muted: true,
				})
			})
		})
	})
}

// buttonSizesBody renders the three button heights.
func buttonSizesBody(st *buttonsState) {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		for _, item := range []struct {
			label string
			size  theme.ButtonSize
		}{
			{"Small", theme.ButtonSmall},
			{"Medium", theme.ButtonMedium},
			{"Large", theme.ButtonLarge},
		} {
			label, size := item.label, item.size
			mygoui.Button(mygoui.ButtonOptions{
				Label: label, Variant: mygoui.ButtonSecondary, Size: size,
				OnClick: func() { st.hit(label) },
			})
		}
	})
}

// buttonIconsBody renders leading, trailing and icon-only layouts.
func buttonIconsBody(st *buttonsState) {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Download", Icon: lucide.Download(),
			OnClick: func() { st.hit("Download") },
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Continue", Variant: mygoui.ButtonSecondary, EndIcon: lucide.ArrowRight(),
			OnClick: func() { st.hit("Continue") },
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Notifications", Icon: lucide.Bell(), IconOnly: true,
			Variant: mygoui.ButtonSecondary, OnClick: func() { st.hit("Notifications") },
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Settings", Icon: lucide.Settings(), IconOnly: true,
			Variant: mygoui.ButtonGhost, OnClick: func() { st.hit("Settings") },
		})
	})
}

// buttonLoadingBody renders the pending state: a leading spinner, the full
// readable face and no activation.
func buttonLoadingBody(st *buttonsState) {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Save", LoadingFunc: st.Loading.Get,
			OnClick: func() { st.hit("Save") },
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Publish", Icon: lucide.Upload(), Variant: mygoui.ButtonSecondary, LoadingFunc: st.Loading.Get,
		})
		ui.DynamicOn(st.Loading.Get, func(loading bool) {
			mygoui.Button(mygoui.ButtonOptions{
				Label: st.loadingLabel(loading), Variant: mygoui.ButtonOutline,
				OnClick: func() { st.Loading.Set(!st.Loading.Peek()) },
			})
		})
	})
}

func (st *buttonsState) loadingLabel(loading bool) string {
	if loading {
		return "Stop loading"
	}
	return "Start loading"
}

// toggleLoadingBody shows a pending toggle that keeps its state.
func toggleLoadingBody(st *buttonsState) {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Bold", Icon: lucide.Bold(), Selected: st.LoadingOn, LoadingFunc: st.Loading.Get,
		})
		ui.DynamicOn(st.Loading.Get, func(loading bool) {
			mygoui.Button(mygoui.ButtonOptions{
				Label: st.loadingLabel(loading), Variant: mygoui.ButtonOutline,
				OnClick: func() { st.Loading.Set(!st.Loading.Peek()) },
			})
		})
	})
}

// buttonDisabledBody renders the dimmed, non-activating state.
func buttonDisabledBody() {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Unavailable", Variant: mygoui.ButtonSecondary, Disabled: true,
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Delete", Variant: mygoui.ButtonDangerSoft, Icon: lucide.Trash2(), Disabled: true,
		})
	})
}

// buttonGroupBody renders a horizontal joined group.
func buttonGroupBody(st *buttonsState) {
	mygoui.ButtonGroup(mygoui.ButtonGroupOptions{Separators: true},
		mygoui.ButtonOptions{
			Label: "Day", Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.hit("Group day") },
		},
		mygoui.ButtonOptions{
			Label: "Week", Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.hit("Group week") },
		},
		mygoui.ButtonOptions{
			Label: "Month", Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.hit("Group month") },
		},
	)
}

// buttonGroupVerticalBody keeps the vertical group at its content width.
func buttonGroupVerticalBody(st *buttonsState) {
	mygoui.ButtonGroup(mygoui.ButtonGroupOptions{
		Orientation: mygoui.GroupVertical, Separators: true,
	},
		mygoui.ButtonOptions{
			Label: "Profile", Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.hit("Group profile") },
		},
		mygoui.ButtonOptions{
			Label: "Billing", Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.hit("Group billing") },
		},
		mygoui.ButtonOptions{
			Label: "Sessions", Variant: mygoui.ButtonSecondary,
			OnClick: func() { st.hit("Group sessions") },
		},
	)
}

// buttonGroupOutlineBody renders outline segments whose shared borders
// collapse to a single hairline.
func buttonGroupOutlineBody(st *buttonsState) {
	mygoui.ButtonGroup(mygoui.ButtonGroupOptions{},
		mygoui.ButtonOptions{
			Label: "Copy", Variant: mygoui.ButtonOutline,
			OnClick: func() { st.hit("Group copy") },
		},
		mygoui.ButtonOptions{
			Label: "Move", Variant: mygoui.ButtonOutline,
			OnClick: func() { st.hit("Group move") },
		},
		mygoui.ButtonOptions{
			Label: "Delete", Variant: mygoui.ButtonOutline,
			OnClick: func() { st.hit("Group delete") },
		},
	)
}

// closeButtonBody renders the dismiss action inside the notice it closes.
func closeButtonBody(st *buttonsState) {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Wrap(true), style.Gap(theme.Space12)).Children(func() {
		mygoui.Chip(mygoui.ChipOptions{
			Label: "Dismissible", Color: mygoui.ColorWarning,
			Variant: mygoui.ChipSoft, Size: mygoui.ChipSmall,
		})
		mygoui.Typography("Release notes are up to date.", mygoui.TypographyOptions{
			Type: theme.TypeBodySM,
		})
		mygoui.CloseButton(mygoui.CloseButtonOptions{
			Label: "Dismiss notice", OnClick: func() { st.CloseClicks.Set(st.CloseClicks.Peek() + 1) },
		})
		ui.DynamicOn(st.CloseClicks.Get, func(n int) {
			mygoui.Typography(fmt.Sprintf("Dismissed %d times", n), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// closeButtonDisabledBody renders the dimmed dismiss control.
func closeButtonDisabledBody() {
	ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space12)).Children(func() {
		mygoui.Typography("Notice locked while publishing", mygoui.TypographyOptions{
			Type: theme.TypeBodySM,
		})
		mygoui.CloseButton(mygoui.CloseButtonOptions{Label: "Dismiss notice", Disabled: true})
	})
}

// toggleDefaultBody renders the default surface in both states.
func toggleDefaultBody(st *buttonsState) {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Default off", Selected: st.DefaultOff, OnChange: func(bool) {},
		})
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Default on", Selected: st.DefaultOn, OnChange: func(bool) {},
		})
	})
}

// toggleGhostBody renders the ghost surface in both states.
func toggleGhostBody(st *buttonsState) {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Ghost off", Variant: mygoui.ToggleGhost,
			Selected: st.GhostOff, OnChange: func(bool) {},
		})
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Ghost on", Variant: mygoui.ToggleGhost,
			Selected: st.GhostOn, OnChange: func(bool) {},
		})
	})
}

// toggleIconsBody renders icon and icon-only toggles.
func toggleIconsBody(st *buttonsState) {
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Bold", Icon: lucide.Bold(), Selected: st.BoldOn,
			OnChange: func(bool) {},
		})
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Italic", Icon: lucide.Italic(), Variant: mygoui.ToggleGhost,
			Selected: st.ItalicOn, OnChange: func(bool) {},
		})
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Bookmark", Icon: lucide.Bookmark(), IconOnly: true,
			Selected: st.BookmarkOn, OnChange: func(bool) {},
		})
	})
}

// toggleDisabledBody renders disabled toggles in both states.
func toggleDisabledBody() {
	off, on := ui.NewSignal(false), ui.NewSignal(true)
	ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(theme.Space8)).Children(func() {
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Unavailable", Selected: off, Disabled: true,
		})
		mygoui.ToggleButton(mygoui.ToggleButtonOptions{
			Label: "Locked on", Selected: on, Disabled: true,
		})
	})
}

// toggleGroupBody renders the joined single-selection group and its state.
func toggleGroupBody(st *buttonsState) {
	mygoui.ToggleButtonGroup(mygoui.ToggleButtonGroupOptions{
		Orientation: mygoui.Horizontal, Separators: true,
	},
		mygoui.ToggleButtonOptions{
			Label: "Left", Icon: lucide.AlignLeft(), Selected: st.AlignLeft,
			OnChange: func(on bool) {
				if on {
					st.AlignCenter.Set(false)
					st.AlignRight.Set(false)
				}
			},
		},
		mygoui.ToggleButtonOptions{
			Label: "Center", Icon: lucide.AlignCenter(), Selected: st.AlignCenter,
			OnChange: func(on bool) {
				if on {
					st.AlignLeft.Set(false)
					st.AlignRight.Set(false)
				}
			},
		},
		mygoui.ToggleButtonOptions{
			Label: "Right", Icon: lucide.AlignRight(), Selected: st.AlignRight,
			OnChange: func(on bool) {
				if on {
					st.AlignLeft.Set(false)
					st.AlignCenter.Set(false)
				}
			},
		},
	)
	ui.Dynamic(func() {
		alignment := "None"
		switch {
		case st.AlignLeft.Get():
			alignment = "Left"
		case st.AlignCenter.Get():
			alignment = "Center"
		case st.AlignRight.Get():
			alignment = "Right"
		}
		mygoui.Typography("Alignment: "+alignment, mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// toggleGroupVerticalBody renders a full-width vertical group.
func toggleGroupVerticalBody(st *buttonsState) {
	mygoui.ToggleButtonGroup(mygoui.ToggleButtonGroupOptions{
		Orientation: mygoui.Vertical, FullWidth: true,
	},
		mygoui.ToggleButtonOptions{
			Label: "Overflow", Icon: lucide.Layers(), Selected: st.OverflowOn,
			FullWidth: true,
			OnChange: func(on bool) {
				if on {
					st.FiltersOn.Set(false)
				}
			},
		},
		mygoui.ToggleButtonOptions{
			Label: "Filters", Icon: lucide.Filter(), Selected: st.FiltersOn,
			FullWidth: true,
			OnChange: func(on bool) {
				if on {
					st.OverflowOn.Set(false)
				}
			},
		},
	)
}

// toggleGroupDetachedBody renders separated toggles.
func toggleGroupDetachedBody(st *buttonsState) {
	mygoui.ToggleButtonGroup(mygoui.ToggleButtonGroupOptions{Detached: true},
		mygoui.ToggleButtonOptions{
			Label: "Grid", Icon: lucide.Layers(), Variant: mygoui.ToggleGhost,
			Selected: st.GridOn, OnChange: func(bool) {},
		},
		mygoui.ToggleButtonOptions{
			Label: "List", Icon: lucide.Filter(), Variant: mygoui.ToggleGhost,
			Selected: st.ListOn, OnChange: func(bool) {},
		},
	)
}

// pressableBody renders the pressable surface and its press count.
func pressableBody(st *buttonsState) {
	st.prepare()
	c := ui.Current()
	mygoui.PressableFeedback(mygoui.PressableFeedbackOptions{
		Label:   "Pressable card",
		OnClick: func() { st.Presses.Set(st.Presses.Peek() + 1) },
	}, func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space12), style.Padding(theme.Space12), style.MinWidth(theme.Scale(320))).Children(func() {
			ui.Icon(lucide.Sparkles()).Style(
				style.Width(theme.Scale(theme.IconLG)),
				style.Height(theme.Scale(theme.IconLG)),
				style.TextColor(func() style.Color { return theme.ColorsFor(c).MutedForeground }),
				style.NoShrink(true),
			).Label("Press feedback icon")
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
				mygoui.Typography("Press feedback", mygoui.TypographyOptions{Type: theme.TypeBodySM})
				mygoui.Typography("A 0.985 press scale and surface fade follow the pointer.",
					mygoui.TypographyOptions{Type: theme.TypeBodyXS, Muted: true})
			})
		})
	})
	ui.DynamicOn(st.Presses.Get, func(n int) {
		mygoui.Typography(fmt.Sprintf("Presses: %d", n), mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// pressableFullWidthBody renders the full-width feedback row.
func pressableFullWidthBody(st *buttonsState) {
	st.prepare()
	c := ui.Current()
	mygoui.PressableFeedback(mygoui.PressableFeedbackOptions{
		Label: "Pressable row", FullWidth: true,
		OnClick: func() { st.Presses.Set(st.Presses.Peek() + 1) },
	}, func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space12), style.Padding(theme.Space12)).Children(func() {
			ui.Icon(lucide.Mail()).Style(
				style.Width(theme.Scale(theme.IconMD)),
				style.Height(theme.Scale(theme.IconMD)),
				style.TextColor(func() style.Color { return theme.ColorsFor(c).Muted }),
				style.NoShrink(true),
			)
			mygoui.Typography("Open release notes", mygoui.TypographyOptions{
				Type: theme.TypeBodySM,
			})
			ui.Spacer()
			mygoui.Chip(mygoui.ChipOptions{
				Label: "Press", Color: mygoui.ColorAccent,
				Variant: mygoui.ChipSoft, Size: mygoui.ChipSmall,
			})
		})
	})
}

// pressableDisabledBody renders the feedback-free disabled surface.
func pressableDisabledBody() {
	c := ui.Current()
	mygoui.PressableFeedback(mygoui.PressableFeedbackOptions{
		Label: "Disabled pressable", Disabled: true, FullWidth: true,
	}, func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(theme.Space12), style.Padding(theme.Space12)).Children(func() {
			ui.Icon(lucide.Lock()).Style(
				style.Width(theme.Scale(theme.IconMD)),
				style.Height(theme.Scale(theme.IconMD)),
				style.TextColor(func() style.Color { return theme.ColorsFor(c).Muted }),
				style.NoShrink(true),
			)
			mygoui.Typography("Unavailable while publishing", mygoui.TypographyOptions{
				Type: theme.TypeBodySM, Muted: true,
			})
		})
	})
}
