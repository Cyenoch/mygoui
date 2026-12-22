package gallery_test

import (
	"testing"
	"time"

	examples "github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"
	"github.com/egoist/mygo/ui"
)

func motionPreview(t *testing.T, view func(), reduced bool) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, 320, 240, ui.TesterOptions{ReduceMotion: reduced})
	t.Cleanup(func() {
		tt.Close()
		if len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
			t.Errorf("untracked reads %v, static effects %v", tt.Untracked(), tt.StaticEffects())
		}
	})
	tt.Advance(time.Second)
	return tt
}

func TestSwitchTravel(t *testing.T) {
	for name, reduced := range map[string]bool{"default": false, "reduced": true} {
		t.Run(name, func(t *testing.T) {
			tt := motionPreview(t, examples.Switch, reduced)
			const label = "Auto-save drafts"
			// Locate the light thumb along the dark track's horizontal centerline.
			thumb := func() int {
				frame := tt.Image()
				for x := 12; x < 44; x++ {
					if frame.RGBAAt(x, 18).R > 220 {
						return x
					}
				}
				t.Fatal("missing switch thumb")
				return 0
			}
			start := thumb()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			if sw, ok := tt.AccessByRole(ui.RoleSwitch, label); !ok || sw.Checked {
				t.Fatal("switch value must change on click")
			}
			tt.Advance(32 * time.Millisecond)
			middle := thumb()
			tt.Advance(time.Second)
			end := thumb()
			if end >= start || (reduced && middle != end) || (!reduced && !(end < middle && middle < start)) {
				t.Fatalf("reduced=%v: thumb positions %d, %d, %d", reduced, start, middle, end)
			}
		})
	}
}

func TestProgressFill(t *testing.T) {
	tt := motionPreview(t, examples.Progress, false)
	bar, ok := tt.AccessByRole(ui.RoleProgress, "Newsletter")
	if !ok {
		t.Fatal("missing newsletter progress")
	}
	// The six-point track sits at the bottom of the progress element.
	y := int(bar.Bounds.Y+bar.Bounds.H) - 3
	fill := func() int {
		frame := tt.Image()
		for x := 5; x < frame.Bounds().Max.X; x++ {
			if frame.RGBAAt(x, y) != frame.RGBAAt(5, y) {
				return x
			}
		}
		return frame.Bounds().Max.X
	}
	start := fill()
	if err := tt.Click("Add photos"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(32 * time.Millisecond)
	middle := fill()
	tt.Advance(time.Second)
	end := fill()
	if !(start < middle && middle < end) {
		t.Fatalf("fill widths %d, %d, %d", start, middle, end)
	}
}

func TestPopoverExit(t *testing.T) {
	tt := motionPreview(t, examples.Popover, false)
	if err := tt.Click("Editor options"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	checkbox, ok := tt.AccessByRole(ui.RoleCheckBox, "Wrap lines")
	box := checkbox.Bounds
	if !ok {
		t.Fatal("missing checkbox")
	}
	// Track the actual label ink so an empty fading panel cannot pass.
	ink := func() uint8 {
		frame := tt.Image()
		darkest := uint8(255)
		for y := int(box.Y); y < int(box.Y+box.H); y++ {
			for x := int(box.X + 20); x < int(box.X+box.W); x++ {
				darkest = min(darkest, frame.RGBAAt(x, y).R)
			}
		}
		return darkest
	}
	open := ink()
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Wrap lines"); ok {
		t.Fatal("dismissed checkbox is still accessible")
	}
	tt.Advance(32 * time.Millisecond)
	leaving := ink()
	tt.Advance(time.Second)
	closed := ink()
	if !(open < leaving && leaving < closed) || leaving > 220 {
		t.Fatalf("label ink %d, %d, %d", open, leaving, closed)
	}
}
