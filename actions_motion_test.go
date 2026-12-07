package mygoui_test

import (
	"image"
	"testing"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// wantPixelWith fails unless the pixel at x, y is within 6 of c, for samples
// that a translucent face composites into a computed color.
func wantPixelWith(t *testing.T, img *image.RGBA, x, y int, c s.Color, what string) {
	t.Helper()
	r, g, b := pixelAt(img, x, y)
	if absDiff(r, c.R) > 6 || absDiff(g, c.G) > 6 || absDiff(b, c.B) > 6 {
		t.Fatalf("%s at (%d, %d) = %d,%d,%d, want %d,%d,%d", what, x, y, r, g, b, c.R, c.G, c.B)
	}
}

func absDiff(a, b uint8) int {
	d := int(a) - int(b)
	if d < 0 {
		return -d
	}
	return d
}

func matchesPixel(img *image.RGBA, x, y int, c s.Color) bool {
	r, g, b := pixelAt(img, x, y)
	return absDiff(r, c.R) <= 6 && absDiff(g, c.G) <= 6 && absDiff(b, c.B) <= 6
}

// TestButtonPressKeepsGeometryAndActivatesOnRelease checks the native press
// contract with and without reduced motion: the face changes, the target stays
// put, and only a release inside the target activates it.
func TestButtonPressKeepsGeometryAndActivatesOnRelease(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		name := "normal motion"
		if reduced {
			name = "reduced motion"
		}
		t.Run(name, func(t *testing.T) {
			var colors theme.Palette
			calls := 0
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				colors = theme.Colors()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
					mygoui.Button(mygoui.ButtonOptions{
						Label: "Save", FullWidth: true, OnClick: func() { calls++ },
					})
				})
			}, 480, 160)
			tt.SetReduceMotion(reduced)
			rect := findRect(t, tt, "Save")
			if rect.H != 32 {
				t.Fatalf("medium button height = %v, want 32 DIP", rect.H)
			}
			x, y := int(rect.X)+4, int(rect.Y+rect.H/2)
			wantPixel(t, tt.Image(), x, y, colors.Primary, "resting face")
			cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			tt.Advance(300 * time.Millisecond)
			if got := findRect(t, tt, "Save"); got != rect {
				t.Fatalf("pressed geometry = %+v, want %+v", got, rect)
			}
			wantPixel(t, tt.Image(), x, y, colors.Primary.Alpha(0.9).Over(colors.Background), "pressed face")
			if calls != 0 {
				t.Fatal("button activated before release")
			}
			tt.Release(ui.Point{X: cx, Y: cy})
			if calls != 1 || !tt.Focused("Save") {
				t.Fatalf("released button calls=%d focus=%v", calls, tt.Focused("Save"))
			}
			tt.Press(ui.Point{X: cx, Y: cy}, 0)
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Release(ui.Point{X: 2, Y: 2})
			if calls != 1 {
				t.Fatalf("release outside activated button: calls=%d", calls)
			}
			wantPixel(t, tt.Image(), x, y, colors.Primary, "restored face")
			if got := findRect(t, tt, "Save"); got != rect {
				t.Fatalf("released geometry = %+v, want %+v", got, rect)
			}
			if tt.FrameRequested() {
				t.Fatal("settled button asks for animation frames")
			}
		})
	}
}

// TestButtonPendingKeepsFaceAndBlocksActivation checks the native pending
// contract: the full face, no pointer face changes or activation.
func TestButtonPendingKeepsFaceAndBlocksActivation(t *testing.T) {
	var colors theme.Palette
	calls := 0
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.Button(mygoui.ButtonOptions{
				Label: "Saving", FullWidth: true, Loading: true,
				OnClick: func() { calls++ },
			})
		})
	}, 480, 160)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	rect, ok := tt.Find("Saving")
	if !ok {
		t.Fatal("pending button missing")
	}
	y := int(rect.Y + rect.H/2)
	left := func(dx int) int { return int(rect.X) + dx }

	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tt.Frame()
	wantPixel(t, tt.Image(), left(1), y, colors.Primary, "pending hover face")
	tt.Press(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	wantPixel(t, tt.Image(), left(1), y, colors.Primary, "pending pressed face")
	wantPixel(t, tt.Image(), left(4), y, colors.Primary, "pending edge remains filled")
	tt.Release(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	if calls != 0 {
		t.Fatalf("pending button activated %d times", calls)
	}
}

// TestDisabledTogglePaintsRestFace checks a disabled control reads its rest
// face while hovered: the disabled flag is set before the face samples the
// pointer, matching Coss's pointer-events:none.
func TestDisabledTogglePaintsRestFace(t *testing.T) {
	var colors theme.Palette
	off := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.ToggleButton(mygoui.ToggleButtonOptions{
				Label: "Locked", Selected: off, Disabled: true,
			})
		})
	}, 260, 140)
	tt.Frame()
	rect, ok := tt.Find("Locked")
	if !ok {
		t.Fatal("disabled toggle missing")
	}
	x, y := int(rect.X)+4, int(rect.Y+rect.H/2)
	wantPixelWith(t, tt.Image(), x, y,
		colors.Background, "disabled rest face")
	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tt.Frame()
	wantPixelWith(t, tt.Image(), x, y,
		colors.Background, "disabled hover face")
	if err := tt.Click("Locked"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	if off.Get() || tt.Focused("Locked") {
		t.Fatalf("disabled toggle selected=%v focus=%v", off.Get(), tt.Focused("Locked"))
	}
}

