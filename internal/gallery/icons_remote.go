package gallery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"

	"sync"
	"time"
)

const (
	apiBase = "https://api.iconify.design/"
	rawBase = "https://raw.githubusercontent.com/iconify/icon-sets/master/"
	npmBase = "https://cdn.jsdelivr.net/npm/@iconify-json/"
)

type webResponse struct {
	status         int
	version, retry string
	body           []byte
}
type iconAPI struct {
	get      func(context.Context, string, int) (webResponse, error)
	mu       sync.Mutex
	cooldown map[string]time.Time
}

var remote = iconAPI{get: fetchIconData}

func (api *iconAPI) request(ctx context.Context, endpoint string, limit int) (webResponse, error) {
	r, err := api.download(ctx, endpoint, limit)
	if err == nil && !bytes.HasPrefix(bytes.TrimSpace(r.body), []byte("{")) {
		err = errors.New("invalid Iconify response")
	}
	return r, err
}

func (api *iconAPI) download(ctx context.Context, endpoint string, limit int) (webResponse, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return webResponse{}, err
	}
	api.mu.Lock()
	until := api.cooldown[u.Host]
	api.mu.Unlock()
	if time.Now().Before(until) {
		return webResponse{status: 429}, fmt.Errorf("rate limited until %s", until.Format(time.Kitchen))
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	r, err := api.get(ctx, endpoint, limit)
	if err != nil {
		return r, err
	}
	if r.status == 429 {
		until, err = time.Parse(time.RFC1123, r.retry)
		if err != nil {
			seconds, e := strconv.Atoi(r.retry)
			if e != nil || seconds < 1 {
				seconds = 60
			}
			until = time.Now().Add(time.Duration(seconds) * time.Second)
		}
		api.mu.Lock()
		if api.cooldown == nil {
			api.cooldown = map[string]time.Time{}
		}
		api.cooldown[u.Host] = until
		api.mu.Unlock()
		return r, fmt.Errorf("HTTP 429 · retry after %s", until.Format(time.Kitchen))
	}
	if r.status != 200 {
		return r, fmt.Errorf("%s: HTTP %d", u.Host, r.status)
	}
	if len(r.body) > limit {
		return r, errors.New("oversized response")
	}
	return r, nil
}

var npmVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

func (api *iconAPI) fetch(ctx context.Context, key string) ([]byte, error) {
	first, second, limit := apiBase+"collections", rawBase+"collections.json", maxDirectory
	if key != overview {
		if !validPrefix(key) {
			return nil, errors.New("invalid collection prefix")
		}
		first, second, limit = rawBase+"json/"+key+".json", npmBase+key+"/icons.json", maxPack
	}
	r, err := api.request(ctx, first, limit)
	if err == nil || ctx.Err() != nil || r.status != 0 && r.status < 500 {
		return r.body, err
	}
	r, err = api.request(ctx, second, limit)
	if err != nil || key == overview || !npmVersion.MatchString(r.version) {
		return r.body, err
	}
	base := npmBase + key + "@" + r.version + "/"
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(r.body, &fields); err != nil {
		return nil, err
	}
	if info, e := api.request(ctx, base+"info.json", maxDirectory); e == nil && json.Valid(info.body) {
		fields["info"] = info.body
	}
	if meta, e := api.request(ctx, base+"metadata.json", maxDirectory); e == nil {
		var m map[string]json.RawMessage
		if json.Unmarshal(meta.body, &m) == nil {
			for _, field := range []string{"categories", "themes", "prefixes", "suffixes"} {
				if m[field] != nil {
					fields[field] = m[field]
				}
			}
		}
	}
	return json.Marshal(fields)
}
func (api *iconAPI) search(ctx context.Context, q string, limit int) ([]IconKey, error) {
	r, err := api.request(ctx, apiBase+"search?query="+url.QueryEscape(q)+"&limit="+strconv.Itoa(limit), maxDirectory)
	if err != nil {
		return nil, err
	}
	var results struct{ Icons []string }
	if err = json.Unmarshal(r.body, &results); err != nil {
		return nil, err
	}
	if results.Icons == nil || len(results.Icons) > limit {
		return nil, errors.New("invalid Iconify search results")
	}
	var keys []IconKey
	for _, s := range results.Icons {
		k, ok := parseKey(s)
		if !ok {
			return nil, errors.New("invalid Iconify key")
		}
		if !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return keys, nil
}
func (api *iconAPI) partial(ctx context.Context, prefix string, ids []string) (map[string]drawing, error) {
	if !validPrefix(prefix) {
		return nil, errors.New("invalid prefix")
	}
	out := map[string]drawing{}
	for len(ids) > 0 {
		endpoint := apiBase + prefix + ".json?icons="
		n := 0
		for n < len(ids) && n < 64 && len(endpoint)+len(ids[n])+1 <= 1800 {
			if !validID(ids[n]) {
				return nil, errors.New("invalid icon id")
			}
			if n > 0 {
				endpoint += ","
			}
			endpoint += ids[n]
			n++
		}
		if n == 0 {
			return nil, errors.New("oversized query")
		}
		p, err := api.previewPack(ctx, prefix, endpoint)
		if err != nil {
			return nil, err
		}
		for _, id := range ids[:n] {
			if !slices.Contains(p.NotFound, id) {
				if d, e := p.draw(id); e == nil {
					out[id] = d
				}
			}
		}
		ids = ids[n:]
	}
	if len(out) == 0 {
		return nil, errors.New("no static previews available for " + prefix)
	}
	return out, nil
}

func (api *iconAPI) previewPack(ctx context.Context, prefix, endpoint string) (*iconPack, error) {
	key := fmt.Sprintf("preview.%x", sha256.Sum256([]byte(endpoint)))
	b, stamp, err := cached(key)
	if err == nil && b != nil && time.Since(stamp) < cacheTTL(prefix) {
		if pack, e := decodePack(prefix, b); e == nil {
			return pack, nil
		}
	}
	r, err := api.request(ctx, endpoint, maxDirectory)
	if err != nil {
		return nil, err
	}
	pack, err := decodePack(prefix, r.body)
	if err != nil {
		return nil, err
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	if err = cacheWrite(key, cacheBytes(r.body, time.Now())); err != nil {
		return nil, err
	}
	return pack, nil
}
