package gallery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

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
	api := iconAPI{get: func(_ context.Context, url string, _ int) (webResponse, error) {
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
	}}
	for range 2 {
		idx, err := api.loadSemantic(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if keys := idx.keys("房子", ""); len(keys) != 1 || keys[0] != "test:house" {
			t.Fatal(keys)
		}
		api.get = func(context.Context, string, int) (webResponse, error) {
			t.Fatal("warm search used network")
			return webResponse{}, nil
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
