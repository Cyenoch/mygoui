package overlay

import (
	"image"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// motionShot copies the last frame: the tester's pixels are its own.
func motionShot(tt *ui.Tester) *image.RGBA {
	frame := tt.Image()
	shot := image.NewRGBA(frame.Bounds())
	for y := frame.Bounds().Min.Y; y < frame.Bounds().Max.Y; y++ {
		start := frame.PixOffset(0, y)
		copy(shot.Pix[shot.PixOffset(0, y):], frame.Pix[start:start+frame.Bounds().Dx()*4])
	}
	return shot
}

func motionArea(r ui.Rect) image.Rectangle {
	return image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
}

func motionDiff(a, b *image.RGBA, r image.Rectangle) int {
	r = r.Intersect(a.Bounds()).Intersect(b.Bounds())
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

// motionLabel returns the painted area of label, which stays where it is
// while a surface fades.
func motionLabel(t *testing.T, tt *ui.Tester, label string) image.Rectangle {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q; labels=%q", label, tt.Texts())
	}
	return motionArea(r)
}

// motionSettle moves past d and builds the frame at rest.
func motionSettle(tt *ui.Tester, d time.Duration) {
	tt.Advance(d)
	tt.Frame()
}

// motionAssertSurface checks that a surface paints on the way in and out of
// the frame it shows: the frames before it settles and after it departs must
// differ inside area, as must the settled frame and the departed one.
func motionAssertSurface(t *testing.T, tt *ui.Tester, area image.Rectangle, duration time.Duration, dismiss func()) {
	t.Helper()
	start := motionShot(tt)
	if !tt.FrameRequested() {
		t.Error("arrival does not ask for frames")
	}
	tt.Advance(duration / 3)
	mid := motionShot(tt)
	motionSettle(tt, duration)
	settled := motionShot(tt)
	if motionDiff(start, mid, area) == 0 {
		t.Error("arrival paints nothing on the way in")
	}
	if motionDiff(mid, settled, area) == 0 {
		t.Error("arrival never reaches its paint")
	}
	dismiss()
	if !tt.FrameRequested() {
		t.Error("departure does not ask for frames")
	}
	exitStart := motionShot(tt)
	tt.Advance(duration / 3)
	exitMid := motionShot(tt)
	if motionDiff(exitStart, exitMid, area) == 0 {
		t.Error("departure paints nothing on the way out")
	}
	motionSettle(tt, duration)
	exitEnd := motionShot(tt)
	if motionDiff(settled, exitEnd, area) == 0 {
		t.Error("the surface stays painted after its departure")
	}
	if motionDiff(exitStart, exitEnd, area) == 0 {
		t.Error("departure vanished on its first frame instead of painting on the way out")
	}
	motionSettle(tt, duration)
	if again := motionShot(tt); motionDiff(exitEnd, again, area) != 0 {
		t.Error("the surface keeps painting after it departed")
	}
}

// TestSurfacesPaintArrivalAndDeparture drives every fading surface through
// the same paint contract: the arrival asks for frames and paints its way in,
// it reaches its resting paint, the departure starts from the pose last shown,
// paints its way out and leaves nothing behind. The sliding drawers, sheet
// and bottom sheet have their own motion tests.
func TestSurfacesPaintArrivalAndDeparture(t *testing.T) {
	skipInShort(t)
	clickOpener := func(label string) func(*testing.T, *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, tc := range []struct {
		name     string
		duration time.Duration
		label    string
		build    func(open *ui.Signal[bool])
		open     func(t *testing.T, tt *ui.Tester)
		focus    string
	}{
		{"modal", dialogMotionDuration, "Settings", func(open *ui.Signal[bool]) {
			ui.Button("Open").OnClick(func() { open.Set(true) })
			Modal(open, ModalOptions{
				Title: "Settings",
				Body:  func() { ui.Button("Confirm") },
			})
		}, clickOpener("Open"), "Open"},
		{"edge dialog", dialogMotionDuration, "Panel", func(open *ui.Signal[bool]) {
			ui.Button("Open").OnClick(func() { open.Set(true) })
			Dialog(open, DialogOptions{
				Placement: mygoui.Placement{Side: mygoui.SideRight},
				Title:     "Panel",
			})
		}, clickOpener("Open"), "Open"},
		{"popover", popupMotionDuration, "Actions", func(open *ui.Signal[bool]) {
			ui.Column().Style(style.Padding(16)).Children(func() {
				anchor := ui.Button("Options").OnClick(func() { open.Set(!open.Peek()) })
				Popover(anchor, open, PopoverOptions{
					Title: "Actions",
					Body:  func() { ui.Button("Rename") },
				})
			})
		}, clickOpener("Options"), "Options"},
		{"tooltip", popupMotionDuration, "Help", func(open *ui.Signal[bool]) {
			anchor := ui.Button("Hover me")
			Tooltip(anchor, TooltipOptions{Text: "Help"})
		}, func(t *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
		}, "Hover me"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				tc.build(open)
			}, 640, 480)
			tc.open(t, tt)
			if !tt.HasText(tc.label) {
				t.Fatalf("the surface did not open; labels=%q", tt.Texts())
			}
			area := motionLabel(t, tt, tc.label)
			motionAssertSurface(t, tt, area, tc.duration, func() {
				tt.Key(0, ui.KeyEscape)
				if open.Peek() || tt.HasText(tc.label) {
					t.Fatal("Escape did not close the surface")
				}
			})
			if !tt.Focused(tc.focus) {
				t.Fatal("the surface did not give the focus back")
			}
		})
	}
}

