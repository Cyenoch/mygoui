package gallery

import (
	"slices"
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// absorbedDisplayState is the caller-owned state behind the absorbed display,
// navigation, collection and layout demos.
type absorbedDisplayState struct {
	ready bool

	step, verticalStep *ui.Signal[int]

	tasks, people *ui.Signal[[]list.SortableItem]

	sideWidth, bottomHeight *ui.Signal[float32]
	sideCollapsed           *ui.Signal[bool]

	imageClicks   *ui.Signal[int]
	resultNote    *ui.Signal[string]
	guideHidden   *ui.Signal[bool]
	guideTipShown *ui.Signal[bool]
}

func absorbedDisplayStateOf(s *State) *absorbedDisplayState {
	st := StateOf[absorbedDisplayState](s, "absorbed-display")
	if !st.ready {
		st.ready = true
		st.step = ui.NewSignal(1)
		st.verticalStep = ui.NewSignal(1)
		st.tasks = ui.NewSignalFunc([]list.SortableItem{
			{ID: "design", Label: "Design review"},
			{ID: "build", Label: "Build release"},
			{ID: "notes", Label: "Write release notes"},
			{ID: "ship", Label: "Ship"},
		}, func(_, _ []list.SortableItem) bool { return false })
		st.people = ui.NewSignalFunc([]list.SortableItem{
			{ID: "ada", Label: "Ada Lovelace"},
			{ID: "grace", Label: "Grace Hopper"},
			{ID: "alan", Label: "Alan Turing"},
		}, func(_, _ []list.SortableItem) bool { return false })
		st.sideWidth = ui.NewSignal[float32](180)
		st.bottomHeight = ui.NewSignal[float32](96)
		st.sideCollapsed = ui.NewSignal(false)
		st.imageClicks = ui.NewSignal(0)
		st.resultNote = ui.NewSignal("")
		st.guideHidden = ui.NewSignal(false)
		st.guideTipShown = ui.NewSignal(true)
	}
	return st
}

func absorbedDisplayDemo(body func(st *absorbedDisplayState)) func(*State) {
	return func(s *State) { body(absorbedDisplayStateOf(s)) }
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "image", Title: "Image", Group: "Display", Order: 140,
		Description: "A caller-loaded picture with loading and failed states.",
		Examples: []ComponentExample{
			{Title: "Fit", Description: "Cover fills the box; contain shows the whole picture.",
				Demo: imageFitBody},
			{Title: "States", Description: "Loading skeleton and failed fallback.",
				Demo: absorbedDisplayDemo(imageStatesBody)},
			{Title: "Pressable", Demo: func(s *State) { imagePressableBody(s, absorbedDisplayStateOf(s)) }},
		},
		Code: `mygoui.Image(mygoui.ImageOptions{
    Source:      photo,
    Label:       "Team offsite",
    Width:       240,
    AspectRatio: 4.0 / 3,
    Fit:         mygoui.ImageCover,
    OnClick:     openPreview,
})`,
		Params: []ComponentParam{
			{"Source", "ui.ImageSource", "nil", "Already-decoded picture; nil shows the fallback."},
			{"Label", "string", "\"\"", "Accessible name."},
			{"Width", "float32", "fill", "Box width; zero fills the parent."},
			{"Height", "float32", "0", "Box height; wins over AspectRatio."},
			{"AspectRatio", "float32", "picture ratio", "Width over height; 16:9 without a picture."},
			{"Fit", "mygoui.ImageFit", "ImageCover", "Cover or contain."},
			{"Radius", "float32", "theme LG", "Corner radius."},
			{"Status", "mygoui.ImageStatus", "ImageReady", "Ready, loading or failed."},
			{"Fallback", "func()", "nil", "Content under the failed icon."},
			{"OnClick", "func()", "nil", "Makes a shown picture a button."},
		},
		Tokens: []string{"MutedBackground", "MutedForeground", "Ring"},
	})

	RegisterComponent(ComponentPage{
		ID: "result", Title: "Result", Group: "Patterns", Order: 150,
		Description: "The outcome of an operation: status icon, text and actions.",
		Examples: []ComponentExample{
			{Title: "Success", Demo: absorbedDisplayDemo(resultSuccessBody)},
			{Title: "Failure", Description: "Content adds detail under the actions.",
				Demo: absorbedDisplayDemo(resultFailureBody)},
		},
		Code: `mygoui.Result(mygoui.ResultOptions{
    Status:      mygoui.ColorSuccess,
    Title:       "Payment received",
    Description: "A receipt is on its way to your inbox.",
    Actions: func() {
        mygoui.Button(mygoui.ButtonOptions{Label: "Done", OnClick: back})
    },
})`,
		Params: []ComponentParam{
			{"Status", "mygoui.StatusColor", "ColorDefault", "Tint and default icon."},
			{"Title", "string", "\"\"", "Outcome heading."},
			{"Description", "string", "\"\"", "Supporting line."},
			{"Icon", "*ui.SVG", "status icon", "Replaces the glyph and keeps the tint."},
			{"Actions", "func()", "nil", "Buttons under the text."},
			{"Content", "func()", "nil", "Supporting detail under the actions."},
		},
		Tokens: []string{"Card", "Border", "Foreground", "MutedForeground", "SuccessForeground", "DestructiveForeground"},
	})

	RegisterComponent(ComponentPage{
		ID: "guidecard", Title: "GuideCard", Group: "Patterns", Order: 160,
		Description: "A dismissible card that introduces a feature.",
		Examples: []ComponentExample{
			{Title: "With cover", Demo: func(s *State) { guideCardCoverBody(s, absorbedDisplayStateOf(s)) }},
			{Title: "Text only", Demo: absorbedDisplayDemo(guideCardTextBody)},
		},
		Code: `mygoui.GuideCard(mygoui.GuideCardOptions{
    Title:       "Meet the command palette",
    Description: "Jump to any page without leaving the keyboard.",
    Cover:       cover,
    Actions: func() {
        mygoui.Button(mygoui.ButtonOptions{Label: "Try it", OnClick: openDocs})
    },
    OnDismiss: dismiss,
})`,
		Params: []ComponentParam{
			{"Title", "string", "\"\"", "Card heading and accessible name."},
			{"Description", "string", "\"\"", "Supporting line."},
			{"Cover", "ui.ImageSource", "nil", "Already-decoded picture across the top, at its own ratio."},
			{"CoverContent", "func()", "nil", "Custom cover; wins over Cover."},
			{"Actions", "func()", "nil", "Footer buttons."},
			{"OnDismiss", "func()", "nil", "Adds the close button; the caller stops rendering the card."},
		},
		Tokens: []string{"Card", "CardForeground", "Border", "MutedForeground", "Surface"},
	})

	RegisterComponent(ComponentPage{
		ID: "steps", Title: "Steps", Group: "Navigation", Order: 110,
		Description: "The numbered steps of a process joined by connectors.",
		Examples: []ComponentExample{
			{Title: "Horizontal", Demo: absorbedDisplayDemo(stepsHorizontalBody)},
			{Title: "Vertical", Description: "Pressable steps with descriptions and a failed step.",
				Demo: absorbedDisplayDemo(stepsVerticalBody)},
		},
		Code: `navigation.Steps(navigation.StepsOptions{
    Label: "Checkout",
    Items: []navigation.StepItem{
        {Title: "Cart"},
        {Title: "Shipping", Description: "Address and method"},
        {Title: "Payment"},
    },
    CurrentFunc: step.Get,
    OnSelect:    step.Set,
})`,
		Params: []ComponentParam{
			{"Items", "[]navigation.StepItem", "nil", "Steps: Title, Description and Status (StepAuto or StepError)."},
			{"Current", "int", "0", "Index in progress; earlier steps are completed, len(Items) completes all."},
			{"Orientation", "navigation.StepsOrientation", "StepsHorizontal", "Row or column."},
			{"Label", "string", "\"\"", "Accessible name of the list."},
			{"OnSelect", "func(index int)", "nil", "Makes each step a button."},
		},
		Tokens: []string{"Primary", "PrimaryForeground", "MutedBackground", "MutedForeground", "Foreground", "Border", "Destructive", "Accent"},
	})

	RegisterComponent(ComponentPage{
		ID: "sortablelist", Title: "SortableList", Group: "Collections", Order: 20,
		Description: "Rows reordered by dragging a grip or with Alt+Up and Alt+Down.",
		Examples: []ComponentExample{
			{Title: "Reorder", Demo: absorbedDisplayDemo(func(st *absorbedDisplayState) {
				formsFieldStack(func() {
					list.SortableList(list.SortableListOptions{
						Label: "Release tasks", ItemsFunc: st.tasks.Get,
						OnMove: func(from, to int) { st.tasks.Set(moveSortable(st.tasks.Peek(), from, to)) },
					})
				})
			})},
			{Title: "Custom rows", Demo: absorbedDisplayDemo(sortableCustomBody)},
			{Title: "Disabled", Demo: absorbedDisplayDemo(func(st *absorbedDisplayState) {
				formsFieldStack(func() {
					list.SortableList(list.SortableListOptions{
						Label: "Locked tasks", Items: st.tasks.Peek()[:2], Disabled: true,
					})
				})
			})},
		},
		Code: `list.SortableList(list.SortableListOptions{
    Label: "Tasks",
    Items: tasks,
    OnMove: func(from, to int) {
        task := tasks[from]
        tasks = append(tasks[:from], tasks[from+1:]...)
        tasks = append(tasks[:to], append([]list.SortableItem{task}, tasks[to:]...)...)
    },
})`,
		Params: []ComponentParam{
			{"Items", "[]list.SortableItem", "nil", "Rows: stable ID, Label and optional Content."},
			{"Label", "string", "\"\"", "Accessible name of the list."},
			{"Disabled", "bool", "false", "Dims the grips and stops reordering."},
			{"OnMove", "func(from, to int)", "nil", "The item at from goes to index to, counted after its removal."},
		},
		Tokens: []string{"Card", "CardForeground", "Border", "MutedForeground", "Accent"},
	})

	RegisterComponent(ComponentPage{
		ID: "resizablepanel", Title: "ResizablePanel", Group: "Foundations", Order: 120,
		Description: "A panel resized from one edge by pointer or keyboard.",
		Examples: []ComponentExample{
			{Title: "Collapsible side", Description: "Double click or Enter on the edge toggles it.",
				Demo: absorbedDisplayDemo(resizableSideBody)},
			{Title: "Bottom edge", Demo: absorbedDisplayDemo(resizableBottomBody)},
		},
		Code: `mygoui.ResizablePanel(mygoui.ResizablePanelOptions{
    Label:     "Resize sidebar",
    Side:      mygoui.PanelEnd,
    Size:      width,
    Min:       160,
    Max:       360,
    Collapsed: collapsed,
    OnResize:  func(size float32) { save() },
}, func() {
    mygoui.Paragraph("Sidebar", true)
})`,
		Params: []ComponentParam{
			{"Label", "string", "locale Resize", "Accessible name of the handle."},
			{"Side", "mygoui.PanelSide", "PanelEnd", "Edge carrying the handle: end, start, top or bottom."},
			{"Size", "*float32", "nil", "Caller-owned size in DIPs; nil keeps it in the panel."},
			{"Min", "float32", "0", "Smallest size."},
			{"Max", "float32", "0", "Largest size; nonpositive sets no upper bound."},
			{"Collapsed", "*bool", "nil", "Non-nil makes the panel collapsible."},
			{"OnResize", "func(size float32)", "nil", "Runs after the size changed."},
			{"OnCollapseChange", "func(collapsed bool)", "nil", "Runs after the panel collapsed or expanded."},
		},
		Tokens: []string{"Border", "Ring"},
	})
}

