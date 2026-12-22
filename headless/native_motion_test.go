package headless

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMotionGroupScrubAndReverse(t *testing.T) {
	var g *MotionGroup
	tt := ui.NewTester(func() {
		g = NewMotionGroup(false, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.Linear})
	}, 100, 100)
	defer tt.Close()
	g.Jump(.75)
	if g.Range(20, 60) != 50 {
		t.Fatal("scrub did not update all parts")
	}
	g.Cancel()
	tt.Advance(64 * time.Millisecond)
	mid := g.Progress()
	if mid <= 0 || mid >= .75 {
		t.Fatalf("cancel progress %g", mid)
	}
	g.Set(true)
	tt.Advance(48 * time.Millisecond)
	if g.Progress() <= mid {
		t.Fatal("did not reverse")
	}
	tt.Advance(time.Second)
	if g.Progress() != 1 || tt.Animating() || tt.FrameRequested() {
		t.Fatal("motion did not settle")
	}
	tt.SetReduceMotion(true)
	g.Set(false)
	if g.Progress() != 0 {
		t.Fatal("reduced motion interpolated")
	}
}

func TestMotionModifiers(t *testing.T) {
	base := LayoutMotion()
	m := base.SharedElement("cover").Stagger(3, 20*time.Millisecond)
	if !m.Transition.Fly || m.Transition.Match != "cover" || !m.Transition.Size || m.Transition.Animation.Delay != 60*time.Millisecond || m.Transition.ExitDelay >= 0 || base.Transition.Match != nil || base.Transition.Animation.Delay != 0 {
		t.Fatal("incorrect motion composition")
	}
	if ScrollProgress(75, 100, 0) != .25 || ScrollProgress(-1, 0, 10) != 0 || ScrollProgress(20, 0, 10) != 1 || ScrollProgress(10, 10, 10) != 1 {
		t.Fatal("invalid scroll fraction")
	}
}

func TestSharedElementTravelsAcrossFrames(t *testing.T) {
	detail := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		motion := LayoutMotion().SharedElement(detail)
		motion.Transition.Animation = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.Linear}
		tile := func(x int) {
			ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(8), s.Size(20), s.Background(s.Hex("#ff0000")), motion.Attr())
		}
		ui.Box().Style(s.Width(160), s.Height(40), s.Background(s.Hex("#000000"))).Children(func() {
			ui.Show(detail, func() { tile(120) }, func() { tile(0) })
		})
	}, 160, 40)
	defer tt.Close()
	detail.Set(true)
	last := -1
	for frame := 0; frame < 14; frame++ {
		tt.Frame()
		img := tt.Image()
		left := -1
		for x := 0; x < 160; x++ {
			if img.RGBAAt(x, 16).R > 128 {
				left = x
				break
			}
		}
		if left < last || left < 0 || left-last > 14 {
			t.Fatalf("frame %d jumped from %d to %d", frame, last, left)
		}
		last = left
	}
	if last != 120 {
		t.Fatalf("tile stopped at %d", last)
	}
}