// TestButtonGroupSeparatorsKeepLayoutAndPaintSeams checks the shared-edge
// divider takes no layout width and paints Coss's current-color line,
// and that joined buttons keep their size while pressed.
func TestButtonGroupSeparatorsKeepLayoutAndPaintSeams(t *testing.T) {
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.ButtonGroup(mygoui.ButtonGroupOptions{Separators: true},
				mygoui.ButtonOptions{Label: "First", Variant: mygoui.ButtonSecondary, OnClick: func() {}},
				mygoui.ButtonOptions{Label: "Second", Variant: mygoui.ButtonSecondary, OnClick: func() {}},
				mygoui.ButtonOptions{Label: "Third", Variant: mygoui.ButtonSecondary, OnClick: func() {}},
			)
		})
	}, 480, 160)
	tt.Frame()
	first, ok := tt.Find("First")
	if !ok {
		t.Fatal("first segment missing")
	}
	second, ok := tt.Find("Second")
	if !ok {
		t.Fatal("second segment missing")
	}
	if gap := second.X - (first.X + first.W); gap < -0.5 || gap > 0.5 {
		t.Fatalf("separator took layout width: gap %v", gap)
	}
	y := int(second.Y + second.H/2)
	// A pixel far from the shared edge stays on the plain face; one near
	// it carries the seam's ink. The seam's 1 DIP box can straddle a pixel
	// edge, so match any clear departure from the face.
	img := tt.Image()
	face := colors.Secondary.Over(colors.Background)
	wantPixel(t, img, int(second.X)-4, y, face, "plain face")
	found := false
	for x := int(second.X) - 2; x <= int(second.X)+1; x++ {
		r, g, b := pixelAt(img, x, y)
		if absDiff(r, face.R) > 8 || absDiff(g, face.G) > 8 || absDiff(b, face.B) > 8 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("no seam near x=%v on the shared edge", second.X)
	}

	tt.Press(ui.Point{X: second.X + second.W/2, Y: second.Y + second.H/2}, 0)
	if tt.FrameRequested() {
		t.Fatal("a settled pressed group schedules animation frames")
	}
	wantPixel(t, tt.Image(), int(second.X)+1, y, colors.Secondary.Alpha(0.8).Over(colors.Background), "joined pressed face")
	tt.Release(ui.Point{X: second.X + second.W/2, Y: second.Y + second.H/2})
}

// TestButtonGroupRightToLeftRoundsStartAndPaintsSeam checks the group's
// direction-dependent corners and seam side.
func TestButtonGroupRightToLeftRoundsStartAndPaintsSeam(t *testing.T) {
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.ButtonGroup(mygoui.ButtonGroupOptions{Separators: true},
				mygoui.ButtonOptions{Label: "First", Variant: mygoui.ButtonSecondary, OnClick: func() {}},
				mygoui.ButtonOptions{Label: "Second", Variant: mygoui.ButtonSecondary, OnClick: func() {}},
				mygoui.ButtonOptions{Label: "Third", Variant: mygoui.ButtonSecondary, OnClick: func() {}},
			)
		})
	}, 480, 160)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	first, ok := tt.Find("First")
	if !ok {
		t.Fatal("first segment missing")
	}
	third, ok := tt.Find("Third")
	if !ok {
		t.Fatal("third segment missing")
	}
	second, ok := tt.Find("Second")
	if !ok {
		t.Fatal("second segment missing")
	}
	if first.X <= third.X {
		t.Fatalf("row did not lay out right to left: first=%v third=%v", first.X, third.X)
	}
	// The start segment is the right one: its start (right) corners round.
	wantPixel(t, tt.Image(), int(first.X)+1, int(first.Y)+1, colors.Secondary.Over(colors.Background), "RTL square end corner")
	wantPixel(t, tt.Image(), int(first.X+first.W)-2, int(first.Y)+1, colors.Background, "RTL rounded start corner")
	if gap := first.X - (second.X + second.W); gap < -0.5 || gap > 0.5 {
		t.Fatalf("RTL separator took layout width: gap %v", gap)
	}
	seam := false
	x, y := int(second.X+second.W), int(second.Y+second.H/2)
	img := tt.Image()
	face := colors.Secondary.Over(colors.Background)
	for sx := x - 1; sx <= x+2; sx++ {
		r, g, b := pixelAt(img, sx, y)
		if absDiff(r, face.R) > 8 || absDiff(g, face.G) > 8 || absDiff(b, face.B) > 8 {
			seam = true
			break
		}
	}
	if !seam {
		t.Fatalf("no RTL seam near x=%v", second.X+second.W)
	}
}

