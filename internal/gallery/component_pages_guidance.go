package gallery

import (
	"strconv"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// guidanceState is the caller-owned state behind the confirmation, coach
// mark, shortcut sheet, action bar and about dialog demos.
type guidanceState struct {
	ready bool

	deleteOpen, publishOpen *ui.Signal[bool]
	deleted, published      *ui.Signal[int]

	saveOpen    *ui.Signal[bool]
	saveLoading *ui.Signal[bool]
	saveCancel  func()
	saved       *ui.Signal[int]

	tipOpen   *ui.Signal[bool]
	tour      overlay.TourState
	anchors   [4]ui.Element
	tourQuery *ui.Signal[string]

	shortcuts overlay.ShortcutsDialogState

	picked  [4]*ui.Signal[bool]
	message ui.Element

	aboutOpen *ui.Signal[bool]
}

func guidanceStateOf(s *State) *guidanceState {
	st := StateOf[guidanceState](s, "guidance")
	if !st.ready {
		st.ready = true
		st.deleteOpen = ui.NewSignal(false)
		st.publishOpen = ui.NewSignal(false)
		st.deleted = ui.NewSignal(0)
		st.published = ui.NewSignal(0)
		st.saveOpen = ui.NewSignal(false)
		st.saveLoading = ui.NewSignal(false)
		st.saved = ui.NewSignal(0)
		st.tipOpen = ui.NewSignal(false)
		st.tour = overlay.TourState{
			Open: ui.NewSignal(false),
			Step: ui.NewSignal(0),
		}
		st.tourQuery = ui.NewSignal("")
		st.shortcuts = overlay.ShortcutsDialogState{
			Open:  ui.NewSignal(false),
			Query: ui.NewSignal(""),
		}
		for i := range st.picked {
			st.picked[i] = ui.NewSignal(false)
		}
		st.aboutOpen = ui.NewSignal(false)
	}
	return st
}

func guidanceDemo(body func(st *guidanceState)) func(*State) {
	return func(s *State) { body(guidanceStateOf(s)) }
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "popconfirm", Title: "Popconfirm", Group: "Overlays", Order: 120,
		Description: "A confirmation bubble anchored to the action it guards.",
		Examples: []ComponentExample{
			{Title: "Destructive", Description: "Cancel takes the focus; Escape or an outside press cancels.",
				Demo: guidanceDemo(popconfirmDestructiveBody)},
			{Title: "Placement", Demo: guidanceDemo(popconfirmPlacementBody)},
			{Title: "Pending", Description: "Loading holds the bubble open while the work runs.",
				Demo: guidanceDemo(popconfirmLoadingBody)},
		},
		Code: `open := ui.NewSignal(false)
var deleting bool
anchor := mygoui.Button(mygoui.ButtonOptions{
    Label: "Delete", Variant: mygoui.ButtonDestructiveOutline,
    OnClick: func() { open.Set(true) },
})
overlay.Popconfirm(anchor, open, overlay.PopconfirmOptions{
    Title:        "Delete this project?",
    Description:  "This cannot be undone.",
    ConfirmLabel: "Delete",
    Destructive:  true,
    Loading:      deleting,
    // Start the work and keep the bubble open until it ends.
    OnConfirm: func() { deleting = true; open.Set(true); deleteProject() },
})`,
		Params: []ComponentParam{
			{"Title", "string", "\"\"", "The question, and the bubble's accessible name."},
			{"Description", "string", "\"\"", "Consequence of confirming."},
			{"ConfirmLabel", "string", "\"Confirm\"", "Confirm button text."},
			{"CancelLabel", "string", "\"Cancel\"", "Cancel button text."},
			{"Destructive", "bool", "false", "Warning glyph and danger confirm button; Cancel takes the initial focus, otherwise Confirm does."},
			{"Loading", "bool", "false", "Confirm shows pending, Cancel is off, and Escape and an outside press do not close the bubble."},
			{"OnConfirm", "func()", "nil", "Runs after the confirm button closed the bubble; set *open back to true to keep it open while Loading."},
			{"OnCancel", "func()", "nil", "Runs after Cancel, Escape or an outside press closed it."},
			{"Placement", "mygoui.Placement", "below", "Side, alignment and gap from the anchor."},
			{"Width", "float32", "280", "Bubble width in DIPs."},
		},
		Tokens: []string{"Popover", "PopoverForeground", "Border", "MutedForeground", "Destructive"},
	})

	RegisterComponent(ComponentPage{
		ID: "teachingtip", Title: "TeachingTip", Group: "Overlays", Order: 130,
		Description: "A non-modal coach mark pointing at the control it explains.",
		Examples: []ComponentExample{
			{Title: "Coach mark", Description: "The page stays usable until the tip is closed.",
				Demo: guidanceDemo(teachingTipBody)},
		},
		Code: `open := ui.NewSignal(false)
anchor := mygoui.Button(mygoui.ButtonOptions{Label: "Filters"})
overlay.TeachingTip(anchor, open, overlay.TeachingTipOptions{
    Title: "Saved filters",
    Body:  "Reuse a filter you applied before.",
    Footer: func() {
        mygoui.Button(mygoui.ButtonOptions{
            Label: "Got it", Size: theme.ButtonSmall,
            OnClick: func() { open.Set(false) },
        })
    },
})`,
		Params: []ComponentParam{
			{"Title", "string", "\"\"", "Heading and accessible name."},
			{"Body", "string", "\"\"", "Explanation under the title."},
			{"Footer", "func()", "nil", "Action row under the body."},
			{"Placement", "mygoui.Placement", "below", "Side, alignment and gap from the anchor."},
			{"Width", "float32", "320", "Tip width in DIPs."},
			{"HideClose", "bool", "false", "Leaves out the close button."},
			{"OnDismiss", "func()", "nil", "Runs after the close button, or Escape inside the tip, closed it."},
		},
		Tokens: []string{"Popover", "PopoverForeground", "Border", "MutedForeground"},
	})

	RegisterComponent(ComponentPage{
		ID: "tour", Title: "Tour", Group: "Patterns", Order: 140,
		Description: "A guided walk through marked controls, one spotlight at a time.",
		Examples: []ComponentExample{
			{Title: "Mail app", Demo: guidanceDemo(tourBody)},
		},
		Code: `tour := overlay.TourState{Open: ui.NewSignal(false), Step: ui.NewSignal(0)}
var inbox, search ui.Element
mygoui.Button(mygoui.ButtonOptions{Label: "Inbox", Ref: &inbox})
form.SearchField(query, form.SearchFieldOptions{}).Ref(&search)
mygoui.Button(mygoui.ButtonOptions{
    Label:   "Take the tour",
    OnClick: func() { tour.Step.Set(0); tour.Open.Set(true) },
})
// Build the tour after its targets.
overlay.Tour(&tour, []overlay.TourStep{
    {Anchor: &inbox, Title: "Inbox", Body: "Everything new lands here.",
        Placement: mygoui.Placement{Side: mygoui.SideRight}},
    {Anchor: &search, Title: "Search", Body: "Find any message by sender or subject."},
}, overlay.TourOptions{OnFinish: save})`,
		Params: []ComponentParam{
			{"TourState.Open", "bool", "false", "Caller-owned: whether the tour shows."},
			{"TourState.Step", "int", "0", "Caller-owned index of the current step."},
			{"TourStep.Anchor", "*ui.Element", "nil", "The step's target, captured with .Ref; without a built target the panel is centred and nothing is spotlit."},
			{"TourStep.Title", "string", "\"\"", "Heading and the panel's accessible name."},
			{"TourStep.Body", "string", "\"\"", "Explanation under the title."},
			{"TourStep.Placement", "mygoui.Placement", "below", "Preferred side, alignment and gap; the panel takes another side where it does not fit."},
			{"Width", "float32", "320", "Panel width in DIPs, the same for every step."},
			{"OnFinish", "func()", "nil", "Runs after Done on the last step."},
			{"OnDismiss", "func()", "nil", "Runs after the close button or Escape."},
		},
		Tokens: []string{"Backdrop", "Popover", "PopoverForeground", "Border", "MutedForeground", "Primary"},
	})

	RegisterComponent(ComponentPage{
		ID: "shortcutsdialog", Title: "ShortcutsDialog", Group: "Patterns", Order: 150,
		Description: "A searchable sheet of keyboard shortcuts by group.",
		Examples: []ComponentExample{
			{Title: "Cheat sheet", Demo: guidanceDemo(shortcutsDialogBody)},
		},
		Code: `var shortcuts overlay.ShortcutsDialogState
overlay.ShortcutsDialog(&shortcuts, overlay.ShortcutsDialogOptions{
    Title: "Keyboard shortcuts",
    Groups: []overlay.ShortcutGroup{
        {Title: "General", Items: []overlay.Shortcut{
            {Label: "Open command menu", Hotkey: form.Hotkey{Mods: ui.Ctrl, Key: ui.KeyK}},
            {Label: "Go to inbox", Keys: []string{"G", "I"}},
        }},
    },
})`,
		Params: []ComponentParam{
			{"ShortcutsDialogState.Open", "bool", "false", "Caller-owned: whether the sheet shows."},
			{"ShortcutsDialogState.Query", "string", "\"\"", "Caller-owned search text; each opening clears it. Every word must be in a row's label or keys: \"ctrl k\", \"cmd\"."},
			{"Title", "string", "\"\"", "Heading and accessible name."},
			{"Groups", "[]overlay.ShortcutGroup", "nil", "Titled sections of rows, in two columns on windows 800 DIPs or wider."},
			{"Shortcut.Label", "string", "\"\"", "What the shortcut does; matches of the search are marked."},
			{"Shortcut.Hotkey", "form.Hotkey", "zero", "The chord, shown as the platform names its keys, so the sheet follows the application's bindings."},
			{"Shortcut.Keys", "[]string", "nil", "Explicit key caps in order; replaces Hotkey, for a sequence such as G then I."},
			{"OnDismiss", "func()", "nil", "Runs after Escape, the backdrop or the close button."},
		},
		Tokens: []string{"Popover", "PopoverForeground", "Border", "MutedBackground", "MutedForeground", "Input", "Ring"},
	})

	RegisterComponent(ComponentPage{
		ID: "actionbar", Title: "ActionBar", Group: "Patterns", Order: 160,
		Description: "A toolbar floating at the bottom of its container while a selection lasts.",
		Examples: []ComponentExample{
			{Title: "Selection", Demo: guidanceDemo(actionBarBody)},
		},
		Code: `var selected []string
ui.Column().Style(style.Width(style.Fill), style.Height(320)).Children(func() {
    // Built last, the bar floats over what the container holds.
    overlay.ActionBar(func() bool { return len(selected) > 0 }, overlay.ActionBarOptions{
        Count: len(selected), Label: "selected",
        Actions: []navigation.OverflowItem{
            {Label: "Archive", Icon: lucide.Archive(), OnSelect: save},
            {Label: "Delete", Icon: lucide.Trash2(), OnSelect: deleteProject},
        },
        OnClose: func() { selected = nil },
    })
})`,
		Params: []ComponentParam{
			{"open", "bool", "", "Second argument: shows the bar while true."},
			{"Label", "string", "\"\"", "Bar text after the Count, and with it the accessible name."},
			{"Count", "int", "0", "Rolls in front of Label when positive; a change is announced."},
			{"Actions", "[]navigation.OverflowItem", "nil", "The bar's controls; those that do not fit fold from the end into a menu."},
			{"OnClose", "func()", "nil", "Adds a close button that calls it; Escape in the bar does too."},
			{"ReturnFocus", "*ui.Element", "nil", "Takes the focus when the bar closes while holding it."},
		},
		Tokens: []string{"Popover", "PopoverForeground", "Border", "Separator"},
	})

	RegisterComponent(ComponentPage{
		ID: "aboutdialog", Title: "AboutDialog", Group: "Patterns", Order: 170,
		Description: "An application's identity, links, credits and licence in a dialog.",
		Examples: []ComponentExample{
			{Title: "Application", Demo: guidanceDemo(aboutDialogBody)},
		},
		Code: `open := ui.NewSignal(false)
overlay.AboutDialog(open, overlay.AboutDialogOptions{
    Icon:        func() { ui.Icon(lucide.NotebookPen()).Style(style.Width(48), style.Height(48)) },
    Name:        "Notes",
    Version:     "Version 2.4.1",
    CopyInfo:    "Notes 2.4.1 (318)\nmacOS 15.2",
    Description: "Plain text, everywhere.",
    Links:       []overlay.AboutLink{{Label: "Website", OnClick: openDocs}},
    Sections: []overlay.AboutSection{
        {Title: "Credits", Body: "Ada Lovelace\nGrace Hopper"},
        {Title: "Licence", Body: "Permission is hereby granted…", Collapsible: true},
    },
})`,
		Params: []ComponentParam{
			{"Icon", "func()", "nil", "Builds the icon or image above the name."},
			{"Name", "string", "\"\"", "Application name and the dialog's accessible name."},
			{"Version", "string", "\"\"", "Version line under the name."},
			{"CopyInfo", "string", "\"\"", "Text of the copy button beside the version, such as version, build and platform; no button without it."},
			{"Description", "string", "\"\"", "One or two sentences about the application."},
			{"Links", "[]overlay.AboutLink", "nil", "Label and OnClick of each link; opening a URL is the caller's work."},
			{"Sections", "[]overlay.AboutSection", "nil", "Titled text blocks such as credits or a licence."},
			{"AboutSection.Collapsible", "bool", "false", "Shows the title as a closed disclosure over a scrolling monospace body."},
			{"OnDismiss", "func()", "nil", "Runs after Escape, the backdrop or the close button."},
		},
		Tokens: []string{"Popover", "PopoverForeground", "Border", "MutedForeground", "Link"},
	})
}

