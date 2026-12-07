package gallery

import (
	"fmt"
	"math/rand/v2"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dataDisplayState is the caller-owned state behind the data display demos.
type dataDisplayState struct {
	ready bool

	deploying     *ui.Signal[bool]
	query         *ui.Signal[string]
	ignoreCase    *ui.Signal[bool]
	notesExpanded *ui.Signal[bool]
	saving        *ui.Signal[bool]
	loading       *ui.Signal[bool]
	invoiceName   *ui.Signal[string]
	updateHidden  *ui.Signal[bool]
	restarts      *ui.Signal[int]
	truncate      *ui.Signal[bool]
	earlierOpen   *ui.Signal[bool]
	deployOpened  *ui.Signal[int]

	revenue, latency, errs, churn *ui.Signal[int] // churn in tenths of a percent
	count                         *ui.Signal[int]
}

func dataDisplayStateOf(s *State) *dataDisplayState {
	st := StateOf[dataDisplayState](s, "data-display")
	if !st.ready {
		st.ready = true
		st.deploying = ui.NewSignal(true)
		st.query = ui.NewSignal("go")
		st.ignoreCase = ui.NewSignal(true)
		st.notesExpanded = ui.NewSignal(false)
		st.saving = ui.NewSignal(false)
		st.loading = ui.NewSignal(false)
		st.invoiceName = ui.NewSignal("Invoice 10482")
		st.updateHidden = ui.NewSignal(false)
		st.restarts = ui.NewSignal(0)
		st.truncate = ui.NewSignal(false)
		st.earlierOpen = ui.NewSignal(false)
		st.deployOpened = ui.NewSignal(0)
		st.revenue = ui.NewSignal(12480)
		st.latency = ui.NewSignal(248)
		st.errs = ui.NewSignal(14)
		st.churn = ui.NewSignal(12)
		st.count = ui.NewSignal(12480)
	}
	return st
}

func dataDisplayDemo(body func(st *dataDisplayState)) func(*State) {
	return func(s *State) { body(dataDisplayStateOf(s)) }
}

func init() {
	RegisterComponent(ComponentPage{
		ID: "descriptions", Title: "Descriptions", Group: "Display", Order: 220,
		Description: "Read-only label and value pairs in a grid.",
		Examples: []ComponentExample{
			{Title: "Plain", Description: "An item can span columns; the last of a row takes what is left.",
				Demo: dataDisplayDemo(descriptionsPlainBody)},
			{Title: "Bordered", Demo: dataDisplayDemo(descriptionsBorderedBody)},
			{Title: "Narrow", Description: "Columns drop and a table stacks its labels as the width shrinks; Truncate cuts values at one line.",
				Demo: dataDisplayDemo(descriptionsNarrowBody)},
			{Title: "Loading", Description: "Labels stay; each value waits as a bar.",
				Demo: dataDisplayDemo(descriptionsLoadingBody)},
		},
		Code: `mygoui.Descriptions(mygoui.DescriptionsOptions{
    Title:   "Order details",
    Columns: 3,
    Items: []mygoui.DescriptionsItem{
        {Label: "Customer", Value: "Ada Lovelace"},
        {Label: "Order", Value: "#10482"},
        {Label: "Address", Value: "12 St James's Square, London", Span: 2},
    },
})`,
		Params: []ComponentParam{
			{"Title", "string", "\"\"", "Heading and accessible name of the group."},
			{"Items", "[]mygoui.DescriptionsItem", "nil", "Label, Value or Content, and Span in columns; an empty value shows a dash."},
			{"Columns", "int", "3", "Items in a row, fewer where the width leaves a column under MinColumnWidth."},
			{"MinColumnWidth", "float32", "200 scaled", "Narrowest a column gets before the grid drops one."},
			{"Truncate", "bool", "false", "Cuts each value at one line with a tooltip of the whole; values wrap otherwise."},
			{"Bordered", "bool", "false", "Ruled table with aligned label columns."},
			{"Loading", "bool", "false", "Keeps the labels and shows a skeleton bar for each value."},
		},
		Tokens: []string{"Foreground", "MutedForeground", "MutedBackground", "Border", "Background"},
	})

	RegisterComponent(ComponentPage{
		ID: "statistic", Title: "Statistic", Group: "Display", Order: 230,
		Description: "A large metric with its label and an optional change.",
		Examples: []ComponentExample{
			{Title: "Trends", Description: "DeltaStatus recolors a rise that is bad news. A changed value rolls.",
				Demo: dataDisplayDemo(statisticTrendsBody)},
			{Title: "Content", Description: "A value wider than its room is cut with an ellipsis and a tooltip.",
				Demo: dataDisplayDemo(statisticContentBody)},
			{Title: "Loading", Description: "The block holds the value's height.",
				Demo: dataDisplayDemo(statisticLoadingBody)},
		},
		Code: `mygoui.Statistic(mygoui.StatisticOptions{
    Label:  "Revenue",
    Value:  "12,480",
    Prefix: "$",
    Delta:  "12.5% vs last week",
    Trend:  mygoui.TrendUp,
})`,
		Params: []ComponentParam{
			{"Label", "string", "\"\"", "Name of the metric."},
			{"Value", "string", "\"\"", "Caller-formatted value."},
			{"Prefix", "string", "\"\"", "Muted text before the value."},
			{"Suffix", "string", "\"\"", "Muted text after the value."},
			{"Delta", "string", "\"\"", "Caller-formatted change under the value."},
			{"Trend", "mygoui.StatisticTrend", "TrendFlat", "Direction icon of the delta: flat, up or down."},
			{"DeltaStatus", "mygoui.StatusColor", "trend color", "Replaces success for up and danger for down."},
			{"Content", "func()", "nil", "Builds caller content under the value and its change."},
			{"Loading", "bool", "false", "Shows a skeleton block of the value's height and hides the delta."},
		},
		Tokens: []string{"Foreground", "MutedForeground", "SuccessSoftForeground", "DangerSoftForeground"},
	})

	RegisterComponent(ComponentPage{
		ID: "numberflip", Title: "NumberFlip", Group: "Display", Order: 235,
		Description: "A value whose digits roll to the new one.",
		Examples: []ComponentExample{
			{Title: "Counter", Description: "Digits roll in the direction of the change; reduced motion crossfades.",
				Demo: dataDisplayDemo(numberFlipCounterBody)},
		},
		Code: `mygoui.NumberFlip(mygoui.NumberFlipOptions{
    Value: "12,480",
    Style: theme.H2(),
})`,
		Params: []ComponentParam{
			{"Value", "string", "\"\"", "Caller-formatted value; a change rolls the digits that differ."},
			{"Style", "theme.TextStyle", "theme.H2()", "Text role of the value."},
			{"Color", "ui.Color", "Foreground", "Ink of the value."},
			{"Label", "string", "Value", "Accessible name."},
		},
		Tokens: []string{"Foreground"},
	})

	RegisterComponent(ComponentPage{
		ID: "timeline", Title: "Timeline", Group: "Display", Order: 240,
		Description: "Events down a line of status markers.",
		Examples: []ComponentExample{
			{Title: "Events", Description: "Pending turns the last marker into a spinner; Recent folds the earlier items behind a control; OnClick makes an item's text a button.",
				Demo: dataDisplayDemo(timelineEventsBody)},
		},
		Code: `mygoui.Timeline(mygoui.TimelineOptions{
    Label:   "Release",
    Pending: true,
    Items: []mygoui.TimelineItem{
        {Title: "Build passed", Time: "09:12", Status: mygoui.ColorSuccess},
        {Title: "Deployed to staging", Time: "09:20", Icon: lucide.Rocket()},
        {Title: "Rolling out"},
    },
})`,
		Params: []ComponentParam{
			{"Items", "[]mygoui.TimelineItem", "nil", "Title, Description, Time, Status and Icon of each event."},
			{"Label", "string", "\"\"", "Accessible name of the list."},
			{"Pending", "bool", "false", "Marks the last item as in progress."},
			{"Recent", "int", "0", "Newest items shown; the earlier ones open from a control. 0 shows all."},
			{"Expanded", "*bool", "element state", "Caller-owned flag of the earlier items."},
			{"EarlierLabel", "string", "locale ShowMore", "Label of the control; format the count yourself."},
			{"TimelineItem.Content", "func()", "nil", "Caller content under the description."},
			{"TimelineItem.OnClick", "func()", "nil", "Makes the item's text a button."},
		},
		Tokens: []string{"Foreground", "MutedForeground", "Border", "Success", "Danger", "Info", "Warning"},
	})

	RegisterComponent(ComponentPage{
		ID: "statusdot", Title: "StatusDot", Group: "Display", Order: 250,
		Description: "A small colored status indicator with an optional label.",
		Examples: []ComponentExample{
			{Title: "Statuses", Description: "A live status pulses; a connecting one breathes; the rest are still.",
				Demo: dataDisplayDemo(statusDotStatusesBody)},
			{Title: "Motion", Description: "Both are still under reduced motion.",
				Demo: dataDisplayDemo(statusDotPulseBody)},
		},
		Code: `mygoui.StatusDot(mygoui.StatusDotOptions{
    Status: mygoui.ColorSuccess,
    Label:  "Online",
    Pulse:  true,
})`,
		Params: []ComponentParam{
			{"Status", "mygoui.StatusColor", "ColorDefault", "Dot color; the default is muted."},
			{"Label", "string", "\"\"", "Text after the dot."},
			{"Pulse", "bool", "false", "Radiates a ring from the dot, for something live."},
			{"Breathe", "bool", "false", "Dims and restores the dot, for something in progress."},
		},
		Tokens: []string{"Foreground", "MutedForeground", "Success", "Warning", "Danger", "Info"},
	})

	RegisterComponent(ComponentPage{
		ID: "highlight", Title: "Highlight", Group: "Display", Order: 260,
		Description: "Text with the matches of search queries marked.",
		Examples: []ComponentExample{
			{Title: "Search", Demo: dataDisplayDemo(highlightSearchBody)},
		},
		Code: `mygoui.Highlight(mygoui.HighlightOptions{
    Text:       bio.Get(),
    Queries:    []string{query.Get()},
    IgnoreCase: true,
})`,
		Params: []ComponentParam{
			{"Text", "string", "\"\"", "The paragraph."},
			{"Queries", "[]string", "nil", "Substrings to mark; trimmed, blank ones ignored."},
			{"IgnoreCase", "bool", "false", "Matches letters whatever their case."},
		},
		Tokens: []string{"Foreground", "WarningSoft", "WarningSoftForeground"},
	})

	RegisterComponent(ComponentPage{
		ID: "spoiler", Title: "Spoiler", Group: "Display", Order: 270,
		Description: "Content cut at a height, fading out, with a control that shows the rest.",
		Examples: []ComponentExample{
			{Title: "Long text", Demo: dataDisplayDemo(spoilerLongBody)},
			{Title: "Fits", Description: "No control when nothing is cut.",
				Demo: dataDisplayDemo(spoilerFitsBody)},
		},
		Code: `mygoui.Spoiler(mygoui.SpoilerOptions{MaxHeight: 64}, func() {
    mygoui.Typography(bio.Get(), mygoui.TypographyOptions{Type: theme.TypeBodySM})
})`,
		Params: []ComponentParam{
			{"Expanded", "*bool", "element state", "Caller-owned flag the control toggles."},
			{"MaxHeight", "float32", "96 scaled", "Height the collapsed content is cut at."},
			{"ShowLabel", "string", "locale ShowMore", "Label of the control while collapsed."},
			{"HideLabel", "string", "locale ShowLess", "Label of the control while expanded."},
		},
		Tokens: []string{"Link", "Muted"},
	})

	RegisterComponent(ComponentPage{
		ID: "loadingoverlay", Title: "LoadingOverlay", Group: "Display", Order: 280,
		Description: "A light scrim and spinner over content that is busy.",
		Examples: []ComponentExample{
			{Title: "Saving", Description: "Covered content takes no pointer or keyboard input.",
				Demo: dataDisplayDemo(loadingOverlaySavingBody)},
		},
		Code: `mygoui.LoadingOverlay(mygoui.LoadingOverlayOptions{
    Visible: true,
    Label:   "Saving invoice",
}, func() {
    form.Input(name, form.InputOptions{Label: "Name"})
    mygoui.Button(mygoui.ButtonOptions{Label: "Save", OnClick: save})
})`,
		Params: []ComponentParam{
			{"Visible", "bool", "false", "Shows the cover and blocks the content."},
			{"Label", "string", "locale Loading", "Accessible name of the wait."},
			{"ShowLabel", "bool", "false", "Prints Label under the spinner."},
		},
		Tokens: []string{"Background", "Foreground"},
	})

	RegisterComponent(ComponentPage{
		ID: "banner", Title: "Banner", Group: "Display", Order: 290,
		Description: "A persistent message bar across the top of a window or pane.",
		Examples: []ComponentExample{
			{Title: "Dismissible", Description: "Dismissing folds the bar up; actions wrap below the text when narrow.",
				Demo: dataDisplayDemo(bannerDismissibleBody)},
			{Title: "Statuses", Demo: dataDisplayDemo(bannerStatusesBody)},
		},
		Code: `mygoui.Banner(mygoui.BannerOptions{
    Text:     "A new version is ready to install.",
    Status:   mygoui.ColorInfo,
    ShowIcon: true,
    Action: func() {
        mygoui.Button(mygoui.ButtonOptions{Label: "Restart", OnClick: next})
    },
    OnDismiss: dismiss,
})`,
		Params: []ComponentParam{
			{"Text", "string", "\"\"", "The message."},
			{"Status", "mygoui.StatusColor", "ColorDefault", "Tint and default icon."},
			{"Icon", "*ui.SVG", "nil", "Leading glyph."},
			{"ShowIcon", "bool", "false", "Uses the status glyph when Icon is nil."},
			{"Action", "func()", "nil", "Controls after the text."},
			{"OnDismiss", "func()", "nil", "Adds a close button and receives its press."},
		},
		Tokens: []string{"MutedBackground", "Border", "Foreground", "Info", "Success", "Warning", "Danger"},
	})
}

func orderDescriptions() []mygoui.DescriptionsItem {
	return []mygoui.DescriptionsItem{
		{Label: "Customer", Value: "Ada Lovelace"},
		{Label: "Order", Value: "#10482"},
		{Label: "Placed", Value: "12 Nov 2026"},
		{Label: "Status", Content: func() {
			mygoui.Badge(mygoui.BadgeOptions{Label: "Paid"})
		}},
		{Label: "Shipping address", Value: "12 St James's Square, London SW1Y 4JH", Span: 2},
		{Label: "Notes", Value: "Leave with the concierge."},
	}
}

func descriptionsPlainBody(_ *dataDisplayState) {
	mygoui.Descriptions(mygoui.DescriptionsOptions{
		Title: "Order details", Columns: 3, Items: orderDescriptions(),
	})
}

func descriptionsBorderedBody(_ *dataDisplayState) {
	mygoui.Descriptions(mygoui.DescriptionsOptions{
		Columns: 2, Bordered: true, Items: orderDescriptions(),
	})
}

func statisticTrendsBody(st *dataDisplayState) {
	formsFieldStack(func() {
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Refresh", Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
			OnClick: func() {
				st.revenue.Update(func(v int) int { return v + rand.IntN(4000) - 1500 })
				st.latency.Update(func(v int) int { return v + rand.IntN(120) - 50 })
				st.errs.Update(func(v int) int { return max(0, v+rand.IntN(9)-4) })
				st.churn.Update(func(v int) int { return max(0, v+rand.IntN(7)-3) })
			},
		})
		ui.Dynamic(func() {
			rev := st.revenue.Get()
			lat := st.latency.Get()
			errs := st.errs.Get()
			churn := st.churn.Get()
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.GapX(theme.Space48), style.GapY(theme.Space24)).Children(func() {
				mygoui.Statistic(mygoui.StatisticOptions{
					Label: "Revenue", Value: groupThousands(rev), Prefix: "$",
					Delta: "12.5% vs last week", Trend: mygoui.TrendUp,
				})
				mygoui.Statistic(mygoui.StatisticOptions{
					Label: "Latency", Value: fmt.Sprint(lat), Suffix: "ms",
					Delta: "31 ms", Trend: mygoui.TrendUp, DeltaStatus: mygoui.ColorDanger,
				})
				mygoui.Statistic(mygoui.StatisticOptions{
					Label: "Errors", Value: fmt.Sprint(errs),
					Delta: "3 fewer", Trend: mygoui.TrendDown, DeltaStatus: mygoui.ColorSuccess,
				})
				mygoui.Statistic(mygoui.StatisticOptions{
					Label: "Churn", Value: fmt.Sprintf("%d.%d%%", churn/10, churn%10), Delta: "No change",
				})
			})
		})
	})
}

