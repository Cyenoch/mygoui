package iconsearch

import (
	"bytes"
	"errors"
)

type Match struct {
	Key   string
	Score int
}

// Scan a verified MGIV shard in place. Only winning keys outlive its byte buffer.
func Scan(q Vector, b []byte, count int) ([]Match, error) {
	bad := errors.New("invalid sketch shard")
	if len(b) < 5 || string(b[:5]) != "MGIV\x02" {
		return nil, bad
	}
	b = b[5:]
	best := make([]hit, 0, 256)
	for offset := 0; offset < len(b); count-- {
		end := bytes.IndexByte(b[offset:], 0)
		if end < 3 || end > 385 || len(b)-offset < end+65 {
			return nil, bad
		}
		var vec Vector
		for j := range vec {
			vec[j] = int8(b[offset+end+1+j])
		}
		best = rank(best, offset, inner(&q, &vec))
		offset += end + 65
	}
	if count != 0 {
		return nil, bad
	}
	out := make([]Match, len(best))
	for i, h := range best {
		key := b[h.id:]
		out[i] = Match{string(key[:bytes.IndexByte(key, 0)]), h.score}
	}
	return out, nil
}
func DecodeCentroids(b []byte) ([]Vector, error) {
	if len(b) <= 5 || string(b[:5]) != "MGIC\x02" || (len(b)-5)%64 != 0 {
		return nil, errors.New("invalid v2 centroids")
	}
	c := make([]Vector, (len(b)-5)/64)
	for i := range c {
		for j := range c[i] {
			c[i][j] = int8(b[5+64*i+j])
		}
	}
	return c, nil
}