func popconfirmDestructiveBody(st *guidanceState) {
	ui.Row().Style(style.Gap(theme.Space16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		anchor := mygoui.Button(mygoui.ButtonOptions{
			Label: "Delete report", Icon: lucide.Trash2(), Variant: mygoui.ButtonDestructiveOutline,
			OnClick: func() { st.deleteOpen.Update(func(v bool) bool { return !v }) },
		})
		overlay.Popconfirm(anchor, st.deleteOpen, overlay.PopconfirmOptions{
			Title:        "Delete this report?",
			Description:  "Shared links to it stop working.",
			ConfirmLabel: "Delete",
			Destructive:  true,
			OnConfirm:    func() { st.deleted.Update(func(n int) int { return n + 1 }) },
		})
		ui.DynamicOn(st.deleted.Get, func(n int) {
			formsMutedText("Deleted " + strconv.Itoa(n) + " times")
		})
	})
}

func popconfirmPlacementBody(st *guidanceState) {
	ui.Row().Style(style.Gap(theme.Space16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		ui.DynamicOn(st.published.Get, func(n int) {
			formsMutedText("Published " + strconv.Itoa(n) + " times")
		})
		anchor := mygoui.Button(mygoui.ButtonOptions{
			Label: "Publish", Variant: mygoui.ButtonOutline,
			OnClick: func() { st.publishOpen.Update(func(v bool) bool { return !v }) },
		})
		overlay.Popconfirm(anchor, st.publishOpen, overlay.PopconfirmOptions{
			Title:        "Publish to everyone?",
			ConfirmLabel: "Publish",
			Placement:    mygoui.Placement{Side: mygoui.SideRight},
			OnConfirm:    func() { st.published.Update(func(n int) int { return n + 1 }) },
		})
	})
}

