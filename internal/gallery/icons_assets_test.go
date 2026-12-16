package gallery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Cyenoch/mygostack/query"
)

func TestIconShardSubscribers(t *testing.T) {
	isolateAssetCache(t)
	synctest.Test(t, func(t *testing.T) {
		client := query.NewClient()
		defer client.Close()
		old := remote.get
		defer func() { remote.get = old }()
		requests := make(chan context.Context, 2)
		remote.get = func(ctx context.Context, _ string, _ int) (webResponse, error) {
			requests <- ctx
			<-ctx.Done()
			return webResponse{}, ctx.Err()
		}
		var cancel [2]context.CancelFunc
		errCh := make(chan error, 2)
		for i := range cancel {
			ctx, stop := context.WithCancel(t.Context())
			cancel[i] = stop
			go func() {
				_, err := ensureShard(ctx, client, "v2/a.bin", strings.Repeat("a", 64))
				errCh <- err
			}()
		}
		synctest.Wait()
		if len(requests) != 1 {
			t.Fatalf("shared shard made %d requests", len(requests))
		}
		flight := <-requests
		cancel[0]()
		synctest.Wait()
		if !errors.Is(<-errCh, context.Canceled) || flight.Err() != nil {
			t.Fatal("first cancellation affected the shared shard")
		}
		cancel[1]()
		synctest.Wait()
		if !errors.Is(<-errCh, context.Canceled) || flight.Err() != context.Canceled {
			t.Fatal("last waiter did not cancel the download")
		}
	})
}

func TestIconShardOfflineCache(t *testing.T) {
	isolateAssetCache(t)
	client := query.NewClient()
	defer client.Close()
	client.SetOnline(false)
	data := []byte("verified shard")
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	for _, body := range [][]byte{[]byte("wrong shard"), data} {
		if err := cacheWrite("asset."+digest, cacheBytes(body, time.Now())); err != nil {
			t.Fatal(err)
		}
		got, err := ensureShard(t.Context(), client, "v2/a.bin", digest)
		if string(body) != string(data) {
			if !errors.Is(err, query.ErrOffline) || got != nil {
				t.Fatalf("wrong digest accepted offline: %q, %v", got, err)
			}
		} else if err != nil || string(got) != string(data) {
			t.Fatalf("verified offline shard: %q, %v", got, err)
		}
	}
}

func TestSketchManifestBoundary(t *testing.T) {
	digest := strings.Repeat("a", 64)
	var shards []string
	for i := range 12 {
		shards = append(shards, fmt.Sprintf(`{"id":%d,"file":"shards/s%03d.aaaaaaaaaaaa.bin","sha256":"%s","count":1,"bytes":80}`, i, i, digest))
	}
	valid := fmt.Sprintf(`{"version":2,"descriptorBytes":64,"k":12,"totalIcons":12,"totalCollections":1,
		"modelFile":"sketch-model.aaaaaaaaaaaa.bin","modelSHA256":"%s",
		"centroidsFile":"centroids.aaaaaaaaaaaa.bin","centroidsSHA256":"%s","centroidsBytes":773,
		"shards":[%s]}`, digest, digest, strings.Join(shards, ","))
	var index visualIndex
	if err := index.decodeManifest([]byte(valid)); err != nil {
		t.Fatal(err)
	}
	for from, to := range map[string]string{
		"shards/s011.":    "shards/../s011.",
		"sketch-model.":   "https://example.org/sketch-model.",
		"centroids.":      "/centroids.",
		digest:            strings.ToUpper(digest),
		`"totalIcons":12`: `"totalIcons":13`,
		`"bytes":80`:      `"bytes":3000000`,
	} {
		if err := index.decodeManifest([]byte(strings.Replace(valid, from, to, 1))); err == nil {
			t.Errorf("accepted %s", to)
		}
	}
}

func TestSemanticManifestRefresh(t *testing.T) {
	isolateAssetCache(t)
	row := func(name string) []byte { return []byte("MGSE\x01" + name + "\x00\x7f" + strings.Repeat("\x00", 63)) }
	files := map[string][]byte{"tokens.bin": row("房子"), "concepts-0.bin": row("house"), "icons-0.bin": []byte("MGSP\x01\x01\x00test\x00\x01\x00\x00\x00\x00")}
	hashes := map[string]string{}
	for name, b := range files {
		hashes[name] = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	manifest := func() []byte {
		b, err := json.Marshal(map[string]any{"version": 1, "concepts": 1, "sha256": hashes})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	current := manifest()
	hashes["tokens.bin"] = strings.Repeat("a", 64)
	if err := cacheWrite("manifest.semantic", cacheBytes(manifest(), time.Now())); err != nil {
		t.Fatal(err)
	}
	requests := 0
	old := remote.get
	defer func() { remote.get = old }()
	remote.get = func(_ context.Context, url string, _ int) (webResponse, error) {
		name := strings.TrimPrefix(url, indexSource+"v1/semantic/")
		if requests == 0 && name == "tokens.bin" {
			requests++
			return webResponse{status: 404}, nil
		}
		if requests == 1 && name == "manifest.json" {
			requests++
			return webResponse{status: 200, body: current}, nil
		}
		if b, ok := files[name]; ok && requests == 2 {
			return webResponse{status: 200, body: b}, nil
		}
		return webResponse{}, fmt.Errorf("unexpected request %s", url)
	}
	for range 2 {
		client := query.NewClient()
		idx, err := loadSemantic(t.Context(), client)
		client.Close()
		if err != nil {
			t.Fatal(err)
		}
		if keys := idx.keys("房子", ""); len(keys) != 1 || keys[0] != "test:house" {
			t.Fatal(keys)
		}
		remote.get = func(context.Context, string, int) (webResponse, error) {
			return webResponse{}, errors.New("warm search used network")
		}
	}
}

func TestModelIntegrityAndCancellation(t *testing.T) {
	isolateAssetCache(t)
	valid := []byte("trained model")
	digest := fmt.Sprintf("%x", sha256.Sum256(valid))
	key := "asset." + digest
	if err := cacheWrite(key, cacheBytes([]byte("old model"), time.Now())); err != nil {
		t.Fatal(err)
	}
	api := iconAPI{get: func(context.Context, string, int) (webResponse, error) {
		return webResponse{status: 200, body: []byte("wrong model")}, nil
	}}
	if _, err := api.asset(t.Context(), "v2/model.bin", digest); err == nil {
		t.Fatal("accepted wrong model")
	}
	ctx, cancel := context.WithCancel(t.Context())
	api.get = func(context.Context, string, int) (webResponse, error) {
		cancel()
		return webResponse{status: 200, body: valid}, nil
	}
	if _, err := api.asset(ctx, "v2/model.bin", digest); err == nil {
		t.Fatal("accepted stale fetch")
	}
	calls := 0
	api.get = func(context.Context, string, int) (webResponse, error) {
		calls++
		return webResponse{status: 200, body: valid}, nil
	}
	for range 2 {
		if data, err := api.asset(t.Context(), "v2/model.bin", digest); err != nil || string(data) != string(valid) {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("got %d network requests after cancellation", calls)
	}
}
