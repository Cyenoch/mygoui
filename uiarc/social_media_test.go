package uiarc_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChatThreadSendCopyTypingAndFollowEnd(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		msgs := ui.NewSignalFunc([]kit.ChatMessage{
			{ID: "sys", Role: kit.ChatSystem, Text: "Session started", Day: "Today"},
			{ID: "1", Author: "Alex", Role: kit.ChatUser, Text: "First prompt", Timestamp: "10:00"},
			{ID: "2", Author: "Bot", Role: kit.ChatAssistant, Text: "Initial reply", Timestamp: "10:01"},
		}, nil)
		typing := ui.NewSignal(false)

		tester := ui.NewTesterWith(func() {
			ui.Box().BaseStyle(s.Padding(12), s.Width(540)).Children(func() {
				kit.ChatThread(msgs, kit.ChatThreadOptions{
					Height:      280,
					Typing:      typing.Get,
					TypingLabel: "Bot is thinking...",
					OnSend: func(text string) {
						cur := msgs.Peek()
						msgs.Set(append(append([]kit.ChatMessage(nil), cur...), kit.ChatMessage{
							ID:        fmt.Sprintf("m-%d", len(cur)+1),
							Author:    "Alex",
							Role:      kit.ChatUser,
							Text:      text,
							Timestamp: "10:02",
						}))
					},
				})
			})
		}, 600, 360, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		if !tester.HasText("Session started") || !tester.HasText("Initial reply") {
			t.Fatalf("missing initial chat messages: %v", tester.Texts())
		}
		updated := slices.Clone(msgs.Peek())
		updated[2].Text, updated[2].Timestamp, updated[2].Streaming = "Updated reply", "10:03", true
		msgs.Set(updated)
		tester.Frame()
		if !tester.HasText("Updated reply") || !tester.HasText("10:03") || !tester.HasText("Streaming") {
			t.Fatalf("stale message after same-ID update: %v", tester.Texts())
		}

		// Append many messages to force overflow and verify FollowEnd keeps latest visible.
		cur := msgs.Peek()
		for i := range 10 {
			cur = append(cur, kit.ChatMessage{
				ID:        fmt.Sprintf("extra-%d", i),
				Author:    "Bot",
				Role:      kit.ChatAssistant,
				Text:      fmt.Sprintf("Stream line %d", i),
				Timestamp: "10:02",
			})
		}
		msgs.Set(cur)
		tester.Frame()
		if !tester.HasText("Stream line 9") {
			t.Fatalf("expected FollowEnd to show latest message, got %v", tester.Texts())
		}

		// Send via composer input + Enter key.
		if err := tester.Click("Chat message"); err != nil {
			t.Fatal(err)
		}
		tester.Type("Hello FollowEnd")
		tester.Key(0, ui.KeyEnter)
		tester.Frame()
		if !tester.HasText("Hello FollowEnd") {
			t.Fatalf("expected sent message in thread, got %v", tester.Texts())
		}

		// Toggle typing shimmer.
		typing.Set(true)
		tester.Advance(60 * time.Millisecond)
		if !tester.HasText("Bot is thinking...") {
			t.Fatalf("expected typing shimmer indicator, got %v", tester.Texts())
		}

		// Copy message action.
		if err := tester.Click("Copy message"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(50 * time.Millisecond)
		if tester.Clipboard() == "" {
			t.Fatal("expected copy button to write message text to clipboard")
		}
	}
}

func TestCommentThreadReactionsCollapseAndInlineReply(t *testing.T) {
	comments := ui.NewSignalFunc([]kit.CommentItem{
		{
			ID:     "c1",
			Author: kit.CommentAuthor{ID: "olivia", Name: "Olivia Chen", Role: "Maintainer"},
			Time:   "1h",
			Body:   "Root design note",
			Reactions: []kit.CommentReaction{
				{Emoji: "👍", Count: 2, Mine: false},
			},
			Replies: []kit.CommentItem{
				{
					ID:     "c1-1",
					Author: kit.CommentAuthor{ID: "nathan", Name: "Nathan"},
					Time:   "30m",
					Body:   "Child reply body",
				},
			},
		},
	}, nil)

	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(12), s.Width(580)).Children(func() {
			kit.CommentThread(comments, kit.CommentThreadOptions{Title: "Thread"})
		})
	}, 620, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	if !tester.HasText("2 comments") || !tester.HasText("Child reply body") {
		t.Fatalf("missing initial comments: %v", tester.Texts())
	}

	// Toggle reaction pill.
	if err := tester.Click("React 👍 2"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("3") {
		t.Fatalf("expected reaction count to increment to 3, got %v", tester.Texts())
	}

	// Collapse replies.
	if err := tester.Click("Hide replies"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tester.HasText("Child reply body") {
		t.Fatal("expected child reply to hide when collapsed")
	}

	// Expand again and post an inline reply.
	if err := tester.Click("Show 1 reply"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Reply to Olivia Chen"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Reply to Olivia Chen..."); err != nil {
		t.Fatal(err)
	}
	tester.Type("Nested follow-up")
	tester.Key(0, ui.KeyEnter)
	tester.Frame()
	if !tester.HasText("Nested follow-up") || !tester.HasText("3 comments") {
		t.Fatalf("expected new inline reply and updated 3 comments badge, got %v", tester.Texts())
	}
	updated := slices.Clone(comments.Peek())
	updated[0].Replies = slices.Clone(updated[0].Replies)
	updated[0].Replies[0].Body = "Edited reply"
	updated[0].Replies[0].Reactions = []kit.CommentReaction{{Emoji: "👍", Count: 7}}
	comments.Set(updated)
	tester.Frame()
	if _, ok := tester.Find("React 👍 7"); !ok || !tester.HasText("Edited reply") {
		t.Fatalf("stale nested comment: %v", tester.Texts())
	}
}

func TestNotificationCenterFilterMarkReadDismissAndEmpty(t *testing.T) {
	items := ui.NewSignalFunc([]kit.NotificationItem{
		{ID: "1", Title: "Deploy finished", Description: "Prod v0.5.0 live", Time: "2m", Tone: kit.SuccessTone},
		{ID: "2", Title: "Quota warning", Description: "85% storage used", Time: "9m", Tone: kit.WarningTone},
		{ID: "3", Title: "Old notice", Description: "Already read", Time: "1h", Read: true, Tone: kit.InfoTone},
	}, nil)

	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(24), s.Width(480), s.Height(520), s.Align(s.End)).Children(func() {
			kit.NotificationCenter(items, kit.NotificationCenterOptions{})
		})
	}, 520, 560, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// BadgeAnchor shows 2 unread.
	if !tester.HasExactText("2") {
		t.Fatalf("expected unread badge 2, got %v", tester.Texts())
	}
	if err := tester.Click("Notifications"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()

	if !tester.HasText("2 unread") || !tester.HasText("Deploy finished") {
		t.Fatalf("expected opened notification popover, got %v", tester.Texts())
	}
	updated := slices.Clone(items.Peek())
	updated[2].Title, updated[2].Description = "Edited notice", "New description"
	items.Set(updated)
	tester.Frame()
	if _, ok := tester.Find("Mark unread Edited notice"); !ok || !tester.HasText("New description") {
		t.Fatalf("stale notification: %v", tester.Texts())
	}

	// Filter Unread hides the edited read item.
	if err := tester.Click("Unread"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tester.HasText("Edited notice") {
		t.Fatal("expected Unread filter to hide read items")
	}

	// Mark all read empties Unread view and shows EmptyState.
	if err := tester.Click("Mark all read"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("Nothing unread") {
		t.Fatalf("expected Nothing unread empty state, got %v", tester.Texts())
	}

	// Switch back to All and clear read items.
	if err := tester.Click("View all"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if err := tester.Click("Clear read"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("All clear") {
		t.Fatalf("expected All clear empty state after Clear read, got %v", tester.Texts())
	}
}

func TestCarouselAutoPlayFollowsReduceMotion(t *testing.T) {
	index := ui.NewSignal(0)
	tester := ui.NewTester(func() {
		kit.Carousel([]func(){func() { ui.Text("A") }, func() { ui.Text("B") }},
			kit.CarouselOptions{Index: index, AutoPlay: time.Second, SlideWidth: 260})
	}, 360, 240)
	checkRetained(t, tester)
	tester.Advance(500 * time.Millisecond)
	if tester.Timers() != 1 {
		t.Fatal("autoplay did not start")
	}
	tester.SetPreferences(ui.Preferences{ReduceMotion: true})
	tester.Advance(2 * time.Second)
	if tester.Timers() != 0 || index.Peek() != 0 {
		t.Fatal("autoplay stayed active under ReduceMotion")
	}
	tester.SetPreferences(ui.Preferences{})
	tester.Advance(750 * time.Millisecond)
	if tester.Timers() != 1 || index.Peek() != 0 {
		t.Fatal("autoplay did not restart with a full interval")
	}
	tester.Advance(300 * time.Millisecond)
	if index.Peek() != 1 {
		t.Fatal("autoplay did not advance after resuming")
	}
}

func TestCarouselSnapPagedButtonsDotsAndKeyboard(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		idx := ui.NewSignal(0)
		slides := []func(){
			func() { kit.Card("Slide One", kit.CardOptions{}, nil) },
			func() { kit.Card("Slide Two", kit.CardOptions{}, nil) },
			func() { kit.Card("Slide Three", kit.CardOptions{}, nil) },
		}
		tester := ui.NewTesterWith(func() {
			ui.Box().BaseStyle(s.Padding(16), s.Width(420)).Children(func() {
				kit.Carousel(slides, kit.CarouselOptions{
					Label:      "Showcase",
					Index:      idx,
					SlideWidth: 260,
				})
			})
		}, 460, 260, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		if err := tester.Click("Next slide"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(500 * time.Millisecond)
		if idx.Peek() != 1 {
			t.Fatalf("reduceMotion=%v: expected Next slide -> index 1, got %d", reduceMotion, idx.Peek())
		}

		if err := tester.Click("Slide 3 of 3"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(500 * time.Millisecond)
		if idx.Peek() != 2 {
			t.Fatalf("reduceMotion=%v: expected dot click -> index 2, got %d", reduceMotion, idx.Peek())
		}

		if err := tester.Focus("Showcase"); err != nil {
			t.Fatal(err)
		}
		tester.Key(0, ui.KeyHome)
		tester.Advance(500 * time.Millisecond)
		if idx.Peek() != 0 {
			t.Fatalf("reduceMotion=%v: expected KeyHome -> index 0, got %d", reduceMotion, idx.Peek())
		}
		tester.Key(0, ui.KeyEnd)
		tester.Advance(500 * time.Millisecond)
		if idx.Peek() != 2 {
			t.Fatalf("reduceMotion=%v: expected KeyEnd -> index 2, got %d", reduceMotion, idx.Peek())
		}
	}

	// Wide-viewport regression: maxX < (count-1)*step must still allow reaching and keeping final slides.
	for _, reduceMotion := range []bool{false, true} {
		idx := ui.NewSignal(0)
		slides := []func(){
			func() { kit.Card("Card 1", kit.CardOptions{}, nil) },
			func() { kit.Card("Card 2", kit.CardOptions{}, nil) },
			func() { kit.Card("Card 3", kit.CardOptions{}, nil) },
			func() { kit.Card("Card 4", kit.CardOptions{}, nil) },
		}
		tester := ui.NewTesterWith(func() {
			ui.Box().BaseStyle(s.Padding(16), s.Width(740)).Children(func() {
				kit.Carousel(slides, kit.CarouselOptions{
					Label:      "WideShowcase",
					Index:      idx,
					SlideWidth: 260,
				})
			})
		}, 780, 260, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		if err := tester.Click("Slide 4 of 4"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(600 * time.Millisecond)
		if idx.Peek() != 3 {
			t.Fatalf("wide reduceMotion=%v: expected final slide 3 reachable without snapback, got %d", reduceMotion, idx.Peek())
		}

		if err := tester.Click("Slide 3 of 4"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(600 * time.Millisecond)
		if idx.Peek() != 2 {
			t.Fatalf("wide reduceMotion=%v: expected slide 2 reachable without locking, got %d", reduceMotion, idx.Peek())
		}
	}
}

func TestImageCompareDragKeyboardAndDoubleClickReset(t *testing.T) {
	pos := ui.NewSignal(50.0)
	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(440)).Children(func() {
			kit.ImageCompare(
				func() { ui.Box().BaseStyle(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))) },
				func() { ui.Box().BaseStyle(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#111111"))) },
				kit.ImageCompareOptions{Position: pos, Height: 200},
			)
		})
	}, 480, 250, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	// Keyboard slider adjustment: Shift+Right adds 10%.
	if err := tester.Click("Before and after comparison"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Shift, ui.KeyRight)
	tester.Frame()
	if pos.Peek() != 60 {
		t.Fatalf("expected Shift+Right -> 60, got %.1f", pos.Peek())
	}

	tester.Key(0, ui.KeyHome)
	tester.Frame()
	if pos.Peek() != 0 {
		t.Fatalf("expected Home -> 0, got %.1f", pos.Peek())
	}

	tester.Key(0, ui.KeyEnd)
	tester.Frame()
	if pos.Peek() != 100 {
		t.Fatalf("expected End -> 100, got %.1f", pos.Peek())
	}

	// Pointer drag directly on the focusable center handle updates position accurately.
	pos.Set(50)
	tester.Frame()
	frameRect, ok := tester.Find("Before and after comparison")
	if !ok {
		t.Fatal("expected ImageCompare slider handle element in access tree")
	}
	handleCenter := ui.Point{X: frameRect.X + frameRect.W/2, Y: frameRect.Y + frameRect.H/2}
	dragTarget := ui.Point{X: handleCenter.X - 110, Y: handleCenter.Y}
	tester.Drag(handleCenter, dragTarget)
	tester.Frame()
	if pos.Peek() >= 45 || pos.Peek() <= 5 {
		t.Fatalf("expected dragging center handle left to lower position around ~24%%, got %.1f", pos.Peek())
	}

	// Double-clicking the handle resets position back to 50%.
	handleRect2, ok := tester.Find("Before and after comparison")
	if !ok {
		t.Fatal("expected ImageCompare handle after drag")
	}
	tester.ClickCount(ui.Point{X: handleRect2.X + handleRect2.W/2, Y: handleRect2.Y + handleRect2.H/2}, 2)
	tester.Frame()
	if pos.Peek() != 50 {
		t.Fatalf("expected double-clicking handle to reset to 50%%, got %.1f", pos.Peek())
	}

	// Non-finite Position safety check (no panic/NaN leakage).
	pos.Set(math.NaN())
	tester.Frame()

	// Verify left side renders light pixel and right side renders dark pixel at 50%.
	pos.Set(50)
	tester.Frame()
	img := tester.Image()
	leftPx := img.RGBAAt(80, 120)
	rightPx := img.RGBAAt(380, 120)
	if leftPx == rightPx {
		t.Fatalf("expected clipped Before and After pixels to differ, both=%v", leftPx)
	}
}

func TestExpandableCardAnimatedCounterAndTextShimmerReduceMotion(t *testing.T) {
	for _, reduceMotion := range []bool{false, true} {
		open := ui.NewSignal(false)
		count := ui.NewSignal(100.0)
		shimmerActive := ui.NewSignal(true)

		tester := ui.NewTesterWith(func() {
			ui.Column().BaseStyle(s.Padding(16), s.Width(440), s.Gap(12)).Children(func() {
				kit.ExpandableCard("Details Card", kit.ExpandableCardOptions{
					Description: "Tap to inspect",
					Open:        open,
				}, func() {
					ui.Text("Expanded secret details")
				})
				kit.AnimatedCounter(count, kit.AnimatedCounterOptions{
					Label:    "Revenue",
					Prefix:   "$",
					Decimals: 0,
				})
				kit.TextShimmer("Thinking deeply...", kit.TextShimmerOptions{
					Active: shimmerActive.Get,
				})
			})
		}, 480, 360, ui.TesterOptions{ReduceMotion: reduceMotion})
		checkRetained(t, tester)
		tester.Frame()

		if tester.HasText("Expanded secret details") {
			t.Fatal("expected ExpandableCard collapsed initially")
		}
		if err := tester.Click("Details Card"); err != nil {
			t.Fatal(err)
		}
		tester.Advance(500 * time.Millisecond)
		if !tester.HasText("Expanded secret details") {
			t.Fatalf("reduceMotion=%v: expected expanded details", reduceMotion)
		}
		tester.Key(0, ui.KeyEscape)
		tester.Advance(500 * time.Millisecond)
		if tester.HasText("Expanded secret details") {
			t.Fatalf("reduceMotion=%v: expected Escape to collapse card", reduceMotion)
		}

		// AnimatedCounter transitions to 2500 -> "$2,500".
		count.Set(2500)
		if reduceMotion {
			tester.Frame()
			if !tester.HasExactText("$2,500") {
				t.Fatalf("ReduceMotion=true should snap AnimatedCounter immediately, got %v", tester.Texts())
			}
		} else {
			tester.Advance(80 * time.Millisecond)
			if tester.HasExactText("$100") {
				t.Fatal("ReduceMotion=false should begin interpolating AnimatedCounter")
			}
			tester.Advance(800 * time.Millisecond)
			if !tester.HasExactText("$2,500") {
				t.Fatalf("expected AnimatedCounter to settle at $2,500, got %v", tester.Texts())
			}
		}

		// TextShimmer settles cleanly and stops its FrameLoop when Active toggles false.
		shimmerActive.Set(false)
		tester.Advance(100 * time.Millisecond)
		if !tester.HasExactText("Thinking deeply...") {
			t.Fatalf("expected settled TextShimmer text, got %v", tester.Texts())
		}
		if !reduceMotion && tester.Animating() {
			t.Fatal("expected TextShimmer to stop underlying FrameLoop when Active becomes false")
		}
	}

	// Inactive TextShimmer must not start a running FrameLoop on mount, and AnimatedCounter recovers cleanly from NaN/-0.
	counterVal := ui.NewSignal(math.NaN())
	tester := ui.NewTesterWith(func() {
		ui.Column().BaseStyle(s.Padding(16), s.Gap(8)).Children(func() {
			kit.AnimatedCounter(counterVal, kit.AnimatedCounterOptions{Decimals: 0})
			kit.AnimatedCounter(-0.0001, kit.AnimatedCounterOptions{Decimals: 0, Label: "Tiny"})
			kit.TextShimmer("Idle shimmer", kit.TextShimmerOptions{Active: func() bool { return false }})
		})
	}, 400, 220, ui.TesterOptions{ReduceMotion: false})
	checkRetained(t, tester)
	tester.Frame()

	if tester.Animating() {
		t.Fatal("expected initially inactive TextShimmer not to keep FrameLoop running")
	}
	if tester.HasExactText("-0") {
		t.Fatalf("expected tiny negative value to format as 0 rather than -0, got %v", tester.Texts())
	}
	counterVal.Set(200)
	tester.Advance(40 * time.Millisecond)
	if tester.HasExactText("NaN") {
		t.Fatalf("expected finite recovery interpolation after NaN, got %v", tester.Texts())
	}
	tester.Advance(800 * time.Millisecond)
	if !tester.HasExactText("200") {
		t.Fatalf("expected AnimatedCounter to recover and settle at 200, got %v", tester.Texts())
	}
}

func TestCommentThreadDepthCapHidesReplyButton(t *testing.T) {
	items := ui.NewSignalFunc([]kit.CommentItem{
		{
			ID:     "d0",
			Author: kit.CommentAuthor{ID: "u0", Name: "L0"},
			Body:   "Root",
			Replies: []kit.CommentItem{
				{
					ID:     "d1",
					Author: kit.CommentAuthor{ID: "u1", Name: "L1"},
					Body:   "Depth 1",
					Replies: []kit.CommentItem{
						{
							ID:     "d2",
							Author: kit.CommentAuthor{ID: "u2", Name: "L2"},
							Body:   "Depth 2",
							Replies: []kit.CommentItem{
								{
									ID:     "d3",
									Author: kit.CommentAuthor{ID: "u3", Name: "L3"},
									Body:   "Depth 3 leaf",
								},
							},
						},
					},
				},
			},
		},
	}, nil)

	tester := ui.NewTesterWith(func() {
		ui.Box().BaseStyle(s.Padding(16), s.Width(600)).Children(func() {
			kit.CommentThread(items, kit.CommentThreadOptions{HideComposer: true})
		})
	}, 640, 560, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)
	tester.Frame()

	for _, name := range []string{"Reply to L0", "Reply to L1", "Reply to L2"} {
		if _, ok := tester.Find(name); !ok {
			t.Fatalf("expected %q button above depth cap", name)
		}
	}
	if _, ok := tester.Find("Reply to L3"); ok {
		t.Fatal("expected Reply button to be omitted at max depth 3 where replies would not render")
	}
}