func popconfirmLoadingBody(st *guidanceState) {
	c := ui.Current()
	ui.OnCleanup(func() {
		if st.saveCancel != nil {
			st.saveCancel()
			st.saveCancel = nil
		}
	})
	ui.Row().Style(style.Gap(theme.Space16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		anchor := mygoui.Button(mygoui.ButtonOptions{
			Label: "Sync now", Icon: lucide.RefreshCw(), Variant: mygoui.ButtonOutline,
			OnClick: func() { st.saveOpen.Update(func(v bool) bool { return !v }) },
		})
		overlay.Popconfirm(anchor, st.saveOpen, overlay.PopconfirmOptions{
			Title:        "Replace the remote copy?",
			ConfirmLabel: "Sync",
			LoadingFunc:  st.saveLoading.Get,
			OnConfirm: func() {
				if st.saveCancel != nil {
					st.saveCancel()
				}
				st.saveOpen.Set(true)
				st.saveLoading.Set(true)
				st.saveCancel = c.After(2*time.Second, func() {
					st.saveCancel = nil
					st.saveLoading.Set(false)
					st.saveOpen.Set(false)
					st.saved.Update(func(n int) int { return n + 1 })
				})
			},
		})
		ui.DynamicOn(st.saved.Get, func(n int) {
			formsMutedText("Synced " + strconv.Itoa(n) + " times")
		})
	})
}

