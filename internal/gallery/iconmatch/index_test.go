//go:build !js || !wasm

package iconmatch

import (
	"slices"
	"testing"

	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

func TestDescriptorBinding(t *testing.T) {
	count, digest := lucidemeta.Count(), lucidemeta.CanonicalDigest()
	if _, err := Open(Embedded, count, digest); err != nil {
		t.Fatal(err)
	}
	for _, offset := range []int{0, 4, 5, 7} {
		bad := slices.Clone(Embedded)
		bad[offset] ^= 1
		if _, err := Open(bad, count, digest); err == nil {
			t.Fatalf("accepted changed header byte %d", offset)
		}
	}
	if _, err := Open(Embedded[:len(Embedded)-1], count, digest); err == nil {
		t.Fatal("accepted missing drawing")
	}
}

func TestSketchSearch(t *testing.T) {
	items := iconcatalog.Static()
	index, err := Open(Embedded, len(items), lucidemeta.CanonicalDigest())
	if err != nil {
		t.Fatal(err)
	}
	for !index.Step(64) {
	}
	for name, lines := range map[string][][]Point{
		"check":       {{{82, 19}, {36, 71}, {13, 46}}},
		"play":        {{{22, 12}, {83, 47}, {20, 83}, {22, 12}}},
		"arrow-right": {{{55, 16}, {87, 48}, {55, 80}}, {{87, 48}, {8, 48}}},
		"arrow-up":    {{{48, 87}, {48, 8}}, {{16, 40}, {48, 8}, {80, 40}}},
		"mail":        {{{8, 24}, {48, 52}, {88, 24}}, {{8, 20}, {88, 20}, {88, 76}, {8, 76}, {8, 20}}},
		"house":       {{{8, 44}, {48, 8}, {88, 44}}, {{16, 40}, {16, 84}, {80, 84}, {80, 40}}, {{40, 84}, {40, 56}, {56, 56}, {56, 84}}},
	} {
		var sketch Board
		for _, line := range lines {
			sketch.Begin(line[0], 4, false)
			for _, p := range line[1:] {
				sketch.Move(p)
			}
			sketch.End(line[len(line)-1])
		}
		var top []string
		for _, i := range index.Match(&sketch.Pixels, nil) {
			top = append(top, items[i].ID)
		}
		if len(top) != 12 || !slices.Contains(top[:5], name) {
			t.Errorf("%s: %v", name, top)
		}
	}
	var b Board
	if got := index.Match(&b.Pixels, nil); len(got) != 0 {
		t.Fatal(got)
	}
	b.Begin(Point{0, 0}, 2, false)
	b.End(Point{0, 0})
	if got := index.Match(&b.Pixels, func(i int) bool { return i < 2 }); len(got) != 2 {
		t.Fatal(got)
	}
	if got := index.Similar(0, nil); len(got) < 6 || slices.Contains(got, 0) {
		t.Fatal(got)
	}
}

func TestBoard(t *testing.T) {
	var b Board
	b.Begin(Point{10, 10}, 2, false)
	for range 10000 {
		b.Move(Point{10, 10})
	}
	b.End(Point{10, 10})
	dot := b.Pixels
	if dot == (Raster{}) {
		t.Fatal("lost dot")
	}
	var base Raster
	base[0] = 255
	b.Import(base)
	b.Begin(Point{0, 0}, 4, true)
	b.End(Point{1, 0})
	if b.Pixels != (Raster{}) {
		t.Fatal("not erased")
	}
	b.Undo()
	if b.Pixels != base {
		t.Fatal("lost base")
	}
	b.Undo()
	if b.Pixels != dot {
		t.Fatal("import overwrote history")
	}
	b.Begin(Point{90, 90}, 4, false)
	b.Cancel()
	if b.Pixels != dot {
		t.Fatal("cancel changed drawing")
	}
	b.Clear()
	if b.Pixels != (Raster{}) {
		t.Fatal("not cleared")
	}
}

func TestIncrementalMatchesCanonicalOrder(t *testing.T) {
	const count = 40
	digest := lucidemeta.CanonicalDigest()
	full, err := Open(Embedded, lucidemeta.Count(), digest)
	if err != nil {
		t.Fatal(err)
	}
	full.Step(count)
	live := NewDynamic(count, digest)
	live.Append(nil, nil)
	for i := count - 1; i >= 0; i-- {
		d := Descriptor(Embedded[headerSize+i*65:])
		live.Append([]int{i, i}, []Descriptor{d, {}})
		if live.ReadyCount() != count-i {
			t.Fatal("duplicate advanced progress")
		}
		if i == count-2 && !slices.Equal(live.Similar(i, nil), []int{count - 1}) {
			t.Fatal("first batch not searchable")
		}
	}
	var b Board
	b.Begin(Point{12, 15}, 3, false)
	b.End(Point{78, 65})
	include := func(i int) bool { return i%2 == 0 }
	if !slices.Equal(full.Match(&b.Pixels, include), live.Match(&b.Pixels, include)) || !slices.Equal(full.Similar(2, include), live.Similar(2, include)) {
		t.Fatal("arrival order affected ranking")
	}
	if !slices.Equal(live.Bytes()[headerSize:], Embedded[headerSize:headerSize+count*65]) {
		t.Fatal("wrong cache order")
	}
}

func TestLiveRanking(t *testing.T) {
	var b Board
	b.Begin(Point{12, 15}, 3, false)
	b.End(Point{78, 65})
	idx := NewDynamic(40, lucidemeta.CanonicalDigest())
	var rank Ranking
	for i := 39; i >= 0; i-- {
		idx.Append([]int{i}, []Descriptor{Descriptor(Embedded[headerSize+(i%11)*65:])})
		if !slices.Equal(rank.Match(idx, &b.Pixels, nil), idx.Match(&b.Pixels, nil)) {
			t.Fatalf("stale or unstable top 12 after %d", i)
		}
	}
	b.Clear()
	if len(rank.Match(idx, &b.Pixels, nil)) > 0 {
		t.Fatal("clearing left stale matches")
	}
}
