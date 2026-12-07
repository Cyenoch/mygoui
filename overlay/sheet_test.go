package overlay

import (
	"testing"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDialogShowsCloseByDefault(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func(*ui.Signal[bool])
	}{
		{"dialog", func(open *ui.Signal[bool]) { Dialog(open, DialogOptions{Title: "Panel"}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				tc.build(open)
			}, 640, 480)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Close"); err != nil {
				t.Fatal(err)
			}
			if open.Peek() || !tt.Focused("Open") {
				t.Fatalf("close: open=%v opener focused=%v", open.Peek(), tt.Focused("Open"))
			}
		})
	}
}

func TestSheetAndDrawerReducedMotionAndDismissal(t *testing.T) {
	for _, drawer := range []bool{false, true} {
		name := "sheet"
		if drawer {
			name = "drawer"
		}
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(false)
			prevent := true
			dismissals := 0
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				if drawer {
					Drawer(open, DrawerOptions{Side: DrawerRight, Title: "Panel", ShowClose: true,
						PreventDismiss: prevent, OnDismiss: func() { dismissals++ }})
				} else {
					Sheet(open, SheetOptions{Title: "Panel",
						PreventDismiss: prevent, OnDismiss: func() { dismissals++ }})
				}
			}, 640, 480)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			first, ok := tt.Find("Panel")
			if !ok || tt.FrameRequested() {
				t.Fatal("reduced-motion surface did not open at rest")
			}
			tt.Advance(drawerMotionDuration)
			tt.Frame()
			settled, _ := tt.Find("Panel")
			if first != settled {
				t.Fatalf("reduced-motion surface moved: first=%+v settled=%+v", first, settled)
			}
			tt.Key(0, ui.KeyEscape)
			tt.ClickAt(ui.Point{X: 4, Y: 4})
			if !open.Peek() || dismissals != 0 {
				t.Fatalf("prevented dismissal: open=%v dismissals=%d", open.Peek(), dismissals)
			}
			if err := tt.Click("Close"); err != nil {
				t.Fatal(err)
			}
			if open.Peek() || dismissals != 1 || !tt.Focused("Open") || tt.FrameRequested() {
				t.Fatalf("explicit close: open=%v dismissals=%d focused=%v pending=%v",
					open.Peek(), dismissals, tt.Focused("Open"), tt.FrameRequested())
			}
		})
	}
}

func TestSheetGeometry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		width  int
		side   mygoui.Side
		inset  bool
		custom float32
		want   ui.Rect
	}{
		{"default", 640, mygoui.SideAuto, false, 0, ui.Rect{X: 192, Y: 0, W: 448, H: 480}},
		{"narrow", 360, mygoui.SideRight, false, 0, ui.Rect{X: 48, Y: 0, W: 312, H: 480}},
		{"custom", 640, mygoui.SideLeft, false, 240, ui.Rect{X: 0, Y: 0, W: 240, H: 480}},
		{"inset", 640, mygoui.SideRight, true, 0, ui.Rect{X: 176, Y: 16, W: 448, H: 448}},
		{"inset on narrow window", 360, mygoui.SideLeft, true, 0, ui.Rect{X: 0, Y: 0, W: 312, H: 480}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var panelEl ui.Element
			tt := ui.NewTester(func() {
				theme.Apply()
				Sheet(open, SheetOptions{Side: tc.side, Width: tc.custom, Inset: tc.inset, Ref: &panelEl})
			}, float32(tc.width), 480)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			tt.Frame()
			panel := panelEl.Bounds()
			if panel != tc.want {
				t.Fatalf("sheet geometry=%+v, want %+v", panel, tc.want)
			}
		})
	}
}

func TestSheetReopenDuringExit(t *testing.T) {
	skipInShort(t)
	open := ui.NewSignal(false)
	actions := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Button("Open").OnClick(func() { open.Set(true) })
		Sheet(open, SheetOptions{
			Title: "Panel",
			Body:  func() { ui.Button("Inside").OnClick(func() { actions++ }) },
		})
	}, 640, 480)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	motionSettle(tt, 2*dialogMotionDuration)
	settled, _ := tt.Find("Inside")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(dialogMotionDuration / 3)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	motionSettle(tt, 2*dialogMotionDuration)
	reopened, ok := tt.Find("Inside")
	if !ok || reopened != settled {
		t.Fatalf("reopened sheet did not settle: got=%+v want=%+v", reopened, settled)
	}
	if err := tt.Click("Inside"); err != nil {
		t.Fatal(err)
	}
	if actions != 1 || !open.Peek() {
		t.Fatalf("reopened sheet action=%d open=%v", actions, open.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused("Open") {
		t.Fatal("reopened sheet did not restore focus")
	}
}

func TestSheetDoesNotStrandScrimWhenDismissedDuringEntry(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(240, 240, 240))).Children(func() {
			ui.Button("Open").OnClick(func() { open.Set(true) })
			Sheet(open, SheetOptions{Title: "Panel"})
		})
	}, 640, 480)
	initial := tt.Image().RGBAAt(4, 400)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	motionSettle(tt, 2*dialogMotionDuration)
	if open.Peek() || tt.HasText("Panel") || !tt.Focused("Open") {
		t.Fatal("sheet did not dismiss during entry")
	}
	if after := tt.Image().RGBAAt(4, 400); after != initial {
		t.Fatalf("scrim remained after dismissal: before=%v after=%v", initial, after)
	}
}

