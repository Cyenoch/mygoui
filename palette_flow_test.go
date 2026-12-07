package mygoui_test

import (
	"image"
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/overlay"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestInjectedPaletteReachesComponentPaint traces one host palette through the
// components a consuming application actually shows: an action button, an
// outlined button (whose border is transparent), a card, a selectable list, a
// dialog panel and a toast card.
func TestInjectedPaletteReachesComponentPaint(t *testing.T) {
	theme.Configure(theme.Preferences{})
	t.Cleanup(func() { theme.Configure(theme.Preferences{}) })

	canvas := s.RGB(10, 20, 30)
	sheet := s.RGB(40, 50, 60)
	ink := s.RGB(230, 240, 250)
	muted := s.RGB(120, 130, 140)
	primary := s.RGB(70, 95, 208)
	hover := s.RGB(30, 40, 55)
	overlayFace := s.RGB(50, 60, 70)
	theme.Configure(theme.Preferences{Palette: theme.PaletteOverrides{Light: &theme.PalettePatch{
		Background: new(canvas), Card: new(sheet), Foreground: new(ink), MutedForeground: new(muted),
		Primary: new(primary), Accent: new(hover), Popover: new(overlayFace),
		Border: new(s.Transparent), Input: new(s.Transparent),
	}}})

	var state list.ListBoxState
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(16), s.Gap(16)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{Label: "Launch", OnClick: func() {}})
			mygoui.Button(mygoui.ButtonOptions{Label: "Outline", Variant: mygoui.ButtonOutline, OnClick: func() {}})
			mygoui.Card(mygoui.CardOptions{Label: "Summary"}, func() {
				mygoui.CardContent(func() { ui.Box().Style(s.Height(24)) })
			})
			list.ListBox(list.ListBoxOptions{
				Label: "Fruit", Selection: list.SelectionSingle, State: &state,
				Items: []list.ListBoxItem{
					{Key: "apple", Label: "Apple", Description: "Crisp"},
					{Key: "pear", Label: "Pear", Description: "Soft"},
				},
			})
		})
	}, 420, 320)
	state.SetSelectedKey("apple")
	tt.Frame()

	if got := theme.ColorsForMode(false).MutedForeground; got != muted {
		t.Fatalf("list text palette muted = %v, want the injected muted ink", got)
	}

	// The primary action paints the injected primary.
	launch := findRect(t, tt, "Launch")
	if got := pixel(tt.Image(), launch.X+2, launch.Y+launch.H/2); !same(got, primary) {
		t.Errorf("primary button fill = %v, want the injected primary %v", got, primary)
	}

	// An outline uses Popover for its face and Input for its border; a
	// transparent Input must not add a second color at its edge.
	outline := findRect(t, tt, "Outline")
	if got := pixel(tt.Image(), outline.X+2, outline.Y+outline.H/2); !same(got, overlayFace) {
		t.Errorf("outlined button edge = %v, want the popover face %v: a border was painted", got, overlayFace)
	}
	card := findRect(t, tt, "Summary")
	if got := pixel(tt.Image(), card.X+card.W/2, card.Y+card.H/2); !same(got, sheet) {
		t.Errorf("card face = %v, want the injected card %v", got, sheet)
	}

	// A selected row keeps the canvas (and shows its check), while an idle row
	// shows the canvas and a hovered row paints the injected hover fill.
	apple := findRect(t, tt, "Apple")
	if got := pixel(tt.Image(), apple.X+2, apple.Y+apple.H/2); !same(got, canvas) {
		t.Errorf("unfocused selected row = %v, want the canvas %v", got, canvas)
	}
	pear := findRect(t, tt, "Pear")
	if got := pixel(tt.Image(), pear.X+2, pear.Y+pear.H/2); !same(got, canvas) {
		t.Errorf("idle row = %v, want the canvas %v", got, canvas)
	}
	tt.MoveTo(ui.Point{X: pear.X + pear.W/2, Y: pear.Y + pear.H/2})
	tt.Frame()
	if got := pixel(tt.Image(), pear.X+6, pear.Y+pear.H/2); !same(got, hover) {
		t.Errorf("hovered row = %v, want the injected hover fill %v", got, hover)
	}

	// The dialog panel paints its own overlay face, leaving the scrim and the
	// canvas outside it.
	open := ui.NewSignal(true)
	dt := ui.NewTester(func() {
		theme.Apply()
		overlay.Dialog(open, overlay.DialogOptions{
			Title: "Payload", Description: "Body copy",
			Body: func() { ui.Text("content") },
		})
	}, 640, 480)
	dt.Frame()
	panel := findRect(t, dt, "Payload")
	if got := pixel(dt.Image(), panel.X+3, panel.Y+panel.H/2); !same(got, overlayFace) {
		t.Errorf("dialog panel = %v, want the injected overlay %v", got, overlayFace)
	}

	// The toast card paints the injected popover face; its title keeps the ink.
	var toasts overlay.ToastState
	tt3 := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.Button("Show").OnClick(func() {
				overlay.Toast(&toasts, overlay.ToastOptions{
					Title: "Saved", Action: "Undo", Timeout: -1,
				})
			})
			toasts.View()
		})
	}, 640, 480)
	tt3.SetReduceMotion(true)
	if err := tt3.Click("Show"); err != nil {
		t.Fatal(err)
	}
	tt3.Frame()
	if len(toasts.Items()) != 1 {
		t.Fatalf("toasts = %d, want 1", len(toasts.Items()))
	}
	saved := findRect(t, tt3, "Saved")
	if got := pixel(tt3.Image(), saved.X+theme.Space16, saved.Y+saved.H/2); !same(got, overlayFace) {
		t.Errorf("toast card = %v, want the injected popover %v", got, overlayFace)
	}
}

func findRect(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("%q is not painted", label)
	}
	return r
}

func pixel(img *image.RGBA, x, y float32) s.Color {
	c := img.RGBAAt(int(x), int(y))
	return s.RGBA(c.R, c.G, c.B, float32(c.A)/255)
}

func same(got, want s.Color) bool {
	near := func(a, b uint8) bool {
		if a > b {
			return a-b <= 2
		}
		return b-a <= 2
	}
	return near(got.R, want.R) && near(got.G, want.G) && near(got.B, want.B)
}
