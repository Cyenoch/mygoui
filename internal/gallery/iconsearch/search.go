package iconsearch

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

// Encode uses longest matching Han terms and whole English words.
func (w *Words) Encode(query string) (out Vector) {
	var sum [64]int
	s := strings.ToLower(query)
	for len(s) > 0 {
		_, size := utf8.DecodeRuneInString(s)
		end := size
		if size == 1 {
			if !word(s[0]) {
				s = s[1:]
				continue
			}
			for end < len(s) && word(s[end]) {
				end++
			}
		} else {
			for i := min(len(s), w.longest); i > size; i-- {
				if _, ok := w.tokens[s[:i]]; ok {
					end = i
					break
				}
			}
		}
		v, ok := w.tokens[s[:end]]
		s = s[end:]
		if ok {
			weight := 1
			if size > 1 && end > size {
				weight = 2
			}
			for i, x := range v {
				sum[i] += weight * int(x)
			}
		}
	}
	var norm float64
	for _, v := range sum {
		norm += float64(v) * float64(v)
	}
	if norm > 0 {
		scale := 127 / math.Sqrt(norm)
		for i, v := range sum {
			out[i] = int8(math.Round(float64(v) * scale))
		}
	}
	return out
}

func word(c byte) bool { return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' }

func (idx *Index) icons(row *entry, prefix string, first bool) []string {
	var out []string
	for b := row.postings; len(b) > 0; {
		p := idx.prefixes[le.Uint16(b)]
		end := bytes.IndexByte(b[2:], 0) + 2
		if prefix == "" || p == prefix {
			if first {
				i := le.Uint16(b)
				return idx.prefixes[i : i+1]
			}
			out = append(out, p+":"+row.name+string(b[2:end]))
		}
		b = b[end+1:]
	}
	return out
}

// Lexical ranking favors exact IDs, then contiguous and compact subsequences.
func lexical(name, q string) int {
	if q == "" {
		return 0
	}
	if name == q {
		return 4096
	}
	if i := strings.Index(name, q); i >= 0 {
		return 2048 - i - len(name)
	}
	j := 0
	for i := range name {
		if name[i] == q[j] {
			j++
			if j == len(q) {
				return 1024 - i - len(name)
			}
		}
	}
	return 0
}

type Result struct {
	Name  string
	Icons []string
	Score float64
}
type hit struct{ id, score int }

func rank(hits []hit, id, score int) []hit {
	i := len(hits)
	for i > 0 && hits[i-1].score < score {
		i--
	}
	if i == cap(hits) {
		return hits
	}
	if len(hits) < cap(hits) {
		hits = append(hits, hit{})
	}
	copy(hits[i+1:], hits[i:])
	hits[i] = hit{id, score}
	return hits
}

// Search fuses the best dense and lexical matches by reciprocal rank (k=60).
// An empty prefix includes every collection. A nil word table selects lexical search.
func (idx *Index) Search(w *Words, query, prefix string, limit int, aliases ...string) []Result {
	if limit <= 0 || strings.TrimSpace(query) == "" {
		return nil
	}
	var q Vector
	if w != nil {
		q = w.Encode(query)
	}
	text := strings.Join(strings.Fields(strings.ToLower(query)), "-")
	if strings.IndexFunc(text, func(r rune) bool { return r > 127 }) >= 0 {
		text = ""
	}
	hasVector := q != (Vector{})
	size := min(len(idx.rows), max(60, limit))
	dense, lex := make([]hit, 0, size), make([]hit, 0, size)
	for i := range idx.rows {
		e := &idx.rows[i]
		if prefix != "" && len(idx.icons(e, prefix, true)) == 0 {
			continue
		}
		if text != "" {
			if score := lexical(e.name, text); score > 0 {
				lex = rank(lex, i, score)
			}
		}
		if hasVector {
			score := inner(&q, &e.vector)
			dense = rank(dense, i, score)
		}
	}
	scores := make(map[int]float64, len(dense)+len(lex))
	for _, hits := range [][]hit{dense, lex} {
		for i, h := range hits {
			scores[h.id] += 1 / float64(61+i)
		}
	}
	// Exact dictionary translations precede broad related concepts, including
	// English terms such as gear that also describe unrelated objects.
	var exact []int
	for _, name := range append([]string{text}, aliases...) {
		if name == "" {
			continue
		}
		for i := range idx.rows {
			e := &idx.rows[i]
			if e.name == name && (prefix == "" || len(idx.icons(e, prefix, true)) > 0) && !slices.Contains(exact, i) {
				exact = append(exact, i)
				break
			}
		}
	}
	var ids []int
	for id := range scores {
		if !slices.Contains(exact, id) {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(i, j int) int {
		if scores[i] > scores[j] {
			return -1
		}
		if scores[i] < scores[j] {
			return 1
		}
		return i - j
	})
	ids = append(exact, ids...)
	var results []Result
	for _, id := range ids[:min(limit, len(ids))] {
		e := &idx.rows[id]
		results = append(results, Result{e.name, idx.icons(e, prefix, false), scores[id]})
	}
	return results
}
