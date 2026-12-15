package iconsearch

import (
	"bytes"
	"encoding/binary"
	"errors"
	"regexp"
	"unicode/utf8"
)

type Words struct {
	tokens  map[string]Vector
	longest int
}
type entry struct {
	name     string
	vector   Vector
	postings []byte
}
type Index struct {
	rows     []entry
	prefixes []string
}

var invalid = errors.New("invalid semantic table")
var namePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func decodeTable(b []byte, add func(string, Vector) error) error {
	if len(b) <= 5 || string(b[:5]) != "MGSE\x01" {
		return invalid
	}
	for b = b[5:]; len(b) > 0; {
		i := bytes.IndexByte(b, 0)
		if i <= 0 || i > 256 || len(b) < i+65 || !utf8.Valid(b[:i]) {
			return invalid
		}
		var v Vector
		for j := range v {
			v[j] = int8(b[i+1+j])
		}
		if err := add(string(b[:i]), v); err != nil {
			return err
		}
		b = b[i+65:]
	}
	return nil
}

func DecodeWords(b []byte) (*Words, error) {
	w := &Words{tokens: make(map[string]Vector, len(b)/72)}
	err := decodeTable(b, func(key string, v Vector) error {
		if _, ok := w.tokens[key]; ok {
			return invalid
		}
		w.tokens[key] = v
		w.longest = max(w.longest, len(key))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return w, nil
}

var le = binary.LittleEndian

// Decode borrows the immutable postings buffer. Verify both manifest hashes first.
func DecodeConcepts(table, postings []byte) (*Index, error) {
	if len(postings) < 7 || string(postings[:5]) != "MGSP\x01" {
		return nil, invalid
	}
	n := int(le.Uint16(postings[5:]))
	b := postings[7:]
	idx := &Index{rows: make([]entry, 0, len(table)/72)}
	for range n {
		end := bytes.IndexByte(b, 0)
		if end <= 0 || end > 128 || b[0] < 'a' || !namePattern.Match(b[:end]) {
			return nil, invalid
		}
		idx.prefixes = append(idx.prefixes, string(b[:end]))
		b = b[end+1:]
	}
	seen := make(map[string]bool)
	err := decodeTable(table, func(key string, v Vector) error {
		if seen[key] || !namePattern.MatchString(key) || len(b) < 2 || le.Uint16(b) == 0 {
			return invalid
		}
		seen[key] = true
		count := int(le.Uint16(b))
		b = b[2:]
		start := b
		for range count {
			if len(b) < 3 || int(le.Uint16(b)) >= n {
				return invalid
			}
			end := bytes.IndexByte(b[2:], 0)
			if end < 0 || end+len(key) > 256 || end > 0 && (b[2] != '-' || !namePattern.Match(b[3:2+end])) {
				return invalid
			}
			b = b[3+end:]
		}
		idx.rows = append(idx.rows, entry{key, v, start[:len(start)-len(b)]})
		return nil
	})
	if err != nil || len(b) != 0 {
		return nil, invalid
	}
	return idx, nil
}
