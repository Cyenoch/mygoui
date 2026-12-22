package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func commandsPages() []*docPage {
	registry := apiRow{"r", "*action.Registry", "—", "Supplies actions and their current bindings."}
	ids := apiRow{"ids", "[]action.ID", "—", "Sets the display order of visible actions."}
	render := apiRow{"render", "func(ui.Element, ui.Reader[action.ButtonState])", "—", "Style each control and draw its reactive label or shortcut."}
	return []*docPage{
		headlessPage("CommandPalette", "Command Palette", examples.CommandPalette,
			"Search active commands by title, keyword or category and run a result.",
			[]apiRow{
				{"state", "*command.State", "—", "Controls visibility, query, copy and dimensions."},
				registry,
				{"toggle", "action.ID", "—", "Omit the opener from results and let its shortcuts close the panel. Use an empty ID for button-only access."},
				{"view", "headless.CommandPaletteView", "—", "Customize the panel, search bar, headings, rows, list and empty state."},
			},
			"The search field tracks the active result and returns focus to the opener on dismissal.",
			keyRow{"Cmd/Ctrl + Shift + P", "Toggle this example."},
			keyRow{"↑ / ↓", "Move between enabled results."},
			keyRow{"Page Up / Page Down", "Move up to eight results."},
			keyRow{"Enter", "Run the selected command."},
			keyRow{"Esc", "Dismiss the palette."}),
		headlessPage("CommandMenu", "Command Menu", examples.CommandMenu,
			"Build a menu from registry actions and keep selection in sync with the model.",
			[]apiRow{
				{"menu", "*headless.MenuParts", "—", "Supply the menu inside its Popup callback."}, registry, ids, render,
			},
			"Toggle actions expose their checked state to assistive technology.",
			keyRow{"↑ / ↓", "Move between menu items."},
			keyRow{"Enter / Space", "Activate the item."},
			keyRow{"Esc", "Close the menu."}),
		headlessPage("CommandScope", "Command Scope", examples.CommandScope,
			"Enable local commands while editing and remove them on unmount.",
			[]apiRow{
				registry,
				{"scope", "action.Scope", "—", "Names the local scope."},
				{"active", "ui.Reader[bool]", "nil", "Use nil for the entire component lifetime."},
				{"specs", "...action.Spec", "—", "Register copies assigned to this scope."},
			},
			"Expose scope changes through the enabled state of the affected controls.",
			keyRow{"Space", "Toggle editing on the checkbox."},
			keyRow{"Cmd/Ctrl + Shift + N", "Add a note while editing."}),
		headlessPage("KeyboardHint", "Keyboard Hint", examples.KeyboardHint,
			"Show the primary chord according to the registry hint policy.",
			[]apiRow{registry, {"id", "action.ID", "—", "Identifies the action whose shortcut to display."}},
			"Expose the shortcut on the button. The visual hint is hidden from screen readers.",
			keyRow{"Cmd/Ctrl + Shift + I", "Toggle the pin in this example."}),
		headlessPage("ShortcutRecorder", "Shortcut Recorder", examples.ShortcutRecorder,
			"Record a single shortcut, check for conflicts and try the new binding.",
			[]apiRow{
				registry,
				{"id", "action.ID", "—", "Edit the first single-stroke binding on this action."},
				{"label", "string", "—", "Accessible name for the recording field."},
			},
			"Name the action being edited and let the native recorder announce recording and conflicts.",
			keyRow{"Enter / Space", "Start recording."},
			keyRow{"Backspace / Delete", "Clear the binding."},
			keyRow{"Esc", "Cancel recording."}),
		headlessPage("ContextActions", "Context Actions", examples.ContextActions,
			"Share a note action between an inline button and a context menu.",
			[]apiRow{registry, ids, render},
			"Give each action a label and expose the same actions to keyboard users.",
			keyRow{"Shift + F10 / Menu", "Open actions on the note."},
			keyRow{"Enter / Space", "Activate the focused control."}),
		headlessPage("UndoRedo", "Undo and Redo", examples.UndoRedo,
			"Turn a snapshot history into two actions that follow the current undo and redo availability.",
			[]apiRow{
				{"stack", "*history.Stack[T]", "—", "Owns the edit history and current state."},
				{"undoID, redoID", "action.ID", "—", "Distinct action IDs for registration."},
			},
			"Both buttons follow the history cursor. The status announces the current shape count.",
			keyRow{"Cmd/Ctrl + Z", "Undo within the editor."},
			keyRow{"Cmd/Ctrl + Shift + Z", "Redo within the editor."}),
	}
}
