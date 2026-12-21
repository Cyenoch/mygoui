package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type richDocSpec struct {
	API           []apiRow
	Keyboard      []keyRow
	Examples      []exampleSpec
	Accessibility []string
	Motion        []string
	Responsive    []string
	Performance   []string
	AINotes       []string
	Related       []string
}

func inferGoDefault(typ string) string {
	switch typ {
	case "bool":
		return "false"
	case "Size":
		return "Medium"
	case "ButtonVariant":
		return "Primary"
	case "NoticeTone":
		return "InfoTone"
	case "BadgeTone":
		return "BadgeNeutral"
	case "ToastPosition":
		return "ToastBottomRight"
	case "DiffLayout":
		return "DiffSplit"
	case "SlotTextDirection":
		return "SlotUp"
	case "TextRevealMode":
		return "RevealByWord"
	case "Override", "Slot":
		return typ + "{}"
	case "[]s.Attr", "[]style.Attr", "[]Choice", "[]BarSeries":
		return "nil"
	}
	if strings.HasPrefix(typ, "func(") || strings.HasPrefix(typ, "*") || strings.HasPrefix(typ, "[]") {
		return "nil"
	}
	return "—"
}

var coreRichDocs = map[string]richDocSpec{
	"ScrollArea": {
		Performance: []string{
			"Set FadeColor to the opaque surface behind the list for a GPU gradient overlay. Leave it unset over images, gradients, or Vibrancy to fade the composited content.",
			"Keep the viewport rectangular. Round the fixed frame around it to avoid intersecting moving clips.",
		},
	},
	"Button": {
		API: []apiRow{
			{"label", "ui.StringValue", "—", "Static string or reactive reader; empty string with Override renders an icon-only button."},
			{"Variant", "ButtonVariant", "Primary", "Visual hierarchy: Primary, Secondary, Ghost, or Danger."},
			{"Size", "Size", "Medium", "Control height and horizontal padding: Small (36px), Medium (44px), or Large (50px)."},
			{"Override", "Override", "Override{}", "Leading/Trailing icon slots, custom Content slot, and Style attribute overrides."},
		},
		Examples: []exampleSpec{
			{
				Title:    "Label that morphs after saving",
				Filename: "example.go",
				Code: `saved := ui.NewSignal(false)
kit.Button(func() string {
	if saved.Get() {
		return "Saved"
	}
	return "Save draft"
}, kit.ButtonOptions{
	Variant: kit.Secondary,
}).OnClick(func() {
	saved.Set(!saved.Peek())
})`,
				Preview: func(_ int) {
					saved := ui.NewSignal(false)
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12)).Children(func() {
						kit.Button(func() string {
							if saved.Get() {
								return "Saved"
							}
							return "Save draft"
						}, kit.ButtonOptions{
							Variant: kit.Secondary,
							Override: kit.Override{
								Leading: func() {
									ui.Icon(func() *ui.SVG {
										if saved.Get() {
											return lucide.Check()
										}
										return lucide.Save()
									}).BaseStyle(s.Size(15), s.NoShrink(true)).ContentTransition(ui.ContentTransition{}).AccessHidden(true)
								},
							},
						}).OnClick(func() {
							saved.Set(!saved.Peek())
						})
						demoMutedNote("Click to morph label and button width.")
					})
				},
			},
		},
		Keyboard: []keyRow{
			{"Enter or Space", "Activates the button."},
			{"Tab", "Moves focus to the next interactive control."},
		},
		Accessibility: []string{
			"Built on ui.ButtonBase with RoleButton so focus ring, disabled semantics, and keyboard activation work natively.",
			"Icon-only buttons with an empty label string must attach .Label(...) for screen readers.",
			"Disabled Secondary and Danger buttons retain their 1px border and muted surface with >= 3.5:1 label contrast.",
		},
		Motion: []string{
			"Pressing scales to 0.97 on a snappy spring; icon-only buttons scale slightly deeper to 0.95.",
			"Dynamic labels (func() string or *ui.Signal[string]) cross-morph glyphs while button width springs cleanly to fit.",
			"Under ReduceMotion, press scaling is disabled and label swaps fade cleanly without layout displacement.",
		},
		Responsive: []string{
			"Sizes cleanly to its intrinsic content (Width(s.Fit)) so it centers inside Align(Center) columns/rows without forced full-width stretch.",
			"Pass .Style(s.Width(s.Fill)) when a full-width mobile or form commit button is needed.",
		},
		Performance: []string{
			"Hover, press, and disabled states resolve via retained style attributes without rebuilding child elements.",
			"No background timers or per-frame allocations at rest.",
		},
		AINotes: []string{
			"Default choice for any single action. Use ActionButton for async mutations and ConfirmMorph for inline destructive confirmation.",
			"Pass a reactive func() string or *ui.Signal[string] as label to get smooth width and text morphing automatically.",
			"Prefer ButtonOptions.Override.Leading/Trailing for icons rather than wrapping Button in an outer container.",
		},
		Related: []string{"ActionButton", "CopyButton", "ConfirmMorph", "ButtonGroup"},
	},
	"ActionButton": {
		API: []apiRow{
			{"Variant", "ButtonVariant", "Primary", "Visual weight shared with Button."},
			{"Size", "Size", "Medium", "Small (36px), Medium (44px), or Large (50px)."},
			{"LoadingLabel", "string", "label", "Text displayed alongside the spinner during ActionLoading."},
			{"SuccessLabel", "string", `"Done"`, "Text shown with checkmark icon when action returns nil."},
			{"ErrorLabel", "string", `"Failed"`, "Text shown with alert icon when action returns an error."},
			{"ResetAfter", "time.Duration", "2200ms", "Auto-reset delay from Success/Error back to Idle; negative disables."},
			{"MinWidth", "float32", "120", "Minimum width in DIPs to stabilize transitions; negative disables."},
			{"Phase", "*ui.Signal[ActionPhase]", "nil", "Optional external signal for inspecting or driving ActionPhase."},
		},
		Keyboard: []keyRow{
			{"Enter or Space", "Starts the async action when idle; ignored while loading."},
		},
		Accessibility: []string{
			"Marks Busy(true) while ActionLoading so assistive tech announces progress without losing keyboard focus.",
			"Prevents duplicate re-entry clicks while an in-flight goroutine is still active.",
		},
		Motion: []string{
			"Morphs label glyphs and animates width smoothly with Spring.Snappy while swapping Spinner and status icons.",
			"Respects ReduceMotion for press scale, spinner fallback, and width changes.",
		},
		Responsive: []string{
			"MinWidth stabilizes horizontal layout inside toolbars and forms; override via MinWidth: -1 for compact buttons.",
		},
		Performance: []string{
			"Runs the callback off the UI thread and marshals completion back through window.Post with generation + OnCleanup guards.",
		},
		AINotes: []string{
			"Use ActionButton instead of manually wiring a Signal[bool] loading flag around Button.",
			"Always check ctx.Done() inside long-running callbacks so unmounted buttons cancel cleanly.",
		},
		Related: []string{"Button", "ConfirmMorph", "CopyButton"},
	},
	"ConfirmMorph": {
		API: []apiRow{
			{"ConfirmLabel", "string", `"Confirm"`, "Confirmation action label (defaults to \"Delete\" when Destructive is true)."},
			{"CancelLabel", "string", `"Cancel"`, "Secondary abort button label inside the expanded pill."},
			{"Destructive", "bool", "false", "Applies Danger emphasis to the confirm step."},
			{"ConfirmTimeout", "time.Duration", "5s", "Inactivity timeout returning confirming pill to idle; negative disables."},
			{"ResultTimeout", "time.Duration", "2500ms", "Auto-reset delay after Done/Error."},
			{"Size", "Size", "Medium", "Pill height: Small (36px), Medium (40px), or Large (50px)."},
		},
		Keyboard: []keyRow{
			{"Enter or Space", "Opens confirmation controls or activates focused Confirm/Cancel pill."},
			{"Esc", "Cancels confirmation and returns focus to the initial trigger."},
		},
		Accessibility: []string{
			"Keeps focus inside the in-place confirmation group and restores focus to the trigger on Escape or Cancel.",
		},
		Motion: []string{
			"Expands pill width on Spring.Morph while crossfading idle, confirming, pending, and result phases.",
			"Pauses auto-dismiss timers while hovered so users never miss the confirm button.",
		},
		Responsive: []string{
			"Keeps confirmation inline inside tight rows or cards without modal overlay overhead.",
		},
		Performance: []string{
			"Cancels managed timers and in-flight contexts automatically via ui.OnCleanup.",
		},
		AINotes: []string{
			"Prefer ConfirmMorph for quick single-row deletions; use AlertDialog when explaining irreversible impact requires prose.",
		},
		Related: []string{"ActionButton", "AlertDialog", "Button"},
	},
	"CopyButton": {
		API: []apiRow{
			{"Button", "ButtonOptions", "Secondary / Small", "Underlying trigger styling; zero Variant defaults to Secondary, zero Size to Small."},
			{"Success", "string", `"Copied"`, "Temporary label shown after clipboard write succeeds."},
			{"Failure", "string", `"Copy failed"`, "Fallback feedback label if clipboard write fails."},
			{"NotifyToast", "bool", "false", "Emits a confirmation Toast alongside the inline icon morph."},
			{"ResetAfter", "time.Duration", "2s", "Delay before reverting back to the idle copy label and icon."},
		},
		Keyboard: []keyRow{
			{"Enter or Space", "Evaluates text() and writes to the window clipboard."},
		},
		Accessibility: []string{
			"Uses RoleButton; icon-only mode (empty label) automatically sets a default \"Copy\" accessible label.",
		},
		Motion: []string{
			"Cross-morphs the Copy icon into Check and transitions width cleanly under Spring.Snappy.",
		},
		Responsive: []string{
			"Compact Small height fits inside CodeBlock headers, Snippet bars, and table rows.",
		},
		Performance: []string{
			"Evaluates the text closure lazily only when activated.",
		},
		AINotes: []string{
			"Pass a lazy func() string so dynamic tokens or edited buffers copy their latest value at click time.",
		},
		Related: []string{"CodeBlockAndSnippet", "Button", "ActionButton"},
	},
	"Switch": {
		API: []apiRow{
			{"on", "*ui.Signal[bool]", "—", "Caller-owned boolean signal toggled on activation."},
			{"Description", "string", `""`, "Optional muted caption rendered cleanly below the switch label."},
			{"Indicator", "Slot", "Slot{}", "Replaces or augments the default pill track and thumb."},
			{"Override", "Override", "Override{}", "Outer row style and Leading/Trailing content overrides."},
		},
		Keyboard: []keyRow{
			{"Space or Enter", "Toggles the switch value immediately."},
		},
		Accessibility: []string{
			"Built on ui.SwitchBase with RoleSwitch and live Checked state.",
		},
		Motion: []string{
			"Thumb translates across the pill track on Spring.Snappy while track fill transitions through Control.On.",
			"Thumb snaps instantly under ReduceMotion while color transitions remain smooth.",
		},
		Responsive: []string{
			"Description text wraps cleanly in narrow panes while the 38×22px pill stays non-shrinking.",
		},
		Performance: []string{
			"Single retained track and thumb element; state changes trigger paint-only animation.",
		},
		AINotes: []string{
			"Use Switch for instant settings; use Checkbox inside forms committed by a Save/Submit action.",
		},
		Related: []string{"Checkbox", "ToggleGroup", "RadioGroup"},
	},
	"Checkbox": {
		API: []apiRow{
			{"checked", "*ui.Signal[bool]", "—", "Boolean signal for Checkbox; CheckboxState accepts *ui.Signal[ui.CheckState]."},
			{"Description", "string", `""`, "Optional helper text aligned beneath the label."},
			{"Indicator", "Slot", "Slot{}", "Custom check mark container override."},
			{"Override", "Override", "Override{}", "Row styling and Leading/Trailing slots."},
		},
		Keyboard: []keyRow{
			{"Space", "Cycles checkbox state (unchecked ↔ checked, or mixed → checked → unchecked)."},
		},
		Accessibility: []string{
			"Uses RoleCheckBox with AccessMixed support on CheckboxState for parent/child selection trees.",
		},
		Motion: []string{
			"Check glyph scales in with Spring.Snappy; indicator box softens scale to 0.95 on pointer press.",
		},
		Responsive: []string{
			"Indicator stays top-aligned with the first label line when multi-line descriptions wrap.",
		},
		Performance: []string{
			"Zero remakes on toggle; only the glyph scale and border/fill colors animate.",
		},
		AINotes: []string{
			"Use CheckboxState whenever a parent toggle summarizes partial child selection.",
		},
		Related: []string{"Switch", "RadioGroup", "TreeTable"},
	},
	"Tabs": {
		API: []apiRow{
			{"selected", "*ui.Signal[int]", "—", "Zero-based active tab index."},
			{"Label", "string", `""`, "Accessible tablist label announced by screen readers."},
			{"Items", "[]Choice", "nil", "Tab labels, optional Disabled callbacks, and Override slots."},
			{"Style", "[]s.Attr", "nil", "Tray overrides (e.g. BorderWidth(0) or custom Gap on TabsUnderline)."},
		},
		Examples: []exampleSpec{
			{
				Title:    "Underline tabs for page sub-navigation",
				Filename: "tabs_underline.go",
				Code: `tab := ui.NewSignal(0)
kit.TabsUnderline(tab, kit.Choices{
	Label: "Repository sections",
	Items: []kit.Choice{
		{Label: "Overview"},
		{Label: "Commits"},
		{Label: "Releases"},
	},
})`,
			},
		},
		Keyboard: []keyRow{
			{"← or →", "Moves focus and selection across enabled tabs."},
			{"Home or End", "Jumps to the first or last enabled tab."},
		},
		Accessibility: []string{
			"Built on ui.TabsBase with RoleTabList and RoleTab, automatically skipping disabled tabs during keyboard navigation.",
		},
		Motion: []string{
			"Active raised pill (Tabs) and 2px bottom indicator (TabsUnderline) glide smoothly across tab widths on Spring.Snappy.",
			"Under ReduceMotion, the indicator jumps immediately to the newly selected tab on the next frame.",
		},
		Responsive: []string{
			"Intrinsic item sizing keeps compact tabs crisp; combine with ScrollArea for overflowing horizontal tab bars.",
		},
		Performance: []string{
			"Sliding indicator paints directly via Tray Draw + Animated bounds with zero layout reflow or element remounting.",
		},
		AINotes: []string{
			"Use Tabs / TabsUnderline for switching views; use SegmentedControl for mutually exclusive mode toggles.",
		},
		Related: []string{"SegmentedControl", "DocumentTabs", "ToggleGroup"},
	},
	"SegmentedControl": {
		API: []apiRow{
			{"selected", "*ui.Signal[int]", "—", "Zero-based active segment index."},
			{"Label", "string", `""`, "Accessible radio-group label."},
			{"Items", "[]Choice", "nil", "Segment items supporting text, icons, and Disabled callbacks."},
			{"Style", "[]s.Attr", "nil", "Tray attributes (e.g. s.Width(s.Fill) paired with Grow(1) segments)."},
		},
		Keyboard: []keyRow{
			{"← or →", "Selects the previous or next enabled segment."},
			{"Home or End", "Jumps to the first or last enabled segment."},
		},
		Accessibility: []string{
			"Uses RoleRadioGroup and RoleRadio via ui.SegmentedBase so mode switches announce checked state cleanly.",
		},
		Motion: []string{
			"Raised Surface pill glides smoothly between segments via Spring.Snappy, adapting automatically to unequal segment widths.",
			"Jumps immediately on layout resize or under ReduceMotion without jitter.",
		},
		Responsive: []string{
			"Adapts radius cleanly for compact icon-only segments (28px height) as well as standard 36px trays.",
		},
		Performance: []string{
			"Zero allocations per segment switch; Draw-driven indicator avoids mounting/unmounting overlays.",
		},
		AINotes: []string{
			"Ideal for 2–5 compact view modes (Day/Week/Month, List/Grid). Switch to Select above 5 options.",
		},
		Related: []string{"Tabs", "ToggleGroup", "RadioGroup"},
	},
	"TextInput": {
		API: []apiRow{
			{"value", "*ui.Signal[string]", "—", "Two-way reactive text signal."},
			{"Label", "string", `""`, "Accessible field label (also used by Field when paired in Form)."},
			{"Placeholder", "string", `""`, "Muted hint shown when value is empty."},
			{"Style", "[]s.Attr", "nil", "Width, height, or border overrides on the text field."},
		},
		Keyboard: []keyRow{
			{"Enter", "Triggers OnSubmit handler."},
			{"⌘Z or ⌘⇧Z", "Native undo / redo history."},
		},
		Accessibility: []string{
			"Built on ui.TextInputBase with full IME composition, selection, and invalid-state border styling.",
		},
		Motion: []string{
			"Border and background tint transition smoothly over 160ms on hover, focus, and validation error.",
		},
		Responsive: []string{
			"MinWidth(80) prevents collapse inside tight rows while s.Width(s.Fill) spans full form columns.",
		},
		Performance: []string{
			"Retained text layout caches glyph runs; keystrokes update only the reactive text signal.",
		},
		AINotes: []string{
			"Wrap inside kit.Field(label, FieldOptions{State: field}, ...) to connect async/sync validation messages.",
		},
		Related: []string{"SearchInput", "PasswordInput", "TextArea", "FormAndField"},
	},
	"SearchInput": {
		API: []apiRow{
			{"query", "*ui.Signal[string]", "—", "Reactive search string updated on every edit."},
			{"Label", "string", `""`, "Accessible search field name."},
			{"Placeholder", "string", `""`, "Placeholder text shown when query is empty."},
			{"ClearLabel", "string", `"Clear"`, "Accessible label on the trailing clear button (supports i18n/localization)."},
			{"Style", "[]s.Attr", "nil", "Outer shell sizing and spacing overrides."},
		},
		Keyboard: []keyRow{
			{"Esc", "Clears non-empty query first (undoable via ⌘Z); bubbles out when already empty."},
			{"Enter", "Submits the active search query."},
		},
		Accessibility: []string{
			"Marks Search field role, preserves focus on Clear click via KeepFocus(), and honors custom localized ClearLabel.",
		},
		Motion: []string{
			"Search icon brightens on FocusWithin; clear button mounts cleanly only while query is non-empty.",
		},
		Responsive: []string{
			"Compact 34–44px height fits inside sidebars, FilterToolbar strips, and TitleBar search slots.",
		},
		Performance: []string{
			"Clearing via ReplaceText preserves native undo stack without recreating the editor.",
		},
		AINotes: []string{
			"Set ClearLabel for localized apps instead of wrapping or hacking the internal clear button.",
		},
		Related: []string{"TextInput", "FilterToolbar", "CommandPalette"},
	},
	"Select": {
		API: []apiRow{
			{"Label", "string", `""`, "Accessible trigger and listbox label."},
			{"Placeholder", "string", `""`, "Shown when selected value is empty."},
			{"Name", "func(string) string", "nil", "Optional display formatter mapping raw value keys to labels."},
			{"Trigger", "Override", "Override{}", "Trigger button slot and style overrides."},
			{"PanelStyle", "[]s.Attr", "nil", "Menu popup panel width/height constraints."},
			{"Item", "func(string) Override", "nil", "Per-option Leading/Trailing/Content customization."},
		},
		Keyboard: []keyRow{
			{"Space or ↓", "Opens the option popup menu."},
			{"↑ or ↓", "Navigates highlighted options."},
			{"Enter", "Commits highlighted option and closes popup."},
			{"Esc", "Closes popup and returns focus to trigger."},
		},
		Accessibility: []string{
			"Built on ui.SelectBase with popup focus management, aria-expanded, and checkmark selection cues.",
		},
		Motion: []string{
			"Chevron rotates smoothly while floating panel fades and slides in on Spring.Snappy.",
		},
		Responsive: []string{
			"Popup flips automatically above or below the trigger to stay inside window bounds.",
		},
		Performance: []string{
			"Menu items mount lazily only while the popup is open.",
		},
		AINotes: []string{
			"Prefer Select for 5+ options; use SegmentedControl or RadioGroup when 2–4 options should stay visible.",
		},
		Related: []string{"MultiSelect", "Combobox", "DropdownMenu"},
	},
	"MultiSelect": {
		API: []apiRow{
			{"selected", "*ui.Signal[[]string]", "—", "Slice signal holding all selected values."},
			{"Label", "string", `""`, "Accessible trigger and multi-select popup label."},
			{"Placeholder", "string", `""`, "Shown when no items are selected."},
			{"Name", "func(string) string", "nil", "Maps item values to human-readable labels."},
			{"PanelStyle", "[]s.Attr", "nil", "Popup container width/max-height overrides."},
		},
		Keyboard: []keyRow{
			{"Space or ↓", "Opens the checklist popup."},
			{"Enter or Space", "Toggles the highlighted option without closing the menu."},
			{"Esc", "Dismisses the popup and returns focus to trigger."},
		},
		Accessibility: []string{
			"Uses ui.SelectBaseMultiple with multi-selectable checklist rows and live comma-joined trigger summary.",
		},
		Motion: []string{
			"Popup enters/exits with Spring.Snappy pose + opacity while row checkmarks toggle crisply.",
		},
		Responsive: []string{
			"Trigger summary clips cleanly with single-line ellipsis inside constrained form columns.",
		},
		Performance: []string{
			"Uses ui.NewSignalFunc slice equality semantics cleanly when values are added or removed.",
		},
		AINotes: []string{
			"Use MultiSelect for fixed option sets; use TagInput when users also type freeform tags.",
		},
		Related: []string{"Select", "TagInput", "FilterToolbar"},
	},
	"Combobox": {
		API: []apiRow{
			{"selected", "*ui.Signal[string]", "—", "Committed selection signal."},
			{"values", "ui.ListValue[string]", "—", "Filterable suggestion list."},
			{"Label", "string", `""`, "Accessible combobox label."},
			{"Placeholder", "string", `""`, "Input placeholder while empty."},
			{"Style", "[]s.Attr", "nil", "Shell width and spacing attributes."},
		},
		Keyboard: []keyRow{
			{"Type", "Filters matching options in real time."},
			{"↑ or ↓", "Moves highlight across filtered options."},
			{"Enter", "Commits highlighted option."},
			{"Esc", "Closes suggestion list."},
		},
		Accessibility: []string{
			"Pairs an editable TextInputBase with a keyboard-navigable suggestion popup and active highlight announcements.",
		},
		Motion: []string{
			"Dropdown panel opens and closes on Spring.Snappy without stealing text cursor focus.",
		},
		Responsive: []string{
			"Popup width matches the trigger shell and flips vertically near viewport edges.",
		},
		Performance: []string{
			"Incremental case-insensitive filtering runs synchronously in O(n) for typical option lists.",
		},
		AINotes: []string{
			"Choose Combobox for searchable single selection; choose Autocomplete when freeform values are allowed.",
		},
		Related: []string{"Autocomplete", "Select", "TagInput"},
	},
	"TagInput": {
		API: []apiRow{
			{"tags", "*ui.Signal[[]string]", "—", "Signal holding committed tag strings."},
			{"suggestions", "ui.ListValue[string]", "—", "Optional autocomplete suggestions while typing."},
			{"Label", "string", `""`, "Accessible input label."},
			{"Placeholder", "string", `""`, "Hint displayed when draft is empty."},
			{"Style", "[]s.Attr", "nil", "Outer shell width and padding overrides."},
		},
		Keyboard: []keyRow{
			{"Enter or ,", "Commits trimmed draft as a new tag chip (deduplicated)."},
			{"Backspace", "Removes the last tag when draft text is empty."},
			{"↑ or ↓", "Navigates suggestion popup items."},
		},
		Accessibility: []string{
			"Each tag chip exposes an explicit remove button labeled with the tag name for screen reader clarity.",
		},
		Motion: []string{
			"Tag chips wrap smoothly and pop in with subtle spring entry transitions.",
		},
		Responsive: []string{
			"Wrap(true) flow automatically breaks tag pills onto subsequent lines inside narrow containers.",
		},
		Performance: []string{
			"Deduplicates and clones slices with slices.Clip to avoid aliasing signal slices in place.",
		},
		AINotes: []string{
			"Attach .Query(sig) if you need to observe or seed the draft input separately from committed tags.",
		},
		Related: []string{"MultiSelect", "Combobox", "ChipGroup"},
	},
	"Slider": {
		API: []apiRow{
			{"value", "*ui.Signal[float64]", "—", "Reactive numeric value between Min and Max."},
			{"Label", "string", `""`, "Accessible slider label."},
			{"Min", "float64", "0", "Minimum bound."},
			{"Max", "float64", "0", "Maximum bound."},
			{"Step", "float64", "0", "Step increment; 0 enables smooth continuous dragging."},
			{"Style", "[]s.Attr", "nil", "Track width overrides."},
		},
		Keyboard: []keyRow{
			{"← or ↓", "Decrements value by Step (or 1% when continuous)."},
			{"→ or ↑", "Increments value by Step."},
			{"PageUp or PageDown", "Steps by a larger increment."},
			{"Home or End", "Jumps to Min or Max."},
		},
		Accessibility: []string{
			"Built on ui.SliderBase with RoleSlider, Range(min, max, val), and RTL-aware directionality.",
		},
		Motion: []string{
			"Thumb expands subtly on hover/drag and snaps cleanly under ReduceMotion.",
		},
		Responsive: []string{
			"MinWidth(80) ensures usable drag target; expand with s.Width(s.Fill) inside inspector panels.",
		},
		Performance: []string{
			"Track and active fill paint directly in Painter.Draw without child element churn on every drag pixel.",
		},
		AINotes: []string{
			"Use RangeSlider for min/max intervals, or ScrubInput when numeric precision matters more than visual track length.",
		},
		Related: []string{"ScrubInput", "NumberInput", "ProgressAndMeter"},
	},
	"DataTable": {
		API: []apiRow{
			{"Label", "string", `""`, "Accessible table region label."},
			{"RowHeight", "float32", "48", "Fixed row height in DIPs used for virtual scroll math."},
			{"HeaderStyle", "[]style.Attr", "nil", "Header row style overrides."},
			{"RowStyle", "[]style.Attr", "nil", "Per-row surface/border overrides."},
			{"Empty", "func()", "nil", "Fallback view rendered when row list is empty."},
			{"Borderless", "bool", "false", "Omits outer rounded border for embedded card tables."},
		},
		Keyboard: []keyRow{
			{"↑ or ↓", "Moves row focus/selection vertically across virtualized rows."},
			{"Enter or Space", "Activates the focused row or header sort column."},
		},
		Accessibility: []string{
			"Built on ui.Table with column headers, sortable announcements, and full keyboard row traversal.",
		},
		Motion: []string{
			"Row hover highlights transition smoothly over 160ms; sort direction indicators swap crisply.",
		},
		Responsive: []string{
			"Supports horizontal column sizing, MinWidth constraints, and automatic scrollbars on narrow viewports.",
		},
		Performance: []string{
			"Virtualizes 10,000+ rows in O(visible) by rendering only rows intersecting the scroll viewport.",
		},
		AINotes: []string{
			"Keep RowHeight fixed so virtualized scroll offsets stay O(1) even for massive datasets.",
		},
		Related: []string{"TreeTable", "VirtualList", "FilterToolbar"},
	},
	"TreeTable": {
		API: []apiRow{
			{"roots", "ui.ListValue[Item]", "—", "Top-level slice or reactive source of root items."},
			{"children", "func(Item) []Item", "nil", "Return nil for pending children or an empty slice for a leaf."},
			{"HasChildren", "func(Item) bool", "nil", "Allow expansion before children arrive from a loader or an external source."},
			{"TreeTableCell", "Expanded, HasChildren, Loading, LoadError", "—", "Read these functions in bindings so retained cells update, e.g. ui.Show(cell.Loading, renderSpinner)."},
			{"Selectable", "bool", "false", "Enables row selection checkboxes and select-all header toggle."},
			{"Selected", "*ui.Set[Key]", "nil", "Caller-owned selection set."},
			{"Expanded", "*ui.Set[Key]", "nil", "Caller-owned expanded node key set."},
			{"Sort", "*ui.Signal[ui.SortOrder]", "nil", "Reactive active sort column and direction."},
			{"LoadChildren", "func(context.Context, Item) ([]Item, error)", "nil", "Up to four loads per table. Honor context cancellation when a branch closes."},
			{"ShowFooter", "bool", "false", "Displays selection summary and optional Reset button."},
			{"RowHeight", "float32", "44", "Fixed row height in DIPs for virtual list rendering."},
		},
		Keyboard: []keyRow{
			{"↑ or ↓", "Moves across visible tree rows."},
			{"← or →", "Collapses or expands the active parent node."},
			{"Enter or Space", "Toggles selection or triggers OnActivate."},
		},
		Accessibility: []string{
			"Exposes tree-grid indentation, tri-state CheckboxState select-all, and per-row RowLabel announcements.",
		},
		Motion: []string{
			"Disclosure chevrons rotate smoothly on Spring.Snappy while existing rows stay mounted in place.",
		},
		Responsive: []string{
			"Truncates deep labels cleanly with SingleLine ellipsis while preserving numeric column alignment.",
		},
		Performance: []string{
			"Flattens visible tree lines into a keyed virtualized ui.List with in-flight async deduplication.",
		},
		AINotes: []string{
			"Provide deterministic Key(Item) IDs so expanding/collapsing nodes preserves row state and chevron motion.",
		},
		Related: []string{"DataTable", "TreeView", "VirtualList"},
	},
	"Dialog": {
		API: []apiRow{
			{"open", "*ui.Signal[bool]", "—", "Controls modal visibility; ESC and backdrop click set it false."},
			{"Title", "string", `""`, "Modal heading rendered in the top bar."},
			{"Description", "string", `""`, "Optional supporting subtitle below Title."},
			{"HideClose", "bool", "false", "Hides the top-right dismiss X button."},
			{"CloseLabel", "string", `"Close"`, "Accessible label for the dismiss button."},
			{"Footer", "func()", "nil", "Bottom action bar builder (typically Cancel + Primary confirm)."},
		},
		Keyboard: []keyRow{
			{"Esc", "Closes the dialog and restores focus to the opener."},
			{"Tab", "Traps keyboard focus inside the active dialog surface."},
		},
		Accessibility: []string{
			"Built on ui.DialogBase with modal focus trapping, aria-labelledby, and automatic focus restoration.",
		},
		Motion: []string{
			"Panel scales from 0.96 and fades in on Spring.Snappy while backdrop dims smoothly.",
		},
		Responsive: []string{
			"Clamps width to window bounds with safe viewport margins on compact windows.",
		},
		Performance: []string{
			"Content builds only while open is true (and during exit transition).",
		},
		AINotes: []string{
			"Use AlertDialog for destructive confirmations requiring explicit Cancel/Confirm semantics, or Sheet/Drawer for side panels.",
		},
		Related: []string{"AlertDialog", "Sheet", "Drawer"},
	},
	"Sheet": {
		API: []apiRow{
			{"open", "*ui.Signal[bool]", "—", "Controls sheet open state."},
			{"Title", "string", `""`, "Sheet header title."},
			{"Description", "string", `""`, "Optional subtitle beneath Title."},
			{"HideClose", "bool", "false", "Hides the top-right dismiss button."},
			{"CloseLabel", "string", `"Close"`, "Accessible label for the dismiss button."},
			{"Footer", "func()", "nil", "Sticky footer slot for form submit/cancel actions."},
			{"Style", "[]style.Attr", "nil", "Custom panel width, max-height, or padding overrides."},
		},
		Keyboard: []keyRow{
			{"Esc", "Dismisses the sheet and restores trigger focus."},
			{"Tab", "Cycles focus within the sheet content."},
		},
		Accessibility: []string{
			"Modal focus trap and screen-reader dialog role match Dialog while anchoring to the bottom viewport edge.",
		},
		Motion: []string{
			"Slides upward from the bottom viewport edge on Spring.Smooth and supports vertical grabber/header drag-to-dismiss with spring snap-back.",
		},
		Responsive: []string{
			"Caps width cleanly on wide desktops and adapts to narrow windows without horizontal overflow.",
		},
		Performance: []string{
			"Mounts body subtree on open only.",
		},
		AINotes: []string{
			"Use Sheet for inspect/edit workflows alongside main content; use Dialog for focused tasks.",
		},
		Related: []string{"Drawer", "Dialog", "SplitPane"},
	},
	"Drawer": {
		API: []apiRow{
			{"open", "*ui.Signal[bool]", "—", "Reactive boolean open state."},
			{"Side", "DrawerSide", "DrawerRight", "Edge attachment: DrawerRight, DrawerLeft, DrawerTop, or DrawerBottom."},
			{"Label", "string", `""`, "Accessible drawer region label."},
			{"Style", "[]style.Attr", "nil", "Custom width/padding overrides (e.g. Sidebar drawer width 280)."},
		},
		Keyboard: []keyRow{
			{"Esc", "Closes the drawer and returns focus to the toggle button."},
		},
		Accessibility: []string{
			"Acts as a modal overlay with backdrop dimming and keyboard focus containment.",
		},
		Motion: []string{
			"Edge-anchored slide + backdrop fade tuned with Spring.Responsive.",
		},
		Responsive: []string{
			"Used automatically in Gallery below 780px as the compact navigation sidebar drawer.",
		},
		Performance: []string{
			"Unmounts overlay subtree cleanly when closed.",
		},
		AINotes: []string{
			"Pair Drawer with responsive width checks (< 780px) to collapse desktop SplitPane sidebars cleanly.",
		},
		Related: []string{"Sheet", "Sidebar", "Scaffold"},
	},
	"ToastStack": {
		API: []apiRow{
			{"Position", "ToastPosition", "ToastBottomRight", "Anchor corner or edge: ToastBottomRight, ToastBottomLeft, ToastBottomCenter, ToastTopRight, ToastTopCenter, or ToastTopLeft."},
			{"VisibleCount", "int", "3", "Maximum stacked cards visible before collapsing into deck peek."},
			{"CloseLabel", "string", `"Dismiss"`, "Accessible label for each toast close button."},
			{"Body", "func(ui.Toast) Slot", "nil", "Optional custom toast body renderer."},
		},
		Keyboard: []keyRow{
			{"Esc", "Dismisses focused toast notification."},
		},
		Accessibility: []string{
			"Announces transient feedback via polite status regions without stealing user typing focus.",
		},
		Motion: []string{
			"Stacked deck compresses background cards in scale and Y offset with smooth spring entry/exit.",
		},
		Responsive: []string{
			"Constrains card width on narrow windows and keeps corner padding consistent.",
		},
		Performance: []string{
			"Dispatches directly via ui.Current().AddToast(...) with zero global allocations.",
		},
		AINotes: []string{
			"Mount ToastStack once near the root of KitProvider / Scaffold, then trigger toasts from anywhere via ui.Current().AddToast.",
		},
		Related: []string{"Alert", "Banner", "NotificationCenter"},
	},
	"CommandPalette": {
		API: []apiRow{
			{"state", "*command.State", "—", "Caller-owned palette state holding Open, Query, and Placeholder."},
			{"items", "ui.ListValue[command.Item]", "—", "Flat or grouped items built with GroupCommands(...)."},
			{"choose", "func(string)", "—", "Callback invoked with the selected item ID."},
		},
		Keyboard: []keyRow{
			{"⌘ + K", "Toggles the command palette open from anywhere in the window."},
			{"↑ or ↓", "Moves active item selection across groups."},
			{"Enter", "Executes the selected command ID and closes the palette."},
			{"Esc", "Clears query or dismisses the command palette."},
		},
		Accessibility: []string{
			"Auto-focuses the search field on open, announces filtered match count, and restores focus on close.",
		},
		Motion: []string{
			"Enters with crisp scale + opacity spring and smooth list updates during filtering.",
		},
		Responsive: []string{
			"Centers horizontally with max width ~620px and scrollable results on short viewports.",
		},
		Performance: []string{
			"Resets query automatically on close and filters groups efficiently without recreating dialog chrome.",
		},
		AINotes: []string{
			"Use kit.GroupCommands(groups...) to organize Actions, Navigation, and Theme presets cleanly.",
		},
		Related: []string{"SearchInput", "Dialog", "DropdownMenu"},
	},
	"TitleBar": {
		API: []apiRow{
			{"Title", "string", `""`, "Centered window title string (ignored when Center slot is provided)."},
			{"Span", "TitleBarSpan", "SpanWindow", "Controls window edge span and traffic-light clearance: SpanWindow, SpanStart, or SpanEnd."},
			{"MinHeight", "float32", "52", "Bar height in DIPs matching macOS unified titlebar metrics."},
			{"Borderless", "bool", "false", "Omits the 1px bottom hairline border."},
			{"Embedded", "bool", "false", "Ignores host window traffic-light insets for nested app previews."},
			{"Leading / Center / Trailing", "func()", "nil", "Slot builders for navigation, title/search, and window actions."},
		},
		Keyboard: []keyRow{
			{"Tab", "Moves focus across interactive Leading and Trailing toolbar controls."},
		},
		Accessibility: []string{
			"Applies RoleBanner / chrome semantics and preserves window drag regions around interactive buttons.",
		},
		Motion: []string{
			"Dims title text smoothly when the window loses active focus.",
		},
		Responsive: []string{
			"Automatically clears macOS traffic lights (Left inset) and Windows/Linux caption controls, supporting RTL mirroring.",
		},
		Performance: []string{
			"Static chrome layout with reactive active/vibrancy theme bindings.",
		},
		AINotes: []string{
			"Always set Embedded: true when rendering simulated desktop window TitleBars inside cards or gallery previews.",
		},
		Related: []string{"Scaffold", "ToolbarAndStatusBar", "Sidebar"},
	},
	"Scaffold": {
		API: []apiRow{
			{"TitleBar", "TitleBarOptions", "TitleBarOptions{}", "Top chrome configuration."},
			{"FullWidthTitleBar", "bool", "false", "Spans TitleBar across both Sidebar and main content columns."},
			{"Sidebar", "func()", "nil", "Left navigation pane builder."},
			{"SidebarCollapsed", "*ui.Signal[bool]", "nil", "Optional controlled sidebar collapse state."},
			{"Inspector", "func()", "nil", "Right utility/TOC pane builder."},
			{"InspectorCollapsed", "*ui.Signal[bool]", "nil", "Optional controlled inspector collapse state."},
			{"Embedded", "bool", "false", "Forwards Embedded mode to TitleBar for in-app window frames."},
		},
		Keyboard: []keyRow{
			{"Tab", "Navigates across TitleBar, Sidebar, main stage, and Inspector regions."},
		},
		Accessibility: []string{
			"Separates landmark regions cleanly and collapses compact Drawer on narrow viewports with Escape support.",
		},
		Motion: []string{
			"SplitPane collapse/expand and compact Drawer slide smoothly while honoring ReduceMotion.",
		},
		Responsive: []string{
			"Switches left sidebar into an overlay Drawer below mobile breakpoints while keeping desktop collapse state isolated.",
		},
		Performance: []string{
			"Uses SplitPane and retained region slots so toggling sidebars never remounts center content.",
		},
		AINotes: []string{
			"Use Scaffold as the top-level desktop shell inside KitProvider, or with Embedded: true for multi-pane app previews.",
		},
		Related: []string{"TitleBar", "Sidebar", "SplitPane", "Drawer"},
	},
	"LineChart": {
		API: []apiRow{
			{"Title / Subtitle", "string", `""`, "Optional card header title and muted description."},
			{"Unit", "string", `""`, "Unit suffix appended to tooltip and axis readouts."},
			{"Height", "float32", "220", "Plot area height in DIPs."},
			{"Curve", "chart.Curve", "CurveMonotone", "Interpolation mode: CurveMonotone or CurveLinear."},
			{"HideLegend", "bool", "false", "Hides interactive series toggle pills."},
			{"OnHover", "func(int)", "nil", "Callback fired with scrubbed point index (-1 when cleared)."},
		},
		Keyboard: []keyRow{
			{"← or →", "Scrubs data points horizontally across the chart."},
			{"Home or End", "Jumps scrub cursor to first or last data point."},
			{"Esc", "Clears active scrub selection."},
		},
		Accessibility: []string{
			"Supports full keyboard scrubbing alongside pointer hover and toggles series visibility via accessible pills.",
		},
		Motion: []string{
			"Follows pointer scrub cursor cleanly via beta.13 TooltipFollowsPointer with zero layout jitter.",
		},
		Responsive: []string{
			"Fills available container width and adapts tick spacing cleanly across narrow and wide cards.",
		},
		Performance: []string{
			"Backed by MyGo's native GPU-accelerated ui/chart Plot with Oklab series colors.",
		},
		AINotes: []string{
			"Provide LinePoint.AxisLabel for concise X-axis ticks and LinePoint.Label for rich tooltip dates.",
		},
		Related: []string{"BarChart", "Sparkline", "DonutChart"},
	},
	"BarChart": {
		API: []apiRow{
			{"Title / Subtitle", "string", `""`, "Header title and subtitle."},
			{"Stacked", "bool", "false", "Stacks BarSeries vertically via chart.Stack instead of grouping side by side."},
			{"ShowAverage", "bool", "false", "Draws a dashed mean reference line across single-series bars."},
			{"Series", "[]BarSeries", "nil", "Multi-series definitions with Key, Label, and optional Oklab Color."},
			{"Height", "float32", "220", "Chart canvas height in DIPs."},
		},
		Keyboard: []keyRow{
			{"← or →", "Moves active bar highlight across categories."},
			{"Home or End", "Jumps to the first or last category bar."},
		},
		Accessibility: []string{
			"Keyboard focusable chart region with interactive legend toggles and high-contrast hover readouts.",
		},
		Motion: []string{
			"Hover highlights and legend series toggles update cleanly without layout shifts.",
		},
		Responsive: []string{
			"Scales band widths proportionally within parent width.",
		},
		Performance: []string{
			"Uses Painter.FillRadii and ui/chart Band/Linear scales for crisp top-rounded native bars.",
		},
		AINotes: []string{
			"Pass BarDatum.Values + BarChartOptions.Series for grouped or stacked comparisons.",
		},
		Related: []string{"LineChart", "DonutChart", "ActivityHeatmap"},
	},
	"TextReveal": {
		API: []apiRow{
			{"text", "string", "—", "Source text split by words (RevealByWord) or newlines (RevealByLine)."},
			{"Mode", "TextRevealMode", "RevealByWord", "Stagger granularity: RevealByWord or RevealByLine."},
			{"Replay", "*ui.Signal[int]", "nil", "Changing this signal replays the staggered entrance."},
			{"Stagger", "time.Duration", "40ms / 80ms", "Per-chunk stagger delay (40ms words, 80ms lines)."},
			{"OffsetY", "float32", "8", "Initial Y translation in DIPs before rising into place."},
		},
		Accessibility: []string{
			"Groups revealed chunks under RoleGroup with the full text string as its accessible Label.",
		},
		Motion: []string{
			"Animates each word or line via ui.LiveOpacity and ui.LivePose(AnimatedPose{Y}) with staggered Spring.Smooth.",
			"Under ReduceMotion, all chunks render immediately at full opacity with zero displacement.",
		},
		Responsive: []string{
			"Word mode wraps naturally across container widths using Row + Wrap(true).",
		},
		Performance: []string{
			"Drives per-chunk opacity and Y translation at paint time (LivePose/LiveOpacity) without triggering layout passes.",
		},
		AINotes: []string{
			"Pass a Replay *ui.Signal[int] when embedding TextReveal in interactive previews or onboarding steps.",
		},
		Related: []string{"TextMorph", "SlotText", "TextShimmer"},
	},
	"TextMorph": {
		API: []apiRow{
			{"text", "func() string", "—", "Reactive string callback observed for morphing transitions."},
			{"Animation", "ui.Animation", "Spring.Morph", "Spring or curve driving glyph travel and width morph."},
			{"Style", "[]s.Attr", "nil", "Outer clipped box attributes."},
			{"TextStyle", "[]s.Attr", "nil", "Typography attributes applied to the inner ui.Text."},
		},
		Accessibility: []string{
			"Exposes the current resolved string cleanly via native ui.Text.",
		},
		Motion: []string{
			"Uses beta.13 ContentTransition{Morph: true} to move shared characters smoothly while springing container width.",
			"Degrades cleanly to a plain opacity fade with instant width update under ReduceMotion.",
		},
		Responsive: []string{
			"Shrink-wraps tightly via Width(s.Fit) and Overflow(s.Clip) inside inline headers and buttons.",
		},
		Performance: []string{
			"Glyph morphing runs inside MyGo's paint-time content motion track without recreating elements.",
		},
		AINotes: []string{
			"Note that kit.Button already wires text morphing automatically when passed a func() string or *ui.Signal[string].",
		},
		Related: []string{"TextReveal", "SlotText", "Button"},
	},
	"SlotText": {
		API: []apiRow{
			{"text", "func() string", "—", "Reactive string callback triggering vertical slot rolls on change."},
			{"Direction", "SlotTextDirection", "SlotUp", "Roll direction: SlotUp or SlotDown."},
			{"OffsetY", "float32", "18", "Vertical travel distance in DIPs inside the clipped viewport."},
			{"Style", "[]s.Attr", "nil", "Clipped slot wrapper attributes."},
			{"TextStyle", "[]s.Attr", "nil", "Typography attributes (defaults to tabular-nums)."},
		},
		Accessibility: []string{
			"Marks the exiting ghost text AccessHidden(true) so screen readers read only the live current value.",
		},
		Motion: []string{
			"Slides outgoing text out and incoming text in concurrently via LivePose(Y) + LiveOpacity inside Overflow(s.Clip).",
			"Replaces text immediately with zero movement when ReduceMotion is active.",
		},
		Responsive: []string{
			"Animates wrapper width smoothly on Spring.Snappy when text length changes (e.g. 99 → 100).",
		},
		Performance: []string{
			"Uses paint-time LivePose/LiveOpacity and unmounts the exiting ghost layer as soon as outOp reaches 0.",
		},
		AINotes: []string{
			"Ideal for live queue counters, worker counts, and short state words; use AnimatedCounter for large interpolated numbers.",
		},
		Related: []string{"AnimatedCounter", "TextMorph", "TextReveal"},
	},
	"TextShimmer": {
		API: []apiRow{
			{"text", "ui.StringValue", "—", "Static or reactive status text."},
			{"Active", "func() bool", "nil", "When false, settles shimmer to solid Foreground text."},
			{"Duration", "time.Duration", "1800ms", "Light-sweep cycle duration."},
			{"Style", "[]s.Attr", "nil", "Text typography overrides."},
		},
		Accessibility: []string{
			"Preserves readable text semantics and settles to solid TextSecondary under ReduceMotion.",
		},
		Motion: []string{
			"GPU/CPU shader ColorEffect sweeps a calibrated highlight band across glyphs continuously while Active.",
			"Stops animation loop automatically when inactive, unmounted, or ReduceMotion is enabled.",
		},
		Responsive: []string{
			"NoWrap single-line text fits inside compact AI thinking bars and TreeTable loading rows.",
		},
		Performance: []string{
			"Single shader pass without duplicating text nodes.",
		},
		AINotes: []string{
			"Use TextShimmer in AI reasoning indicators and ChatThread Typing banners.",
		},
		Related: []string{"ChatThread", "TextReveal", "SkeletonAndLoading"},
	},
	"AnimatedCounter": {
		API: []apiRow{
			{"value", "ui.FloatValue", "—", "Static number, func() float64, *ui.Signal[float64], or *ui.Memo[float64]."},
			{"Label", "string", `""`, "Optional muted label above the numeric readout."},
			{"Prefix / Suffix", "string", `""`, "Currency or unit strings (e.g. \"$\", \" ms\")."},
			{"Decimals", "int", "0", "Fixed decimal places."},
			{"NoComma", "bool", "false", "Disables thousands comma grouping."},
		},
		Accessibility: []string{
			"Renders tabular-nums (FontFeatures(\"tnum\")) so digits stay readable and never shift width mid-count.",
		},
		Motion: []string{
			"Smoothly interpolates from previous value to new target on Spring.Smooth, snapping immediately under ReduceMotion.",
		},
		Responsive: []string{
			"NoWrap readout fits cleanly inside KPI metric cards and dashboard headers.",
		},
		Performance: []string{
			"Skips Watch registration completely when passed a static numeric constant.",
		},
		AINotes: []string{
			"Use AnimatedCounter for large KPI totals; use SlotText for discrete state words or step-by-step slot rolls.",
		},
		Related: []string{"SlotText", "ProgressAndMeter", "KpiDrilldown"},
	},
}

