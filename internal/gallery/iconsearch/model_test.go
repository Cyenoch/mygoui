package iconsearch

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestForwardAndQuantization(t *testing.T) {
	model, err := Decode(testModel())
	if err != nil {
		t.Fatal(err)
	}
	var blank, center, corner Ink
	center[16*48+16] = 255
	corner[0] = 255
	for _, tc := range []struct {
		ink       Ink
		want      [64]float32
		quantized Vector
	}{
		{blank, [64]float32{}, Vector{}},
		{center, [64]float32{.6, -.8}, Vector{76, -102}},
		{corner, [64]float32{1}, Vector{127}},
	} {
		got := model.Forward(&tc.ink)
		if got != tc.want || got != model.Forward(&tc.ink) {
			t.Fatalf("forward: %v, want %v", got, tc.want)
		}
		if q := model.Embed(&tc.ink); q != tc.quantized {
			t.Fatalf("quantized: %v, want %v", q, tc.quantized)
		}
	}
}

func TestRejectCorruptModel(t *testing.T) {
	valid := testModel()
	reject := func(b []byte) {
		t.Helper()
		if _, err := Decode(b); err == nil {
			t.Fatalf("accepted corrupt model of %d bytes", len(b))
		}
	}
	for _, n := range []int{0, 4, 5, 9, 9 + 24*36, len(valid) - 1} {
		reject(valid[:n])
	}
	reject(append(valid, 0))
	for _, at := range []int{0, 4, 5, 7} {
		b := testModel()
		b[at]++
		reject(b)
	}
	const scale = 9 + 24*36
	const bias = scale + 24*4
	for at, values := range map[int][]float64{
		scale: {0, -1, 10001, math.NaN(), math.Inf(1), math.Inf(-1)},
		bias:  {1000001, -1000001, math.NaN(), math.Inf(1), math.Inf(-1)},
	} {
		for _, v := range values {
			b := testModel()
			binary.LittleEndian.PutUint32(b[at:], math.Float32bits(float32(v)))
			reject(b)
		}
	}
}

// testModel routes the first ink channel through the center tap of every filter.
// The two output coordinates are 27 times the mean and -4 times the center.
func testModel() []byte {
	b := []byte("MGIN\x01")
	le := binary.LittleEndian
	layer := func(n, d int) []byte {
		b = le.AppendUint16(b, uint16(n))
		b = le.AppendUint16(b, uint16(d))
		start := len(b)
		b = append(b, make([]byte, n*(d+8))...)
		for i := range n {
			le.PutUint32(b[start+n*d+4*i:], math.Float32bits(1))
		}
		return b[start : start+n*d]
	}
	layer(24, 36)[4] = 1
	in := 24
	for _, out := range []int{32, 64, 64, 128, 128, 192, 192} {
		layer(in, 9)[4] = 1
		layer(out, in)[0] = 1
		in = out
	}
	layer(192, 9)[4] = 1
	head := layer(64, 384)
	head[0], head[384+192] = 27, 252
	return b
}
