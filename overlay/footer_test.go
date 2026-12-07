package overlay

import (
	"fmt"
	"testing"
	"time"

	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/ui"
)

func TestModalAndBottomSheetUseFullBleedFooter(t *testing.T) {
	for _, kind := range []string{"modal", "bottomsheet"} {
		for _, width := range []int{360, 800} {
			t.Run(fmt.Sprintf("%s/%d", kind, width), func(t *testing.T) {
				open := ui.NewSignal(true)
				var panelEl ui.Element
				var pal theme.Palette
				tt := ui.NewTester(func() {
					theme.ApplyMode(false)
					pal = theme.Colors()
					footer := func() {
						mygoui.Button(mygoui.ButtonOptions{Label: "Cancel", Variant: mygoui.ButtonOutline, FullWidth: width < 640})
						mygoui.Button(mygoui.ButtonOptions{Label: "Save", FullWidth: width < 640})
					}
					if kind == "modal" {
						Modal(open, ModalOptions{Title: "Panel", Footer: footer, Ref: &panelEl})
					} else {
						BottomSheet(open, BottomSheetOptions{Title: "Panel", Footer: footer, Ref: &panelEl})
					}
				}, float32(width), 600)
				tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
				tt.Frame()
				tt.Frame()
				panel := panelEl.LayoutBounds()
				cancel, _ := tt.Find("Cancel")
				save, _ := tt.Find("Save")
				if width < 640 && save.Y+save.H > cancel.Y {
					t.Fatalf("compact footer did not stack primary above cancel: cancel=%+v save=%+v", cancel, save)
				}
				if width < 640 && (save.W != cancel.W || abs32(save.W-(panel.W-50)) > 1) {
					t.Fatalf("explicit full-width footer actions do not fill: panel=%+v save=%+v cancel=%+v", panel, save, cancel)
				}
				if width >= 640 && (save.Y != cancel.Y || save.X <= cancel.X) {
					t.Fatalf("desktop footer did not end-align actions: cancel=%+v save=%+v", cancel, save)
				}
				x, y := int(panel.X)+3, int(panel.Y+panel.H)-12
				got := tt.Image().RGBAAt(x, y)
				want := pal.MutedBackground.Alpha(0.72).Over(pal.Popover)
				if abs32(float32(got.R)-float32(want.R)) > 2 {
					t.Fatalf("footer does not reach panel edge at (%d,%d): %v, want %v", x, y, got, want)
				}
				img := tt.Image()
				for _, x := range []int{int(panel.X), int(panel.X+panel.W) - 1} {
					if got := img.RGBAAt(x, int(panel.Y+panel.H)-1); sameColor(got, want, 2) {
						t.Fatalf("footer face covers the rounded bottom corner: %v", got)
					}
				}
				if tt.FrameRequested() {
					t.Fatal("settled panel continues scheduling layout frames")
				}
			})
		}
	}
}

func TestShortPanelsKeepFooterActionsReachable(t *testing.T) {
	for _, kind := range []string{"modal", "bottomsheet", "dialog", "drawer", "sheet", "alert"} {
		t.Run(kind, func(t *testing.T) {
			open := ui.NewSignal(false)
			calls := 0
			var panelEl ui.Element
			tt := ui.NewTester(func() {
				theme.Apply()
				body := func() { ui.Text("Changes are not saved yet.") }
				footer := func() {
					mygoui.Button(mygoui.ButtonOptions{Label: "Cancel", OnClick: func() { calls++ }})
					mygoui.Button(mygoui.ButtonOptions{Label: "Save", OnClick: func() { calls++ }})
				}
				switch kind {
				case "modal":
					Modal(open, ModalOptions{Title: "Panel", Body: body, Footer: footer, PreventDismiss: true, HideClose: true, Ref: &panelEl})
				case "bottomsheet":
					BottomSheet(open, BottomSheetOptions{Title: "Panel", Body: body, Footer: footer, PreventDismiss: true, HideClose: true, Ref: &panelEl})
				case "dialog":
					Dialog(open, DialogOptions{Title: "Panel", Body: body, Footer: footer, PreventDismiss: true, HideClose: true, Ref: &panelEl})
				case "drawer":
					Drawer(open, DrawerOptions{Title: "Panel", Body: body, Footer: footer, PreventDismiss: true, Ref: &panelEl})
				case "sheet":
					Sheet(open, SheetOptions{Title: "Panel", Body: body, Footer: footer, PreventDismiss: true, HideClose: true, Ref: &panelEl})
				case "alert":
					AlertDialog(open, AlertDialogOptions{Title: "Panel", Body: body, CancelLabel: "Cancel", ActionLabel: "Save", OnAction: func() { calls++ }, Ref: &panelEl})
				}
			}, 360, 200)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 2})
			open.Set(true)
			tt.Advance(time.Second)
			for range 4 {
				tt.Frame()
			}
			panel := panelEl.LayoutBounds()
			if kind == "alert" {
				cancel, _ := tt.Find("Cancel")
				if cancel.H == 0 || cancel.Y < panel.Y || cancel.Y+cancel.H > panel.Y+panel.H {
					t.Fatalf("initially focused Cancel is not revealed: cancel=%+v panel=%+v", cancel, panel)
				}
			}
			for _, action := range []string{"Cancel", "Save"} {
				for range 8 {
					tt.Key(0, ui.KeyTab)
					if tt.Focused(action) {
						break
					}
				}
				r, ok := tt.Find(action)
				if !ok || !tt.Focused(action) || r.Y < panel.Y || r.Y+r.H > panel.Y+panel.H {
					t.Fatalf("focused %s remains clipped: focused=%v action=%+v panel=%+v", action, tt.Focused(action), r, panel)
				}
				// Cancel closes an alert; Save independently verifies its action below.
				if kind != "alert" || action == "Save" {
					tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				}
			}
			want := 2
			if kind == "alert" {
				want = 1
			}
			if calls != want {
				t.Fatalf("visible actions did not activate: %d, want %d", calls, want)
			}
		})
	}
}