func TestEdgeSurfacesSlideAndRetainInertExits(t *testing.T) {
	skipInShort(t)
	for _, tc := range []struct {
		name       string
		side       mygoui.Side
		drawerSide DrawerSide
		dx         float32
		dy         float32
	}{
		{"left", mygoui.SideLeft, DrawerLeft, -1, 0},
		{"right", mygoui.SideRight, DrawerRight, 1, 0},
		{"top", mygoui.SideTop, DrawerTop, 0, -1},
		{"bottom", mygoui.SideBottom, DrawerBottom, 0, 1},
	} {
		for _, drawer := range []bool{false, true} {
			name := "sheet"
			if drawer {
				name = "drawer"
			}
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				actions, dismissals := 0, 0
				duration := dialogMotionDuration
				if drawer {
					duration = drawerMotionDuration
				}
				tt := ui.NewTester(func() {
					theme.Apply()
					c := ui.Current()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(func() s.Color { return theme.ColorsFor(c).Background })).Children(func() {
						ui.Button("Open").OnClick(func() { open.Set(true) })
						marker := s.RGB(230, 30, 30)
						if drawer {
							marker = s.RGB(255, 0, 0)
						}
						body := func() {
							ui.Box().Style(s.Width(32), s.Height(24), s.Background(marker))
							ui.Button("Inside").OnClick(func() { actions++ })
						}
						if drawer {
							Drawer(open, DrawerOptions{Side: tc.drawerSide, Title: "Panel",
								OnDismiss: func() { dismissals++ }, Body: body})
						} else {
							Sheet(open, SheetOptions{Side: tc.side, Title: "Panel",
								OnDismiss: func() { dismissals++ }, Body: body})
						}
					})
				}, 640, 480)
				if err := tt.Click("Open"); err != nil {
					t.Fatal(err)
				}
				first, ok := tt.Find("Inside")
				if !ok {
					t.Fatal("sheet body is missing")
				}
				tt.Advance(duration / 2)
				tt.Frame()
				middle, _ := tt.Find("Inside")
				tt.Advance(duration)
				tt.Frame()
				settled, _ := tt.Find("Inside")
				distance := func(r ui.Rect) float32 {
					return (r.X-settled.X)*tc.dx + (r.Y-settled.Y)*tc.dy
				}
				if firstDistance, middleDistance := distance(first), distance(middle); firstDistance < 25 ||
					middleDistance <= 0 || middleDistance >= firstDistance {
					t.Fatalf("sheet did not slide into place: first=%+v middle=%+v settled=%+v", first, middle, settled)
				}
				painted := redMarkerBounds(tt.Image())
				if painted.W == 0 {
					t.Fatal("sheet marker is not painted")
				}
				tt.Key(0, ui.KeyEscape)
				if open.Peek() || dismissals != 1 || !tt.Focused("Open") {
					t.Fatalf("dismissal: open=%v dismissals=%d opener focused=%v", open.Peek(), dismissals, tt.Focused("Open"))
				}
				departing := redMarkerBounds(tt.Image())
				tt.ClickAt(ui.Point{X: settled.X + settled.W/2, Y: settled.Y + settled.H/2})
				if actions != 0 {
					t.Fatal("the departing snapshot accepted a click")
				}
				if !drawer {
					tt.Advance(duration / 4)
					departing = redMarkerBounds(tt.Image())
				}
				travel := (departing.X-painted.X)*tc.dx + (departing.Y-painted.Y)*tc.dy
				if departing.W == 0 || travel < 5 {
					t.Fatalf("exit snapshot did not move toward its edge: settled=%+v departing=%+v", painted, departing)
				}
				tt.Advance(duration)
				tt.Frame()
				if remaining := redMarkerBounds(tt.Image()); remaining.W != 0 {
					t.Fatalf("exit snapshot remained painted: %+v", remaining)
				}
			})
		}
	}
}

func TestFlushSheetHandsThePanelToItsBody(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Sheet(open, SheetOptions{
			Side: mygoui.SideLeft, Width: 240, Title: "Files", Flush: true,
			Body: func() { ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("Pane body") },
		})
	}, 640, 480)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	body, ok := tt.Find("Pane body")
	if !ok || body.X > theme.Hairline || body.Y > theme.Hairline || body.W < 240-2*theme.Hairline || body.H < 480-2*theme.Hairline {
		t.Fatalf("flush body = %+v (found %v), want the 240 by 480 panel inside its hairline", body, ok)
	}
	if _, ok := tt.Find("Close"); ok {
		t.Fatal("a flush sheet drew its own close button")
	}
	if a, ok := tt.AccessByRole(ui.RoleDialog, "Files"); !ok {
		t.Fatalf("the flush sheet lost its name: %+v", a)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("Escape did not dismiss the flush sheet")
	}
}

func TestSideSheetSlidesFromItsEdgeInRightToLeft(t *testing.T) {
	for _, tc := range []struct {
		name string
		side mygoui.Side
		// from is the screen direction the sheet arrives from: 1 is the right.
		from float32
	}{
		{"start", mygoui.SideLeft, 1},
		{"end", mygoui.SideRight, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Button("Open").OnClick(func() { open.Set(true) })
				Sheet(open, SheetOptions{Side: tc.side, Title: "Panel", Width: 240,
					Body: func() { ui.Button("Inside") }})
			}, 640, 480)
			tt.SetDirection(ui.RightToLeft)
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			first, _ := tt.Find("Inside")
			tt.Advance(2 * dialogMotionDuration)
			tt.Frame()
			settled, ok := tt.Find("Inside")
			if !ok {
				t.Fatal("sheet body is missing")
			}
			if onRight := settled.X > 320; onRight != (tc.from > 0) {
				t.Fatalf("sheet rests at %+v, want it on the edge its side names in this direction", settled)
			}
			if d := (first.X - settled.X) * tc.from; d < 25 {
				t.Fatalf("sheet entered from %v and rests at %v, want it to arrive from its own edge", first.X, settled.X)
			}
		})
	}
}
