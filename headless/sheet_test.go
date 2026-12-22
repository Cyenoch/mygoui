package headless

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type sheetChange struct {
	index  int
	reason ChangeReason
}

type sheetFixture struct {
	*ui.Tester
	sheet         BottomSheetParts
	panel, handle ui.Element
	changes       []sheetChange
}

func newSheetFixture(t *testing.T) *sheetFixture {
	f := &sheetFixture{}
	f.Tester = ui.NewTester(func() {
		f.sheet = BottomSheet(ui.NewSignal(true), DrawerOptions{
			OnSnapPointChange: func(index int, details *ChangeDetails) {
				f.changes = append(f.changes, sheetChange{index, details.Reason})
			},
		})
		f.sheet.Portal(func(_, panel, handle ui.Element) {
			f.panel = panel
			f.handle = handle.Style(s.Size(90, 32))
		})
	}, 360, 600)
	t.Cleanup(f.Close)
	return f
}

func (f *sheetFixture) checkChanges(t *testing.T, want ...sheetChange) {
	t.Helper()
	if !slices.Equal(f.changes, want) {
		t.Fatalf("snap changes = %+v, want %+v", f.changes, want)
	}
	f.changes = nil
}

func TestDrawerAndBottomSheetDismissal(t *testing.T) {
	for _, name := range []string{"Drawer", "BottomSheet"} {
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var reasons []ChangeReason
			refuse := true
			opts := DrawerOptions{OnOpenChange: func(next bool, details *ChangeDetails) {
				reasons = append(reasons, details.Reason)
				if refuse {
					details.Cancel()
				}
			}}
			tester := ui.NewTesterWith(func() {
				if name == "BottomSheet" {
					BottomSheet(open, opts).Portal(func(_, _, handle ui.Element) {
						handle.Style(s.Size(90, 32))
					})
					return
				}
				Drawer(open, opts).Portal(func(back, panel ui.Element) {
					back.Style(s.Justify(s.End))
					panel.Style(s.Size(360, 300))
				})
			}, 360, 600, ui.TesterOptions{ReduceMotion: true})
			defer tester.Close()
			tester.ClickAt(ui.Point{X: 100, Y: 450})
			tester.Key(0, ui.KeyEscape)
			tester.ClickAt(ui.Point{X: 20, Y: 20})
			if !open.Peek() || !slices.Equal(reasons, []ChangeReason{ReasonEscapeKey, ReasonOutsidePress}) {
				t.Fatalf("refused dismissal: open=%v reasons=%v", open.Peek(), reasons)
			}
			refuse = false
			tester.Key(0, ui.KeyEscape)
			if open.Peek() || len(reasons) != 3 || reasons[2] != ReasonEscapeKey {
				t.Fatalf("accepted dismissal: open=%v reasons=%v", open.Peek(), reasons)
			}
		})
	}
}

func TestBottomSheetDragConsumesClick(t *testing.T) {
	for _, tc := range []struct {
		name  string
		dy    float32
		index int
		want  []sheetChange
	}{
		{"expand", -180, 1, []sheetChange{{1, ReasonSwipe}}},
		{"return", 30, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSheetFixture(t)
			p := f.handle.Bounds().Center()
			f.Press(p, 0)
			for range 3 {
				p.Y += tc.dy / 3
				f.MoveTo(p)
			}
			// Advance includes a final 16 ms frame.
			f.Advance((200 - 16) * time.Millisecond)
			if got := f.panel.Bounds().H; got != 300-tc.dy {
				t.Fatalf("height while held = %v", got)
			}
			f.Release(p)
			f.checkChanges(t, tc.want...)
			f.Advance(time.Second)
			if got := f.panel.Bounds().H; got != float32(300+240*tc.index) {
				t.Fatalf("settled height = %v", got)
			}
			f.ClickAt(f.handle.Bounds().Center())
			f.checkChanges(t, sheetChange{1 - tc.index, ReasonTriggerPress})
			if err := f.Focus("Resize sheet"); err != nil {
				t.Fatal(err)
			}
			f.Key(0, ui.KeyEnter)
			f.checkChanges(t, sheetChange{tc.index, ReasonTriggerPress})
		})
	}
}

func TestBottomSheetCatchAnimation(t *testing.T) {
	f := newSheetFixture(t)
	f.sheet.SetSnapPoint(1)
	f.checkChanges(t, sheetChange{1, ReasonImperative})
	f.Frame()
	for range 3 { // 48 ms after the animation starts.
		f.Frame()
	}
	h := f.panel.Bounds().H
	if h <= 300 || h >= 540 {
		t.Fatalf("expected expansion in progress, height = %v", h)
	}
	start := f.handle.Bounds().Center()
	f.Press(start, 0)
	if got := f.panel.Bounds().H; got != h {
		t.Fatalf("press changed height from %v to %v", h, got)
	}
	// Pull 30 DIP beyond the upper detent, then return below the midpoint.
	p := start
	p.Y += h - 570
	f.MoveTo(p)
	if got := f.panel.Bounds().H; abs32(got-550) > 1 {
		t.Fatalf("rubber band height = %v, want 550", got)
	}
	p.Y = start.Y + 60
	f.MoveTo(p)
	f.Advance(200 * time.Millisecond)
	if got := f.panel.Bounds().H; abs32(got-(h-60)) > 1 {
		t.Fatalf("drag height = %v, want %v", got, h-60)
	}
	f.Release(p)
	f.checkChanges(t, sheetChange{0, ReasonSwipe})
	f.Advance(time.Second)
	if got := f.panel.Bounds().H; got != 300 {
		t.Fatalf("settled height = %v, want 300", got)
	}
}
