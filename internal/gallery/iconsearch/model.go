// Package iconsearch runs the mygoui-shapes query encoders and ranking.
// Adapted from Cyenoch/mygoui-shapes eeb3bf0 (MIT, see repository LICENSE).
package iconsearch

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

type Ink [48 * 48]byte
type Vector [64]int8

type layer struct{ weight, bias []float32 }
type Model struct{ layers [17]layer }

// Decode expands per-output-channel int8 weights once. The returned model is immutable.
func Decode(b []byte) (*Model, error) {
	if len(b) < 5 || string(b[:5]) != "MGIN\x01" {
		return nil, errors.New("unsupported MGIN header")
	}
	b = b[5:]
	shapes := [17][2]int{
		{24, 36}, {24, 9}, {32, 24},
		{32, 9}, {64, 32}, {64, 9}, {64, 64},
		{64, 9}, {128, 64}, {128, 9}, {128, 128},
		{128, 9}, {192, 128}, {192, 9}, {192, 192},
		{192, 9}, {64, 384},
	}
	m := new(Model)
	le := binary.LittleEndian
	for i, shape := range shapes {
		n, d := shape[0], shape[1]
		if len(b) < 4+n*(d+8) || int(le.Uint16(b)) != n || int(le.Uint16(b[2:])) != d {
			return nil, fmt.Errorf("invalid MGIN layer %d", i)
		}
		b = b[4:]
		l := layer{make([]float32, n*d), make([]float32, n)}
		for j := range n {
			scale := math.Float32frombits(le.Uint32(b[n*d+4*j:]))
			bias := math.Float32frombits(le.Uint32(b[n*d+4*(n+j):]))
			if !(scale > 0 && scale <= 1e4 && bias >= -1e6 && bias <= 1e6) {
				return nil, fmt.Errorf("invalid MGIN scale or bias in layer %d", i)
			}
			l.bias[j] = bias
			for k := j * d; k < (j+1)*d; k++ {
				l.weight[k] = float32(int8(b[k])) * scale
			}
		}
		m.layers[i] = l
		b = b[n*(d+8):]
	}
	if len(b) != 0 {
		return nil, errors.New("trailing MGIN data")
	}
	return m, nil
}

func relu(v float32) float32 { return min(float32(6), max(float32(0), v)) }

// Pack each stride-two patch in PyTorch's channel-major kernel order.
func (l layer) stem(img *Ink, dst []float32) {
	var planes [4][50 * 50]float32
	for i, a := range img {
		x, y := i%48, i/48
		p := (y+1)*50 + x + 1
		low := a
		for r := max(0, y-1); r <= min(47, y+1); r++ {
			for c := max(0, x-1); c <= min(47, x+1); c++ {
				low = min(low, img[48*r+c])
			}
		}
		planes[0][p] = float32(a) / 255
		planes[1][p] = float32(a-low) / 255
		planes[2][p] = float32(2*x)/47 - 1
		planes[3][p] = float32(2*y)/47 - 1
	}
	var patch [36]float32
	for i := range 24 * 24 {
		for c := range 4 {
			for y := range 3 {
				p := (2*(i/24)+y)*50 + 2*(i%24)
				copy(patch[c*9+y*3:], planes[c][p:p+3])
			}
		}
		for j, b := range l.bias {
			dst[i*24+j] = relu(b + dot(patch[:], l.weight[j*36:]))
		}
	}
}

func dot(x, w []float32) float32 {
	var sum float32
	for i := 0; i < len(x); i += 4 {
		sum += x[i]*w[i] + x[i+1]*w[i+1] + x[i+2]*w[i+2] + x[i+3]*w[i+3]
	}
	return sum
}

func (l layer) depthwise(src, dst []float32, side, stride int) {
	n := len(l.bias)
	out := side / stride
	for i := range out * out {
		y, x := i/out*stride, i%out*stride
		row := dst[i*n : (i+1)*n]
		copy(row, l.bias)
		for r := max(0, y-1); r <= min(side-1, y+1); r++ {
			for c := max(0, x-1); c <= min(side-1, x+1); c++ {
				k := (r-y+1)*3 + c - x + 1
				start := (r*side + c) * n
				for j, v := range src[start : start+n] {
					row[j] += v * l.weight[j*9+k]
				}
			}
		}
		for j, v := range row {
			row[j] = relu(v)
		}
	}
}

// Forward returns the L2-normalized MRL prefix before int8 rounding.
func (m *Model) Forward(img *Ink) (z [64]float32) {
	var x, tmp [24 * 24 * 32]float32
	m.layers[0].stem(img, x[:])
	side, cin := 24, 24
	for i, stride := range [...]int{1, 2, 1, 2, 1, 2, 1} {
		m.layers[2*i+1].depthwise(x[:], tmp[:], side, stride)
		side /= stride
		pw := m.layers[2*i+2]
		cout := len(pw.bias)
		for p := range side * side {
			row := tmp[p*cin : (p+1)*cin]
			for j, b := range pw.bias {
				v := dot(row, pw.weight[j*cin:]) + b
				if cin == cout {
					v += x[p*cout+j]
				}
				x[p*cout+j] = relu(v)
			}
		}
		cin = cout
	}
	pool, head := m.layers[15], m.layers[16]
	var features [384]float32
	for j, b := range pool.bias {
		for p := range 9 {
			v := x[p*192+j]
			features[j] += v
			b += pool.weight[j*9+p] * v
		}
		features[j] /= 9
		features[j+192] = b
	}
	var norm float32
	for j, b := range head.bias {
		z[j] = dot(features[:], head.weight[j*384:]) + b
		norm += z[j] * z[j]
	}
	norm = max(1e-12, float32(math.Sqrt(float64(norm))))
	for i := range z {
		z[i] /= norm
	}
	return z
}

func (m *Model) Embed(img *Ink) (v Vector) {
	for i, x := range m.Forward(img) {
		v[i] = int8(math.Round(float64(x * 127)))
	}
	return v
}

// Top ranks vector positions by descending inner product, retaining input order on ties.
func Top(q Vector, rows []Vector, k int) []int {
	if k <= 0 {
		return nil
	}
	k = min(k, len(rows))
	scores := make([]int, k)
	ids := make([]int, 0, k)
	for i := range rows {
		score := inner(&q, &rows[i])
		pos := len(ids)
		for pos > 0 && scores[pos-1] < score {
			pos--
		}
		if pos == k {
			continue
		}
		if len(ids) < k {
			ids = append(ids, 0)
		}
		copy(scores[pos+1:], scores[pos:])
		copy(ids[pos+1:], ids[pos:])
		scores[pos] = score
		ids[pos] = i
	}
	return ids
}

// Downsample uses the builder's 2×2 box filter on a 96×96 alpha raster.
func Downsample(img *[96 * 96]byte) (ink Ink) {
	for i := range ink {
		k := i/48*192 + i%48*2
		ink[i] = byte((int(img[k]) + int(img[k+1]) + int(img[k+96]) + int(img[k+97]) + 2) / 4)
	}
	return ink
}

func inner(q, v *Vector) int {
	score := 0
	for j, x := range q {
		score += int(x) * int(v[j])
	}
	return score
}
