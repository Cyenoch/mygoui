package headless

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

func TestGestureSwipeActions(t *testing.T) {
	open := ui.NewSignal(SwipeDirection(0))
	scroll := ui.NewScrollState()
	archived := 0
	tt := ui.NewTesterWith(func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			SwipeActions(open, "Mail", SwipeActionsOptions{
				Left:  []SwipeAction{{Label: "Archive", OnClick: func() { archived++ }}},
				Right: []SwipeAction{{Label: "Flag", OnClick: func() {}}},
			}, func(b ui.Element) { b.Style(s.Height(72)).Children(func() { ui.Text("Mail") }) })
			ui.Box().Style(s.Height(600), s.NoShrink(true))
		})
	}, 300, 200, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	from := ui.Point{X: 170, Y: 40}
	to := ui.Point{X: 80, Y: 40}
	tt.FingerDown(from)
	tt.FingerMove(to)
	tt.FingerCancel()
	if open.Peek() != 0 {
		t.Fatal("canceled swipe opened the row")
	}
	if err := tt.Focus("Mail"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if open.Peek() != SwipeLeft {
		t.Fatal("cancel swallowed keyboard activation")
	}
	tt.Drag(to, ui.Point{X: 145, Y: 40})
	if open.Peek() != 0 {
		t.Fatal("closing flick revealed opposite actions")
	}
	tt.Drag(from, ui.Point{X: 185, Y: 68})
	if open.Peek() != 0 {
		t.Fatal("vertical pointer drag opened the row")
	}
	tt.FingerDown(from)
	tt.FingerMove(to)
	tt.FingerUp(to)
	if open.Peek() != SwipeLeft {
		t.Fatalf("swipe ended at %v", open.Peek())
	}
	tt.ClickAt(ui.Point{X: 260, Y: 35})
	if archived != 1 || open.Peek() != 0 {
		t.Fatalf("archive count %d, direction %v", archived, open.Peek())
	}
	if err := tt.Focus("Mail"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Flag"); !ok {
		t.Fatal("missing Flag action")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if archived != 2 || open.Peek() != 0 {
		t.Fatalf("keyboard archive count %d, direction %v", archived, open.Peek())
	}
	tt.FingerDown(from)
	tt.FingerMove(ui.Point{X: 172, Y: 25})
	tt.FingerMove(ui.Point{X: 174, Y: 2})
	tt.FingerUp(ui.Point{X: 174, Y: 2})
	if ui.Untrack(scroll.Y) <= 0 || open.Peek() != 0 {
		t.Fatal("vertical drag should scroll past the row")
	}
}

func TestGestureLongPress(t *testing.T) {
	taps, holds := 0, 0
	shown := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Show(shown, func() {
			LongPress("Mark", func() { taps++ }, func() { holds++ }).Style(s.Size(120)).Children(func() { ui.Text("Mark") })
		})
	}, 200, 200)
	defer tt.Close()
	p := ui.Point{X: 30, Y: 30}
	tt.ClickAt(p)
	tt.Press(p, 0)
	tt.CancelPress()
	tt.Advance(time.Second)
	if holds != 0 {
		t.Fatal("canceled press fired")
	}
	tt.Press(p, 0)
	tt.Advance(time.Second)
	tt.Release(p)
	if taps != 1 || holds != 1 {
		t.Fatalf("mouse taps %d, holds %d", taps, holds)
	}
	tt.Press(p, 0)
	tt.MoveTo(ui.Point{X: 80, Y: 30})
	tt.Advance(time.Second)
	tt.Release(p)
	tt.FingerDown(p)
	tt.Advance(time.Second)
	tt.FingerUp(p)
	if taps != 1 || holds != 2 {
		t.Fatalf("after touch: taps %d, holds %d", taps, holds)
	}
	if err := tt.Focus("Mark"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	tt.Key(0, ui.KeySpace)
	tt.Press(p, 0)
	shown.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if taps != 2 || holds != 3 {
		t.Fatalf("after removal: taps %d, holds %d", taps, holds)
	}
}

