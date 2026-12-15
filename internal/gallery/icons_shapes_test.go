//go:build !js || !wasm

package gallery

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/egoist/mygo/ui"
)

func TestCachedCollectionSketch(t *testing.T) {
	isolateIcons(t)
	b := []byte(`{"prefix":"test","icons":{"home":{"body":"<path fill='currentColor' d='M0 0H16V16Z'/>"}}}`)
	snap, err := decodeSnapshot("test", b)
	if err != nil {
		t.Fatal(err)
	}
	c := snap.index
	d := c.shapeDigest()
	idx := iconmatch.NewDynamic(1, d)
	idx.Append([]int{0}, []iconmatch.Descriptor{c.describe(0)})
	for key, data := range map[string][]byte{"test": b, "shapes." + d: idx.Bytes()} {
		if err := cacheWrite(key, cacheBytes(data, time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	synctest.Test(t, func(t *testing.T) {
		tt := ui.NewTester(func() {
			v := &iconStudio{iconIndex: c, window: ui.Current(), panel: ui.NewSignal(drawIcons), state: &galleryState{iconID: ui.NewSignal("")}}
			v.setupShapes()
		}, 390, 844)
		defer tt.Close()
		for range 4 {
			synctest.Wait()
			tt.Frame()
		}
		var sets []localShapes
		cachedShapes(context.Background(), func(s localShapes) { sets = append(sets, s) })
		if len(sets) != 1 || sets[0].prefix != "test" || sets[0].ids[0] != "home" || sets[0].index.Skipped() != 0 {
			t.Fatal(sets)
		}
	})
}

func TestDynamicShapes(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		p := batchFixture("test", "empty")
		p.Icons["empty"] = iconData{Body: `<g/>`}
		for i := range 4001 {
			p.Icons[fmt.Sprintf("item-%d", i)] = iconData{Body: `<circle cx="8" cy="8" r="6"/>`}
		}
		index := p.index()
		mounted := ui.NewSignal(true)
		var v *iconStudio
		tt := ui.NewTester(func() {
			v = &iconStudio{iconIndex: index, window: ui.Current(), panel: ui.NewSignal(browseIcons), state: &galleryState{iconID: ui.NewSignal("")}}
			ui.Show(mounted.Get, v.setupShapes)
		}, 390, 844)
		defer tt.Close()
		frame := func() { synctest.Wait(); tt.Frame() }
		frame()
		if v.shapes.Peek().phase != shapeCold {
			t.Fatal("browsing started indexing")
		}
		last := len(index.ids) - 1
		v.state.iconID.Set(index.ids[last])
		frame()
		frame()
		frame()
		first := v.shapes.Peek()
		if first.phase != shapeIndexing || first.done == 0 || len(first.index.Similar(last, nil)) == 0 {
			t.Fatalf("inspector missed first batch: %+v", first)
		}
		committed := first.index.ReadyCount()
		v.pauseShapes()
		frame()
		paused := v.shapes.Peek()
		if paused.phase != shapePaused || paused.done != committed || paused.index.ReadyCount() != committed {
			t.Fatalf("stale batch committed: %+v", paused)
		}
		v.startShapes()
		if v.shapes.Peek().index != first.index {
			t.Fatal("resume discarded progress")
		}
		run := func(cached bool) {
			t.Helper()
			for range 512 {
				frame()
				st := v.shapes.Peek()
				if cached && st.phase == shapeIndexing {
					t.Fatal("cache hit rasterized again")
				}
				if st.phase == shapeReady {
					if st.done != len(index.ids) || st.index.Skipped() != 1 {
						t.Fatalf("incomplete index: %+v", st)
					}
					return
				}
				if st.phase == shapeFailed {
					t.Fatal(st.message)
				}
			}
			t.Fatal("index did not settle")
		}
		run(false)
		frame()
		mounted.Set(false)
		frame()
		mounted.Set(true)
		run(true)
		mounted.Set(false)
		frame()
		index.digest = "changed"
		mounted.Set(true)
		frame()
		frame()
		if v.shapes.Peek().phase != shapeIndexing {
			t.Fatal("snapshot change reused stale shapes")
		}
		mounted.Set(false)
		for range 4 {
			frame()
		}
		if v.shapes.Peek().phase != shapeCold || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatal("shape work survived collection unmount")
		}
	})
}

func TestLiveDrawingScope(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		p := &iconPack{Prefix: "test", Icons: map[string]iconData{}}
		for i := range 512 {
			p.Icons[fmt.Sprintf("item-%03d", i)] = iconData{Body: `<circle cx="8" cy="8" r="5"/>`}
		}
		c := p.index()
		var v *iconStudio
		var query *ui.Signal[string]
		tt := ui.NewTester(func() {
			query = ui.NewSignal("")
			v = &iconStudio{iconIndex: c, window: ui.Current(), state: &galleryState{iconID: ui.NewSignal(""), iconQuery: query}, panel: ui.NewSignal(drawIcons), edits: ui.NewSignal(0), stroke: ui.NewSignal(""), dynamic: map[string]iconPreview{}}
			v.results = ui.NewMemoFunc(func() iconResults { return c.filter(query.Get(), "", nil) }, nil)
			v.setupShapes()
			v.drawPanel()
		}, 390, 844)
		defer tt.Close()
		tt.Frame()
		pad, ok := tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("canvas missing before first batch")
		}
		tt.Press(pad.Center(), 0)
		tt.Release(pad.Center())
		for range 10 {
			synctest.Wait()
			tt.Frame()
			if _, ok := tt.Find("Match item-000"); ok {
				break
			}
		}
		st := v.shapes.Peek()
		if _, ok := tt.Find("Match item-000"); !ok || st.phase != shapeIndexing {
			t.Fatal("no partial results")
		}
		query.Set("item-111")
		tt.Frame()
		if _, ok := tt.Find("Match item-111"); !ok {
			t.Fatal("filtered match missing")
		}
		if _, ok := tt.Find("Match item-000"); ok {
			t.Fatal("match outside filter")
		}
		query.Set("")
		tt.Frame()
		if _, ok := tt.Find("Match item-000"); !ok || v.shapes.Peek().index != st.index {
			t.Fatal("filter discarded index")
		}
	})
}
