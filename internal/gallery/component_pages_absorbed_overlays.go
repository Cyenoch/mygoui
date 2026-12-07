package gallery

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// absorbedOverlaysState is the caller-owned state behind the floating and
// image viewer demos. Every open flag starts false.
type absorbedOverlaysState struct {
	ready bool

	panelOpen *ui.Signal[bool]
	panelPos  *ui.Signal[ui.Point]
	notes     *ui.Signal[int]

	sheetOpen   *ui.Signal[bool]
	sheetHeight *ui.Signal[float32]

	viewerOpen  *ui.Signal[bool]
	viewerIndex *ui.Signal[int]
}

func absorbedOverlaysStateOf(s *State) *absorbedOverlaysState {
	st := StateOf[absorbedOverlaysState](s, "absorbed-overlays")
	if !st.ready {
		st.ready = true
		st.panelOpen = ui.NewSignal(false)
		st.panelPos = ui.NewSignal(ui.Point{X: 320, Y: 220})
		st.notes = ui.NewSignal(0)
		st.sheetOpen = ui.NewSignal(false)
		st.sheetHeight = ui.NewSignal[float32](180)
		st.viewerOpen = ui.NewSignal(false)
		st.viewerIndex = ui.NewSignal(0)
	}
	return st
}

func absorbedOverlaysDemo(body func(st *absorbedOverlaysState)) func(*State) {
	return func(s *State) { body(absorbedOverlaysStateOf(s)) }
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "floatingpanel", Title: "FloatingPanel", Group: "Overlays", Order: 90,
		Description: "A non-modal panel dragged by its title bar within the window.",
		Examples: []ComponentExample{
			{Title: "Draggable", Demo: absorbedOverlaysDemo(floatingPanelBody)},
		},
		Code: `overlay.FloatingPanel(open, overlay.FloatingPanelOptions{
    Title:    "Inspector",
    Position: position,
    Width:    280,
    Body: func() {
        mygoui.Paragraph("The page behind stays usable.", true)
    },
    OnDismiss: save,
})`,
		Params: []ComponentParam{
			{"Title", "string", "\"\"", "Title bar text and accessible name."},
			{"Body", "func()", "nil", "Scrolling content."},
			{"Position", "*ui.Point", "nil", "Caller-owned top-left corner in window DIPs; nil opens top right."},
			{"Width", "float32", "320", "Panel width in DIPs."},
			{"HideClose", "bool", "false", "Leaves out the close button."},
			{"OnDismiss", "func()", "nil", "Runs when the close button or Escape closes it."},
		},
		Tokens: []string{"Popover", "PopoverForeground", "Border"},
	})

	RegisterComponent(ComponentPage{
		ID: "floatingsheet", Title: "FloatingSheet", Group: "Overlays", Order: 100,
		Description: "A non-modal sheet rising from the bottom of its container.",
		Examples: []ComponentExample{
			{Title: "Resizable", Description: "The handle drags or takes the Up and Down arrows.",
				Demo: absorbedOverlaysDemo(floatingSheetBody)},
		},
		Code: `ui.Column().Style(style.Width(style.Fill), style.Height(320)).Children(func() {
    mygoui.Button(mygoui.ButtonOptions{
        Label: "Details", OnClick: func() { open.Set(true) },
    })
    // Built last, the sheet covers the content it floats over.
    overlay.FloatingSheet(open, overlay.FloatingSheetOptions{
        Title:     "Details",
        Height:    height,
        MinHeight: 120,
        Body: func() {
            mygoui.Paragraph("Drag the handle to resize.", true)
        },
    })
})`,
		Params: []ComponentParam{
			{"Title", "string", "\"\"", "Header text and accessible name."},
			{"Body", "func()", "nil", "Scrolling content."},
			{"Height", "*float32", "nil", "Caller-owned height; nil keeps it in the sheet."},
			{"MinHeight", "float32", "160", "Smallest height in DIPs."},
			{"MaxHeight", "float32", "80% of container", "Largest height in DIPs."},
			{"HideHandle", "bool", "false", "Fixes the height."},
			{"HideClose", "bool", "false", "Leaves out the close button."},
			{"OnDismiss", "func()", "nil", "Runs when the close button or Escape closes it."},
		},
		Tokens: []string{"Popover", "PopoverForeground", "Border", "Ring"},
	})

	RegisterComponent(ComponentPage{
		ID: "imageviewer", Title: "ImageViewer", Group: "Viewers", Order: 110,
		Description: "A modal preview that zooms, pans and steps through images.",
		Examples: []ComponentExample{
			{Title: "Gallery", Demo: func(s *State) { imageViewerBody(s, absorbedOverlaysStateOf(s)) }},
		},
		Code: `mygoui.Image(mygoui.ImageOptions{
    Source: photos[0].Source, Label: "Open preview", Width: 160,
    OnClick: func() { index.Set(0); open.Set(true) },
})
overlay.ImageViewer(open, overlay.ImageViewerOptions{
    Images: photos,
    Index:  index,
})`,
		Params: []ComponentParam{
			{"Images", "[]overlay.ImageViewerItem", "nil", "Already-decoded Source and accessible Label of each image."},
			{"Index", "*int", "nil", "Caller-owned image shown; nil keeps it in the viewer."},
			{"OnDismiss", "func()", "nil", "Runs when Escape, the close button or an outside press closes it."},
		},
		Tokens: []string{"Backdrop", "Popover", "PopoverForeground", "Border", "MutedForeground"},
	})
}

