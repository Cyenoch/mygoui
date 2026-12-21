package gallery

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

const (
	maxDirectory = 2 << 20
	maxPack      = 32 << 20
)

type collectionInfo struct {
	Name, Category, Version string
	Author                  struct{ Name, URL string }
	License                 struct{ Title, SPDX, URL string }
	Samples                 []string
	Total                   int
	Palette, Hidden         bool
}

func (i collectionInfo) valid() bool {
	return len(i.Name) <= 256 && len(i.Author.Name) <= 256 && len(i.License.Title) <= 256 && len(i.License.SPDX) <= 256 && len(i.Category) <= 256 && len(i.Version) <= 128 && i.Total >= 0
}
func (i collectionInfo) license() string {
	if i.License.SPDX != "" {
		return i.License.SPDX
	}
	return i.License.Title
}

type iconData struct {
	Left, Top, Width, Height *float64
	HFlip, VFlip             bool
	Rotate                   int
	Hidden                   *bool
	Body, Parent             string
}
type iconPack struct {
	iconData
	Prefix             string
	Info               collectionInfo
	LastModified       int64
	Icons, Aliases     map[string]iconData
	Categories         map[string][]string
	Prefixes, Suffixes map[string]string
	Themes             map[string]struct{ Title, Prefix, Suffix string }
	NotFound           []string `json:"not_found"`
}

func decodePack(prefix string, data []byte) (*iconPack, error) {
	return decodeIconSet(prefix, data, false)
}

