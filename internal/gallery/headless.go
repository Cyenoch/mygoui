package gallery

import (
	"embed"
	"strings"

	examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"
)

//go:embed headlessexamples/*.go uiarcexamples/*.go
var exampleSources embed.FS

// compiledExample keeps the visible source and the interactive preview together.
func compiledExample(directory, name, title string, view func()) exampleSpec {
	filename := strings.ToLower(name) + ".go"
	source, err := exampleSources.ReadFile(directory + "/" + filename)
	if err != nil {
		panic(err)
	}
	return exampleSpec{Title: title, Filename: filename, Code: string(source), Preview: func(int) { view() }}
}

func headlessPage(name, title string, view func(), summary string, parameters []apiRow, a11y string, keys ...keyRow) *docPage {
	ex := compiledExample("headlessexamples", name, title, view)
	switch name {
	case "DatePicker", "DateRangePicker", "RangeCalendar":
		// Include the shared renderer in the code shown and copied by the Gallery.
		source, err := exampleSources.ReadFile("headlessexamples/calendar.go")
		if err != nil {
			panic(err)
		}
		const signature = "func calendarMonth("
		_, body, ok := strings.Cut(string(source), signature)
		if !ok {
			panic("missing calendarMonth example")
		}
		ex.Code += "\n" + signature + body
	}
	return &docPage{
		ID: "Headless" + name, Title: title, Summary: summary, Filename: ex.Filename,
		Preview: ex.Preview, Code: ex.Code,
		API: parameters, Accessibility: []string{a11y}, Keyboard: keys, Related: styledExamples(name),
	}
}

// Most primitives share a name with their styled example. Some map to
// several controls or share a single page with related parts.
func styledExamples(name string) []string {
	switch name {
	case "Workspace", "NavigationSplitView", "Inspector":
		return []string{"Scaffold", "SplitPane"}
	case "ResizableGroup":
		return []string{"SplitPane"}
	case "NavigationStack":
		return []string{"Breadcrumb", "Scaffold"}
	case "VirtualGrid", "BoxSelect":
		return []string{"VirtualList", "TreeView"}
	case "DataGrid":
		return []string{"DataTable", "TreeTable"}
	case "CommandMenu", "CommandScope", "ContextActions", "UndoRedo":
		return []string{"CommandPalette", "Menu"}
	case "KeyboardHint":
		return []string{"Kbd", "ShortcutRecorder"}
	case "SearchTokens":
		return []string{"TagInput", "SearchInput"}
	case "FindBar":
		return []string{"SearchInput"}
	case "InputGroup":
		return []string{"FormAndField"}
	case "SwipeActions", "PullToRefresh":
		return []string{"VirtualList"}
	case "LongPress":
		return []string{"ContextMenu"}
	case "PanZoom":
		return []string{"ImageCompare"}
	case "DropZone":
		return []string{"FileDropzone"}
	case "TaskCenter":
		return []string{"NotificationCenter", "ProgressAndMeter"}
	case "ActionSheet", "BottomSheet":
		return []string{"Sheet"}
	case "FloatingPanel":
		return []string{"Dialog", "Flyout"}
	case "QuickPreview":
		return []string{"Dialog", "VirtualList"}
	case "NewMotionGroup":
		return []string{"TextReveal", "TextMorph"}
	case "Input":
		return []string{"TextInput", "SearchInput"}
	case "Field", "Form":
		return []string{"BoundForm", "FormAndField"}
	case "Fieldset":
		return []string{"FormAndField"}
	case "NumberField":
		return []string{"NumberInput", "ScrubInput"}
	case "OTPField":
		return []string{"OTPInput"}
	case "PasswordField":
		return []string{"PasswordInput"}
	case "PreviewCard":
		return []string{"HoverCard"}
	case "Meter", "Progress":
		return []string{"ProgressAndMeter"}
	case "Toast":
		return []string{"ToastStack"}
	case "Toolbar":
		return []string{"ToolbarAndStatusBar"}
	case "Select":
		return []string{"Select", "MultiSelect"}
	case "ToggleGroup":
		return []string{"ToggleGroup", "ChipGroup"}
	case "Drawer":
		return []string{"Drawer", "Sheet"}
	default:
		return []string{name}
	}
}

