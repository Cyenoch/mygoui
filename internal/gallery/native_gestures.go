package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func gesturesPages() []*docPage {
	return []*docPage{
		headlessPage("SwipeActions", "Swipe Actions", examples.SwipeActions,
			"Swipe left to archive a message or right to toggle its flag.",
			[]apiRow{
				{"open", "*ui.Signal[headless.SwipeDirection]", "—", "Use SwipeLeft or SwipeRight to reveal actions and zero to close."},
				{"label", "string", "—", "Names the row button."},
				{"options", "headless.SwipeActionsOptions", "—", "Left and Right hold actions for each swipe direction. Width defaults to 80 DIPs per action."},
				{"face", "func(ui.Element)", "—", "Style the sliding button and add noninteractive content."},
			}, "The row reports its expanded state. Give each action a label and a visible focus style.",
			keyRow{"Left / Right", "Reveal actions in the swipe direction or close the open row."},
			keyRow{"Enter / Space", "Toggle the row or run the focused action."},
			keyRow{"Tab", "Move to a revealed action."}, keyRow{"Escape", "Close actions and focus the row."}),
		headlessPage("LongPress", "Long Press", examples.LongPress,
			"Tap to change read status or hold to pin a message.",
			[]apiRow{
				{"label", "string", "—", "Names the primary action."},
				{"tap", "func()", "—", "Runs on activation without a hold."},
				{"hold", "func()", "—", "Runs after the system touch delay or a half-second mouse or pen hold."},
			}, "Describe the secondary action and its shortcut on the button.",
			keyRow{"Enter / Space", "Activate the button."}, keyRow{"Shift+F10 / Menu", "Run the hold action."}),
		headlessPage("PullToRefresh", "Pull to Refresh", examples.PullToRefresh,
			"Pull down at the top of the inbox or use the refresh button.",
			[]apiRow{
				{"view", "ui.Element", "—", "Scroll container that hosts the native pull indicator."},
				{"refreshing", "*ui.Signal[bool]", "—", "Blocks overlapping requests. Clear when the update finishes."},
				{"refresh", "func()", "—", "Start the update. Bind the returned request to a button."},
			}, "The viewport exposes its busy state. Provide a refresh button for pointer and keyboard users.",
			keyRow{"F5", "Refresh while focus is inside the viewport."}, keyRow{"Enter / Space", "Activate the refresh button."}),
		headlessPage("PanZoom", "Pan and Zoom", examples.PanZoom,
			"Pinch or double-click to zoom, then drag to pan.",
			[]apiRow{
				{"label", "string", "—", "Names the image."},
				{"z", "*ui.Signal[mobile.Zoom]", "—", "Shares scale, position and rotation with other controls."},
				{"options", "mobile.ZoomOptions", "—", "Min and Max default to 1 and 4. DoubleTap defaults to 2. Rotate enables two-finger rotation."},
				{"content", "func()", "—", "Build the content inside the clipped viewport."},
			}, "The focusable image exposes its zoom percentage.",
			keyRow{"+ / = / −", "Zoom in or out around the center."}, keyRow{"Arrows", "Pan by 32 DIPs."}, keyRow{"0", "Reset zoom, pan and rotation."}),
		headlessPage("DropZone", "Drop Zone", examples.DropZone,
			"Drag a message over a folder. Hold near the list edge to scroll to more folders.",
			[]apiRow{
				{"target", "ui.Element", "—", "Receives values of type T. Use the returned hover binding for feedback."},
				{"accept", "func(T) bool", "—", "Pass nil to accept every value of type T."},
				{"receive", "func(T, ui.Point)", "—", "Receives the dropped value and its window position."},
			}, "Make each destination a named button that performs the same move.",
			keyRow{"Tab", "Focus a destination."}, keyRow{"Enter / Space", "Move the message to the focused folder."}, keyRow{"Escape", "Cancel an in-app drag."}),
	}
}
