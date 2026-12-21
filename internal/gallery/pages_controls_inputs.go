package gallery

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	styled "github.com/Cyenoch/mygoui/internal/gallery/uiarcexamples"
	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func controlsPages() []*docPage {
	return []*docPage{
		{
			ID:       "Button",
			Title:    "Button",
			Summary:  "Monochrome primary, bordered secondary, subtle ghost, and safe danger actions in three consistent heights.",
			Keywords: "action click primary secondary ghost danger disabled icon",
			Code: `kit.Button("Deploy release", kit.ButtonOptions{
	Variant: kit.Primary,
	Size:    kit.Medium,
	Override: kit.Override{
		Leading: func() { ui.Icon(lucide.Rocket()).BaseStyle(s.Size(16)) },
	},
}).OnClick(func() {
	ui.Current().AddToast(ui.Toast{Title: "Deployment started"})
})`,
			WhenToUse: []string{
				"Trigger primary commits or explicit user actions with a single Primary button per section.",
				"Pair Secondary or Ghost buttons for cancellation and low-emphasis navigation.",
			},
			WhenNotToUse: []string{
				"Avoid using Button for inline navigation links; prefer Link.",
				"Use ToggleGroup or Switch for persistent boolean or multi-state settings.",
			},
			API: []apiRow{
				{"Variant", "ButtonVariant", "", "Primary, Secondary, Ghost, or Danger"},
				{"Size", "Size", "", "Small (36px), Medium (44px), or Large (50px)"},
				{"Override", "Override", "", "Leading/Trailing icon slots, custom Content, and Style overrides"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Activate the focused button"},
				{"Tab", "Move focus to the next interactive control"},
			},
			A11yNote: "Exposed with RoleButton; icon-only buttons should always attach .Label(...) for screen readers.",
			Preview: func(_ int) {
				demoRow(func() {
					kit.Button("Publish", kit.ButtonOptions{
						Variant: kit.Primary,
						Override: kit.Override{
							Leading: func() { ui.Icon(lucide.Send()).BaseStyle(s.Size(15)) },
						},
					}).OnClick(notifyAction("Release published"))
					kit.Button("Save draft", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(notifyAction("Draft saved"))
					kit.Button("Cancel", kit.ButtonOptions{Variant: kit.Ghost}).OnClick(notifyAction("Cancelled"))
					kit.Button("Delete", kit.ButtonOptions{Variant: kit.Danger}).OnClick(notifyAction("Deleted item"))
				})
			},
			Variants: func(_ int) {
				demoStack(func() {
					demoPanel("Sizes", func() {
						demoRow(func() {
							kit.Button("Small 36px", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Small})
							kit.Button("Medium 44px", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Medium})
							kit.Button("Large 50px", kit.ButtonOptions{Variant: kit.Primary, Size: kit.Large})
						})
					})
					demoPanel("Disabled & Override", func() {
						demoRow(func() {
							kit.Button("Disabled primary", kit.ButtonOptions{Variant: kit.Primary}).Disabled(true)
							kit.Button("Disabled secondary", kit.ButtonOptions{Variant: kit.Secondary}).Disabled(true)
							kit.Button("Continue", kit.ButtonOptions{
								Variant: kit.Secondary,
								Override: kit.Override{
									Trailing: func() { ui.Icon(lucide.ArrowRight()).BaseStyle(s.Size(15)) },
								},
							})
						})
					})
				})
			},
		},
		{
			ID:       "CopyButton",
			Title:    "Copy button",
			Summary:  "One-click clipboard trigger that morphs smoothly into a confirmation checkmark and optionally raises a Toast.",
			Keywords: "clipboard copy code token snippet feedback",
			Code: `kit.CopyButton("Copy API key", func() string {
	return "arc_live_98a7bc21f0e"
}, kit.CopyOptions{
	NotifyToast: true,
})`,
			WhenToUse: []string{
				"Provide instant clipboard copy for commands, API tokens, or shareable URLs.",
			},
			WhenNotToUse: []string{
				"For single-line shell commands with a visible prompt prefix, use Snippet instead.",
			},
			API: []apiRow{
				{"label", "string", "", "Idle button text (empty string renders compact icon-only button)"},
				{"text", "func() string", "", "Lazy text provider evaluated at click time"},
				{"NotifyToast", "bool", "", "Dispatches a Toast notification on copy success or failure"},
				{"ResetAfter", "time.Duration", "", "Duration before reverting from Copied state (default 2s)"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Write text to clipboard and show confirmation"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.CopyButton("Copy install command", func() string {
						return "go get github.com/Cyenoch/mygoui"
					}, kit.CopyOptions{NotifyToast: true})
					kit.CopyButton("", func() string {
						return "sk_live_mygoui_token"
					}, kit.CopyOptions{NotifyToast: true})
				})
			},
			Variants: func(_ int) {
				demoPanel("Custom confirmation text", func() {
					demoRow(func() {
						kit.CopyButton("Share link", func() string { return "https://uiarc.dev" }, kit.CopyOptions{
							Success:     "Link copied",
							NotifyToast: true,
						})
					})
				})
			},
		},
		{
			ID:       "Checkbox",
			Title:    "Checkbox",
			Summary:  "Binary and tri-state selection control with optional supporting description and top-aligned optical mark.",
			Keywords: "checkbox tri-state indeterminate check checkstate",
			Code: `agree := ui.NewSignal(true)
kit.Checkbox(agree, "Enable automatic backups", kit.CheckOptions{
	Description: "Snapshots are encrypted before upload.",
})`,
			WhenToUse: []string{
				"Allow users to toggle independent options or select multiple items.",
				"Use CheckboxState when a parent item represents a mixed subset of children.",
			},
			WhenNotToUse: []string{
				"Use Switch for instant system-level settings that apply without form submission.",
			},
			API: []apiRow{
				{"Checkbox", "func(*Signal[bool], string, CheckOptions)", "", "Standard two-state checkbox"},
				{"CheckboxState", "func(*Signal[ui.CheckState], string, CheckOptions)", "", "Tri-state checkbox (Unchecked, Checked, Mixed)"},
				{"Description", "string", "", "Optional muted helper line aligned below label"},
			},
			Keyboard: []keyRow{
				{"Space", "Toggle checked state"},
			},
			Preview: func(_ int) {
				a := ui.NewSignal(true)
				b := ui.NewSignal(false)
				tri := ui.NewSignal(ui.CheckMixed)
				demoStack(func() {
					kit.Checkbox(a, "Email release summaries", kit.CheckOptions{
						Description: "Sent once a week with build and dependency notes.",
					})
					kit.Checkbox(b, "Require hardware security key", kit.CheckOptions{})
					kit.CheckboxState(tri, "Workspace permissions (mixed)", kit.CheckOptions{})
				})
			},
			Variants: func(_ int) {
				demoPanel("States", func() {
					demoRow(func() {
						kit.Checkbox(ui.NewSignal(false), "Unchecked", kit.CheckOptions{})
						kit.Checkbox(ui.NewSignal(true), "Checked", kit.CheckOptions{})
						kit.CheckboxState(ui.NewSignal(ui.CheckMixed), "Indeterminate", kit.CheckOptions{})
						kit.Checkbox(ui.NewSignal(true), "Disabled", kit.CheckOptions{}).Disabled(true)
					})
				})
			},
		},
		styledPage("CheckboxGroup", "Checkbox group", styled.CheckboxGroup,
			"Select individual folders or change every enabled folder with one checkbox.",
			[]apiRow{
				{"model", "*selection.Model[K]", "required", "Sync visible keys in display order with multiple selection enabled."},
				{"label, parent", "string", "required", "Name the group and optionally its select-all checkbox."},
				{"items", "[]CheckboxOption[K]", "required", "Pair each key with a label, optional disabled state and indicator."},
				{"attrs", "...style.Attr", "optional", "Customize the group layout."},
			}, keyRow{"Space", "Toggle the focused checkbox."}),
		{
			ID:       "Switch",
			Title:    "Switch",
			Summary:  "Borderless pill toggle using Control tokens with smooth spring thumb translation.",
			Keywords: "toggle switch boolean on off",
			Code: `enabled := ui.NewSignal(true)
kit.Switch(enabled, "Live reload", kit.CheckOptions{
	Description: "Rebuild views automatically on save.",
})`,
			WhenToUse: []string{
				"Toggle an immediate preference or feature flag with visible on/off feedback.",
			},
			WhenNotToUse: []string{
				"Prefer Checkbox inside forms that require an explicit Save/Submit button.",
			},
			API: []apiRow{
				{"on", "*ui.Signal[bool]", "", "Reactive boolean state"},
				{"Description", "string", "", "Secondary explanation below the switch label"},
			},
			Keyboard: []keyRow{
				{"Space / Enter", "Toggle the switch"},
			},
			Preview: func(_ int) {
				s1 := ui.NewSignal(true)
				s2 := ui.NewSignal(false)
				demoStack(func() {
					kit.Switch(s1, "Sync preferences across devices", kit.CheckOptions{
						Description: "Theme, density, and pinned shortcuts stay synchronized.",
					})
					kit.Switch(s2, "Diagnostic telemetry", kit.CheckOptions{})
				})
			},
			Variants: func(_ int) {
				demoPanel("Disabled switches", func() {
					demoRow(func() {
						kit.Switch(ui.NewSignal(false), "Disabled off", kit.CheckOptions{}).Disabled(true)
						kit.Switch(ui.NewSignal(true), "Disabled on", kit.CheckOptions{}).Disabled(true)
					})
				})
			},
		},
		{
			ID:       "RadioGroup",
			Title:    "Radio group",
			Summary:  "Mutually exclusive choice list supporting compact inline rows or bordered option containers.",
			Keywords: "radio group exclusive choice bordered",
			Code: `tier := ui.NewSignal(0)
kit.RadioGroup(tier, kit.Choices{
	Label:    "Visibility",
	Bordered: true,
	Items: []kit.Choice{
		{Label: "Public", Description: "Visible to everyone in your organization"},
		{Label: "Private", Description: "Only invited collaborators can open"},
	},
})`,
			WhenToUse: []string{
				"Present 2 to 5 mutually exclusive choices that benefit from immediate visibility.",
			},
			WhenNotToUse: []string{
				"Use Select when there are more than 5 options or space is tight.",
			},
			API: []apiRow{
				{"selected", "*ui.Signal[int]", "", "Zero-based active choice index"},
				{"Bordered", "bool", "", "Draws 1px bordered rows with subtle active tint"},
				{"Choice.Description", "string", "", "Optional secondary caption under each label"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Move selection between radio options"},
			},
			Preview: func(_ int) {
				selected := ui.NewSignal(0)
				kit.RadioGroup(selected, kit.Choices{
					Label:    "Deployment target",
					Bordered: true,
					Items: []kit.Choice{
						{Label: "Production cluster", Description: "Zero-downtime rolling deployment across all regions"},
						{Label: "Staging environment", Description: "Isolated preview build for QA verification"},
						{Label: "Local preview", Description: "Run on this workstation only"},
					},
				})
			},
			Variants: func(_ int) {
				demoPanel("Compact borderless radio group", func() {
					kit.RadioGroup(ui.NewSignal(1), kit.Choices{
						Label: "Schedule",
						Items: []kit.Choice{{Label: "Daily"}, {Label: "Weekly"}, {Label: "Monthly"}},
					})
				})
			},
		},
		{
			ID:       "RadioCards",
			Title:    "Radio cards",
			Summary:  "Rich selectable cards combining radio indicators, descriptions, and right-aligned pricing or metadata.",
			Keywords: "radio cards plan pricing selector",
			Code: `plan := ui.NewSignal(1)
kit.RadioCards(plan, kit.Choices{
	Label: "Plan",
	Items: []kit.Choice{
		{Label: "Starter", Description: "Up to 3 workspaces", Meta: "$0/mo"},
		{Label: "Pro", Description: "Unlimited seats & SSO", Meta: "$24/mo"},
	},
})`,
			WhenToUse: []string{
				"Compare 2 to 4 structured plans, tiers, or templates with short descriptions and metadata.",
			},
			API: []apiRow{
				{"Choice.Label", "string", "", "Primary card title"},
				{"Choice.Description", "string", "", "Supporting explanation"},
				{"Choice.Meta", "string", "", "Right-aligned tabular-nums summary or price"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Navigate and select radio cards"},
			},
			Preview: func(_ int) {
				plan := ui.NewSignal(1)
				kit.RadioCards(plan, kit.Choices{
					Label: "Compute tier",
					Items: []kit.Choice{
						{Label: "Standard", Description: "2 vCPU · 4 GB memory · shared burst", Meta: "$18/mo"},
						{Label: "Performance", Description: "4 vCPU · 16 GB memory · dedicated NVMe", Meta: "$64/mo"},
						{Label: "Cluster", Description: "16 vCPU · 64 GB memory · multi-AZ HA", Meta: "$220/mo"},
					},
				})
			},
		},
		{
			ID:       "SegmentedControl",
			Title:    "Segmented control",
			Summary:  "Compact pill tray with a raised selection thumb for switching mutually exclusive view modes.",
			Keywords: "segmented control tray mode switch",
			Code: `view := ui.NewSignal(0)
kit.SegmentedControl(view, kit.Choices{
	Label: "Access",
	Items: []kit.Choice{
		{Label: "Read"},
		{Label: "Write"},
		{Label: "Admin"},
	},
})`,
			WhenToUse: []string{
				"Switch between 2 to 5 closely related modes such as Light/Dark, List/Grid, or permissions.",
			},
			API: []apiRow{
				{"selected", "*ui.Signal[int]", "", "Active segment index"},
				{"Choices.Items", "[]Choice", "", "Labels and optional icons for each segment"},
			},
			Keyboard: []keyRow{
				{"← / →", "Select previous or next segment"},
			},
			Preview: func(_ int) {
				mode := ui.NewSignal(1)
				kit.SegmentedControl(mode, kit.Choices{
					Label: "View mode",
					Items: []kit.Choice{
						{Label: "Overview"},
						{Label: "Metrics"},
						{Label: "Logs"},
					},
				})
			},
			Variants: func(_ int) {
				demoPanel("With icons & disabled item", func() {
					kit.SegmentedControl(ui.NewSignal(0), kit.Choices{
						Label: "Layout",
						Items: []kit.Choice{
							{Label: "List", Override: kit.Override{Leading: func() { ui.Icon(lucide.List()).BaseStyle(s.Size(14)) }}},
							{Label: "Grid", Override: kit.Override{Leading: func() { ui.Icon(lucide.LayoutGrid()).BaseStyle(s.Size(14)) }}},
							{Label: "Locked", Disabled: func() bool { return true }},
						},
					})
				})
			},
		},
		styledPage("Toggle", "Toggle", styled.Toggle,
			"Keep an action pressed until it is activated again.",
			[]apiRow{
				{"on", "*ui.Signal[bool]", "required", "Tracks the pressed state."},
				{"choice", "Choice", "required", "Set the label, icon and disabled state."},
			}, keyRow{"Enter / Space", "Change the pressed state."}),
		{
			ID:       "ToggleGroup",
			Title:    "Toggle group",
			Summary:  "Flush multi-select toolbar group with joined rounded corners for adjacent active items.",
			Keywords: "toggle group toolbar bold italic multi select",
			Code: `bold, italic, underline := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
kit.ToggleGroup("Formatting", []kit.ToggleItem{
	{Choice: kit.Choice{Label: "Bold"}, On: bold},
	{Choice: kit.Choice{Label: "Italic"}, On: italic},
	{Choice: kit.Choice{Label: "Underline"}, On: underline},
})`,
			WhenToUse: []string{
				"Group independent formatting or filter toggles that can be active simultaneously.",
			},
			WhenNotToUse: []string{
				"Use SegmentedControl when only one option may be active at a time.",
			},
			API: []apiRow{
				{"items", "[]ToggleItem", "", "Each item pairs a Choice with its own *ui.Signal[bool]"},
			},
			Keyboard: []keyRow{
				{"Space / Enter", "Toggle focused item independently"},
			},
			Preview: func(_ int) {
				b, i, u, c := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
				kit.ToggleGroup("Text formatting", []kit.ToggleItem{
					{Choice: kit.Choice{Label: "Bold", Override: kit.Override{Leading: func() { ui.Icon(lucide.Bold()).BaseStyle(s.Size(14)) }}}, On: b},
					{Choice: kit.Choice{Label: "Italic", Override: kit.Override{Leading: func() { ui.Icon(lucide.Italic()).BaseStyle(s.Size(14)) }}}, On: i},
					{Choice: kit.Choice{Label: "Underline", Override: kit.Override{Leading: func() { ui.Icon(lucide.Underline()).BaseStyle(s.Size(14)) }}}, On: u},
					{Choice: kit.Choice{Label: "Code", Override: kit.Override{Leading: func() { ui.Icon(lucide.Code()).BaseStyle(s.Size(14)) }}}, On: c},
				})
			},
		},
		{
			ID:       "ChipGroup",
			Title:    "Chip group",
			Summary:  "Wrapping pill filters that reveal a leading checkmark icon and subtle accent border when selected.",
			Keywords: "chips filter pills multi-select tags",
			Code: `design, eng := ui.NewSignal(true), ui.NewSignal(false)
kit.ChipGroup("Topics", []kit.ToggleItem{
	{Choice: kit.Choice{Label: "Design"}, On: design},
	{Choice: kit.Choice{Label: "Engineering"}, On: eng},
})`,
			WhenToUse: []string{
				"Let users toggle multiple tags, categories, or attribute filters inline.",
			},
			API: []apiRow{
				{"items", "[]ToggleItem", "", "Independent pill chips with reactive boolean signals"},
			},
			Keyboard: []keyRow{
				{"Space / Enter", "Toggle chip selection"},
			},
			Preview: func(_ int) {
				s1, s2, s3, s4 := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
				kit.ChipGroup("Capabilities", []kit.ToggleItem{
					{Choice: kit.Choice{Label: "Keyboard nav"}, On: s1},
					{Choice: kit.Choice{Label: "Virtual scroll"}, On: s2},
					{Choice: kit.Choice{Label: "Oklab tokens"}, On: s3},
					{Choice: kit.Choice{Label: "Native flyout"}, On: s4},
				})
			},
		},
		{
			ID:       "Tabs",
			Title:    "Tabs",
			Summary:  "Pill-tray Tabs and minimal TabsUnderline variants following uiarc spacing and focus rules.",
			Keywords: "tabs underline segmented navigation panel",
			Code: `tab := ui.NewSignal(0)
kit.Tabs(tab, kit.Choices{
	Label: "Workspace sections",
	Items: []kit.Choice{
		{Label: "General"},
		{Label: "Security"},
		{Label: "Billing"},
	},
})`,
			WhenToUse: []string{
				"Organize sibling views at the same hierarchy level without leaving the page.",
			},
			API: []apiRow{
				{"Tabs", "func(*Signal[int], Choices)", "", "SurfaceMuted tray with elevated active pill"},
				{"TabsUnderline", "func(*Signal[int], Choices)", "", "Flush bottom-border underline tab bar"},
			},
			Keyboard: []keyRow{
				{"← / →", "Move between tabs"},
			},
			Preview: func(_ int) {
				tab := ui.NewSignal(0)
				labels := []string{"General workspace preferences", "Two-factor & API access keys", "Invoices and usage billing"}
				demoStack(func() {
					kit.Tabs(tab, kit.Choices{
						Label: "Settings tabs",
						Items: []kit.Choice{{Label: "General"}, {Label: "Security"}, {Label: "Billing"}},
					})
					demoPanel("", func() {
						ui.Text(func() string { return labels[tab.Get()] }).BaseStyle(s.FontSize(kit.TypeScale.SM))
					})
				})
			},
			Variants: func(_ int) {
				demoPanel("TabsUnderline variant", func() {
					uTab := ui.NewSignal(0)
					kit.TabsUnderline(uTab, kit.Choices{
						Label: "Document tabs",
						Items: []kit.Choice{{Label: "Overview"}, {Label: "Changelog"}, {Label: "Dependencies"}},
					})
				})
			},
		},
		{
			ID:       "Link",
			Title:    "Link",
			Summary:  "Accessible inline hyperlink with crisp hover underline and optional external-link indicator.",
			Keywords: "link url external anchor navigation",
			Code:     `kit.Link("Read architecture guide", "https://github.com/Cyenoch/mygoui", kit.LinkOptions{External: true})`,
			WhenToUse: []string{
				"Navigate to external URLs or trigger lightweight inline navigation actions.",
			},
			API: []apiRow{
				{"External", "bool", "", "Appends a subtle ArrowUpRight icon"},
				{"Tone", "BadgeTone", "", "Optional semantic or categorical ink tone"},
				{"Style", "[]s.Attr", "", "Custom typography or spacing attributes"},
			},
			Keyboard: []keyRow{
				{"Enter", "Open link"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.Link("Documentation", "https://github.com/Cyenoch/mygoui", kit.LinkOptions{})
					kit.Link("GitHub Repository", "https://github.com/Cyenoch/mygoui", kit.LinkOptions{External: true})
					kit.Link("Accent link", "https://github.com/Cyenoch/mygoui", kit.LinkOptions{Tone: kit.BadgeSky})
				})
			},
		},
		{
			ID:       "ButtonGroup",
			Title:    "Button group",
			Summary:  "Joined horizontal or vertical button strip sharing 1px borders, outer Radii.Control corners, and hover/focus z-index lift.",
			Keywords: "button group segmented split outline solid toolbar",
			Code: `kit.ButtonGroup([]kit.ButtonGroupItem{
	{Label: "Cut", Icon: lucide.Scissors(), OnClick: func() {}},
	{Label: "Copy", Icon: lucide.Copy(), OnClick: func() {}},
	{Label: "Paste", Icon: lucide.Clipboard(), OnClick: func() {}},
}, kit.ButtonGroupOptions{Label: "Edit actions"})`,
			WhenToUse: []string{
				"Join closely related actions into a single bordered unit without double seams.",
				"Use Solid variant for high-emphasis primary action bars.",
			},
			API: []apiRow{
				{"Orientation", "ButtonGroupOrientation", "", "ButtonGroupHorizontal or ButtonGroupVertical"},
				{"Variant", "ButtonGroupVariant", "", "ButtonGroupOutline or ButtonGroupSolid"},
				{"Size", "Size", "", "Small, Medium, or Large"},
				{"IconOnly", "bool", "", "Render square icon-only segment using Label for accessibility"},
			},
			Keyboard: []keyRow{
				{"Tab", "Move between segments"},
				{"Enter / Space", "Activate the focused segment"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					demoRow(func() {
						kit.ButtonGroup([]kit.ButtonGroupItem{
							{Label: "Day", OnClick: notifyAction("Day view")},
							{Label: "Week", OnClick: notifyAction("Week view")},
							{Label: "Month", OnClick: notifyAction("Month view")},
						}, kit.ButtonGroupOptions{Label: "Range selector"})
						kit.ButtonGroup([]kit.ButtonGroupItem{
							{Label: "Deploy", Icon: lucide.Rocket(), OnClick: notifyAction("Deploying")},
							{Label: "More options", Icon: lucide.ChevronDown(), IconOnly: true, OnClick: notifyAction("More options")},
						}, kit.ButtonGroupOptions{Label: "Deploy group", Variant: kit.ButtonGroupSolid})
					})
				})
			},
			Variants: func(_ int) {
				demoRow(func() {
					kit.ButtonGroup([]kit.ButtonGroupItem{
						{Label: "Profile", Icon: lucide.User()},
						{Label: "Billing", Icon: lucide.CreditCard()},
						{Label: "Tokens", Icon: lucide.KeyRound()},
					}, kit.ButtonGroupOptions{Label: "Vertical group", Orientation: kit.ButtonGroupVertical, Size: kit.Small})
				})
			},
		},
		{
			ID:       "ActionButton",
			Title:    "Action button",
			Summary:  "Async-aware button with explicit Idle/Loading/Success/Error state machine, re-entry lock, and auto-reset.",
			Keywords: "action button async spinner loading success error",
			Code: `kit.ActionButton("Save changes", func(ctx context.Context) error {
	return saveRecord(ctx)
}, kit.ActionButtonOptions{
	LoadingLabel: "Saving...",
	SuccessLabel: "Saved",
	ErrorLabel:   "Failed",
})`,
			WhenToUse: []string{
				"Run single async mutations with immediate inline spinner and success/error feedback.",
				"Prevent accidental duplicate submissions while preserving keyboard focus.",
			},
			API: []apiRow{
				{"Phase", "*ui.Signal[ActionPhase]", "", "Optional external state signal (ActionIdle/Loading/Success/Error)"},
				{"ResetAfter", "time.Duration", "", "Auto-reset delay after completion (default 2.2s; <0 disables)"},
				{"MinWidth", "float32", "", "Minimum width floor preventing layout jitter across states"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Trigger async callback when idle"},
			},
			Preview: func(_ int) {
				shouldFail := ui.NewSignal(false)
				demoStack(func() {
					demoRow(func() {
						kit.ActionButton("Publish release", func(ctx context.Context) error {
							select {
							case <-time.After(350 * time.Millisecond):
								if shouldFail.Peek() {
									return fmt.Errorf("upstream timeout")
								}
								return nil
							case <-ctx.Done():
								return ctx.Err()
							}
						}, kit.ActionButtonOptions{
							Variant:      kit.Primary,
							LoadingLabel: "Publishing...",
							SuccessLabel: "Published",
							ErrorLabel:   "Retry failed",
						})
						kit.Checkbox(shouldFail, "Simulate error", kit.CheckOptions{})
					})
				})
			},
			Variants: func(_ int) {
				demoPanel("Explicit ActionPhase states", func() {
					demoRow(func() {
						kit.ActionButton("Idle", nil, kit.ActionButtonOptions{Variant: kit.Secondary, Phase: ui.NewSignal(kit.ActionIdle)})
						kit.ActionButton("Syncing", nil, kit.ActionButtonOptions{Variant: kit.Secondary, LoadingLabel: "Syncing...", Phase: ui.NewSignal(kit.ActionLoading)})
						kit.ActionButton("Done", nil, kit.ActionButtonOptions{Variant: kit.Secondary, SuccessLabel: "Synced", Phase: ui.NewSignal(kit.ActionSuccess)})
						kit.ActionButton("Error", nil, kit.ActionButtonOptions{Variant: kit.Secondary, ErrorLabel: "Failed", Phase: ui.NewSignal(kit.ActionError)})
					})
				})
			},
		},
		{
			ID:       "ConfirmMorph",
			Title:    "Confirm morph",
			Summary:  "In-place morphing confirmation pill that expands smoothly into Confirm/Cancel without a modal dialog.",
			Keywords: "confirm morph inline destructive delete cancel",
			Code: `kit.ConfirmMorph("Delete project", func(ctx context.Context) error {
	return deleteProject(ctx)
}, kit.ConfirmMorphOptions{
	Icon:        lucide.Trash2(),
	Prompt:      "Delete forever?",
	Destructive: true,
})`,
			WhenToUse: []string{
				"Confirm destructive or irreversible row/card actions inline without breaking flow.",
			},
			WhenNotToUse: []string{
				"Use AlertDialog when consequences require multi-sentence explanation or explicit checkbox consent.",
			},
			API: []apiRow{
				{"Destructive", "bool", "", "Renders confirm button with high-contrast Danger fill"},
				{"Prompt", "string", "", "Optional inline confirmation prompt beside actions"},
				{"ConfirmTimeout", "time.Duration", "", "Timeout returning unanswered prompt to Idle (default 5s)"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Open confirmation pill or activate focused choice"},
				{"Escape", "Cancel confirmation and return focus to trigger"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.ConfirmMorph("Delete workspace", func(ctx context.Context) error {
						select {
						case <-time.After(280 * time.Millisecond):
							return nil
						case <-ctx.Done():
							return ctx.Err()
						}
					}, kit.ConfirmMorphOptions{
						Icon:         lucide.Trash2(),
						Prompt:       "Delete?",
						ConfirmLabel: "Delete",
						DoneLabel:    "Deleted",
						Destructive:  true,
					})
					kit.ConfirmMorph("Reset tokens", nil, kit.ConfirmMorphOptions{
						Icon:         lucide.RotateCcw(),
						Prompt:       "Reset to defaults?",
						ConfirmLabel: "Reset",
					})
				})
			},
			Variants: func(_ int) {
				demoPanel("Expanded & completed states", func() {
					demoRow(func() {
						kit.ConfirmMorph("Revoke key", nil, kit.ConfirmMorphOptions{
							Prompt:      "Revoke?",
							Destructive: true,
							Phase:       ui.NewSignal(kit.ConfirmConfirming),
						})
						kit.ConfirmMorph("Revoke key", nil, kit.ConfirmMorphOptions{
							DoneLabel: "Revoked",
							Phase:     ui.NewSignal(kit.ConfirmDone),
						})
					})
				})
			},
		},
	}
}

