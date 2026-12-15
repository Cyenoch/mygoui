//go:build !js || !wasm

package gallery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
)

func isolateIcons(t *testing.T) {
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "AppData", "LocalAppData"} {
		t.Setenv(k, t.TempDir())
	}
}

func isolateAssetCache(t *testing.T) { isolateIcons(t) }

func TestSearchWithoutWritableCache(t *testing.T) {
	isolateIcons(t)
	path, err := cachePath(overview)
	if err != nil {
		t.Fatal(err)
	}
	// A file in place of the cache directory blocks writes even when running as root.
	dir := filepath.Dir(path)
	if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(dir, nil, 0600); err != nil {
		t.Fatal(err)
	}
	data := []byte(`{"prefix":"test","icons":{"home":{"body":"<path fill='currentColor' d='M0 0H16V16Z'/>"}}}`)
	api := iconAPI{get: func(context.Context, string, int) (webResponse, error) {
		return webResponse{status: 200, body: data}, nil
	}}
	if got, err := api.asset(t.Context(), "v1/semantic/tokens.bin", fmt.Sprintf("%x", sha256.Sum256(data))); err != nil || !bytes.Equal(got, data) {
		t.Errorf("verified asset: %v, %v", got, err)
	}
	if got, err := api.partial(t.Context(), "test", []string{"home"}); err != nil || got["home"].svg == nil {
		t.Errorf("preview: %v, %v", got, err)
	}
}
func TestIconCacheEviction(t *testing.T) {
	isolateIcons(t)
	data := []byte(`{"prefix":"test"}`)
	stamp := time.Now().Add(-8 * 24 * time.Hour)
	if err := cacheWrite("test", cacheBytes(data, stamp)); err != nil {
		t.Fatal(err)
	}
	if b, got, err := cached("test"); err != nil || !got.Equal(stamp) || !bytes.Equal(data, b) {
		t.Fatal(got, err)
	}
	old, _ := cachePath("test")
	if err := os.Truncate(old, cacheBudget); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(filepath.Dir(old), "icons-v2.json")
	if err := os.WriteFile(other, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := cacheWrite("new", cacheBytes(data, time.Now())); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("expected least recently used item to be removed", err)
	}
	if b, err := os.ReadFile(other); err != nil || !bytes.Equal(data, b) {
		t.Fatal("removed unrelated data", err)
	}
	path, _ := cachePath("new")
	if err := os.Truncate(path, 20); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cached("new"); err == nil {
		t.Fatal("accepted truncated cache")
	}
}
func TestIconCollectionNavigation(t *testing.T) {
	isolateIcons(t)
	dir := []byte(`{"tabler":{"name":"Tabler","total":1}}`)
	pack := []byte(`{"prefix":"tabler","icons":{"home":{"body":"<path fill='currentColor' d='M0 0H16V16Z'/>"}}}`)
	for key, b := range map[string][]byte{overview: dir, "tabler": pack} {
		if err := cacheWrite(key, cacheBytes(b, time.Now())); err != nil {
			t.Fatal(err)
		}
	}
	old := remote.get
	defer func() { remote.get = old }()
	remote.get = func(context.Context, string, int) (webResponse, error) { return webResponse{}, errors.New("offline") }
	synctest.Test(t, func(t *testing.T) {
		hash := "#/icons"
		var pop func()
		h := &browserHistory{read: func() string { return hash }, write: func(s string, b bool) { hash = s }, listen: func(fn func()) { pop = fn }}
		tt := ui.NewTesterWith(func() { viewWith(Options{}, h) }, 390, 844, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		click := func(label string) {
			t.Helper()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			for range 5 {
				tt.Advance(time.Millisecond * 20)
				synctest.Wait()
				tt.Frame()
			}
		}
		click("All Collections")
		click("Favorite tabler")
		if hash != "#/icons/collections/" {
			t.Fatal(hash)
		}
		click("Tabler")
		click("home")
		if hash != "#/icons/collections/tabler/home" {
			t.Fatal(hash)
		}
		if _, ok := tt.Find("Copy ui.MustParseSVG(...)"); !ok {
			t.Fatal("dynamic inspector missing")
		}
		hash = "#/icons/collections/tabler/nonexistent"
		pop()
		tt.Frame()
		click("Copy ID")
		data, err := readIcons()
		if err != nil {
			t.Fatal(err)
		}
		lib, err := desktopIcons.upgrade(data)
		if err != nil || len(lib.Recent) != 1 || lib.Recent[0] != "tabler:home" {
			t.Fatal(lib.Recent, err)
		}
	})
}
