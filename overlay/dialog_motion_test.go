package overlay

import (
	"image"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sameWithinPixel allows the one-pixel edge shift of a scaled marker that
// anti-aliasing leaves between two frames of the same animation state.
func sameWithinPixel(a, b ui.Rect) bool {
	near := func(x, y int) bool { return x-y <= 1 && y-x <= 1 }
	return near(int(a.X), int(b.X)) && near(int(a.Y), int(b.Y)) && near(int(a.W), int(b.W)) && near(int(a.H), int(b.H))
}

func dialogMotionMarker(tt *ui.Tester) ui.Rect {
	return redMarkerBounds(tt.Image())
}

// Solid markers contain filled 5x5 patches. ClearType fringes can have the
// same red-dominant color, including equal G/B, but are only thin glyph edges.
func redMarkerBounds(img *image.RGBA) ui.Rect {
	bounds := img.Bounds()
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := -1, -1
	red := func(x, y int) bool {
		pixel := img.RGBAAt(x, y)
		return int(pixel.R)-int(pixel.G) >= 20 && pixel.G == pixel.B
	}
	for y := bounds.Min.Y; y+4 < bounds.Max.Y; y++ {
	patches:
		for x := bounds.Min.X; x+4 < bounds.Max.X; x++ {
			if !red(x, y) {
				continue
			}
			for dy := range 5 {
				for dx := range 5 {
					if !red(x+dx, y+dy) {
						continue patches
					}
				}
			}
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x+4), max(maxY, y+4)
		}
	}
	if maxX < 0 {
		return ui.Rect{}
	}
	return ui.Rect{X: float32(minX), Y: float32(minY), W: float32(maxX - minX + 1), H: float32(maxY - minY + 1)}
}

func TestResponsiveDialogMotion(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		for _, tc := range []struct {
			name   string
			width  int
			mobile bool
		}{{"desktop", 800, false}, {"desktop breakpoint", 640, false}, {"mobile breakpoint", 639, true}, {"mobile", 320, true}} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				actions, dismissals := 0, 0
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(240, 240, 240))).Children(func() {
						ui.Button("Open").OnClick(func() { open.Set(true) })
						body := func() {
							ui.Box().Label("Marker").Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20)))
							ui.Button("Inside").OnClick(func() { actions++ })
						}
						if kind == "alert" {
							AlertDialog(open, AlertDialogOptions{
								Title: "Panel", Body: body, CancelLabel: "Cancel", Backdrop: ModalBackdropOpaque,
								OnCancel: func() { dismissals++ },
							})
						} else {
							Dialog(open, DialogOptions{
								Title: "Panel", Body: body, Backdrop: ModalBackdropOpaque,
								OnDismiss: func() { dismissals++ },
							})
						}
					})
				}, float32(tc.width), 480)
				unshaded := tt.Image().RGBAAt(4, 100)
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				first, ok := tt.Find("Marker")
				if !ok || !tt.FrameRequested() {
					t.Fatal("opening did not build an animating marker")
				}
				tt.Advance(dialogMotionDuration / 2)
				middle, _ := tt.Find("Marker")
				halfShade := tt.Image().RGBAAt(4, 100)
				motionSettle(tt, dialogMotionDuration)
				settled, _ := tt.Find("Marker")
				fullShade := tt.Image().RGBAAt(4, 100)
				if unshaded.R <= halfShade.R || halfShade.R <= fullShade.R {
					t.Fatalf("scrim did not fade in: clear=%v half=%v full=%v", unshaded, halfShade, fullShade)
				}
				if tc.mobile {
					if first.Y-settled.Y < 14 || middle.Y <= settled.Y || middle.Y >= first.Y {
						t.Fatalf("mobile entry did not translate from below: first=%+v middle=%+v settled=%+v", first, middle, settled)
					}
				} else if first.W >= middle.W || middle.W >= settled.W || abs32(first.W/settled.W-0.98) > 0.003 {
					t.Fatalf("desktop entry did not scale from 98%%: first=%+v middle=%+v settled=%+v", first, middle, settled)
				}
				painted := dialogMotionMarker(tt)
				if painted.W == 0 {
					t.Fatal("settled marker was not painted")
				}
				inside, _ := tt.Find("Inside")
				if kind == "alert" {
					if !tt.Focused("Cancel") {
						t.Fatal("alert did not focus Cancel")
					}
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.Key(0, ui.KeyEscape)
				}
				if open.Peek() || dismissals != 1 || !tt.Focused("Open") {
					t.Fatalf("dismissal: open=%v dismissals=%d opener focused=%v", open.Peek(), dismissals, tt.Focused("Open"))
				}
				tt.ClickAt(ui.Point{X: inside.X + inside.W/2, Y: inside.Y + inside.H/2})
				if actions != 0 {
					t.Fatal("departing snapshot accepted an action")
				}
				tt.Advance(dialogMotionDuration / 4)
				leaving := dialogMotionMarker(tt)
				exitShade := tt.Image().RGBAAt(4, 100)
				if exitShade.R <= fullShade.R || exitShade.R >= unshaded.R {
					t.Fatalf("scrim did not fade out: full=%v half=%v clear=%v", fullShade, exitShade, unshaded)
				}
				if tc.mobile {
					if leaving.W == 0 || leaving.Y <= painted.Y+3 {
						t.Fatalf("mobile exit did not move down: settled=%+v leaving=%+v", painted, leaving)
					}
				} else if leaving.W == 0 || leaving.W >= painted.W || leaving.X <= painted.X {
					t.Fatalf("desktop exit did not scale down: settled=%+v leaving=%+v", painted, leaving)
				}
				motionSettle(tt, dialogMotionDuration)
				if remaining := dialogMotionMarker(tt); remaining.W != 0 || tt.Image().RGBAAt(4, 100) != unshaded {
					t.Fatalf("departure left paint: marker=%+v background=%v", remaining, tt.Image().RGBAAt(4, 100))
				}
			})
		}
	}
}

