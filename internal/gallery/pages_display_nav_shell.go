package gallery

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	styled "github.com/Cyenoch/mygoui/internal/gallery/uiarcexamples"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func displayAndFeedbackPages() []*docPage {
	return []*docPage{
		{
			ID:       "CardAndSurface",
			Title:    "Card & Surface",
			Summary:  "Structured Surface, SurfaceMuted, SurfaceRaised, and Card panels with Medium headings and footer slots.",
			Keywords: "card surface container raised muted footer",
			Code: `kit.Card("Deployment quota", kit.CardOptions{
	Description: "Monthly compute and bandwidth allowance.",
	Footer: func() {
		kit.Button("Manage plan", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
	},
}, func() {
	kit.UsageMeter(72, kit.UsageMeterOptions{Label: "Storage", Unit: "GB", Max: 100})
})`,
			WhenToUse: []string{
				"Group related controls, metrics, or descriptions inside a crisp bordered container.",
			},
			API: []apiRow{
				{"Card", "func(string, CardOptions, func())", "", "Bordered card with title, Description, and Footer"},
				{"Surface / SurfaceMuted / SurfaceRaised", "func(func(), ...Attr)", "", "Elevation surface primitives"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					kit.Card("API credentials", kit.CardOptions{
						Description: "Rotate keys regularly and scope permissions per environment.",
						Heading: kit.Override{
							Trailing: func() {
								ui.Spacer()
								kit.BadgeWith("Active", kit.BadgeOptions{Tone: kit.BadgeSuccess, Dot: true})
							},
						},
						Footer: func() {
							ui.Spacer()
							kit.Button("Rotate key", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(notifyAction("Key rotated"))
						},
					}, func() {
						kit.KeyValue("Key prefix", "arc_live_98a7", kit.Override{})
					})
				})
			},
			Variants: func(_ int) {
				demoRow(func() {
					kit.Surface(func() { ui.Text("Surface").BaseStyle(s.FontSize(kit.TypeScale.SM)) }, s.Padding(14, 18), s.Radius(14))
					kit.SurfaceMuted(func() { ui.Text("SurfaceMuted").BaseStyle(s.FontSize(kit.TypeScale.SM)) }, s.Padding(14, 18), s.Radius(14))
					kit.SurfaceRaised(func() { ui.Text("SurfaceRaised").BaseStyle(s.FontSize(kit.TypeScale.SM)) }, s.Padding(14, 18), s.Radius(14))
				})
			},
		},
		{
			ID:       "Badge",
			Title:    "Badge",
			Summary:  "Soft Oklab-tinted semantic and categorical badges supporting dots, pills, and outline variants.",
			Keywords: "badge tone semantic pill dot outline",
			Code: `kit.BadgeWith("Healthy", kit.BadgeOptions{
	Tone: kit.BadgeSuccess,
	Pill: true,
	Dot:  true,
})`,
			WhenToUse: []string{
				"Communicate compact status, counts, or categorical labels next to titles and table cells.",
			},
			API: []apiRow{
				{"Tone", "BadgeTone", "", "Neutral, Info, Success, Warning, Danger, Teal, Sky, Orchid, Violet, Rose, Amber, Green"},
				{"Pill / Outline / Dot", "bool", "", "Pill corners, 1px outline mode, or leading status dot"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.Badge("Neutral", kit.Override{})
					kit.BadgeWith("Info", kit.BadgeOptions{Tone: kit.BadgeInfo, Pill: true})
					kit.BadgeWith("Healthy", kit.BadgeOptions{Tone: kit.BadgeSuccess, Dot: true, Pill: true})
					kit.BadgeWith("Degraded", kit.BadgeOptions{Tone: kit.BadgeWarning, Dot: true})
					kit.BadgeWith("Failed", kit.BadgeOptions{Tone: kit.BadgeDanger, Outline: true})
				})
			},
			Variants: func(_ int) {
				demoPanel("Categorical Oklab tones", func() {
					demoRow(func() {
						for _, item := range []struct {
							name string
							tone kit.BadgeTone
						}{
							{"Teal", kit.BadgeTeal}, {"Sky", kit.BadgeSky}, {"Orchid", kit.BadgeOrchid},
							{"Violet", kit.BadgeViolet}, {"Rose", kit.BadgeRose}, {"Amber", kit.BadgeAmber}, {"Green", kit.BadgeGreen},
						} {
							kit.BadgeWith(item.name, kit.BadgeOptions{Tone: item.tone, Pill: true})
						}
					})
				})
			},
		},
		{
			ID:       "BadgeAnchor",
			Title:    "Badge anchor",
			Summary:  "Corner notification dot or tabular count pill overlaid onto buttons, icons, or avatars without shifting layout.",
			Keywords: "badge anchor notification count dot unread",
			Code: `unread := ui.NewSignal(12)
kit.BadgeAnchor(kit.BadgeAnchorOptions{
	Count: unread,
	Tone:  kit.BadgeDanger,
	Max:   99,
}, func() {
	kit.Button("Inbox", kit.ButtonOptions{Variant: kit.Secondary})
})`,
			WhenToUse: []string{
				"Display live unread counts or status dots on icons, avatars, or navigation triggers.",
			},
			API: []apiRow{
				{"Count", "*ui.Signal[int]", "", "Reactive numeric badge value"},
				{"Dot", "bool", "", "Render a compact dot instead of numeric count"},
				{"Placement", "BadgePlacement", "", "BadgeTopRight, BadgeTopLeft, BadgeBottomRight, BadgeBottomLeft"},
			},
			Preview: func(_ int) {
				unread := ui.NewSignal(7)
				demoRow(func() {
					kit.BadgeAnchor(kit.BadgeAnchorOptions{Count: unread, Tone: kit.BadgeDanger, Max: 99}, func() {
						kit.Button("Inbox", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
							unread.Set(unread.Peek() + 1)
						})
					})
					kit.BadgeAnchor(kit.BadgeAnchorOptions{Dot: true, Tone: kit.BadgeSuccess}, func() {
						kit.AvatarWith("Olivia Chen", kit.AvatarOptions{Size: kit.AvatarMD})
					})
				})
			},
		},
		{
			ID:       "Tag",
			Title:    "Tag",
			Summary:  "Neutral or semantic tag tokens with optional pill geometry and inline close button.",
			Keywords: "tag token removable chip",
			Code: `kit.TagWith("us-east-1", kit.TagOptions{
	Tone:    kit.BadgeSky,
	Pill:    true,
	OnClose: removeFn,
})`,
			WhenToUse: []string{
				"Label objects or represent removable active attributes.",
			},
			API: []apiRow{
				{"Tone", "BadgeTone", "", "Optional semantic tint"},
				{"OnClose", "func()", "", "Shows a compact X button when non-nil"},
			},
			Preview: func(_ int) {
				items := ui.NewSignalFunc([]string{"Production", "Zero-trust", "us-east-1"}, slices.Equal)
				demoRow(func() {
					kit.Tag("Static tag", kit.Override{})
					kit.TagWith("Beta", kit.TagOptions{Tone: kit.BadgeViolet, Pill: true})
					ui.For(items, func(v string) string { return v }, func(l string) {
						kit.TagWith(l, kit.TagOptions{
							Pill: true,
							OnClose: func() {
								cur := slices.Clone(items.Peek())
								if idx := slices.Index(cur, l); idx >= 0 {
									items.Set(slices.Delete(cur, idx, idx+1))
								}
								ui.Current().AddToast(ui.Toast{Title: "Removed tag: " + l})
							},
						})
					})
				})
			},
		},
		{
			ID:       "Avatar",
			Title:    "Avatar & Group",
			Summary:  "1px-bordered neutral Avatar presets (SM–XL) with presence dot and overlapping AvatarGroup +N stack.",
			Keywords: "avatar initials group stack status online",
			Code: `kit.AvatarGroup([]kit.AvatarItem{
	{Name: "Nathan Cole", Status: kit.AvatarOnline},
	{Name: "Olivia Lin"},
	{Name: "Marcus Vance"},
	{Name: "Chloe Park"},
}, kit.AvatarGroupOptions{Max: 3})`,
			WhenToUse: []string{
				"Represent people, teams, or collaborators compactly.",
			},
			API: []apiRow{
				{"AvatarWith", "func(string, AvatarOptions)", "", "Renders SM (28), MD (36), LG (48), or XL (88) avatar"},
				{"AvatarGroup", "func([]AvatarItem, AvatarGroupOptions)", "", "Overlapping stack with Max overflow chip"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.AvatarWith("Nathan", kit.AvatarOptions{Size: kit.AvatarSM})
					kit.AvatarWith("Olivia Chen", kit.AvatarOptions{Size: kit.AvatarMD, Status: kit.AvatarOnline})
					kit.AvatarWith("Marcus", kit.AvatarOptions{Size: kit.AvatarLG, Status: kit.AvatarOffline})
					kit.AvatarGroup([]kit.AvatarItem{
						{Name: "Nathan"}, {Name: "Daniel"}, {Name: "Olivia"}, {Name: "Marcus"}, {Name: "Chloe"},
					}, kit.AvatarGroupOptions{Max: 3, Label: "Maintainers"})
				})
			},
		},
		{
			ID:       "Kbd",
			Title:    "Kbd",
			Summary:  "Flat, vertically centered keycaps (Kbd) and borderless inline shortcut hints (KbdSubtle).",
			Keywords: "kbd shortcut keycap hotkey",
			Code: `kit.Kbd(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})
kit.KbdSubtle(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})`,
			WhenToUse: []string{
				"Display keyboard shortcuts inside search boxes, menus, and documentation.",
			},
			API: []apiRow{
				{"Kbd", "func(ui.KeyShortcut, Override)", "", "Flat 1px bordered keycap"},
				{"KbdSubtle", "func(ui.KeyShortcut, Override)", "", "Minimal borderless muted hint"},
				{"KbdText", "func(string, KbdOptions)", "", "Renders arbitrary shortcut string"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					kit.Kbd(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})
					kit.Kbd(ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP}, kit.Override{})
					kit.KbdText("ESC", kit.KbdOptions{})
					kit.KbdSubtle(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyK}, kit.Override{})
				})
			},
		},
		{
			ID:       "StatusDot",
			Title:    "Status dot",
			Summary:  "Semantic indicator dot with optional Pulse ripple (live) and Breathe opacity animation (syncing).",
			Keywords: "status dot pulse breathe indicator online",
			Code:     `kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeSuccess, Pulse: true, Label: "Connected"})`,
			WhenToUse: []string{
				"Indicate live health, synchronization, or connection status with minimal visual noise.",
			},
			API: []apiRow{
				{"Tone", "BadgeTone", "", "Semantic or categorical dot color"},
				{"Pulse / Breathe", "bool", "", "Respects ReduceMotion automatically"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					demoRow(func() {
						kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeSuccess, Pulse: true, Label: "Live"})
						ui.Text("Live").BaseStyle(s.FontSize(kit.TypeScale.SM))
					})
					demoRow(func() {
						kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeWarning, Breathe: true, Label: "Syncing"})
						ui.Text("Syncing").BaseStyle(s.FontSize(kit.TypeScale.SM))
					})
					demoRow(func() {
						kit.StatusDot(kit.StatusDotOptions{Tone: kit.BadgeDanger, Label: "Offline"})
						ui.Text("Offline").BaseStyle(s.FontSize(kit.TypeScale.SM))
					})
				})
			},
		},
		{
			ID:       "Alert",
			Title:    "Alert",
			Summary:  "Elevated notification card with top-aligned leading tone icon, concise description, and optional dismiss.",
			Keywords: "alert notification warning error info success",
			Code: `kit.Alert("Backup paused", kit.NoticeOptions{
	Tone:        kit.WarningTone,
	Description: "Waiting for a stable network connection before resuming.",
})`,
			WhenToUse: []string{
				"Surface important contextual status or actionable notices at the top of a panel.",
			},
			API: []apiRow{
				{"Tone", "NoticeTone", "", "InfoTone, SuccessTone, WarningTone, ErrorTone"},
				{"OnDismiss", "func()", "", "Shows dismiss X button when provided"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					kit.Alert("Deployment completed", kit.NoticeOptions{
						Tone:        kit.SuccessTone,
						Description: "Version 0.5.0 is now serving 100% of production traffic.",
					})
					kit.Alert("Certificate expires in 5 days", kit.NoticeOptions{
						Tone:        kit.WarningTone,
						Description: "Renew TLS credentials before Dec 20 to avoid downtime.",
						OnDismiss:   notifyAction("Alert dismissed"),
					})
				})
			},
		},
		{
			ID:       "Callout",
			Title:    "Callout",
			Summary:  "Static inline tinted callout block visually differentiated from elevated Alert cards.",
			Keywords: "callout note tip inline notice",
			Code: `kit.Callout("Tip: press Cmd+K anytime", kit.NoticeOptions{
	Tone:        kit.InfoTone,
	Description: "Jump directly to any component, block, or appearance preset.",
})`,
			WhenToUse: []string{
				"Embed helpful guidance or caveats inline within documentation and forms.",
			},
			API: []apiRow{
				{"Tone", "NoticeTone", "", "InfoTone, SuccessTone, WarningTone, or ErrorTone"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					kit.Callout("Neutral by default", kit.NoticeOptions{
						Tone:        kit.InfoTone,
						Description: "All components honor Neutral tokens unless you pick an accent in Appearance.",
					})
					kit.Callout("Check your Go version", kit.NoticeOptions{
						Tone:        kit.ErrorTone,
						Description: "Requires Go 1.27.3+ and github.com/egoist/mygo@v1.0.0-beta.14.",
					})
				})
			},
		},
		{
			ID:       "Banner",
			Title:    "Banner",
			Summary:  "Full-width edge-to-edge announcement strip with optional Inverted high-contrast mode and actions.",
			Keywords: "banner announcement top bar notice",
			Code: `kit.Banner("Scheduled maintenance Sunday 02:00 UTC", kit.NoticeOptions{
	Tone:     kit.InfoTone,
	Inverted: true,
})`,
			WhenToUse: []string{
				"Announce global workspace status or maintenance windows across the full viewport width.",
			},
			API: []apiRow{
				{"Inverted", "bool", "", "High-contrast Foreground background with Background ink"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					kit.Banner("v0.5.0 is available with unified native TitleBar", kit.NoticeOptions{
						Tone:     kit.InfoTone,
						Inverted: true,
						Override: kit.Override{
							Trailing: func() {
								kit.Button("Release notes", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(notifyAction("Opened release notes"))
							},
						},
					})
					kit.Banner("Read-only preview mode", kit.NoticeOptions{
						Tone:      kit.WarningTone,
						OnDismiss: notifyAction("Banner dismissed"),
					})
				})
			},
		},
		{
			ID:       "ToastStack",
			Title:    "Toast stack",
			Summary:  "3-card stacked toast deck with hover expansion, swipe dismissal, semantic icons, and inline actions.",
			Keywords: "toast notification snackbar deck stack",
			Code: `kit.ToastStack(kit.ToastOptions{Position: kit.ToastBottomRight})
window := ui.Current()
for _, message := range []ui.Toast{
	{ID: "changes-saved", Title: "Changes saved", Type: "success"},
	{ID: "sync-paused", Title: "Sync paused", Description: "Waiting for a connection.", Type: "warning"},
	{ID: "link-copied", Title: "Link copied", Type: "info"},
} {
	window.CloseToast(message.ID)
	window.AddToast(message)
}`,
			WhenToUse: []string{
				"Deliver non-blocking confirmations and undoable action feedback.",
			},
			API: []apiRow{
				{"Position", "ToastPosition", "ToastBottomRight", "Align left, center or right along the top or bottom edge."},
			},
			Keyboard: []keyRow{
				{"F6 / Escape", "Focus toast deck or dismiss active toast"},
			},
			Preview: func(_ int) {
				n := 0
				demoRow(func() {
					kit.Button("Show stack", kit.ButtonOptions{Variant: kit.Primary}).OnClick(func() {
						window := ui.Current()
						for _, message := range []ui.Toast{
							{ID: "changes-saved", Title: "Changes saved", Type: "success"},
							{ID: "sync-paused", Title: "Sync paused", Description: "Waiting for a connection.", Type: "warning"},
							{ID: "link-copied", Title: "Link copied", Type: "info"},
						} {
							window.CloseToast(message.ID)
							window.AddToast(message)
						}
					})
					kit.Button("Show success toast", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
						n++
						ui.Current().AddToast(ui.Toast{Title: fmt.Sprintf("Deployment #%d succeeded", n), Type: "success"})
					})
					kit.Button("Toast with Undo", kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() {
						ui.Current().ToastAction("Archived 3 branches", "Undo", notifyAction("Restored branches"))
					})
					kit.Button("Error toast", kit.ButtonOptions{Variant: kit.Danger}).OnClick(func() {
						ui.Current().AddToast(ui.Toast{Title: "Connection timed out", Type: "error"})
					})
				})
			},
		},
		styledPage("Separator", "Separator", styled.Separator,
			"Divide related rows with a line that follows the local theme.",
			[]apiRow{{"attrs", "...style.Attr", "optional", "Adjust the spacing or thickness of the divider."}}),
		{
			ID:       "ProgressAndMeter",
			Title:    "Progress & Meter",
			Summary:  "Linear ProgressWith readout and threshold-aware UsageMeter for storage and quota gauges.",
			Keywords: "progress bar usage meter quota storage",
			Code: `val := ui.NewSignal(0.68)
kit.ProgressWith(val, kit.ProgressOptions{Label: "Uploading bundle", ShowValue: true})
kit.UsageMeter(84, kit.UsageMeterOptions{Label: "Storage", Unit: "GB", Max: 100, WarnAt: 75, DangerAt: 90})`,
			WhenToUse: []string{
				"Track determinate completion (Progress) or bounded resource consumption with warning thresholds (UsageMeter).",
			},
			API: []apiRow{
				{"ProgressWith", "func(FloatValue, ProgressOptions)", "", "Shows label and percentage readout"},
				{"UsageMeter", "func(FloatValue, UsageMeterOptions)", "", "Transitions color at WarnAt and DangerAt thresholds"},
			},
			Preview: func(_ int) {
				p := ui.NewSignal(0.65)
				meter := ui.NewSignal(82.0)
				demoStack(func() {
					kit.ProgressWith(p, kit.ProgressOptions{Label: "Asset upload", ShowValue: true})
					kit.Slider(p, kit.NumberOptions{Label: "Adjust progress", Min: 0, Max: 1, Step: 0.05})
					kit.UsageMeter(meter, kit.UsageMeterOptions{Label: "Disk quota", Unit: "GB", Max: 100, WarnAt: 75, DangerAt: 90})
				})
			},
		},
		{
			ID:       "ProgressCircleAndSpinner",
			Title:    "Progress circle & Spinner",
			Summary:  "Vector ring ProgressCircle with optional center percentage and fluid rotating Spinner.",
			Keywords: "spinner loading progress circle ring",
			Code: `kit.ProgressCircle(0.75, "Syncing", kit.ProgressCircleOptions{ShowValue: true})
kit.SpinnerWith(kit.Medium, "Loading data")`,
			WhenToUse: []string{
				"Indicate indeterminate activity (Spinner) or compact circular completion (ProgressCircle).",
			},
			API: []apiRow{
				{"ProgressCircle", "func(FloatValue, string, ProgressCircleOptions)", "", "Configurable Size, Stroke, Tone, ShowValue"},
				{"SpinnerWith", "func(Size, string, ...Attr)", "", "Small, Medium, or Large rotating spinner"},
			},
			Preview: func(_ int) {
				buildPct := ui.NewSignal(0.72)
				memPct := ui.NewSignal(0.40)
				demoRow(func() {
					kit.ProgressCircle(buildPct, "Build progress", kit.ProgressCircleOptions{Size: 56, Stroke: 5, ShowValue: true, Tone: kit.BadgeSuccess})
					kit.ProgressCircle(memPct, "Memory", kit.ProgressCircleOptions{Size: 56, Stroke: 5, ShowValue: true, Tone: kit.BadgeSky})
					kit.SpinnerWith(kit.Small, "Small spinner")
					kit.SpinnerWith(kit.Medium, "Medium spinner")
					kit.SpinnerWith(kit.Large, "Large spinner")
				})
			},
		},
		{
			ID:       "SkeletonAndLoading",
			Title:    "Skeleton & LoadingOverlay",
			Summary:  "Animated placeholder blocks (Skeleton) and interaction-blocking LoadingOverlay scrim.",
			Keywords: "skeleton shimmer placeholder loading overlay",
			Code: `busy := ui.NewSignal(false)
kit.LoadingOverlay(busy, kit.LoadingOverlayOptions{Label: "Refreshing", ShowLabel: true}, content)`,
			WhenToUse: []string{
				"Preserve layout geometry while content loads or lock a panel during async refresh.",
			},
			API: []apiRow{
				{"Skeleton", "func(...Attr)", "", "Neutral rounded placeholder block"},
				{"LoadingOverlay", "func(BoolValue, LoadingOverlayOptions, func())", "", "Centers spinner and blocks input while visible"},
			},
			Preview: func(_ int) {
				busy := ui.NewSignal(false)
				demoStack(func() {
					demoRow(func() {
						kit.Switch(busy, "Toggle LoadingOverlay", kit.CheckOptions{})
					})
					kit.LoadingOverlay(busy, kit.LoadingOverlayOptions{Label: "Syncing records", ShowLabel: true}, func() {
						kit.Card("Profile summary", kit.CardOptions{}, func() {
							demoRow(func() {
								kit.Skeleton(s.Size(42), s.Radius(999))
								ui.Column().BaseStyle(s.Grow(1), s.Gap(8)).Children(func() {
									kit.Skeleton(s.Width(180), s.Height(14))
									kit.Skeleton(s.Width(260), s.Height(12))
								})
							})
						})
					})
				})
			},
		},
		{
			ID:       "EmptyStateAndResult",
			Title:    "Empty state & Result",
			Summary:  "Centered EmptyState placeholder and full Result card for completed, warning, or error outcomes.",
			Keywords: "empty state result 404 success error placeholder",
			Code: `kit.EmptyState("No deployments yet", kit.NoticeOptions{
	Description: "Push a commit or create your first service.",
})`,
			WhenToUse: []string{
				"Guide users when lists are empty or summarize multi-step operation results.",
			},
			API: []apiRow{
				{"EmptyState", "func(Title, NoticeOptions)", "", "48x48 icon container + title + description + action slot"},
				{"Result", "func(ResultOptions)", "", "Structured outcome card with Actions and Content"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					kit.EmptyState("No matching services", kit.NoticeOptions{
						Description: "Clear active filters or create a new deployment target.",
						Override: kit.Override{
							Trailing: func() {
								kit.Button("Clear filters", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(notifyAction("Filters cleared"))
							},
						},
					})
					kit.Result(kit.ResultOptions{
						Tone:        kit.SuccessTone,
						Title:       "Workspace ready",
						Description: "All 4 health checks passed and routing is live.",
						Actions: func() {
							kit.Button("Open dashboard", kit.ButtonOptions{Size: kit.Small}).OnClick(notifyAction("Opened dashboard"))
						},
					})
				})
			},
		},
		{
			ID:       "CodeBlockAndSnippet",
			Title:    "Code block & Snippet",
			Summary:  "Syntax-highlighted CodeBlock powered by mygo/ui/syntax and single-line Snippet command bar.",
			Keywords: "codeblock syntax highlight snippet go copy",
			Code: `kit.Snippet("go get github.com/Cyenoch/mygoui", kit.SnippetOptions{Prefix: "$", NotifyToast: true})
kit.CodeBlock(sourceCode, kit.CodeBlockOptions{
	Filename:          "main.go",
	Language:          "go",
	LineNumbers:       true,
	LineNumbersToggle: true,
	NotifyToast:       true,
})`,
			WhenToUse: []string{
				"Display install commands (Snippet) and copyable multi-line source code (CodeBlock).",
			},
			API: []apiRow{
				{"Filename / Language", "string", "", "Header label and tokenizer language selector"},
				{"LineNumbers / LineNumbersToggle", "bool", "", "Initial gutter visibility and interactive # toggle"},
				{"HighlightLines / MaxLines", "[]int / int", "", "Emphasized rows and Show-all collapse threshold"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					kit.Snippet("go run ./cmd/gallery", kit.SnippetOptions{Prefix: "$", NotifyToast: true})
					kit.CodeBlock(`package main

import (
	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(kit.WindowOptions(kit.WindowChrome{
			Title:   "Hello mygoui",
			Content: ui.View(func() { kit.Button("Click me", kit.ButtonOptions{}) }),
		}))
	})
	_ = mygo.App.Run()
}`, kit.CodeBlockOptions{
						Filename:          "main.go",
						Language:          "go",
						LineNumbers:       true,
						LineNumbersToggle: true,
						HighlightLines:    []int{11},
						NotifyToast:       true,
					})
				})
			},
		},
		{
			ID:       "Timeline",
			Title:    "Timeline",
			Summary:  "Vertical activity timeline with 1px connectors, semantic icon/dot nodes, tabular monospace timestamps, and custom slots.",
			Keywords: "timeline activity feed audit log events history",
			Code: `kit.Timeline([]kit.TimelineItem{
	{Actor: "CI Runner", Title: "verified 428 unit & race tests", Time: "14:22", Tone: kit.TimelineSuccess, Icon: lucide.Check()},
	{Actor: "Alex", Title: "pushed commit 8a18e74 to main", Time: "14:18", Tone: kit.TimelineInfo, Icon: lucide.GitCommitHorizontal()},
}, kit.TimelineOptions{Label: "Deployment timeline"})`,
			WhenToUse: []string{
				"Display chronological activity, audit logs, or deployment stages with clear visual hierarchy.",
			},
			API: []apiRow{
				{"Items", "[]TimelineItem", "", "Events with Actor, Title, Time, Tone, Icon/Avatar, and Content slot"},
				{"Pending", "bool", "", "Renders the trailing item with a dashed line and Spinner"},
				{"Expandable", "bool", "", "Allows collapsing/expanding item Content slot"},
			},
			Preview: func(_ int) {
				kit.Timeline([]kit.TimelineItem{
					{
						Actor:       "Production",
						Title:       "rollout reached 100% of edge regions",
						Description: "Zero 5xx regressions detected across 120k requests.",
						Time:        "14:30",
						Tone:        kit.TimelineSuccess,
						Icon:        lucide.Check(),
						Content: func() {
							kit.BadgeWith("v0.5.0-rc2", kit.BadgeOptions{Tone: kit.BadgeSuccess, Pill: true})
						},
					},
					{
						Actor:       "Elena",
						Title:       "promoted canary build #419",
						Description: "Verified Oklab contrast and ReduceMotion transitions.",
						Time:        "14:18",
						Tone:        kit.TimelineInfo,
						Icon:        lucide.Rocket(),
					},
					{
						Actor: "Security scan",
						Title: "flagged outdated transitive checksum",
						Time:  "13:52",
						Tone:  kit.TimelineWarning,
					},
					{
						Actor: "Build agent",
						Title: "signing macOS universal binary...",
						Time:  "Now",
						Tone:  kit.TimelineNeutral,
					},
				}, kit.TimelineOptions{Label: "Release activity", Pending: true})
			},
		},
	}
}