func enrichCatalogDocs(catalog *galleryCatalog) {
	if catalog == nil {
		return
	}
	for _, cat := range catalog.Categories {
		enrichCategoryPages(catalog, cat.Pages, cat.Title, "Component")
	}
	for _, cat := range catalog.BlockCategories {
		enrichCategoryPages(catalog, cat.Pages, cat.Title, "Block")
	}
	for _, cat := range catalog.ScreenCategories {
		enrichCategoryPages(catalog, cat.Pages, cat.Title, "Screen")
	}
}

func enrichCategoryPages(catalog *galleryCatalog, pages []*docPage, category, kind string) {
	for idx, p := range pages {
		if rich, ok := coreRichDocs[p.ID]; ok {
			if len(rich.API) > 0 {
				p.API = rich.API
			}
			if len(rich.Keyboard) > 0 {
				p.Keyboard = rich.Keyboard
			}
			if len(rich.Examples) > 0 {
				p.Examples = rich.Examples
			}
			p.Accessibility = rich.Accessibility
			p.Motion = rich.Motion
			p.Responsive = rich.Responsive
			p.Performance = rich.Performance
			p.AINotes = rich.AINotes
			p.Related = rich.Related
		}

		if len(p.Accessibility) == 0 {
			p.Accessibility = defaultAccessibilityFor(p, category, kind)
		}
		if len(p.Motion) == 0 {
			p.Motion = defaultMotionFor(p, category, kind)
		}
		if len(p.Responsive) == 0 {
			p.Responsive = defaultResponsiveFor(category, kind)
		}
		if len(p.Performance) == 0 {
			p.Performance = defaultPerformanceFor(category, kind)
		}
		if len(p.AINotes) == 0 {
			p.AINotes = defaultAINotesFor(p, category, kind)
		}
		if len(p.Related) == 0 {
			p.Related = defaultRelatedFor(catalog, pages, idx, p, kind)
		}
	}
}