func headlessCategories() []*categorySpec {
	return []*categorySpec{
		{ID: "headless-controls", Title: "Controls", Open: true, Pages: []*docPage{
			headlessPage("Button", "Button", examples.Button,
				"Style a single action and respond to activation with OnClick.",
				[]apiRow{
					{"label", "ui.StringValue", "—", "Names the button and follows reactive text."},
				},
				"Give icon-only buttons an action name.", keyRow{"Enter / Space", "Run the action."}),
			headlessPage("Checkbox", "Checkbox", examples.Checkbox,
				"Bind a custom check mark to a boolean signal.",
				[]apiRow{
					{"checked", "*ui.Signal[bool]", "—", "Tracks the checked state."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Use TriStateCheckbox to announce a mixed selection.", keyRow{"Space", "Toggle the check mark."}),
			headlessPage("CheckboxGroup", "Checkbox Group", examples.CheckboxGroup,
				"Select individual items or change all visible items together.",
				[]apiRow{
					{"model", "*selection.Model[K]", "—", "Tracks selected keys in the visible list."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Parent reports a mixed state for partial selection.", keyRow{"Space", "Toggle the focused checkbox."}),
			headlessPage("Switch", "Switch", examples.Switch,
				"Turn a setting on or off with a custom track and thumb.",
				[]apiRow{
					{"on", "*ui.Signal[bool]", "—", "Drives the switch state."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Keep the name stable as the value changes.", keyRow{"Space", "Change the setting."}),
			headlessPage("Toggle", "Toggle", examples.Toggle,
				"Keep a button pressed until the next activation.",
				[]apiRow{
					{"on", "*ui.Signal[bool]", "—", "Tracks whether the button is pressed."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Use a stable label so the pressed state carries the change.", keyRow{"Space", "Change the pressed state."}),
			headlessPage("ToggleGroup", "Toggle Group", examples.ToggleGroup,
				"Combine related toggles with one keyboard entry point.",
				[]apiRow{
					{"axis", "ui.Orientation", "—", "Sets the navigation direction."},
					{"model", "ToggleSelection[K]", "—", "Use a selection model or independent ToggleSignals."},
					{"opts", "...ToggleGroupOptions", "optional", "Set NoLoop to stop at the first and last items."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Give the group a name describing the choice.", keyRow{"Arrow keys", "Move focus between toggles."}),
			headlessPage("RadioGroup", "Radio Group", examples.RadioGroup,
				"Choose one value from a named set of options.",
				[]apiRow{
					{"value", "*ui.Signal[K]", "—", "Stores the selected key."},
					{"children", "func(func(K, string) ui.Element)", "—", "Build each item with its key and accessible name."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Name each item as well as the group.", keyRow{"Arrow keys", "Move and select an option."}),
			headlessPage("Slider", "Slider", examples.Slider,
				"Drag a thumb along a track to adjust a numeric value.",
				[]apiRow{
					{"value", "*ui.Signal[float64]", "—", "Tracks the current value."},
					{"label", "string", "—", "Provides the accessible name."},
					{"opts", "...SliderOptions", "optional", "Set the range, step, orientation and commit handler."},
				},
				"Include the unit in the label or value text.", keyRow{"Arrow keys", "Adjust the value."}),
			headlessPage("Toolbar", "Toolbar", examples.Toolbar,
				"Group actions and toggles into a keyboard-navigable row.",
				[]apiRow{
					{"label", "string", "—", "Names the toolbar."},
					{"opts", "...ToolbarOptions", "optional", "Set orientation, wrapping and disabled state."},
				},
				"Name individual tools by the action they perform.", keyRow{"Arrow keys", "Move between tools."}),
		}},
		{ID: "headless-inputs", Title: "Inputs & Forms", Open: true, Pages: []*docPage{
			headlessPage("Input", "Input", examples.Input,
				"Edit a single line of text using a native editor.",
				[]apiRow{
					{"value", "*ui.Signal[string]", "—", "Receives text edits."},
				},
				"Use a label that remains available after typing.", keyRow{"Left / Right", "Move the caret."}),
			headlessPage("Field", "Field", examples.Field,
				"Connect a label, editor and validation feedback.",
				[]apiRow{
					{"model", "*form.Field[T]", "—", "Provides value and validation state."},
				},
				"Register the editor with Control to associate the field label."),
			headlessPage("Fieldset", "Fieldset", examples.Fieldset,
				"Give related fields a shared legend.",
				[]apiRow{
					{"legend", "string", "—", "Names the collection."},
				},
				"Label each field independently of the legend."),
			headlessPage("Form", "Form", examples.Form,
				"Validate a group of fields and handle submission.",
				[]apiRow{
					{"model", "*form.Form", "—", "Coordinates validation and submission."},
					{"prepare", "func() func(context.Context) error", "—", "Capture values for submission or pass nil for validation alone."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Provide readable feedback for errors and successful submission.", keyRow{"Enter", "Submit from the example editor."}),
			headlessPage("NumberField", "Number Field", examples.NumberField,
				"Edit a bounded number with stepper buttons.",
				[]apiRow{
					{"step", "float64", "—", "Sets the adjustment increment."},
					{"value", "*ui.Signal[float64]", "—", "Stores the committed number."},
					{"lo, hi", "float64", "—", "Set the lower and upper bounds."},
					{"opts", "...NumberFieldOptions", "optional", "Configure stepping, snapping and wheel input."},
				},
				"Give the editor a label describing the quantity.", keyRow{"Up / Down", "Change the number by one step."}),
			headlessPage("OTPField", "OTP Field", examples.OTPField,
				"Enter or paste a code into a row of linked inputs.",
				[]apiRow{
					{"length", "int", "—", "Sets the number of input slots."},
					{"value", "*ui.Signal[string]", "—", "Combines the characters in all slots."},
					{"opts", "...OTPFieldOptions", "optional", "Set validation, normalization and completion handling."},
				},
				"Each slot announces its position in the code.", keyRow{"Backspace", "Delete a digit."}),
			headlessPage("PasswordField", "Password Field", examples.PasswordField,
				"Reveal or mask a password with a linked toggle.",
				[]apiRow{
					{"revealed", "*ui.Signal[bool]", "—", "Controls visibility. Pass nil for local state."},
					{"value", "*ui.Signal[string]", "—", "Stores the password text."},
					{"opts", "...PasswordFieldOptions", "optional", "Use NewPassword for a new credential."},
				},
				"Name the reveal action and label the password editor separately.", keyRow{"Space", "Activate the focused reveal toggle."}),
		}},
		{ID: "headless-pickers", Title: "Pickers", Open: true, Pages: []*docPage{
			headlessPage("Select", "Select", examples.Select,
				"Open a list and choose a value without editing text.",
				[]apiRow{
					{"selected", "*ui.Signal[T]", "—", "Stores the chosen item."},
					{"open", "*ui.Signal[bool]", "—", "Tracks popup visibility."},
				},
				"Associate the trigger with a visible label.", keyRow{"Escape", "Close the list."}),
			headlessPage("Listbox", "Listbox", examples.Listbox,
				"Navigate a persistent list of selectable options.",
				[]apiRow{
					{"model", "*selection.Model[K]", "—", "Tracks selection across visible keys."},
					{"opts", "...ListboxOptions", "optional", "Set orientation, typeahead and selection behavior."},
				},
				"Name the list and give each option a readable label.", keyRow{"Up / Down", "Move the highlight."}),
			headlessPage("Combobox", "Combobox", examples.Combobox,
				"Filter choices while keeping the query separate from the selected value.",
				[]apiRow{
					{"selected", "*ui.Signal[T]", "—", "Stores the committed choice."},
					{"query", "*ui.Signal[string]", "—", "Holds editable text. Pass nil for local state."},
					{"open", "*ui.Signal[bool]", "—", "Tracks popup visibility."},
					{"opts", "...ComboboxOptions[T]", "optional", "Configure filtering, highlighting and label formatting."},
				},
				"Label the editor and provide text for each match.", keyRow{"Enter", "Accept the highlighted option."}),
			headlessPage("Autocomplete", "Autocomplete", examples.Autocomplete,
				"Suggest completions while allowing free text.",
				[]apiRow{
					{"value", "*ui.Signal[string]", "—", "Stores editable text."},
					{"open", "*ui.Signal[bool]", "—", "Tracks popup visibility."},
					{"opts", "...AutocompleteOptions[T]", "optional", "Configure suggestion mode, filtering and highlighting."},
				},
				"Keep the editor label available when suggestions close.", keyRow{"Escape", "Dismiss suggestions."}),
		}},
		{ID: "headless-disclosure", Title: "Disclosure & Navigation", Open: true, Pages: []*docPage{
			headlessPage("Accordion", "Accordion", examples.Accordion,
				"Expand related sections using a shared selection model.",
				[]apiRow{
					{"open", "ToggleSelection[K]", "—", "A selection model or independent ToggleSignals controls expansion."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Use a descriptive trigger for every section.", keyRow{"Home / End", "Focus the first or last trigger."}),
			headlessPage("Collapsible", "Collapsible", examples.Collapsible,
				"Show a panel only while its trigger is expanded.",
				[]apiRow{
					{"open", "*ui.Signal[bool]", "—", "Controls the panel lifetime."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"The trigger announces its expanded state.", keyRow{"Space", "Toggle the panel."}),
			headlessPage("Tabs", "Tabs", examples.Tabs,
				"Switch panels while preserving their local state.",
				[]apiRow{
					{"selected", "*ui.Signal[int]", "—", "Stores the zero-based tab index."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Pair each panel with its matching tab.", keyRow{"Left / Right", "Select the adjacent tab."}),
			headlessPage("NavigationMenu", "Navigation Menu", examples.NavigationMenu,
				"Combine direct links with grouped navigation panels.",
				[]apiRow{
					{"active", "*ui.Signal[K]", "—", "Identifies the active entry."},
					{"label", "string", "—", "Provides the accessible name."},
					{"opts", "...NavigationMenuOptions", "optional", "Set orientation and open or close delays."},
				},
				"Name the navigation region by destination or purpose.", keyRow{"Escape", "Dismiss the open panel."}),
		}},
		{ID: "headless-overlays", Title: "Overlays & Menus", Open: true, Pages: []*docPage{
			headlessPage("Dialog", "Dialog", examples.Dialog,
				"Open a modal surface with a backdrop and focus management.",
				[]apiRow{
					{"open", "*ui.Signal[bool]", "—", "Controls dialog visibility."},
					{"options", "...DialogOptions", "optional", "Configure modality and dismissal."},
				},
				"Use Title and Description to identify the dialog.", keyRow{"Escape", "Dismiss the dialog."}),
			headlessPage("AlertDialog", "Alert Dialog", examples.AlertDialog,
				"Ask for an explicit decision before a consequential action.",
				[]apiRow{
					{"open", "*ui.Signal[bool]", "—", "Controls the confirmation prompt."},
					{"options", "...AlertDialogOptions", "optional", "Configure Escape dismissal and change handling."},
				},
				"Name the consequence and provide a clear cancel action.", keyRow{"Tab", "Move between actions."}),
			headlessPage("Drawer", "Drawer", examples.Drawer,
				"Present a dismissible panel at the edge of the window.",
				[]apiRow{
					{"open", "*ui.Signal[bool]", "—", "Controls drawer visibility."},
					{"options", "...DrawerOptions", "optional", "Configure swipe direction and snap points."},
				},
				"Provide a close button alongside any swipe gesture.", keyRow{"Escape", "Dismiss the drawer."}),
			headlessPage("Popover", "Popover", examples.Popover,
				"Compare default, spring and instant transitions on an anchored panel.",
				[]apiRow{
					{"open", "*ui.Signal[bool]", "—", "Controls panel visibility."},
					{"options", "...PopoverOptions", "optional", "Set placement, modality and hover delays."},
				},
				"Give the trigger a name describing the panel.", keyRow{"Escape", "Dismiss the panel."}),
			headlessPage("PreviewCard", "Preview Card", examples.PreviewCard,
				"Show a short preview beside an existing element.",
				[]apiRow{
					{"trigger", "ui.Element", "—", "Anchors the preview."},
					{"fn", "func(ui.Element)", "—", "Build the preview panel."},
					{"options", "...PreviewCardOptions", "optional", "Control visibility, placement and hover delays."},
				},
				"Keep essential details available on the trigger.", keyRow{"Enter", "Toggle the example preview."}),
			headlessPage("Tooltip", "Tooltip", examples.Tooltip,
				"Attach a short hint to a named control.",
				[]apiRow{
					{"text", "ui.StringValue", "—", "Provides the hint."},
					{"anchor", "ui.Element", "—", "Identifies the control that owns the hint."},
					{"fn", "func(ui.Element)", "—", "Build the tooltip content."},
					{"options", "...TooltipOptions", "optional", "Set delay, visibility or pointer tracking."},
				},
				"Keep the action understandable without the hint."),
			headlessPage("Toast", "Toast", examples.Toast,
				"Stack notifications and expand them with hover or keyboard focus.",
				[]apiRow{
					{"opts", "ToastDeckOptions", "—", "Set the anchor edge, visible count, peek and gap."},
					{"viewport", "func(ui.Element)", "—", "Set the width and horizontal position."},
					{"render", "func(*ToastDeckItem)", "—", "Draw the card using Depth and Tucked."},
				},
				"Keep the title concise and expose essential outcomes elsewhere.", keyRow{"F6", "Focus the newest toast."}, keyRow{"Escape", "Dismiss the focused toast."}),
			headlessPage("Menu", "Menu", examples.Menu,
				"Present commands or mutually exclusive choices in a popup.",
				[]apiRow{
					{"label", "string", "—", "Names the menu trigger."},
					{"open", "*ui.Signal[bool]", "—", "Tracks popup visibility."},
					{"opts", "...MenuOptions", "optional", "Choose whether Escape closes the parent menu."},
				},
				"Use radio items for mutually exclusive choices.", keyRow{"Up / Down", "Move between menu items."}),
			headlessPage("ContextMenu", "Context Menu", examples.ContextMenu,
				"Attach contextual actions to a target element.",
				[]apiRow{
					{"target", "ui.Element", "—", "Receives the context request."},
					{"open", "*ui.Signal[bool]", "—", "Tracks popup visibility."},
					{"opts", "...MenuOptions", "optional", "Configure parent menu dismissal."},
				},
				"Offer the same actions through a focusable button.", keyRow{"Escape", "Close the menu."}),
			headlessPage("Menubar", "Menubar", examples.Menubar,
				"Navigate several command menus in one row.",
				[]apiRow{
					{"label", "string", "—", "Names the menu bar."},
					{"opts", "...MenubarOptions", "optional", "Set orientation, wrapping and disabled state."},
				},
				"Use distinct names for top-level menus.", keyRow{"Left / Right", "Move between menus."}),
		}},
		{ID: "headless-display", Title: "Display", Open: true, Pages: []*docPage{
			headlessPage("Avatar", "Avatar", examples.Avatar,
				"Display an image or initials based on loading state.",
				[]apiRow{
					{"status", "*ui.Signal[ImageStatus]", "—", "Receives image load updates from the application."},
					{"label", "string", "—", "Provides the accessible name."},
				},
				"Label the person once and hide decorative initials."),
			headlessPage("Meter", "Meter", examples.Meter,
				"Show a measured quantity within a known range.",
				[]apiRow{
					{"value", "ui.Reader[float64]", "—", "Supplies the measurement."},
					{"label", "string", "—", "Provides the accessible name."},
					{"opts", "...MeterOptions", "optional", "Define the range and format visible and accessible values."},
				},
				"Include units when formatting the measurement."),
			headlessPage("Progress", "Progress", examples.Progress,
				"Report completion of an ongoing task.",
				[]apiRow{
					{"value", "ui.Reader[float64]", "—", "Supplies the current progress."},
					{"label", "string", "—", "Provides the accessible name."},
					{"opts", "...ProgressOptions", "optional", "Define the range and format progress text."},
				},
				"Name the task independently of its percentage."),
			headlessPage("ScrollArea", "Scroll Area", examples.ScrollArea,
				"Compose a viewport, scrollable content and draggable scrollbar.",
				[]apiRow{
					{"state", "*ui.ScrollState", "—", "Shares offsets between the viewport and scrollbar."},
					{"opts", "...ScrollAreaOptions", "optional", "Set scroll axes, fade depth, overflow thresholds and native scrollbars."},
				},
				"Keep interactive content keyboard reachable."),
			headlessPage("Separator", "Separator", examples.Separator,
				"Divide related content with a custom horizontal or vertical rule.",
				[]apiRow{
					{"orientation", "ui.Orientation", "Horizontal", "Sets the separator axis."},
				},
				"Use headings when each section also needs a name."),
		}},
		{ID: "headless-workspace", Title: "Workspace", Pages: append(workspacePages(), nativeNavigationPages()...)},
		{ID: "headless-collections", Title: "Collections", Pages: append(collectionsPages(), gridPages()...)},
		{ID: "headless-commands", Title: "Commands & Search", Pages: append(commandsPages(), searchPages()...)},
		{ID: "headless-gestures", Title: "Gestures & Drop", Pages: gesturesPages()},
		{ID: "headless-editing", Title: "Editing & Pickers", Pages: editingPages()},
		{ID: "headless-panels", Title: "Panels & Activity", Pages: append(panelPages(), activityPages()...)},
		{ID: "headless-motion", Title: "Motion", Pages: motionPages()},
	}
}
