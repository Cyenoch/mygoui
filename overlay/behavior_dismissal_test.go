package overlay

import (
	"testing"

	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A surface that must not be dismissed keeps the focus where it was: a
// blocked Escape or backdrop press that moved it out would leave the
// keyboard user behind a modal panel.
func TestPreventDismissHoldsTheSurfaceAndItsFocus(t *testing.T) {
	cases := map[string]func(open *ui.Signal[bool], body func(), dismiss func()) ui.Element{
		"Modal": func(open *ui.Signal[bool], body func(), dismiss func()) ui.Element {
			return Modal(open, ModalOptions{Title: "Hold", Body: body, PreventDismiss: true, OnDismiss: dismiss})
		},
		"Dialog": func(open *ui.Signal[bool], body func(), dismiss func()) ui.Element {
			return Dialog(open, DialogOptions{Title: "Hold", Body: body, PreventDismiss: true, OnDismiss: dismiss})
		},
		"Drawer": func(open *ui.Signal[bool], body func(), dismiss func()) ui.Element {
			return Drawer(open, DrawerOptions{Title: "Hold", Body: body, PreventDismiss: true, OnDismiss: dismiss})
		},
		"BottomSheet": func(open *ui.Signal[bool], body func(), dismiss func()) ui.Element {
			return BottomSheet(open, BottomSheetOptions{Title: "Hold", Body: body, PreventDismiss: true, OnDismiss: dismiss})
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(false)
			dismissed := 0
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				build(open, func() { ui.Button("Inside") }, func() { dismissed++ })
			}, 640, 480)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click("Inside"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if !open.Peek() || dismissed != 0 || !tt.Focused("Inside") {
				t.Fatalf("Escape: open=%v dismissed=%d, focus kept=%v", open.Peek(), dismissed, tt.Focused("Inside"))
			}
			tt.ClickAt(ui.Point{X: 4, Y: 4})
			tt.Frame()
			if !open.Peek() || dismissed != 0 || !tt.Focused("Inside") {
				t.Fatalf("backdrop: open=%v dismissed=%d, focus kept=%v", open.Peek(), dismissed, tt.Focused("Inside"))
			}
		})
	}
}

// The first Escape empties the search, so a user who typed a query can clear
// it without losing the dialog; the second closes it and the focus returns.
func TestShortcutsDialogEscapeClearsTheSearchBeforeClosing(t *testing.T) {
	var state ShortcutsDialogState
	tt := shortcutsTester(&state, []ShortcutGroup{
		{Title: "General", Items: []Shortcut{{Label: "Toggle sidebar", Keys: []string{"⌘", "B"}}}},
	}, 800, 600)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("side")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !state.Open.Peek() || state.Query.Peek() != "" || !tt.Focused("Search") {
		t.Fatalf("first Escape: open=%v query=%q, search focused=%v", state.Open.Peek(), state.Query.Peek(), tt.Focused("Search"))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if state.Open.Peek() || !tt.Focused("Open") {
		t.Fatalf("second Escape: open=%v, focus back on the opener=%v", state.Open.Peek(), tt.Focused("Open"))
	}
}

// The viewer starts on its close button and gives the focus back to the
// control that opened it, by Escape or by the close button.
func TestImageViewerFocusesCloseAndReturnsTheFocus(t *testing.T) {
	open, index, dismissed := ui.NewSignal(false), ui.NewSignal(0), 0
	images := viewerImages()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Button("View").OnClick(func() { open.Set(true) })
		ImageViewer(open, ImageViewerOptions{Images: images, Index: index, OnDismiss: func() { dismissed++ }})
	}, 640, 480)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("View"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("Close") {
		t.Fatal("the viewer did not focus its close button")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || dismissed != 1 || !tt.Focused("View") {
		t.Fatalf("Escape: open=%v dismissed=%d, focus back=%v", open.Peek(), dismissed, tt.Focused("View"))
	}
	if err := tt.Click("View"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if open.Peek() || dismissed != 2 || !tt.Focused("View") {
		t.Fatalf("close button: open=%v dismissed=%d, focus back=%v", open.Peek(), dismissed, tt.Focused("View"))
	}
}

// A popover is non-modal: the press that closes it also reaches the control
// under the pointer, and Escape from inside returns the focus to the anchor.
func TestPopoverOutsidePressReachesItsTarget(t *testing.T) {
	open := ui.NewSignal(false)
	pressed := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(16), style.Gap(200), style.Align(style.Start)).Children(func() {
			anchor := ui.Button("Details").OnClick(func() { open.Set(true) })
			Popover(anchor, open, PopoverOptions{Title: "Info", Body: func() { ui.Button("Inside") }})
			ui.Button("Elsewhere").OnClick(func() { pressed++ })
		})
	}, 640, 480)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Elsewhere"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if open.Peek() || pressed != 1 || !tt.Focused("Elsewhere") {
		t.Fatalf("outside press: open=%v pressed=%d, focus on target=%v", open.Peek(), pressed, tt.Focused("Elsewhere"))
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Inside"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || !tt.Focused("Details") {
		t.Fatalf("Escape inside: open=%v, focus on anchor=%v", open.Peek(), tt.Focused("Details"))
	}
}