func defaultAccessibilityFor(p *docPage, category, kind string) []string {
	var notes []string
	if p.A11yNote != "" {
		notes = append(notes, p.A11yNote)
	}
	switch kind {
	case "Block":
		notes = append(notes,
			"Composes accessible mygoui primitives with semantic headings, labeled interactive triggers, and focus rings.",
			"Maintains calibrated Oklab text and border contrast across both Light and Dark themes.",
		)
	case "Screen":
		notes = append(notes,
			"Organizes workspace landmarks cleanly across TitleBar, Sidebar, main stage, and Inspector panels.",
			"Supports keyboard navigation across interactive controls and Escape dismissal for dialogs and overlays.",
		)
	default:
		switch category {
		case "Controls", "Inputs & Form", "Pickers", "Dates & Color":
			if len(notes) == 0 {
				notes = append(notes, "Uses native MyGo widget roles, focus rings, and disabled semantics out of the box.")
			}
			notes = append(notes, "Supports .Label(...) overrides for icon-only or compact triggers.")
		case "Tables & Lists":
			if len(notes) == 0 {
				notes = append(notes, "Exposes structured list/table roles, keyboard row traversal, and accessible header labels.")
			}
			notes = append(notes, "Preserves contrast across selected, hovered, and focused row states.")
		case "Overlays & Menus":
			if len(notes) == 0 {
				notes = append(notes, "Traps or manages overlay keyboard focus and restores focus to the trigger element on close.")
			}
			notes = append(notes, "Dismisses reliably via Escape or explicit close action.")
		case "Charts":
			if len(notes) == 0 {
				notes = append(notes, "Supports keyboard scrubbing and accessible legend toggles without relying solely on color.")
			}
		default:
			if len(notes) == 0 {
				notes = append(notes, "Follows MyGo accessibility tree conventions with calibrated Oklab contrast across Light and Dark palettes.")
			}
		}
	}
	return notes
}

