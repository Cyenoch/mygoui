package gallery

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

const maxDrawing = 256 << 10

type iconPlate uint8

const (
	plateNone  iconPlate = iota
	plateDark            // fixed-light icon (e.g. pure white) needs dark plate in light mode
	plateLight           // fixed-dark icon (e.g. pure black) needs light plate in dark mode
)

type viewBox struct{ left, top, width, height float64 }
type drawing struct {
	raw    string
	box    viewBox
	mono   bool
	stroke string
	plate  iconPlate
	svg    *ui.SVG
}

var (
	svgID        = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,160}$`)
	svgColor     = regexp.MustCompile(`^(#[a-fA-F0-9]{3,4}|#[a-fA-F0-9]{6}|#[a-fA-F0-9]{8}|rgba?\([0-9., %]+\)|black|white|red|green|blue|azure|navy|transparent|currentColor|none)$`)
	svgNumbers   = regexp.MustCompile(`^[-+]?(?:[0-9]*\.[0-9]+|[0-9]+\.?)(?:[eE][-+]?[0-9]+)?`)
	svgTransform = regexp.MustCompile(`^(matrix|rotate|translate|scale|skewX|skewY)\s*\(([0-9eE.,+\s-]+)\)`)
)

func number(s string) bool {
	n, err := strconv.ParseFloat(s, 64)
	return err == nil && math.Abs(n) <= 1e6
}
func geometry(value, allowed string) bool {
	if value == "" {
		return false
	}
	for count := 0; len(value) > 0; count++ {
		if count > 32768 {
			return false
		}
		if strings.IndexByte(allowed, value[0]) >= 0 {
			value = value[1:]
			continue
		}
		pos := svgNumbers.FindStringIndex(value)
		if pos == nil || !number(value[:pos[1]]) {
			return false
		}
		value = value[pos[1]:]
	}
	return true
}
func validTransform(value string) bool {
	if len(value) >= 1024 {
		return false
	}
	for {
		fn := svgTransform.FindStringSubmatch(strings.TrimSpace(value))
		if fn == nil {
			return false
		}
		n := 0
		for part := range strings.SplitSeq(fn[2], ",") {
			args := strings.Fields(part)
			if len(args) == 0 {
				return false
			}
			for _, arg := range args {
				if !number(arg) {
					return false
				}
				n++
			}
		}
		switch fn[1] {
		case "matrix":
			if n != 6 {
				return false
			}
		case "rotate":
			if n != 1 && n != 3 {
				return false
			}
		case "scale", "translate":
			if n > 2 {
				return false
			}
		case "skewX", "skewY":
			if n != 1 {
				return false
			}
		}
		value = strings.TrimSpace(strings.TrimSpace(value)[len(fn[0]):])
		if value == "" {
			return true
		}
		value = strings.TrimPrefix(value, ",")
	}
}

func validSVGAttribute(name, value string) bool {
	switch name {
	case "id":
		return svgID.MatchString(value)
	case "fill", "stroke", "stop-color":
		return svgColor.MatchString(value)
	case "x", "y", "x1", "x2", "y1", "y2", "width", "height", "cx", "cy", "r", "rx", "ry", "fx", "fy", "fr", "opacity", "fill-opacity", "stroke-opacity", "stroke-width", "stroke-miterlimit", "stroke-dashoffset", "stop-opacity", "offset", "pathLength":
		return number(strings.TrimSuffix(value, "%"))
	case "d":
		return geometry(value, "MmLlZzHhVvCcSsQqTtAa ,\n\t\r")
	case "points", "viewBox", "stroke-dasharray":
		return geometry(value, " ,\n\t\r")
	case "transform", "gradientTransform":
		return validTransform(value)
	case "stroke-linejoin":
		return value == "round" || value == "bevel" || value == "miter"
	case "stroke-linecap":
		return value == "round" || value == "square" || value == "butt"
	case "fill-rule", "clip-rule":
		return value == "evenodd" || value == "nonzero"
	case "gradientUnits", "maskUnits", "maskContentUnits", "clipPathUnits":
		return value == "userSpaceOnUse" || value == "objectBoundingBox"
	case "spreadMethod":
		return value == "pad" || value == "reflect" || value == "repeat"
	case "mask-type":
		return value == "alpha" || value == "luminance"
	}
	return false
}

type svgNode struct {
	tag, fill, stroke, width string
	edges                    []*svgNode
	refs                     map[string]string
}