func navigationPages() []*docPage {
	return []*docPage{
		{
			ID:       "Breadcrumb",
			Title:    "Breadcrumb",
			Summary:  "Reactive navigation trail with chevron separators and Medium active segment.",
			Keywords: "breadcrumb trail path navigation",
			Code: `path := ui.NewSignal([]string{"Workspace", "Platform", "API gateway"})
kit.Breadcrumb(path, "Page path", func(index int) {
	path.Set(path.Peek()[:index+1])
})`,
			WhenToUse: []string{
				"Show the user's location inside hierarchical pages and let them step back.",
			},
			API: []apiRow{
				{"path", "ui.ListValue[string]", "", "Static or reactive slice of trail labels"},
				{"choose", "func(int)", "", "Callback invoked when a parent breadcrumb is clicked"},
			},
			Preview: func(_ int) {
				full := []string{"Components", "Tables & Lists", "Tree table", "Settings"}
				path := ui.NewSignalFunc(full, slices.Equal)
				demoStack(func() {
					kit.Breadcrumb(path, "Navigation path", func(idx int) {
						path.Set(full[:idx+1])
					})
					demoRow(func() {
						kit.Button("Restore full path", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(func() {
							path.Set(full)
						})
					})
				})
			},
		},
		{
			ID:       "Pagination",
			Title:    "Pagination",
			Summary:  "Ellipsis-folding page bar driven by PaginationState with keyboard navigation and compact variant.",
			Keywords: "pagination pages pagebar table paging",
			Code: `pages := kit.NewPagination(func() int { return 240 }, 20)
kit.Pagination(pages, kit.PaginationOptions{Label: "Results pages"})`,
			WhenToUse: []string{
				"Split large server-backed collections into deterministic pages.",
			},
			API: []apiRow{
				{"NewPagination", "func(ui.Reader[int], int)", "", "Computes page bounds and clamps page changes"},
				{"Compact", "bool", "", "Renders compact 'Page X / Y' summary"},
			},
			Preview: func(_ int) {
				pages := kit.NewPagination(ui.NewSignal(240), 20)
				demoStack(func() {
					kit.Pagination(pages, kit.PaginationOptions{Label: "Pagination"})
					ui.Text(func() string {
						start, end := pages.Bounds()
						return fmt.Sprintf("Showing items %d–%d of 240 (page %d of %d)", start+1, end, pages.Page(), pages.Pages())
					}).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"))
				})
			},
			Variants: func(_ int) {
				demoPanel("Compact variant", func() {
					p := kit.NewPagination(ui.NewSignal(100), 10)
					kit.Pagination(p, kit.PaginationOptions{Compact: true, Label: "Compact pagination"})
				})
			},
		},
		styledPage("NavigationMenu", "Navigation menu", styled.NavigationMenu,
			"Mix direct destinations with groups of links in one navigation bar.",
			[]apiRow{
				{"label", "string", "required", "Name the navigation region."},
				{"build", "func(*NavigationItems)", "required", "Add links or menus with nested destinations."},
			}, keyRow{"Escape", "Dismiss the open panel."}),
		{
			ID:       "Accordion",
			Title:    "Accordion",
			Summary:  "Frameless hairline-separated disclosure sections with smooth spring height collapse.",
			Keywords: "accordion disclosure faq expand collapse",
			Code: `kit.Accordion([]kit.Disclosure{
	{Title: "Does mygoui support WebAssembly?", Open: ui.NewSignal(true), Content: func() {
		ui.Text("Yes, build with GOOS=js GOARCH=wasm.")
	}},
	{Title: "How do tokens adapt to Dark mode?", Content: func() {
		ui.Text("Palette(true, accent) computes Oklab dark tokens.")
	}},
})`,
			WhenToUse: []string{
				"Present stacked FAQ answers or inspector groups that collapse cleanly.",
			},
			API: []apiRow{
				{"sections", "[]Disclosure", "", "Each section accepts Title, Open signal, and Content"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Expand or collapse focused section"},
			},
			Preview: func(_ int) {
				kit.Accordion([]kit.Disclosure{
					{
						Title: "What makes Neutral the default accent?",
						Open:  ui.NewSignal(true),
						Content: func() {
							demoMutedNote("Neutral uses high-contrast monochrome Foreground/Background controls so data, status tones, and icons remain effortless to scan.")
						},
					},
					{
						Title: "Are animations disabled when Reduce motion is on?",
						Open:  ui.NewSignal(false),
						Content: func() {
							demoMutedNote("Yes. Appearance.ReduceMotion and OS preferences synchronize immediately across every spring transition.")
						},
					},
					{
						Title: "Can I customize individual slots without forking?",
						Open:  ui.NewSignal(false),
						Content: func() {
							demoMutedNote("Every major control accepts kit.Override with Leading, Trailing, Content, and Style hooks.")
						},
					},
				})
			},
		},
		{
			ID:       "Collapsible",
			Title:    "Collapsible",
			Summary:  "Single disclosure container with rotating chevron and collapse animation.",
			Keywords: "collapsible expand toggle section",
			Code: `open := ui.NewSignal(true)
kit.Collapsible(kit.Disclosure{
	Title: "Advanced build flags",
	Open:  open,
	Content: func() { ui.Text("-race -count=1") },
})`,
			WhenToUse: []string{
				"Hide secondary options or diagnostic details until requested.",
			},
			API: []apiRow{
				{"Disclosure.Open", "*ui.Signal[bool]", "", "Controls expanded state"},
			},
			Preview: func(_ int) {
				open := ui.NewSignal(true)
				kit.Collapsible(kit.Disclosure{
					Title: "Environment diagnostics",
					Open:  open,
					Content: func() {
						kit.PropertyList(func() {
							kit.KeyValue("Runtime", runtime.GOOS+" / "+runtime.GOARCH, kit.Override{})
							kit.Separator()
							kit.KeyValue("UI kit", "mygoui v0.5.0", kit.Override{})
						})
					},
				})
			},
		},
		{
			ID:       "Steps",
			Title:    "Steps",
			Summary:  "Horizontal and vertical multi-step wizard indicator with completed checkmarks, current ring, and error states.",
			Keywords: "steps stepper wizard onboarding progress flow",
			Code: `step := ui.NewSignal(1)
kit.Steps([]kit.StepItem{
	{Title: "Account", Description: "Configure workspace"},
	{Title: "Security", Description: "Verify 2FA device"},
	{Title: "Deploy", Description: "Launch cluster"},
}, step, kit.StepsOptions{
	Label:    "Onboarding steps",
	OnSelect: func(i int) { step.Set(i) },
})`,
			WhenToUse: []string{
				"Guide users through linear multi-step onboarding, setup, or checkout flows.",
			},
			WhenNotToUse: []string{
				"Use Stepper for numeric value adjustments (- / +) inside forms.",
			},
			API: []apiRow{
				{"current", "IntValue", "", "Active step index (int or reactive reader); len(items) completes all"},
				{"Orientation", "StepsOrientation", "", "StepsHorizontal or StepsVertical"},
				{"OnSelect", "func(int)", "", "Makes completed steps clickable for stepping back"},
			},
			Keyboard: []keyRow{
				{"Arrows / Home / End", "Move focus between step triggers"},
				{"Enter / Space", "Return to a completed step"},
			},
			Preview: func(_ int) {
				step := ui.NewSignal(1)
				items := []kit.StepItem{
					{ID: "plan", Title: "Workspace", Description: "Name and region"},
					{ID: "auth", Title: "Access keys", Description: "Token scopes"},
					{ID: "ship", Title: "Deploy", Description: "Verify rollout"},
				}
				demoStack(func() {
					kit.Steps(items, step, kit.StepsOptions{
						Label:    "Setup progress",
						OnSelect: func(i int) { step.Set(i) },
					})
					demoRow(func() {
						kit.Button("Back", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).
							Disabled(func() bool { return step.Get() <= 0 }).
							OnClick(func() { step.Set(max(0, step.Peek()-1)) })
						kit.Button("Next step", kit.ButtonOptions{Size: kit.Small, Variant: kit.Primary}).
							Disabled(func() bool { return step.Get() >= len(items) }).
							OnClick(func() { step.Set(min(len(items), step.Peek()+1)) })
					})
				})
			},
			Variants: func(_ int) {
				demoPanel("Vertical with error state", func() {
					kit.Steps([]kit.StepItem{
						{Title: "Clone repository", Description: "Fetched 124 objects"},
						{Title: "Compile binary", Error: "Missing CGO toolchain"},
						{Title: "Publish artifact", Description: "Pending build"},
					}, 1, kit.StepsOptions{Orientation: kit.StepsVertical, Label: "Build pipeline"})
				})
			},
		},
		{
			ID:       "DocumentTabs",
			Title:    "Document tabs",
			Summary:  "IDE-style reorderable document tab strip built on beta.13 TabsBase with close buttons, dirty dots, pinned tabs, and + button.",
			Keywords: "document tabs editor strip drag reorder close dirty pinned",
			Code: `tabs := ui.NewSignalFunc([]kit.DocumentTab{
	{Key: "main.go", Title: "main.go", Icon: lucide.FileCode2(), Dirty: true},
	{Key: "tokens.go", Title: "tokens.go", Icon: lucide.Palette()},
}, nil)
selected := ui.NewSignal(0)
kit.DocumentTabs(tabs, selected, kit.DocumentTabsOptions{Label: "Open files"})`,
			WhenToUse: []string{
				"Manage open editors, query buffers, or workspaces with drag reordering and close buttons.",
			},
			API: []apiRow{
				{"NoReorder / NoClose", "bool", "", "Disable beta.13 TabsBase drag reorder or close buttons"},
				{"Dirty / Pinned", "bool", "", "Show unsaved indicator dot or lock icon-only pinned tab"},
				{"OnAdd", "func()", "", "Shows trailing + new-tab action button"},
			},
			Keyboard: []keyRow{
				{"Left / Right / Home / End", "Navigate between open tabs"},
				{"Delete / Backspace", "Close focused unpinned tab"},
			},
			Preview: func(_ int) {
				counter := 3
				tabs := ui.NewSignalFunc([]kit.DocumentTab{
					{Key: "readme", Title: "README.md", Icon: lucide.FileText(), Pinned: true},
					{Key: "actions.go", Title: "actions.go", Icon: lucide.FileCode2(), Dirty: true},
					{Key: "tokens.go", Title: "tokens.go", Icon: lucide.Palette()},
					{Key: "gallery.go", Title: "gallery.go", Icon: lucide.Layers()},
				}, nil)
				selected := ui.NewSignal(1)
				demoStack(func() {
					kit.DocumentTabs(tabs, selected, kit.DocumentTabsOptions{
						Label: "Editor tabs",
						OnAdd: func() {
							counter++
							next := append(slices.Clone(tabs.Peek()), kit.DocumentTab{
								Key:   fmt.Sprintf("untitled-%d", counter),
								Title: fmt.Sprintf("untitled-%d.go", counter),
								Icon:  lucide.FileCode2(),
								Dirty: true,
							})
							tabs.Set(next)
							selected.Set(len(next) - 1)
						},
					})
					ui.Text(func() string {
						list := tabs.Get()
						idx := selected.Get()
						if idx >= 0 && idx < len(list) {
							return "Active document: " + list[idx].Title
						}
						return "No active document"
					}).BaseStyle(s.FontSize(kit.TypeScale.XS))
				})
			},
		},
	}
}

func desktopAndShellPages() []*docPage {
	return []*docPage{
		{
			ID:       "TitleBar",
			Title:    "Title bar & Window",
			Summary:  "Draggable native-integrated TitleBar clearing macOS traffic lights via Context.TitleBar plus WindowOptions & ApplyWindowTheme.",
			Keywords: "titlebar window traffic lights chrome native desktop",
			Code: `mygo.NewWindow(kit.WindowOptions(kit.WindowChrome{
	Title:          "My App",
	Width:          1280,
	Height:         820,
	TitleBarHeight: 52,
	StateKey:       "my-app-window",
	Content:        ui.View(appView),
}))`,
			WhenToUse: []string{
				"Eliminate double-header mismatch by integrating app navigation straight into the native OS titlebar band.",
			},
			API: []apiRow{
				{"WindowOptions / ConfigureWindow", "func(WindowChrome) mygo.WindowOptions", "", "Enables TitleBarHiddenInset, TrafficLightPosition(16,19), light-dark backing"},
				{"TitleBar", "func(TitleBarOptions)", "", "Draggable titlebar clearing ControlsLeft/ControlsRight & RTL mirroring"},
				{"ApplyWindowTheme", "func(*mygo.Window, *Appearance)", "", "Synchronizes NSApp appearance & window button ink"},
			},
			Preview: func(_ int) {
				tokens := kit.CurrentTokens()
				ui.Column().
					BaseStyle(s.Width(s.Fill), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
					})).
					Children(func() {
						kit.TitleBar(kit.TitleBarOptions{
							Title:     "Workspace · Preview",
							MinHeight: 48,
							Embedded:  true,
							Leading: func() {
								ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Align(s.Center)).Children(func() {
									for _, c := range []s.Color{s.Hex("#ff5f57"), s.Hex("#febc2e"), s.Hex("#28c840")} {
										ui.Box().BaseStyle(s.Size(11), s.Radius(999), s.Background(c))
									}
								})
							},
							Trailing: func() {
								kit.Button("Share", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
							},
						})
						ui.Box().BaseStyle(s.Padding(20)).Children(func() {
							demoMutedNote("Look at the top of this very Gallery window—powered by TitleBar + WindowOptions!")
						})
					})
			},
		},
		{
			ID:       "Scaffold",
			Title:    "Scaffold",
			Summary:  "Full desktop shell uniting TitleBar, collapsible Sidebar, main Content, optional right Inspector, and StatusBar.",
			Keywords: "scaffold shell layout sidebar inspector statusbar",
			Code: `kit.Scaffold(kit.ScaffoldOptions{
	TitleBar:         kit.TitleBarOptions{Title: "Inspector"},
	Sidebar:          sidebarFn,
	SidebarCollapsed: collapsed,
	Inspector:        inspectorFn,
	Content:          contentFn,
})`,
			WhenToUse: []string{
				"Build multi-pane desktop apps with unified full-height sidebars and responsive compact drawers.",
			},
			API: []apiRow{
				{"FullWidthTitleBar", "bool", "", "Spans TitleBar across the entire window above split panes"},
				{"CompactWidth", "float32", "", "Breakpoint below which Sidebar switches to a Drawer (default 760)"},
				{"Inspector", "func()", "", "Optional collapsible right rail"},
			},
			Preview: func(_ int) {
				collapsed := ui.NewSignal(false)
				selected := ui.NewSignal("Overview")
				ui.Column().
					BaseStyle(s.Width(s.Fill), s.Height(300), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
					Style(s.Dynamic(func() s.Attr { return s.BorderColor(kit.CurrentTokens()().Border) })).
					Children(func() {
						kit.Scaffold(kit.ScaffoldOptions{
							Embedded:          true,
							FullWidthTitleBar: true,
							SidebarCollapsed:  collapsed,
							TitleBar: kit.TitleBarOptions{
								Title:     "Desktop Shell",
								MinHeight: 44,
								Leading: func() {
									kit.SidebarToggle(collapsed, "Toggle embedded sidebar", kit.Override{})
								},
							},
							Sidebar: func() {
								kit.Sidebar(selected, "Embedded sidebar", func(sidebar *kit.SidebarItems) {
									sidebar.Item("Overview", "Overview", kit.SidebarItemOptions{Icon: lucide.LayoutGrid()})
									sidebar.Item("Metrics", "Metrics", kit.SidebarItemOptions{Icon: lucide.Activity()})
									sidebar.Item("Settings", "Settings", kit.SidebarItemOptions{Icon: lucide.Settings()})
								}, s.Width(s.Fill))
							},
							Content: func() {
								ui.Column().BaseStyle(s.Padding(20), s.Gap(8)).Children(func() {
									ui.Text(func() string { return "Active pane: " + selected.Get() }).BaseStyle(s.FontSize(kit.TypeScale.Base), s.FontWeight(kit.TypeScale.LabelWeight))
									demoMutedNote("Click the toggle icon in the embedded header to collapse/expand the sidebar.")
								})
							},
						})
					})
			},
		},
		{
			ID:       "Sidebar",
			Title:    "Sidebar",
			Summary:  "Neutral navigation sidebar with collapsible SidebarSectionWith counts, search header, and keyboard type-ahead.",
			Keywords: "sidebar navigation section item toggle",
			Code: `selected := ui.NewSignal("Inbox")
open := ui.NewSignal(true)
kit.SidebarWith(selected, "Navigation", kit.SidebarOptions{FadeEdges: true}, func(sidebar *kit.SidebarItems) {
	kit.SidebarSectionWith("Workspace", kit.SidebarSectionOptions{Open: open, Count: "2"}, func() {
		sidebar.Item("Inbox", "Inbox", kit.SidebarItemOptions{Icon: lucide.Inbox()})
		sidebar.Item("Archive", "Archive", kit.SidebarItemOptions{Icon: lucide.Archive()})
	})
})`,
			WhenToUse: []string{
				"Navigate hierarchical or categorized views along the leading edge of a desktop window.",
			},
			API: []apiRow{
				{"Sidebar", "func(*ui.Signal[string], string, func(*SidebarItems), ...style.Attr)", "", "Capture the sidebar in dynamic sections to keep keyboard navigation local"},
				{"SidebarWith", "func(*ui.Signal[string], string, SidebarOptions, func(*SidebarItems))", "", "Adds Header, Footer, FadeEdges, and Borderless options"},
				{"Header, Footer", "func(*SidebarItems)", "nil", "Build fixed rows in the same navigation tree as the scrollable body"},
				{"SidebarSectionWith", "func(string, SidebarSectionOptions, func())", "", "Collapsible group with Count / CountFunc and Action"},
				{"SidebarItems.Item", "func(string, string, SidebarItemOptions)", "", "Neutral capsule selection with optional Icon and Badge"},
			},
			Preview: func(_ int) {
				selected := ui.NewSignal("inbox")
				open := ui.NewSignal(true)
				ui.Box().BaseStyle(s.Width(240), s.Height(240), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
					Style(s.Dynamic(func() s.Attr { return s.BorderColor(kit.CurrentTokens()().Border) })).
					Children(func() {
						kit.SidebarWith(selected, "Mail folders", kit.SidebarOptions{Borderless: true, FadeEdges: true, Style: []s.Attr{s.Width(s.Fill), s.Height(s.Fill)}}, func(sidebar *kit.SidebarItems) {
							kit.SidebarSectionWith("Mailbox", kit.SidebarSectionOptions{Open: open, Count: "3"}, func() {
								sidebar.Item("inbox", "Inbox", kit.SidebarItemOptions{Icon: lucide.Inbox(), Badge: "4"})
								sidebar.Item("sent", "Sent", kit.SidebarItemOptions{Icon: lucide.Send()})
								sidebar.Item("drafts", "Drafts", kit.SidebarItemOptions{Icon: lucide.FileText()})
							})
						})
					})
			},
		},
		{
			ID:       "SplitPane",
			Title:    "Split pane",
			Summary:  "Resizable split container with centered 4×32px pill hover grip, Limits clamping, and Collapsed animation.",
			Keywords: "split pane resizable divider grip",
			Code: `size := ui.NewSignal[float32](220)
kit.SplitPane(size, kit.SplitOptions{
	Limits:     ui.SplitLimits{FirstMin: 140, SecondMin: 200},
	GripAlways: true,
}, firstPane, secondPane)`,
			WhenToUse: []string{
				"Divide workspaces into user-resizable horizontal or vertical panes.",
			},
			API: []apiRow{
				{"Vertical / Percent", "bool", "", "Switches orientation or percentage-based split ratio"},
				{"GripAlways", "bool", "", "Keeps centered pill handle visible at rest"},
			},
			Preview: func(_ int) {
				pos := ui.NewSignal[float32](220)
				ui.Box().BaseStyle(s.Width(s.Fill), s.Height(180), s.Radius(16), s.BorderWidth(1), s.Overflow(s.Clip)).
					Style(s.Dynamic(func() s.Attr {
						t := kit.CurrentTokens()()
						return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
					})).
					Children(func() {
						kit.SplitPane(pos, kit.SplitOptions{
							Limits:     ui.SplitLimits{FirstMin: 120, SecondMin: 160},
							GripAlways: true,
							Style:      []s.Attr{s.Width(s.Fill), s.Height(s.Fill)},
						}, func() {
							ui.Box().BaseStyle(s.Padding(16)).Children(func() {
								ui.Text("Leading pane").BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight))
							})
						}, func() {
							ui.Box().BaseStyle(s.Padding(16)).Children(func() {
								ui.Text("Drag the centered divider grip").BaseStyle(s.FontSize(kit.TypeScale.SM))
							})
						})
					})
			},
		},
		{
			ID:       "ScrollArea",
			Title:    "Scroll area",
			Summary:  "Edges fade only where there’s more to scroll. Try the same list on two backgrounds.",
			Keywords: "scroll area fade FadeColor transparent scrollbar followend",
			Code: `kit.ScrollArea(kit.ScrollAreaOptions{
	FadeEdges: true,
	FadeColor: s.Palette.Surface, // Omit over a gradient or image.
	Style:     []s.Attr{s.Height(200)},
}, content)`,
			WhenToUse: []string{
				"Scroll long lists, code, or documentation with overlay scrollbars and edge fades.",
			},
			API: []apiRow{
				{"Orientation", "ScrollOrientation", "ScrollVertical", "ScrollVertical, ScrollHorizontal, or ScrollBoth"},
				{"FadeEdges", "bool", "false", "Fade up to 28 DIPs at each scrollable edge"},
				{"FadeSize", "float32", "0", "A positive depth enables fading on its own"},
				{"FadeColor", "s.Color", "unset", "Match an opaque background for a gradient overlay. Omit for transparency, images, or Vibrancy."},
				{"OnEdgeChange", "func(ScrollAreaEdges)", "", "Fires when Top/Bottom/Left/Right overflow changes"},
			},
			Preview: func(_ int) {
				demoRow(func() {
					scrollFadeExample("Solid surface", s.Palette.Surface)
					scrollFadeExample("Transparent", s.Transparent)
				})
			},
		},
		{
			ID:       "ToolbarAndStatusBar",
			Title:    "Toolbar & Status bar",
			Summary:  "Keyboard FocusGroup Toolbar that preserves button borders, paired with bottom StatusBar, Separator, and ZStack.",
			Keywords: "toolbar statusbar separator zstack chrome",
			Code: `kit.Toolbar("Actions", func() {
	kit.Button("New", kit.ButtonOptions{Size: kit.Small})
	ui.Spacer()
	kit.Button("Export", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary})
})`,
			WhenToUse: []string{
				"Build desktop action strips and compact bottom telemetry bars.",
			},
			API: []apiRow{
				{"Toolbar", "func(string, func(), ...Attr)", "", "Horizontal FocusGroup toolbar"},
				{"StatusBar", "func(string, func(), ...Attr)", "", "Tabular-nums RoleStatus footer strip"},
				{"Separator / ZStack", "layout helpers", "", "1px hairline divider and layered box container"},
			},
			Preview: func(_ int) {
				ui.Column().
					BaseStyle(s.Width(s.Fill), s.Radius(14), s.BorderWidth(1), s.Overflow(s.Clip)).
					Style(s.Dynamic(func() s.Attr {
						t := kit.CurrentTokens()()
						return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
					})).
					Children(func() {
						kit.Toolbar("Demo toolbar", func() {
							kit.Button("New file", kit.ButtonOptions{Size: kit.Small, Variant: kit.Primary}).OnClick(notifyAction("New file"))
							kit.Button("Format", kit.ButtonOptions{Size: kit.Small, Variant: kit.Secondary}).OnClick(notifyAction("Formatted"))
							ui.Spacer()
							kit.Badge("Ready", kit.Override{})
						})
						ui.Box().BaseStyle(s.Padding(20)).Children(func() {
							kit.ZStack(func() {
								kit.SurfaceMuted(func() {
									ui.Text("ZStack base layer").BaseStyle(s.FontSize(kit.TypeScale.XS))
								}, s.Padding(16, 20), s.Radius(12))
							})
						})
						kit.StatusBar("Demo status", func() {
							ui.Text("main*").BaseStyle(s.FontWeight(kit.TypeScale.LabelWeight))
							kit.Separator()
							ui.Text("UTF-8")
							ui.Spacer()
							ui.Text("Ln 42, Col 8")
						})
					})
			},
		},
		{
			ID:       "Flyout",
			Title:    "Flyout",
			Summary:  "Native OS-level floating window (NewFlyout / FlyoutAnchor / FlyoutSurface) capable of extending beyond parent window bounds.",
			Keywords: "flyout popover native os window desktop tray",
			Code: `host, err := kit.NewFlyout(kit.FlyoutOptions{
	Parent:        mygo.CurrentWindow(),
	AnchorFunc:    func() mygo.Rectangle { return kit.FlyoutAnchor(btn) },
	Placement:     mygo.PlacementBottomEnd,
	Width:         280,
	Height:        180,
	DismissOnBlur: true,
	Surface:       &kit.FlyoutSurfaceOptions{Title: "Quick Inspector", Body: bodyFn},
})`,
			WhenToUse: []string{
				"Present system-tray menus, detached inspector popovers, or menus near screen edges on native desktop.",
			},
			API: []apiRow{
				{"NewFlyout", "func(FlyoutOptions) (*FlyoutHost, error)", "", "Creates desktop OS-level flyout (unavailable on WASM)"},
				{"FlyoutAnchor", "func(ui.Element) mygo.Rectangle", "", "Converts view DIP bounds into zoom-scaled parent window DIPs"},
				{"FlyoutSurface", "func(FlyoutSurfaceOptions)", "", "Elevated popover card inside a flyout window"},
			},
			Preview: func(_ int) {
				kit.FlyoutSurface(kit.FlyoutSurfaceOptions{
					Title:       "FlyoutSurface preview",
					Description: "Renders elevated chrome inside native OS-level flyouts.",
					Body: func() {
						demoMutedNote("Supports dynamic AnchorFunc, Vibrancy, and automatic blur dismissal on macOS/Windows/Linux.")
					},
					Footer: func() {
						ui.Spacer()
						kit.BadgeWith("Desktop native", kit.BadgeOptions{Tone: kit.BadgeSky, Pill: true})
					},
				})
			},
		},
		{
			ID:       "ThemeAndUtilities",
			Title:    "Theme & Utilities",
			Summary:  "KitProvider, ThemeScope, ThemeSwitch, Oklab Tokens/Palette/NeutralScale, MotionTokens, Resource, Debounce, BindShortcut, and BackDrag.",
			Keywords: "theme tokens palette oklab provider scope shortcut resource debounce",
			Code: `appearance := kit.NewAppearance(false, kit.Neutral)
kit.KitProvider(appearance, func() {
	tokens := kit.CurrentTokens()
	debounced := kit.Debounce(query.Get, 200*time.Millisecond)
	_ = tokens
	_ = debounced
})`,
			WhenToUse: []string{
				"Access live theme tokens, isolate local ThemeScope palettes, debounce async queries, or bind reactive shortcuts.",
			},
			API: []apiRow{
				{"KitProvider / ThemeScope", "func(...)", "", "Window-wide and subtree-scoped reactive Tokens"},
				{"Palette / TokensOf / NeutralScale", "token helpers", "", "Resolve Oklab surface, border, text, and shadow tokens"},
				{"Resource / Debounce", "async helpers", "", "Cancellable fetch + reactive debouncer"},
				{"BindShortcut / BackDrag", "interaction helpers", "", "Dynamic shortcut binding and router back-swipe"},
			},
			Preview: func(_ int) {
				tokens := kit.CurrentTokens()
				localDark := kit.Palette(true, kit.Blue).Theme()
				q := ui.NewSignal("mygoui")
				debounced := kit.Debounce(q, 180*time.Millisecond)
				demoStack(func() {
					demoRow(func() {
						for accent := kit.Neutral; accent <= kit.Rose; accent++ {
							a := accent
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(4, 10), s.Radius(999), s.BorderWidth(1)).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									return s.Of(s.Background(t.Surface), s.BorderColor(t.Border))
								})).
								Children(func() {
									ui.Box().BaseStyle(s.Size(12), s.Radius(999)).
										Style(s.Background(func() s.Color { return kit.Palette(tokens().Dark, a).Control.On }))
									ui.Text(a.String()).BaseStyle(s.FontSize(12))
								})
						}
					})
					kit.ThemeScope(localDark, func() {
						kit.Card("Scoped dark ThemeScope", kit.CardOptions{
							Description: "Subtree renders independently of the outer window theme.",
						}, func() {
							kit.Resource(debounced.Get, func(_ context.Context, key string) (string, error) {
								return "Resolved: " + key, nil
							}, kit.ResourceView[string]{
								Loading: func() { ui.Text("Debouncing...").BaseStyle(s.FontSize(kit.TypeScale.XS)) },
								Content: func(res *ui.Async[string]) {
									ui.Text(res).BaseStyle(s.FontSize(kit.TypeScale.XS))
								},
							})
						})
					})
				})
			},
		},
		{
			ID:       "BlocksAndChrome",
			Title:    "Blocks & Chrome",
			Summary:  "Ready-made composition blocks: StatCard, PropertyList, KeyValue, PageHeader, SettingsSection, SettingsShell, MasterDetail, and ConfirmFlow.",
			Keywords: "blocks statcard propertylist keyvalue pageheader settings masterdetail confirmflow",
			Code: `kit.StatCard("Active users", "14,280", kit.StatOptions{
	Delta:   "+12.4%",
	Caption: "Compared to last 30 days",
})`,
			WhenToUse: []string{
				"Compose dashboards, preference panes, and master-detail split views rapidly. See the Blocks tab for full demos.",
			},
			API: []apiRow{
				{"StatCard", "func(string, StringValue, StatOptions)", "", "KPI metric card with trend badge and tabular-nums"},
				{"PropertyList / KeyValue", "helpers", "", "Structured key-value metadata container"},
				{"PageHeader / PageHeaderWith", "helpers", "", "Level-1 heading with optional breadcrumb trail"},
				{"SettingsShell / MasterDetail / ConfirmFlow", "blocks", "", "Full interactive pattern blocks"},
			},
			Preview: func(_ int) {
				demoStack(func() {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(12), s.Wrap(true), s.Width(s.Fill)).Children(func() {
						kit.StatCard("Weekly deploys", "1,284", kit.StatOptions{
							Delta:   "+8.4%",
							Caption: "Across 14 clusters",
							Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(200)}},
						})
						kit.StatCard("P99 latency", "18 ms", kit.StatOptions{
							Delta:   "-3.1%",
							Trend:   kit.BadgeSuccess,
							Caption: "us-east-1 edge",
							Card:    kit.CardOptions{Style: []s.Attr{s.Grow(1), s.Basis(200)}},
						})
					})
					kit.PropertyList(func() {
						kit.KeyValue("Default accent", "Neutral", kit.Override{})
						kit.Separator()
						kit.KeyValue("ConfirmFlow guard", "Built-in AlertDialog", kit.Override{})
					})
				})
			},
		},
	}
}