func numberFlipCounterBody(st *dataDisplayState) {
	formsFieldStack(func() {
		mygoui.NumberFlip(mygoui.NumberFlipOptions{ValueFunc: func() string { return groupThousands(st.count.Get()) }})
		ui.Row().Style(style.Gap(theme.Space8)).Children(func() {
			step := func(label string, by func() int) {
				mygoui.Button(mygoui.ButtonOptions{
					Label: label, Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
					OnClick: func() { st.count.Update(func(v int) int { return max(0, v+by()) }) },
				})
			}
			step("-1", func() int { return -1 })
			step("+1", func() int { return 1 })
			step("+100", func() int { return 100 })
			step("Randomize", func() int { return rand.IntN(20000) - st.count.Peek() })
		})
	})
}

// groupThousands formats n with a comma between thousands.
func groupThousands(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func descriptionsNarrowBody(st *dataDisplayState) {
	formsFieldStack(func() {
		form.Switch(form.SwitchOptions{On: st.truncate, Label: "Truncate"})
		ui.DynamicOn(st.truncate.Get, func(trunc bool) {
			mygoui.Descriptions(mygoui.DescriptionsOptions{
				Bordered: true, Columns: 2, Truncate: trunc, Items: []mygoui.DescriptionsItem{
					{Label: "Customer", Value: "Ada Lovelace"},
					{Label: "Reference", Value: "ORD-2026-000482-ALPHA-BETA-GAMMA-DELTA"},
					{Label: "Shipping address", Value: "12 St James's Square, London SW1Y 4JH, United Kingdom"},
					{Label: "Notes"},
				},
			})
		})
	})
}

func descriptionsLoadingBody(st *dataDisplayState) {
	formsFieldStack(func() {
		form.Switch(form.SwitchOptions{On: st.loading, Label: "Loading"})
		ui.DynamicOn(st.loading.Get, func(loading bool) {
			mygoui.Descriptions(mygoui.DescriptionsOptions{
				Title: "Order details", Columns: 3, Items: orderDescriptions(), Loading: loading,
			})
		})
	})
}

func statisticContentBody(_ *dataDisplayState) {
	ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.GapX(theme.Space48), style.GapY(theme.Space24)).Children(func() {
		ui.Column().Style(style.Width(theme.Scale(200)), style.MinWidth(0)).Children(func() {
			mygoui.Statistic(mygoui.StatisticOptions{
				Label: "Storage", Value: "412", Suffix: "GB of 1 TB",
				Content: func() {
					mygoui.ProgressBar(mygoui.ProgressOptions{Label: "Storage used", Value: 41, Max: 100})
				},
			})
		})
		ui.Column().Style(style.Width(theme.Scale(200)), style.MinWidth(0)).Children(func() {
			mygoui.Statistic(mygoui.StatisticOptions{Label: "Lifetime revenue", Value: "12,480,000,000.00", Prefix: "$"})
		})
	})
}

