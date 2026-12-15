//go:build !js || !wasm

package gallery

import (
	"fmt"
	"testing"
	"testing/synctest"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/egoist/mygo/ui"
)

func TestDynamicShapes(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		p := batchFixture("test", "empty")
		p.Icons["empty"] = iconData{Body: `<g/>`}
		for i := range 4001 {
			p.Icons[fmt.Sprintf("item-%d", i)] = iconData{Body: `<circle cx="8" cy="8" r="6"/>`}
		}
		index := p.index()
		ids := append([]string{"empty"}, index.ids[300:370]...)
		var mounted *ui.Signal[bool]
		var v *iconStudio
		var filter *ui.Signal[[]string]
		tt := ui.NewTester(func() {
			filter = ui.NewSignalFunc(index.ids, nil)
			v = &iconStudio{iconIndex: index, window: ui.Current(), panel: ui.NewSignal(browseIcons), state: &galleryState{iconID: ui.NewSignal("item-1")}, results: ui.NewMemoFunc(func() iconResults { return iconResults{ids: filter.Get()} }, nil)}
			mounted = ui.NewSignal(true)
			ui.Show(mounted.Get, v.setupShapes)
		}, 390, 844)
		defer tt.Close()
		frame := func() { synctest.Wait(); tt.Frame() }
		frame()
		if v.shapes.Peek().phase != shapeCold {
			t.Fatal("browsing started indexing")
		}
		v.panel.Set(drawIcons)
		frame()
		if v.shapes.Peek().phase != shapeTooLarge {
			t.Fatal("oversized collection was truncated")
		}
		filter.Set(ids)
		frame()
		frame()
		v.panel.Set(browseIcons)
		frame()
		frame()
		if v.shapes.Peek().phase != shapeCold || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("did not cancel")
		}
		run := func(wantRaster bool) {
			t.Helper()
			raster := false
			for range 256 {
				frame()
				st := v.shapes.Peek()
				switch st.phase {
				case shapeRasterizing:
					raster = true
				case shapeReady:
					if raster != wantRaster || st.skipped != 1 {
						t.Fatalf("raster %v, skipped %d", raster, st.skipped)
					}
					d, err := p.draw(ids[1])
					if err != nil {
						t.Fatal(err)
					}
					img := iconmatch.Alpha(d.svg.Image(96, 96, nil))
					hits := st.index.Match(&img, nil)
					if len(hits) == 0 || st.ids[hits[0]] != ids[1] {
						t.Fatal(hits)
					}
					return
				case shapeFailed:
					t.Fatal(st.message)
				}
			}
			t.Fatal("indexing did not settle")
		}
		v.panel.Set(drawIcons)
		run(true)
		v.panel.Set(browseIcons)
		frame()
		v.panel.Set(drawIcons)
		run(false)
		index.digest = "changed"
		v.panel.Set(browseIcons)
		frame()
		v.panel.Set(drawIcons)
		run(true)
		ids = ids[:len(ids)-1]
		filter.Set(ids)
		run(true)
		filter.Set(index.ids[:4000])
		frame()
		mounted.Set(false)
		for range 4 {
			frame()
		}
		if v.shapes.Peek().phase != shapeCold || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("shape work survived collection unmount")
		}
	})
}
