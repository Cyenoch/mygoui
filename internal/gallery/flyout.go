package gallery

import (
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
)

// nativeFlyoutExample opens a popover as a native flyout, which may extend
// beyond the window. The browser build keeps it in the page.
func nativeFlyoutExample(s *State) {
	st := overlaysStateOf(s)
	anchor := mygoui.Button(mygoui.ButtonOptions{
		Label: "Open native flyout", Variant: mygoui.ButtonSecondary,
		OnClick: func() { st.flyoutOpen.Set(!st.flyoutOpen.Peek()) },
	})
	overlay.Popover(anchor, st.flyoutOpen, overlay.PopoverOptions{
		Title: "Workspace", Description: "Project settings",
		Width:     theme.Scale(320),
		Placement: mygoui.Placement{Side: mygoui.SideBottom, Align: mygoui.AlignStart},
		Flyout:    &s.Flyouts,
		Body: func() {
			form.Input(st.flyoutName, form.InputOptions{Label: "Name", Placeholder: "Acme", FullWidth: true})
		},
		Footer: func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Done", Size: theme.ButtonSmall, OnClick: func() { st.flyoutOpen.Set(false) },
			})
		},
	})
}
