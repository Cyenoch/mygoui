package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// navigationState is caller-owned page state. Every expansion, open menu and
// selection lives here so no navigation specimen keeps hidden internal state.
type navigationState struct {
	single   *ui.Signal[[]string]
	multiple *ui.Signal[[]string]

	disclosureOpen *ui.Signal[bool]
	groupSingle    [3]*ui.Signal[bool]
	groupMultiple  [2]*ui.Signal[bool]

	tabsPrimary   *ui.Signal[int]
	tabsSecondary *ui.Signal[int]
	tabsVertical  *ui.Signal[int]
	tabsOverflow  *ui.Signal[int]

	crumbNote   *ui.Signal[string]
	page        *ui.Signal[int]
	pageDefault *ui.Signal[int]
	pageMedium  *ui.Signal[int]
	pageSmall   *ui.Signal[int]
	pageSummary *ui.Signal[int]

	toolbarAction *ui.Signal[string]

	menuSelected   *ui.Signal[[]string]
	sortSelected   *ui.Signal[[]string]
	sortChoice     *ui.Signal[string]
	sortOpen       *ui.Signal[bool]
	sortOpenAlt    *ui.Signal[bool]
	submenuOpen    *ui.Signal[bool]
	submenuOpenAlt *ui.Signal[bool]
	submenuChoice  *ui.Signal[string]
}

func (st *navigationState) ensure() {
	if st.single != nil {
		return
	}
	st.single = ui.NewSignalFunc([]string(nil), slices.Equal)
	st.multiple = ui.NewSignalFunc([]string(nil), slices.Equal)
	st.disclosureOpen = ui.NewSignal(false)
	for i := range st.groupSingle {
		st.groupSingle[i] = ui.NewSignal(false)
	}
	for i := range st.groupMultiple {
		st.groupMultiple[i] = ui.NewSignal(false)
	}
	st.tabsPrimary = ui.NewSignal(0)
	st.tabsSecondary = ui.NewSignal(0)
	st.tabsVertical = ui.NewSignal(0)
	st.tabsOverflow = ui.NewSignal(0)
	st.crumbNote = ui.NewSignal("")
	st.page = ui.NewSignal(4)
	st.pageDefault = ui.NewSignal(2)
	st.pageMedium = ui.NewSignal(3)
	st.pageSmall = ui.NewSignal(2)
	st.pageSummary = ui.NewSignal(2)
	st.toolbarAction = ui.NewSignal("")
	st.menuSelected = ui.NewSignalFunc([]string{"Notifications", "Weekly digest"}, slices.Equal)
	st.sortSelected = ui.NewSignalFunc([]string{"Modified"}, slices.Equal)
	st.sortChoice = ui.NewSignal("sorted by Modified")
	st.sortOpen = ui.NewSignal(false)
	st.sortOpenAlt = ui.NewSignal(false)
	st.submenuOpen = ui.NewSignal(false)
	st.submenuOpenAlt = ui.NewSignal(false)
	st.submenuChoice = ui.NewSignal("")
}

func toolbarIcon(st *navigationState, label string, icon *ui.SVG) {
	mygoui.Button(mygoui.ButtonOptions{
		Label:    label,
		Icon:     icon,
		IconOnly: true,
		Size:     theme.ButtonSmall,
		Variant:  mygoui.ButtonGhost,
		OnClick:  func() { st.toolbarAction.Set(label) },
	})
}

func selectionSummary(prefix string, keys []string) string {
	if len(keys) == 0 {
		return prefix + ": none"
	}
	return prefix + ": " + strings.Join(keys, ", ")
}

// accordionSingleExample keeps one section open at a time.
func accordionSingleExample(st *navigationState) {
	st.ensure()
	navigation.Accordion(navigation.AccordionOptions{
		Label:    "Project settings",
		Expanded: st.single,
		Items: []navigation.AccordionItemOptions{
			{Key: "general", Title: "General", Body: func() {
				mygoui.Paragraph("The project name, owner and default branch.", true)
			}},
			{Key: "members", Title: "Members", Body: func() {
				mygoui.Paragraph("Invite teammates and set their access level.", true)
			}},
			{Key: "billing", Title: "Billing", Body: func() {
				mygoui.Paragraph("Invoices, seats and the current plan.", true)
			}},
		},
	})
}

