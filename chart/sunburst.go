package chart

import (
	"fmt"
	"math"

	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/chart"
)

// HierarchyNode uses leaf Value; branch values are the sum of descendants.
// IDs must be globally unique. A node may have only one parent.
type HierarchyNode struct {
	ID, Label string
	Value     float64
	Children  []*HierarchyNode
}

// SunburstState retains focus by ID across builds and changing input trees.
type SunburstState struct {
	State
	FocusID string
}

type SunburstOptions struct {
	Options
	Root  *HierarchyNode
	Drill *SunburstState
}

type sunSegment struct {
	node  *HierarchyNode
	depth int
	slice native.Slice
	value float64
}

func hierarchy(root *HierarchyNode) (map[string]*HierarchyNode, map[string]*HierarchyNode, map[string]float64, error) {
	nodes, parents, sums := map[string]*HierarchyNode{}, map[string]*HierarchyNode{}, map[string]float64{}
	var visit func(*HierarchyNode, *HierarchyNode) (float64, error)
	visit = func(node, parent *HierarchyNode) (float64, error) {
		if node == nil || node.ID == "" || nodes[node.ID] != nil {
			return 0, fmt.Errorf("sunburst: nodes require unique IDs and an acyclic single-parent hierarchy")
		}
		if !finite(node.Value) || node.Value < 0 {
			return 0, fmt.Errorf("sunburst: node %q has an invalid value", node.ID)
		}
		nodes[node.ID], parents[node.ID] = node, parent
		total := node.Value
		if len(node.Children) > 0 {
			total = 0
			for _, child := range node.Children {
				value, err := visit(child, node)
				if err != nil {
					return 0, err
				}
				total += value
			}
		}
		if !finite(total) {
			return 0, fmt.Errorf("sunburst: node %q overflows its descendant sum", node.ID)
		}
		sums[node.ID] = total
		return total, nil
	}
	if root != nil {
		if _, err := visit(root, nil); err != nil {
			return nil, nil, nil, err
		}
	}
	return nodes, parents, sums, nil
}

