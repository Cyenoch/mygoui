package chart

import (
	"fmt"
	"math"

	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FlowNode struct{ ID, Label string }

type FlowLink struct {
	Source, Target string
	Value          float64
}

type SankeyOptions struct {
	Options
	Nodes []FlowNode
	Links []FlowLink
}

type flowBox struct{ x, y, width, height float32 }
type flowRibbon struct{ x1, y1, x2, y2, height float32 }

func layoutFlow(o SankeyOptions) ([]flowBox, []flowRibbon, error) {
	n := len(o.Nodes)
	ids := map[string]int{}
	for i, node := range o.Nodes {
		if _, exists := ids[node.ID]; node.ID == "" || exists {
			return nil, nil, fmt.Errorf("sankey: node %d needs a unique nonempty ID", i)
		}
		ids[node.ID] = i
	}
	indegree, depth := make([]int, n), make([]int, n)
	in, out := make([]float64, n), make([]float64, n)
	edges := make([][]int, n)
	for i, link := range o.Links {
		source, sourceOK := ids[link.Source]
		target, targetOK := ids[link.Target]
		if !sourceOK || !targetOK || source == target || !finite(link.Value) || link.Value <= 0 {
			return nil, nil, fmt.Errorf("sankey: link %d requires distinct existing nodes and positive finite flow", i)
		}
		indegree[target]++
		edges[source] = append(edges[source], i)
		out[source] += link.Value
		in[target] += link.Value
		if !finite(out[source]) || !finite(in[target]) {
			return nil, nil, fmt.Errorf("sankey: aggregate flow overflows at link %d", i)
		}
	}
	queue := []int{}
	for i, d := range indegree {
		if d == 0 {
			queue = append(queue, i)
		}
	}
	for pos := 0; pos < len(queue); pos++ {
		for _, edge := range edges[queue[pos]] {
			target := ids[o.Links[edge].Target]
			depth[target] = max(depth[target], depth[queue[pos]]+1)
			indegree[target]--
			if indegree[target] == 0 {
				queue = append(queue, target)
			}
		}
	}
	if len(queue) != n {
		return nil, nil, fmt.Errorf("sankey: flow graph contains a cycle")
	}
	maxDepth := 0
	for _, d := range depth {
		maxDepth = max(maxDepth, d)
	}
	columns := make([][]int, maxDepth+1)
	for i, d := range depth {
		columns[d] = append(columns[d], i)
	}
	scale := math.Inf(1)
	weights := make([]float64, n)
	for _, column := range columns {
		total := 0.0
		for _, i := range column {
			weights[i] = max(in[i], out[i])
			total += weights[i]
			if !finite(total) {
				return nil, nil, fmt.Errorf("sankey: column flow overflows")
			}
		}
		if total > 0 {
			scale = min(scale, .9/total)
		}
	}
	if math.IsInf(scale, 1) {
		scale = 0
	}
	boxes := make([]flowBox, n)
	nodeWidth := min(float32(.06), .45/float32(max(1, maxDepth)))
	for d, column := range columns {
		total := float32(0)
		for _, i := range column {
			total += float32(weights[i] * scale)
		}
		gap := (1 - total) / float32(len(column)+1)
		y := gap
		for _, i := range column {
			h := float32(weights[i] * scale)
			boxes[i] = flowBox{x: float32(d) / float32(max(1, maxDepth)) * (1 - nodeWidth), y: y, width: nodeWidth, height: h}
			y += h + gap
		}
	}
	ribbons := make([]flowRibbon, len(o.Links))
	sourceOffsets, targetOffsets := make([]float32, n), make([]float32, n)
	for i, link := range o.Links {
		s, target := ids[link.Source], ids[link.Target]
		a, b := boxes[s], boxes[target]
		h := float32(link.Value * scale)
		ribbons[i] = flowRibbon{x1: a.x + a.width, y1: a.y + sourceOffsets[s], x2: b.x, y2: b.y + targetOffsets[target], height: h}
		sourceOffsets[s] += h
		targetOffsets[target] += h
	}
	return boxes, ribbons, nil
}

func Sankey(o SankeyOptions) (ui.Element, error) {
	if err := checkOptions(o.Options); err != nil {
		return ui.Element{}, err
	}
	boxes, ribbons, err := layoutFlow(o)
	if err != nil {
		return ui.Element{}, err
	}
	c := ui.Current()
	fontSize := theme.Scale(12)
	nodes := make(map[string]int, len(o.Nodes))
	for i, node := range o.Nodes {
		nodes[node.ID] = i
	}
	describe := func(i int) string {
		if i < len(o.Nodes) {
			return o.Nodes[i].Label
		}
		v := o.Links[i-len(o.Nodes)]
		return o.Nodes[nodes[v.Source]].Label + " → " + o.Nodes[nodes[v.Target]].Label + ": " + number(v.Value)
	}
	// Up and Down go through the nodes, then the links. Right follows the
	// flow: from a node to its first outgoing link, from a link to its
	// target. Left goes back: to a node's first incoming link, or a link's
	// source.
	count := len(o.Nodes) + len(o.Links)
	o.navigate = func(from, dx, dy int) int {
		if from < 0 || dx == 0 {
			return step(from, dx+dy, count)
		}
		if from >= len(o.Nodes) {
			link := o.Links[from-len(o.Nodes)]
			if dx > 0 {
				return nodes[link.Target]
			}
			return nodes[link.Source]
		}
		id := o.Nodes[from].ID
		for i, link := range o.Links {
			if dx > 0 && link.Source == id || dx < 0 && link.Target == id {
				return len(o.Nodes) + i
			}
		}
		return -1
	}
	// One path outlines every ribbon in turn.
	var path ui.Path
	return surface(o.Options, count, describe, func(p *ui.Painter, r ui.Rect, selected int) {
		for i, ribbon := range ribbons {
			x1, x2 := r.X+ribbon.x1*r.W, r.X+ribbon.x2*r.W
			y1, y2 := r.Y+ribbon.y1*r.H, r.Y+ribbon.y2*r.H
			h, middle := ribbon.height*r.H, (x1+x2)/2
			path.Reset().MoveTo(x1, y1).CubeTo(middle, y1, middle, y2, x2, y2).
				LineTo(x2, y2+h).CubeTo(middle, y2+h, middle, y1+h, x1, y1+h).Close()
			fill := SeriesColor(i).Alpha(.3)
			if selected == len(o.Nodes)+i || (selected >= 0 && selected < len(o.Nodes) && (o.Nodes[selected].ID == o.Links[i].Source || o.Nodes[selected].ID == o.Links[i].Target)) {
				fill = SeriesColor(i).Alpha(.65)
			}
			p.FillPath(&path, fill)
		}
		for i, box := range boxes {
			rb := ui.Rect{X: r.X + box.x*r.W, Y: r.Y + box.y*r.H, W: box.width * r.W, H: max(1, box.height*r.H)}
			p.Fill(rb, seriesColorFor(c, i), 2)
			l := p.ShapeText(o.Nodes[i].Label, mygostyle.Of(mygostyle.Font(theme.FontFamily()), mygostyle.FontSize(fontSize)), 0)
			p.Text(l, max(r.X, min(r.X+r.W-65, rb.X+rb.W+4)), rb.Y, theme.ColorsFor(c).Foreground)
		}
	}, func(x, y float32) int {
		for i, b := range boxes {
			if x >= b.x && x <= b.x+b.width && y >= b.y && y <= b.y+b.height {
				return i
			}
		}
		for i, ribbon := range ribbons {
			if x < ribbon.x1 || x > ribbon.x2 {
				continue
			}
			// Solve the monotone Bezier x to use the same ribbon as the paint.
			lo, hi := float32(0), float32(1)
			midX := (ribbon.x1 + ribbon.x2) / 2
			for range 16 {
				t := (lo + hi) / 2
				bx := cubic(ribbon.x1, midX, midX, ribbon.x2, t)
				if bx < x {
					lo = t
				} else {
					hi = t
				}
			}
			top := cubic(ribbon.y1, ribbon.y1, ribbon.y2, ribbon.y2, (lo+hi)/2)
			if y >= top && y <= top+ribbon.height {
				return len(o.Nodes) + i
			}
		}
		return -1
	}), nil
}

func cubic(a, b, c, d, t float32) float32 {
	u := 1 - t
	return u*u*u*a + 3*u*u*t*b + 3*u*t*t*c + t*t*t*d
}
