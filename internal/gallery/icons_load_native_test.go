//go:build !js || !wasm

package gallery

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygostack/query"
	"github.com/egoist/mygo/ui"
)

func TestIconHybridOfflineSearchSettles(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		old := remote.get
		defer func() { remote.get = old }()
		remote.get = func(context.Context, string, int) (webResponse, error) {
			return webResponse{status: 404}, nil
		}
		var g *galleryState
		tt := ui.NewTesterWith(func() {
			g = viewWithOptions(Options{Section: "Icons"}, nil, stackServicesOptions{memoryPrefs: true})
			g.stack.queries.SetOnline(false)
		}, 1280, 900, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		g.applyRoute(route{section: "Icons", scope: overview, query: "zzzzzzzzxx92777"})
		settleFrames(tt, 3)
		if !tt.HasText("Searching…") {
			t.Fatal("expected pending search during debounce")
		}
		tt.Advance(5 * time.Second)
		settleFrames(tt, 2)
		if tt.HasText("Searching…") || !tt.HasText("No icons found") || !tt.HasText(query.ErrOffline.Error()) {
			t.Fatal("offline search did not settle with an offline notice and empty results")
		}
	})
}

func TestIconLoadReconnectPreservesDraw(t *testing.T) {
	t.Run("failed refresh", func(t *testing.T) { reconnectDraw(t, webResponse{status: 404}) })
	t.Run("updated collection", func(t *testing.T) {
		reconnectDraw(t, webResponse{status: 200, body: []byte(`{"prefix":"tabler","icons":{
			"home":{"body":"<path fill='currentColor' d='M0 0H16V16Z'/>"},
			"new-icon":{"body":"<path fill='currentColor' d='M0 0H8V8Z'/>"}
		}}`)})
	})
}

func reconnectDraw(t *testing.T, response webResponse) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		pack := []byte(`{"prefix":"tabler","icons":{"home":{"body":"<path fill='currentColor' d='M0 0H16V16Z'/>"}}}`)
		if err := cacheWrite("tabler", cacheBytes(pack, time.Now().Add(-8*24*time.Hour))); err != nil {
			t.Fatal(err)
		}
		old := remote.get
		defer func() { remote.get = old }()
		release := make(chan struct{})
		remote.get = func(ctx context.Context, _ string, _ int) (webResponse, error) {
			select {
			case <-ctx.Done():
				return webResponse{}, ctx.Err()
			case <-release:
				return response, nil
			}
		}
		var g *galleryState
		tt := ui.NewTesterWith(func() {
			g = viewWithOptions(Options{Section: "Icons"}, nil, stackServicesOptions{memoryPrefs: true})
			g.stack.queries.SetOnline(false)
		}, 1280, 900, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		g.applyRoute(route{section: "Icons", scope: "tabler"})
		settleFrames(tt, 3)
		if err := tt.Click("Draw to Match"); err != nil {
			t.Fatal(err)
		}
		settleFrames(tt, 3)
		pad, ok := tt.Find("Drawing canvas")
		if !ok {
			t.Fatal("missing canvas")
		}
		tt.Press(pad.Center(), 0)
		tt.Release(pad.Center())
		tt.Frame()
		// Leave a committed stroke and a redo entry across the refresh.
		second := ui.Point{X: pad.Center().X + 40, Y: pad.Center().Y}
		tt.Press(second, 0)
		tt.Release(second)
		tt.Frame()
		if err := tt.Click("Undo stroke"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		checkStroke := func(stage string) {
			t.Helper()
			if _, ok := tt.Find("Drawing canvas"); !ok {
				t.Fatalf("canvas closed %s", stage)
			}
			if undo, ok := tt.AccessNamed("Undo stroke"); !ok || undo.Disabled {
				t.Fatalf("lost undo history %s", stage)
			}
			if redo, ok := tt.AccessNamed("Redo stroke"); !ok || redo.Disabled {
				t.Fatalf("lost redo history %s", stage)
			}
		}
		checkStroke("offline")
		g.stack.queries.SetOnline(true)
		settleFrames(tt, 2)
		checkStroke("during refresh")
		close(release)
		settleFrames(tt, 6)
		if response.status == 200 {
			if _, ok := tt.Find("new-icon"); !ok {
				t.Fatal("refreshed collection is missing the new icon")
			}
		} else if !tt.HasText("raw.githubusercontent.com: HTTP 404") {
			t.Fatal("missing refresh error")
		}
		checkStroke("after refresh")
		if _, ok := tt.Find("Match home"); !ok {
			t.Fatal("preserved stroke did not match the current collection")
		}
		if err := tt.Click("Undo stroke"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.Find("Match home"); ok {
			t.Fatal("undo did not clear the stroke")
		}
		if err := tt.Click("Redo stroke"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		checkStroke("after redo")
		if _, ok := tt.Find("Match home"); !ok {
			t.Fatal("redo did not restore the stroke")
		}
	})
}