func teachingTipBody(st *guidanceState) {
	ui.Row().Style(style.Gap(theme.Space12), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		anchor := mygoui.Button(mygoui.ButtonOptions{
			Label: "Filters", Icon: lucide.ListFilter(), Variant: mygoui.ButtonOutline,
		})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Show tip", Variant: mygoui.ButtonGhost, DisabledFunc: st.tipOpen.Get,
			OnClick: func() { st.tipOpen.Set(true) },
		})
		overlay.TeachingTip(anchor, st.tipOpen, overlay.TeachingTipOptions{
			Title: "Saved filters",
			Body:  "Reuse a filter you applied before instead of building it again.",
			Footer: func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Got it", Size: theme.ButtonSmall,
					OnClick: func() { st.tipOpen.Set(false) },
				})
			},
		})
	})
}

func tourBody(st *guidanceState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.Space16), style.Align(style.Center)).Children(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Take the tour", Icon: lucide.Compass(), Variant: mygoui.ButtonOutline,
			OnClick: func() {
				st.tour.Step.Set(0)
				st.tour.Open.Set(true)
			},
		})
		c := ui.Current()
		ui.Row().Style(
			style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(560)), style.Height(theme.Scale(260)),
			style.Overflow(style.Clip),
			style.Radius(func() float32 { return theme.RadiusScale().LG }),
			style.BorderWidth(theme.Hairline),
			style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
			style.Background(func() style.Color { return theme.ColorsFor(c).Background }),
		).Label("Mail").Children(func() {
			ui.Column().Style(
				style.Width(theme.Scale(148)), style.NoShrink(true), style.Padding(theme.Space8), style.Gap(theme.Space2),
				style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
				style.BorderWidth(0, theme.Hairline, 0, 0),
			).Children(func() {
				for i, item := range [...]struct {
					label string
					icon  *ui.SVG
				}{{"Inbox", lucide.Inbox()}, {"Drafts", lucide.File()}, {"Archive", lucide.Archive()}} {
					o := mygoui.ButtonOptions{
						Label: item.label, Icon: item.icon, Variant: mygoui.ButtonGhost,
						Align: mygoui.ButtonAlignStart, FullWidth: true,
					}
					if i == 0 {
						o.Ref = &st.anchors[0]
					}
					mygoui.Button(o).Key(i)
				}
			})
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
				ui.Row().Style(
					style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.Space8), style.Gap(theme.Space8), style.Align(style.Center),
					style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
					style.BorderWidth(0, 0, theme.Hairline, 0),
				).Children(func() {
					form.SearchField(st.tourQuery, form.SearchFieldOptions{AriaLabel: "Search mail", Placeholder: "Search", FullWidth: true}).
						Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Ref(&st.anchors[1])
					mygoui.Button(mygoui.ButtonOptions{
						Label: "New message", Icon: lucide.SquarePen(), IconOnly: true,
						Variant: mygoui.ButtonGhost, Tooltip: "New message", Ref: &st.anchors[2],
					})
				})
				ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.Padding(theme.Space12), style.Gap(theme.Space8)).Children(func() {
					for _, subject := range [...]string{"Quarterly report", "Design review", "Release notes"} {
						formsMutedText(subject)
					}
				})
				ui.Row().Style(style.Width(style.Fill), style.Padding(theme.Space8), style.Justify(style.End)).Children(func() {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Synced", Icon: lucide.CloudCheck(), Variant: mygoui.ButtonGhost,
						Size: theme.ButtonSmall, Ref: &st.anchors[3],
					})
				})
			})
		})
	})
	overlay.Tour(&st.tour, []overlay.TourStep{
		{Anchor: &st.anchors[0], Title: "Inbox", Body: "Everything new lands here.",
			Placement: mygoui.Placement{Side: mygoui.SideRight}},
		{Anchor: &st.anchors[1], Title: "Search", Body: "Find any message by sender or subject."},
		{Anchor: &st.anchors[2], Title: "New message", Body: "Start a draft from anywhere.",
			Placement: mygoui.Placement{Align: mygoui.AlignEnd}},
		{Anchor: &st.anchors[3], Title: "Sync", Body: "Shows when your mail is up to date.",
			Placement: mygoui.Placement{Side: mygoui.SideTop, Align: mygoui.AlignEnd}},
	}, overlay.TourOptions{})
}

