package gallery

// overlaysStateOf returns the shared overlay state. Every open flag stays in
// this state, so a component page opened directly starts closed.
func overlaysStateOf(s *State) *overlaysState {
	st := StateOf[overlaysState](s, "overlays")
	st.ensure()
	return st
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "alertdialog", Title: "AlertDialog", Group: "Overlays", Order: 20,
		Description: "An explicit confirmation that ignores backdrop presses and focuses Cancel first.",
		Examples: []ComponentExample{
			{Title: "Destructive confirm", Description: "The cancel action receives focus first; the action only runs when chosen.",
				Demo: func(s *State) { alertDestructiveExample(overlaysStateOf(s)) }},
			{Title: "Informational", Description: "A non-destructive confirmation with an explicit action.",
				Demo: func(s *State) { alertInfoExample(overlaysStateOf(s)) }},
		},
		Code: `open := ui.NewSignal(false)
overlay.AlertDialog(open, overlay.AlertDialogOptions{
    Title:       "Delete project?",
    Description: "This removes every deployment and cannot be undone.",
    CancelLabel: "Keep project",
    ActionLabel: "Delete permanently",
    Destructive: true,
    OnAction:    deleteProject,
})`,
		Params: []ComponentParam{
			{"Status", "mygoui.StatusColor", "ColorDefault", "Colors the status icon and selects its default glyph when shown."},
			{"ShowIcon", "bool", "false", "Shows the status icon unless HideIcon is set."},
			{"Icon", "*ui.SVG", "nil", "Custom icon; also shows it unless HideIcon is set."},
			{"HideIcon", "bool", "false", "Hides the icon, overriding ShowIcon and Icon."},
			{"Size", "overlay.ModalSize", "ModalMedium", "Desktop width; the zero value is 512 DIPs for AlertDialog."},
			{"Width", "float32", "0", "A positive value overrides Size on desktop; narrow alerts fill the viewport."},
			{"Title", "string", "required", "Question shown to the user."},
			{"CancelLabel", "string", "locale Close", "Label of the safe choice, which receives focus first."},
			{"ActionLabel", "string", "\"\"", "The confirm action appears when both its label and OnAction are set."},
			{"Destructive", "bool", "false", "Renders the confirm action as a danger button."},
			{"OnAction", "func()", "nil", "Runs when the confirm action is chosen."},
			{"ShowClose", "bool", "false", "Adds a top-right cancel control unless HideClose is set."},
			{"HideClose", "bool", "false", "Hides the top-right control, overriding ShowClose."},
		},
		Tokens: []string{"Overlay", "OverlayForeground", "Muted", "Danger", "Backdrop"},
	})

	RegisterComponent(ComponentPage{
		ID: "drawer", Title: "Drawer", Group: "Overlays", Order: 30,
		Description: "An edge-attached modal drawer with an optional inset and drag handle.",
		Examples: []ComponentExample{
			{Title: "Edge placement", Description: "Open the panel from the left, right, top or bottom edge.",
				Demo: func(s *State) { drawerEdgesExample(overlaysStateOf(s)) }},
			{Title: "Handle and footer", Description: "A bottom drawer with a drag handle and an action.",
				Demo: func(s *State) { drawerDetailExample(overlaysStateOf(s)) }},
			{Title: "Floating bottom panel", Description: "Native BottomSheet extension with a handle-only swipe.",
				Demo: func(s *State) { sheetFooterExample(overlaysStateOf(s)) }},
			{Title: "Fixed height", Demo: func(s *State) { sheetTallExample(overlaysStateOf(s)) }},
		},
		Code: `open := ui.NewSignal(false)
overlay.Drawer(open, overlay.DrawerOptions{
    Side:      overlay.DrawerRight,
    Title:     "Filters",
    Width:     theme.Scale(360),
    Handle:    true,
    ShowClose: true,
    OnDismiss: func() { note.Set("drawer dismissed") },
    Body: func() {
        mygoui.Paragraph("Drag the edge or use Close.", true)
    },
})`,
		Params: []ComponentParam{
			{"Side", "overlay.DrawerSide", "DrawerBottom", "Bottom, left, right or top edge of the window."},
			{"Width", "float32", "448", "Side drawer width, leaving at least 48 DIPs of the window visible."},
			{"Height", "float32", "content", "Top or bottom drawer extent, leaving at least 48 DIPs visible."},
			{"Inset", "bool", "false", "Floats the panel 16 DIPs from the edges on wider windows."},
			{"Handle", "bool", "false", "Shows the drag handle on any edge."},
			{"ShowClose", "bool", "false", "Shows an explicit close button."},
			{"PreventDismiss", "bool", "false", "Ignores backdrop presses and Escape while set."},
			{"OnDismiss", "func()", "nil", "Runs after the drawer is dismissed."},
		},
		Tokens: []string{"Overlay", "OverlayForeground", "Muted", "Separator", "Backdrop"},
	})

	RegisterComponent(ComponentPage{
		ID: "dialog", Title: "Dialog", Group: "Overlays", Order: 10,
		Description: "A focus-trapped dialog with responsive layout, sizes and footer actions.",
		Examples: []ComponentExample{
			{Title: "With footer", Description: "The centered panel with a heading, description and actions.",
				Demo: func(s *State) { dialogFooterExample(overlaysStateOf(s)) }},
			{Title: "Sizes", Description: "Native Modal sizes share the dialog chrome.",
				Demo: func(s *State) { modalSizesExample(overlaysStateOf(s)) }},
			{Title: "Prevent dismiss", Demo: func(s *State) { modalDismissExample(overlaysStateOf(s)) }},
			{Title: "Backdrop", Demo: func(s *State) { modalBackdropExample(overlaysStateOf(s)) }},
		},
		Code: `open := ui.NewSignal(false)
overlay.Dialog(open, overlay.DialogOptions{
    Width:       theme.Scale(420),
    Title:       "Rename workspace",
    Description: "The new name appears in navigation and invitations.",
    Body: func() {
        mygoui.Paragraph("Dialogs are the smaller centered surface.", true)
    },
    Footer: func() {
        mygoui.Button(mygoui.ButtonOptions{
            Label: "Rename", Variant: mygoui.ButtonPrimary,
            OnClick: func() { open.Set(false) },
        })
    },
})`,
		Params: []ComponentParam{
			{"Placement", "mygoui.Placement", "SideAuto", "SideAuto centers the panel; an edge side spans that edge like a sheet."},
			{"Backdrop", "overlay.ModalBackdrop", "ModalBackdropBlur", "Blurred dim, unblurred dim, or transparent backdrop."},
			{"Width", "float32", "content", "Fixed panel width for the centered form."},
			{"Title", "string", "required", "Heading of the dialog."},
			{"Body", "func()", "required", "Content between the header and the footer."},
			{"PreventDismiss", "bool", "false", "Ignores backdrop presses and Escape while set."},
			{"OnDismiss", "func()", "nil", "Runs after the dialog is dismissed."},
		},
		Tokens: []string{"Overlay", "OverlayForeground", "Backdrop"},
	})

	RegisterComponent(ComponentPage{
		ID: "popover", Title: "Popover", Group: "Overlays", Order: 60,
		Description: "A non-modal anchored panel with an optional arrow, closed by outside presses or Escape.",
		Examples: []ComponentExample{
			{Title: "With arrow", Description: "The panel is non-modal: a press that dismisses it still reaches the page.",
				Demo: func(s *State) { popoverArrowExample(overlaysStateOf(s)) }},
			{Title: "Edge placement", Description: "The panel prefers the right edge and aligns with its trigger's end.",
				Demo: func(s *State) { popoverEdgeExample(overlaysStateOf(s)) }},
			{Title: "Native flyout", Demo: nativeFlyoutExample},
		},
		Code: `open := ui.NewSignal(false)
anchor := mygoui.Button(mygoui.ButtonOptions{
    Label: "Show keyboard shortcuts", Icon: lucide.Info(),
    OnClick: func() { open.Set(!open.Peek()) },
})
overlay.Popover(anchor, open, overlay.PopoverOptions{
    Title:     "Keyboard shortcuts",
    Arrow:     true,
    Width:     theme.Scale(320),
    Placement: mygoui.Placement{Side: mygoui.SideBottom, Align: mygoui.AlignStart},
    Body: func() {
        shortcutRow("Open command menu", "⌘K")
    },
})`,
		Params: []ComponentParam{
			{"Placement", "mygoui.Placement", "SideBottom", "Preferred side and alignment; SideAuto falls back to below the anchor."},
			{"Arrow", "bool", "false", "Draws a native 12×6 DIP arrow on the anchor-facing edge, following the panel when it flips."},
			{"Width", "float32", "content", "Fixed panel width; zero sizes it to its content."},
			{"WidthFunc", "func() float32", "nil", "Reactive panel width override; zero falls back to content sizing."},
			{"MinWidth", "float32", "180", "Keeps small popovers usable."},
			{"Title", "string", "\"\"", "Heading and fallback accessible name of the popup."},
			{"Body", "func()", "required", "Content of the anchored panel."},
			{"Flyout", "*mygoui.FlyoutHost", "nil", "Opens the panel as a native flyout of the host's window."},
		},
		Tokens: []string{"Overlay", "OverlayForeground", "Muted"},
	})

	RegisterComponent(ComponentPage{
		ID: "tooltip", Title: "Tooltip", Group: "Overlays", Order: 70,
		Description: "A short label shown on pointer rest or keyboard focus of a real control.",
		Examples: []ComponentExample{
			{Title: "Placement", Description: "Tab to the button to show the tip; Escape dismisses it.",
				Demo: func(s *State) { tooltipPlacementExample(overlaysStateOf(s)) }},
			{Title: "Arrow and rich content", Description: "An arrowed tip builds a small content block instead of plain text.",
				Demo: func(s *State) { tooltipRichExample(overlaysStateOf(s)) }},
		},
		Code: `anchor := mygoui.Button(mygoui.ButtonOptions{
    Label: "Copy share link", Icon: lucide.Copy(),
    Variant: mygoui.ButtonSecondary,
})
overlay.Tooltip(anchor, overlay.TooltipOptions{
    Text:      "Copies a link that expires in 7 days",
    Arrow:     true,
    Placement: mygoui.Placement{Side: mygoui.SideTop, Align: mygoui.AlignCenter},
})`,
		Params: []ComponentParam{
			{"Text", "string", "required", "Plain label of the tip."},
			{"Content", "func()", "nil", "Rich content replacing the plain text."},
			{"Placement", "mygoui.Placement", "SideTop", "Preferred side; SideAuto falls back above the anchor."},
			{"Arrow", "bool", "false", "Draws a native overlay arrow."},
		},
		Tokens: []string{"Overlay", "OverlayForeground"},
	})

	RegisterComponent(ComponentPage{
		ID: "toast", Title: "Toast", Group: "Overlays", Order: 80,
		Description: "A caller-owned toast deck with spring motion, actions, in-place updates and dismissal.",
		Examples: []ComponentExample{
			{Title: "Variants", Description: "Default, accent, success, warning and danger surfaces.",
				Demo: func(s *State) { toastVariantsExample(overlaysStateOf(s)) }},
			{Title: "Actions and updates", Description: "An inline action, an in-place update and explicit dismissal.",
				Demo: func(s *State) { toastActionsExample(overlaysStateOf(s)) }},
			{Title: "Placement", Description: "Move the whole toast region between the top and bottom edges.",
				Demo: func(s *State) { toastPlacementExample(overlaysStateOf(s)) }},
		},
		Code: `var toasts overlay.ToastState
toasts.View() // install the region once per page

overlay.Toast(&toasts, overlay.ToastOptions{
    ID:          "invite-sent",
    Title:       "Invite sent",
    Description: "Ada will receive an email shortly.",
    Variant:     overlay.ToastSuccess,
    Placement:   overlay.ToastBottom,
    Timeout:     -1,
    Action:      "Undo",
    OnAction:    revokeInvite,
})`,
		Params: []ComponentParam{
			{"ID", "string", "generated", "Reusing a visible ID updates that toast in place and restarts its lifetime."},
			{"Variant", "overlay.ToastVariant", "ToastDefault", "Default, accent, success, warning or danger surface."},
			{"Placement", "overlay.ToastPlacement", "ToastBottom", "Moves the whole region to the top or bottom edge."},
			{"Timeout", "time.Duration", "4s", "Lifetime of the toast; -1 keeps it until dismissed."},
			{"Action", "string", "\"\"", "Label of an inline action button."},
			{"OnAction", "func()", "nil", "Runs when the inline action is pressed."},
			{"OnClose", "func()", "nil", "Runs when the toast is dismissed or expires."},
		},
		Tokens: []string{"Overlay", "OverlayForeground", "Surface", "Accent", "Success", "Danger"},
	})
}