func statisticLoadingBody(st *dataDisplayState) {
	formsFieldStack(func() {
		form.Switch(form.SwitchOptions{On: st.loading, Label: "Loading"})
		ui.DynamicOn(st.loading.Get, func(loading bool) {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.GapX(theme.Space48), style.GapY(theme.Space24)).Children(func() {
				mygoui.Statistic(mygoui.StatisticOptions{
					Label: "Revenue", Value: "12,480", Prefix: "$", Loading: loading,
					Delta: "12.5% vs last week", Trend: mygoui.TrendUp,
				})
				mygoui.Statistic(mygoui.StatisticOptions{
					Label: "Latency", Value: "248", Suffix: "ms", Loading: loading,
				})
			})
		})
	})
}

func timelineEventsBody(st *dataDisplayState) {
	formsFieldStack(func() {
		form.Switch(form.SwitchOptions{On: st.deploying, Label: "Rollout in progress"})
		ui.DynamicOn(st.deploying.Get, func(deploying bool) {
			last := mygoui.TimelineItem{Title: "Rolled out to everyone", Time: "09:41", Status: mygoui.ColorSuccess}
			if deploying {
				last = mygoui.TimelineItem{Title: "Rolling out", Description: "40% of traffic."}
			}
			mygoui.Timeline(mygoui.TimelineOptions{
				Label: "Release", Pending: deploying, Recent: 5, Expanded: st.earlierOpen,
				EarlierLabel: "1 earlier",
				Items: []mygoui.TimelineItem{
					{Title: "Branch created", Time: "08:50"},
					{Title: "Build passed", Time: "09:12", Status: mygoui.ColorSuccess,
						Description: "All 412 checks are green."},
					{Title: "Deployed to staging", Time: "09:20", Status: mygoui.ColorInfo, Icon: lucide.Rocket(),
						OnClick: func() { st.deployOpened.Update(func(n int) int { return n + 1 }) },
						Content: func() {
							mygoui.Tag(mygoui.TagOptions{Label: "v1.4.2"})
						}},
					{Title: "Smoke test failed", Time: "09:31", Status: mygoui.ColorDanger,
						Description: "Checkout returned 502 for 3 of 40 requests."},
					{Title: "Fix merged", Time: "09:38"},
					last,
				},
			})
		})
	})
}