// accordionMultipleExample keeps several surface sections open at once.
func accordionMultipleExample(st *navigationState) {
	st.ensure()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space8)).Children(func() {
		navigation.Accordion(navigation.AccordionOptions{
			Label:    "Workspace",
			Variant:  navigation.AccordionSurface,
			Multiple: true,
			Expanded: st.multiple,
			Items: []navigation.AccordionItemOptions{
				{Key: "notifications", Title: "Notifications", Actions: func() {
					mygoui.Chip(mygoui.ChipOptions{
						Label: "New", Color: mygoui.ColorAccent,
						Variant: mygoui.ChipSoft, Size: mygoui.ChipSmall,
					})
				}, Body: func() {
					mygoui.Paragraph("Email, push and weekly digest preferences.", true)
				}},
				{Key: "security", Title: "Security", Body: func() {
					mygoui.Paragraph("Two-factor authentication and active sessions.", true)
				}},
			},
		})
		ui.DynamicOn(func() int { return len(st.multiple.Get()) }, func(n int) {
			mygoui.Typography(fmt.Sprintf("%d sections expanded", n), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// accordionSeparatorExample removes the hairlines between sections.
func accordionSeparatorExample(st *navigationState) {
	st.ensure()
	navigation.Accordion(navigation.AccordionOptions{
		Label:         "Workspace",
		Variant:       navigation.AccordionSurface,
		HideSeparator: true,
		Expanded:      st.multiple,
		Items: []navigation.AccordionItemOptions{
			{Key: "notifications", Title: "Notifications", Body: func() {
				mygoui.Paragraph("A surface accordion without dividers.", true)
			}},
			{Key: "security", Title: "Security", Body: func() {
				mygoui.Paragraph("Sections still share the multiple selection.", true)
			}},
		},
	})
}

// accordionDisabledExample keeps a disabled section unavailable.
func accordionDisabledExample(st *navigationState) {
	st.ensure()
	navigation.Accordion(navigation.AccordionOptions{
		Label:    "Project settings",
		Expanded: st.single,
		Items: []navigation.AccordionItemOptions{
			{Key: "general", Title: "General", Body: func() {
				mygoui.Paragraph("Only the enabled sections can be toggled.", true)
			}},
			{Key: "audit", Title: "Audit log", Disabled: true, Body: func() {
				mygoui.Paragraph("Unavailable on the current plan.", true)
			}},
		},
	})
}

// disclosureActionsExample shows a caller-owned panel with a header action.
func disclosureActionsExample(st *navigationState) {
	st.ensure()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space8)).Children(func() {
		navigation.Disclosure(navigation.DisclosureOptions{
			Key:   "release-notes",
			Title: "Release notes",
			Open:  st.disclosureOpen,
			Actions: func() {
				mygoui.Chip(mygoui.ChipOptions{
					Label: "v3.2", Color: mygoui.ColorDefault,
					Variant: mygoui.ChipSoft, Size: mygoui.ChipSmall,
				})
			},
			Body: func() {
				mygoui.Paragraph("The toggle uses Enter or Space and animates unless reduced motion is on.", true)
			},
		})
		ui.DynamicOn(st.disclosureOpen.Get, func(open bool) {
			state := "closed"
			if open {
				state = "open"
			}
			mygoui.Typography("Release notes are "+state+".", mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// disclosureDisabledExample dims a trigger without an action.
func disclosureDisabledExample(_ *navigationState) {
	navigation.Disclosure(navigation.DisclosureOptions{
		Key:      "archived",
		Title:    "Archived projects",
		Disabled: true,
		Body: func() {
			mygoui.Paragraph("Archived projects cannot change until they are restored.", true)
		},
	})
}

// disclosureGroupSingleExample closes siblings when one panel opens.
func disclosureGroupSingleExample(st *navigationState) {
	st.ensure()
	navigation.DisclosureGroup(navigation.DisclosureGroupOptions{
		Label: "Shipping",
		Items: disclosureItems(
			[]string{"Standard", "Express", "Pickup"},
			[]*ui.Signal[bool]{st.groupSingle[0], st.groupSingle[1], st.groupSingle[2]},
			"delivery details."),
	})
}

// disclosureGroupMultipleExample allows several panels open together.
func disclosureGroupMultipleExample(st *navigationState) {
	st.ensure()
	navigation.DisclosureGroup(navigation.DisclosureGroupOptions{
		Multiple: true,
		Label:    "Filters",
		Items: disclosureItems(
			[]string{"Status", "Assignee"},
			[]*ui.Signal[bool]{st.groupMultiple[0], st.groupMultiple[1]},
			"filter options."),
	})
}

// disclosureGroupDisabledExample keeps one member unavailable.
func disclosureGroupDisabledExample(st *navigationState) {
	st.ensure()
	navigation.DisclosureGroup(navigation.DisclosureGroupOptions{
		Multiple: true,
		Label:    "Filters",
		Items: []navigation.DisclosureOptions{
			{Key: "status", Title: "Status", Open: st.groupMultiple[0], Body: func() {
				mygoui.Paragraph("Open and closed issues.", true)
			}},
			{Key: "archived", Title: "Archived", Disabled: true, Body: func() {
				mygoui.Paragraph("Archived filters cannot change.", true)
			}},
		},
	})
}

// tabsPrimaryExample is the default pill tab list with a disabled tab.
func tabsPrimaryExample(st *navigationState) {
	st.ensure()
	navigation.Tabs(navigation.TabsOptions{
		Label:    "Account sections",
		Selected: st.tabsPrimary,
		Items: []navigation.TabOptions{
			{Label: "Overview", Content: func() { mygoui.Paragraph("Account overview and recent activity.", true) }},
			{Label: "Password", Content: func() { mygoui.Paragraph("Change the password and review devices.", true) }},
			{Label: "Sessions", Content: func() { mygoui.Paragraph("Two active sessions are signed in.", true) }},
			{Label: "Danger", Disabled: true},
		},
	})
}

// tabsSecondaryExample uses the underline variant.
func tabsSecondaryExample(st *navigationState) {
	st.ensure()
	navigation.Tabs(navigation.TabsOptions{
		Label:    "Report tabs",
		Variant:  navigation.TabsSecondary,
		Selected: st.tabsSecondary,
		Items: []navigation.TabOptions{
			{Label: "Summary", Content: func() { mygoui.Paragraph("Revenue is up 12% this quarter.", true) }},
			{Label: "Traffic", Content: func() { mygoui.Paragraph("Sessions peak on Tuesday mornings.", true) }},
			{Label: "Retention", Content: func() { mygoui.Paragraph("Monthly retention holds at 84%.", true) }},
		},
	})
}

// tabsVerticalExample places the list beside its panel.
func tabsVerticalExample(st *navigationState) {
	st.ensure()
	navigation.Tabs(navigation.TabsOptions{
		Label:       "Settings tabs",
		Orientation: mygoui.Vertical,
		Selected:    st.tabsVertical,
		Items: []navigation.TabOptions{
			{Label: "Profile", Content: func() { mygoui.Paragraph("Name, photo and public handle.", true) }},
			{Label: "Email", Content: func() { mygoui.Paragraph("Notification address and signatures.", true) }},
			{Label: "Teams", Content: func() { mygoui.Paragraph("Teams you own or belong to.", true) }},
		},
	})
}

// tabsOverflowExample lets a long list scroll horizontally.
func tabsOverflowExample(st *navigationState) {
	st.ensure()
	navigation.Tabs(navigation.TabsOptions{
		Label:    "Workspace tabs",
		Selected: st.tabsOverflow,
		Items: []navigation.TabOptions{
			{Label: "Overview", Content: func() { mygoui.Paragraph("Workspace overview.", true) }},
			{Label: "Activity", Content: func() { mygoui.Paragraph("Recent activity.", true) }},
			{Label: "Members", Content: func() { mygoui.Paragraph("Members and roles.", true) }},
			{Label: "Billing", Content: func() { mygoui.Paragraph("Plan and invoices.", true) }},
			{Label: "Integrations", Content: func() { mygoui.Paragraph("Connected apps.", true) }},
			{Label: "Security", Content: func() { mygoui.Paragraph("SSO and audit rules.", true) }},
			{Label: "Audit log", Content: func() { mygoui.Paragraph("Workspace events.", true) }},
			{Label: "Settings", Content: func() { mygoui.Paragraph("Workspace settings.", true) }},
		},
	})
}

// breadcrumbsSimpleExample ends with a non-interactive current page.
func breadcrumbsSimpleExample(st *navigationState) {
	st.ensure()
	navigation.Breadcrumbs(navigation.BreadcrumbsOptions{
		Label: "Folder path",
		OnSelect: func(i int) {
			st.crumbNote.Set(fmt.Sprintf("selected breadcrumb %d", i+1))
		},
		Items: []navigation.BreadcrumbOptions{
			{Label: "Workspace"},
			{Label: "Projects"},
			{Label: "mygoui"},
			{Label: "Navigation"},
		},
	})
}

// breadcrumbsOverflowExample folds a long middle into a menu.
func breadcrumbsOverflowExample(st *navigationState) {
	st.ensure()
	navigation.Breadcrumbs(navigation.BreadcrumbsOptions{
		Label:      "Deep folder path",
		MaxVisible: 4,
		OnSelect: func(i int) {
			st.crumbNote.Set(fmt.Sprintf("selected breadcrumb %d", i+1))
		},
		Items: []navigation.BreadcrumbOptions{
			{Label: "Home"},
			{Label: "Library"},
			{Label: "Components"},
			{Label: "Navigation"},
			{Label: "Breadcrumbs"},
			{Label: "Examples"},
		},
	})
}

// breadcrumbsSelectionExample reports the chosen link.
func breadcrumbsSelectionExample(st *navigationState) {
	st.ensure()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space12)).Children(func() {
		navigation.Breadcrumbs(navigation.BreadcrumbsOptions{
			Label: "Workspace path",
			OnSelect: func(i int) {
				st.crumbNote.Set(fmt.Sprintf("selected breadcrumb %d", i+1))
			},
			Items: []navigation.BreadcrumbOptions{
				{Label: "Workspace"},
				{Label: "Projects"},
				{Label: "mygoui"},
			},
		})
		ui.DynamicOn(st.crumbNote.Get, func(note string) {
			if note == "" {
				note = "click a link to report its index"
			}
			mygoui.Chip(mygoui.ChipOptions{Label: note, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft})
		})
	})
}

// paginationDefaultExample shows the centered page controls.
func paginationDefaultExample(st *navigationState) {
	st.ensure()
	navigation.Pagination(navigation.PaginationOptions{
		Label: "Pages", Page: st.pageDefault, Pages: 5, Siblings: 1,
	})
}

// paginationSummaryExample pairs a result range with the controls, as
// upstream's Pagination.Summary does: the two split a wide row and stack in a
// narrow one.
func paginationSummaryExample(st *navigationState) {
	st.ensure()
	navigation.Pagination(navigation.PaginationOptions{
		Label:      "Search results",
		Page:       st.pageSummary,
		Pages:      12,
		Siblings:   1,
		Boundaries: 1,
		Summary: func() {
			ui.DynamicOn(st.pageSummary.Get, func(p int) {
				mygoui.Typography(
					fmt.Sprintf("Showing %d-%d of 120 results", (p-1)*10+1, p*10),
					mygoui.TypographyOptions{Type: theme.TypeBodySM, Muted: true})
			})
		},
	})
}

// paginationLargeExample shows a large twelve-page range.
func paginationLargeExample(st *navigationState) {
	st.ensure()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		navigation.Pagination(navigation.PaginationOptions{
			Label:         "Search results",
			Page:          st.page,
			Pages:         12,
			Size:          navigation.PaginationLarge,
			Siblings:      1,
			Boundaries:    2,
			PreviousLabel: "Previous",
			NextLabel:     "Next",
		})
		ui.DynamicOn(st.page.Get, func(p int) {
			mygoui.Chip(mygoui.ChipOptions{
				Label: fmt.Sprintf("page %d of 12", p),
				Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft,
			})
		})
	})
}

// paginationMediumExample uses the default control height.
func paginationMediumExample(st *navigationState) {
	st.ensure()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		navigation.Pagination(navigation.PaginationOptions{
			Label:      "Team members",
			Page:       st.pageMedium,
			Pages:      8,
			Siblings:   1,
			Boundaries: 2,
		})
		ui.DynamicOn(st.pageMedium.Get, func(p int) {
			mygoui.Typography(fmt.Sprintf("Medium size, page %d", p), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// paginationSmallExample is a compact five-page range.
func paginationSmallExample(st *navigationState) {
	st.ensure()
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.Space12)).Children(func() {
		navigation.Pagination(navigation.PaginationOptions{
			Label:      "Recent results",
			Page:       st.pageSmall,
			Pages:      5,
			Size:       navigation.PaginationSmall,
			Siblings:   0,
			Boundaries: 1,
		})
		ui.DynamicOn(st.pageSmall.Get, func(p int) {
			mygoui.Typography(fmt.Sprintf("Small size, page %d", p), mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// toolbarAttachedExample joins the formatting controls into one surface.
func toolbarAttachedExample(st *navigationState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
		navigation.Toolbar(navigation.ToolbarOptions{
			Label:    "Text formatting",
			Attached: true,
			Items: func() {
				toolbarIcon(st, "Bold", lucide.Bold())
				toolbarIcon(st, "Italic", lucide.Italic())
				toolbarIcon(st, "Underline", lucide.Underline())
				navigation.ToolbarSeparator(mygoui.Horizontal)
				toolbarIcon(st, "Align left", lucide.AlignLeft())
				navigation.ToolbarSeparator(mygoui.Horizontal)
				toolbarIcon(st, "Copy", lucide.Copy())
			},
		})
		ui.DynamicOn(st.toolbarAction.Get, func(action string) {
			if action == "" {
				action = "no toolbar action yet"
			}
			mygoui.Chip(mygoui.ChipOptions{Label: action, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft})
		})
	})
}

// toolbarVerticalExample stacks clipboard controls on one column.
func toolbarVerticalExample(st *navigationState) {
	st.ensure()
	navigation.Toolbar(navigation.ToolbarOptions{
		Label:       "Clipboard",
		Orientation: mygoui.Vertical,
		Items: func() {
			toolbarIcon(st, "Cut", lucide.Scissors())
			toolbarIcon(st, "Paste", lucide.Clipboard())
			navigation.ToolbarSeparator(mygoui.Vertical)
			toolbarIcon(st, "Delete", lucide.Trash())
		},
	})
}

// toolbarFloatingExample leaves the controls on separate surfaces.
func toolbarFloatingExample(st *navigationState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
		navigation.Toolbar(navigation.ToolbarOptions{
			Label: "History controls",
			Items: func() {
				toolbarIcon(st, "Undo", lucide.Undo())
				toolbarIcon(st, "Redo", lucide.Redo())
				navigation.ToolbarSeparator(mygoui.Horizontal)
				toolbarIcon(st, "Search", lucide.Search())
			},
		})
		mygoui.Typography("Arrow keys move between the controls in one focus stop.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// menuCheckboxExample keeps several workspace items checked.
func menuCheckboxExample(st *navigationState) {
	st.ensure()
	c := ui.Current()
	ui.Column().Style(s.Width(theme.Scale(320)), s.MaxWidth(theme.Scale(520)), s.Gap(theme.Space8)).Children(func() {
		menu := ui.Column().Style(
			s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true),
			s.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XXL }),
			s.Background(func() s.Color { return theme.ColorsFor(c).Overlay }),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).OverlayForeground }),
		)
		menu.Children(func() {
			navigation.Menu(navigation.MenuOptions{
				Label:     "Workspace menu",
				Selection: navigation.MenuSelectMultiple,
				Selected:  st.menuSelected,
				Sections: []navigation.MenuSectionOptions{
					{
						Title: "Workspace",
						Items: []navigation.MenuItemOptions{
							{Label: "Overview", Icon: lucide.Settings(), Shortcut: "\u23181"},
							{Label: "Reports", Icon: lucide.Clipboard()},
							{Separator: true},
							{Label: "Notifications", Checked: true},
							{Label: "Weekly digest", Checked: true},
							{Label: "Archived items", Disabled: true},
						},
					},
				},
			})
		})
		ui.DynamicOn(func() string { return selectionSummary("checked", st.menuSelected.Get()) }, func(summary string) {
			mygoui.Typography(summary, mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// menuRadioExample keeps exactly one sort row chosen.
func menuRadioExample(st *navigationState) {
	st.ensure()
	c := ui.Current()
	ui.Column().Style(s.Width(theme.Scale(260)), s.Gap(theme.Space8)).Children(func() {
		menu := ui.Column().Style(
			s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true),
			s.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XXL }),
			s.Background(func() s.Color { return theme.ColorsFor(c).Overlay }),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).OverlayForeground }),
		)
		menu.Children(func() {
			navigation.Menu(navigation.MenuOptions{
				Label:     "Sort order",
				Selection: navigation.MenuSelectSingle,
				Selected:  st.sortSelected,
				OnSelect:  func(key string) { st.sortChoice.Set("sorted by " + key) },
				Sections: []navigation.MenuSectionOptions{{Items: []navigation.MenuItemOptions{
					{Key: "Name", Label: "Name", Shortcut: "\u23181"},
					{Key: "Modified", Label: "Last modified", Shortcut: "\u23182"},
					{Key: "Size", Label: "Size"},
				}}},
			})
		})
		ui.DynamicOn(st.sortChoice.Get, func(choice string) {
			mygoui.Typography(choice, mygoui.TypographyOptions{
				Type: theme.TypeBodyXS, Muted: true,
			})
		})
	})
}

// menuSectionsExample groups items under headings.
func menuSectionsExample(_ *navigationState) {
	c := ui.Current()
	ui.Column().Style(s.Width(theme.Scale(280))).Children(func() {
		menu := ui.Column().Style(
			s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true),
			s.Radius(func() float32 { _ = theme.Version(); return theme.RadiusScale().XXL }),
			s.Background(func() s.Color { return theme.ColorsFor(c).Overlay }),
			s.TextColor(func() s.Color { return theme.ColorsFor(c).OverlayForeground }),
		)
		menu.Children(func() {
			navigation.Menu(navigation.MenuOptions{
				Label: "Project menu",
				Sections: []navigation.MenuSectionOptions{
					{Title: "Project", Items: []navigation.MenuItemOptions{
						{Label: "Open project", Icon: lucide.Folder()},
						{Label: "Copy link", Icon: lucide.Copy(), Shortcut: "\u2318C"},
					}},
					{Title: "Danger zone", Items: []navigation.MenuItemOptions{
						{Label: "Archive", Icon: lucide.Archive()},
						{Label: "Delete", Icon: lucide.Trash(), Variant: navigation.MenuItemDanger},
					}},
				},
			})
		})
	})
}

// dropdownRadioExample anchors a single-choice menu to its trigger.
func dropdownRadioExample(st *navigationState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		navigation.Dropdown(navigation.DropdownOptions{
			Open:  st.sortOpen,
			Label: "Sort by",
			Menu: navigation.MenuOptions{
				Label:     "Sort order",
				Selection: navigation.MenuSelectSingle,
				Selected:  st.sortSelected,
				OnSelect: func(key string) {
					st.sortChoice.Set("sorted by " + key)
				},
				Sections: []navigation.MenuSectionOptions{
					{Items: []navigation.MenuItemOptions{
						{Key: "Name", Label: "Name", Shortcut: "\u23181"},
						{Key: "Modified", Label: "Last modified", Shortcut: "\u23182"},
						{Key: "Size", Label: "Size"},
					}},
				},
			},
		})
		ui.DynamicOn(st.sortChoice.Get, func(choice string) {
			if choice != "" {
				mygoui.Chip(mygoui.ChipOptions{
					Label: choice, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft,
				})
			}
		})
	})
}

// dropdownIconExample adds a leading trigger icon and menu icons.
func dropdownIconExample(st *navigationState) {
	st.ensure()
	navigation.Dropdown(navigation.DropdownOptions{
		Open:  st.sortOpenAlt,
		Label: "Filter",
		Icon:  lucide.Filter(),
		Menu: navigation.MenuOptions{
			Label: "Filter rows",
			Sections: []navigation.MenuSectionOptions{
				{Title: "Show", Items: []navigation.MenuItemOptions{
					{Label: "Healthy", Icon: lucide.CheckCircle()},
					{Label: "Degraded", Icon: lucide.AlertTriangle()},
					{Label: "Failed", Icon: lucide.XCircle()},
				}},
			},
		},
	})
}

// dropdownDisabledExample dims the trigger and blocks opening.
func dropdownDisabledExample(_ *navigationState) {
	ui.Column().Style(s.Gap(theme.Space8)).Children(func() {
		navigation.Dropdown(navigation.DropdownOptions{
			Disabled: true,
			Label:    "Sort by",
			Menu: navigation.MenuOptions{
				Label:    "Sort order",
				Sections: []navigation.MenuSectionOptions{{Items: []navigation.MenuItemOptions{{Label: "Name"}}}},
			},
		})
		mygoui.Typography("A disabled trigger cannot open its menu.", mygoui.TypographyOptions{
			Type: theme.TypeBodyXS, Muted: true,
		})
	})
}

// submenuActionsExample anchors actions beside their trigger.
func submenuActionsExample(st *navigationState) {
	st.ensure()
	ui.Column().Style(s.Gap(theme.Space12)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(theme.Space8)).Children(func() {
			anchor := mygoui.Button(mygoui.ButtonOptions{
				Label:   "Share options",
				Icon:    lucide.Share(),
				Variant: mygoui.ButtonSecondary,
				OnClick: func() { st.submenuOpen.Set(!st.submenuOpen.Peek()) },
			})
			navigation.SubMenu(anchor, navigation.SubMenuOptions{
				Open:  st.submenuOpen,
				Label: "Share options",
				Items: []navigation.MenuItemOptions{
					{Label: "Copy link", Icon: lucide.Copy(), Shortcut: "\u2318C", OnSelect: func() {
						st.submenuChoice.Set("Copy link")
						st.submenuOpen.Set(false)
					}},
					{Label: "Email invite", Icon: lucide.ExternalLink(), OnSelect: func() {
						st.submenuChoice.Set("Email invite")
						st.submenuOpen.Set(false)
					}},
					{Label: "Embed code", OnSelect: func() {
						st.submenuChoice.Set("Embed code")
						st.submenuOpen.Set(false)
					}},
				},
			})
		})
		ui.DynamicOn(st.submenuChoice.Get, func(choice string) {
			if choice != "" {
				mygoui.Chip(mygoui.ChipOptions{
					Label: "action: " + choice, Color: mygoui.ColorAccent, Variant: mygoui.ChipSoft,
				})
			}
		})
	})
}

// submenuDisabledExample leaves an unavailable action in the panel.
func submenuDisabledExample(st *navigationState) {
	st.ensure()
	anchor := mygoui.Button(mygoui.ButtonOptions{
		Label:   "More actions",
		Icon:    lucide.MoreHorizontal(),
		Variant: mygoui.ButtonSecondary,
		OnClick: func() { st.submenuOpenAlt.Set(!st.submenuOpenAlt.Peek()) },
	})
	navigation.SubMenu(anchor, navigation.SubMenuOptions{
		Open:  st.submenuOpenAlt,
		Label: "More actions",
		Items: []navigation.MenuItemOptions{
			{Label: "Duplicate", Icon: lucide.Copy(), OnSelect: func() { st.submenuOpenAlt.Set(false) }},
			{Label: "Move to archive", Icon: lucide.Archive(), Disabled: true},
			{Label: "Delete", Icon: lucide.Trash(), Variant: navigation.MenuItemDanger, OnSelect: func() {
				st.submenuOpenAlt.Set(false)
			}},
		},
	})
}

// disclosureItems builds a coordinated group's caller-owned panels.
func disclosureItems(titles []string, open []*ui.Signal[bool], suffix string) []navigation.DisclosureOptions {
	items := make([]navigation.DisclosureOptions, 0, len(titles))
	for i, title := range titles {
		items = append(items, navigation.DisclosureOptions{
			Key: title, Title: title, Open: open[i],
			Body: func() { mygoui.Paragraph(fmt.Sprintf("%s %s", title, suffix), true) },
		})
	}
	return items
}