func inputsAndFormPages() []*docPage {
	return []*docPage{
		{
			ID:       "TextInput",
			Title:    "Text input",
			Summary:  "Single-line text editor with BorderStrong rest outline, Foreground focus border, and zero purple ring.",
			Keywords: "input text field editor placeholder",
			Code: `name := ui.NewSignal("")
kit.TextInput(name, kit.InputOptions{
	Label:       "Project name",
	Placeholder: "e.g. Acme Studio",
})`,
			WhenToUse: []string{
				"Collect short single-line values like names, URLs, or identifiers.",
			},
			API: []apiRow{
				{"Label", "string", "", "Accessible label for screen readers"},
				{"Placeholder", "string", "", "Hint displayed when value is empty"},
				{"Style", "[]s.Attr", "", "Width, margin, or override attributes"},
			},
			Keyboard: []keyRow{
				{"Tab", "Focus or blur the input"},
				{"Cmd+A / Cmd+C", "Standard native text selection and clipboard"},
			},
			Preview: func(_ int) {
				val := ui.NewSignal("mygoui-studio")
				demoStack(func() {
					kit.TextInput(val, kit.InputOptions{Label: "Workspace slug", Placeholder: "workspace-slug"})
					demoMutedNote("Current value updates reactively on every keystroke.")
				})
			},
			Variants: func(_ int) {
				demoPanel("States", func() {
					demoStack(func() {
						kit.TextInput(ui.NewSignal(""), kit.InputOptions{Label: "Empty", Placeholder: "Enter domain name..."})
						kit.TextInput(ui.NewSignal("Locked workspace"), kit.InputOptions{Label: "Disabled"}).Disabled(true)
					})
				})
			},
		},
		{
			ID:       "SearchInput",
			Title:    "Search input",
			Summary:  "Integrated search shell with leading magnifier that brightens on focus and inline clear button.",
			Keywords: "search filter query clear input",
			Code: `query := ui.NewSignal("")
kit.SearchInput(query, kit.InputOptions{
	Label:       "Search components",
	Placeholder: "Search...",
})`,
			WhenToUse: []string{
				"Filter tables, lists, icon grids, or sidebar trees in real time.",
			},
			API: []apiRow{
				{"query", "*ui.Signal[string]", "", "Reactive filter string cleared when clicking the inline X button"},
			},
			Keyboard: []keyRow{
				{"Escape", "Clear query or dismiss search focus"},
			},
			Preview: func(_ int) {
				q := ui.NewSignal("tree")
				items := []string{"TreeTable", "TreeView", "DataTable", "Select", "CodeBlock", "ToastStack"}
				demoStack(func() {
					kit.SearchInput(q, kit.InputOptions{Label: "Filter items", Placeholder: "Type to filter..."})
					ui.Text(func() string {
						term := strings.ToLower(strings.TrimSpace(q.Get()))
						var matched []string
						for _, it := range items {
							if term == "" || strings.Contains(strings.ToLower(it), term) {
								matched = append(matched, it)
							}
						}
						if len(matched) == 0 {
							return "No matching components"
						}
						return "Matches: " + strings.Join(matched, ", ")
					}).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
		{
			ID:       "PasswordInput",
			Title:    "Password input",
			Summary:  "Masked credential field with integrated inline visibility toggle inside a single flex shell.",
			Keywords: "password secret token reveal hide",
			Code: `secret := ui.NewSignal("super-secret-token")
kit.PasswordInput(secret, kit.PasswordOptions{
	InputOptions: kit.InputOptions{Label: "API secret", Placeholder: "Enter secret"},
})`,
			WhenToUse: []string{
				"Mask passwords, API keys, or recovery passphrases while allowing deliberate reveal.",
			},
			API: []apiRow{
				{"InputOptions", "InputOptions", "", "Embedded Label, Placeholder, and Style"},
				{"Reveal", "Override", "", "Customize reveal button icon or tooltip"},
				{"RevealLabel", "string", "", "Accessible label for the toggle button"},
			},
			Keyboard: []keyRow{
				{"Tab", "Move focus between text input and reveal toggle"},
			},
			Preview: func(_ int) {
				pw := ui.NewSignal("mygoui-secret-2026")
				kit.PasswordInput(pw, kit.PasswordOptions{
					InputOptions: kit.InputOptions{Label: "Password", Placeholder: "Enter password"},
				})
			},
		},
		{
			ID:       "TextArea",
			Title:    "Text area",
			Summary:  "Multi-line editor with generous 110px minimum height and crisp Focus border transition.",
			Keywords: "textarea multiline notes comment description",
			Code: `notes := ui.NewSignal("Release checklist:\n- Verify Retina renders\n- Run race detector")
kit.TextArea(notes, kit.InputOptions{
	Label:       "Release notes",
	Placeholder: "Write release summary...",
})`,
			WhenToUse: []string{
				"Accept multi-sentence descriptions, release notes, or structured feedback.",
			},
			API: []apiRow{
				{"value", "*ui.Signal[string]", "", "Reactive multi-line text buffer"},
			},
			Keyboard: []keyRow{
				{"Enter", "Insert newline"},
			},
			Preview: func(_ int) {
				bio := ui.NewSignal("Native desktop & WebAssembly UI kit built on MyGo.")
				kit.TextArea(bio, kit.InputOptions{
					Label:       "Description",
					Placeholder: "Write a concise summary...",
				})
			},
		},
		{
			ID:       "NumberInput",
			Title:    "Number input",
			Summary:  "Unified stepper capsule with tabular-nums centered readout and concentric minus/plus buttons.",
			Keywords: "number numeric stepper min max quantity",
			Code: `workers := ui.NewSignal(4.0)
kit.NumberInput(workers, kit.NumberOptions{
	Label:  "Workers",
	Min:    1,
	Max:    32,
	Step:   1,
	Suffix: "nodes",
})`,
			WhenToUse: []string{
				"Adjust bounded integer quantities with either direct typing or single-click stepping.",
			},
			API: []apiRow{
				{"Min / Max / Step", "float64", "", "Bounds and increment size"},
				{"Prefix / Suffix", "string", "", "Optional unit label rendered inside the capsule"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Increment or decrement by Step"},
			},
			Preview: func(_ int) {
				qty := ui.NewSignal(8.0)
				demoRow(func() {
					kit.NumberInput(qty, kit.NumberOptions{Label: "Replicas", Min: 1, Max: 64, Step: 1})
					kit.NumberInput(ui.NewSignal(30.0), kit.NumberOptions{Label: "Timeout", Min: 5, Max: 120, Step: 5, Suffix: "s"})
				})
			},
		},
		{
			ID:       "DecimalInput",
			Title:    "Decimal input",
			Summary:  "Exact string-backed decimal and currency input with prefix/suffix slots and zero floating-point drift.",
			Keywords: "decimal money currency price exact",
			Code: `price := ui.NewSignal("129.00")
kit.DecimalInput(price, kit.DecimalOptions{
	Label:  "Unit price",
	Min:    "0.00",
	Max:    "9999.00",
	Step:   "0.50",
	Prefix: "$",
})`,
			WhenToUse: []string{
				"Edit currency amounts, tax rates, or exact decimals where IEEE-754 rounding is unacceptable.",
			},
			API: []apiRow{
				{"value", "*ui.Signal[string]", "", "Exact decimal string"},
				{"Min / Max / Step", "string", "", "Exact string bounds and step scale"},
				{"Prefix / Suffix", "string", "", "Currency symbol or unit suffix"},
			},
			Keyboard: []keyRow{
				{"↑ / ↓", "Step exact decimal value"},
			},
			Preview: func(_ int) {
				amount := ui.NewSignal("49.50")
				demoRow(func() {
					kit.DecimalInput(amount, kit.DecimalOptions{
						Label: "Monthly budget", Min: "0.00", Max: "10000.00", Step: "1.00", Prefix: "$",
					})
					kit.DecimalInput(ui.NewSignal("8.25"), kit.DecimalOptions{
						Label: "Tax rate", Min: "0.00", Max: "30.00", Step: "0.25", Suffix: "%",
					})
				})
			},
		},
		{
			ID:       "ScrubInput",
			Title:    "Scrub input",
			Summary:  "Horizontal drag-to-scrub numeric field with a live fill bar, drag grip, and unit suffix.",
			Keywords: "scrub drag slider opacity numeric unit",
			Code: `opacity := ui.NewSignal(72.0)
kit.ScrubInput(opacity, kit.ScrubInputOptions{
	NumberOptions: kit.NumberOptions{Label: "Opacity", Min: 0, Max: 100, Step: 1},
	Unit:          "%",
})`,
			WhenToUse: []string{
				"Provide fast inspector-style numeric adjustments where compact horizontal space matters.",
			},
			API: []apiRow{
				{"NumberOptions", "NumberOptions", "", "Label, Min, Max, Step"},
				{"Unit", "string", "", "Trailing unit text inside the pill"},
				{"Drag", "ui.ScrubOptions", "", "Sensitivity and fine-grain drag modifiers"},
			},
			Keyboard: []keyRow{
				{"← / → or ↑ / ↓", "Nudge value by Step"},
			},
			Preview: func(_ int) {
				op := ui.NewSignal(75.0)
				blur := ui.NewSignal(16.0)
				demoRow(func() {
					kit.ScrubInput(op, kit.ScrubInputOptions{
						NumberOptions: kit.NumberOptions{Label: "Opacity", Min: 0, Max: 100, Step: 1},
						Unit:          "%",
					})
					kit.ScrubInput(blur, kit.ScrubInputOptions{
						NumberOptions: kit.NumberOptions{Label: "Blur radius", Min: 0, Max: 48, Step: 1},
						Unit:          "px",
					})
				})
			},
		},
		{
			ID:       "Slider",
			Title:    "Slider & Range",
			Summary:  "Custom-drawn 6px tracks, 22px circular thumbs with 3-layer ring shadows, RangeSlider, and Stepper.",
			Keywords: "slider range stepper volume bounds",
			Code: `vol := ui.NewSignal(60.0)
kit.Slider(vol, kit.NumberOptions{Label: "Volume", Min: 0, Max: 100, Step: 1})`,
			WhenToUse: []string{
				"Choose continuous values or min/max intervals smoothly with mouse or keyboard.",
			},
			API: []apiRow{
				{"Slider", "func(*Signal[float64], NumberOptions)", "", "Single-thumb slider"},
				{"RangeSlider", "func(*Signal[float64], *Signal[float64], NumberOptions)", "", "Dual-thumb interval slider"},
				{"Stepper", "func(*Signal[float64], NumberOptions)", "", "Compact numeric stepper"},
			},
			Keyboard: []keyRow{
				{"← / →", "Move active thumb by Step"},
				{"Home / End", "Jump to Min or Max"},
			},
			Preview: func(_ int) {
				v := ui.NewSignal(64.0)
				lo, hi := ui.NewSignal(25.0), ui.NewSignal(75.0)
				demoStack(func() {
					kit.Slider(v, kit.NumberOptions{Label: "Master volume", Min: 0, Max: 100, Step: 1})
					kit.RangeSlider(lo, hi, kit.NumberOptions{Label: "Price range", Min: 0, Max: 100, Step: 1})
					demoRow(func() {
						ui.Text(func() string {
							return fmt.Sprintf("Volume: %.0f%% · Range: $%.0f–$%.0f", v.Get(), lo.Get(), hi.Get())
						}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"))
						ui.Spacer()
						kit.Stepper(v, kit.NumberOptions{Label: "Volume stepper", Min: 0, Max: 100, Step: 5})
					})
				})
			},
		},
		{
			ID:       "Rating",
			Title:    "Rating",
			Summary:  "Crisp 24px vector star rating with hover preview, keyboard stepping, and amber fill.",
			Keywords: "rating stars review score",
			Code: `score := ui.NewSignal(4)
kit.Rating(score, 5, "Experience rating")`,
			WhenToUse: []string{
				"Collect quick 1–5 satisfaction ratings or display interactive scores.",
			},
			API: []apiRow{
				{"value", "*ui.Signal[int]", "", "Selected star count (0..maximum)"},
				{"maximum", "int", "", "Total stars rendered (typically 5)"},
			},
			Keyboard: []keyRow{
				{"← / →", "Decrease or increase star rating"},
			},
			Preview: func(_ int) {
				r := ui.NewSignal(4)
				demoRow(func() {
					kit.Rating(r, 5, "Product rating")
					ui.Text(func() string { return fmt.Sprintf("%d / 5", r.Get()) }).
						BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontFeatures("tnum"))
				})
			},
		},
		{
			ID:       "FormAndField",
			Title:    "Form & Field",
			Summary:  "Vertical top-label Field, Fieldset grouping, sync/async NewAsyncField validation, and NewSubmission lifecycle.",
			Keywords: "form field fieldset validation async submit",
			Code: `name := ui.NewSignal("")
field := kit.NewAsyncField(name, validateLocal, checkAvailability)
form := kit.NewForm(field)
save := kit.NewSubmission(form, name.Get, submitFn)
kit.Form(func() {
	kit.Field("Workspace", kit.FieldOptions{State: field}, func() {
		kit.TextInput(name, kit.InputOptions{Placeholder: "studio"})
	})
})`,
			WhenToUse: []string{
				"Coordinate validation, async availability checks, dirty tracking, and submission state across inputs.",
			},
			API: []apiRow{
				{"Field", "func(string, FieldOptions, func())", "", "Vertical label + control + description/error slot"},
				{"Fieldset", "func(string, func(), ...Attr)", "", "Grouped form section with Medium legend"},
				{"NewAsyncField", "func(*Signal[V], local, async)", "", "Debounced async validation with cancellation"},
				{"NewSubmission", "func(*FormState, snapshot, submit)", "", "Tracks SubmitIdle / Running / Succeeded / Failed"},
			},
			Keyboard: []keyRow{
				{"Tab", "Move between fields and form actions"},
			},
			Preview: func(_ int) {
				name := ui.NewSignal("")
				field := kit.NewAsyncField(name, func(v string) string {
					if len(strings.TrimSpace(v)) < 3 {
						return "Enter at least 3 characters"
					}
					return ""
				}, func(ctx context.Context, v string) string {
					select {
					case <-ctx.Done():
					case <-time.After(220 * time.Millisecond):
						if strings.EqualFold(strings.TrimSpace(v), "demo") {
							return "“demo” is already taken"
						}
					}
					return ""
				})
				form := kit.NewForm(field)
				save := kit.NewSubmission(form, name.Get, func(ctx context.Context, v string) error {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(250 * time.Millisecond):
						return nil
					}
				})
				kit.Form(func() {
					kit.Fieldset("Workspace identity", func() {
						kit.Field("Slug", kit.FieldOptions{
							State:       field,
							Description: "Try typing “demo” to trigger async availability validation.",
						}, func() {
							kit.TextInput(name, kit.InputOptions{Label: "Slug", Placeholder: "acme-studio"})
						})
					})
					demoRow(func() {
						kit.Button("Create workspace", kit.ButtonOptions{Variant: kit.Primary}).
							Disabled(func() bool { return form.Pending() || save.Phase() == kit.SubmitRunning }).
							OnClick(func() { save.Submit() })
						kit.Button("Reset", kit.ButtonOptions{Variant: kit.Ghost}).OnClick(form.Reset)
						ui.Text(func() string {
							if form.Pending() {
								return "Checking…"
							}
							return [...]string{"", "Saving…", "Saved", "Failed"}[save.Phase()]
						}).BaseStyle(s.FontSize(kit.TypeScale.XS))
					})
				})
			},
		},
		styledPage("BoundForm", "Bound form", styled.BoundForm,
			"Validate a MyGoStack form from a button or the editor’s Return key.",
			[]apiRow{
				{"label", "string", "required", "Accessible form name."},
				{"model", "*form.Form", "required", "Owns validation and submission state."},
				{"prepare", "func() func(context.Context) error", "nil", "Capture field values before starting background work. Pass nil for validation alone."},
				{"content", "func(func(), func() bool)", "required", "Receives the submit action and a pending-state reader."},
				{"attrs", "...style.Attr", "optional", "Customize the form layout."},
			}, keyRow{"Enter", "Validate the email address."}),
		{
			ID:       "FileDropzone",
			Title:    "File dropzone",
			Summary:  "Dashed upload zone with live dragged-filename offer preview and native open-file dialog picker.",
			Keywords: "file dropzone upload drag drop picker",
			Code: `kit.FileDropzone("Drop assets here", func(paths []string, err error) {
	if err == nil {
		ui.Current().AddToast(ui.Toast{Title: fmt.Sprintf("Selected %d file(s)", len(paths))})
	}
}, kit.FileDropOptions{Hint: "PNG, SVG, or JSON up to 10 MB"})`,
			WhenToUse: []string{
				"Accept file imports via drag-and-drop or native OS file browser.",
			},
			API: []apiRow{
				{"Hint", "string", "", "Secondary instruction text below the title"},
				{"Dialog", "mygo.OpenDialogOptions", "", "File filters and multi-select configuration"},
				{"Pick", "func(OpenDialogOptions) ([]string, error)", "", "Testable picker override"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Open the file picker dialog"},
			},
			Preview: func(_ int) {
				picked := ui.NewSignal("No files selected yet")
				demoStack(func() {
					kit.FileDropzone("Drop files or click to browse", func(paths []string, err error) {
						if err != nil {
							picked.Set("Error: " + err.Error())
							return
						}
						picked.Set(fmt.Sprintf("%d file(s): %s", len(paths), strings.Join(paths, ", ")))
					}, kit.FileDropOptions{
						Hint: "Supports PNG, SVG, Go, and JSON files",
					})
					ui.Text(picked).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
		{
			ID:       "InlineEdit",
			Title:    "Inline edit",
			Summary:  "Click-to-edit text transforming in place into a neutral Foreground-focused input with Enter commit and Escape revert.",
			Keywords: "inline edit rename editable text field",
			Code: `title := ui.NewSignal("Production cluster")
kit.InlineEdit(title, kit.InlineEditOptions{
	Label:       "Cluster name",
	Placeholder: "Untitled cluster",
	Variant:     kit.InlineTitle,
	ShowActions: true,
})`,
			WhenToUse: []string{
				"Allow quick renaming of titles, descriptions, or table labels without opening a dialog.",
			},
			API: []apiRow{
				{"BlurAction", "InlineEditBlurAction", "", "InlineBlurCommit (default) or InlineBlurCancel"},
				{"Variant", "InlineEditVariant", "", "InlineBody or InlineTitle"},
				{"Validate / OnCommit", "func(string) ...", "", "Inline validation error and commit callback"},
				{"ShowActions", "bool", "", "Display Check/X quick action buttons while editing"},
			},
			Keyboard: []keyRow{
				{"Enter / Space / F2", "Enter edit mode"},
				{"Enter", "Commit draft and exit edit mode"},
				{"Escape", "Discard draft and restore previous value"},
			},
			Preview: func(_ int) {
				title := ui.NewSignal("Edge Gateway v2")
				desc := ui.NewSignal("Click to edit this environment summary in place.")
				demoStack(func() {
					kit.InlineEdit(title, kit.InlineEditOptions{
						Label:       "Service title",
						Placeholder: "Untitled service",
						Variant:     kit.InlineTitle,
						ShowActions: true,
						Validate: func(v string) string {
							if strings.TrimSpace(v) == "" {
								return "Service title cannot be empty."
							}
							return ""
						},
					})
					kit.InlineEdit(desc, kit.InlineEditOptions{
						Label:       "Service description",
						Placeholder: "Add a description...",
						BlurAction:  kit.InlineBlurCancel,
					})
				})
			},
		},
		{
			ID:       "OTPInput",
			Title:    "OTP input",
			Summary:  "Segmented verification code input backed by beta.13 ui.OneTimeCodeInput with tabular numerals and neutral focus.",
			Keywords: "otp verification code pin mfa 2fa digits",
			Code: `code := ui.NewSignal("")
kit.OTPInput(code, kit.OTPInputOptions{
	Label:  "Verification code",
	Groups: []int{3, 3},
})`,
			WhenToUse: []string{
				"Collect fixed-length multi-factor or email verification codes with paste splitting.",
			},
			API: []apiRow{
				{"Length", "int", "", "Number of character slots (default 6)"},
				{"Groups", "[]int", "", "Optional dash-separated groupings (e.g. []int{3, 3})"},
				{"Alphanumeric / Masked", "bool", "", "Accept letters+digits or mask characters like a password"},
				{"Error / Disabled", "string / bool", "", "Validation error message or disabled state"},
			},
			Keyboard: []keyRow{
				{"0-9 / Paste", "Fill slots left-to-right and distribute pasted codes"},
				{"Backspace", "Step back and clear previous slot"},
				{"Left / Right", "Move between code slots"},
			},
			Preview: func(_ int) {
				code := ui.NewSignal("482")
				doneMsg := ui.NewSignal("Enter 6 digits or paste a code (e.g. 482910)")
				demoStack(func() {
					kit.OTPInput(code, kit.OTPInputOptions{
						Label:  "Two-factor code",
						Groups: []int{3, 3},
						OnComplete: func(val string) {
							doneMsg.Set("Completed code: " + val)
						},
					})
					ui.Text(doneMsg).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
			Variants: func(_ int) {
				demoStack(func() {
					demoPanel("Error & Disabled", func() {
						demoStack(func() {
							kit.OTPInput(ui.NewSignal("12"), kit.OTPInputOptions{
								Label:  "Invalid code",
								Length: 4,
								Error:  "Verification code expired.",
							})
							kit.OTPInput(ui.NewSignal("9042"), kit.OTPInputOptions{
								Label:    "Disabled code",
								Length:   4,
								Disabled: true,
							})
						})
					})
				})
			},
		},
		{
			ID:       "ShortcutRecorder",
			Title:    "Shortcut recorder",
			Summary:  "Native beta.13 ShortcutRecorder wrapped in flat centered Kbd keycaps with recording status and clear button.",
			Keywords: "shortcut hotkey keybinding recorder kbd",
			Code: `hotkey := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyK})
kit.ShortcutRecorder(hotkey, kit.ShortcutRecorderOptions{
	Label: "Open command palette",
})`,
			WhenToUse: []string{
				"Let users bind custom global or window keyboard shortcuts in settings.",
			},
			API: []apiRow{
				{"Placeholder / RecordingPrompt", "string", "", "Idle and active recording prompt text"},
				{"Validate", "func(ui.KeyShortcut) error", "", "Reject conflicting or reserved key chords"},
				{"OnRecording", "func(bool)", "", "Notified when recording starts or ends"},
			},
			Keyboard: []keyRow{
				{"Click / Enter / Space", "Start recording next key chord"},
				{"Escape", "Cancel recording without changing the shortcut"},
				{"Backspace / Delete", "Clear recorded shortcut"},
			},
			Preview: func(_ int) {
				shortcut := ui.NewSignal(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP})
				status := ui.NewSignal("")
				demoStack(func() {
					kit.ShortcutRecorder(shortcut, kit.ShortcutRecorderOptions{
						Label: "Quick action shortcut",
						OnRecording: func(on bool) {
							if on {
								status.Set("Listening for shortcut (Esc to cancel)...")
							} else {
								status.Set("")
							}
						},
					})
					ui.Text(func() string {
						if s := status.Get(); s != "" {
							return s
						}
						if k := shortcut.Get(); !k.IsZero() {
							return "Accelerator: " + k.Accelerator()
						}
						return "No shortcut bound"
					}).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
		{
			ID:       "FileUpload",
			Title:    "File upload",
			Summary:  "Complete upload workflow combining FileDropzone with a reactive file queue, Progress bars, retry, and remove actions.",
			Keywords: "file upload dropzone progress queue retry remove",
			Code: `files := ui.NewSignalFunc([]kit.FileUploadItem{
	{ID: "1", Name: "release.tar.gz", Size: 4_820_000, Status: kit.FileUploading, Progress: 0.64},
}, nil)
kit.FileUpload(files, kit.FileUploadOptions{Label: "Upload artifacts"})`,
			WhenToUse: []string{
				"Present multi-file drag-and-drop uploads with per-file progress, validation errors, and retry.",
			},
			API: []apiRow{
				{"Accept / MaxSize", "[]string / int64", "", "Extension filtering and per-file byte limit"},
				{"Upload", "func(ctx, item, onProgress) error", "", "Optional async uploader with automatic cancellation on remove/unmount"},
				{"OnRetry / OnRemove", "func(id string)", "", "Override retry and remove actions"},
			},
			Preview: func(_ int) {
				items := ui.NewSignalFunc([]kit.FileUploadItem{
					{ID: "demo-1", Name: "design-tokens.json", Size: 24_576, Status: kit.FileUploaded, Progress: 1},
					{ID: "demo-2", Name: "bundle-darwin-arm64.tar.gz", Size: 8_420_000, Status: kit.FileUploading, Progress: 0.62},
					{ID: "demo-3", Name: "oversized-video.mov", Size: 94_000_000, Status: kit.FileFailed, Error: "Exceeds 50 MB limit."},
				}, nil)
				demoStack(func() {
					kit.FileUpload(items, kit.FileUploadOptions{
						Label: "Release assets",
						Hint:  "Drop archives, manifests, or screenshots",
						Dropzone: kit.FileDropOptions{
							Pick: func(_ mygo.OpenDialogOptions) ([]string, error) {
								return []string{"/tmp/changelog-v0.5.md"}, nil
							},
						},
						FileStat: func(_ string) (int64, error) { return 12_840, nil },
					})
				})
			},
		},
	}
}