func TestResponsiveDialogDismissDuringEntry(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		for _, width := range []int{320, 800} {
			name := "mobile"
			if width >= 640 {
				name = "desktop"
			}
			t.Run(kind+"/"+name, func(t *testing.T) {
				open := ui.NewSignal(false)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(240, 240, 240))).Children(func() {
						ui.Button("Open").OnClick(func() { open.Set(true) })
						body := func() { ui.Box().Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20))) }
						if kind == "alert" {
							AlertDialog(open, AlertDialogOptions{
								Title: "Panel", Body: body, CancelLabel: "Cancel", Backdrop: ModalBackdropOpaque,
							})
						} else {
							Dialog(open, DialogOptions{Title: "Panel", Body: body, Backdrop: ModalBackdropOpaque})
						}
					})
				}, float32(width), 480)
				clear := tt.Image().RGBAAt(4, 100)
				dismiss := func() {
					if kind == "alert" {
						tt.Key(0, ui.KeyEnter)
					} else {
						tt.Key(0, ui.KeyEscape)
					}
				}
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				motionSettle(tt, dialogMotionDuration)
				rest := dialogMotionMarker(tt)
				dismiss()
				motionSettle(tt, dialogMotionDuration)
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(dialogMotionDuration / 2)
				entering := dialogMotionMarker(tt)
				dismiss()
				atClose := dialogMotionMarker(tt)
				if !sameWithinPixel(entering, atClose) {
					t.Fatalf("dismissal jumped from the entry frame: entry=%+v close=%+v", entering, atClose)
				}
				tt.Advance(dialogMotionDuration / 4)
				leaving := dialogMotionMarker(tt)
				if width < 640 {
					if entering.Y <= rest.Y || leaving.Y <= entering.Y || leaving.Y > rest.Y+15 {
						t.Fatalf("interrupted mobile motion overshot: rest=%+v entering=%+v leaving=%+v", rest, entering, leaving)
					}
				} else if leaving.W == 0 || leaving.W > entering.W || leaving.W < rest.W-4 {
					t.Fatalf("interrupted desktop motion overshot: rest=%+v entering=%+v leaving=%+v", rest, entering, leaving)
				}
				motionSettle(tt, dialogMotionDuration)
				if open.Peek() || !tt.Focused("Open") || dialogMotionMarker(tt).W != 0 || tt.Image().RGBAAt(4, 100) != clear {
					t.Fatal("dismissal during entry left the dialog or scrim behind")
				}
			})
		}
	}
}