func TestGesturePullToRefresh(t *testing.T) {
	busy := ui.NewSignal(false)
	calls := 0
	var request func()
	tt := ui.NewTester(func() {
		v := ui.ScrollView().Label("Feed").Style(s.Size(160))
		request = PullToRefresh(v, busy, func() { calls++ })
		v.Children(func() { ui.Text("Feed") })
	}, 200, 200)
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyF5)
	if !busy.Peek() || calls != 1 {
		t.Fatal("keyboard did not start refresh")
	}
	request()
	tt.Key(0, ui.KeyF5)
	if calls != 1 {
		t.Fatal("refresh reentered")
	}
	busy.Set(false)
	tt.Frame()
	request()
	if !busy.Peek() || calls != 2 {
		t.Fatal("second refresh failed")
	}
}

func TestGesturePanZoom(t *testing.T) {
	z := ui.NewSignal(mobile.Zoom{})
	tt := ui.NewTester(func() {
		PanZoom("Photo", z, mobile.ZoomOptions{Max: 2}, func() {}).Style(s.Size(200))
	}, 200, 200)
	defer tt.Close()
	tt.Pinch(ui.Point{X: 50, Y: 100}, 3)
	if z.Peek().Scale != 2 || z.Peek().X != 50 {
		t.Fatalf("pinch %+v", z.Peek())
	}
	tt.Key(0, ui.KeyTab)
	for range 4 {
		tt.Key(0, ui.KeyLeft)
	}
	if z.Peek().X != 100 {
		t.Fatalf("pan %+v", z.Peek())
	}
	tt.Key(0, ui.KeyMinus)
	if z.Peek().Scale != 1.6 || abs32(z.Peek().X-60) > .001 {
		t.Fatalf("zoom %+v", z.Peek())
	}
	tt.Key(0, ui.Key0)
	if z.Peek() != (mobile.Zoom{Scale: 1}) {
		t.Fatalf("reset %+v", z.Peek())
	}
	tt.Key(ui.Shift, ui.KeyEqual)
	tt.Drag(ui.Point{X: 100, Y: 100}, ui.Point{X: 190, Y: 10})
	if got := z.Peek(); got != (mobile.Zoom{Scale: 1.25, X: 25, Y: -25}) {
		t.Fatalf("pointer after keyboard zoom %+v", got)
	}
	tt.Pinch(ui.Point{X: 100, Y: 100}, .25)
	if got := z.Peek(); got != (mobile.Zoom{Scale: 1}) {
		t.Fatalf("pinch below minimum %+v", got)
	}
}

func TestGestureDropZoneScroll(t *testing.T) {
	scroll := ui.NewScrollState()
	var over func() bool
	var dropped string
	allowed := false
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(40), s.Width(s.Fill)).Drag("Note")
			view := ui.ScrollView().TrackScroll(scroll).Style(s.Height(160), s.Width(s.Fill))
			over = DropZone(view, func(v string) bool { return allowed && v == "Note" }, func(v string, _ ui.Point) { dropped = v })
			view.Children(func() { ui.Box().Style(s.Height(800), s.Width(s.Fill), s.NoShrink(true)) })
		})
	}, 240, 240)
	defer tt.Close()
	from, to := ui.Point{X: 80, Y: 20}, ui.Point{X: 80, Y: 195}
	tt.Drag(from, to)
	if dropped != "" {
		t.Fatal("rejected drag delivered")
	}
	allowed = true
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Key(0, ui.KeyEscape)
	tt.Release(to)
	if ui.Untrack(over) || dropped != "" {
		t.Fatal("canceled drag retained its target")
	}
	tt.Press(from, 0)
	tt.MoveTo(to)
	start := ui.Untrack(scroll.Y)
	for range 6 {
		tt.Advance(20 * time.Millisecond)
	}
	if !ui.Untrack(over) || ui.Untrack(scroll.Y) <= start {
		t.Fatalf("hover %v, scroll %v to %v", ui.Untrack(over), start, ui.Untrack(scroll.Y))
	}
	tt.Release(to)
	end := ui.Untrack(scroll.Y)
	tt.Advance(time.Second)
	if dropped != "Note" || ui.Untrack(over) || ui.Untrack(scroll.Y) != end {
		t.Fatalf("drop %q, hover %v, scroll %v to %v", dropped, ui.Untrack(over), end, ui.Untrack(scroll.Y))
	}
}