func statusDotStatusesBody(_ *dataDisplayState) {
	ui.Row().Style(style.Wrap(true), style.GapX(theme.Space24), style.GapY(theme.Space8)).Children(func() {
		mygoui.StatusDot(mygoui.StatusDotOptions{Label: "Offline"})
		mygoui.StatusDot(mygoui.StatusDotOptions{Status: mygoui.ColorSuccess, Label: "Online", Pulse: true})
		mygoui.StatusDot(mygoui.StatusDotOptions{Status: mygoui.ColorInfo, Label: "Connecting", Breathe: true})
		mygoui.StatusDot(mygoui.StatusDotOptions{Status: mygoui.ColorWarning, Label: "Degraded"})
		mygoui.StatusDot(mygoui.StatusDotOptions{Status: mygoui.ColorDanger, Label: "Down"})
		mygoui.StatusDot(mygoui.StatusDotOptions{Status: mygoui.ColorInfo, Label: "Maintenance"})
	})
}

func statusDotPulseBody(_ *dataDisplayState) {
	ui.Row().Style(style.Wrap(true), style.GapX(theme.Space24), style.GapY(theme.Space8)).Children(func() {
		mygoui.StatusDot(mygoui.StatusDotOptions{
			Status: mygoui.ColorDanger, Label: "Recording", Pulse: true,
		})
		mygoui.StatusDot(mygoui.StatusDotOptions{
			Status: mygoui.ColorInfo, Label: "Syncing", Breathe: true,
		})
	})
}