// moveSortable applies a SortableList move: the item at from goes to index
// to, counted after its removal.
func moveSortable(items []list.SortableItem, from, to int) []list.SortableItem {
	item := items[from]
	return slices.Insert(slices.Delete(slices.Clone(items), from, from+1), to, item)
}

func imageFitBody(s *State) {
	picture := demoPictures(s)[1]
	ui.Row().Style(style.Wrap(true), style.Gap(theme.Space16), style.Justify(style.Center)).Children(func() {
		mygoui.Image(mygoui.ImageOptions{
			Source: picture.Source, Label: picture.Label + ", cover",
			Width: theme.Scale(160), AspectRatio: 1,
		})
		c := ui.Current()
		mygoui.Image(mygoui.ImageOptions{
			Source: picture.Source, Label: picture.Label + ", contain",
			Width: theme.Scale(160), AspectRatio: 1, Fit: mygoui.ImageContain,
		}).Style(style.Background(func() style.Color { return theme.ColorsFor(c).MutedBackground }))
	})
}

func imageStatesBody(_ *absorbedDisplayState) {
	ui.Row().Style(style.Wrap(true), style.Gap(theme.Space16), style.Justify(style.Center)).Children(func() {
		mygoui.Image(mygoui.ImageOptions{
			Label: "Loading picture", Width: theme.Scale(200), Status: mygoui.ImageLoading,
		})
		mygoui.Image(mygoui.ImageOptions{
			Label: "Missing picture", Width: theme.Scale(200), Status: mygoui.ImageFailed,
			Fallback: func() { formsMutedText("Not found") },
		})
	})
}