func TestResponsiveDialogDesktopExitScalesAroundPanel(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				body := func() { ui.Box().Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20))) }
				if kind == "alert" {
					AlertDialog(open, AlertDialogOptions{
						Title: "Panel", Body: body, CancelLabel: "Cancel", Backdrop: ModalBackdropOpaque,
					})
				} else {
					Dialog(open, DialogOptions{Title: "Panel", Body: body, Backdrop: ModalBackdropOpaque})
				}
			}, 800, 1200)
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			motionSettle(tt, dialogMotionDuration)
			panel, _ := tt.Find("Panel")
			rest := dialogMotionMarker(tt)
			if kind == "alert" {
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Advance(dialogMotionDuration/2 - 32*time.Millisecond)
			leaving := dialogMotionMarker(tt)
			if leaving.W == 0 || leaving.W >= rest.W {
				t.Fatalf("exit did not scale: rest=%+v leaving=%+v", rest, leaving)
			}
			centerY := panel.Y + panel.H/2
			wantY := centerY + (rest.Y-centerY)*0.99
			if abs32(leaving.Y-wantY) > 1.2 {
				t.Fatalf("exit scaled around the wrong origin: panel=%+v rest=%+v leaving=%+v want y=%v", panel, rest, leaving, wantY)
			}
		})
	}
}

func TestResponsiveDialogReopensAfterInterruptedEntry(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		for _, width := range []int{320, 800} {
			name := "mobile"
			if width >= 640 {
				name = "desktop"
			}
			t.Run(kind+"/"+name, func(t *testing.T) {
				open := ui.NewSignal(false)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Button("Open").OnClick(func() { open.Set(true) })
					body := func() { ui.Box().Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20))) }
					if kind == "alert" {
						AlertDialog(open, AlertDialogOptions{
							Title: "Panel", Body: body, CancelLabel: "Cancel", Backdrop: ModalBackdropOpaque,
						})
					} else {
						Dialog(open, DialogOptions{Title: "Panel", Body: body, Backdrop: ModalBackdropOpaque})
					}
				}, float32(width), 480)
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(dialogMotionDuration / 2)
				if kind == "alert" {
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.Key(0, ui.KeyEscape)
				}
				tt.Advance(dialogMotionDuration / 4)
				leaving := dialogMotionMarker(tt)
				if leaving.W == 0 {
					t.Fatalf("interrupted exit vanished: leaving=%+v", leaving)
				}
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				motionSettle(tt, 2*dialogMotionDuration)
				if !open.Peek() || !tt.HasText("Panel") || tt.Focused("Open") {
					t.Fatal("reopened dialog did not settle with focus inside")
				}
			})
		}
	}
}

func TestResponsiveDialogRecloseWhileReturning(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				body := func() { ui.Box().Label("Marker").Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20))) }
				if kind == "alert" {
					AlertDialog(open, AlertDialogOptions{
						Title: "Panel", Body: body, CancelLabel: "Cancel", Backdrop: ModalBackdropOpaque,
					})
				} else {
					Dialog(open, DialogOptions{Title: "Panel", Body: body, Backdrop: ModalBackdropOpaque})
				}
			}, 320, 480)
			dismiss := func() {
				if kind == "alert" {
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.Key(0, ui.KeyEscape)
				}
			}
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			motionSettle(tt, dialogMotionDuration)
			rest := dialogMotionMarker(tt)
			dismiss()
			tt.Advance(dialogMotionDuration / 4)
			leaving := dialogMotionMarker(tt)
			if leaving.W == 0 {
				t.Fatalf("exiting panel vanished early: leaving=%+v", leaving)
			}
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(dialogMotionDuration / 2)
			dismiss()
			if open.Peek() {
				t.Fatal("reclose did not close the reopened dialog")
			}
			if finalExit := dialogMotionMarker(tt); finalExit.W == 0 || finalExit.Y < rest.Y {
				t.Fatalf("reclose did not animate out: rest=%+v exiting=%+v", rest, finalExit)
			}
			motionSettle(tt, 2*dialogMotionDuration)
			if open.Peek() || tt.HasText("Panel") || dialogMotionMarker(tt).W != 0 || !tt.Focused("Open") {
				t.Fatal("reclosed dialog did not finish or restore focus")
			}
		})
	}
}