// TestTagSelectionFadesAndRemovalExits checks a tag fades to its selected
// face and a removed tag paints an inert exit copy that fades out.
func TestTagSelectionFadesAndRemovalExits(t *testing.T) {
	var colors theme.Palette
	state := &mygoui.TagGroupState{}
	removed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.TagGroup(mygoui.TagGroupOptions{
				Selection: mygoui.TagSelectMultiple, State: state,
				TagsFunc: func() []mygoui.TagOptions {
					tags := []mygoui.TagOptions{{Key: "keep", Label: "Keep"}}
					if !removed.Get() {
						tags = append(tags, mygoui.TagOptions{
							Key: "go", Label: "Go", Removable: true,
							OnRemove: func() { removed.Set(true) },
						})
					}
					return tags
				},
			}, nil)
		})
	}, 360, 160)
	tt.Frame()
	goRect, ok := tt.Find("Go")
	if !ok {
		t.Fatal("tag missing")
	}
	x, y := int(goRect.X)+5, int(goRect.Y+goRect.H/2)
	wantPixel(t, tt.Image(), x, y, colors.Default.Over(colors.Background), "tag rest face")

	if err := tt.Click("Go"); err != nil {
		t.Fatal(err)
	}
	// The selection transition starts from the face on screen.
	wantPixel(t, tt.Image(), x, y, colors.Default.Over(colors.Background), "tag face at transition start")
	tt.Advance(200 * time.Millisecond)
	wantPixelWith(t, tt.Image(), x, y,
		colors.AccentSoftHover.Over(colors.Background), "tag selected hover face")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(200 * time.Millisecond)
	wantPixelWith(t, tt.Image(), x, y,
		colors.AccentSoft.Over(colors.Background), "tag selected face")

	if err := tt.Click("Remove"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Go") {
		t.Fatal("removed tag still built")
	}
	// The exit copy paints the last frame in place, then fades out.
	if matchesPixel(tt.Image(), x, y, colors.Background) {
		t.Fatal("removed tag left without an exit copy")
	}
	tt.Advance(200 * time.Millisecond)
	if !matchesPixel(tt.Image(), x, y, colors.Background) {
		t.Fatal("the removal exit did not settle")
	}
}

// TestToggleButtonGroupSeparatorsPaintSeams checks the toggle group reaches
// Coss's shared-edge divider without taking layout width.
func TestToggleButtonGroupSeparatorsPaintSeams(t *testing.T) {
	var colors theme.Palette
	off := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.ToggleButtonGroup(mygoui.ToggleButtonGroupOptions{Separators: true},
				mygoui.ToggleButtonOptions{Label: "Left", Variant: mygoui.ToggleOutline, Selected: off},
				mygoui.ToggleButtonOptions{Label: "Right", Variant: mygoui.ToggleOutline, Selected: off},
			)
		})
	}, 360, 140)
	tt.Frame()
	left, ok := tt.Find("Left")
	if !ok {
		t.Fatal("left toggle missing")
	}
	right, ok := tt.Find("Right")
	if !ok {
		t.Fatal("right toggle missing")
	}
	if gap := right.X - (left.X + left.W); gap < -0.5 || gap > 0.5 {
		t.Fatalf("toggle separator took layout width: gap %v", gap)
	}
	y := int(right.Y + right.H/2)
	found := false
	img := tt.Image()
	for x := int(right.X) - 2; x <= int(right.X)+1; x++ {
		r, g, b := pixelAt(img, x, y)
		if absDiff(r, colors.Background.R) > 8 || absDiff(g, colors.Background.G) > 8 ||
			absDiff(b, colors.Background.B) > 8 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("no toggle seam near x=%v", right.X)
	}
}

