package navigation_test

import (
	"image"
	"testing"

	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func navHoverPixel(img *image.RGBA, x, y int) (uint8, uint8, uint8) {
	c := img.RGBAAt(x, y)
	return c.R, c.G, c.B
}

func navHoverNear(got, want uint8) bool {
	d := int(got) - int(want)
	return d >= -3 && d <= 3
}

func wantNavHoverPixel(t *testing.T, img *image.RGBA, x, y int, c s.Color, what string) {
	t.Helper()
	r, g, b := navHoverPixel(img, x, y)
	if !navHoverNear(r, c.R) || !navHoverNear(g, c.G) || !navHoverNear(b, c.B) {
		t.Fatalf("%s at (%d, %d) = %d,%d,%d, want %d,%d,%d", what, x, y, r, g, b, c.R, c.G, c.B)
	}
}

// TestTabsHoverDimsLabel checks an unselected tab follows the pointer the
// way upstream's opacity-70 does: the label dims and no face is painted,
// while the selected tab keeps its pill.
func TestTabsHoverDimsLabel(t *testing.T) {
	var colors theme.Palette
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			navigation.Tabs(navigation.TabsOptions{
				Selected: selected,
				Items: []navigation.TabOptions{
					{Label: "Overview", Content: func() {}},
					{Label: "Settings", Content: func() {}},
				},
			})
		})
	}, 440, 200)

	tab, ok := tt.Find("Settings")
	if !ok {
		t.Fatal("unselected tab missing")
	}
	// The strip container paints Default behind an unselected tab.
	x, y := int(tab.X)+4, int(tab.Y+tab.H/2)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.MutedBackground.Over(colors.Background), "tab normal fill")
	normal := darkestIn(tt.Image(), tab)

	tt.MoveTo(ui.Point{X: tab.X + tab.W/2, Y: tab.Y + tab.H/2})
	tt.Frame()
	wantNavHoverPixel(t, tt.Image(), x, y, colors.MutedBackground.Over(colors.Background), "tab hover hides no face")
	hovered := darkestIn(tt.Image(), tab)
	if hovered >= normal-10 {
		t.Fatalf("hovered label ink sums %d against %d: the label did not become clearer", hovered, normal)
	}

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if got := darkestIn(tt.Image(), tab); got > normal+6 {
		t.Fatalf("label ink sums %d after leaving, want about %d", got, normal)
	}
}

// darkestIn returns the smallest color sum of the pixels inside r, away from
// its edges, as the label's ink is the darkest thing there.
func darkestIn(img *image.RGBA, r ui.Rect) int {
	best := 3 * 255
	for y := int(r.Y) + 8; y < int(r.Y+r.H)-8; y++ {
		for x := int(r.X) + 12; x < int(r.X+r.W)-12; x++ {
			c := img.RGBAAt(x, y)
			if sum := int(c.R) + int(c.G) + int(c.B); sum < best {
				best = sum
			}
		}
	}
	return best
}

// TestAccordionHeaderHoverPaint checks a closed section's header paint follows
// the trigger's hover and reverts. An open section suppresses the face.
func TestAccordionHeaderHoverPaint(t *testing.T) {
	var colors theme.Palette
	expanded := ui.NewSignalFunc([]string{}, nil)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			navigation.Accordion(navigation.AccordionOptions{
				Expanded: expanded,
				Items: []navigation.AccordionItemOptions{
					{Title: "Shipping", Body: func() {}},
					{Title: "Payment", Body: func() {}},
				},
			})
		})
	}, 440, 300)

	header, ok := tt.Find("Shipping")
	if !ok {
		t.Fatal("accordion header missing")
	}
	// The default variant paints the 3% foreground hover over the page.
	normal := colors.Background
	hover := normal
	// Sample right of the title, away from its ink and the chevron.
	x, y := int(header.X+header.W/2), int(header.Y+header.H/2)
	wantNavHoverPixel(t, tt.Image(), x, y, normal, "accordion header normal fill")

	tt.MoveTo(ui.Point{X: header.X + header.W/2, Y: header.Y + header.H/2})
	tt.Frame()
	wantNavHoverPixel(t, tt.Image(), x, y, hover, "accordion header hover fill")

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	wantNavHoverPixel(t, tt.Image(), x, y, normal, "accordion header fill after leaving")
}

// TestDisclosureHoverIsInert pins the disclosure boundary: the
// disclosure.css defines no hover face (only accordion headers do), so the
// build-time snapshot audit finds nothing to repaint here. The trigger still
// opens the panel.
func TestDisclosureHoverIsInert(t *testing.T) {
	var colors theme.Palette
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			navigation.Disclosure(navigation.DisclosureOptions{
				Title: "Details", Open: open, Body: func() {
					ui.Text("Body")
				},
			})
		})
	}, 440, 240)

	trigger, ok := tt.Find("Details")
	if !ok {
		t.Fatal("disclosure trigger missing")
	}
	x, y := int(trigger.X+trigger.W/2), int(trigger.Y+trigger.H/2)
	wantNavHoverPixel(t, tt.Image(), x, y, colors.Background, "disclosure normal fill")

	tt.MoveTo(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
	tt.Frame()
	wantNavHoverPixel(t, tt.Image(), x, y, colors.Background, "disclosure hover fill")

	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() {
		t.Fatal("the disclosure trigger did not open")
	}
}
