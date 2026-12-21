package gallery

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygostack/query"
	"github.com/egoist/mygo/ui"
)

func TestRemoteStatus(t *testing.T) {
	for _, status := range []int{400, 404, 429, 200} {
		calls := 0
		api := iconAPI{get: func(context.Context, string, int) (webResponse, error) {
			calls++
			return webResponse{status: status, retry: "300", body: []byte("<html>")}, nil
		}}
		if _, err := api.fetch(context.Background(), "tabler"); err == nil {
			t.Fatal("accepted", status)
		}
		if status == 429 {
			api.fetch(context.Background(), "tabler")
		}
		if calls != 1 {
			t.Fatal(status, calls)
		}
	}
}
func TestStaleCollection(t *testing.T) {
	isolateAssetCache(t)
	synctest.Test(t, func(t *testing.T) {
		body := []byte(`{"prefix":"tabler","icons":{"home":{"body":"<g/>"}}}`)
		if err := cacheWrite("tabler", cacheBytes(body, time.Now().Add(-7*24*time.Hour))); err != nil {
			t.Fatal(err)
		}
		old := remote.get
		defer func() { remote.get = old }()
		release := make(chan struct{})
		calls := 0
		remote.get = func(ctx context.Context, _ string, _ int) (webResponse, error) {
			calls++
			select {
			case <-release:
				return webResponse{status: 404}, nil
			case <-ctx.Done():
				return webResponse{}, ctx.Err()
			}
		}
		client := query.NewClient()
		defer client.Close()
		var state *ui.Memo[loadState]
		var scope *ui.Signal[string]
		tt := ui.NewTester(func() {
			scope = ui.NewSignal("tabler")
			ui.DynamicOn(scope.Get, func(key string) { state, _ = iconLoader(client, key) })
		}, 320, 240)
		defer tt.Close()
		synctest.Wait()
		tt.Frame()
		synctest.Wait()
		initial := state.Peek()
		if initial.phase != refreshing || initial.data.index.canonical("home") != "home" || calls != 1 {
			t.Fatalf("expired collection: %+v, %d requests", initial, calls)
		}
		close(release)
		synctest.Wait()
		tt.Frame()
		if st := state.Peek(); st.phase != stale || st.err == nil || st.data != initial.data || calls != 1 {
			t.Fatalf("failed refresh: %+v, %d requests", st, calls)
		}
		scope.Set("other")
		tt.Frame()
		if state.Peek().data != nil {
			t.Fatal("previous collection visible after navigation")
		}
		synctest.Wait()
		assertCleanDiagnostics(t, tt)
	})
}

func TestIconSeedLateCatalogRead(t *testing.T) {
	isolateAssetCache(t)
	synctest.Test(t, func(t *testing.T) {
		body := []byte(`{"tabler":{"name":"Old","total":1}}`)
		if err := cacheWrite(overview, cacheBytes(body, time.Now().Add(-25*time.Hour))); err != nil {
			t.Fatal(err)
		}
		old := remote.get
		defer func() { remote.get = old }()
		calls := 0
		remote.get = func(context.Context, string, int) (webResponse, error) {
			calls++
			return webResponse{status: 200, body: []byte(`{"tabler":{"name":"New","total":2}}`)}, nil
		}
		client := query.NewClient()
		defer client.Close()
		var state *ui.Memo[loadState]
		tt := ui.NewTester(func() { state, _ = iconLoader(client, overview) }, 320, 240)
		defer tt.Close()
		// The verified disk result is waiting in the window's Post queue.
		synctest.Wait()
		fresh, err := client.Ensure(t.Context(), catalogQuery, overview)
		if err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		synctest.Wait()
		if st := state.Peek(); st.phase != ready || st.data != fresh || st.data.directory["tabler"].Name != "New" || calls != 1 {
			t.Fatalf("late disk read displaced fresh catalog: %+v, %d requests", st, calls)
		}
		assertCleanDiagnostics(t, tt)
	})
}

