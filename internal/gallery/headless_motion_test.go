package gallery_test

import (
	"fmt"
	"math"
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

func TestFormSubmitFocusKeepsBounds(t *testing.T) {
	tt := motionPreview(t, examples.Form, false)
	if err := tt.Click("Contact email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("a@example.com")
	before, ok := tt.Find("Check email")
	tt.Key(0, ui.KeyTab)
	if after, found := tt.Find("Check email"); !ok || !found || !tt.Focused("Check email") || after != before {
		t.Fatalf("submit button on focus: %v -> %v", before, after)
	}
}

func TestNavigationPanelLinksFillRow(t *testing.T) {
	tt := motionPreview(t, examples.NavigationMenu, false)
	if err := tt.Click("People"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	contacts, ok := tt.Find("Contacts")
	groups, found := tt.Find("Groups")
	if !ok || !found {
		t.Fatal("missing navigation links")
	}
	tt.ClickAt(ui.Point{X: contacts.X + contacts.W - 3, Y: groups.Center().Y})
	if _, ok := tt.AccessByRole(ui.RoleHeading, "Groups"); !ok {
		t.Fatal("the trailing edge of the shorter link did not navigate")
	}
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

func TestGalleryFillTracksLabelOnReversal(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		view                  func()
		action, label, format string
		max, height           int
	}{
		{"Progress", examples.Progress, "Add photos", "Newsletter", "%d%%", 100, 6},
		{"Meter", examples.Meter, "Include videos", "Backup size", "%d of 20 GB", 20, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(tc.view, 320, 200)
			defer tt.Close()
			tt.Advance(time.Second)
			label, ok := tt.Find(tc.label)
			if !ok {
				t.Fatal("missing label")
			}
			y := int(label.Y+label.H) + 10 + tc.height/2
			for frame := range 22 {
				if frame == 0 || frame == 3 || frame == 6 {
					if err := tt.Click(tc.action); err != nil {
						t.Fatal(err)
					}
				} else {
					tt.Frame()
				}
				img := tt.Image()
				width := 5
				for width < 320 && img.RGBAAt(width, y) != img.RGBAAt(310, y) {
					width++
				}
				value := -1
				for _, text := range tt.Texts() {
					if _, err := fmt.Sscanf(text, tc.format, &value); err == nil {
						break
					}
				}
				// Allow half a display unit for rounding and two edge pixels for antialiasing.
				if math.Abs(float64(value)-float64(width*tc.max)/320) > .5+2*float64(tc.max)/320 {
					t.Fatalf("frame %d: fill %d/320 disagrees with %v", frame, width, tt.Texts())
				}
			}
			if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("example still active")
			}
		})
	}
}

func TestButtonContentMovesTogether(t *testing.T) {
	tt := ui.NewTesterWith(examples.Button, 320, 100, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Advance(time.Second)
	undo, _ := tt.Find("Undo")
	// The icon moves with its label as the shorter confirmation centers.
	// A label crossfade at the new position would jump on the release frame.
	left := func(name string) int {
		t.Helper()
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		img := tt.Image()
		for x := int(r.X) + 12; x < int(r.Center().X); x++ {
			for y := int(r.Y) + 8; y < int(r.Y+r.H)-8; y++ {
				c := img.RGBAAt(x, y)
				if c.R > 95 && c.G > 95 && int(c.B)-int(c.R) < 75 {
					return x
				}
			}
		}
		t.Fatalf("missing button content in %v", r)
		return 0
	}
	start := left("Save draft")
	if err := tt.Click("Save draft"); err != nil {
		t.Fatal(err)
	}
	first := left("Saved")
	tt.Advance(time.Second)
	end := left("Saved")
	if first >= end || first-start > 6 || end-start < 8 {
		t.Fatalf("icon position %d -> %d -> %d", start, first, end)
	}
	if got, _ := tt.Find("Undo"); got != undo {
		t.Fatalf("Undo moved %v -> %v", undo, got)
	}
}
