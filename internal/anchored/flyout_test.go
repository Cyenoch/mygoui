package anchored

import (
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFlyoutCanShowGuardsInvalidAnchorAndStaleSequence(t *testing.T) {
	open := ui.NewSignal(true)
	showAnchor := ui.NewSignal(true)
	var anchor ui.Element
	tt := ui.NewTester(func() {
		ui.Show(showAnchor.Get, func() {
			anchor = ui.Button("Anchor")
		})
	}, 200, 120)
	tt.Frame()

	st := &flyoutState{
		open:     open,
		anchorEl: anchor,
	}
	seq := st.seq.Add(1)
	if !st.canShow(seq) {
		t.Fatal("expected valid open state and anchor to allow showing")
	}
	if st.canShow(seq - 1) {
		t.Fatal("stale sequence must not show")
	}

	// Unmounting the anchor must block pending show without clearing caller open.
	showAnchor.Set(false)
	tt.Frame()
	if anchor.Valid() {
		t.Fatal("anchor remained valid after Show closed")
	}
	if st.canShow(seq) {
		t.Fatal("removed anchor must block pending show")
	}
	if !open.Peek() {
		t.Fatal("blocked show cleared caller open signal")
	}

	// Disposal also blocks pending show while leaving caller open intact.
	showAnchor.Set(true)
	tt.Frame()
	st.anchorEl = anchor
	st.dispose()
	if st.canShow(st.seq.Load()) {
		t.Fatal("disposed state must not show")
	}
	if !open.Peek() {
		t.Fatal("disposal cleared caller open signal")
	}
}

func TestFlyoutBuildUpdatesWidthWithoutRemountOrFocusLoss(t *testing.T) {
	open := ui.NewSignal(true)
	bounds := ui.NewSignal([2]float32{240, 240})
	var focusable ui.Element
	bodyBuilds := 0

	st := &flyoutState{
		open:   open,
		bounds: bounds,
		dark:   ui.NewSignal(false),
		spec: FlyoutSpec{
			Label: "Flyout",
			Body: func() {
				bodyBuilds++
				focusable = ui.Button("Inside")
			},
		},
	}

	var panel ui.Element
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Box().Children(func() {
			panel = st.buildPanel()
		})
	}, 500, 240)
	tt.Frame()

	focusable.Focus()
	tt.Frame()
	if !focusable.Focused() {
		t.Fatal("focusable child did not acquire focus")
	}

	if w, _ := panel.MeasureWithin(1e30, 1e30); w != 240 {
		t.Fatalf("fixed width = %v, want 240", w)
	}

	// Returning from fixed width (240) to content-sized bounds [180, 400]
	// resizes in place without rebuilding the body or dropping focus.
	bounds.Set([2]float32{180, 400})
	tt.Frame()
	if w, _ := panel.MeasureWithin(1e30, 1e30); w != 180 {
		t.Fatalf("content-sized width = %v, want 180", w)
	}
	if bodyBuilds != 1 {
		t.Fatalf("body rebuilt %d times, want 1", bodyBuilds)
	}
	if !focusable.Focused() {
		t.Fatal("keyboard focus was lost when flyout bounds updated")
	}

	// Verify layout width also shrinks inside a fixed-240 root container (as a
	// native flyout window is before FitContent resizes it) so e.moved advances.
	scrollPanelBounds := ui.NewSignal([2]float32{240, 240})
	scrollSt := &flyoutState{
		open:   open,
		bounds: scrollPanelBounds,
		dark:   ui.NewSignal(false),
		spec: FlyoutSpec{
			Body: func() {
				ui.ScrollView().Style(style.Width(style.Fill)).Children(func() {
					ui.Text("Short")
				})
			},
		},
	}
	var p2 ui.Element
	tt2 := ui.NewTester(func() {
		theme.ApplyMode(false)
		p2 = scrollSt.buildPanel()
	}, 240, 200)
	tt2.Frame()
	if got := p2.Bounds().W; got != 240 {
		t.Fatalf("laid-out initial width = %v, want 240", got)
	}
	scrollPanelBounds.Set([2]float32{180, 400})
	tt2.Frame()
	if got := p2.Bounds().W; got != 180 {
		t.Fatalf("laid-out shrunk width in 240 root = %v, want 180", got)
	}

	// Updating back to another fixed width also keeps focus and single build.
	bounds.Set([2]float32{300, 300})
	tt.Frame()
	if w, _ := panel.MeasureWithin(1e30, 1e30); w != 300 {
		t.Fatalf("updated fixed width = %v, want 300", w)
	}
	if bodyBuilds != 1 || !focusable.Focused() {
		t.Fatalf("bodyBuilds=%d focused=%v, want 1 and true", bodyBuilds, focusable.Focused())
	}
}