// TestTagSelectionHonorsReducedMotion checks reduced motion settles the
// selection face at once.
func TestTagSelectionHonorsReducedMotion(t *testing.T) {
	var colors theme.Palette
	state := &mygoui.TagGroupState{}
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.TagGroup(mygoui.TagGroupOptions{
				Selection: mygoui.TagSelectMultiple, State: state,
			}, []mygoui.TagOptions{{Key: "go", Label: "Go"}})
		})
	}, 360, 160)
	tt.SetReduceMotion(true)
	tt.Frame()
	rect, ok := tt.Find("Go")
	if !ok {
		t.Fatal("tag missing")
	}
	x, y := int(rect.X)+5, int(rect.Y+rect.H/2)
	if err := tt.Click("Go"); err != nil {
		t.Fatal(err)
	}
	wantPixelWith(t, tt.Image(), x, y,
		colors.AccentSoftHover.Over(colors.Background), "reduced-motion selected face")
}

// TestCloseButtonShowsItsFaceAtOnce pins pointer feedback: hover paints the
// face in the first frame, as every control's does, and a press neither
// moves the button nor activates it before release.
func TestCloseButtonShowsItsFaceAtOnce(t *testing.T) {
	calls := 0
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.CloseButton(mygoui.CloseButtonOptions{Label: "Dismiss", OnClick: func() { calls++ }})
		})
	}, 200, 120)
	rect := findRect(t, tt, "Dismiss")
	x, y := rect.X+3, rect.Y+rect.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	if tt.FrameRequested() {
		t.Fatal("the hover face animates")
	}
	wantPixelWith(t, tt.Image(), int(x), int(y), colors.Accent.Over(colors.Background), "hovered close button")
	tt.Press(ui.Point{X: x, Y: y}, 0)
	if got := findRect(t, tt, "Dismiss"); got != rect || calls != 0 {
		t.Fatalf("pressed close button bounds=%+v calls=%d, want %+v and 0", got, calls, rect)
	}
	tt.Release(ui.Point{X: x, Y: y})
	if calls != 1 {
		t.Fatalf("close-button release activations = %d, want 1", calls)
	}
}

// iconInk returns the darkest channel sum in the trailing icon's box, the
// core of its glyph ink.
func iconInk(img *image.RGBA, r ui.Rect) int {
	min := 255 * 3
	for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
		for x := int(r.X+r.W) - 12; x < int(r.X+r.W); x++ {
			if x < 0 || y < 0 {
				continue
			}
			px := img.RGBAAt(x, y)
			sum := int(px.R) + int(px.G) + int(px.B)
			if sum < min {
				min = sum
			}
		}
	}
	return min
}

// TestLinkIconFadesOnHover checks the trailing icon fades from 60% to full
// opacity while the pointer is over the link.
func TestLinkIconFadesOnHover(t *testing.T) {
	var colors theme.Palette
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		colors = theme.Colors()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(colors.Background)).Children(func() {
			mygoui.Link(mygoui.LinkOptions{
				Label: "Docs", Icon: lucide.ArrowRight(), OnClick: func() {},
			})
		})
	}, 240, 120)
	tt.Frame()
	rect, ok := tt.Find("Docs")
	if !ok {
		t.Fatal("link missing")
	}
	rest := iconInk(tt.Image(), rect)
	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	start := iconInk(tt.Image(), rect)
	tt.Advance(200 * time.Millisecond)
	hovered := iconInk(tt.Image(), rect)
	if start <= hovered+12 || start > rest {
		t.Fatalf("icon ink did not start fading smoothly: rest %d, first frame %d, hovered %d", rest, start, hovered)
	}
	if hovered >= rest-12 {
		t.Fatalf("icon did not reach full opacity: rest %d, hovered %d", rest, hovered)
	}
}

// TestToggleButtonLoadingKeepsStateAndBlocksPress pins the pending contract:
// no flip, a busy mark, and the same box so nothing around it moves.
func TestToggleButtonLoadingKeepsStateAndBlocksPress(t *testing.T) {
	selected, loading := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Row().Style(s.Padding(20)).Children(func() {
			mygoui.ToggleButton(mygoui.ToggleButtonOptions{
				Label: "Bold", Selected: selected, LoadingFunc: loading.Get,
			})
		})
	}, 240, 120)
	rest := findRect(t, tt, "Bold")
	loading.Set(true)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if got := findRect(t, tt, "Bold"); got != rest {
		t.Fatalf("loading geometry = %+v, want %+v", got, rest)
	}
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if !selected.Get() {
		t.Fatal("a pending toggle flipped")
	}
	if a, _ := tt.AccessByRole(ui.RoleToggleButton, "Bold"); !a.Busy {
		t.Fatal("a pending toggle is not reported busy")
	}
	loading.Set(false)
	tt.Frame()
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() {
		t.Fatal("the toggle stayed blocked after loading cleared")
	}
}
