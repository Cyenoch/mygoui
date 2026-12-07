package mygoui_test

import (
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// hoverButtonSample returns a point left of the centered label, on the
// button's face.
func hoverButtonSample(r ui.Rect) (int, int) {
	return int(r.X) + 4, int(r.Y + r.H/2)
}

// TestButtonHoverAndPressedPaint checks the primary and ghost button faces
// follow live hover and press: MyGo rebuilds the view for a pointer move, so
// the build-time snapshot taken by style.Background must take the hover face,
// and a pressed button keeps it.
func TestButtonHoverAndPressedPaint(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct {
				name          string
				variant       mygoui.ButtonVariant
				normal, hover func(theme.Palette) s.Color
			}{
				{
					name: "primary", variant: mygoui.ButtonPrimary,
					normal: func(p theme.Palette) s.Color { return p.Primary },
					hover:  func(p theme.Palette) s.Color { return p.Primary.Alpha(0.9).Over(p.Background) },
				},
				{
					name: "ghost", variant: mygoui.ButtonGhost,
					normal: func(p theme.Palette) s.Color { return p.Background },
					hover:  func(p theme.Palette) s.Color { return p.Accent.Over(p.Background) },
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					var colors theme.Palette
					tt := ui.NewTester(func() {
						theme.ApplyMode(dark)
						colors = theme.Colors()
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
							mygoui.Button(mygoui.ButtonOptions{
								Label: "Go", Variant: tc.variant, OnClick: func() {},
							})
						})
					}, 260, 140)

					rect, ok := tt.Find("Go")
					if !ok {
						t.Fatal("button missing")
					}
					x, y := hoverButtonSample(rect)
					normal, hover := tc.normal(colors), tc.hover(colors)
					wantPixel(t, tt.Image(), x, y, normal, tc.name+" normal fill")

					tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
					tt.Frame()
					wantPixel(t, tt.Image(), x, y, hover, tc.name+" hover fill")

					tt.Press(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}, 0)
					tt.Frame()
					wantPixel(t, tt.Image(), x, y, hover, tc.name+" pressed fill")
					tt.Release(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})

					tt.MoveTo(ui.Point{X: 2, Y: 2})
					tt.Frame()
					wantPixel(t, tt.Image(), x, y, normal, tc.name+" fill after leaving")
				})
			}
		})
	}
}

// TestToggleButtonHoverAndPressedPaint checks the standalone toggle's default,
// selected and ghost faces follow hover and press.
func TestToggleButtonHoverAndPressedPaint(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			for _, tc := range []struct {
				name          string
				options       mygoui.ToggleButtonOptions
				normal, hover func(theme.Palette) s.Color
			}{
				{
					name:   "default",
					normal: func(p theme.Palette) s.Color { return p.Background },
					hover:  func(p theme.Palette) s.Color { return p.Accent.Over(p.Background) },
				},
				{
					name:    "selected",
					options: mygoui.ToggleButtonOptions{Selected: ui.NewSignal(true)},
					normal: func(p theme.Palette) s.Color {
						return p.Input.Alpha(0.64).Over(p.Background)
					},
					hover: func(p theme.Palette) s.Color { return p.Input.Over(p.Background) },
				},
				{
					name:    "ghost",
					options: mygoui.ToggleButtonOptions{Variant: mygoui.ToggleGhost},
					normal:  func(p theme.Palette) s.Color { return p.Background },
					hover:   func(p theme.Palette) s.Color { return p.Accent.Over(p.Background) },
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					var colors theme.Palette
					var selected *ui.Signal[bool]
					opts := tc.options
					if opts.Selected != nil {
						selected = ui.NewSignal(true)
						opts.Selected = selected
					}
					opts.Label = "Toggle"
					tt := ui.NewTester(func() {
						theme.ApplyMode(dark)
						colors = theme.Colors()
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
							mygoui.ToggleButton(opts)
						})
					}, 260, 140)

					rect, ok := tt.Find("Toggle")
					if !ok {
						t.Fatal("toggle missing")
					}
					x, y := hoverButtonSample(rect)
					normal, hover := tc.normal(colors), tc.hover(colors)
					wantPixel(t, tt.Image(), x, y, normal, tc.name+" normal fill")

					tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
					tt.Frame()
					wantPixel(t, tt.Image(), x, y, hover, tc.name+" hover fill")

					tt.Press(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}, 0)
					tt.Frame()
					wantPixel(t, tt.Image(), x, y, hover, tc.name+" pressed fill")
					tt.Release(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
					if selected != nil {
						// Releasing activates the toggle and flips the caller's
						// state; restore it so leaving still checks the selected
						// face.
						selected.Set(true)
						tt.Frame()
					}

					tt.MoveTo(ui.Point{X: 2, Y: 2})
					tt.Frame()
					wantPixel(t, tt.Image(), x, y, normal, tc.name+" fill after leaving")
				})
			}
		})
	}
}

// TestButtonGroupGhostHoverPaint checks a joined ghost group takes the neutral
// hover face through CornerFill's paint-time owner resolution.
func TestButtonGroupGhostHoverPaint(t *testing.T) {
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.ButtonGroup(mygoui.ButtonGroupOptions{},
				mygoui.ButtonOptions{Label: "One", Variant: mygoui.ButtonGhost, OnClick: func() {}},
				mygoui.ButtonOptions{Label: "Two", Variant: mygoui.ButtonGhost, OnClick: func() {}},
			)
		})
	}, 320, 140)

	rect, ok := tt.Find("Two")
	if !ok {
		t.Fatal("group button missing")
	}
	// The last segment keeps its rounded end, so sample off the rounded
	// corner but inside the fill.
	x, y := int(rect.X)+8, int(rect.Y+rect.H/2)
	wantPixel(t, tt.Image(), x, y, colors.Background, "group normal fill")

	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tt.Frame()
	wantPixel(t, tt.Image(), x, y, colors.Accent.Over(colors.Background), "group hover fill")

	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	wantPixel(t, tt.Image(), x, y, colors.Background, "group fill after leaving")
}
