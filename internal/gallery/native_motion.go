package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func panelPages() []*docPage {
	open := apiRow{"open", "*ui.Signal[bool]", "—", "Controls visibility, including external dismissal."}
	return []*docPage{
		headlessPage("BottomSheet", "Bottom Sheet", examples.BottomSheet,
			"Resize a scrollable queue between two heights without dragging its contents.",
			[]apiRow{open, {"options", "DrawerOptions", "40% and 80% in this example", "Supply ascending fractions of the space above the keyboard."}},
			"Use a labeled handle and a separate close action.", keyRow{"Up / Down", "Change the resting height."}, keyRow{"Home / End", "Choose the lowest or highest position."}),
		headlessPage("ActionSheet", "Action Sheet", examples.ActionSheet,
			"Choose a message action from a sheet that can refuse dismissal.",
			[]apiRow{open, {"label", "string", "—", "Names the available actions."}, {"options", "DrawerOptions", "—", "Controls dismissal and gestures."}, {"build", "func(ui.Element, ui.Element, func(string, func()) ui.Element)", "—", "Build each action using its label and callback."}},
			"Include a cancel action and a meaningful group name.", keyRow{"Up / Down", "Move between actions."}, keyRow{"Enter / Space", "Activate the focused action."}),
		headlessPage("FloatingPanel", "Floating Panel", examples.FloatingPanel,
			"Move and resize a tool panel while keeping the workspace interactive.",
			[]apiRow{open, {"bounds", "*ui.Signal[ui.Rect]", "—", "Stores the preferred window-relative rectangle."}, {"minimum", "ui.Size", "—", "Minimum size when space permits."}},
			"Label the panel and keep both handles reachable by Tab.", keyRow{"Arrow keys", "Move or resize by eight logical pixels."}, keyRow{"Escape", "Cancel a drag or close the panel."}),
		headlessPage("QuickPreview", "Quick Preview", examples.QuickPreview,
			"Browse a collection without losing your place.",
			[]apiRow{{"anchor", "ui.Element", "—", "Space opens the preview when the collection itself has focus."}, {"keys", "func() []K", "—", "Supplies keys in display order."}, {"selected", "*ui.Signal[K]", "—", "Shares selection with the collection."}, open, {"render", "func(ui.Element, K)", "—", "Build the preview for a key."}},
			"Provide an accessible title and a close button.", keyRow{"Space", "Toggle preview."}, keyRow{"Left / Right", "Browse adjacent items."}),
	}
}

func motionPages() []*docPage {
	return []*docPage{
		headlessPage("NewMotionGroup", "Motion Group", examples.NewMotionGroup,
			"Scrub, commit or cancel one transition shared by movement, rotation and opacity.",
			[]apiRow{{"active", "bool", "—", "Initial endpoint."}, {"animation", "ui.Animation", "—", "Controls settling after a gesture."}},
			"Keep the current state readable with reduced motion enabled."),
		headlessPage("TextMorph", "Text Morph", examples.TextMorph,
			"Keep adjacent controls clear of outgoing text as the caption changes.",
			[]apiRow{{"read", "func() string", "—", "Supplies the current caption."}, {"anim", "ui.Animation", "—", "Drives shared glyphs and width."}, {"configure", "func(ui.Element)", "nil", "Styles the retained text element."}},
			"Expose the current value once through native text."),
	}
}