func highlightSearchBody(st *dataDisplayState) {
	formsFieldStack(func() {
		form.Input(st.query, form.InputOptions{Label: "Find", FullWidth: true})
		form.Switch(form.SwitchOptions{On: st.ignoreCase, Label: "Ignore case"})
		ui.DynamicOn(st.ignoreCase.Get, func(ignoreCase bool) {
			mygoui.Highlight(mygoui.HighlightOptions{
				Text: "Go builds native desktop apps: go get the module, compose its components " +
					"and ship one binary. 日本語のテキストも文字単位で正しく扱います。",
				QueriesFunc: func() []string { return []string{st.query.Get()} },
				IgnoreCase:  ignoreCase,
			})
		})
	})
}

const spoilerNotes = "Every element is build-scoped, state stays with the caller and motion is optional. " +
	"Components share one set of tokens, so a custom surface reads like the built-in ones. " +
	"Lists virtualize their rows, overlays return focus to their trigger, and text keeps its native " +
	"selection and input methods. Nothing in the library starts a goroutine or touches the disk."

func spoilerLongBody(st *dataDisplayState) {
	formsFieldStack(func() {
		mygoui.Spoiler(mygoui.SpoilerOptions{
			Expanded: st.notesExpanded, MaxHeight: theme.Scale(72),
		}, func() {
			mygoui.Typography(spoilerNotes, mygoui.TypographyOptions{Type: theme.TypeBodySM})
		})
	})
}

