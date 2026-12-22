package gallery

import examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"

func editingPages() []*docPage {
	day := apiRow{"date", "*ui.Signal[time.Time]", "—", "Shares the civil date, clock and location."}
	span := apiRow{"period", "*ui.Signal[ui.DateRange]", "—", "Receives both endpoints on the second pick."}
	tint := apiRow{"color", "*ui.Signal[style.Color]", "—", "Stores the selected RGBA color."}
	label := apiRow{"label", "string", "—", "Names the control for assistive technology."}
	arrows := keyRow{"Arrow keys", "Move one day horizontally or one week vertically."}
	pages := keyRow{"Page Up / Down", "Move one month. Hold Shift to move one year."}
	limits := keyRow{"Home / End", "Move to the first or last day of the month."}
	choose := keyRow{"Enter / Space", "Choose the current day."}
	open := keyRow{"Down / Enter / Space", "Open the picker."}
	cancel := keyRow{"Escape", "Cancel a pending endpoint before dismissing the popup."}
	return []*docPage{
		headlessPage("Calendar", "Calendar", examples.Calendar,
			"Build a localized month grid with optional browse mode.", []apiRow{day, label},
			"Focus the grid for navigation. Each day announces its full date and selection.", arrows, pages, limits, choose),
		headlessPage("RangeCalendar", "Range calendar", examples.RangeCalendar,
			"Preview a range across one to three months and pick either endpoint first.", []apiRow{span, label},
			"Name the date interval. Both endpoints expose their checked state.", arrows, pages, limits, choose, keyRow{"Escape", "Discard the pending endpoint."}),
		headlessPage("DatePicker", "Date picker", examples.DatePicker,
			"Schedule publication on a weekday without changing the clock.", []apiRow{day, label, {"options", "CalendarOptions", "optional", "DisabledDay excludes dates from pointer and keyboard selection."}},
			"The trigger announces the formatted date and regains focus on selection.", open, arrows, pages, limits, choose, keyRow{"Escape", "Dismiss without selecting."}),
		headlessPage("DateRangePicker", "Date range picker", examples.DateRangePicker,
			"Choose two dates or apply a preset in one popup.", []apiRow{span, label},
			"The trigger announces the committed interval while the grid previews edits.", open, arrows, pages, limits, choose, cancel),
		headlessPage("TimePicker", "Time picker", examples.TimePicker,
			"Combine regional time segments with reminder presets.", []apiRow{
				{"clock", "*ui.Signal[time.Time]", "—", "Preserves the date and location when editing time."}, label},
			"MyGo names each stepper using the field label and clock segment.",
			keyRow{"Left / Right", "Move between segments."}, keyRow{"Up / Down", "Step the focused segment."}, keyRow{"Digits", "Set the hour or minute."}),
		headlessPage("ColorPicker", "Color picker", examples.ColorPicker,
			"Compose swatches, hexadecimal input and channel sliders for a layer fill.", []apiRow{tint, label},
			"Give each swatch a color name. Sliders announce channel values.",
			keyRow{"Arrow keys", "Adjust the focused slider. In the color area, move horizontally for saturation or vertically for brightness."},
			keyRow{"Enter / Space", "Apply the focused swatch."}, keyRow{"Tab", "Leave the hex input and restore the last valid color."}),
		headlessPage("ColorWell", "Color well", examples.ColorWell,
			"Edit a badge tint from a compact trigger with a live hex value.", []apiRow{tint, label},
			"The color well exposes its hex value and popup state.", open, keyRow{"Enter", "Finish editing in this example."}, keyRow{"Escape", "Close the popup. Valid edits apply immediately."}),
		headlessPage("ScrubInput", "Scrub input", examples.ScrubInput,
			"Drag a handle or type a precise corner radius.", []apiRow{
				{"value", "*ui.Signal[float64]", "—", "Shares the value between the handle and editor."},
				{"lo, hi", "float64", "—", "Inclusive bounds."}, {"step", "float64", "—", "Positive increment and display precision."}, label,
				{"drag", "ui.ScrubOptions", "—", "Sets axis, pixels per tick, activity signal and end callback."}},
			"The editor exposes the numeric range and increment.", keyRow{"Up / Down", "Change by one step."}, keyRow{"Enter", "Settle the typed value."}),
		headlessPage("InputGroup", "Input group", examples.InputGroup,
			"Group a workspace address with a prefix and reset command.", []apiRow{label},
			"The editor receives the label. Name each adjacent action separately.",
			keyRow{"Tab", "Move between the editor and action."}, keyRow{"Enter / Space", "Run the focused action."}),
		headlessPage("InlineEdit", "Inline edit", examples.InlineEdit,
			"Rename a layer in place with a separate draft and configurable blur behavior.", []apiRow{
				{"value", "*ui.Signal[string]", "—", "Receives successful commits."},
				{"options", "headless.InlineEditOptions", "—", "Sets Label, Placeholder, BlurAction, Validate, OnCommit and Phase."}},
			"The editor reports failed validation as invalid. Bind Error to a visible message.",
			keyRow{"Enter / Space / F2", "Start editing."}, keyRow{"Enter", "Validate and save."}, keyRow{"Escape", "Discard the draft."}, keyRow{"Tab", "Commit on blur by default. This example cancels on blur."}),
	}
}
