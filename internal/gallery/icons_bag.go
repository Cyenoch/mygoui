package gallery

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (store iconStore) libraryActions(key, label string, size float32) {
	for _, a := range []struct {
		label string
		icon  *ui.SVG
		ids   *ui.Signal[[]string]
	}{{"Favorite ", lucide.Star(), store.favorites}, {"Bag ", lucide.ShoppingBag(), store.bag}} {
		ui.ButtonBase().Role(ui.RoleButton).Label(a.label+label).Style(s.Size(size), s.Align(s.Center), s.Justify(s.Center), s.Radius(7), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(func() bool { return slices.Contains(a.ids.Get(), key) }, s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))).OnClick(func() { a.ids.Set(toggleID(a.ids.Peek(), key)) }).Children(func() { ui.Icon(a.icon).Style(s.Size(16)) })
	}
}

func (b iconBatch) filename() string {
	if len(b) == 1 {
		return b[0].prefix
	}
	return "icons"
}

func (v *iconStudio) bagDrawer(open *ui.Signal[bool]) {
	ui.DynamicOn(func() bool { return v.window.Size().Get().Width < 600 }, func(phone bool) {
		opts := kit.ModalOptions{Side: kit.DrawerLeft, Title: "Icon Bag", Label: "Bag contents", Style: []s.Attr{s.Width(420), s.Overflow(s.Clip)}}
		if phone {
			opts.Style = []s.Attr{s.Width(s.Fill), s.Height(func() float32 { return v.window.Size().Get().Height * .94 }), s.Overflow(s.Clip)}
			kit.Sheet(open, opts, v.bagContents)
		} else {
			kit.Drawer(open, opts, v.bagContents)
		}
	})
}

func (v *iconStudio) bagContents() {
	ui.DynamicOn(func() string { return strings.Join(v.bag.Get(), "\n") }, func(_ string) {
		keys := v.bag.Peek()
		if len(keys) == 0 {
			ui.Text("Your bag is empty")
			return
		}
		if len(localIDs(keys, "lucide")) == len(keys) {
			batch, err := prepareBag(keys, nil)
			v.renderBag(batch, err)
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		ui.OnCleanup(cancel)
		type result struct {
			batch iconBatch
			err   error
		}
		data := ui.NewSignal((*result)(nil))
		ui.DynamicOn(data.Get, func(r *result) {
			if r == nil {
				ui.Text("Checking sources…")
				return
			}
			v.renderBag(r.batch, r.err)
		})
		go func() {
			packs := map[string]*iconPack{v.prefix: v.pack}
			for _, key := range keys {
				if ctx.Err() != nil {
					return
				}
				k, ok := parseKey(key)
				if !ok || k.Prefix == "lucide" {
					continue
				}
				if _, ok := packs[k.Prefix]; ok {
					continue
				}
				packs[k.Prefix] = nil
				if b, _, err := cached(k.Prefix); err == nil && b != nil {
					if p, err := decodePack(k.Prefix, b); err == nil {
						packs[k.Prefix] = p
					}
				}
			}
			batch, err := prepareBag(keys, packs)
			v.window.Post(func() {
				if ctx.Err() == nil {
					data.Set(&result{batch, err})
				}
			})
		}()
	})
}

func (v *iconStudio) renderBag(batch iconBatch, problem error) {
	pure := len(batch) == 1 && batch[0].prefix == "lucide"
	var keys []string
	items := make(map[string]bagItem)
	for _, set := range batch {
		for _, item := range set.items {
			key := item.String()
			keys = append(keys, key)
			items[key] = item
		}
	}
	list := ui.List(keys, func(key string) string { return key }, func(key string, row ui.ListRow) {
		item := items[key]
		row.Element().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(0, 6))
		var d drawing
		if item.raw != "" {
			d, _ = (drawing{raw: item.raw, mono: item.mono, plate: item.plate}).parse()
		}
		sampleGraphic(d, 25)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Start), s.Gap(3)).Children(func() {
			ui.Text(key).Style(s.FontSize(14), s.SingleLine(true), s.Width(s.Fill))
			if item.problem != "" {
				ui.Text(item.problem).Style(s.FontSize(12), s.NoWrap(false), s.Width(s.Fill))
				return
			}
			ui.Text(item.Prefix).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Background(s.Palette.SurfacePressed), s.Radius(5), s.Padding(2, 6), s.SingleLine(true))
		})
		label := key
		if pure {
			label = item.ID
		}
		v.tool("Remove "+label, lucide.X(), nil, func() { v.bag.Set(toggleID(v.bag.Peek(), key)) })
	}).RowHeight(58).Style(s.Width(s.Fill), s.Height(func() float32 { return min(float32(len(items)*58), v.window.Size().Get().Height*.38) }))
	iconScrollFade(list.Element, true)
	if problem != nil {
		ui.Text("Export blocked").Style(s.FontWeight(600))
		ui.Text(problem.Error()).Selectable().Style(s.FontSize(13), s.NoWrap(false), s.Width(s.Fill))
	} else {
		v.exportActions(batch, pure)
	}
	kit.Separator()
	v.button("Clear bag", func() {
		previous := v.bag.Peek()
		v.bag.Set(nil)
		v.window.AddToast(ui.Toast{ID: "bag-clear", Title: "Bag cleared", Action: "Undo", OnAction: func() { v.bag.Set(appendIDs(previous, v.bag.Peek()...)) }})
	})
}

func (v *iconStudio) exportActions(batch iconBatch, pure bool) {
	fail := func(err error) {
		v.window.AddToast(ui.Toast{Title: "Export failed", Description: err.Error(), Type: "error"})
	}
	ids := localIDs(v.bag.Peek(), "lucide")
	sprite := func(download bool) {
		src, err := batch.sprite()
		if err != nil {
			fail(err)
			return
		}
		if download {
			downloadSVG(batch.filename()+".svg", src)
		} else {
			v.copy("SVG sprite", src, "")
		}
	}
	kit.Separator()
	ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Wrap(true), s.Width(s.Fill)).Children(func() {
		v.button("Copy Go package", func() {
			if pure {
				v.copy("Go package", availableIcons().bagCode(ids), "")
				return
			}
			v.copy("Go package", batch.goCode(), "")
		})
		if pure {
			v.button("Copy -icons", func() { v.copy("subset flags", "-icons "+strings.Join(ids, ","), "") })
		}
		v.button("Copy SVG sprite", func() { sprite(false) })
		v.button("Download sprite", func() { sprite(true) })
		v.zipButton(batch)
	})
	if pure {
		return
	}
	kit.Separator()
	ui.Text("Iconify CLI").Style(s.FontSize(15), s.FontWeight(600))
	for _, set := range batch {
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.Text(fmt.Sprintf("%s · %s · %s", set.prefix, set.info.Author.Name, set.info.license())).Style(s.Width(s.Fill), s.NoWrap(false), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				v.button("Save subset JSON", func() {
					b, err := set.subset()
					if err != nil {
						fail(err)
						return
					}
					downloadSVG(set.prefix+"-subset.json", string(b))
				}).Label("Save " + set.prefix + " subset JSON")
				v.button("Copy command", func() { v.copy("command", set.command(), "") }).Label("Copy " + set.prefix + " command")
			})
		})
	}
}
