package gallery

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInspectorDesign(t *testing.T) {
	for _, width := range []float32{320, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := ui.NewTesterWith(func() { ViewWith(Options{Page: "HeadlessInspector"}) }, width, 900, ui.TesterOptions{ReduceMotion: true})
			defer func() { tt.Close(); assertCleanDiagnostics(t, tt) }()
			tt.Frame()

			node := func(name string) ui.AccessInfo {
				t.Helper()
				n, ok := tt.AccessNamed(name)
				if !ok || n.Bounds.W <= 0 || n.Bounds.H <= 0 || n.Bounds.X < 0 || n.Bounds.X+n.Bounds.W > width {
					t.Fatalf("%s out of view: %+v", name, n.Bounds)
				}
				return n
			}
			click := func(name string) {
				t.Helper()
				if err := tt.Click(name); err != nil {
					t.Fatal(err)
				}
			}

			canvas := node("Icon canvas").Bounds
			divider := "Inspector divider"
			if width == 320 {
				divider = "Divider"
			}
			from := node(divider).Bounds.Center()
			to := from
			if width == 320 {
				to.Y -= 24
			} else {
				to.X -= 24
			}
			tt.Drag(from, to)
			resized := node("Icon canvas").Bounds
			if resized.W >= canvas.W && resized.H >= canvas.H {
				t.Fatalf("divider drag: %v -> %v", canvas, resized)
			}

			click("Pine")
			center := resized.Center()
			// This corner lies inside the rounded square and outside the circle.
			pixel := func(dx, dy int) color.RGBA { return tt.Image().RGBAAt(int(center.X)+dx, int(center.Y)+dy) }
			pine := color.RGBA{0x10, 0x82, 0x73, 255}
			if node("Hex").Value != "#108273" || pixel(-44, -44) != pine {
				t.Fatal("fill did not reach both the editor and the icon")
			}
			handle := node("Adjust Corner radius").Bounds.Center()
			tt.Drag(handle, ui.Point{X: handle.X + 100, Y: handle.Y})
			radius := node("Corner radius").Value
			if radius != "56" || pixel(-44, -44) == pine {
				t.Fatalf("scrub did not round the icon: %s", radius)
			}

			click("Properties")
			expanded := node("Icon canvas").Bounds
			if expanded.W <= resized.W && expanded.H <= resized.H {
				t.Fatal("canvas did not expand")
			}
			click("Properties")
			if node("Icon canvas").Bounds != resized || node("Hex").Value != "#108273" || node("Corner radius").Value != radius {
				t.Fatal("panel lost size or edits")
			}

			if err := tt.Focus("Icon canvas"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEqual)
			if node("Icon canvas").Value != "125%" {
				t.Fatal("zoom failed")
			}
			if pixel(-60, 0) != pine {
				t.Fatal("zoom did not enlarge the icon")
			}
			tt.Drag(center, ui.Point{X: center.X + 30, Y: center.Y})
			if pixel(-60, 0) == pine {
				t.Fatal("pan did not move the icon")
			}
			click("Zoom tools")
			click("50%")
			click("Done")
			if err := tt.Focus("Icon canvas"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyMinus)
			if node("Icon canvas").Value != "50%" {
				t.Fatal("zoom out exceeded minimum")
			}
			click("Zoom tools")
			click("200%")
			click("Done")
			if node("Icon canvas").Value != "200%" {
				t.Fatal("floating zoom control did not update canvas")
			}
			click("Reset zoom")
			if node("Icon canvas").Value != "100%" {
				t.Fatal("zoom reset failed")
			}

		})
	}
}
