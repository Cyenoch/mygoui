package gallery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/Cyenoch/mygostack/query"
	"github.com/Cyenoch/mygoui/internal/gallery/iconsearch"
)

const indexSource = "https://cyenoch.github.io/mygoui-shapes/"

const (
	sketchManifest   = "manifest.v2"
	semanticManifest = "manifest.semantic"
	maxShard         = 2 << 20
)

var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
var changedIndex = errors.New("index snapshot changed")

// A forced refresh follows a missing or replaced asset. Never fall back to the
// snapshot we just failed to read, even when it is within its normal TTL.
func (api *iconAPI) manifest(ctx context.Context, key string, force bool, decode func([]byte) error) error {
	path := "v2/manifest.json"
	if key == semanticManifest {
		path = "v1/semantic/manifest.json"
	}
	var stale bool
	if !force {
		b, stamp, err := cached(key)
		if err == nil && len(b) > 0 && len(b) <= maxDirectory && decode(b) == nil {
			if time.Since(stamp) < 24*time.Hour {
				return ctx.Err()
			}
			stale = true
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r, err := api.request(ctx, indexSource+path, maxDirectory)
	if err != nil {
		if stale && (r.status == 0 || r.status >= 500) {
			return ctx.Err()
		}
		return err
	}
	if err = decode(r.body); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return cacheDownload(ctx, key, r.body)
}

type shardKey struct{ Path, Digest string }

var shardDef = query.Define(query.Spec[shardKey, []byte]{
	Name: "icons.shard", StaleTime: 24 * time.Hour, GCTime: 15 * time.Second, Retry: query.NoRetry(),
	Fetch: func(ctx context.Context, key shardKey) ([]byte, error) {
		return remote.asset(ctx, key.Path, key.Digest)
	},
})

func verifiedShard(b []byte, digest string) bool {
	return len(b) > 0 && fmt.Sprintf("%x", sha256.Sum256(b)) == digest
}

func cachedShard(digest string) []byte {
	b, _, err := cached("asset." + digest)
	if err != nil || !verifiedShard(b, digest) {
		return nil
	}
	return b
}

// Callers borrow immutable bytes. Each probe owns its own scan and ranking scratch.
func ensureShard(ctx context.Context, client *query.Client, path, digest string) ([]byte, error) {
	b, err := client.Ensure(ctx, shardDef, shardKey{path, digest})
	// Offline misses skip Fetch entirely, including the persistent cache read.
	if errors.Is(err, query.ErrOffline) {
		if disk := cachedShard(digest); disk != nil {
			return disk, ctx.Err()
		}
	}
	return b, err
}

func (api *iconAPI) asset(ctx context.Context, path, digest string) ([]byte, error) {
	if b := cachedShard(digest); b != nil {
		return b, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	limit := maxShard
	if path == "v1/semantic/icons-0.bin" {
		limit = 4 << 20
	}
	r, err := api.download(ctx, indexSource+path, limit)
	if r.status == 404 {
		return nil, fmt.Errorf("%s: HTTP 404: %w", path, changedIndex)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if !verifiedShard(r.body, digest) {
		return nil, fmt.Errorf("%s: SHA-256 mismatch: %w", path, changedIndex)
	}
	if err := cacheDownload(ctx, "asset."+digest, r.body); err != nil {
		return nil, err
	}
	return r.body, nil
}

type visualIndex struct {
	Version, K, TotalIcons, DescriptorBytes                int
	TotalCollections, CentroidsBytes                       int
	ModelFile, ModelSHA256, CentroidsFile, CentroidsSHA256 string
	Shards                                                 []struct {
		ID, Count, Bytes int
		File, SHA256     string
	}
	model   *iconsearch.Model
	centers []iconsearch.Vector
}

func (v *visualIndex) decodeManifest(b []byte) error {
	*v = visualIndex{}
	if err := json.Unmarshal(b, v); err != nil {
		return err
	}
	if v.Version != 2 || v.DescriptorBytes != 64 || v.K < probes || v.K > 4096 || v.K != len(v.Shards) || v.CentroidsBytes != 5+64*v.K || v.TotalCollections < 1 || v.TotalCollections > 2048 || v.TotalIcons < v.TotalCollections {
		return errors.New("invalid sketch manifest")
	}
	validFile := func(name, stem, digest string) bool {
		return digestPattern.MatchString(digest) && name == stem+"."+digest[:12]+".bin"
	}
	if !validFile(v.ModelFile, "sketch-model", v.ModelSHA256) || !validFile(v.CentroidsFile, "centroids", v.CentroidsSHA256) {
		return errors.New("invalid sketch model or centroids")
	}
	total := 0
	for i, s := range v.Shards {
		if s.ID != i || s.Count < 1 || s.Count > 100000 || s.Bytes < 5+68*s.Count || s.Bytes > maxShard || !validFile(s.File, fmt.Sprintf("shards/s%03d", i), s.SHA256) {
			return fmt.Errorf("invalid sketch shard %d", i)
		}
		total += s.Count
	}
	if total != v.TotalIcons {
		return errors.New("inconsistent sketch count")
	}
	return nil
}

func loadVisual(ctx context.Context, client *query.Client, force bool) (*visualIndex, error) {
	v := new(visualIndex)
	if err := remote.manifest(ctx, sketchManifest, force, v.decodeManifest); err != nil {
		return nil, err
	}
	err := v.loadModel(ctx, client)
	if !force && errors.Is(err, changedIndex) {
		return loadVisual(ctx, client, true)
	}
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (v *visualIndex) loadModel(ctx context.Context, client *query.Client) error {
	b, err := ensureShard(ctx, client, "v2/"+v.ModelFile, v.ModelSHA256)
	if err != nil {
		return err
	}
	v.model, err = iconsearch.Decode(b)
	if err != nil {
		return err
	}
	b, err = ensureShard(ctx, client, "v2/"+v.CentroidsFile, v.CentroidsSHA256)
	if err != nil {
		return err
	}
	v.centers, err = iconsearch.DecodeCentroids(b)
	if err != nil || len(v.centers) != v.K {
		return errors.New("invalid sketch centroids")
	}
	return nil
}

type semanticIndex struct {
	words    *iconsearch.Words
	concepts *iconsearch.Index
}

type semanticFiles struct {
	Version, Concepts int
	SHA256            map[string]string
}

func (m *semanticFiles) decodeManifest(b []byte) error {
	*m = semanticFiles{}
	if err := json.Unmarshal(b, m); err != nil {
		return err
	}
	if m.Version != 1 || m.Concepts < 1 || m.Concepts > 10000000 {
		return errors.New("invalid semantic manifest")
	}
	parts := (m.Concepts + 9999) / 10000
	if len(m.SHA256) != 1+2*parts || !digestPattern.MatchString(m.SHA256["tokens.bin"]) {
		return errors.New("invalid semantic files")
	}
	for i := range parts {
		if !digestPattern.MatchString(m.SHA256[fmt.Sprintf("concepts-%d.bin", i)]) || !digestPattern.MatchString(m.SHA256[fmt.Sprintf("icons-%d.bin", i)]) {
			return fmt.Errorf("invalid semantic shard %d", i)
		}
	}
	return nil
}

func loadSemantic(ctx context.Context, client *query.Client) (*semanticIndex, error) {
	var files semanticFiles
	for force := false; ; force = true {
		if err := remote.manifest(ctx, semanticManifest, force, files.decodeManifest); err != nil {
			return nil, err
		}
		idx, err := files.load(ctx, client)
		if force || !errors.Is(err, changedIndex) {
			return idx, err
		}
	}
}

func (m *semanticFiles) load(ctx context.Context, client *query.Client) (*semanticIndex, error) {
	get := func(name string) ([]byte, error) {
		return ensureShard(ctx, client, "v1/semantic/"+name, m.SHA256[name])
	}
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
