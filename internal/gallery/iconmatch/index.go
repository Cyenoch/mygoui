// Package iconmatch indexes canonical drawings and ranks raster sketches.
package iconmatch

import (
	"encoding/binary"
	"errors"
	"image"
	"math"
	"slices"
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
	ready   []bool
	order   []int
	offset  int
	skipped int
}

func Open(data []byte, count int, digest string) (*Index, error) {
	if len(data) != headerSize+count*len(Descriptor{}) || string(data[:headerSize]) != string(Header(count, digest)) {
		return nil, errors.New("shape file version or Lucide catalog mismatch")
	}
	return newIndex(data, count), nil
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

func newIndex(data []byte, count int) *Index {
	return &Index{data: data, rows: make([][2]feature, count), ready: make([]bool, count), order: make([]int, 0, count)}
}

func NewDynamic(count int, digest string) *Index {
	data := make([]byte, headerSize+count*len(Descriptor{}))
	copy(data, Header(count, digest))
	return newIndex(data, count)
}

func (idx *Index) Bytes() []byte    { return idx.data }
func (idx *Index) ReadyCount() int  { return len(idx.order) }
func (idx *Index) Ready(i int) bool { return idx.ready[i] }
func (idx *Index) Skipped() int     { return idx.skipped }

func (idx *Index) descriptor(i int) *Descriptor {
	return (*Descriptor)(idx.data[headerSize+i*len(Descriptor{}):])
}

// Append keeps canonical positions even when workers return out of order.
func (idx *Index) Append(indices []int, descriptors []Descriptor) {
	for j, i := range indices {
		if !idx.ready[i] {
			*idx.descriptor(i) = descriptors[j]
			idx.Expand(i)
		}
	}
}

func (idx *Index) Expand(i int) {
	if idx.ready[i] {
		return
	}
	d := *idx.descriptor(i)
	if d == (Descriptor{}) {
		idx.skipped++
	} else {
		idx.rows[i] = [2]feature{expand(d, false), expand(d, true)}
	}
	idx.ready[i] = true
	idx.order = append(idx.order, i)
}

// Step expands a bounded batch from an existing MGIS file.
func (idx *Index) Step(n int) bool {
	end := min(idx.offset+n, len(idx.rows))
	for ; idx.offset < end; idx.offset++ {
		idx.Expand(idx.offset)
	}
	return len(idx.order) == len(idx.rows)
}

func expand(d Descriptor, shifted bool) feature {
	f := feature{ratio: int(int8(d[64]))}
	// Second alignment closes a one-cell gap at the center of each axis.
	// Two zero-padded cells on each side keep the kernel branch-free.
	var raw [20]byte
	var tmp [20 * 16]byte
	for y := range 16 {
		sy := y
		if shifted && y > 7 && y < 15 {
			sy++
		}
		for x := range 16 {
			sx := x
			if shifted && x > 7 && x < 15 {
				sx++
			}
			v := d[sy*4+sx/4] >> (sx % 4 * 2) & 3
			raw[x+2] = v
			f.total += int(v)
		}
		for x := range 16 {
			tmp[(y+2)*16+x] = raw[x] + 2*raw[x+1] + 3*raw[x+2] + 2*raw[x+3] + raw[x+4]
		}
	}
	for i := range f.pixels {
		f.pixels[i] = tmp[i] + 2*tmp[i+16] + 3*tmp[i+32] + 2*tmp[i+48] + tmp[i+64]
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

// Ranking scores only newly published rows for an unchanged query and filter.
// Each view owns one ranking and resets it when its filter changes.
type Ranking struct {
	query       Descriptor
	scores, ids [12]int
	n, scanned  int
}

func (idx *Index) Match(img *Raster, include func(int) bool) []int {
	return new(Ranking).Match(idx, img, include)
}
func (r *Ranking) Match(idx *Index, img *Raster, include func(int) bool) []int {
	d := img.Describe()
	if d == (Descriptor{}) {
		return nil
	}
	if d != r.query {
		*r = Ranking{query: d}
	}
	q := expand(d, false)
	return r.top(idx, &q, include, 12)
}
func (idx *Index) Similar(i int, include func(int) bool) []int {
	return new(Ranking).Similar(idx, i, include)
}
func (r *Ranking) Similar(idx *Index, i int, include func(int) bool) []int {
	if idx.rows[i][0].total == 0 {
		return nil
	}
	return r.top(idx, &idx.rows[i][0], func(j int) bool { return j != i && (include == nil || include(j)) }, 6)
}
func (r *Ranking) top(idx *Index, q *feature, include func(int) bool, k int) []int {
	for _, i := range idx.order[r.scanned:] {
		row := &idx.rows[i]
		if row[0].total == 0 || include != nil && !include(i) {
			continue
		}
		score := max(q.score(&row[0]), q.score(&row[1])-1200)
		pos := r.n
		for pos > 0 && (r.scores[pos-1] < score || r.scores[pos-1] == score && r.ids[pos-1] > i) {
			pos--
		}
		if pos == k {
			continue
		}
		r.n = min(k, r.n+1)
		copy(r.scores[pos+1:r.n], r.scores[pos:])
		copy(r.ids[pos+1:r.n], r.ids[pos:])
		r.scores[pos], r.ids[pos] = score, i
	}
	r.scanned = len(idx.order)
	return slices.Clone(r.ids[:r.n])
}