func shortcutsDialogBody(st *guidanceState) {
	mygoui.Button(mygoui.ButtonOptions{
		Label: "Keyboard shortcuts", Icon: lucide.Keyboard(), Variant: mygoui.ButtonOutline,
		OnClick: func() { st.shortcuts.Open.Set(true) },
	}).Style(style.AlignSelf(style.Center))
	chord := func(mods ui.Modifiers, key ui.Key) form.Hotkey { return form.Hotkey{Mods: mods, Key: key} }
	overlay.ShortcutsDialog(&st.shortcuts, overlay.ShortcutsDialogOptions{
		Title: "Keyboard shortcuts",
		Groups: []overlay.ShortcutGroup{
			{Title: "General", Items: []overlay.Shortcut{
				{Label: "Open command menu", Hotkey: chord(ui.Ctrl, ui.KeyK)},
				{Label: "Toggle sidebar", Hotkey: chord(ui.Ctrl, ui.KeyB)},
				{Label: "Show keyboard shortcuts", Hotkey: chord(ui.Ctrl, ui.KeySlash)},
				{Label: "Close dialog", Keys: []string{"Esc"}},
				{Label: "Go to inbox", Keys: []string{"G", "I"}},
			}},
			{Title: "Editing", Items: []overlay.Shortcut{
				{Label: "Undo", Hotkey: chord(ui.Ctrl, ui.KeyZ)},
				{Label: "Redo", Hotkey: chord(ui.Ctrl|ui.Shift, ui.KeyZ)},
				{Label: "Find", Hotkey: chord(ui.Ctrl, ui.KeyF)},
				{Label: "Find and replace", Hotkey: chord(ui.Ctrl|ui.Alt, ui.KeyF)},
				{Label: "Duplicate line", Hotkey: chord(ui.Ctrl|ui.Shift, ui.KeyD)},
			}},
			{Title: "Navigation", Items: []overlay.Shortcut{
				{Label: "Next tab", Hotkey: chord(ui.Ctrl, ui.KeyTab)},
				{Label: "Previous tab", Hotkey: chord(ui.Ctrl|ui.Shift, ui.KeyTab)},
				{Label: "Go to line", Hotkey: chord(ui.Ctrl, ui.KeyG)},
				{Label: "Back", Hotkey: chord(ui.Alt, ui.KeyLeft)},
				{Label: "Forward", Hotkey: chord(ui.Alt, ui.KeyRight)},
			}},
		},
	})
}

