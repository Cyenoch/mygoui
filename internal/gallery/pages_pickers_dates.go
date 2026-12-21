package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	styled "github.com/Cyenoch/mygoui/internal/gallery/uiarcexamples"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pickersPages() []*docPage {
	regions := []string{"us-east-1 (N. Virginia)", "us-west-2 (Oregon)", "eu-west-1 (Ireland)", "ap-northeast-1 (Tokyo)", "ap-southeast-1 (Singapore)"}
	people := []string{"Nathan", "Daniel", "Olivia", "Marcus", "Chloe", "Ava"}
	tags := []string{"Design", "Platform", "Security", "Performance", "Mobile", "Web"}

	return []*docPage{
		{
			ID:       "Select",
			Title:    "Select",
			Summary:  "Clean dropdown trigger with 180° rotating chevron, SurfaceRaised floating menu, and right-aligned checkmarks without weight shifts.",
			Keywords: "select dropdown menu picker option",
			Code: `region := ui.NewSignal("us-east-1 (N. Virginia)")
kit.Select(region, []string{
	"us-east-1 (N. Virginia)",
	"us-west-2 (Oregon)",
	"eu-west-1 (Ireland)",
}, kit.SelectOptions{
	Label:       "Deployment region",
	Placeholder: "Choose a region",
})`,
			WhenToUse: []string{
				"Choose one option from a bounded list of 5 or more items.",
			},
			WhenNotToUse: []string{
				"Use RadioGroup or SegmentedControl when fewer than 5 items fit side-by-side.",
				"Use Combobox when users need live substring filtering.",
			},
			API: []apiRow{
				{"selected", "*ui.Signal[string]", "", "Currently chosen value"},
				{"values", "ui.ListValue[string]", "", "Static slice or reactive list of options"},
				{"Name", "func(string) string", "", "Optional display formatter for stored values"},
				{"Trigger / Item", "Override", "", "Customize trigger or row leading/trailing slots"},
			},
			Keyboard: []keyRow{
				{"Enter / Space / ↓", "Open the dropdown menu"},
				{"↑ / ↓", "Move highlight across items"},
				{"Enter", "Select highlighted item and close"},
				{"Escape", "Dismiss menu without changing selection"},
			},
			Preview: func(_ int) {
				selected := ui.NewSignal(regions[0])
				demoRow(func() {
					kit.Select(selected, regions, kit.SelectOptions{
						Label:       "Region",
						Placeholder: "Select region",
						Trigger:     kit.Override{Style: []s.Attr{s.Width(240)}},
					})
					ui.Text(func() string { return "Active: " + selected.Get() }).
						BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
			Variants: func(_ int) {
				demoPanel("With custom Name formatter & placeholder", func() {
					env := ui.NewSignal("")
					kit.Select(env, []string{"prod", "staging", "dev"}, kit.SelectOptions{
						Label:       "Environment",
						Placeholder: "Pick environment...",
						Name: func(v string) string {
							switch v {
							case "prod":
								return "Production (locked)"
							case "staging":
								return "Staging cluster"
							case "dev":
								return "Development sandbox"
							default:
								return v
							}
						},
					})
				})
			},
		},
		{
			ID:       "MultiSelect",
			Title:    "Multi-select",
			Summary:  "Multi-value picker displaying inline removable chips, +N overflow pill, clear button, and checkmark menu rows.",
			Keywords: "multi select chips tags dropdown picker",
			Code: `owners := ui.NewSignal([]string{"Nathan", "Olivia"})
kit.MultiSelect(owners, []string{"Nathan", "Daniel", "Olivia", "Marcus", "Chloe"}, kit.SelectOptions{
	Label:       "Reviewers",
	Placeholder: "Assign reviewers",
})`,
			WhenToUse: []string{
				"Select multiple predefined options while keeping the trigger compact.",
			},
			API: []apiRow{
				{"selected", "*ui.Signal[[]string]", "", "Reactive slice of selected values"},
				{"values", "ui.ListValue[string]", "", "Available choices"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Open menu or toggle highlighted choice"},
				{"Escape", "Close menu"},
			},
			Preview: func(_ int) {
				owners := ui.NewSignalFunc([]string{"Nathan", "Olivia"}, slices.Equal)
				demoStack(func() {
					kit.MultiSelect(owners, people, kit.SelectOptions{
						Label:       "Reviewers",
						Placeholder: "Choose reviewers...",
						Trigger:     kit.Override{Style: []s.Attr{s.Width(320)}},
					})
					ui.Text(func() string {
						if len(owners.Get()) == 0 {
							return "No reviewers assigned"
						}
						return "Assigned: " + strings.Join(owners.Get(), ", ")
					}).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
		styledPage("Listbox", "Listbox", styled.Listbox,
			"Choose an export format from a list that stays visible.",
			[]apiRow{
				{"model", "*selection.Model[string]", "required", "Sync the selection model with the displayed values."},
				{"values", "[]string", "required", "Unique option names in display order."},
				{"label", "string", "required", "Accessible name of the list."},
				{"opts", "...ListboxOptions", "optional", "Mirror multiple selection and the model’s disabled predicate for accessibility."},
			}, keyRow{"↑ / ↓", "Move the highlight."}, keyRow{"Enter", "Select the highlighted option."}),
		{
			ID:       "Combobox",
			Title:    "Combobox",
			Summary:  "Searchable dropdown picker matching trigger width with instant filtering, clear button, and checkmark indicator.",
			Keywords: "combobox searchable select filter dropdown",
			Code: `owner := ui.NewSignal("Daniel")
kit.Combobox(owner, []string{"Nathan", "Daniel", "Olivia", "Marcus"}, kit.InputOptions{
	Label:       "Service owner",
	Placeholder: "Search team members...",
})`,
			WhenToUse: []string{
				"Let users type to narrow down long lists of predefined options.",
			},
			API: []apiRow{
				{"selected", "*ui.Signal[string]", "", "Chosen item from values"},
				{"values", "ui.ListValue[string]", "", "Filterable candidate values"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Navigate filtered suggestions"},
				{"Enter", "Confirm highlighted suggestion"},
			},
			Preview: func(_ int) {
				owner := ui.NewSignal("Daniel")
				kit.Combobox(owner, people, kit.InputOptions{
					Label:       "Owner",
					Placeholder: "Filter team member...",
					Style:       []s.Attr{s.Width(260)},
				})
			},
		},
		{
			ID:       "Autocomplete",
			Title:    "Autocomplete",
			Summary:  "Free-solo text input enhanced with live SurfaceRaised suggestion completions.",
			Keywords: "autocomplete suggestions free text input",
			Code: `cmd := ui.NewSignal("")
kit.Autocomplete(cmd, []string{"deploy", "rollback", "scale", "inspect"}, kit.InputOptions{
	Label:       "Command",
	Placeholder: "Type a command or custom flag...",
})`,
			WhenToUse: []string{
				"Offer helpful completions while still accepting arbitrary user-typed values.",
			},
			API: []apiRow{
				{"value", "*ui.Signal[string]", "", "Free-form input text"},
				{"suggestions", "ui.ListValue[string]", "", "Candidate completions"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Highlight suggestion"},
				{"Enter", "Accept suggestion or submit typed value"},
			},
			Preview: func(_ int) {
				val := ui.NewSignal("deploy")
				kit.Autocomplete(val, []string{"deploy-prod", "deploy-staging", "rollback-release", "scale-workers", "tail-logs"}, kit.InputOptions{
					Label:       "Action",
					Placeholder: "Type or pick an action...",
					Style:       []s.Attr{s.Width(280)},
				})
			},
		},
		{
			ID:       "TagInput",
			Title:    "Tag input",
			Summary:  "Balanced 42px multi-token editor with centered pill chips, inline input, and optional suggestions.",
			Keywords: "tag input tokens chips keywords",
			Code: `labels := ui.NewSignalFunc([]string{"Design", "Platform"}, nil)
kit.TagInput(labels, []string{"Design", "Platform", "Security", "Mobile"}, kit.InputOptions{
	Label:       "Labels",
	Placeholder: "Add label...",
})`,
			WhenToUse: []string{
				"Edit free-form or suggested tag lists inline without opening a separate modal.",
			},
			API: []apiRow{
				{"tags", "*ui.Signal[[]string]", "", "Reactive list of active tags"},
				{"suggestions", "ui.ListValue[string]", "", "Optional autocomplete suggestions"},
			},
			Keyboard: []keyRow{
				{"Enter", "Commit current text as a new tag"},
				{"Backspace", "Remove last tag when input is empty"},
			},
			Preview: func(_ int) {
				selected := ui.NewSignalFunc([]string{"Design", "Platform"}, nil)
				kit.TagInput(selected, tags, kit.InputOptions{
					Label:       "Labels",
					Placeholder: "Add tag and press Enter",
				})
			},
		},
	}
}

func datesAndColorPages() []*docPage {
	fixedDate := time.Date(2026, time.December, 14, 10, 30, 0, 0, time.Local)
	return []*docPage{
		{
			ID:       "Calendar",
			Title:    "Calendar",
			Summary:  "Circular 6×7 day grid with today dot marker, keyboard month stepping, and neutral or accent selection.",
			Keywords: "calendar date month day grid",
			Code: `day := ui.NewSignal(time.Now())
kit.Calendar(day, "Release date")`,
			WhenToUse: []string{
				"Embed an always-visible month calendar inside scheduling or booking panels.",
			},
			API: []apiRow{
				{"date", "*ui.Signal[time.Time]", "", "Selected calendar date"},
				{"label", "string", "", "Accessible calendar heading"},
			},
			Keyboard: []keyRow{
				{"← / → / ↑ / ↓", "Move day cursor across the grid"},
				{"Enter / Space", "Select focused day"},
			},
			Preview: func(_ int) {
				day := ui.NewSignal(fixedDate)
				demoStack(func() {
					kit.Calendar(day, "Release calendar")
					ui.Text(func() string {
						return "Selected: " + day.Get().Format("Mon, Jan 2, 2006")
					}).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
		{
			ID:       "RangeCalendar",
			Title:    "Range calendar",
			Summary:  "Two-month calendar grid with circular endpoints and subtle range pill bridging intermediate days.",
			Keywords: "range calendar period interval start end",
			Code: `period := ui.NewSignal(ui.DateRange{
	Start: time.Now(),
	End:   time.Now().AddDate(0, 0, 5),
})
kit.RangeCalendar(period, "Billing window")`,
			WhenToUse: []string{
				"Select continuous date spans such as sprint windows, reports, or reservations.",
			},
			API: []apiRow{
				{"period", "*ui.Signal[ui.DateRange]", "", "Ordered Start and End date range"},
			},
			Keyboard: []keyRow{
				{"← / → / ↑ / ↓", "Move focus across days"},
				{"Enter", "Set range start or end"},
			},
			Preview: func(_ int) {
				period := ui.NewSignal(ui.DateRange{
					Start: fixedDate,
					End:   fixedDate.AddDate(0, 0, 6),
				})
				demoStack(func() {
					kit.RangeCalendar(period, "Sprint window")
					ui.Text(func() string {
						r := period.Get()
						return fmt.Sprintf("Range: %s → %s", r.Start.Format("Jan 2"), r.End.Format("Jan 2, 2006"))
					}).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
		{
			ID:       "DatePicker",
			Title:    "Date picker",
			Summary:  "Compact date trigger opening a SurfaceRaised calendar popover with Clear and Today footer actions.",
			Keywords: "date picker popover schedule",
			Code: `due := ui.NewSignal(time.Now())
kit.DatePicker(due, "Target date")`,
			WhenToUse: []string{
				"Collect a single date inside forms without reserving permanent calendar space.",
			},
			API: []apiRow{
				{"date", "*ui.Signal[time.Time]", "", "Committed date value"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Open calendar popover"},
				{"Escape", "Dismiss without committing"},
			},
			Preview: func(_ int) {
				due := ui.NewSignal(fixedDate)
				demoRow(func() {
					kit.DatePicker(due, "Target date")
					ui.Text(func() string {
						return "Committed: " + due.Get().Format("2006-01-02")
					}).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
		{
			ID:       "DateRangePicker",
			Title:    "Date range picker",
			Summary:  "Date-range trigger opening a dual-month RangeCalendar popover with quick presets (7d, 30d, quarter).",
			Keywords: "date range picker presets analytics",
			Code: `window := ui.NewSignal(ui.DateRange{Start: start, End: end})
kit.DateRangePicker(window, "Report period")`,
			WhenToUse: []string{
				"Filter dashboards, audit logs, or billing periods by start and end date.",
			},
			API: []apiRow{
				{"period", "*ui.Signal[ui.DateRange]", "", "Committed date interval"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Open range popover"},
			},
			Preview: func(_ int) {
				period := ui.NewSignal(ui.DateRange{
					Start: fixedDate,
					End:   fixedDate.AddDate(0, 0, 14),
				})
				kit.DateRangePicker(period, "Reporting window")
			},
		},
		{
			ID:       "TimePicker",
			Title:    "Time picker",
			Summary:  "Segmented hour/minute time editor with BorderStrong rest border and crisp Foreground focus.",
			Keywords: "time picker clock hour minute",
			Code: `clock := ui.NewSignal(time.Now())
kit.TimePicker(clock, "Reminder time")`,
			WhenToUse: []string{
				"Edit local clock hours and minutes cleanly alongside DatePicker.",
			},
			API: []apiRow{
				{"clock", "*ui.Signal[time.Time]", "", "Selected time-of-day"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Increment or decrement focused segment"},
				{"← / →", "Switch between hour, minute, and period"},
			},
			Preview: func(_ int) {
				clock := ui.NewSignal(fixedDate)
				demoRow(func() {
					kit.TimePicker(clock, "Publish time")
					ui.Text(func() string { return clock.Get().Format("15:04") }).
						BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"))
				})
			},
		},
		{
			ID:       "ColorPicker",
			Title:    "Color picker",
			Summary:  "2D saturation/brightness canvas, circular hue/alpha thumbs, hex editor, and curated swatch presets.",
			Keywords: "color picker hex alpha swatches gradient",
			Code: `tint := ui.NewSignal(s.Hex("#3b82f6"))
kit.ColorPicker(tint, "Brand color")`,
			WhenToUse: []string{
				"Inspect or author exact RGBA colors with live visual feedback.",
			},
			API: []apiRow{
				{"color", "*ui.Signal[style.Color]", "", "Selected sRGBA color"},
			},
			Keyboard: []keyRow{
				{"Tab", "Cycle through saturation plane, sliders, hex field, and swatches"},
			},
			Preview: func(_ int) {
				col := ui.NewSignal(s.Hex("#3b82f6"))
				kit.ColorPicker(col, "Brand accent")
			},
		},
		{
			ID:       "ColorWell",
			Title:    "Color well",
			Summary:  "Compact pill trigger showing a circular checkerboard-backed swatch and monospace hex readout.",
			Keywords: "color well swatch trigger hex",
			Code: `accent := ui.NewSignal(s.Hex("#10b981"))
kit.ColorWell(accent, "Badge tint")`,
			WhenToUse: []string{
				"Embed a compact color button in toolbars or inspector rows that opens ColorPicker on click.",
			},
			API: []apiRow{
				{"color", "*ui.Signal[style.Color]", "", "Bound color opened in the attached ColorPicker"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Open ColorPicker popover"},
			},
			Preview: func(_ int) {
				c1 := ui.NewSignal(s.Hex("#10b981"))
				c2 := ui.NewSignal(s.Hex("#7747ff"))
				demoRow(func() {
					kit.ColorWell(c1, "Status tint")
					kit.ColorWell(c2, "Highlight")
				})
			},
		},
	}
}