func TestResponsiveDialogExternalCloseAfterReopen(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		for _, delay := range []time.Duration{0, 20 * time.Millisecond, dialogMotionDuration / 4} {
			t.Run(kind+"/"+delay.String(), func(t *testing.T) {
				open := ui.NewSignal(false)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Button("Open").OnClick(func() { open.Set(true) })
					body := func() { ui.Box().Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20))) }
					if kind == "alert" {
						AlertDialog(open, AlertDialogOptions{
							Title: "Panel", Body: body, CancelLabel: "Cancel", Backdrop: ModalBackdropOpaque,
						})
					} else {
						Dialog(open, DialogOptions{Title: "Panel", Body: body, Backdrop: ModalBackdropOpaque})
					}
				}, 320, 480)
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				motionSettle(tt, dialogMotionDuration)
				open.Set(false)
				tt.Frame()
				tt.Advance(dialogMotionDuration / 4)
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				if delay > 0 {
					tt.Advance(delay)
				}
				open.Set(false)
				tt.Frame()
				if delay == 0 {
					motionSettle(tt, 2*dialogMotionDuration)
					if open.Peek() || dialogMotionMarker(tt).W != 0 || !tt.Focused("Open") {
						t.Fatalf("same-frame close left a panel or focus behind: panel=%+v", dialogMotionMarker(tt))
					}
					return
				}
				if open.Peek() {
					t.Fatal("external close did not clear open")
				}
				motionSettle(tt, 2*dialogMotionDuration)
				if open.Peek() || dialogMotionMarker(tt).W != 0 || !tt.Focused("Open") {
					t.Fatal("external close left the dialog or focus behind")
				}
			})
		}
	}
}

func TestResponsiveDialogDesktopRecloseWhileReturning(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				body := func() { ui.Box().Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20))) }
				if kind == "alert" {
					AlertDialog(open, AlertDialogOptions{
						Title: "Panel", Body: body, CancelLabel: "Cancel", Backdrop: ModalBackdropOpaque,
					})
				} else {
					Dialog(open, DialogOptions{Title: "Panel", Body: body, Backdrop: ModalBackdropOpaque})
				}
			}, 800, 480)
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			motionSettle(tt, dialogMotionDuration)
			open.Set(false)
			tt.Frame()
			tt.Advance(dialogMotionDuration / 4)
			leaving := dialogMotionMarker(tt)
			if leaving.W == 0 {
				t.Fatalf("exiting desktop dialog vanished early: leaving=%+v", leaving)
			}
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(dialogMotionDuration / 4)
			open.Set(false)
			tt.Frame()
			if open.Peek() {
				t.Fatal("reclose did not clear open")
			}
			motionSettle(tt, 2*dialogMotionDuration)
			if open.Peek() || dialogMotionMarker(tt).W != 0 || !tt.Focused("Open") {
				t.Fatal("reclosed dialog did not finish or restore focus")
			}
		})
	}
}

func TestResponsiveDialogReducedMotion(t *testing.T) {
	for _, kind := range []string{"dialog", "alert"} {
		for _, width := range []int{320, 800} {
			name := "mobile"
			if width >= 640 {
				name = "desktop"
			}
			t.Run(kind+"/"+name, func(t *testing.T) {
				open := ui.NewSignal(false)
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Button("Open").OnClick(func() { open.Set(true) })
					if kind == "alert" {
						AlertDialog(open, AlertDialogOptions{Title: "Panel", CancelLabel: "Cancel"})
					} else {
						Dialog(open, DialogOptions{Title: "Panel"})
					}
				}, float32(width), 480)
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				first := motionShot(tt)
				if tt.FrameRequested() {
					t.Fatal("reduced-motion arrival requested animation frames")
				}
				tt.Advance(dialogMotionDuration)
				if motionDiff(first, motionShot(tt), first.Bounds()) != 0 {
					t.Fatal("reduced-motion arrival moved")
				}
				if kind == "alert" {
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.Key(0, ui.KeyEscape)
				}
				closed := motionShot(tt)
				if open.Peek() || tt.FrameRequested() || !tt.Focused("Open") {
					t.Fatal("reduced-motion dismissal did not finish immediately")
				}
				tt.Advance(dialogMotionDuration)
				if motionDiff(closed, motionShot(tt), closed.Bounds()) != 0 {
					t.Fatal("reduced-motion departure kept painting")
				}
			})
		}
	}
}

