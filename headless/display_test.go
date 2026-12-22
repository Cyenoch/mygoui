package headless

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func displayNoReactivityWarnings(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u, st := tt.Untracked(), tt.StaticEffects(); len(u)+len(st) != 0 {
		t.Fatalf("reactivity warnings: untracked=%v static=%v", u, st)
	}
}

func TestDisplayAvatarStatusAndFallbackDelay(t *testing.T) {
	status := ui.NewSignal(ImageLoading)
	keptStatus := ui.NewSignal(ImageLoading)
	var seen []ImageStatus
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			a := Avatar(status, "Ada Lovelace")
			ui.Watch(a.Status, func(next, _ ImageStatus) { seen = append(seen, next) })
			a.Root.Style(s.Width(40), s.Height(40)).Children(func() {
				a.Image(nil).Style(s.Width(40), s.Height(40))
				a.Fallback(200 * time.Millisecond).Children(func() { ui.Text("AL") })
			})

			b := Avatar(keptStatus, "Grace Hopper")
			b.Root.Style(s.Width(40), s.Height(40)).Children(func() {
				b.Image(nil, true).Label("GH photo").Style(s.Width(40), s.Height(40))
				b.Fallback(0).Children(func() { ui.Text("GH") })
			})
		})
	}, 200, 100)

	if _, ok := tt.Find("AL"); ok {
		t.Fatal("delayed fallback appeared before delay elapsed")
	}
	if _, ok := tt.Find("GH"); !ok {
		t.Fatal("zero-delay fallback should show immediately while loading")
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "Ada Lovelace"); !ok {
		t.Fatal("avatar missing RoleImage accessible node")
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "GH photo"); ok {
		t.Fatal("keepMounted image should be hidden from accessibility while loading")
	}

	// Loading -> Loaded before delay cancels fallback.
	tt.Advance(100 * time.Millisecond)
	status.Set(ImageLoaded)
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.Find("AL"); ok {
		t.Fatal("fallback showed after image loaded before delay")
	}

	// Leaving loaded re-arms the fallback delay.
	status.Set(ImageError)
	tt.Frame()
	if _, ok := tt.Find("AL"); ok {
		t.Fatal("fallback should wait for delay after re-entering error state")
	}
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("AL"); !ok {
		t.Fatal("fallback did not appear after delay elapsed")
	}

	// Loading -> Loaded hides zero-delay fallback and exposes kept image to AT.
	keptStatus.Set(ImageLoaded)
	tt.Frame()
	if _, ok := tt.Find("GH"); ok {
		t.Fatal("fallback remained visible after image loaded")
	}
	if !slices.Equal(seen, []ImageStatus{ImageLoading, ImageLoaded, ImageError}) {
		t.Fatalf("unexpected status transitions: %v", seen)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayAvatarInitials(t *testing.T) {
	status := ui.NewSignal(ImageIdle)
	tt := ui.NewTester(func() {
		avatar := Avatar(status, "  émilie du Châtelet ")
		avatar.Root.Children(func() { avatar.Initials() })
	}, 100, 60)
	defer tt.Close()
	for _, next := range []ImageStatus{ImageIdle, ImageLoaded, ImageError} {
		status.Set(next)
		tt.Frame()
		if _, visible := tt.Find("ÉC"); visible != (next != ImageLoaded) {
			t.Fatalf("initials visible=%t for status %v", visible, next)
		}
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayMeterAndProgress(t *testing.T) {
	disk := ui.NewSignal(25.0)
	job := ui.NewSignal(math.NaN())
	var indEl, progIndEl ui.Element
	var status ProgressStatus
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(200)).Children(func() {
			m := Meter(disk, "", MeterOptions{
				Min: 0, Max: 50,
				Format:    func(v float64) string { return fmt.Sprintf("%.0f GB", v) },
				ValueText: func(f string, _ float64) string { return f + " used" },
			})
			m.Root.Children(func() {
				m.Label("Storage")
				m.Value()
				m.Track().Style(s.Width(100), s.Height(8)).Children(func() {
					indEl = m.Indicator().Style(s.Height(8))
				})
			})

			p := Progress(job, "", ProgressOptions{
				Min: 0, Max: 100,
				ValueText: func(f string, _ float64, ind bool) string {
					if ind {
						return "Preparing"
					}
					return f
				},
			})
			ui.Effect(func() { status = p.Status() })
			p.Root.Children(func() {
				p.Label("Upload")
				p.Value(func(f string, _ float64, ind bool) string {
					if ind {
						return "..."
					}
					return f
				})
				p.Track().Style(s.Width(100), s.Height(6)).Children(func() {
					progIndEl = p.Indicator().Style(s.Height(6))
				})
			})
		})
	}, 260, 200)

	// Meter checks.
	meterNode, ok := tt.AccessByRole(ui.RoleMeter, "Storage")
	if !ok {
		t.Fatalf("meter missing RoleMeter: %+v", tt.Access().Nodes)
	}
	if meterNode.Min != 0 || meterNode.Max != 50 || meterNode.Now != 25 || meterNode.Value != "25 GB used" {
		t.Fatalf("unexpected meter access node: %+v", meterNode)
	}
	if !tt.HasText("25 GB") {
		t.Fatalf("meter value missing from texts: %v", tt.Texts())
	}
	if got := indEl.LayoutBounds().W; got != 50 {
		t.Fatalf("meter indicator width = %v, want 50", got)
	}

	disk.Set(50)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	if got := indEl.LayoutBounds().W; got <= 50 || got >= 100 {
		t.Fatalf("meter width during transition = %v", got)
	}
	tt.Advance(200 * time.Millisecond)
	if got := indEl.LayoutBounds().W; got != 100 {
		t.Fatalf("meter indicator width after update = %v, want 100", got)
	}

	// Progress indeterminate checks.
	if status != ProgressIndeterminate {
		t.Fatalf("status = %v, want ProgressIndeterminate", status)
	}
	progNode, ok := tt.AccessByRole(ui.RoleProgress, "Upload")
	if !ok {
		t.Fatalf("progress missing RoleProgress: %+v", tt.Access().Nodes)
	}
	if progNode.Now >= progNode.Min || progNode.Value != "Preparing" {
		t.Fatalf("indeterminate progress node = %+v", progNode)
	}
	if !tt.HasText("...") {
		t.Fatalf("indeterminate value text missing: %v", tt.Texts())
	}
	if got := progIndEl.LayoutBounds().W; got != 0 {
		t.Fatalf("indeterminate indicator width = %v, want 0", got)
	}

	// Progressing.
	job.Set(40)
	tt.Frame()
	if status != ProgressProgressing {
		t.Fatalf("status = %v, want ProgressProgressing", status)
	}
	tt.Advance(60 * time.Millisecond)
	if got := progIndEl.LayoutBounds().W; got <= 0 || got >= 40 {
		t.Fatalf("progress width during transition = %v", got)
	}
	tt.Advance(200 * time.Millisecond)
	if got := progIndEl.LayoutBounds().W; got != 40 {
		t.Fatalf("progressing indicator width = %v, want 40", got)
	}
	if !tt.HasText("40%") {
		t.Fatalf("progressing value missing: %v", tt.Texts())
	}

	// Complete.
	tt.SetReduceMotion(true)
	job.Set(100)
	tt.Frame()
	if got := progIndEl.LayoutBounds().W; got != 100 {
		t.Fatalf("reduced motion progress width = %v, want 100", got)
	}
	if status != ProgressComplete {
		t.Fatalf("status = %v, want ProgressComplete", status)
	}
	progNode, _ = tt.AccessByRole(ui.RoleProgress, "Upload")
	if progNode.Now != 100 || progNode.Value != "100%" {
		t.Fatalf("complete progress node = %+v", progNode)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplaySeparator(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			Separator().Label("Horizontal rule").Style(s.Width(100), s.Height(1))
			Separator(ui.Vertical).Label("Vertical rule").Style(s.Width(1), s.Height(40))
		})
	}, 200, 100)
	h, ok := tt.AccessByRole(ui.RoleSeparator, "Horizontal rule")
	if !ok {
		t.Fatal("missing horizontal separator")
	}
	v, ok := tt.AccessByRole(ui.RoleSeparator, "Vertical rule")
	if !ok {
		t.Fatal("missing vertical separator")
	}
	if !h.Horizontal || h.Vertical {
		t.Fatalf("expected horizontal separator orientation: %+v", h)
	}
	if !v.Vertical || v.Horizontal {
		t.Fatalf("expected vertical separator orientation: %+v", v)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayScrollAreaAndCustomScrollbar(t *testing.T) {
	state := ui.NewScrollState()
	var saState ScrollAreaState
	var vBar ScrollbarParts
	var thumbEl, cornerEl ui.Element
	tt := ui.NewTester(func() {
		sa := ScrollArea(state, ScrollAreaOptions{
			Label:       "Feed",
			Orientation: ui.Horizontal | ui.Vertical,
			Threshold:   ScrollEdges{YStart: 5, YEnd: 5},
		})
		ui.Effect(func() { saState = sa.State() })
		sa.Root.Style(s.Width(120), s.Height(100), s.Position(s.Relative)).Children(func() {
			sa.Viewport().Style(s.Width(120), s.Height(100)).Children(func() {
				sa.Content().Style(s.Width(300), s.Height(400))
			})
			vBar = sa.Scrollbar(ui.Vertical)
			vBar.Root.Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Width(12), s.Height(100)).Children(func() {
				thumbEl = vBar.Thumb().Style(s.Width(12))
			})
			cornerEl = sa.Corner().Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Width(12), s.Height(12))
		})
	}, 200, 160)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleScroll, "Feed"); !ok {
		t.Fatal("viewport missing RoleScroll")
	}
	if !saState.HasOverflowX || !saState.HasOverflowY || saState.CornerHidden {
		t.Fatalf("expected overflow on both axes with visible corner: %+v", saState)
	}
	if saState.OverflowYStart || !saState.OverflowYEnd {
		t.Fatalf("expected end overflow only at top: %+v", saState)
	}
	if cornerEl.LayoutBounds().W <= 0 {
		t.Fatal("corner should be visible when both axes overflow")
	}

	// Thumb height = 100 / 400 = 25 DIPs.
	if h := thumbEl.LayoutBounds().H; h < 24 || h > 26 {
		t.Fatalf("thumb height = %v, want ~25", h)
	}

	// Hover updates Hovering state.
	tt.Hover("Feed")
	if !saState.Hovering {
		t.Fatalf("expected hovering true: %+v", saState)
	}

	// Dragging thumb scrolls viewport.
	tb := thumbEl.LayoutBounds()
	from := ui.Point{X: tb.X + tb.W/2, Y: tb.Y + tb.H/2}
	to := ui.Point{X: from.X, Y: from.Y + 50}
	tt.Drag(from, to)
	tt.Frame()
	if state.Y() < 150 {
		t.Fatalf("dragging thumb scrolled only to y=%v", state.Y())
	}
	if !saState.OverflowYStart {
		t.Fatalf("expected start overflow after scrolling: %+v", saState)
	}

	// Wheel scroll marks Scrolling transiently, then clears.
	tt.Scroll(ui.Point{X: 40, Y: 40}, 0, 20)
	if !saState.Scrolling {
		t.Fatal("expected scrolling true during wheel scroll")
	}
	tt.Advance(200 * time.Millisecond)
	if saState.Scrolling {
		t.Fatal("expected scrolling false after idle timeout")
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayScrollAreaTrackPressAndKeepMounted(t *testing.T) {
	state := ui.NewScrollState()
	var bar ScrollbarParts
	var xStart, xEnd, yStart, yEnd float32
	tt := ui.NewTester(func() {
		sa := ScrollArea(state, ScrollAreaOptions{
			Label:       "List",
			Orientation: ui.Vertical,
		})
		ui.Effect(func() {
			xStart, xEnd, yStart, yEnd = sa.OverflowDistances()
		})
		sa.Root.Style(s.Width(100), s.Height(100), s.Position(s.Relative)).Children(func() {
			sa.Viewport().Style(s.Width(100), s.Height(100)).Children(func() {
				sa.Content().Style(s.Width(100), s.Height(400))
			})
			bar = sa.Scrollbar(ui.Vertical, true)
			bar.Root.Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Width(10), s.Height(100)).Children(func() {
				bar.Thumb().Style(s.Width(10))
			})
		})
	}, 160, 140)
	tt.Frame()
	if xStart != 0 || xEnd != 0 || yStart != 0 || yEnd != 300 {
		t.Fatalf("unexpected initial distances: %v %v %v %v", xStart, xEnd, yStart, yEnd)
	}
	// Press near the bottom of the vertical scrollbar track.
	tb := bar.Root.LayoutBounds()
	tt.ClickAt(ui.Point{X: tb.X + tb.W/2, Y: tb.Y + tb.H - 4})
	tt.Frame()
	if state.Y() <= 0 || yStart <= 0 {
		t.Fatalf("track press did not scroll: y=%v yStart=%v", state.Y(), yStart)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestSliderControlContentBoundsAndDisabled(t *testing.T) {
	value := ui.NewSignal(50.0)
	disabled := ui.NewSignal(false)
	var control ui.Element
	tt := ui.NewTester(func() {
		control = SliderControl(value, "Gain", 0, 100, ui.SliderOptions{Step: 1}).
			Disabled(disabled).Style(s.Width(s.Percent(100)), s.Height(28), s.PaddingX(11))
	}, 222, 80)
	defer tt.Close()
	for _, tc := range []struct {
		width float32
		want  float64
	}{{222, 60}, {122, 70}} {
		tt.Resize(tc.width, 80)
		at := control.Bounds().Center()
		at.X += 20
		tt.ClickAt(at)
		node, ok := tt.AccessByRole(ui.RoleSlider, "Gain")
		if !ok || node.Now != tc.want || node.Step != 1 || value.Peek() != tc.want {
			t.Fatalf("width %v: want %v, value %v, access %+v", tc.width, tc.want, value.Peek(), node)
		}
	}
	disabled.Set(true)
	tt.Frame()
	tt.ClickAt(control.Bounds().Center())
	tt.Key(0, ui.KeyRight)
	node, ok := tt.AccessByRole(ui.RoleSlider, "Gain")
	if !ok || !node.Disabled || value.Peek() != 70 {
		t.Fatalf("disabled: value %v, access %+v", value.Peek(), node)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplaySliderKeyboardDragAndCommit(t *testing.T) {
	vol := ui.NewSignal(20.0)
	var committed []float64
	var changes int
	var indEl, thumbEl ui.Element
	tt := ui.NewTester(func() {
		sl := Slider(vol, "", SliderOptions{
			Min: 0, Max: 100, Step: 5, LargeStep: 20,
			Format:   func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
			OnCommit: func(v float64) { committed = append(committed, v) },
		})
		sl.Control.OnChange(func() { changes++ })
		sl.Root.Children(func() {
			sl.Label("Volume")
			sl.Value()
			sl.Control.Style(s.Width(200), s.Height(20)).Children(func() {
				sl.Track().Style(s.Width(200), s.Height(4)).Children(func() {
					indEl = sl.Indicator().Style(s.Height(4))
					thumbEl = sl.Thumb().Style(s.Width(20), s.Height(8))
				})
			})
		})
	}, 260, 120)

	node, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatalf("missing RoleSlider: %+v", tt.Access().Nodes)
	}
	if node.Min != 0 || node.Max != 100 || node.Now != 20 || node.Step != 5 {
		t.Fatalf("unexpected slider access node: %+v", node)
	}
	if !tt.HasText("20%") {
		t.Fatalf("slider value text missing: %v", tt.Texts())
	}
	if w := indEl.LayoutBounds().W; w != 40 {
		t.Fatalf("indicator width = %v, want 40", w)
	}
	if x := thumbEl.LayoutBounds().X - indEl.LayoutBounds().X; x != 30 {
		t.Fatalf("thumb offset = %v, want 30", x)
	}

	// Clicking the associated Label focuses Control via LabelledBy.
	if err := tt.Click("Volume"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if vol.Peek() != 25 {
		t.Fatalf("Right got %v, want 25", vol.Peek())
	}
	tt.Key(ui.Shift, ui.KeyRight)
	if vol.Peek() != 45 {
		t.Fatalf("Shift+Right got %v, want 45", vol.Peek())
	}
	tt.Key(0, ui.KeyPageUp)
	if vol.Peek() != 65 {
		t.Fatalf("PageUp got %v, want 65", vol.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if vol.Peek() != 100 {
		t.Fatalf("End got %v, want 100", vol.Peek())
	}
	if !slices.Equal(committed, []float64{25, 45, 65, 100}) {
		t.Fatalf("keyboard commits = %v", committed)
	}

	// Pointer drag commits once on release (not on intermediate moves).
	committed = nil
	changes = 0
	vol.Set(50)
	tt.Frame()
	tt.ClickAt(thumbEl.Bounds().Center())
	if vol.Peek() != 50 || changes != 0 || len(committed) != 0 {
		t.Fatalf("stepped center: value %v, changes %d, commits %v", vol.Peek(), changes, committed)
	}
	grab := thumbEl.Bounds().Center()
	grab.X += 7
	tt.PressButton(grab, 0, 1)
	if vol.Peek() != 50 || changes != 0 || len(committed) != 0 {
		t.Fatalf("stepped grab: value %v, changes %d, commits %v", vol.Peek(), changes, committed)
	}
	grab.X += 9
	tt.MoveTo(grab)
	tt.ReleaseButton(grab, 0)
	if vol.Peek() != 55 || changes != 1 || !slices.Equal(committed, []float64{55}) {
		t.Fatalf("stepped drag: value %v, changes %d, commits %v", vol.Peek(), changes, committed)
	}
	committed = nil
	changes = 0
	vol.Set(50)
	tt.Frame()
	ctrlBox, ok := tt.Find("Volume")
	if !ok {
		t.Fatal("missing Volume bounds")
	}
	// Find slider control bounds from access node.
	node, _ = tt.AccessByRole(ui.RoleSlider, "Volume")
	_ = ctrlBox
	y := float32(node.Bounds.Y + node.Bounds.H/2)
	start := ui.Point{X: float32(node.Bounds.X) + 100, Y: y}
	mid := ui.Point{X: float32(node.Bounds.X) + 60, Y: y}
	end := ui.Point{X: float32(node.Bounds.X) + 20, Y: y}
	tt.PressButton(start, 0, 1)
	tt.MoveTo(mid)
	tt.MoveTo(end)
	if len(committed) != 0 {
		t.Fatalf("commit fired during drag: %v", committed)
	}
	tt.ReleaseButton(end, 0)
	if len(committed) != 1 || committed[0] != 10 || vol.Peek() != 10 {
		t.Fatalf("drag commit = %v, value = %v, want [10], 10", committed, vol.Peek())
	}
	if changes < 1 {
		t.Fatalf("expected OnChange calls during drag, got %d", changes)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplaySliderVertical(t *testing.T) {
	val := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		sl := Slider(val, "Gain", SliderOptions{Min: 0, Max: 10, Step: 1, Orientation: ui.Vertical})
		sl.Control.Style(s.Width(20), s.Height(100))
	}, 100, 140)
	node, ok := tt.AccessByRole(ui.RoleSlider, "Gain")
	if !ok || !node.Vertical {
		t.Fatalf("expected vertical RoleSlider: %+v", node)
	}
	if err := tt.Focus("Gain"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(ui.Shift, ui.KeyUp)
	if val.Peek() != 2 {
		t.Fatalf("vertical arrows got %v, want 2", val.Peek())
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayRangeAccessibility(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		Meter(value, "Meter", MeterOptions{Min: 10, Max: 100}).Root.Style(s.Width(100), s.Height(10))
		Progress(value, "Job", ProgressOptions{Min: 10, Max: 100}).Root.Style(s.Width(100), s.Height(10))
		Progress(nil, "Waiting", ProgressOptions{Min: 1e20, Max: 2e20}).Root.Style(s.Width(100), s.Height(10))
	}, 150, 100)
	if p, ok := tt.AccessByRole(ui.RoleProgress, "Waiting"); !ok || !(p.Now < p.Min) {
		t.Fatalf("missing indeterminate progress at large minimum: %+v", p)
	}
	for _, tc := range []struct{ input, want float64 }{{0, 10}, {45, 45}, {110, 100}} {
		value.Set(tc.input)
		tt.Frame()
		m, mok := tt.AccessByRole(ui.RoleMeter, "Meter")
		p, pok := tt.AccessByRole(ui.RoleProgress, "Job")
		if !mok || !pok || m.Now != tc.want || p.Now != tc.want {
			t.Errorf("input %v: meter %v, progress %v, want %v", tc.input, m.Now, p.Now, tc.want)
		}
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplaySliderCenterAndDirection(t *testing.T) {
	for _, tc := range []struct {
		name                string
		axis                ui.Orientation
		localRTL, windowRTL bool
		delta               float64
	}{
		{"horizontal", ui.Horizontal, false, false, 1},
		{"local RTL", ui.Horizontal, true, false, -1},
		{"vertical RTL", ui.Vertical, false, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(50.0)
			var thumb ui.Element
			var changes []float64
			var commits []float64
			var dragging bool
			tt := ui.NewTester(func() {
				sl := Slider(value, "Gain", SliderOptions{
					Orientation: tc.axis,
					OnCommit:    func(v float64) { commits = append(commits, v) },
				})
				control := sl.Control.OnChange(func() { changes = append(changes, value.Peek()) })
				ui.Effect(func() { dragging = sl.Dragging() })
				if tc.localRTL {
					control.Direction(ui.RightToLeft)
				}
				control.Style(s.Width(100), s.Height(100)).Children(func() {
					sl.Track().Style(s.Width(100), s.Height(100)).Children(func() {
						thumb = sl.Thumb().Style(s.Width(10), s.Height(12))
					})
				})
			}, 160, 160)
			if tc.windowRTL {
				tt.SetDirection(ui.RightToLeft)
			}
			for _, want := range []float64{50, 25, 75, 33, 60, 90, 33.12345678901234} {
				if value.Peek() != want {
					value.Set(want)
					tt.Frame()
				}
				center := thumb.Bounds().Center()
				tt.PressButton(center, 0, 1)
				if !dragging || value.Peek() != want || len(changes) != 0 {
					t.Fatalf("pressed center %+v: value %v, want %v, changes %v", center, value.Peek(), want, changes)
				}
				tt.ReleaseButton(center, 0)
				node, ok := tt.AccessByRole(ui.RoleSlider, "Gain")
				if dragging || !ok || node.Now != want || value.Peek() != want || len(changes)+len(commits) != 0 {
					t.Fatalf("clicked center: value %v, access %v, want %v, changes %v, commits %v", value.Peek(), node.Now, want, changes, commits)
				}
			}
			start := thumb.Bounds().Center()
			if tc.axis == ui.Vertical {
				start.Y += 3
			} else {
				start.X += 3
			}
			tt.ClickAt(start)
			if len(changes)+len(commits) != 0 {
				t.Fatalf("off-center thumb click: changes %v, commits %v", changes, commits)
			}
			end := start
			if tc.axis == ui.Vertical {
				end.Y -= 0.125
			} else {
				end.X += 0.125 * float32(tc.delta)
			}
			initial := value.Peek()
			tt.PressButton(start, 0, 1)
			tt.MoveTo(end)
			want := initial + 0.125
			if value.Peek() != want || !slices.Equal(changes, []float64{want}) || len(commits) != 0 {
				t.Fatalf("drag: value %v, want %v, changes %v, commits %v", value.Peek(), want, changes, commits)
			}
			tt.MoveTo(start)
			tt.ReleaseButton(start, 0)
			if value.Peek() != initial || !slices.Equal(changes, []float64{want, initial}) || len(commits) != 0 {
				t.Fatalf("returned to press point: value %v, changes %v, commits %v", value.Peek(), changes, commits)
			}
			tt.PressButton(start, 0, 1)
			tt.MoveTo(end)
			tt.ReleaseButton(end, 0)
			if !slices.Equal(commits, []float64{want}) {
				t.Fatalf("drag commits %v", commits)
			}
			changes, commits = nil, nil
			value.Set(50)
			tt.Frame()
			tt.Key(0, ui.KeyRight)
			if value.Peek() != 50+tc.delta {
				t.Fatalf("Right: %v", value.Peek())
			}
			tt.Key(ui.Shift, ui.KeyRight)
			if value.Peek() != 50+11*tc.delta {
				t.Errorf("Shift+Right: %v", value.Peek())
			}
			tt.Key(ui.Shift, ui.KeyLeft)
			if value.Peek() != 50+tc.delta {
				t.Errorf("Shift+Left: %v", value.Peek())
			}
			keys := []float64{50 + tc.delta, 50 + 11*tc.delta, 50 + tc.delta}
			if !slices.Equal(changes, keys) || !slices.Equal(commits, keys) {
				t.Errorf("keyboard changes %v, commits %v", changes, commits)
			}
			displayNoReactivityWarnings(t, tt)
		})
	}
}

func TestDisplaySliderContinuousTouchAndTrack(t *testing.T) {
	value := ui.NewSignal(60.0)
	var thumb ui.Element
	var changes, commits []float64
	tt := ui.NewTester(func() {
		sl := Slider(value, "Gain", SliderOptions{
			OnCommit: func(v float64) { commits = append(commits, v) },
		})
		sl.Control.OnChange(func() { changes = append(changes, value.Peek()) }).
			Style(s.Width(120), s.Height(20), s.PaddingX(10)).Children(func() {
			sl.Track().Style(s.Width(100), s.Height(20)).Children(func() {
				thumb = sl.Thumb().Style(s.Width(10), s.Height(20))
			})
		})
	}, 160, 80)
	center := thumb.Bounds().Center()
	start := center
	start.X += 3
	tt.FingerDown(start)
	tt.FingerUp(start)
	if value.Peek() != 60 || len(changes)+len(commits) != 0 {
		t.Fatalf("tap: value %v, changes %v, commits %v", value.Peek(), changes, commits)
	}
	end := ui.Point{X: start.X + 20, Y: start.Y}
	tt.FingerDown(start)
	tt.FingerMove(end)
	tt.FingerUp(end)
	tt.ClickAt(ui.Point{X: center.X - 35, Y: center.Y})
	want := []float64{80, 25}
	if !slices.Equal(changes, want) || !slices.Equal(commits, want) {
		t.Fatalf("touch drag and track click: changes %v, commits %v", changes, commits)
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayScrollMotionAndUnmount(t *testing.T) {
	state := ui.NewScrollState()
	viewport, track, knob := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	height := ui.NewSignal(float32(100))
	var scrolling, dragging bool
	var thumb ui.Element
	tt := ui.NewTester(func() {
		sa := ScrollArea(state)
		ui.Effect(func() { scrolling = sa.State().Scrolling })
		sa.Root.Style(s.Width(100), s.Height(100), s.Position(s.Relative)).Children(func() {
			ui.Show(viewport.Get, func() {
				sa.Viewport().Style(s.Width(100), s.Height(height)).Children(func() {
					sa.Content().Style(s.Width(100), s.Height(func() float32 { return height.Get() + 300 }))
				})
			})
			ui.Show(track.Get, func() {
				bar := sa.Scrollbar(ui.Vertical)
				ui.Effect(func() { dragging = bar.Dragging() })
				bar.Root.Style(s.Position(s.Absolute), s.Right(0), s.Top(0), s.Width(10), s.Height(100)).Children(func() {
					ui.Show(knob.Get, func() { thumb = bar.Thumb().Style(s.Width(10)) })
				})
			})
		})
	}, 160, 160)
	tt.Frame()
	at := ui.Point{X: 40, Y: 80}
	tt.Scroll(at, 0, -20)
	if scrolling || state.Y() != 0 {
		t.Errorf("wheel at start: y=%v scrolling=%v", state.Y(), scrolling)
	}
	tt.Advance(time.Second)
	tt.FingerDown(at)
	tt.FingerMove(ui.Point{X: 40, Y: 60})
	tt.FingerMove(ui.Point{X: 40, Y: 20})
	if state.Y() <= 0 || !scrolling {
		t.Errorf("touch: y=%v scrolling=%v", state.Y(), scrolling)
	}
	before := state.Y()
	tt.FingerUp(ui.Point{X: 40, Y: 20})
	tt.Advance(160 * time.Millisecond)
	if state.Y() <= before || !scrolling {
		t.Errorf("inertia: y=%v after %v, scrolling=%v", state.Y(), before, scrolling)
	}
	tt.Advance(2 * time.Second)
	if scrolling {
		t.Error("motion remained active after inertia settled")
	}
	state.ScrollTo(0, 0)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Scroll(at, 0, 40)
	if !scrolling || state.Y() <= 0 {
		t.Fatalf("wheel: y=%v scrolling=%v", state.Y(), scrolling)
	}
	viewport.Set(false)
	tt.Frame()
	if scrolling {
		t.Error("viewport retained scrolling during unmount")
	}
	height.Set(75)
	viewport.Set(true)
	tt.Frame()
	if scrolling {
		t.Error("restored offset counted as movement")
	}
	tt.Advance(time.Second)
	if scrolling {
		t.Error("viewport retained scrolling after remount")
	}
	if h := thumb.Bounds().H; h != 20 {
		t.Errorf("thumb height after remount = %v, want 20", h)
	}
	for _, tc := range []struct {
		part       *ui.Signal[bool]
		pressTrack bool
	}{{knob, false}, {track, false}, {track, true}} {
		b := thumb.Bounds()
		point := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		if tc.pressTrack {
			point.Y = 90
		}
		tt.PressButton(point, 0, 1)
		if !scrolling || !dragging {
			t.Fatalf("press %+v: scrolling=%v dragging=%v", point, scrolling, dragging)
		}
		tc.part.Set(false)
		tt.Frame()
		tt.ReleaseButton(point, 0)
		tc.part.Set(true)
		tt.Advance(time.Second)
		if scrolling || dragging {
			t.Errorf("after remount: scrolling=%v dragging=%v", scrolling, dragging)
		}
	}
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayHorizontalScrollbarRTL(t *testing.T) {
	state := ui.NewScrollState()
	var thumb, track ui.Element
	tt := ui.NewTester(func() {
		sa := ScrollArea(state, ScrollAreaOptions{Orientation: ui.Horizontal})
		sa.Root.Direction(ui.RightToLeft).Style(s.Width(100), s.Height(120)).Children(func() {
			sa.Viewport().Style(s.Width(100), s.Height(100)).Children(func() {
				sa.Content().Style(s.Width(400), s.Height(100))
			})
			bar := sa.Scrollbar(ui.Horizontal)
			track = bar.Root.Style(s.Width(100), s.Height(10)).Children(func() {
				thumb = bar.Thumb().Style(s.Height(10))
			})
		})
	}, 160, 160)
	tt.Frame()
	b := track.Bounds()
	check := func(offset, left float32) {
		t.Helper()
		tt.Frame()
		box := thumb.Bounds()
		if state.X() != offset || box.X-b.X != left || box.W != 25 {
			t.Errorf("offset=%v left=%v width=%v, want %v %v 25", state.X(), box.X-b.X, box.W, offset, left)
		}
	}
	check(0, 75)
	point := func(x float32) ui.Point { return ui.Point{X: b.X + x, Y: b.Y + 5} }
	tt.Drag(point(90), point(65))
	check(100, 50)
	tt.ClickAt(point(2))
	check(300, 0)
	tt.ClickAt(point(98))
	check(0, 75)
	displayNoReactivityWarnings(t, tt)
}

func TestDisplayThumbUnmountDuringDrag(t *testing.T) {
	visible, value := ui.NewSignal(true), ui.NewSignal(50.0)
	var thumb ui.Element
	var slider SliderParts
	var committed []float64
	tt := ui.NewTester(func() {
		slider = Slider(value, "Gain", SliderOptions{OnCommit: func(v float64) { committed = append(committed, v) }})
		slider.Control.Style(s.Size(100)).Children(func() {
			slider.Track().Style(s.Size(100)).Children(func() {
				ui.Show(visible, func() { thumb = slider.Thumb().Style(s.Size(10)) })
			})
		})
	}, 180, 180)
	defer tt.Close()
	start := thumb.Bounds().Center()
	end := ui.Point{X: start.X + 10, Y: start.Y}
	tt.Press(start, 0)
	tt.MoveTo(end)
	visible.Set(false)
	tt.Frame()
	tt.Release(end)
	tt.Key(0, ui.KeyRight)
	if ui.Untrack(slider.Dragging) || !slices.Equal(committed, []float64{61}) {
		t.Fatalf("dragging %v commits %v", ui.Untrack(slider.Dragging), committed)
	}
}