func TestModalReopenDuringExitSettlesOnce(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Button("Open").OnClick(func() { open.Set(true) })
		Modal(open, ModalOptions{
			Title: "Settings",
			Body:  func() { ui.Button("Confirm") },
		})
	}, 640, 480)

	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	motionSettle(tt, dialogMotionDuration)
	area := motionLabel(t, tt, "Settings")
	settled := motionShot(tt)

	open.Set(false)
	tt.Frame()
	if tt.HasText("Settings") {
		t.Fatal("the modal did not close")
	}
	tt.Advance(dialogMotionDuration / 4)
	if motionDiff(motionShot(tt), settled, area) == 0 {
		t.Fatal("the modal departed without painting the frame it showed")
	}

	open.Set(true)
	tt.Frame()
	if !tt.HasText("Settings") {
		t.Fatal("the modal did not reopen")
	}
	if tt.Focused("Open") {
		t.Fatal("the reopened modal left the focus on the page")
	}
	motionSettle(tt, dialogMotionDuration)
	reopened := motionShot(tt)
	motionSettle(tt, dialogMotionDuration)
	if again := motionShot(tt); motionDiff(reopened, again, area) != 0 {
		t.Error("the reopened modal does not come to rest once")
	}
}

// TestReducedMotionSurfacesArriveAtRest checks that the desktop's reduce-motion
// preference puts a surface straight at its resting paint: no frames are
// requested, nothing moves afterwards, and the close releases it at once
// instead of animating it away.
func TestReducedMotionSurfacesArriveAtRest(t *testing.T) {
	clickOpener := func(label string) func(*testing.T, *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, tc := range []struct {
		name     string
		duration time.Duration
		label    string
		build    func(open *ui.Signal[bool])
		open     func(t *testing.T, tt *ui.Tester)
	}{
		{"modal", dialogMotionDuration, "Settings", func(open *ui.Signal[bool]) {
			ui.Button("Open").OnClick(func() { open.Set(true) })
			Modal(open, ModalOptions{
				Title: "Settings",
				Body:  func() { ui.Button("Confirm") },
			})
		}, clickOpener("Open")},
		{"bottom sheet", drawerMotionDuration, "Actions", func(open *ui.Signal[bool]) {
			ui.Button("Open").OnClick(func() { open.Set(true) })
			BottomSheet(open, BottomSheetOptions{Title: "Actions"})
		}, clickOpener("Open")},
		{"tooltip", popupMotionDuration, "Help", func(open *ui.Signal[bool]) {
			anchor := ui.Button("Hover me")
			Tooltip(anchor, TooltipOptions{Text: "Help"})
		}, func(t *testing.T, tt *ui.Tester) {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				tc.build(open)
			}, 640, 480)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})

			tc.open(t, tt)
			if !tt.HasText(tc.label) {
				t.Fatalf("the surface did not open; labels=%q", tt.Texts())
			}
			rest := motionLabel(t, tt, tc.label)
			area := rest
			arrived := motionShot(tt)
			if tt.FrameRequested() {
				t.Error("reduced motion asks for frames as the surface opens")
			}
			motionSettle(tt, tc.duration)
			if settled := motionShot(tt); motionDiff(arrived, settled, area) != 0 {
				t.Error("reduced motion animated the surface in")
			}
			if later := motionLabel(t, tt, tc.label); later != rest {
				t.Errorf("reduced motion moved the surface: arrived=%v settled=%v", rest, later)
			}

			tt.Key(0, ui.KeyEscape)
			closed := motionShot(tt)
			if tt.HasText(tc.label) {
				t.Fatal("Escape did not close the surface")
			}
			if tt.FrameRequested() {
				t.Error("reduced motion asks for frames as the surface closes")
			}
			motionSettle(tt, tc.duration)
			if later := motionShot(tt); motionDiff(closed, later, area) != 0 {
				t.Error("reduced motion kept painting after the surface closed")
			}
		})
	}
}

