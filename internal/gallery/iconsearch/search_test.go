package iconsearch

import (
	"bytes"
	_ "embed"
	"strings"
	"testing"
)

// Selected, unmodified MGSE records from the December 2026 Pages snapshot.
// Includes shorter, overlapping Chinese tokens to exercise longest matching.
//
//go:embed testdata/tokens.bin
var tokens []byte

//go:embed testdata/concepts-0.bin
var concepts []byte

func TestBilingualSearch(t *testing.T) {
	words, err := DecodeWords(tokens)
	if err != nil {
		t.Fatal(err)
	}
	postings := []byte("MGSP\x01\x02\x00a\x00b\x00" + strings.Repeat("\x02\x00\x00\x00\x00\x01\x00-outline\x00", 7))
	index, err := DecodeConcepts(concepts, postings)
	if err != nil {
		t.Fatal(err)
	}
	for q, want := range map[string]string{"房子": "house", "安全锁": "lock", "购物车": "shopping-cart", "Shopping Cart": "shopping-cart", "clck": "clock"} {
		got := index.Search(words, q, "b", 1)
		if len(got) != 1 || len(got[0].Icons) != 1 || got[0].Icons[0] != "b:"+want+"-outline" {
			t.Errorf("%s returned %v", q, got)
		}
	}
	if _, err := DecodeConcepts(concepts, bytes.TrimSuffix(postings, []byte{0})); err == nil {
		t.Fatal("accepted truncated postings")
	}
}

func TestShardRanking(t *testing.T) {
	data := []byte("MGIV\x02")
	for _, key := range []string{"a:blank", "b:circle", "c:clock"} {
		data = append(data, key...)
		data = append(data, 0, byte(len(key)))
		data = append(data, make([]byte, 63)...)
	}
	got, err := Scan(Vector{1}, data, 3)
	if err != nil || len(got) != 3 || got[0].Key != "b:circle" {
		t.Fatal(got, err)
	}
	if _, err = Scan(Vector{1}, data[:len(data)-1], 3); err == nil {
		t.Fatal("accepted partial shard")
	}
}