func decodeIconSet(prefix string, data []byte, preview bool) (*iconPack, error) {
	var p iconPack
	if len(data) > maxPack {
		return nil, errors.New("icon set exceeds 32 MiB")
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	empty := len(p.Icons) == 0 && !(preview && len(p.NotFound) > 0)
	if !validPrefix(prefix) || p.Prefix != prefix || empty || len(p.Icons)+len(p.Aliases) > 50000 || len(p.Categories)+len(p.Prefixes)+len(p.Suffixes)+len(p.Themes) > 512 {
		return nil, errors.New("invalid icon set: " + prefix)
	}
	if !p.Info.valid() {
		return nil, errors.New("oversized collection metadata")
	}
	memberships := 0
	for title, ids := range p.Categories {
		memberships += len(ids)
		if len(title) > 256 || memberships > 250000 {
			return nil, errors.New("excessive icon categories")
		}
	}
	for _, variants := range []map[string]string{p.Prefixes, p.Suffixes} {
		for key, title := range variants {
			if len(key) > 256 || len(title) > 128 {
				return nil, errors.New("oversized variant")
			}
		}
	}
	for _, theme := range p.Themes {
		if len(theme.Title) > 256 {
			return nil, errors.New("oversized theme")
		}
	}
	if p.Info.Name == "" {
		p.Info.Name = prefix
	}
	for id, ic := range p.Icons {
		if !validID(id) || ic.Parent != "" {
			return nil, fmt.Errorf("invalid icon: %q", id)
		}
	}
	for id, a := range p.Aliases {
		if _, dup := p.Icons[id]; dup || !validID(id) || a.Body != "" || a.Parent == "" {
			return nil, fmt.Errorf("invalid alias: %q", id)
		}
		if _, err := p.resolve(id); err != nil {
			return nil, err
		}
	}
	return &p, nil
}
func (ic *iconData) inherit(parent iconData) {
	if ic.Left == nil {
		ic.Left = parent.Left
	}
	if ic.Top == nil {
		ic.Top = parent.Top
	}
	if ic.Width == nil {
		ic.Width = parent.Width
	}
	if ic.Height == nil {
		ic.Height = parent.Height
	}
	if ic.Hidden == nil {
		ic.Hidden = parent.Hidden
	}
	ic.HFlip = ic.HFlip != parent.HFlip
	ic.VFlip = ic.VFlip != parent.VFlip
	ic.Rotate = (ic.Rotate + parent.Rotate%4 + 4) % 4
}
func (p *iconPack) resolve(id string) (iconData, error) {
	var ic iconData
	var chain [64]string
	for depth := 0; ; depth++ {
		if base, ok := p.Icons[id]; ok {
			ic.Body = base.Body
			ic.inherit(base)
			ic.inherit(p.iconData)
			return ic, nil
		}
		alias, ok := p.Aliases[id]
		if !ok || depth == len(chain) || slices.Contains(chain[:depth], id) {
			return iconData{}, fmt.Errorf("invalid alias chain at %q", id)
		}
		chain[depth] = id
		ic.inherit(alias)
		id = alias.Parent
	}
}
func (p *iconPack) draw(id string) (drawing, error) {
	d, err := p.sanitized(id)
	if err != nil {
		return drawing{}, err
	}
	return d.parse()
}

func (p *iconPack) sanitized(id string) (drawing, error) {
	ic, err := p.resolve(id)
	if err != nil {
		return drawing{}, err
	}
	value := func(v *float64, fallback float64) float64 {
		if v != nil {
			return *v
		}
		return fallback
	}
	box := viewBox{value(ic.Left, 0), value(ic.Top, 0), value(ic.Width, 16), value(ic.Height, 16)}
	d, err := sanitizeDrawing(ic.Body, box, p.Info.Palette)
	if err != nil {
		return drawing{}, err
	}
	a := iconStyle{x: 1, y: 1, angle: ic.Rotate * 90}
	if ic.HFlip && ic.VFlip {
		a.angle = (a.angle + 180) % 360
	} else if ic.HFlip {
		a.x = -1
	} else if ic.VFlip {
		a.y = -1
	}
	if a.angle == 0 && a.x == 1 && a.y == 1 {
		return d, nil
	}
	return d.styled(a), nil
}
func (p *iconPack) variant(id string) string {
	if len(p.Prefixes)+len(p.Suffixes) == 0 {
		best, title := -1, ""
		for _, t := range p.Themes {
			if n := len(t.Prefix) + len(t.Suffix); n > best && strings.HasPrefix(id, t.Prefix) && strings.HasSuffix(id, t.Suffix) {
				best, title = n, t.Title
			}
		}
		return title
	}
	pre, post := "", ""
	for key := range p.Prefixes {
		if len(key) > len(pre) && strings.HasPrefix(id, key+"-") {
			pre = key
		}
	}
	for key := range p.Suffixes {
		if len(key) > len(post) && strings.HasSuffix(id, "-"+key) {
			post = key
		}
	}
	return strings.TrimSpace(p.Prefixes[pre] + " " + p.Suffixes[post])
}
func (p *iconPack) index() *iconIndex {
	labels := map[string]string{}
	groups := map[string][]string{}
	for title, ids := range p.Categories {
		key := fmt.Sprintf("c-%x", title)
		labels[key] = title
		for _, id := range ids {
			groups[id] = append(groups[id], key)
		}
	}
	items := make([]iconcatalog.Item, 0, len(p.Icons))
	synonyms := map[string][]string{}
	add := func(id string) {
		ic, _ := p.resolve(id)
		if ic.Hidden != nil && *ic.Hidden {
			return
		}
		cats := groups[id]
		var tags []string
		if variant := p.variant(id); variant != "" {
			key := fmt.Sprintf("v-%x", variant)
			labels[key] = variant
			cats = append(cats, key)
		}
		slices.Sort(cats)
		cats = slices.Compact(cats)
		for _, key := range cats {
			tags = append(tags, labels[key])
		}
		items = append(items, iconcatalog.Item{ID: id, Name: id, Categories: cats, Tags: tags})
	}
	for id := range p.Icons {
		add(id)
	}
	for id, a := range p.Aliases {
		if a == (iconData{Parent: a.Parent}) && len(groups[id]) == 0 && p.variant(id) == p.variant(a.Parent) {
			if base, ok := p.Icons[a.Parent]; ok && (base.Hidden == nil || !*base.Hidden) {
				synonyms[a.Parent] = append(synonyms[a.Parent], id)
				continue
			}
		}
		add(id)
	}
	for i := range items {
		items[i].Aliases = synonyms[items[i].ID]
	}
	slices.SortFunc(items, func(a, b iconcatalog.Item) int { return strings.Compare(a.ID, b.ID) })
	c := newIndex(items, p.Prefix, p.Info.Version, p.Info.license())
	c.pack = p
	c.labels = labels
	return c
}
