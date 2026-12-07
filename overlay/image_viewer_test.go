package overlay

import (
	"image"
	"image/color"
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

func viewerImages() []ImageViewerItem {
	rgba := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := range 100 {
		for x := range 200 {
			if x < 100 {
				rgba.SetRGBA(x, y, color.RGBA{220, 40, 40, 255})
			} else {
				rgba.SetRGBA(x, y, color.RGBA{40, 80, 220, 255})
			}
		}
	}
	src := ui.NewBitmap(rgba)
	return []ImageViewerItem{{Source: src, Label: "First"}, {Source: src, Label: "Second"}}
}

func viewerTester(open *ui.Signal[bool], index *ui.Signal[int], dismissed *int) *ui.Tester {
	images := viewerImages()
	tt := ui.NewTester(func() {
		theme.Apply()
		ImageViewer(open, ImageViewerOptions{
			Images: images, Index: index, OnDismiss: func() { *dismissed++ },
		})
	}, 640, 480)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	return tt
}

func TestImageViewerZoomsAndStepsFromTheKeyboard(t *testing.T) {
	open, index, dismissed := ui.NewSignal(true), ui.NewSignal(0), 0
	tt := viewerTester(open, index, &dismissed)
	first, ok := tt.AccessByRole(ui.RoleImage, "First")
	if !ok || first.Bounds != (ui.Rect{X: 220, Y: 190, W: 200, H: 100}) {
		t.Fatalf("fitted image: found %v at %+v", ok, first.Bounds)
	}
	tt.Key(0, ui.KeyEqual)
	zoomed, _ := tt.AccessByRole(ui.RoleImage, "First")
	if !tt.HasText("150%") || zoomed.Bounds.W != 300 {
		t.Fatalf("after +: texts %q, image %+v", tt.Texts(), zoomed.Bounds)
	}
	tt.Key(0, ui.KeyMinus)
	tt.Key(0, ui.KeyMinus)
	if !tt.HasText("100%") {
		t.Fatalf("zoom went below the fitted size: %q", tt.Texts())
	}
	if err := tt.Click("Zoom in"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.Key0)
	if !tt.HasText("100%") {
		t.Fatalf("0 did not reset the zoom: %q", tt.Texts())
	}

	tt.Key(0, ui.KeyEqual)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.AccessByRole(ui.RoleImage, "Second"); index.Peek() != 1 || !ok || !tt.HasText("100%") {
		t.Fatalf("after Right: index %d, second shown %v, texts %q", index.Peek(), ok, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || dismissed != 1 {
		t.Fatalf("Escape: open %v, dismissed %d", open.Peek(), dismissed)
	}
}

func TestImageViewerPansWhenZoomedAndClosesOutsideTheImage(t *testing.T) {
	open, index, dismissed := ui.NewSignal(true), ui.NewSignal(0), 0
	tt := viewerTester(open, index, &dismissed)
	for range 4 {
		tt.Key(0, ui.KeyEqual)
	}
	// 200 DIPs at 506% overflow the 640 DIP window, so the image pans.
	before := tt.Image().RGBAAt(300, 240)
	if before.R <= 180 || before.B >= 80 {
		t.Fatalf("before pan at (300, 240) = %v, want red left half", before)
	}
	tt.Press(ui.Point{X: 320, Y: 240}, 0)
	tt.MoveTo(ui.Point{X: 280, Y: 240})
	tt.Release(ui.Point{X: 280, Y: 240})
	tt.Frame()
	after := tt.Image().RGBAAt(300, 240)
	if !open.Peek() || after.B <= 180 || after.R >= 80 {
		t.Fatalf("pan: open %v, pixel at (300, 240) %v -> %v, want blue right half", open.Peek(), before, after)
	}
	tt.Key(0, ui.Key0)
	tt.ClickAt(ui.Point{X: 320, Y: 240})
	if !open.Peek() {
		t.Fatal("a press on the image closed the viewer")
	}
	// A drag is not a press, wherever it ends.
	tt.Press(ui.Point{X: 60, Y: 240}, 0)
	tt.MoveTo(ui.Point{X: 100, Y: 240})
	tt.Release(ui.Point{X: 100, Y: 240})
	tt.Frame()
	if !open.Peek() {
		t.Fatal("a drag beside the image closed the viewer")
	}
	tt.ClickAt(ui.Point{X: 60, Y: 240})
	if open.Peek() || dismissed != 1 {
		t.Fatalf("press outside the image: open %v, dismissed %d", open.Peek(), dismissed)
	}
}

// Right to left the images run from the right: Left steps forward and
// Previous sits on the right.
func TestImageViewerStepsTheWayImagesRunInRightToLeft(t *testing.T) {
	open, index, dismissed := ui.NewSignal(true), ui.NewSignal(0), 0
	tt := viewerTester(open, index, &dismissed)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	previous, _ := tt.AccessByRole(ui.RoleButton, "Previous")
	next, _ := tt.AccessByRole(ui.RoleButton, "Next")
	if previous.Bounds.X <= next.Bounds.X {
		t.Fatalf("Previous at %+v, Next at %+v: Previous is not on the right", previous.Bounds, next.Bounds)
	}
	tt.Key(0, ui.KeyLeft)
	if index.Peek() != 1 {
		t.Fatalf("Left: index %d, want 1", index.Peek())
	}
	tt.Key(0, ui.KeyRight)
	if index.Peek() != 0 {
		t.Fatalf("Right: index %d, want 0", index.Peek())
	}
}