func TestResponsiveDialogBackdropDuringEntry(t *testing.T) {
	for _, kind := range []string{"dialog", "alert"} {
		for _, width := range []int{320, 800} {
			name := "mobile"
			if width >= 640 {
				name = "desktop"
			}
			t.Run(kind+"/"+name, func(t *testing.T) {
				open := ui.NewSignal(false)
				openings, dismissals := 0, 0
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Button("Open").OnClick(func() { open.Set(true); openings++ })
					if kind == "alert" {
						AlertDialog(open, AlertDialogOptions{
							Title: "Panel", CancelLabel: "Cancel", OnCancel: func() { dismissals++ },
						})
					} else {
						Dialog(open, DialogOptions{Title: "Panel", OnDismiss: func() { dismissals++ }})
					}
				}, float32(width), 480)
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				tt.ClickAt(ui.Point{X: 1, Y: 1})
				if openings != 1 {
					t.Fatalf("backdrop leaked a press to the opener: openings=%d", openings)
				}
				if kind == "alert" {
					if !open.Peek() || dismissals != 0 || !tt.Focused("Cancel") {
						t.Fatalf("alert accepted backdrop dismissal: open=%v dismissals=%d", open.Peek(), dismissals)
					}
					tt.Key(0, ui.KeyEnter)
				}
				if open.Peek() || dismissals != 1 || !tt.Focused("Open") {
					t.Fatalf("dismissal: open=%v dismissals=%d opener focused=%v", open.Peek(), dismissals, tt.Focused("Open"))
				}
			})
		}
	}
}

func TestResponsiveDialogResizesAndReopensDuringExit(t *testing.T) {
	skipInShort(t)
	for _, kind := range []string{"dialog", "alert"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			clicked := 0
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				body := func() {
					ui.Box().Style(s.Width(200), s.Height(64), s.Background(s.RGB(240, 20, 20)))
					for range 30 {
						ui.Text("Scrollable row")
					}
					ui.Button("Inside").OnClick(func() { clicked++ })
				}
				if kind == "alert" {
					AlertDialog(open, AlertDialogOptions{Title: "Panel", Body: body, CancelLabel: "Cancel"})
				} else {
					Dialog(open, DialogOptions{Title: "Panel", Body: body})
				}
			}, 800, 480)
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(50 * time.Millisecond)
			tt.Resize(320, 480)
			motionSettle(tt, dialogMotionDuration)
			mobile, _ := tt.Find("Panel")
			if mobile.X != 0 || mobile.W != 320 || mobile.Y+mobile.H != 480 {
				t.Fatalf("resize to mobile lost placement: %+v", mobile)
			}
			tt.Resize(800, 480)
			motionSettle(tt, dialogMotionDuration)
			desktop, _ := tt.Find("Panel")
			if desktop.W != 512 || desktop.X != 144 {
				t.Fatalf("resize to desktop lost placement: %+v", desktop)
			}
			if kind == "alert" {
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Advance(dialogMotionDuration / 4)
			leaving := dialogMotionMarker(tt)
			if leaving.W == 0 {
				t.Fatalf("departing frame vanished early: leaving=%+v", leaving)
			}
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			motionSettle(tt, 2*dialogMotionDuration)
			reopened, _ := tt.Find("Panel")
			if reopened != desktop {
				t.Fatalf("reopened panel did not settle: got=%+v want=%+v", reopened, desktop)
			}
			tt.Scroll(ui.Point{X: reopened.X + 100, Y: reopened.Y + 100}, 0, 2000)
			tt.Frame()
			if err := tt.Click("Inside"); err != nil {
				t.Fatal(err)
			}
			if !open.Peek() || clicked != 1 {
				t.Fatalf("reopened interaction: open=%v clicks=%d", open.Peek(), clicked)
			}
			if kind == "alert" {
				if err := tt.Click("Cancel"); err != nil {
					t.Fatal(err)
				}
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Advance(dialogMotionDuration / 4)
			tt.Resize(320, 480)
			motionSettle(tt, 2*dialogMotionDuration)
			if open.Peek() || tt.HasText("Panel") || tt.FrameRequested() || !tt.Focused("Open") {
				t.Fatal("resize during exit left the dialog, its animation, or focus behind")
			}
		})
	}
}