func (n *svgNode) check(ids map[string]*svgNode, depth int, budget *int) error {
	*budget--
	if depth > 64 || *budget < 0 {
		return errors.New("cyclic or excessive SVG references")
	}
	for name, id := range n.refs {
		target := ids[id]
		if target == nil {
			return fmt.Errorf("missing SVG reference %s", id)
		}
		gradient := target.tag == "linearGradient" || target.tag == "radialGradient"
		switch name {
		case "mask":
			if target.tag != "mask" {
				return errors.New("invalid mask")
			}
		case "clip-path":
			if target.tag != "clipPath" {
				return errors.New("invalid clip path")
			}
		case "href":
			if (n.tag == "use") == gradient {
				return errors.New("invalid href")
			}
		default:
			if !gradient {
				return errors.New("invalid paint server")
			}
		}
		if err := target.check(ids, depth+1, budget); err != nil {
			return err
		}
	}
	for _, child := range n.edges {
		if err := child.check(ids, depth+1, budget); err != nil {
			return err
		}
	}
	return nil
}
func safeDrawing(body string, box viewBox, palette bool) (drawing, error) {
	d, err := sanitizeDrawing(body, box, palette)
	if err != nil {
		return drawing{}, err
	}
	return d.parse()
}

type colorVisibilityTracker struct {
	sawFixed   bool
	sawCurrent bool
	allLight   bool
	allDark    bool
}

func newColorVisibilityTracker() colorVisibilityTracker {
	return colorVisibilityTracker{allLight: true, allDark: true}
}

func (t *colorVisibilityTracker) observe(val string) {
	if val == "" || val == "none" || val == "transparent" || strings.HasPrefix(val, "url(") {
		return
	}
	if val == "currentColor" {
		t.sawCurrent = true
		return
	}
	lum, solid := parseSVGLuminance(val)
	if !solid {
		return
	}
	t.sawFixed = true
	if lum <= 0.78 {
		t.allLight = false
	}
	if lum >= 0.08 {
		t.allDark = false
	}
}

func (t colorVisibilityTracker) plate(mono bool) iconPlate {
	if mono || !t.sawFixed || t.sawCurrent {
		return plateNone
	}
	if t.allLight {
		return plateDark
	}
	if t.allDark {
		return plateLight
	}
	return plateNone
}