func imagePressableBody(s *State, st *absorbedDisplayState) {
	picture := demoPictures(s)[0]
	ui.Column().Style(style.Gap(theme.Space8), style.Align(style.Center)).Children(func() {
		mygoui.Image(mygoui.ImageOptions{
			Source: picture.Source, Label: "Open " + picture.Label,
			Width: theme.Scale(240), OnClick: func() { st.imageClicks.Update(func(n int) int { return n + 1 }) },
		})
		ui.DynamicOn(st.imageClicks.Get, func(n int) {
			formsMutedText(strconv.Itoa(n) + " clicks")
		})
	})
}

func resultSuccessBody(st *absorbedDisplayState) {
	mygoui.Result(mygoui.ResultOptions{
		Status: mygoui.ColorSuccess, Title: "Payment received",
		Description: "A receipt is on its way to your inbox.",
		Actions: func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "View order", OnClick: func() { st.resultNote.Set("Order opened") },
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Done", Variant: mygoui.ButtonOutline,
				OnClick: func() { st.resultNote.Set("Done") },
			})
		},
		Content: func() {
			ui.Show(func() bool { return st.resultNote.Get() != "" }, func() {
				ui.Dynamic(func() {
					formsMutedText(st.resultNote.Get())
				})
			})
		},
	})
}