func floatingPanelBody(st *absorbedOverlaysState) {
	ui.DynamicOn(st.panelOpen.Get, func(open bool) {
		label := "Open panel"
		if open {
			label = "Close panel"
		}
		mygoui.Button(mygoui.ButtonOptions{
			Label: label, Variant: mygoui.ButtonOutline,
			OnClick: func() { st.panelOpen.Set(!open) },
		}).Style(style.AlignSelf(style.Center))
	})
	overlay.FloatingPanel(st.panelOpen, overlay.FloatingPanelOptions{
		Title: "Inspector", Position: st.panelPos, Width: 280,
		Body: func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space12), style.Align(style.Start)).Children(func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Add note", Size: theme.ButtonSmall, OnClick: func() {
						st.notes.Update(func(n int) int { return n + 1 })
					},
				})
				ui.For(func() []int {
					n := st.notes.Get()
					out := make([]int, n)
					for i := range n {
						out[i] = i
					}
					return out
				}, func(i int) int { return i }, func(_ int) {
					formsMutedText("Note")
				})
			})
		},
	})
}

func floatingSheetBody(st *absorbedOverlaysState) {
	c := ui.Current()
	ui.Column().Style(
		style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(520)), style.Height(theme.Scale(320)),
		style.Overflow(style.Clip),
		style.Radius(func() float32 { return theme.RadiusScale().LG }),
		style.BorderWidth(theme.Hairline),
		style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
		style.Background(func() style.Color { return theme.ColorsFor(c).Background }),
	).Label("Floating sheet container").Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(theme.Space24)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Open sheet", Variant: mygoui.ButtonOutline,
				DisabledFunc: st.sheetOpen.Get, OnClick: func() { st.sheetOpen.Set(true) },
			}).Style(style.AlignSelf(style.Center))
		})
		overlay.FloatingSheet(st.sheetOpen, overlay.FloatingSheetOptions{
			Title: "Details", Height: st.sheetHeight, MinHeight: 120,
			Body: func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space8)).Children(func() {
					for _, line := range [...]string{"Created today", "Edited by Ada", "Shared with 3 people"} {
						formsMutedText(line)
					}
				})
			},
		})
	})
}

func imageViewerBody(s *State, st *absorbedOverlaysState) {
	pictures := demoPictures(s)
	images := make([]overlay.ImageViewerItem, len(pictures))
	ui.Row().Style(style.Wrap(true), style.Gap(theme.Space12), style.Justify(style.Center)).Children(func() {
		for i, p := range pictures {
			images[i] = overlay.ImageViewerItem{Source: p.Source, Label: p.Label}
			mygoui.Image(mygoui.ImageOptions{
				Source: p.Source, Label: "Preview " + p.Label, Width: theme.Scale(120), AspectRatio: 4.0 / 3,
				OnClick: func() {
					st.viewerIndex.Set(i)
					st.viewerOpen.Set(true)
				},
			}).Key(i)
		}
	})
	overlay.ImageViewer(st.viewerOpen, overlay.ImageViewerOptions{Images: images, Index: st.viewerIndex})
}
