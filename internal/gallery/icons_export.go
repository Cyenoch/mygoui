package gallery

import (
	"fmt"
	"strings"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

type iconStyle struct {
	size, angle, x, y int
	stroke, color     string
}

const originalStroke = ` stroke-width="2"`

func hasStroke(ic iconcatalog.Item) bool { return strings.Contains(ic.Source, originalStroke) }

func withStroke(ic iconcatalog.Item, width string) string {
	if width == "2" {
		return ic.Source
	}
	return strings.ReplaceAll(ic.Source, originalStroke, ` stroke-width="`+width+`"`)
}

// Lucide's generated roots are square, origin zero, with no intrinsic dimensions.
func (a iconStyle) svg(ic iconcatalog.Item) string {
	src := strings.ReplaceAll(withStroke(ic, a.stroke), "currentColor", a.color)
	head, body, _ := strings.Cut(src, ">")
	center := 12
	if strings.Contains(head, `viewBox="0 0 32 32"`) {
		center = 16
	}
	if a.angle != 0 || a.x < 0 || a.y < 0 {
		body = fmt.Sprintf(`<g transform="translate(%[1]d %[1]d) rotate(%[2]d) scale(%[3]d %[4]d) translate(-%[1]d -%[1]d)">%[5]s</g></svg>`, center, a.angle, a.x, a.y, strings.TrimSuffix(body, "</svg>"))
	}
	return fmt.Sprintf(`%s width="%d" height="%d">%s`, head, a.size, a.size, body)
}

func expression(ic iconcatalog.Item) string { return "lucide." + ic.Name + "()" }

func (a iconStyle) goCode(ic iconcatalog.Item) string {
	source := expression(ic)
	dependency := `"github.com/Cyenoch/mygoicons/lucide"`
	var definition string
	if raw := withStroke(ic, a.stroke); raw != ic.Source {
		dependency = ""
		definition = fmt.Sprintf("const source = %q\n\nvar drawing = ui.MustParseSVG([]byte(source))\n", raw)
		source = "drawing"
	}
	return fmt.Sprintf(`package icons

import (
 %s
 s "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
)

%s
func %s() ui.Element {
 return ui.Icon(%s).Style(s.Size(%d), s.TextColor(s.Hex(%q)), s.ScaleX(%d), s.ScaleY(%d), s.Rotate(%d))
}
`, dependency, definition, ic.Name, source, a.size, a.color, a.x, a.y, a.angle)
}

func (c *iconIndex) bagCode(ids []string) string {
	var b strings.Builder
	b.WriteString("package icons\n\nimport \"github.com/Cyenoch/mygoicons/lucide\"\n")
	for _, id := range ids {
		fmt.Fprintf(&b, "\nconst %[1]sID = %[2]q\nvar %[1]s = lucide.%[1]s\n", c.item(id).Name, id)
	}
	return b.String()
}

func (c *iconIndex) licenseComment() string {
	return "<!--\n" + strings.ReplaceAll(c.license, "--", "- - ") + "\n-->\n"
}

func (c *iconIndex) sprite(ids []string) string {
	var b strings.Builder
	b.WriteString(c.licenseComment())
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg">`)
	for _, id := range ids {
		_, body, _ := strings.Cut(c.item(id).Source, " viewBox=")
		fmt.Fprintf(&b, `<symbol id="lucide-%s" viewBox=%s</symbol>`, id, strings.TrimSuffix(body, "</svg>"))
	}
	b.WriteString("</svg>")
	return b.String()
}