// A non-modal surface takes no focus as it opens, so closing one with the
// focus inside must hand it on, or the keyboard user is left on nothing: a
// teaching tip gives it to its anchor, a floating panel or sheet to
// ReturnFocus.
func TestNonModalSurfacesReturnTheFocusAsTheyClose(t *testing.T) {
	tip, panel, sheet := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	var opener ui.Element
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(120), style.Align(style.Start)).Children(func() {
			ui.Button("Opener").Ref(&opener)
			anchor := ui.Button("Filters")
			TeachingTip(anchor, tip, TeachingTipOptions{Title: "Saved filters", Body: "Reuse a filter."})
			FloatingPanel(panel, FloatingPanelOptions{Title: "Inspector", Width: 200, ReturnFocus: &opener,
				Body: func() { ui.Button("In panel") }})
			FloatingSheet(sheet, FloatingSheetOptions{Title: "Details", ReturnFocus: &opener,
				Body: func() { ui.Button("In sheet") }})
		})
	}, 640, 600)
	settle := func() {
		for range 30 {
			tt.Frame()
		}
	}
	settle()
	for _, close := range []ui.Key{ui.KeyEscape, ui.KeyEnter} {
		tip.Set(true)
		settle()
		if err := tt.Click("Filters"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Close") {
			t.Fatal("Tab from the anchor did not enter the tip")
		}
		tt.Key(0, close)
		settle()
		if tip.Peek() || !tt.Focused("Filters") {
			t.Fatalf("tip, key %v: open=%v, anchor focused=%v", close, tip.Peek(), tt.Focused("Filters"))
		}
	}
	for _, s := range []struct {
		inside string
		open   *ui.Signal[bool]
	}{{"In panel", panel}, {"In sheet", sheet}} {
		if err := tt.Click(s.inside); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEscape)
		settle()
		if s.open.Peek() || !tt.Focused("Opener") {
			t.Fatalf("%s: open=%v, ReturnFocus focused=%v", s.inside, s.open.Peek(), tt.Focused("Opener"))
		}
	}
}

// Escape on an alert dialog is its cancel choice, as on any modal dialog:
// it closes the alert, runs OnCancel once and gives the focus back.
func TestAlertDialogEscapeCancels(t *testing.T) {
	open := ui.NewSignal(false)
	accepted, cancelled := 0, 0
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Button("Delete file").OnClick(func() { open.Set(true) })
		AlertDialog(open, AlertDialogOptions{
			Title: "Delete report?", CancelLabel: "Cancel", ActionLabel: "Delete",
			OnAction: func() { accepted++ }, OnCancel: func() { cancelled++ },
		})
	}, 640, 480)
	if err := tt.Click("Delete file"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	for range 30 {
		tt.Frame()
	}
	if open.Peek() || cancelled != 1 || accepted != 0 || !tt.Focused("Delete file") {
		t.Fatalf("Escape: open=%v cancelled=%d accepted=%d, opener focused %v", open.Peek(), cancelled, accepted, tt.Focused("Delete file"))
	}
}
