package gallery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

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

func (api *iconAPI) asset(ctx context.Context, path, digest string) ([]byte, error) {
	key := "asset." + digest
	valid := func(b []byte) bool { return len(b) > 0 && fmt.Sprintf("%x", sha256.Sum256(b)) == digest }
	if b, _, err := cached(key); err == nil && valid(b) {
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
	if !valid(r.body) {
		return nil, fmt.Errorf("%s: SHA-256 mismatch: %w", path, changedIndex)
	}
	if err := cacheDownload(ctx, key, r.body); err != nil {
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

func (api *iconAPI) loadVisual(ctx context.Context, force bool) (*visualIndex, error) {
	v := new(visualIndex)
	if err := api.manifest(ctx, sketchManifest, force, v.decodeManifest); err != nil {
		return nil, err
	}
	err := v.loadModel(ctx, api)
	if !force && errors.Is(err, changedIndex) {
		return api.loadVisual(ctx, true)
	}
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (v *visualIndex) loadModel(ctx context.Context, api *iconAPI) error {
	b, err := api.asset(ctx, "v2/"+v.ModelFile, v.ModelSHA256)
	if err != nil {
		return err
	}
	v.model, err = iconsearch.Decode(b)
	if err != nil {
		return err
	}
	b, err = api.asset(ctx, "v2/"+v.CentroidsFile, v.CentroidsSHA256)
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

func (api *iconAPI) loadSemantic(ctx context.Context) (*semanticIndex, error) {
	var files semanticFiles
	for force := false; ; force = true {
		if err := api.manifest(ctx, semanticManifest, force, files.decodeManifest); err != nil {
			return nil, err
		}
		idx, err := files.load(ctx, api)
		if force || !errors.Is(err, changedIndex) {
			return idx, err
		}
	}
}

func (m *semanticFiles) load(ctx context.Context, api *iconAPI) (*semanticIndex, error) {
	get := func(name string) ([]byte, error) { return api.asset(ctx, "v1/semantic/"+name, m.SHA256[name]) }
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
