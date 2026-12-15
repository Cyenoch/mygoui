package iconmatch

import (
	"bytes"
	_ "embed"
	"runtime"
	"testing"
)

//go:embed shapes.bin
var sample []byte

func TestLargeCollectionHeap(t *testing.T) {
	const count = 23714
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	index := NewDynamic(count, string(sample[7:headerSize]))
	for data := index.Bytes()[headerSize:]; len(data) > 0; {
		data = data[copy(data, sample[headerSize:]):]
	}
	index.Step(count)
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(index)
	if used := after.TotalAlloc - before.TotalAlloc; used > 3<<20 {
		t.Fatalf("building %d shapes allocated %d bytes", count, used)
	}
}

func BenchmarkLargeCollection(b *testing.B) {
	const count = 23714
	data := bytes.Repeat(sample[headerSize:], 12)
	index := NewDynamic(count, string(sample[7:headerSize]))
	copy(index.Bytes()[headerSize:], data)
	index.Step(count)
	var board Board
	board.Begin(Point{12, 15}, 3, false)
	board.End(Point{78, 65})
	for b.Loop() {
		index.Match(&board.Pixels, nil)
	}
}

func TestCanonicalTiesAcrossShortlist(t *testing.T) {
	var board Board
	board.Begin(Point{12, 15}, 3, false)
	board.End(Point{78, 65})
	idx := NewDynamic(512, string(sample[7:headerSize]))
	d := board.Pixels.Describe()
	for i := 511; i >= 0; i-- {
		idx.Append([]int{i}, []Descriptor{d})
	}
	got := idx.Match(&board.Pixels, nil)
	if len(got) != 12 || got[0] != 0 || got[11] != 11 {
		t.Fatal(got)
	}
}
