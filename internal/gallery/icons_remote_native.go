//go:build !js || !wasm

package gallery

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

func fetchIconData(ctx context.Context, endpoint string, limit int) (webResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return webResponse{}, err
	}
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return webResponse{}, err
	}
	defer resp.Body.Close()
	r := webResponse{status: resp.StatusCode, version: resp.Header.Get("x-jsd-version"), retry: resp.Header.Get("Retry-After")}
	if r.status == 200 {
		r.body, err = io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	}
	return r, err
}

var shapeKey = regexp.MustCompile(`^(shapes|asset|preview)\.[0-9a-f]{64}$`)

func binaryKey(key string) bool {
	prefix, ok := strings.CutPrefix(key, "ids.")
	return key == sketchManifest || key == semanticManifest || ok && validPrefix(prefix) || shapeKey.MatchString(key)
}

func cachePath(key string) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	name := "directory.bin"
	if binaryKey(key) {
		name = key + ".bin"
	} else if key != overview {
		if !validPrefix(key) {
			return "", errors.New("invalid cache key")
		}
		name = "set-" + key + ".bin"
	}
	return filepath.Join(dir, "mygoui", "iconify", name), nil
}
func cacheRead(key string) ([]byte, error) {
	path, err := cachePath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	limit := maxPack
	if key == overview {
		limit = maxDirectory
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(limit+cacheHeader+1)))
	if len(b) > limit+cacheHeader {
		return nil, errors.New("oversized cache entry")
	}
	if err == nil {
		now := time.Now()
		err = os.Chtimes(path, now, now)
	}
	return b, err
}
func cacheFiles() ([]os.FileInfo, error) {
	path, err := cachePath(overview)
	if err != nil {
		return nil, err
	}
	files, err := os.ReadDir(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []os.FileInfo
	for _, f := range files {
		if !f.Type().IsRegular() || f.Name() != "directory.bin" && cachedPrefix(f.Name()) == "" && !(strings.HasSuffix(f.Name(), ".bin") && binaryKey(strings.TrimSuffix(f.Name(), ".bin"))) {
			continue
		}
		info, err := f.Info()
		if err != nil {
			return nil, err
		}
		out = append(out, info)
	}
	return out, nil
}
func cachedPrefix(name string) string {
	p, ok := strings.CutPrefix(name, "set-")
	p, end := strings.CutSuffix(p, ".bin")
	if ok && end && validPrefix(p) {
		return p
	}
	return ""
}
func cachedPrefixes() ([]string, error) {
	files, err := cacheFiles()
	var out []string
	for _, f := range files {
		if p := cachedPrefix(f.Name()); p != "" {
			out = append(out, p)
		}
	}
	return out, err
}
func cacheWrite(key string, b []byte) error {
	path, err := cachePath(key)
	if err != nil {
		return err
	}
	if err = atomicWrite(path, b); err != nil {
		return err
	}
	files, err := cacheFiles()
	if err != nil {
		return err
	}
	slices.SortFunc(files, func(a, b os.FileInfo) int { return b.ModTime().Compare(a.ModTime()) })
	used := int64(len(b))
	for _, f := range files {
		if f.Name() == filepath.Base(path) {
			continue
		}
		used += f.Size()
		if used > cacheBudget {
			if err = os.Remove(filepath.Join(filepath.Dir(path), f.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