func actionBarBody(st *guidanceState) {
	count := func() int {
		n := 0
		for _, picked := range st.picked {
			if picked.Get() {
				n++
			}
		}
		return n
	}
	clear := func() {
		for _, picked := range st.picked {
			picked.Set(false)
		}
	}
	c := ui.Current()
	ui.Column().Style(
		style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(520)), style.Height(theme.Scale(280)),
		style.Overflow(style.Clip),
		style.Radius(func() float32 { return theme.RadiusScale().LG }),
		style.BorderWidth(theme.Hairline),
		style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
		style.Background(func() style.Color { return theme.ColorsFor(c).Background }),
	).Label("Messages").Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.Space24), style.Gap(theme.Space12)).Children(func() {
			for i, subject := range [...]string{"Quarterly report", "Design review", "Release notes", "Offsite plan"} {
				o := form.CheckboxOptions{Checked: st.picked[i], Label: subject}
				if i == 0 {
					o.Control = &st.message
				}
				form.Checkbox(o).Key(i)
			}
		})
		overlay.ActionBar(func() bool { return count() > 0 }, overlay.ActionBarOptions{
			Label: "selected", CountFunc: count,
			Actions: []navigation.OverflowItem{
				{Label: "Archive", Icon: lucide.Archive(), OnSelect: clear},
				{Label: "Delete", Icon: lucide.Trash2(), OnSelect: clear},
				{Label: "Move", Icon: lucide.FolderInput(), OnSelect: clear},
				{Label: "Share", Icon: lucide.Share2(), OnSelect: clear},
			},
			OnClose:     clear,
			ReturnFocus: &st.message,
		})
	})
}

