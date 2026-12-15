package gallery

import (
	"context"
	"errors"
	"testing"
	"time"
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
	old := &snapshot{}
	s := loadState{}.next(loadEvent{phase: reading, g: 1, key: "a"})
	s = s.next(loadEvent{phase: refreshing, g: 1, key: "a", data: old})
	s = s.next(loadEvent{phase: failed, g: 1, key: "a", err: errors.New("offline")})
	if s.phase != stale || s.data != old {
		t.Fatal(s)
	}
	s = s.next(loadEvent{phase: reading, g: 2, key: "b"})
	if late := s.next(loadEvent{phase: ready, g: 1, key: "a", data: old}); late != s {
		t.Fatal(late)
	}
	if cacheTTL("tabler") != 7*24*time.Hour {
		t.Fatal("incorrect expiry")
	}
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