func Sunburst(o SunburstOptions) (ui.Element, error) {
	if err := checkOptions(o.Options); err != nil {
		return ui.Element{}, err
	}
	nodes, parents, sums, err := hierarchy(o.Root)
	if err != nil {
		return ui.Element{}, err
	}
	if o.Drill != nil {
		o.Drill.ensure()
		o.State = &o.Drill.State
		if o.Drill.FocusID != "" && nodes[o.Drill.FocusID] == nil {
			return ui.Element{}, fmt.Errorf("sunburst: focus %q is not in the hierarchy", o.Drill.FocusID)
		}
	}

	c := ui.Current()
	wrap := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))
	buildView := func() ui.Element {
		focus := o.Root
		if o.Drill != nil && o.Drill.FocusID != "" {
			if f := nodes[o.Drill.FocusID]; f != nil {
				focus = f
			}
		}
		segments := []sunSegment{}
		maxDepth := 1
		var partition func(*HierarchyNode, int, float64, float64)
		partition = func(node *HierarchyNode, depth int, start, end float64) {
			total := sums[node.ID]
			angle := start
			for _, child := range node.Children {
				span := 0.0
				if total > 0 {
					span = (sums[child.ID] / total) * (end - start)
				}
				segments = append(segments, sunSegment{node: child, depth: depth, slice: native.Slice{Start: angle, End: angle + span, Pad: .015}, value: sums[child.ID]})
				maxDepth = max(maxDepth, depth+1)
				partition(child, depth+1, angle, angle+span)
				angle += span
			}
		}
		if focus != nil && sums[focus.ID] > 0 {
			if len(focus.Children) == 0 {
				segments = append(segments, sunSegment{node: focus, slice: native.Slice{Start: 0, End: 2 * math.Pi}, value: sums[focus.ID]})
			} else {
				partition(focus, 0, 0, 2*math.Pi)
			}
		}
		opts := o.Options
		if o.Drill != nil && focus != o.Root {
			// Escape with nothing selected goes up a level.
			opts.up = func() {
				o.Drill.FocusID = parents[focus.ID].ID
				o.Drill.Selected = -1
				o.Drill.bumpSel()
				o.Drill.Refresh()
			}
		}
		activate := opts.OnActivate
		opts.OnActivate = func(i int) {
			if o.Drill != nil && len(segments[i].node.Children) > 0 {
				o.Drill.FocusID = segments[i].node.ID
				o.Drill.Selected = -1
				o.Drill.bumpSel()
				o.Drill.Refresh()
			}
			if activate != nil {
				activate(i)
			}
		}
		return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(2))).Children(func() {
			if focus != nil && o.Drill != nil {
				ancestors := []*HierarchyNode{}
				for node := focus; node != nil; node = parents[node.ID] {
					ancestors = append(ancestors, node)
				}
				path := make([]navigation.BreadcrumbOptions, 0, len(ancestors))
				for i := len(ancestors) - 1; i >= 0; i-- {
					node := ancestors[i]
					path = append(path, navigation.BreadcrumbOptions{Label: node.Label, Disabled: o.Disabled,
						OnClick: func() {
							o.Drill.FocusID = node.ID
							o.Drill.Selected = -1
							o.Drill.bumpSel()
							o.Drill.Refresh()
						}})
				}
				navigation.Breadcrumbs(navigation.BreadcrumbsOptions{Items: path})
			}
			surface(opts, len(segments), func(i int) string { return segments[i].node.Label + ": " + number(segments[i].value) },
				func(p *ui.Painter, r ui.Rect, selected int) {
					t := theme.ColorsFor(c)
					cx, cy, radius := circle(r)
					step := radius * .8 / float32(maxDepth)
					for i, segment := range segments {
						inner := radius*.2 + float32(segment.depth)*step
						fill := seriesColorFor(c, i)
						if selected >= 0 && selected != i {
							fill = fill.Alpha(.5)
						}
						p.FillPath(native.Sector(cx, cy, inner, inner+step*.95, segment.slice), fill)
					}
					if focus != nil {
						totalAttr := s.Of(s.Font(theme.FontFamily()), s.FontSize(theme.ScaleFor(c, 12)), s.FontFeatures("tnum"))
						totalLabel := p.ShapeText(number(sums[focus.ID]), totalAttr, 0)
						w, h := totalLabel.Width, totalLabel.Height
						if w <= radius*.36 && h <= radius*.36 {
							p.Text(totalLabel, cx-w/2, cy-h/2, t.Foreground)
						}
					}
				}, func(x, y float32) int {
					r := o.State.Element.Bounds()
					radius := min(r.W, r.H)/2 - 8
					dx, dy := (x-.5)*r.W, (y-.5)*r.H
					distance := float32(math.Hypot(float64(dx), float64(dy)))
					angle := math.Atan2(float64(dx), -float64(dy))
					if angle < 0 {
						angle += 2 * math.Pi
					}
					step := radius * .8 / float32(maxDepth)
					for i, segment := range segments {
						inner := radius*.2 + float32(segment.depth)*step
						if distance >= inner && distance <= inner+step*.95 && angle >= segment.slice.Start && angle < segment.slice.End {
							return i
						}
					}
					return -1
				})
		})
	}
	if o.Drill == nil {
		return buildView(), nil
	}
	wrap.Children(func() {
		ui.DynamicOn(func() uint64 {
			return o.Drill.filterVer.Get()
		}, func(_ uint64) {
			hadFocus := o.Drill.Element.Valid() && o.Drill.Element.Focused()
			buildView()
			if hadFocus && o.Drill.Element.Valid() {
				o.Drill.Element.Focus()
			}
		})
	})
	return wrap, nil
}