func resultFailureBody(st *absorbedDisplayState) {
	mygoui.Result(mygoui.ResultOptions{
		Status: mygoui.ColorDanger, Title: "Deploy failed",
		Description: "The build stopped at the test stage.",
		Actions: func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Retry", Icon: lucide.RotateCcw(), Variant: mygoui.ButtonOutline,
				OnClick: func() { st.resultNote.Set("Retrying") },
			})
		},
		Content: func() {
			mygoui.Typography("exit status 1: TestCheckout", mygoui.TypographyOptions{
				Type: theme.TypeCode, Selectable: true,
			})
		},
	})
}

// guideCardFrame keeps a guide card at its reading width.
func guideCardFrame(body func()) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(340)), style.Align(style.Stretch)).Children(body)
}

func guideCardCoverBody(s *State, st *absorbedDisplayState) {
	ui.DynamicOn(st.guideHidden.Get, func(hidden bool) {
		if hidden {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Show again", Variant: mygoui.ButtonOutline,
				OnClick: func() { st.guideHidden.Set(false) },
			}).Style(style.AlignSelf(style.Center))
			return
		}
		guideCardFrame(func() {
			mygoui.GuideCard(mygoui.GuideCardOptions{
				Title:       "Meet the command palette",
				Description: "Jump to any page without leaving the keyboard.",
				Cover:       demoPictures(s)[2].Source,
				Actions: func() {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Got it", Size: theme.ButtonSmall,
						OnClick: func() { st.guideHidden.Set(true) },
					})
				},
				OnDismiss: func() { st.guideHidden.Set(true) },
			})
		})
	})
}

func guideCardTextBody(st *absorbedDisplayState) {
	ui.DynamicOn(st.guideTipShown.Get, func(shown bool) {
		if !shown {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Show tip", Variant: mygoui.ButtonOutline,
				OnClick: func() { st.guideTipShown.Set(true) },
			}).Style(style.AlignSelf(style.Center))
			return
		}
		guideCardFrame(func() {
			mygoui.GuideCard(mygoui.GuideCardOptions{
				Title:       "Drag to reorder",
				Description: "Hold a row's grip and move it.",
				OnDismiss:   func() { st.guideTipShown.Set(false) },
			})
		})
	})
}

var checkoutSteps = []navigation.StepItem{{Title: "Cart"}, {Title: "Shipping"}, {Title: "Payment"}}

