package gallery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Cyenoch/mygoui/internal/gallery/iconsearch"
)

const indexSource = "https://cyenoch.github.io/mygoui-shapes/"

// Pin the two manifests together so a partial Pages deployment cannot mix snapshots.
const (
	sketchManifest   = "1480bfe8fd768714205934a2d54d4da144b02d42ec4d8319073143ac8b78dd2d"
	semanticManifest = "55326d922e2b5c1360ef79f3afdf0969b78b2061bf118d02944ecb2ab57970fa"
)

func (api *iconAPI) asset(ctx context.Context, path, digest string) ([]byte, error) {
	key := "asset." + digest
	valid := func(b []byte) bool { return len(b) > 0 && fmt.Sprintf("%x", sha256.Sum256(b)) == digest }
	if b, _, err := cached(key); err == nil && valid(b) {
		return b, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r, err := api.download(ctx, indexSource+path, 2<<20)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if !valid(r.body) {
		return nil, fmt.Errorf("%s: SHA-256 mismatch", path)
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := cacheWrite(key, cacheBytes(r.body, time.Now())); err != nil {
		return nil, fmt.Errorf("cache %s: %w", path, err)
	}
	return r.body, nil
}

type visualIndex struct {
	Version, K, TotalIcons, DescriptorBytes                int
	ModelFile, ModelSHA256, CentroidsFile, CentroidsSHA256 string
	Shards                                                 []struct {
		ID, Count, Bytes int
		File, SHA256     string
	}
	model   *iconsearch.Model
	centers []iconsearch.Vector
}

func loadVisual(ctx context.Context) (*visualIndex, error) {
	b, err := remote.asset(ctx, "v2/manifest.json", sketchManifest)
	if err != nil {
		return nil, err
	}
	v := new(visualIndex)
	if err = json.Unmarshal(b, v); err != nil {
		return nil, err
	}
	if v.Version != 2 || v.DescriptorBytes != 64 || v.K != len(v.Shards) || v.K < 12 {
		return nil, errors.New("invalid sketch manifest")
	}
	b, err = remote.asset(ctx, "v2/"+v.ModelFile, v.ModelSHA256)
	if err != nil {
		return nil, err
	}
	v.model, err = iconsearch.Decode(b)
	if err != nil {
		return nil, err
	}
	b, err = remote.asset(ctx, "v2/"+v.CentroidsFile, v.CentroidsSHA256)
	if err != nil {
		return nil, err
	}
	v.centers, err = iconsearch.DecodeCentroids(b)
	if err != nil || len(v.centers) != v.K {
		return nil, errors.New("invalid sketch centroids")
	}
	return v, nil
}

type semanticIndex struct {
	words    *iconsearch.Words
	concepts *iconsearch.Index
}

func loadSemantic(ctx context.Context) (*semanticIndex, error) {
	const base = "v1/semantic/"
	b, err := remote.asset(ctx, base+"manifest.json", semanticManifest)
	if err != nil {
		return nil, err
	}
	var manifest struct {
		Version int
		SHA256  map[string]string
	}
	if err = json.Unmarshal(b, &manifest); err != nil {
		return nil, err
	}
	if manifest.Version != 1 {
		return nil, errors.New("unsupported semantic index")
	}
	get := func(name string) ([]byte, error) { return remote.asset(ctx, base+name, manifest.SHA256[name]) }
	tokens, err := get("tokens.bin")
	if err != nil {
		return nil, err
	}
	words, err := iconsearch.DecodeWords(tokens)
	if err != nil {
		return nil, err
	}
	table, err := get("concepts-0.bin")
	if err != nil {
		return nil, err
	}
	postings, err := get("icons-0.bin")
	if err != nil {
		return nil, err
	}
	concepts, err := iconsearch.DecodeConcepts(table, postings)
	if err != nil {
		return nil, err
	}
	return &semanticIndex{words, concepts}, nil
}