// TestScrimsOfOneKindDarkenAlike protects one motion per kind of modal
// surface: halfway through its entrance, the scrim of each dialog-like
// surface is as dark as every other's, and so is each drawer-like one's.
func TestScrimsOfOneKindDarkenAlike(t *testing.T) {
	type surface struct {
		name  string
		build func(open *ui.Signal[bool])
	}
	shade := func(s surface, half time.Duration) uint8 {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(255, 255, 255)))
			ui.Button("Open").OnClick(func() { open.Set(true) })
			s.build(open)
		}, 640, 480)
		tt.SetPreferences(ui.Preferences{TextScale: 1})
		if err := tt.Click("Open"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(half)
		// A corner the panels of every surface leave to the scrim.
		return tt.Image().RGBAAt(630, 6).R
	}
	for _, kind := range []struct {
		half     time.Duration
		surfaces []surface
	}{
		{dialogMotionDuration / 2, []surface{
			{"dialog", func(open *ui.Signal[bool]) { Dialog(open, DialogOptions{Title: "Panel"}) }},
			{"modal", func(open *ui.Signal[bool]) { Modal(open, ModalOptions{Title: "Panel"}) }},
			{"alert dialog", func(open *ui.Signal[bool]) {
				AlertDialog(open, AlertDialogOptions{Title: "Panel", OnCancel: func() {}})
			}},
		}},
		{drawerMotionDuration / 2, []surface{
			{"drawer", func(open *ui.Signal[bool]) { Drawer(open, DrawerOptions{Title: "Panel"}) }},
			{"bottom sheet", func(open *ui.Signal[bool]) {
				BottomSheet(open, BottomSheetOptions{Title: "Panel", Height: 120})
			}},
		}},
	} {
		first := shade(kind.surfaces[0], kind.half)
		if first == 255 {
			t.Fatalf("%s: no scrim halfway in", kind.surfaces[0].name)
		}
		for _, s := range kind.surfaces[1:] {
			if got := shade(s, kind.half); max(got, first)-min(got, first) > 3 {
				t.Errorf("%s scrim halfway in is %d, %s's is %d", s.name, got, kind.surfaces[0].name, first)
			}
		}
	}
}