func defaultMotionFor(p *docPage, category, kind string) []string {
	switch kind {
	case "Block":
		return []string{
			"Uses MotionTokens springs (Snappy/Smooth) for interactive card transitions, tabs, and filter updates.",
			"Honors ReduceMotion across all nested kit controls without halting functional state updates.",
		}
	case "Screen":
		return []string{
			"Transitions workspace views, sidebars, and embedded dialogs crisply while respecting ReduceMotion.",
		}
	}
	switch category {
	case "Overlays & Menus":
		return []string{
			"Enters and exits with Spring.Snappy scale/slide and opacity fade.",
			"Under ReduceMotion, positional slides flatten to clean fades.",
		}
	case "Charts":
		return []string{
			"Pointer and keyboard scrub indicators track cleanly with zero layout reflow.",
		}
	case "Motion & Media":
		return []string{
			"Choreographed with MotionTokens springs and LivePose/LiveOpacity paint-time tracks.",
			"Automatically settles or reduces displacement when ReduceMotion is enabled.",
		}
	default:
		return []string{
			"Interactive hover, focus, and selection states transition via MotionTokens defaults.",
			"Respects ReduceMotion preferences window-wide via KitProvider.",
		}
	}
}

func defaultResponsiveFor(category, kind string) []string {
	switch kind {
	case "Block":
		return []string{
			"Uses wrapping flex rows and basis sizing so multi-card blocks reflow cleanly on both desktop and phone widths.",
		}
	case "Screen":
		return []string{
			"Adapts embedded Scaffold panes cleanly across full 1004px desktop stages and 390px phone preview frames.",
		}
	}
	switch category {
	case "Tables & Lists", "Developer":
		return []string{
			"Expands to fill available width with MinWidth(0) constraints and smooth horizontal/vertical scrollbars on compact viewports.",
		}
	case "Desktop & Shell":
		return []string{
			"Adjusts insets automatically for window controls, RTL direction, and compact breakpoints.",
		}
	default:
		return []string{
			"Sizes cleanly inside flex Rows and Columns; accepts Style([]s.Attr) overrides for Fill or fixed widths.",
		}
	}
}

