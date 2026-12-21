package gallery

import (
	"fmt"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func socialAndMediaPages() []*docPage {
	return []*docPage{
		{
			ID:       "ChatThread",
			Title:    "Chat thread",
			Summary:  "Desktop AI and IM conversation thread powered by beta.13 ScrollView.FollowEnd, AvatarWith, streaming TextShimmer, copy actions, and composer.",
			Keywords: "chat thread messages ai assistant conversation followend stream",
			Code: `msgs := ui.NewSignalFunc([]kit.ChatMessage{
	{ID: "1", Author: "Alex", Role: kit.ChatUser, Text: "Summarize the beta.13 migration.", Timestamp: "14:02"},
	{ID: "2", Author: "Model", Role: kit.ChatAssistant, Text: "Native ui/chart, SnapPaged, and FollowEnd are wired.", Timestamp: "14:02"},
}, nil)
kit.ChatThread(msgs, kit.ChatThreadOptions{
	OnSend: func(text string) { /* append user message */ },
})`,
			WhenToUse: []string{
				"Build AI assistant panels, support threads, or team chat logs that stay pinned to the newest message.",
			},
			API: []apiRow{
				{"messages", "ui.ListValue[ChatMessage]", "", "Static slice, signal, or reactive reader of messages"},
				{"Typing / TypingLabel", "func() bool / string", "", "Shows animated TextShimmer typing indicator at the end"},
				{"OnSend / ComposerSlot", "func(string) / func()", "", "Handles Enter/button sends or replaces the bottom composer"},
				{"HideCopy / HideComposer", "bool", "", "Hide per-message copy buttons or bottom input bar"},
			},
			Keyboard: []keyRow{
				{"Enter", "Send composer message when input is non-empty"},
			},
			Preview: func(_ int) {
				msgs := ui.NewSignalFunc([]kit.ChatMessage{
					{ID: "sys", Role: kit.ChatSystem, Text: "Session linked to workspace main", Day: "Today"},
					{ID: "m1", Author: "Daniel", Role: kit.ChatUser, Text: "Can we verify FollowEnd and streaming shimmer in the gallery?", Timestamp: "14:18"},
					{ID: "m2", Author: "Copilot", Role: kit.ChatAssistant, Text: "Sure! ScrollView.FollowEnd keeps the newest reply pinned while streaming updates arrive.", Timestamp: "14:19"},
				}, nil)
				typing := ui.NewSignal(false)
				demoStack(func() {
					kit.ChatThread(msgs, kit.ChatThreadOptions{
						Height:      310,
						Typing:      typing.Get,
						TypingLabel: "Copilot is thinking...",
						OnSend: func(text string) {
							cur := msgs.Peek()
							nextID := fmt.Sprintf("u-%d", len(cur)+1)
							msgs.Set(append(append([]kit.ChatMessage(nil), cur...), kit.ChatMessage{
								ID:        nextID,
								Author:    "Daniel",
								Role:      kit.ChatUser,
								Text:      text,
								Timestamp: "Just now",
							}))
						},
					})
					demoRow(func() {
						kit.Switch(typing, "Simulate typing shimmer", kit.CheckOptions{})
					})
				})
			},
		},
		{
			ID:       "CommentThread",
			Title:    "Comment thread",
			Summary:  "Nested discussion thread with 1px vertical guide lines, role badges, toggleable reactions, collapsible replies, and inline reply composers.",
			Keywords: "comment thread reply reactions discussion nested collapse",
			Code: `kit.CommentThread(comments, kit.CommentThreadOptions{
	Title: "Design review",
	OnReply: func(parentID, text string) { /* persist reply */ },
	OnReact: func(commentID, emoji string) { /* toggle reaction */ },
})`,
			WhenToUse: []string{
				"Attach threaded review notes, issue discussions, or document annotations with nested replies.",
			},
			API: []apiRow{
				{"comments", "ui.ListValue[CommentItem]", "", "Root comments and nested Replies tree"},
				{"OnReply / OnReact", "callbacks", "", "Optional hooks when user submits a reply or toggles a reaction"},
				{"HideComposer", "bool", "", "Hide the root comment composer at the bottom"},
			},
			Preview: func(_ int) {
				comments := ui.NewSignalFunc([]kit.CommentItem{
					{
						ID:     "c1",
						Author: kit.CommentAuthor{ID: "olivia", Name: "Olivia Chen", Role: "Maintainer"},
						Time:   "2h ago",
						Body:   "Aligned the surface tokens and 1px hairline guides with TreeTable so nested threads feel native.",
						Reactions: []kit.CommentReaction{
							{Emoji: "👍", Count: 4, Mine: true},
							{Emoji: "🚀", Count: 2},
						},
						Replies: []kit.CommentItem{
							{
								ID:     "c1-1",
								Author: kit.CommentAuthor{ID: "nathan", Name: "Nathan Brooks"},
								Time:   "1h ago",
								Body:   "Checked both light and dark Neutral palettes—contrast on muted timestamps looks sharp.",
								Reactions: []kit.CommentReaction{
									{Emoji: "❤️", Count: 1},
								},
							},
						},
					},
				}, nil)
				kit.CommentThread(comments, kit.CommentThreadOptions{
					Title: "Component Review",
				})
			},
		},
		{
			ID:       "NotificationCenter",
			Title:    "Notification center",
			Summary:  "Bell trigger with BadgeAnchor unread badge opening an elevated Popover with All/Unread SegmentedControl, Mark all read, dismiss, and EmptyState.",
			Keywords: "notification center bell popover unread badge alert inbox",
			Code: `items := ui.NewSignalFunc([]kit.NotificationItem{
	{ID: "1", Title: "Build #418 succeeded", Description: "All 110 gallery pages passed.", Time: "2m", Tone: kit.SuccessTone},
}, nil)
kit.NotificationCenter(items, kit.NotificationCenterOptions{})`,
			WhenToUse: []string{
				"Provide an app-wide inbox for async task completions, mentions, and system alerts.",
			},
			API: []apiRow{
				{"items", "*ui.Signal[[]NotificationItem]", "", "Caller-owned notification list"},
				{"Open / Placement", "*ui.Signal[bool] / ui.Placement", "", "Controlled popover open state and anchor placement"},
				{"OnMarkRead / OnMarkAllRead / OnDismiss / OnClearRead", "callbacks", "", "Optional sync hooks on item actions"},
			},
			Preview: func(_ int) {
				items := ui.NewSignalFunc([]kit.NotificationItem{
					{ID: "n1", Title: "Release v0.5.0 staged", Description: "Visual QA verified across Light and Dark palettes.", Time: "2m", Tone: kit.SuccessTone},
					{ID: "n2", Title: "Olivia mentioned you", Description: "Requested review on charts.go Oklab palette.", Time: "18m", Actor: &kit.AvatarItem{Name: "Olivia Chen", Status: kit.AvatarOnline}},
					{ID: "n3", Title: "WASM bundle ready", Description: "gallery.wasm compiled cleanly (0 warnings).", Time: "1h", Read: true, Tone: kit.InfoTone},
				}, nil)
				demoRow(func() {
					kit.NotificationCenter(items, kit.NotificationCenterOptions{
						Placement: ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 8},
					})
					kit.Button("Add alert", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
						cur := items.Peek()
						id := fmt.Sprintf("n-%d", len(cur)+1)
						items.Set(append([]kit.NotificationItem{{
							ID:          id,
							Title:       "New deploy queued",
							Description: "Edge worker rollout starting in us-east-1.",
							Time:        "now",
							Tone:        kit.WarningTone,
						}}, cur...))
					})
				})
			},
		},
		{
			ID:       "Carousel",
			Title:    "Carousel",
			Summary:  "Paged card carousel powered by beta.13 style.SnapPaged with circular prev/next buttons, morphing capsule dot indicators, keyboard arrows, and AutoPlay.",
			Keywords: "carousel slider cards snap paged autoplay dots",
			Code: `kit.Carousel([]func(){
	func() { kit.Card("Slide 1", kit.CardOptions{}, body1) },
	func() { kit.Card("Slide 2", kit.CardOptions{}, body2) },
}, kit.CarouselOptions{SlideWidth: 280})`,
			WhenToUse: []string{
				"Present a small horizontal sequence of featured cards, templates, or onboarding highlights.",
			},
			API: []apiRow{
				{"slides", "[]func()", "", "Slide builder closures rendered inside SnapPaged ScrollView"},
				{"Index", "*ui.Signal[int]", "", "Optional controlled active slide index"},
				{"SlideWidth / Gap", "float32", "", "Card width (default 300) and inter-slide gap (default 14)"},
				{"Loop / AutoPlay", "bool / time.Duration", "", "Wrap-around navigation and ReduceMotion-safe rotation"},
			},
			Keyboard: []keyRow{
				{"Left / Right", "Step to previous or next slide"},
				{"Home / End", "Jump to first or last slide"},
			},
			Preview: func(_ int) {
				idx := ui.NewSignal(0)
				specs := []struct {
					title, desc, tag string
					tone             kit.BadgeTone
				}{
					{"Oklab Tokens", "Perceptually uniform light & dark ramps.", "Tokens", kit.BadgeSky},
					{"Native TitleBar", "Unified 52px chrome with traffic light inset.", "Chrome", kit.BadgeTeal},
					{"TreeTable & Grid", "10,000-row virtualized data tables.", "Data", kit.BadgeViolet},
					{"Charts & Motion", "Native ui/chart + GPU ColorEffect shimmer.", "Charts", kit.BadgeGreen},
				}
				slides := make([]func(), len(specs))
				for i, sp := range specs {
					item := sp
					slides[i] = func() {
						kit.Card(item.title, kit.CardOptions{
							Description: item.desc,
							Heading: kit.Override{
								Trailing: func() {
									kit.BadgeWith(item.tag, kit.BadgeOptions{Tone: item.tone, Pill: true})
								},
							},
							Style: []s.Attr{s.Width(s.Fill), s.Padding(16)},
						}, func() {
							demoMutedNote("Swipe, drag scrollbar, click dots, or press arrow keys.")
						})
					}
				}
				kit.Carousel(slides, kit.CarouselOptions{
					Label:      "Feature highlights",
					Index:      idx,
					SlideWidth: 260,
				})
			},
		},
		{
			ID:       "ImageCompare",
			Title:    "Image compare",
			Summary:  "Interactive before/after split comparison using beta.13 ClipInset, pointer drag/seek, double-click reset, and arrow-key handle control.",
			Keywords: "image compare slider before after split clipinset",
			Code: `pos := ui.NewSignal(50.0)
kit.ImageCompare(beforeLayer, afterLayer, kit.ImageCompareOptions{
	Position: pos,
	Height:   220,
})`,
			WhenToUse: []string{
				"Compare light vs dark UI states, compression quality, or before/after visual renders.",
			},
			API: []apiRow{
				{"before / after", "func()", "", "Arbitrary ui.Element builders layered inside the comparison frame"},
				{"Position", "*ui.Signal[float64]", "", "Split percentage (0..100, default 50)"},
				{"Vertical / HideLabels", "bool", "", "Switch to top/bottom split or hide Before/After pills"},
			},
			Keyboard: []keyRow{
				{"Arrow keys", "Move split divider by 1% (hold Shift for 10%)"},
				{"Home / End", "Reveal full After (0%) or full Before (100%)"},
			},
			Preview: func(_ int) {
				pos := ui.NewSignal(54.0)
				dayTokens := kit.Palette(false, kit.Neutral)
				nightTokens := kit.Palette(true, kit.Neutral)
				demoStack(func() {
					kit.ImageCompare(
						func() {
							ui.Column().BaseStyle(
								s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.Center), s.Gap(8),
								s.Background(dayTokens.Background),
							).Children(func() {
								ui.Text("Daylight Surface").BaseStyle(s.FontSize(20), s.FontWeight(kit.TypeScale.HeadingWeight), s.TextColor(dayTokens.Foreground))
								ui.Text("High-clarity neutrals with resting 1px shadows.").BaseStyle(s.FontSize(13), s.TextColor(dayTokens.TextSecondary))
							})
						},
						func() {
							ui.Column().BaseStyle(
								s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.Center), s.Gap(8),
								s.Background(nightTokens.Background),
							).Children(func() {
								ui.Text("Midnight Surface").BaseStyle(s.FontSize(20), s.FontWeight(kit.TypeScale.HeadingWeight), s.TextColor(nightTokens.Foreground))
								ui.Text("Calibrated Oklab contrast with crisp 1px borders.").BaseStyle(s.FontSize(13), s.TextColor(nightTokens.TextSecondary))
							})
						},
						kit.ImageCompareOptions{
							Position:    pos,
							BeforeLabel: "Light",
							AfterLabel:  "Dark",
							Height:      210,
						},
					)
					demoRow(func() {
						demoMutedNote("Split:")
						ui.Text(func() string { return fmt.Sprintf("%.0f%%", pos.Get()) }).
							BaseStyle(s.FontSize(kit.TypeScale.XS), s.FontFeatures("tnum"), s.FontWeight(kit.TypeScale.LabelWeight))
					})
				})
			},
		},
		{
			ID:       "ExpandableCard",
			Title:    "Expandable card",
			Summary:  "High-craft surface card that expands in place on click with rotatingChevron, spring Collapse/Opacity transition, and Escape-to-collapse.",
			Keywords: "expandable card disclosure collapse smooth spring",
			Code: `kit.ExpandableCard("Edge Gateway SLA", kit.ExpandableCardOptions{
	Description: "99.99% uptime guarantee across 24 PoPs",
}, func() {
	ui.Text("Detailed metrics and failover regions...")
})`,
			WhenToUse: []string{
				"Keep dense settings or status cards scannable while offering expandable inline details.",
			},
			API: []apiRow{
				{"Open / DefaultOpen", "*ui.Signal[bool] / bool", "", "Controlled or initial expanded state"},
				{"Description / Leading / Footer", "string / func()", "", "Optional card subtitle, leading icon slot, and expanded footer"},
			},
			Keyboard: []keyRow{
				{"Enter / Space", "Toggle card expansion"},
				{"Escape", "Collapse open card and return focus to header"},
			},
			Preview: func(_ int) {
				open := ui.NewSignal(true)
				kit.ExpandableCard("Edge Cluster Diagnostics", kit.ExpandableCardOptions{
					Description: "us-east-1 · 18 ms median latency",
					Open:        open,
					Leading: func() {
						ui.Icon(lucide.Server()).BaseStyle(s.Size(18), s.NoShrink(true)).AccessHidden(true)
					},
					Footer: func() {
						kit.Button("Close details", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							open.Set(false)
						})
					},
				}, func() {
					kit.PropertyList(func() {
						kit.KeyValue("Active replicas", "12 / 12", kit.Override{})
						kit.Separator()
						kit.KeyValue("Memory pressure", "41.8%", kit.Override{})
					}, s.Padding(12))
				})
			},
		},
		{
			ID:       "AnimatedCounter",
			Title:    "Animated counter",
			Summary:  "Tabular-nums numeric readout that smoothly interpolates on value changes with Prefix/Suffix/Decimals formatting and instant ReduceMotion snap.",
			Keywords: "animated counter number flip metrics tabular-nums",
			Code: `val := ui.NewSignal(14820.0)
kit.AnimatedCounter(val, kit.AnimatedCounterOptions{
	Label:  "Monthly revenue",
	Prefix: "$",
})`,
			WhenToUse: []string{
				"Display live KPI totals, active connections, or financial readouts without layout jitter.",
			},
			API: []apiRow{
				{"value", "ui.FloatValue", "", "Number, func() float64, *ui.Signal[float64], or *ui.Memo[float64]"},
				{"Prefix / Suffix", "string", "", "Currency symbol or unit suffix"},
				{"Decimals / NoComma", "int / bool", "", "Decimal precision and optional comma grouping toggle"},
			},
			Preview: func(_ int) {
				revenue := ui.NewSignal(48920.0)
				latency := ui.NewSignal(18.4)
				demoStack(func() {
					demoRow(func() {
						kit.Surface(func() {
							kit.AnimatedCounter(revenue, kit.AnimatedCounterOptions{
								Label:  "Monthly recurring",
								Prefix: "$",
							})
						}, s.Padding(18), s.Grow(1), s.Basis(200))
						kit.Surface(func() {
							kit.AnimatedCounter(latency, kit.AnimatedCounterOptions{
								Label:    "Edge latency p50",
								Suffix:   " ms",
								Decimals: 1,
							})
						}, s.Padding(18), s.Grow(1), s.Basis(200))
					})
					demoRow(func() {
						kit.Button("+2,500", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							revenue.Set(revenue.Peek() + 2500)
							latency.Set(max(6.2, latency.Peek()-1.7))
						})
						kit.Button("Reset numbers", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
							revenue.Set(48920)
							latency.Set(18.4)
						})
					})
				})
			},
		},
		{
			ID:       "TextShimmer",
			Title:    "Text shimmer",
			Summary:  "AI thinking and loading shimmer text powered by beta.13 ui/shader ColorEffect and ui.Loop, settling cleanly to static TextSecondary under ReduceMotion.",
			Keywords: "text shimmer ai thinking loading sweep shader gradient",
			Code: `kit.TextShimmer("Reasoning about architecture...", kit.TextShimmerOptions{
	Active: active.Get,
})`,
			WhenToUse: []string{
				"Indicate active AI reasoning, tool execution, or background indexing on a single calm line.",
			},
			API: []apiRow{
				{"text", "ui.StringValue", "", "Static string or reactive string binding"},
				{"Active", "func() bool", "", "When false, settles to solid Foreground text"},
				{"Duration", "time.Duration", "", "Sweep cycle duration (default 1800ms)"},
			},
			Preview: func(_ int) {
				active := ui.NewSignal(true)
				demoStack(func() {
					kit.Surface(func() {
						ui.Column().BaseStyle(s.Gap(10)).Children(func() {
							kit.TextShimmer("Synthesizing execution plan...", kit.TextShimmerOptions{
								Active: active.Get,
							})
							kit.TextShimmer("Indexing 110 documentation pages...", kit.TextShimmerOptions{
								Active:   active.Get,
								Duration: 2200 * time.Millisecond,
								Style:    []s.Attr{s.FontSize(kit.TypeScale.XS)},
							})
						})
					}, s.Padding(18))
					kit.Switch(active, "Shimmer active", kit.CheckOptions{})
				})
			},
		},
		{
			ID:       "TextReveal",
			Title:    "Text reveal",
			Summary:  "Staggered word-by-word and line-by-line entrance animation powered by LivePose and LiveOpacity, honoring ReduceMotion.",
			Keywords: "text reveal stagger entrance animation words lines livepose",
			Code: `replay := ui.NewSignal(0)
kit.TextReveal("Crafted native motion", kit.TextRevealOptions{
	Mode:   kit.RevealByWord,
	Replay: replay,
})`,
			WhenToUse: []string{
				"Introduce hero headings, section titles, or multi-line callouts with calm staggered rhythm.",
			},
			WhenNotToUse: []string{
				"Avoid on dense body paragraphs or frequently updating status badges.",
			},
			API: []apiRow{
				{"Mode", "TextRevealMode", "RevealByWord", "Split and stagger by words (RevealByWord) or lines (RevealByLine)"},
				{"Replay", "*ui.Signal[int]", "nil", "Incrementing the signal replays the entrance reveal"},
				{"Stagger", "time.Duration", "40ms / 80ms", "Delay between consecutive words or lines"},
				{"OffsetY", "float32", "8", "Initial vertical offset in DIPs before rising to 0"},
			},
			Preview: func(_ int) {
				replay := ui.NewSignal(0)
				demoStack(func() {
					kit.Surface(func() {
						ui.Column().BaseStyle(s.Gap(12)).Children(func() {
							kit.TextReveal("Crafted native motion with Oklab clarity", kit.TextRevealOptions{
								Mode:   kit.RevealByWord,
								Replay: replay,
							})
							kit.TextReveal("Staggered word and line entrances\nSettle immediately under ReduceMotion", kit.TextRevealOptions{
								Mode:      kit.RevealByLine,
								Replay:    replay,
								TextStyle: []s.Attr{s.FontSize(kit.TypeScale.SM), s.FontWeight(kit.TypeScale.BodyWeight)},
							})
						})
					}, s.Padding(20))
					demoRow(func() {
						kit.Button("Replay reveal", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							replay.Set(replay.Peek() + 1)
						})
					})
				})
			},
		},
		{
			ID:       "TextMorph",
			Title:    "Text morph",
			Summary:  "Shared-glyph text morphing with smooth spring width transitions when reactive labels change.",
			Keywords: "text morph magic move glyphs width transition label",
			Code: `saved := ui.NewSignal(false)
kit.TextMorph(func() string {
	if saved.Get() {
		return "Saved"
	}
	return "Save draft"
})`,
			WhenToUse: []string{
				"Transition short status labels, button captions, or live state titles with shared characters.",
			},
			API: []apiRow{
				{"text", "func() string", "—", "Reactive string callback observed for morph transitions"},
				{"Animation", "ui.Animation", "Spring.Morph", "Spring or curve driving glyph travel and container width"},
				{"Style / TextStyle", "[]s.Attr", "nil", "Outer clipped box style and inner ui.Text attributes"},
			},
			Preview: func(_ int) {
				states := []string{"Save draft", "Deploying...", "Saved", "Ready to ship"}
				idx := ui.NewSignal(0)
				demoStack(func() {
					kit.Surface(func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Children(func() {
							ui.Icon(lucide.Sparkles()).BaseStyle(s.Size(16)).AccessHidden(true)
							kit.TextMorph(func() string {
								return states[idx.Get()%len(states)]
							}, kit.TextMorphOptions{
								TextStyle: []s.Attr{s.FontSize(kit.TypeScale.LG), s.FontWeight(kit.TypeScale.HeadingWeight)},
							})
						})
					}, s.Padding(20))
					demoRow(func() {
						kit.Button("Cycle label", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							idx.Set((idx.Peek() + 1) % len(states))
						})
					})
				})
			},
		},
		{
			ID:       "SlotText",
			Title:    "Slot text",
			Summary:  "Clipped vertical slot roller for numbers and short status words via LivePose and LiveOpacity, snapping under ReduceMotion.",
			Keywords: "slot text ticker roll counter vertical number status",
			Code: `count := ui.NewSignal(128)
kit.SlotText(func() string {
	return fmt.Sprintf("%d", count.Get())
})`,
			WhenToUse: []string{
				"Animate discrete counters, queue depths, or compact status pills vertically in place.",
			},
			API: []apiRow{
				{"text", "func() string", "—", "Reactive string provider triggering vertical slot transitions"},
				{"Direction", "SlotTextDirection", "SlotUp", "SlotUp (slides upward) or SlotDown (slides downward)"},
				{"OffsetY", "float32", "18", "Vertical travel distance in DIPs inside the clipped frame"},
			},
			Preview: func(_ int) {
				count := ui.NewSignal(128)
				statuses := []string{"Queued", "Building", "Healthy"}
				statusIdx := ui.NewSignal(0)
				demoStack(func() {
					demoRow(func() {
						kit.Surface(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Children(func() {
								demoMutedNote("Workers")
								kit.SlotText(func() string {
									return fmt.Sprintf("%d", count.Get())
								}, kit.SlotTextOptions{
									TextStyle: []s.Attr{s.FontSize(kit.TypeScale.XL), s.FontWeight(kit.TypeScale.HeadingWeight)},
								})
							})
						}, s.Padding(16))
						kit.Surface(func() {
							ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Children(func() {
								demoMutedNote("State")
								kit.SlotText(func() string {
									return statuses[statusIdx.Get()%len(statuses)]
								}, kit.SlotTextOptions{
									Direction: kit.SlotDown,
									TextStyle: []s.Attr{s.FontSize(kit.TypeScale.Base), s.FontWeight(kit.TypeScale.LabelWeight)},
								})
							})
						}, s.Padding(16))
					})
					demoRow(func() {
						kit.Button("+1 worker", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							count.Set(count.Peek() + 1)
						})
						kit.Button("-1 worker", kit.ButtonOptions{Variant: kit.Ghost, Size: kit.Small}).OnClick(func() {
							count.Set(max(0, count.Peek()-1))
						})
						kit.Button("Next status", kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).OnClick(func() {
							statusIdx.Set((statusIdx.Peek() + 1) % len(statuses))
						})
					})
				})
			},
		},
	}
}