func spoilerFitsBody(_ *dataDisplayState) {
	formsFieldStack(func() {
		mygoui.Spoiler(mygoui.SpoilerOptions{MaxHeight: theme.Scale(72)}, func() {
			mygoui.Typography("Nothing in the library starts a goroutine.", mygoui.TypographyOptions{
				Type: theme.TypeBodySM,
			})
		})
	})
}

func loadingOverlaySavingBody(st *dataDisplayState) {
	formsFieldStack(func() {
		form.Switch(form.SwitchOptions{On: st.saving, Label: "Saving"})
		mygoui.LoadingOverlay(mygoui.LoadingOverlayOptions{
			VisibleFunc: st.saving.Get, Label: "Saving invoice", ShowLabel: true,
		}, func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space12)).Children(func() {
				form.Input(st.invoiceName, form.InputOptions{Label: "Name", FullWidth: true})
				mygoui.Button(mygoui.ButtonOptions{
					Label: "Save", OnClick: func() { st.saving.Set(true) },
				}).Style(style.AlignSelf(style.Start))
			})
		})
	})
}

func bannerDismissibleBody(st *dataDisplayState) {
	c := ui.Current()
	pane := ui.Column().Style(
		style.Width(style.Fill), style.MinWidth(0),
		style.Radius(func() float32 { return theme.RadiusScale().LG }),
		style.Overflow(style.Clip),
		style.BorderWidth(theme.Hairline),
		style.BorderColor(func() style.Color { return theme.ColorsFor(c).Border }),
	)
	pane.Children(func() {
		ui.Show(func() bool { return !st.updateHidden.Get() }, func() {
			mygoui.Banner(mygoui.BannerOptions{
				Text: "A new version is ready to install.", Status: mygoui.ColorInfo, ShowIcon: true,
				Action: func() {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Restart", Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
						OnClick: func() { st.restarts.Update(func(n int) int { return n + 1 }) },
					})
				},
				OnDismiss: func() { st.updateHidden.Set(true) },
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Padding(theme.Space16), style.Gap(theme.Space12), style.Align(style.Center)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Show banner", Variant: mygoui.ButtonOutline,
				DisabledFunc: func() bool { return !st.updateHidden.Get() },
				OnClick:      func() { st.updateHidden.Set(false) },
			})
			ui.Show(func() bool { return st.restarts.Get() > 0 }, func() {
				mygoui.Typography("Restart requested", mygoui.TypographyOptions{
					Type: theme.TypeBodySM, Muted: true,
				})
			})
		})
	})
}

func bannerStatusesBody(_ *dataDisplayState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
		mygoui.Banner(mygoui.BannerOptions{Text: "You are viewing a read-only copy."})
		mygoui.Banner(mygoui.BannerOptions{
			Text: "Changes are saved to this device.", Status: mygoui.ColorSuccess, ShowIcon: true,
		})
		mygoui.Banner(mygoui.BannerOptions{
			Text: "Your trial ends in 3 days.", Status: mygoui.ColorWarning, ShowIcon: true,
		})
		mygoui.Banner(mygoui.BannerOptions{
			Text: "Billing failed. Update your card to keep the workspace.", Status: mygoui.ColorDanger, ShowIcon: true,
		})
	})
}
