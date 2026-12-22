package headless

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestOverlayMotion(t *testing.T) {
	for _, kind := range []string{"dialog", "nonmodal", "alert", "drawer", "popover", "preview", "tooltip", "toast"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			var panel ui.Element
			var ctx *ui.Context
			var dismiss func()
			tt := ui.NewTester(func() {
				ctx = ui.Current()
				ui.Box().Style(s.Size(200), s.Background(s.RGB(0, 0, 0)))
				anchor := ui.Box().Style(s.Position(s.Absolute), s.Left(60), s.Top(90), s.Size(20))
				paint := func(el ui.Element) {
					panel = el.Style(s.Size(60), s.Background(s.RGB(255, 0, 0)))
					child := ui.Box().Style(s.Width(30), s.Height(60), s.Background(s.RGB(0, 255, 0)))
					// MyGo retires the direct children of attached layer roots
					// individually. Opt this content into the exit as well.
					if kind == "popover" || kind == "preview" || kind == "tooltip" {
						child.Style(FadeMotion().Attr())
					}
				}
				content := func(back, el ui.Element) { paint(el) }
				switch kind {
				case "dialog":
					Dialog(open).Portal(content)
				case "nonmodal":
					Dialog(open, DialogOptions{Modal: boolPtr(false)}).Portal(content)
				case "alert":
					AlertDialog(open).Portal(content)
				case "drawer":
					Drawer(open).Portal(func(back, el ui.Element) {
						back.Style(s.Justify(s.End))
						paint(el)
					})
				case "popover":
					Popover(open).Attach(anchor, paint)
				case "preview":
					PreviewCard(anchor, paint, PreviewCardOptions{Open: open})
				case "tooltip":
					Tooltip(anchor, "hint", paint, TooltipOptions{Open: open})
				case "toast":
					ToastViewport(func(v ui.Element) {
						v.Style(s.Position(s.Absolute), s.Top(30), s.Left(30))
					}, func(parts ToastParts) {
						paint(parts.Root)
						dismiss = parts.Dismiss
					})
				}
			}, 200, 200)
			defer tt.Close()
			if kind == "toast" {
				ctx.AddToast(ui.Toast{Title: "Toast", Timeout: -1})
			} else {
				open.Set(true)
			}
			tt.Frame()
			tt.Advance(48 * time.Millisecond)
			center := panel.LayoutBounds().Center()
			pixels := func() [2]uint8 {
				img := tt.Image()
				x, y := int(center.X), int(center.Y)
				return [2]uint8{img.RGBAAt(x+15, y).R, img.RGBAAt(x-15, y).G}
			}
			check := func(phase string, target uint8) {
				t.Helper()
				mid := pixels()
				tt.Advance(time.Second)
				end := pixels()
				for i, part := range []string{"panel", "content"} {
					if mid[i] == 0 || mid[i] == 255 || end[i] != target {
						t.Errorf("%s %s: %d -> %d, want an intermediate frame followed by %d", phase, part, mid[i], end[i], target)
					}
				}
			}
			check("entry", 255)
			if kind == "toast" {
				dismiss()
			} else {
				open.Set(false)
			}
			tt.Frame()
			tt.Advance(24 * time.Millisecond)
			check("exit", 0)
		})
	}
}

func TestDrawerMotionDismissal(t *testing.T) {
	open := ui.NewSignal(false)
	var reasons []ChangeReason
	var panel ui.Element
	tt := ui.NewTesterWith(func() {
		d := Drawer(open, DrawerOptions{OnOpenChange: func(_ bool, details *ChangeDetails) {
			reasons = append(reasons, details.Reason)
			if len(reasons) == 1 {
				details.Cancel()
			}
		}})
		d.Portal(func(back, el ui.Element) {
			back.Style(d.Dock(s.Center))
			panel = el.Style(s.Size(100))
		})
	}, 200, 200, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	open.Set(true)
	tt.Frame()
	if panel.Bounds() != panel.LayoutBounds() {
		t.Fatalf("reduced motion moved drawer to %v", panel.Bounds())
	}
	first := panel
	tt.ClickAt(ui.Point{X: 10, Y: 10})
	if !open.Peek() || panel != first || len(reasons) != 1 || reasons[0] != ReasonOutsidePress {
		t.Fatalf("refused outside press: open=%v reasons=%v", open.Peek(), reasons)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || len(reasons) != 2 || reasons[1] != ReasonEscapeKey {
		t.Fatalf("escape: open=%v reasons=%v", open.Peek(), reasons)
	}
	open.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	tt.ClickAt(panel.Bounds().Center())
	if !open.Peek() || panel == first || !panel.Valid() || len(reasons) != 2 {
		t.Fatalf("reopened panel: open=%v reasons=%v", open.Peek(), reasons)
	}
}

func TestDialogDisableMotion(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(120), s.Background(s.RGB(0, 0, 0)))
		Dialog(open).Portal(func(back, panel ui.Element) {
			back.Style(s.Background(s.RGB(255, 0, 0)))
			panel.Style(s.Size(60), s.Background(s.RGB(0, 255, 0)), ui.Animate(nil))
		})
	}, 120, 120)
	defer tt.Close()
	open.Set(true)
	tt.Frame()
	img := tt.Image()
	if img.RGBAAt(10, 10).R != 255 || img.RGBAAt(60, 60).G != 255 {
		t.Fatal("dialog or backdrop still entering")
	}
	open.Set(false)
	tt.Frame()
	img = tt.Image()
	if img.RGBAAt(10, 10).R != 0 || img.RGBAAt(60, 60).G != 0 {
		t.Fatal("dialog or backdrop still exiting")
	}
}
