// Package iconmatch indexes canonical drawings and ranks raster sketches.
package iconmatch

import (
	"encoding/binary"
	"errors"
	"image"
	"math"
)

//go:generate go run -tags iconmatch_generate generate.go

const (
	Side       = 96
	magic      = "MGIS\x01"
	headerSize = len(magic) + 2 + 64 // little-endian count, hex SHA-256 of ordered canonical IDs
)

type Raster [Side * Side]byte
type Descriptor [65]byte

func Alpha(img *image.RGBA) (r Raster) {
	for i := range r {
		r[i] = img.Pix[4*i+3]
	}
	return r
}

func Header(count int, digest string) []byte {
	return append(binary.LittleEndian.AppendUint16([]byte(magic), uint16(count)), digest...)
}

type Index struct {
	data    []byte
	rows    [][2]feature
	offset  int
	skipped int
}

func Open(data []byte, count int, digest string) (*Index, error) {
	if len(data) != headerSize+count*len(Descriptor{}) || string(data[:headerSize]) != string(Header(count, digest)) {
		return nil, errors.New("shape file version or Lucide catalog mismatch")
	}
	return &Index{data: data[headerSize:], rows: make([][2]feature, count)}, nil
}

// Describe fits the ink to the inner 14 cells, limiting stretch on thin strokes.
func (img *Raster) Describe() (b Descriptor) {
	x0, y0, x1, y1 := Side, Side, -1, -1
	for i, a := range img {
		if a >= 128 {
			x, y := i%Side, i/Side
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	if x1 < 0 {
		return b
	}
	w, h := x1-x0+1, y1-y0+1
	d := max(w, h)
	sx, sy := 14./float64(max(w, d/2)), 14./float64(max(h, d/2))
	var mass [256]float64
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			v := float64(img[y*Side+x]) * sx * sy / 255
			if v == 0 {
				continue
			}
			fx, fy := 7.5+sx*float64(2*x-x0-x1)/2, 7.5+sy*float64(2*y-y0-y1)/2
			i := int(fx) + int(fy)*16
			a, c := fx-float64(int(fx)), fy-float64(int(fy))
			mass[i] += v * (1 - a) * (1 - c)
			mass[i+1] += v * a * (1 - c)
			mass[i+16] += v * (1 - a) * c
			mass[i+17] += v * a * c
		}
	}
	for i, v := range mass {
		b[i/4] |= byte(min(3., math.Round(3*v))) << (i % 4 * 2)
	}
	b[64] = byte(64 * (w - h) / d)
	return b
}

type feature struct {
	pixels                       [256]byte
	edges                        [128]int8
	norm, edgeNorm, total, ratio int
}

// Step expands a bounded batch. Only publish the index once Step returns true.
func (idx *Index) Step(n int) bool {
	end := min(idx.offset+n, len(idx.rows))
	for ; idx.offset < end; idx.offset++ {
		d := Descriptor(idx.data[idx.offset*65:])
		if d == (Descriptor{}) {
			idx.skipped++
			continue
		}
		idx.rows[idx.offset] = [2]feature{expand(d, false), expand(d, true)}
	}
	return idx.offset == len(idx.rows)
}

func (idx *Index) Skipped() int { return idx.skipped }

func expand(d Descriptor, shifted bool) feature {
	f := feature{ratio: int(int8(d[64]))}
	// Second alignment closes a one-cell gap at the center of each axis.
	var raw [256]byte
	for i := range raw {
		j := i
		if shifted {
			if x := i % 16; x > 7 && x < 15 {
				j++
			}
			if y := i / 16; y > 7 && y < 15 {
				j += 16
			}
		}
		raw[i] = d[j/4] >> (j % 4 * 2) & 3
		f.total += int(raw[i])
	}
	// Separable [1 2 3 2 1] kernel with zero padding.
	var tmp [256]byte
	for i, v := range raw {
		x := i % 16
		for k := max(-2, -x); k <= min(2, 15-x); k++ {
			tmp[i+k] += v * byte(3-max(k, -k))
		}
	}
	for i, v := range tmp {
		y := i / 16
		for k := max(-2, -y); k <= min(2, 15-y); k++ {
			f.pixels[i+16*k] += v * byte(3-max(k, -k))
		}
	}
	for i, v := range f.pixels {
		f.norm += int(v) * int(v)
		x, y := i%16, i/16
		dx := int(f.pixels[y*16+min(15, x+1)]) - int(f.pixels[y*16+max(0, x-1)])
		dy := int(f.pixels[min(15, y+1)*16+x]) - int(f.pixels[max(0, y-1)*16+x])
		j := x/2 + y/2*8
		f.edges[j] += int8(dx / 5)
		f.edges[j+64] += int8(dy / 5)
	}
	for _, e := range f.edges {
		f.edgeNorm += int(e) * int(e)
	}
	f.norm = max(1, int(math.Sqrt(float64(f.norm))))
	f.edgeNorm = max(1, int(math.Sqrt(float64(f.edgeNorm))))
	return f
}

func (q *feature) score(f *feature) int {
	var gray, edge int
	for i, v := range q.pixels {
		gray += int(v) * int(f.pixels[i])
	}
	for i, v := range q.edges {
		edge += int(v) * int(f.edges[i])
	}
	aspect, ink := q.ratio-f.ratio, q.total-f.total
	return int(int64(gray)*100000/int64(q.norm*f.norm)) + int(int64(edge)*40000/int64(q.edgeNorm*f.edgeNorm)) - 4*aspect*aspect - min(10000, 35*max(ink, -ink))
}

func (idx *Index) Match(img *Raster, include func(int) bool) []int {
	d := img.Describe()
	if d == (Descriptor{}) {
		return nil
	}
	q := expand(d, false)
	return idx.top(&q, include, 12)
}

func (idx *Index) Similar(i int) []int {
	if idx.rows[i][0].total == 0 {
		return nil
	}
	return idx.top(&idx.rows[i][0], func(j int) bool { return j != i }, 6)
}

func (idx *Index) top(q *feature, include func(int) bool, k int) []int {
	var scores, ids [12]int
	n := 0
	for i := range idx.rows {
		if idx.rows[i][0].total == 0 || include != nil && !include(i) {
			continue
		}
		row := &idx.rows[i]
		score := max(q.score(&row[0]), q.score(&row[1])-1200)
		if n == k && score <= scores[n-1] {
			continue
		}
		n = min(k, n+1)
		pos := n - 1
		for pos > 0 && scores[pos-1] < score {
			scores[pos], ids[pos] = scores[pos-1], ids[pos-1]
			pos--
		}
		scores[pos], ids[pos] = score, i
	}
	return ids[:n]
}