func aboutDialogBody(st *guidanceState) {
	mygoui.Button(mygoui.ButtonOptions{
		Label: "About Notes", Variant: mygoui.ButtonOutline,
		OnClick: func() { st.aboutOpen.Set(true) },
	}).Style(style.AlignSelf(style.Center))
	overlay.AboutDialog(st.aboutOpen, overlay.AboutDialogOptions{
		Icon: func() {
			ic := ui.Current()
			ui.Box().Style(
				style.Width(theme.Space64), style.Height(theme.Space64),
				style.Align(style.Center), style.Justify(style.Center),
				style.Radius(func() float32 { return theme.RadiusScale().XXL }),
				style.Background(func() style.Color { return theme.ColorsFor(ic).Primary }),
				style.TextColor(func() style.Color { return theme.ColorsFor(ic).PrimaryForeground }),
			).Label("Notes icon").Children(func() {
				ui.Icon(lucide.NotebookPen()).Style(style.Width(theme.Space32), style.Height(theme.Space32))
			})
		},
		Name:        "Notes",
		Version:     "Version 2.4.1 (build 318)",
		CopyInfo:    "Notes 2.4.1 (318)\nmacOS 15.2",
		Description: "Plain-text notes that stay on your devices.",
		Links: []overlay.AboutLink{
			{Label: "Website", OnClick: func() {}},
			{Label: "Report an issue", OnClick: func() {}},
		},
		Sections: []overlay.AboutSection{
			{Title: "Credits", Body: "Ada Lovelace\nGrace Hopper\nMargaret Hamilton"},
			{Title: "Licence", Collapsible: true, Body: "Permission is hereby granted, free of charge, to any person obtaining a copy " +
				"of this software and associated documentation files, to deal in the Software without restriction, " +
				"including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, " +
				"and/or sell copies of the Software.\n\nThe above copyright notice and this permission notice shall be " +
				"included in all copies or substantial portions of the Software.\n\nThe software is provided \"as is\", " +
				"without warranty of any kind, express or implied."},
		},
	})
}