func stepsHorizontalBody(st *absorbedDisplayState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(560)), style.Gap(theme.Space24), style.Align(style.Center)).Children(func() {
		navigation.Steps(navigation.StepsOptions{
			Label: "Checkout", Items: checkoutSteps, CurrentFunc: st.step.Get,
		})
		ui.Row().Style(style.Gap(theme.Space8)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Back", Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
				DisabledFunc: func() bool { return st.step.Get() == 0 },
				OnClick:      func() { st.step.Update(func(v int) int { return v - 1 }) },
			})
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Next", Size: theme.ButtonSmall,
				DisabledFunc: func() bool { return st.step.Get() >= len(checkoutSteps) },
				OnClick:      func() { st.step.Update(func(v int) int { return v + 1 }) },
			})
		})
	})
}

func stepsVerticalBody(st *absorbedDisplayState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(320))).Children(func() {
		navigation.Steps(navigation.StepsOptions{
			Label: "Deploy", Orientation: navigation.StepsVertical,
			Items: []navigation.StepItem{
				{Title: "Build", Description: "Compile and bundle"},
				{Title: "Test", Description: "Unit and integration"},
				{Title: "Review", Description: "Checks did not pass", Status: navigation.StepError},
				{Title: "Release", Description: "Publish to production"},
			},
			CurrentFunc: st.verticalStep.Get,
			OnSelect:    st.verticalStep.Set,
		})
	})
}

func sortableCustomBody(st *absorbedDisplayState) {
	formsFieldStack(func() {
		list.SortableList(list.SortableListOptions{
			Label: "Reviewers",
			ItemsFunc: func() []list.SortableItem {
				people := st.people.Get()
				items := make([]list.SortableItem, len(people))
				for i, person := range people {
					items[i] = person
					items[i].Content = func() {
						ui.Row().Style(style.Gap(theme.Space8), style.Align(style.Center), style.MinWidth(0)).Children(func() {
							mygoui.Avatar(mygoui.AvatarOptions{Name: person.Label, Size: mygoui.AvatarSmall})
							mygoui.Typography(person.Label, mygoui.TypographyOptions{
								Type: theme.TypeBodySM, Truncate: true,
							})
						})
					}
				}
				return items
			},
			OnMove: func(from, to int) { st.people.Set(moveSortable(st.people.Peek(), from, to)) },
		})
	})
}

// resizableFrame is the bordered container a panel demo resizes within.
func resizableFrame(label string, height float32, column bool, body func()) {
	c := ui.Current()
	frame := ui.Row()
	if column {
		frame = ui.Column()
	}
	frame.Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Height(theme.Scale(height)),
		style.Overflow(style.Clip),
		style.Radius(func() float32 { return theme.RadiusScale().LG }),
		style.BorderWidth(theme.Hairline),
		style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
		style.Background(func() style.Color { return theme.ColorsFor(c).Background }),
	).Label(label).Children(body)
}

func resizableSideBody(st *absorbedDisplayState) {
	resizableFrame("Collapsible panel demo", 220, false, func() {
		mygoui.ResizablePanel(mygoui.ResizablePanelOptions{
			Label: "Resize sidebar", Size: st.sideWidth, Min: 120, Max: 280,
			Collapsed: st.sideCollapsed,
		}, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.Space12), style.Gap(theme.Space4)).Children(func() {
				for _, name := range [...]string{"Inbox", "Drafts", "Archive"} {
					mygoui.Typography(name, mygoui.TypographyOptions{Type: theme.TypeBodySM, Truncate: true})
				}
			})
		})
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Align(style.Center), style.Justify(style.Center), style.Gap(theme.Space8)).Children(func() {
			ui.DynamicOn(st.sideWidth.Get, func(w float32) {
				formsMutedText(strconv.Itoa(int(w)) + " DIP")
			})
			ui.DynamicOn(st.sideCollapsed.Get, func(collapsed bool) {
				label := "Collapse"
				if collapsed {
					label = "Expand"
				}
				mygoui.Button(mygoui.ButtonOptions{
					Label: label, Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
					OnClick: func() { st.sideCollapsed.Set(!collapsed) },
				}).Style(style.AlignSelf(style.Center))
			})
		})
	})
}

func resizableBottomBody(st *absorbedDisplayState) {
	resizableFrame("Bottom edge demo", 240, true, func() {
		mygoui.ResizablePanel(mygoui.ResizablePanelOptions{
			Label: "Resize editor", Side: mygoui.PanelBottom,
			Size: st.bottomHeight, Min: 56, Max: 180,
		}, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() { formsMutedText("Editor") })
		})
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			formsMutedText("Terminal")
		})
	})
}
