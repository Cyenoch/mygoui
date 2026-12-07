package gallery

// buttonsStateOf keeps the shared specimen state for the action demos.
func buttonsStateOf(s *State) *buttonsState {
	st := StateOf[buttonsState](s, "buttons")
	st.prepare()
	return st
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "button", Title: "Button", Group: "Actions", Order: 10,
		Description: "Native actions with variants, sizes and states.",
		Examples: []ComponentExample{
			{
				Title:       "Variants",
				Description: "Default, secondary, outline, ghost, link and destructive treatments.",
				Demo: func(s *State) {
					buttonVariantsBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Sizes",
				Description: "Small, medium and large heights with matching padding.",
				Demo: func(s *State) {
					buttonSizesBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "With icons",
				Description: "Leading and trailing icons plus icon-only layouts.",
				Demo: func(s *State) {
					buttonIconsBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Loading",
				Description: "The label crossfades to a spinner; the size holds and activation is blocked.",
				Demo: func(s *State) {
					buttonLoadingBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Disabled",
				Description: "Dimmed surfaces that no longer accept activation.",
				Demo: func(s *State) {
					buttonDisabledBody()
				},
			},
		},
		Code: `package main

import "github.com/Cyenoch/mygoui"

func save() {
    mygoui.Button(mygoui.ButtonOptions{
        Label: "Save", Variant: mygoui.ButtonPrimary,
        OnClick: func() {},
    })
}`,
		Params: []ComponentParam{
			{"Label", "string", "required", "Visible and accessible text."},
			{"Variant", "mygoui.ButtonVariant", "ButtonPrimary", "Color and surface treatment."},
			{"Size", "theme.ButtonSize", "theme.ButtonMedium", "Small, medium or large height and padding."},
			{"Icon", "*ui.SVG", "nil", "Leading icon."},
			{"EndIcon", "*ui.SVG", "nil", "Trailing icon."},
			{"IconOnly", "bool", "false", "A square control named by Label."},
			{"FullWidth", "bool", "false", "Stretches the button across its row."},
			{"Loading", "bool", "false", "Crossfades the content to a spinner, keeps the size and blocks activation."},
			{"Disabled", "bool", "false", "Paints at 50% opacity and removes activation."},
			{"Align", "mygoui.ButtonAlign", "ButtonAlignCenter", "Centers the label or starts it for nav rows."},
			{"Tooltip", "string", "", "Native hover description; empty uses Label when icon-only."},
		},
		Tokens: []string{"Primary", "PrimaryForeground", "Secondary", "Accent", "Destructive"},
	})

	RegisterComponent(ComponentPage{
		ID: "buttongroup", Title: "ButtonGroup", Group: "Actions", Order: 20,
		Description: "Joined buttons that round only their outer corners.",
		Examples: []ComponentExample{
			{
				Title:       "Horizontal",
				Description: "A joined row with the native library's half-height shared-edge separators.",
				Demo: func(s *State) {
					buttonGroupBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Vertical",
				Description: "A content-width vertical stack that rounds only its ends.",
				Demo: func(s *State) {
					buttonGroupVerticalBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Outline",
				Description: "Outline segments collapse their shared borders to one hairline.",
				Demo: func(s *State) {
					buttonGroupOutlineBody(buttonsStateOf(s))
				},
			},
		},
		Code: `mygoui.ButtonGroup(mygoui.ButtonGroupOptions{Separators: true},
    mygoui.ButtonOptions{Label: "Day", Variant: mygoui.ButtonSecondary},
    mygoui.ButtonOptions{Label: "Week", Variant: mygoui.ButtonSecondary},
)`,
		Params: []ComponentParam{
			{"Orientation", "mygoui.ButtonGroupOrientation", "GroupHorizontal", "Horizontal or vertical stack."},
			{"FullWidth", "bool", "false", "Stretches the group across its row."},
			{"Separators", "bool", "false", "Paints a half-height divider at each shared edge."},
		},
		Tokens: []string{"Default", "Border", "Focus"},
	})

	RegisterComponent(ComponentPage{
		ID: "closebutton", Title: "CloseButton", Group: "Actions", Order: 30,
		Description: "A compact dismiss action for dialogs, chips and panels.",
		Examples: []ComponentExample{
			{
				Title:       "In context",
				Description: "A dismiss action beside the notice it closes, reporting each press.",
				Demo: func(s *State) {
					closeButtonBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Disabled",
				Description: "The control dims and stops accepting activation.",
				Demo: func(s *State) {
					closeButtonDisabledBody()
				},
			},
		},
		Code: `mygoui.CloseButton(mygoui.CloseButtonOptions{
    Label: "Dismiss", OnClick: dismiss,
})`,
		Params: []ComponentParam{
			{"Label", "string", "Close", "Accessible name announced by assistive technology."},
			{"Disabled", "bool", "false", "Dims the button and removes activation."},
			{"OnClick", "func()", "nil", "Runs on click, Space or Return."},
		},
		Tokens: []string{"Default", "DefaultHover", "Focus"},
	})

	RegisterComponent(ComponentPage{
		ID: "togglebutton", Title: "ToggleButton", Group: "Actions", Order: 40,
		Description: "A button that stays pressed until its caller-owned state flips.",
		Examples: []ComponentExample{
			{
				Title:       "Default",
				Description: "The default surface in its unselected and selected states.",
				Demo: func(s *State) {
					toggleDefaultBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Ghost",
				Description: "A transparent surface that gains the soft accent when pressed.",
				Demo: func(s *State) {
					toggleGhostBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "With icons",
				Description: "Icon and icon-only toggles keep the same pressed paint.",
				Demo: func(s *State) {
					toggleIconsBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Loading",
				Description: "A pending toggle keeps its state and takes no press.",
				Demo: func(s *State) {
					toggleLoadingBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Disabled",
				Description: "Disabled toggles keep their caller state but cannot flip it.",
				Demo: func(s *State) {
					toggleDisabledBody()
				},
			},
		},
		Code: `selected := ui.NewSignal(true)
mygoui.ToggleButton(mygoui.ToggleButtonOptions{
    Label: "Bold", Variant: mygoui.ToggleGhost, Selected: selected,
    OnChange: func(on bool) { bold.Set(on) },
})`,
		Params: []ComponentParam{
			{"Label", "string", "required", "Visible and accessible text."},
			{"Variant", "mygoui.ToggleButtonVariant", "ToggleDefault", "Default surface or ghost until selected."},
			{"Selected", "*bool", "nil", "Caller-owned pressed state."},
			{"Size", "theme.ButtonSize", "theme.ButtonMedium", "Small, medium or large."},
			{"Icon", "*ui.SVG", "nil", "Leading icon."},
			{"IconOnly", "bool", "false", "A square control named by Label."},
			{"FullWidth", "bool", "false", "Stretches the toggle across its row."},
			{"Loading", "bool", "false", "Shows a spinner, keeps the state and blocks the press."},
			{"Disabled", "bool", "false", "Paints at 50% opacity and keeps the caller state."},
			{"OnChange", "func(bool)", "nil", "Reports the new pressed state."},
		},
		Tokens: []string{"AccentSoft", "AccentSoftForeground", "Default", "DefaultHover"},
	})

	RegisterComponent(ComponentPage{
		ID: "togglebuttongroup", Title: "ToggleButtonGroup", Group: "Actions", Order: 50,
		Description: "Joined toggles for segmented choices, each with its own state.",
		Examples: []ComponentExample{
			{
				Title:       "Horizontal",
				Description: "One joined control with single-selection behavior driven by caller state.",
				Demo: func(s *State) {
					toggleGroupBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Vertical",
				Description: "A full-width vertical group for narrow rails.",
				Demo: func(s *State) {
					toggleGroupVerticalBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Detached",
				Description: "Separated toggles that keep their own corners.",
				Demo: func(s *State) {
					toggleGroupDetachedBody(buttonsStateOf(s))
				},
			},
		},
		Code: `mygoui.ToggleButtonGroup(mygoui.ToggleButtonGroupOptions{Separators: true},
    mygoui.ToggleButtonOptions{Label: "Day", Selected: day},
    mygoui.ToggleButtonOptions{Label: "Week", Selected: week},
)`,
		Params: []ComponentParam{
			{"Orientation", "mygoui.Orientation", "Horizontal", "Horizontal or vertical group."},
			{"FullWidth", "bool", "false", "Stretches the group across its row."},
			{"Detached", "bool", "false", "Separates the toggles instead of joining them."},
			{"Separators", "bool", "false", "Paints a half-height divider at each shared edge."},
		},
		Tokens: []string{"AccentSoft", "AccentSoftForeground", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "pressablefeedback", Title: "PressableFeedback", Group: "Actions", Order: 60,
		Description: "A native press highlight for content that is not a button.",
		Examples: []ComponentExample{
			{
				Title:       "Press feedback",
				Description: "A pressable surface with the native control's 0.985 press scale.",
				Demo: func(s *State) {
					pressableBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Full width",
				Description: "The highlight stretches across its row while the content stays inline.",
				Demo: func(s *State) {
					pressableFullWidthBody(buttonsStateOf(s))
				},
			},
			{
				Title:       "Disabled",
				Description: "Disabled content keeps its layout and drops the feedback.",
				Demo: func(s *State) {
					pressableDisabledBody()
				},
			},
		},
		Code: `mygoui.PressableFeedback(mygoui.PressableFeedbackOptions{
    Label: "Copy link", OnClick: copyLink, FullWidth: true,
}, func() {
    mygoui.Typography("Copy link", mygoui.TypographyOptions{
        Type: theme.TypeBodySM,
    })
})`,
		Params: []ComponentParam{
			{"Label", "string", "required", "Accessible name for the pressable area."},
			{"FullWidth", "bool", "false", "Stretches the highlight across its row."},
			{"Disabled", "bool", "false", "Removes hover and press feedback."},
			{"OnClick", "func()", "nil", "Runs when the content is pressed."},
		},
		Tokens: []string{"Default", "DefaultHover"},
	})
}
