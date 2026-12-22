package gallery

import (
	"bytes"
	"image"
	"image/draw"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/headlessexamples"
	"github.com/egoist/mygo/ui"
)

func TestDocumentSearchAndUndo(t *testing.T) {
	for _, width := range []float32{320, 1440} {
		tt := ui.NewTesterWith(func() { ViewWith(Options{Page: "HeadlessDocumentTabs"}) }, width, 900, ui.TesterOptions{ReduceMotion: true})
		defer func() { tt.Close(); assertCleanDiagnostics(t, tt) }()
		tt.Frame()
		click := func(name string) {
			t.Helper()
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
		}
		click("Notes")
		click("Note text")
		tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
		tt.Type("split")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if _, ok := tt.AccessNamed("Note preview"); !ok {
			t.Fatal("command did not open preview")
		}
		click("Note text")
		tt.Key(ui.Cmd, ui.KeyF)
		if !tt.Focused("Search note") {
			t.Fatal("find shortcut did not focus the query")
		}
		tt.Type("P")
		before, _ := tt.AccessNamed("Replacement")
		tt.Type("x")
		after, ok := tt.AccessNamed("Replacement")
		if !ok || before.Bounds.Y != after.Bounds.Y {
			t.Fatalf("search status moved replacement: %v -> %v", before.Bounds, after.Bounds)
		}
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type("Packing")
		click("Replacement")
		tt.Type("Reading")
		click("All")
		check := func(want string) {
			t.Helper()
			if n, ok := tt.AccessNamed("Note text"); !ok || n.Value != want {
				t.Fatalf("editor = %q, want %q", n.Value, want)
			}
		}
		check("Reading list")
		click("Close search")
		click("Note text")
		tt.Key(ui.Cmd, ui.KeyZ)
		check("Packing list")
		click("Close Notes")
		if _, ok := tt.AccessNamed("Close without saving"); !ok {
			t.Fatal("edited note closed without confirmation")
		}
	}
}

func TestDocumentTabsDirtyIndicator(t *testing.T) {
	for _, width := range []float32{320, 1440} {
		tt := ui.NewTester(headlessexamples.DocumentTabs, width, 400)
		defer func() { tt.Close(); assertCleanDiagnostics(t, tt) }()
		if err := tt.Click("Notes"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		bounds := func(name string) ui.Rect {
			t.Helper()
			r, ok := tt.Find(name)
			if !ok {
				t.Fatalf("missing %s", name)
			}
			return r
		}
		closeButton, draft := bounds("Close Notes"), bounds("Draft")
		closePixels := func() []byte {
			crop := image.NewRGBA(image.Rect(0, 0, int(closeButton.W), int(closeButton.H)))
			draw.Draw(crop, crop.Bounds(), tt.Image(), image.Pt(int(closeButton.X), int(closeButton.Y)), draw.Src)
			return crop.Pix
		}

		if err := tt.Click("Note text"); err != nil {
			t.Fatal(err)
		}
		clean := closePixels()
		tt.Type("x")
		if bounds("Close Notes") != closeButton || bounds("Draft") != draft {
			t.Fatalf("first edit moved close %v -> %v or draft %v -> %v", closeButton, bounds("Close Notes"), draft, bounds("Draft"))
		}
		dirty := closePixels()
		center := closeButton.Center()
		img := tt.Image()
		ink := img.RGBAAt(int(center.X), int(center.Y))
		background := img.RGBAAt(int(center.X), int(center.Y)+8)
		if ink == background || bytes.Equal(clean, dirty) {
			t.Fatal("missing unsaved indicator")
		}
		if err := tt.Hover("Close Notes"); err != nil {
			t.Fatal(err)
		}
		if frame := closePixels(); bytes.Equal(frame, dirty) || bytes.Equal(frame, clean) {
			t.Fatal("missing intermediate hover frame")
		}
		tt.Advance(time.Second)
		if !bytes.Equal(clean, closePixels()) || bounds("Close Notes") != closeButton || bounds("Draft") != draft {
			t.Fatal("hover did not restore the close glyph in place")
		}
		if err := tt.Hover("Note text"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if !bytes.Equal(dirty, closePixels()) {
			t.Fatal("unsaved indicator did not return after hover")
		}
	}
}