func srgbLuminance(r, g, b float64) float64 {
	lin := func(c float64) float64 {
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func parseSVGLuminance(val string) (float64, bool) {
	val = strings.ToLower(strings.TrimSpace(val))
	switch val {
	case "white":
		return 1, true
	case "black":
		return 0, true
	case "red":
		return srgbLuminance(1, 0, 0), true
	case "green":
		return srgbLuminance(0, 128.0/255.0, 0), true
	case "blue":
		return srgbLuminance(0, 0, 1), true
	case "navy":
		return srgbLuminance(0, 0, 128.0/255.0), true
	case "azure":
		return srgbLuminance(240.0/255.0, 1, 1), true
	}
	if strings.HasPrefix(val, "#") {
		hex := val[1:]
		hexByte := func(s string) (float64, bool) {
			v, err := strconv.ParseUint(s, 16, 8)
			return float64(v) / 255.0, err == nil
		}
		hexNibble := func(b byte) (float64, bool) {
			v, err := strconv.ParseUint(string(b), 16, 8)
			return float64(v*17) / 255.0, err == nil
		}
		switch len(hex) {
		case 3, 4:
			if len(hex) == 4 {
				if a, ok := hexNibble(hex[3]); !ok || a == 0 {
					return 0, false
				}
			}
			r, okR := hexNibble(hex[0])
			g, okG := hexNibble(hex[1])
			b, okB := hexNibble(hex[2])
			if okR && okG && okB {
				return srgbLuminance(r, g, b), true
			}
		case 6, 8:
			if len(hex) == 8 {
				if a, ok := hexByte(hex[6:8]); !ok || a == 0 {
					return 0, false
				}
			}
			r, okR := hexByte(hex[0:2])
			g, okG := hexByte(hex[2:4])
			b, okB := hexByte(hex[4:6])
			if okR && okG && okB {
				return srgbLuminance(r, g, b), true
			}
		}
		return 0, false
	}
	if strings.HasPrefix(val, "rgb(") || strings.HasPrefix(val, "rgba(") {
		open := strings.IndexByte(val, '(')
		close := strings.LastIndexByte(val, ')')
		if open < 0 || close <= open {
			return 0, false
		}
		parts := strings.Split(val[open+1:close], ",")
		if len(parts) < 3 {
			return 0, false
		}
		if len(parts) >= 4 {
			aStr := strings.TrimSpace(parts[3])
			if strings.HasSuffix(aStr, "%") {
				if a, err := strconv.ParseFloat(strings.TrimSuffix(aStr, "%"), 64); err == nil && a <= 0 {
					return 0, false
				}
			} else if a, err := strconv.ParseFloat(aStr, 64); err == nil && a <= 0 {
				return 0, false
			}
		}
		parseChan := func(part string) (float64, bool) {
			p := strings.TrimSpace(part)
			if strings.HasSuffix(p, "%") {
				v, err := strconv.ParseFloat(strings.TrimSuffix(p, "%"), 64)
				return max(0, min(1, v/100.0)), err == nil
			}
			v, err := strconv.ParseFloat(p, 64)
			return max(0, min(1, v/255.0)), err == nil
		}
		r, okR := parseChan(parts[0])
		g, okG := parseChan(parts[1])
		b, okB := parseChan(parts[2])
		if okR && okG && okB {
			return srgbLuminance(r, g, b), true
		}
	}
	return 0, false
}

func sanitizeDrawing(body string, box viewBox, palette bool) (drawing, error) {
	if len(body) > maxDrawing || box.width <= 0 || box.height <= 0 || box.width > 1e5 || box.height > 1e5 || math.Abs(box.left) > 1e5 || math.Abs(box.top) > 1e5 {
		return drawing{}, errors.New("invalid icon size")
	}
	root := &svgNode{stroke: "none", width: "1", fill: "black"}
	stack := []*svgNode{root}
	ids := map[string]*svgNode{}
	d := drawing{box: box, mono: !palette}
	colors := newColorVisibilityTracker()
	maskClipDepth := 0
	var clean strings.Builder
	dec := xml.NewDecoder(strings.NewReader(body))
	nodes := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return drawing{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			nodes++
			tag := t.Name.Local
			if nodes > 4096 || len(stack) > 64 || len(t.Attr) > 48 || t.Name.Space != "" && t.Name.Space != "http://www.w3.org/2000/svg" {
				return drawing{}, errors.New("invalid SVG namespace or complexity")
			}
			parent := stack[len(stack)-1]
			n := &svgNode{tag: tag, fill: parent.fill, stroke: parent.stroke, width: parent.width}
			parent.edges = append(parent.edges, n)
			stack = append(stack, n)
			shape := false
			switch tag {
			case "g", "symbol":
			case "defs":
				if parent != root {
					return drawing{}, errors.New("nested SVG definitions")
				}
			case "mask", "clipPath":
				d.mono = false
				maskClipDepth++
			case "linearGradient", "radialGradient", "stop", "use":
				d.mono = false
			case "path", "rect", "ellipse", "circle", "line", "polyline", "polygon":
				shape = true
			default:
				return drawing{}, fmt.Errorf("unsupported SVG element <%s>", tag)
			}
			clean.WriteString("<" + tag)
			seen := map[string]bool{}
			stopColor := ""
			for _, a := range t.Attr {
				name, value := a.Name.Local, a.Value
				if seen[name] {
					return drawing{}, fmt.Errorf("duplicate SVG attribute %s", name)
				}
				seen[name] = true
				if a.Name.Space == "xmlns" && name == "xlink" && value == "http://www.w3.org/1999/xlink" || a.Name.Space == "" && name == "xmlns" && value == "http://www.w3.org/2000/svg" {
					continue
				}
				// Iconify fragments can rely on the omitted root's xlink declaration.
				if a.Name.Space != "" && !(name == "href" && (a.Name.Space == "xlink" || a.Name.Space == "http://www.w3.org/1999/xlink")) {
					return drawing{}, errors.New("unknown SVG namespace")
				}
				var ref string
				if name == "href" && (tag == "use" || tag == "linearGradient" || tag == "radialGradient") && strings.HasPrefix(value, "#") {
					ref = value[1:]
				} else if (name == "fill" || name == "stroke" || name == "mask" || name == "clip-path") && strings.HasPrefix(value, "url(#") && strings.HasSuffix(value, ")") {
					ref = value[5 : len(value)-1]
				} else if !validSVGAttribute(name, value) {
					return drawing{}, fmt.Errorf("unsupported SVG attribute %s", name)
				}
				if ref != "" || name == "href" || strings.HasPrefix(value, "url(") {
					if !svgID.MatchString(ref) {
						return drawing{}, errors.New("invalid SVG reference")
					}
					if n.refs == nil {
						n.refs = map[string]string{}
					}
					n.refs[name] = ref
				}
				switch name {
				case "id":
					if ids[value] != nil {
						return drawing{}, errors.New("duplicate SVG id")
					}
					ids[value] = n
				case "fill":
					n.fill = value
				case "stroke":
					n.stroke = value
				case "stroke-width":
					n.width = value
				case "stop-color":
					stopColor = value
				}
				clean.WriteString(" " + name + `="`)
				if err := xml.EscapeText(&clean, []byte(value)); err != nil {
					return drawing{}, err
				}
				clean.WriteByte('"')
			}
			clean.WriteByte('>')
			if maskClipDepth == 0 {
				if tag == "stop" && stopColor != "" {
					colors.observe(stopColor)
				}
				if shape {
					if tag != "line" {
						colors.observe(n.fill)
					}
					colors.observe(n.stroke)
				}
			}
			if shape {
				if tag != "line" && n.fill != "none" && n.fill != "currentColor" || n.stroke != "none" && n.stroke != "currentColor" {
					d.mono = false
				}
				if n.stroke != "none" {
					if !number(n.width) || d.stroke != "" && d.stroke != n.width {
						d.stroke = "mixed"
					} else {
						d.stroke = n.width
					}
				}
			}
		case xml.EndElement:
			if (t.Name.Local == "mask" || t.Name.Local == "clipPath") && maskClipDepth > 0 {
				maskClipDepth--
			}
			stack = stack[:len(stack)-1]
			clean.WriteString("</" + t.Name.Local + ">")
		case xml.Comment:
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return drawing{}, errors.New("unexpected SVG text")
			}
		default:
			return drawing{}, errors.New("unexpected SVG directive")
		}
	}
	if nodes == 0 || clean.Len() > maxDrawing {
		return drawing{}, errors.New("empty or oversized SVG")
	}
	budget := 16384
	if err := root.check(ids, 0, &budget); err != nil {
		return drawing{}, err
	}
	if d.stroke == "mixed" || !d.mono {
		d.stroke = ""
	}
	d.plate = colors.plate(d.mono)
	d.raw = box.document(clean.String(), 0)
	return d, nil
}
func (d drawing) parse() (drawing, error) {
	svg, err := ui.ParseSVG([]byte(d.raw))
	if err != nil {
		return drawing{}, err
	}
	if len(svg.Unsupported()) != 0 {
		return drawing{}, fmt.Errorf("unsupported SVG: %v", svg.Unsupported())
	}
	d.svg = svg
	return d, nil
}
func (b viewBox) document(body string, size int) string {
	dims := ""
	if size > 0 {
		dims = fmt.Sprintf(` width="%d" height="%d"`, size, size)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%g %g %g %g"%s>%s</svg>`, b.left, b.top, b.width, b.height, dims, body)
}
func (d drawing) styled(a iconStyle) drawing {
	_, body, _ := strings.Cut(d.raw, ">")
	body = strings.TrimSuffix(body, "</svg>")
	if d.mono && a.color != "" {
		for _, attr := range []string{"fill", "stroke"} {
			body = strings.ReplaceAll(body, attr+`="currentColor"`, attr+`="`+a.color+`"`)
		}
	}
	if d.stroke != "" && a.stroke != "" && a.stroke != d.stroke {
		body = strings.ReplaceAll(body, ` stroke-width="`+d.stroke+`"`, ` stroke-width="`+a.stroke+`"`)
		body = `<g stroke-width="` + a.stroke + `">` + body + `</g>`
	}
	if a.angle != 0 || a.x < 0 || a.y < 0 {
		var defs strings.Builder
		for {
			start := strings.Index(body, "<defs")
			if start < 0 {
				break
			}
			end := start + strings.Index(body[start:], "</defs>") + len("</defs>")
			defs.WriteString(body[start:end])
			body = body[:start] + body[end:]
		}
		b := d.box
		cx, cy := b.left+b.width/2, b.top+b.height/2
		if a.angle%180 != 0 {
			d.box = viewBox{b.top, b.left, b.height, b.width}
		}
		body = fmt.Sprintf(`%s<g transform="translate(%g %g) rotate(%d) scale(%d %d) translate(%g %g)">%s</g>`, defs.String(), d.box.left+d.box.width/2, d.box.top+d.box.height/2, a.angle, a.x, a.y, -cx, -cy, body)
	}
	d.raw = d.box.document(body, a.size)
	return d
}