func scrollFadeExample(title string, color s.Color) {
	ui.Column().BaseStyle(s.Grow(1), s.Basis(240), s.MinWidth(0), s.Gap(8)).Children(func() {
		ui.Text(title).BaseStyle(s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.LabelWeight))
		frame := ui.Box().BaseStyle(s.Width(s.Fill), s.Height(212), s.Radius(14), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip), s.Background(color))
		if color == s.Transparent {
			frame.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{From: s.Hex("#44bcb2"), To: s.Hex("#a08be9"), Angle: 125}, 14)
				p.Clip(r, 14, func() {
					for y := float32(0); y < r.H; y += 16 {
						for x := float32(int(y/16)%2) * 16; x < r.W; x += 32 {
							p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: 16, H: 16}, s.RGB(255, 255, 255).Alpha(.22), 0)
						}
					}
				})
			})
		}
		frame.Children(func() {
			state := ui.NewScrollState()
			state.ScrollTo(0, 68)
			kit.ScrollArea(kit.ScrollAreaOptions{
				Label: title + " activity", FadeEdges: true, FadeColor: color, State: state,
				Style: []s.Attr{s.Width(s.Fill), s.Height(s.Fill)},
			}, func() {
				ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(12), s.Gap(6)).Children(func() {
					for i, event := range []string{"Review requested", "Build started", "Tests passed", "Release approved", "Deploy started", "Health check passed", "Deploy complete", "Release published", "Branch archived"} {
						ui.Row().BaseStyle(
							s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(38), s.Align(s.Center), s.Padding(0, 10), s.Gap(10),
							s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						).Children(func() {
							ui.Textf("09:%02d", 12+4*i).BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
							ui.Text(event).BaseStyle(s.FontSize(kit.TypeScale.SM), s.SingleLine(true), s.MinWidth(0))
						})
					}
				})
			})
		})
	})
}