func defaultPerformanceFor(category, kind string) []string {
	switch kind {
	case "Block", "Screen":
		return []string{
			"Holds view state in fine-grained ui.Signal values so user interactions update only affected bindings without remounting.",
		}
	}
	switch category {
	case "Tables & Lists", "Developer":
		return []string{
			"Virtualizes large collections and caches text layouts so scrolling and filtering stay responsive.",
		}
	case "Charts":
		return []string{
			"Renders directly onto MyGo's retained GPU canvas via ui/chart and Painter primitives.",
		}
	default:
		return []string{
			"Retained element tree updates dynamically via bindings with zero unnecessary widget reconstruction.",
		}
	}
}

func defaultAINotesFor(p *docPage, category, kind string) []string {
	switch kind {
	case "Block":
		return []string{
			fmt.Sprintf("Use %s as a reference composition combining mygoui tokens, controls, and signal state.", p.Title),
			"Copy the Go snippet above or adapt its signal model directly into your application view.",
		}
	case "Screen":
		return []string{
			fmt.Sprintf("Demonstrates full desktop application wiring for %s inside an embedded kit.Scaffold.", p.Title),
			"Keep Embedded: true on simulated sub-window TitleBars so host traffic-light insets do not shift inner toolbars.",
		}
	}
	return []string{
		fmt.Sprintf("Import kit \"github.com/Cyenoch/mygoui/uiarc\" and wrap your window root in kit.KitProvider to supply %s tokens automatically.", p.Title),
		"Keep mutable state in caller-owned ui.Signal values and pass reactive readers rather than rebuilding the view tree.",
	}
}

func defaultRelatedFor(catalog *galleryCatalog, siblingPages []*docPage, idx int, p *docPage, kind string) []string {
	var out []string
	add := func(id string) {
		if id == "" || id == p.ID {
			return
		}
		for _, existing := range out {
			if existing == id {
				return
			}
		}
		if _, target := catalog.findAny(id); target != nil {
			out = append(out, id)
		}
	}
	// Neighbors in same category
	if idx > 0 {
		add(siblingPages[idx-1].ID)
	}
	if idx+1 < len(siblingPages) {
		add(siblingPages[idx+1].ID)
	}
	if idx+2 < len(siblingPages) {
		add(siblingPages[idx+2].ID)
	} else if idx-2 >= 0 {
		add(siblingPages[idx-2].ID)
	}
	// Cross-link to complementary components for Blocks/Screens
	if kind == "Block" || kind == "Screen" {
		if len(out) < 3 {
			add("Scaffold")
			add("DataTable")
			add("LineChart")
		}
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}
