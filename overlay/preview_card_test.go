package overlay

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPreviewCardHoverFocusAndDismiss(t *testing.T) {
	var state PreviewCardState
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			anchor := ui.Button("Profile")
			PreviewCard(anchor, &state, PreviewCardOptions{
				Body: func() { ui.Button("Follow") },
			})
		})
	}, 480, 320)
	anchor, ok := tt.Find("Profile")
	if !ok {
		t.Fatal("missing preview anchor")
	}
	tt.MoveTo(ui.Point{X: anchor.X + anchor.W/2, Y: anchor.Y + anchor.H/2})
	tt.Frame()
	if !tt.HasText("Follow") {
		t.Fatal("hover did not show preview")
	}
	tt.Advance(300 * time.Millisecond)
	panel, ok := tt.Find("Follow")
	if !ok {
		t.Fatal("missing interactive preview content")
	}
	tt.MoveTo(ui.Point{X: panel.X + panel.W/2, Y: panel.Y + panel.H/2})
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Follow") {
		t.Fatal("preview closed when pointer entered it")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Open.Peek() {
		t.Fatal("Escape did not dismiss preview")
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !state.Open.Peek() {
		t.Fatal("keyboard focus did not show preview")
	}
}

func TestPreviewCardPointerReentersAndActionWorks(t *testing.T) {
	var state PreviewCardState
	var panelEl ui.Element
	actions := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Padding(24)).Children(func() {
			anchor := ui.Button("Profile")
			PreviewCard(anchor, &state, PreviewCardOptions{
				Label: "Profile preview",
				Body:  func() { ui.Button("Follow").OnClick(func() { actions++ }) },
				Ref:   &panelEl,
			})
		})
	}, 480, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	anchor, _ := tt.Find("Profile")
	tt.MoveTo(ui.Point{X: anchor.X + anchor.W/2, Y: anchor.Y + anchor.H/2})
	tt.Frame()
	panel := panelEl.Bounds()
	if panel.W != 256 {
		t.Fatalf("preview width=%v, want 256", panel.W)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(100 * time.Millisecond)
	if !state.Open.Peek() {
		t.Fatal("preview closed before the pointer could return")
	}
	tt.MoveTo(ui.Point{X: panel.X + panel.W/2, Y: panel.Y + panel.H/2})
	tt.Advance(200 * time.Millisecond)
	if !state.Open.Peek() {
		t.Fatal("preview closed after the pointer entered its panel")
	}
	if err := tt.Click("Follow"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || !state.Open.Peek() {
		t.Fatalf("preview action: actions=%d open=%v", actions, state.Open.Peek())
	}
	tt.ClickAt(ui.Point{X: 2, Y: 2})
	if state.Open.Peek() {
		t.Fatal("outside press did not dismiss the preview")
	}
}

func TestPreviewCardClosesWhenAnchorDisappears(t *testing.T) {
	var state PreviewCardState
	showAnchor := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Show(showAnchor.Get, func() {
			anchor := ui.Button("Profile")
			PreviewCard(anchor, &state, PreviewCardOptions{Body: func() { ui.Text("Preview") }})
		})
	}, 480, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	anchor, _ := tt.Find("Profile")
	tt.MoveTo(ui.Point{X: anchor.X + anchor.W/2, Y: anchor.Y + anchor.H/2})
	tt.Frame()
	if !state.Open.Peek() {
		t.Fatal("preview did not open")
	}
	showAnchor.Set(false)
	tt.Frame()
	if state.Open.Peek() || tt.HasText("Preview") {
		t.Fatal("preview remained open after its anchor disappeared")
	}
	showAnchor.Set(true)
	tt.MoveTo(ui.Point{X: 400, Y: 280})
	tt.Frame()
	if state.Open.Peek() {
		t.Fatal("preview reopened without hover or focus")
	}
}

func TestPreviewCardClosesWhenPointerLeavesWindow(t *testing.T) {
	var state PreviewCardState
	var panelEl ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			anchor := ui.Button("Profile").Style(s.Position(s.Absolute), s.Left(350), s.Top(24))
			PreviewCard(anchor, &state, PreviewCardOptions{
				Body: func() { ui.Button("Follow") },
				Ref:  &panelEl,
			})
		})
	}, 640, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	anchor, ok := tt.Find("Profile")
	if !ok {
		t.Fatal("missing preview anchor")
	}
	tt.MoveTo(ui.Point{X: anchor.X + anchor.W/2, Y: anchor.Y + anchor.H/2})
	tt.Frame()
	panel := panelEl.Bounds()
	if !state.Open.Peek() || panel.W == 0 {
		t.Fatal("preview did not open")
	}
	x, y := panel.X+panel.W/2, panel.Y+panel.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Advance(time.Second)
	if !state.Open.Peek() {
		t.Fatal("preview did not stay open over its panel")
	}
	// Tester has no PointerLeave event. Shrinking the window around the
	// stationary pointer exercises the same stale-coordinate condition.
	tt.Resize(x-1, 320)
	tt.Advance(time.Second)
	tt.Frame()
	if state.Open.Peek() || tt.HasText("Follow") {
		t.Fatal("preview stayed open after the pointer left the window")
	}
}

func TestPreviewCardStaysOpenWhilePanelHasFocus(t *testing.T) {
	var state PreviewCardState
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
			anchor := ui.Button("Profile")
			PreviewCard(anchor, &state, PreviewCardOptions{
				Body: func() { ui.Button("Follow") },
			})
			ui.Button("Next")
		})
	}, 480, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Profile") || !state.Open.Peek() || !tt.HasText("Follow") {
		t.Fatalf("preview did not open on anchor focus: focused=%v open=%v", tt.Focused("Profile"), state.Open.Peek())
	}
	tt.MoveTo(ui.Point{X: -1, Y: -1})
	tt.Advance(time.Second)
	if !state.Open.Peek() || !tt.HasText("Follow") {
		t.Fatal("preview closed while its anchor had focus")
	}
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if !tt.Focused("Next") || state.Open.Peek() {
		t.Fatalf("preview stayed open after focus left the anchor: nextFocused=%v open=%v", tt.Focused("Next"), state.Open.Peek())
	}
}
