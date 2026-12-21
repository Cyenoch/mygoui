package gallery

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type bagItem struct {
	IconKey
	drawing
	symbol  string
	problem string
}

type bagCollection struct {
	prefix string
	pkg    string
	info   collectionInfo
	items  []bagItem
}
type iconBatch []bagCollection

func (set bagCollection) ids() []string {
	ids := make([]string, len(set.items))
	for i, item := range set.items {
		ids[i] = item.ID
	}
	return ids
}
func (set bagCollection) attribution() string {
	i := set.info
	return fmt.Sprintf("%s (%s) %s\n%s %s\n%s %s %s\nIcons: %s\n", i.Name, set.prefix, i.Version, i.Author.Name, i.Author.URL, i.License.Title, i.License.SPDX, i.License.URL, strings.Join(set.ids(), ", "))
}
func (b iconBatch) attribution() string {
	var out strings.Builder
	out.WriteString("Exported with MyGoUI Icons Studio · normalized SVG\n")
	for _, set := range b {
		out.WriteString("\n" + set.attribution())
	}
	return out.String()
}

func uniqueName(used map[string]bool, base, sep string) string {
	name := base
	for n := 2; used[name]; n++ {
		name = base + sep + strconv.Itoa(n)
	}
	used[name] = true
	return name
}

func prepareBag(ctx context.Context, keys []string, packs map[string]*iconPack) (iconBatch, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	keys = slices.Clone(keys)
	slices.Sort(keys)
	var batch iconBatch
	var problems []string
	symbols := map[string]bool{}
	packages := map[string]bool{}
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		k, ok := parseKey(key)
		if !ok {
			return nil, fmt.Errorf("invalid icon key %q", key)
		}
		pack := packs[k.Prefix]
		if len(batch) == 0 || batch[len(batch)-1].prefix != k.Prefix {
			info := collectionInfo{Name: k.Prefix}
			if k.Prefix == "lucide" {
				info.Name = "Lucide"
				info.Version = availableIcons().version
				info.Author.Name = "Lucide contributors"
				info.Author.URL = "https://lucide.dev"
				info.License.Title = "ISC / Feather MIT"
				info.License.URL = "https://lucide.dev/license"
			} else if pack != nil {
				info = pack.Info
			}
			batch = append(batch, bagCollection{prefix: k.Prefix, info: info, pkg: uniqueName(packages, "icons"+strings.ReplaceAll(k.Prefix, "-", ""), "")})
		}
		set := &batch[len(batch)-1]
		item := bagItem{IconKey: k, symbol: uniqueName(symbols, k.Prefix+"-"+k.ID, "--")}
		switch {
		case k.Prefix == "lucide":
			raw := availableIcons().item(k.ID).Source
			if raw == "" {
				item.problem = "Unknown Lucide icon"
			} else {
				d, err := (drawing{raw: raw, mono: true}).parse()
				if err != nil {
					item.problem = err.Error()
				} else {
					item.drawing = d
				}
			}
		case pack == nil || pack.Prefix != k.Prefix:
			item.problem = "Unavailable offline · Load collection to export"
		default:
			d, err := pack.draw(k.ID)
			if err != nil {
				item.problem = err.Error()
			} else {
				item.drawing = d
				if strings.TrimSpace(set.info.Author.Name) == "" || strings.TrimSpace(set.info.license()) == "" || strings.TrimSpace(set.info.License.URL) == "" {
					item.problem = "Missing author or license information"
				}
			}
		}
		if item.problem != "" {
			problems = append(problems, key+": "+item.problem)
		}
		set.items = append(set.items, item)
	}
	if len(problems) != 0 {
		return batch, errors.New(strings.Join(problems, "\n"))
	}
	return batch, nil
}
func (b iconBatch) goCode() string {
	var out strings.Builder
	out.WriteString("package icons\n\nimport (\n\t\"sync\"\n\n\t\"github.com/egoist/mygo/ui\"\n)\n")
	fmt.Fprintf(&out, "\nconst Attribution = %s\n", strconv.Quote(b.attribution()))
	used := map[string]bool{"Attribution": true}
	for _, set := range b {
		for _, item := range set.items {
			var name string
			for word := range strings.SplitSeq(item.Prefix+"-"+item.ID, "-") {
				name += strings.ToUpper(word[:1]) + word[1:]
			}
			name = uniqueName(used, name, "")
			kind := "Image"
			if item.mono {
				kind = "Icon"
			}
			fmt.Fprintf(&out, "\n// %s · ui.%s(%s())\nvar %s = sync.OnceValue(func() *ui.SVG {\n\treturn ui.MustParseSVG([]byte(%s))\n})\n", item.String(), kind, name, name, strconv.Quote(item.raw))
		}
	}
	return out.String()
}

func (set bagCollection) command() string {
	pkg := set.pkg
	return fmt.Sprintf("go run github.com/Cyenoch/mygoicons/cmd/iconify -input %s-subset.json -out ./internal/%s/icons_gen.go -package %s -icons %s", set.prefix, pkg, pkg, strings.Join(set.ids(), ","))
}

func (set bagCollection) subset() ([]byte, error) {
	icons := map[string]any{}
	for _, item := range set.items {
		dec := xml.NewDecoder(strings.NewReader(item.raw))
		token, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var fields []string
		for _, attr := range token.(xml.StartElement).Attr {
			if attr.Name.Local == "viewBox" {
				fields = strings.Fields(attr.Value)
				break
			}
		}
		if len(fields) != 4 {
			return nil, fmt.Errorf("invalid viewBox for %s", item.String())
		}
		icon := map[string]any{"body": strings.TrimSuffix(item.raw[dec.InputOffset():], "</svg>")}
		for i, key := range []string{"left", "top", "width", "height"} {
			value, err := strconv.ParseFloat(fields[i], 64)
			if err != nil {
				return nil, err
			}
			icon[key] = value
		}
		icons[item.ID] = icon
	}
	return json.Marshal(map[string]any{"prefix": set.prefix, "icons": icons, "attribution": set.attribution()})
}
