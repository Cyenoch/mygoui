package mygoui_test

import (
	"testing"
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func spoilerLines(n int) {
	for i := range n {
		ui.Box().Key(i).Style(s.Height(20), s.Width(s.Fill))
	}
	ui.Text("End")
}

// TestSpoilerClampsAndTogglesTheCallerFlag pins the disclosure: tall
// content is cut at MaxHeight with a control under it, and the pointer and
// the keyboard toggle the caller's flag, which shows the rest.
func TestSpoilerClampsAndTogglesTheCallerFlag(t *testing.T) {
	expanded := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Spoiler(mygoui.SpoilerOptions{Expanded: expanded, MaxHeight: 60}, func() { spoilerLines(8) })
	}, 320, 400)
	tt.Frame()
	more, less := locale.M().ShowMore, locale.M().ShowLess
	if control := findRect(t, tt, more); control.Y < 60 || control.Y > 72 {
		t.Fatalf("the control is at %+v, want just under the 60 DIP clamp", control)
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, more); !ok || a.Expanded {
		t.Fatalf("the collapsed control reads as %+v (found=%v)", a, ok)
	}
	if err := tt.Click(more); err != nil {
		t.Fatal(err)
	}
	if !expanded.Peek() {
		t.Fatal("the control did not set the caller's flag")
	}
	tt.Advance(300 * time.Millisecond)
	control, end := findRect(t, tt, less), findRect(t, tt, "End")
	if control.Y < end.Y+end.H {
		t.Fatalf("expanded content is still cut: control=%+v end=%+v", control, end)
	}
	if a, _ := tt.AccessByRole(ui.RoleButton, less); !a.Expanded {
		t.Fatal("the expanded control does not read as expanded")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if expanded.Peek() {
		t.Fatal("Enter on the focused control did not collapse the content")
	}
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("a settled spoiler keeps asking for frames")
	}
}

// TestSpoilerHidesItsControlWhenContentFits pins the fit: short content has
// no control, and one appears once the content outgrows the clamp.
func TestSpoilerHidesItsControlWhenContentFits(t *testing.T) {
	lines := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Spoiler(mygoui.SpoilerOptions{MaxHeight: 60}, func() {
			ui.Dynamic(func() { spoilerLines(lines.Get()) })
		})
	}, 320, 400)
	if tt.HasText(locale.M().ShowMore) {
		t.Fatal("content that fits shows a control")
	}
	lines.Set(8)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(locale.M().ShowMore) {
		t.Fatal("content that outgrew the clamp shows no control")
	}
	// Without a caller flag the element keeps its own.
	if err := tt.Click(locale.M().ShowMore); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(locale.M().ShowLess) {
		t.Fatal("the control did not expand the content")
	}
}

// Focus that tabs into content below the cut opens the spoiler, so the
// keyboard never rests on a control that is not shown.
func TestSpoilerOpensWhenFocusReachesHiddenContent(t *testing.T) {
	expanded := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		mygoui.Spoiler(mygoui.SpoilerOptions{Expanded: expanded, MaxHeight: 40}, func() {
			spoilerLines(6)
			mygoui.Button(mygoui.ButtonOptions{Label: "Hidden action"})
		})
	}, 320, 400)
	tt.Key(0, ui.KeyTab)
	if !expanded.Peek() {
		t.Fatal("focus went under the cut and the spoiler stayed closed")
	}
}
