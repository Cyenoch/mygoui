package mygoui_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func badgeOffscreenImage(t *testing.T, withBadge bool) *image.RGBA {
	t.Helper()
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.ApplyMode(false)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(theme.Colors().Background)).Children(func() {
			ui.ScrollView().Style(s.Width(140), s.Height(100)).TrackScroll(scroll).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Height(260), s.NoShrink(true))
					body := func() {
						ui.Box().Style(s.Width(80), s.Height(40), s.Background(s.RGB(40, 100, 180)))
					}
					if withBadge {
						mygoui.BadgeAnchor(mygoui.BadgeAnchorOptions{
							Badge: mygoui.BadgeOptions{Label: "Floating"},
						}, body)
					} else {
						ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Start)).Children(body)
					}
					ui.Box().Style(s.Height(300), s.NoShrink(true))
				})
			})
		})
	}, 220, 180)
	tt.SetReduceMotion(true)
	scroll.ScrollTo(0, 120)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if scroll.Y() != 120 {
		t.Fatalf("viewport did not scroll to the requested offset: y=%v maxY=%v", scroll.Y(), scroll.MaxY())
	}
	return tt.Image()
}

func TestBadgeAnchorClipsWhenScrolledOffscreen(t *testing.T) {
	plain, badged := badgeOffscreenImage(t, false), badgeOffscreenImage(t, true)
	if !bytes.Equal(plain.Pix, badged.Pix) {
		t.Fatal("an offscreen badge painted outside its scrolling viewport")
	}
}

func TestBadgeAnchorProtrudesAndKeepsContentClickable(t *testing.T) {
	placements := []struct {
		name      string
		placement mygoui.BadgePlacement
		right     bool
		bottom    bool
	}{
		{"top right", mygoui.BadgeTopRight, true, false},
		{"top left", mygoui.BadgeTopLeft, false, false},
		{"bottom right", mygoui.BadgeBottomRight, true, true},
		{"bottom left", mygoui.BadgeBottomLeft, false, true},
	}
	for _, placement := range placements {
		t.Run(placement.name, func(t *testing.T) {
			calls := 0
			background := s.RGB(255, 255, 255)
			tt := ui.NewTester(func() {
				theme.ApplyMode(false)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(30), s.Background(background)).Children(func() {
					mygoui.BadgeAnchor(mygoui.BadgeAnchorOptions{
						Placement: placement.placement,
						Badge:     mygoui.BadgeOptions{Label: "New", Icon: lucide.CircleCheck()},
					}, func() {
						ui.ButtonBase().Style(s.Width(80), s.Height(40), s.Background(s.RGB(40, 100, 180))).
							Label("Anchor").OnClick(func() { calls++ })
					})
				})
			}, 220, 150)
			anchor, ok := tt.Find("Anchor")
			if !ok {
				t.Fatal("anchor is missing")
			}
			badge, ok := tt.Find("New")
			if !ok {
				t.Fatal("badge is missing")
			}
			if placement.right && badge.X+badge.W <= anchor.X+anchor.W ||
				!placement.right && badge.X >= anchor.X ||
				placement.bottom && badge.Y+badge.H <= anchor.Y+anchor.H ||
				!placement.bottom && badge.Y >= anchor.Y {
				t.Fatalf("badge does not protrude from anchor: anchor=%+v badge=%+v", anchor, badge)
			}
			x := max(anchor.X+4, min(badge.X+badge.W/2, anchor.X+anchor.W-4))
			y := anchor.Y - 2
			if placement.bottom {
				y = anchor.Y + anchor.H + 1
			}
			pixel := tt.Image().RGBAAt(int(x), int(y))
			if pixel.R == background.R && pixel.G == background.G && pixel.B == background.B {
				t.Fatalf("badge protrusion did not paint at (%v, %v)", x, y)
			}

			// Both the icon and the text overlap the anchor and must pass input through.
			y = badge.Y + badge.H/2
			tt.ClickAt(ui.Point{X: badge.X + 10, Y: y})
			tt.ClickAt(ui.Point{X: badge.X + badge.W - 7, Y: y})
			if calls != 2 || !tt.Focused("Anchor") {
				t.Fatalf("click through badge: calls=%d focused=%v", calls, tt.Focused("Anchor"))
			}
		})
	}
}