func TestIconLoadOfflineDirectory(t *testing.T) {
	isolateAssetCache(t)
	synctest.Test(t, func(t *testing.T) {
		if err := cacheWrite("tabler", cacheBytes([]byte(`{"prefix":"tabler"}`), time.Now())); err != nil {
			t.Fatal(err)
		}
		client := query.NewClient()
		defer client.Close()
		client.SetOnline(false)
		var state *ui.Memo[loadState]
		tt := ui.NewTester(func() { state, _ = iconLoader(client, overview) }, 320, 240)
		defer tt.Close()
		synctest.Wait()
		tt.Frame()
		if st := state.Peek(); !errors.Is(st.err, query.ErrOffline) || st.data == nil || st.data.directory["tabler"].Name != "tabler" {
			t.Fatalf("offline catalog: %+v", st)
		}
		assertCleanDiagnostics(t, tt)
	})
}

func TestIconQueryRetryAfter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		oldGet, oldCooldown := remote.get, remote.cooldown
		defer func() { remote.get, remote.cooldown = oldGet, oldCooldown }()
		remote.cooldown = nil
		calls := 0
		remote.get = func(context.Context, string, int) (webResponse, error) {
			calls++
			return webResponse{status: 429, retry: "1"}, nil
		}
		client := query.NewClient()
		defer client.Close()
		start := time.Now()
		for _, q := range []string{"ice", "cream"} {
			if _, err := client.Ensure(t.Context(), onlineSearch, iconSearchKey{q, 128}); err == nil {
				t.Fatal("rate limit was not reported")
			}
		}
		if calls != 1 || time.Since(start) != 0 {
			t.Fatalf("rate limit caused %d requests over %v", calls, time.Since(start))
		}
	})
}

func TestCrossCollectionSearch(t *testing.T) {
	isolateAssetCache(t)
	api := iconAPI{get: func(_ context.Context, endpoint string, _ int) (webResponse, error) {
		switch endpoint {
		case apiBase + "search?query=ice+cream&limit=64":
			return webResponse{status: 200, body: []byte(`{"icons":["mdi:ice","mdi:ice","tabler:ice"]}`)}, nil
		case apiBase + "mdi.json?icons=ice,missing":
			return webResponse{status: 200, body: []byte(`{"prefix":"mdi","icons":{"ice":{"body":"<path fill='currentColor' d='M0 0H8V8Z'/>"}},"not_found":["missing"]}`)}, nil
		default:
			return webResponse{}, errors.New(endpoint)
		}
	}}
	ctx := context.Background()
	keys, err := api.search(ctx, "ice cream", 64)
	if err != nil || len(keys) != 2 || keys[0].String() != "mdi:ice" || keys[1].String() != "tabler:ice" {
		t.Fatal(keys, err)
	}
	drawings, err := api.partial(ctx, "mdi", []string{"ice", "missing"})
	if err != nil || len(drawings) != 1 || drawings["ice"].svg == nil {
		t.Fatal(drawings, err)
	}
}
func TestCollectionIdentity(t *testing.T) {
	for _, body := range []string{`{"prefix":`, `{"prefix":"other","icons":{"a":{"body":"<g/>"}}}`, `{"prefix":"test","icons":{"a":{"body":"<g/>"}},"aliases":{"loop":{"parent":"loop"}}}`, `{"prefix":"test","icons":{"a":{"body":"<g/>"}},"not_found":["b"]}`} {
		if _, err := decodeSnapshot("test", []byte(body)); err == nil {
			t.Fatal("accepted invalid snapshot", body)
		}
	}
}

func TestPreviewNotFound(t *testing.T) {
	isolateAssetCache(t)
	api := iconAPI{get: func(context.Context, string, int) (webResponse, error) {
		return webResponse{status: 200, body: []byte(`{"prefix":"mdi","icons":{},"not_found":["missing"]}`)}, nil
	}}
	got, err := api.partial(t.Context(), "mdi", []string{"missing"})
	if err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
}
