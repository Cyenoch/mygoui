package gallery

import (
	"fmt"
	"slices"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func hexColor(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

func (v *iconStudio) previewInk() s.Color {
	if v.color.Get() == (s.Color{}) {
		switch v.background.Get() {
		case "Light":
			return kit.Palette(false, kit.Neutral).Foreground
		case "Dark":
			return kit.Palette(true, kit.Neutral).Foreground
		}
	}
	return v.ink()
}

func (v *iconStudio) style() iconStyle {
	return iconStyle{size: int(v.size.Get()), stroke: v.stroke.Get(), color: hexColor(v.previewInk()), angle: v.angle.Get(), x: v.x.Get(), y: v.y.Get()}
}

func (v *iconStudio) button(label string, click func()) ui.Element {
	return kit.Button(label, kit.ButtonOptions{Variant: kit.Secondary, Size: kit.Small}).Style(s.Padding(0, 10), s.When(func() bool { return v.window.Size().Get().Width < 600 }, s.MinHeight(44), s.MinWidth(44))).OnClick(click)
}

func (v *iconStudio) options(values []string, selected *ui.Signal[string]) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
		for _, option := range values {
			v.button(option, func() { selected.Set(option) }).Style(s.When(func() bool { return option == selected.Get() }, s.Background(s.Palette.SurfacePressed), s.BorderColor(s.Palette.Text)))
		}
	})
}

func slider(label string, value *ui.Signal[float64], minValue, maxValue float64) {
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Width(s.Fill)).Children(func() {
		ui.Text(label).Style(s.FontSize(13))
		kit.Slider(value, kit.NumberOptions{Label: label, Min: minValue, Max: maxValue, Step: 1, Style: []s.Attr{s.Grow(1), s.Basis(0), s.MinWidth(60), s.Height(44)}})
		ui.Text(func() string { return fmt.Sprintf("%d px", int(value.Get())) }).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(s.Palette.TextMuted))
	})
}

func (v *iconStudio) appearance(id string) {
	ui.Column().BaseStyle(s.Width(s.Fill), s.Gap(8), s.Padding(4), s.NoShrink(true)).Children(func() {
		slider("Size", v.size, 16, 48)
		if v.pack != nil {
			if id == "" || !v.previewFor(id).mono {
				return
			}
		}
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Wrap(true), s.Width(s.Fill)).Children(func() {
			v.button("Auto", func() { v.color.Set(s.Color{}) })
			for _, hex := range []string{"#2563eb", "#7c3aed", "#e11d48", "#059669"} {
				ui.ButtonBase().Role(ui.RoleButton).Label(hex).Style(s.Size(36), s.Align(s.Center), s.Justify(s.Center), s.When(func() bool { return v.window.Size().Get().Width < 600 }, s.Size(44))).OnClick(func() { v.color.Set(s.Hex(hex)) }).Children(func() { ui.Box().Style(s.Background(s.Hex(hex)), s.Size(22), s.Radius(11)) })
			}
			// The picker needs a real alpha channel even while Auto follows the theme.
			picked := ui.NewSignal(ui.Untrack(v.ink))
			ui.Watch(v.ink, func(c, _ s.Color) { picked.Set(c) })
			ui.Watch(picked.Get, func(c, _ s.Color) {
				if c != v.ink() {
					v.color.Set(c)
				}
			})
			kit.ColorWell(picked, "Custom color", s.Height(44))
		})
		field := ui.NewSignal("")
		ui.Watch(v.ink, func(c, _ s.Color) { field.Set(hexColor(c)) })
		apply := func() {
			c, err := s.ParseHex(field.Get())
			if err != nil {
				v.window.AddToast(ui.Toast{Title: "Invalid hex color", Type: "error"})
				return
			}
			v.color.Set(c)
		}
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Align(s.Center)).Children(func() {
			kit.TextInput(field, kit.InputOptions{Label: "Hex color", Style: []s.Attr{s.Grow(1), s.Height(44)}}).OnSubmit(apply)
			v.button("Apply", apply)
		})
		ui.Show(func() bool {
			current := id
			if current == "" {
				current = v.state.iconID.Get()
			}
			if v.pack != nil {
				return v.previewFor(current).stroke != ""
			}
			return current == "" || hasStroke(v.item(current))
		}, func() {
			ui.Text("Stroke width").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			if v.pack != nil {
				v.button("Default · "+v.previewFor(id).stroke, func() { v.stroke.Set("") })
			}
			v.options([]string{"1", "1.5", "2", "2.5", "3"}, v.stroke)
		}, func() {
			if v.pack == nil {
				ui.Text("Fill only").Style(s.FontSize(12))
			}
		})
	})
}

func (v *iconStudio) inspector(id string, docked bool) {
	if id == "" {
		return
	}
	ic := v.item(id)
	ic.ID = id
	key := v.prefix + ":" + id
	closePanel := func() { v.state.iconID.Set("") }
	panel := ui.Column().BaseStyle(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
	if docked {
		panel.Style(s.Width(320), s.Grow(0), s.NoShrink(true), s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
	}
	panel.Children(func() {
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Center), s.Gap(5), s.Padding(10, 12), s.NoShrink(true)).Children(func() {
			ui.Text(ic.ID).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(17), s.FontWeight(600))
			v.tool("Favorite", lucide.Star(), func() bool { return slices.Contains(v.favorites.Get(), key) }, func() { v.favorites.Set(toggleID(v.favorites.Get(), key)) })
			v.tool("Toggle bag", lucide.ShoppingBag(), func() bool { return slices.Contains(v.bag.Get(), key) }, func() { v.bag.Set(toggleID(v.bag.Peek(), key)) })
			v.tool("Close inspector", lucide.X(), nil, closePanel)
		})
		scroll := ui.ScrollView().BaseStyle(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Scroll))
		iconScrollFade(scroll, !docked)
		scroll.Children(func() {
			ui.Column().BaseStyle(s.Width(s.Fill), s.Padding(0, 16, 24, 16), s.Gap(12)).Children(func() {
				if ic.Legacy {
					ui.Text("Legacy").Style(s.FontWeight(600), s.FontSize(13))
				}
				if v.pack != nil {
					if p := v.previewFor(id); p.err != nil {
						ui.Text("Static preview unavailable").Style(s.FontWeight(600))
						ui.Text(p.err.Error()).Style(s.NoWrap(false))
						v.button("Copy ID", func() { v.copy("ID", id, id) })
						v.button("Copy "+key, func() { v.copy("ID", key, id) })
						return
					}
				}
				v.preview(ic)
				v.similar(ic)
				kit.Button(v.copyLabel(ic), kit.ButtonOptions{Override: kit.Override{
					Leading: func() { ui.Icon(lucide.Copy()).Style(s.Size(16), s.NoShrink(true)) },
					Content: kit.Slot{Style: []s.Attr{s.NoWrap(false), s.SingleLine(true), s.MinWidth(0), s.Shrink(1)}},
				}}).Label("Copy "+v.copyLabel(ic)).Style(s.Width(s.Fill), s.Height(44), s.Padding(0, 6)).OnClick(func() { v.copyGo(ic) })
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(6)).Children(func() {
					for _, format := range []string{"MyGo", "Raw SVG", "Styled SVG", "ID", v.prefix + ":ID"} {
						v.button(format, func() { v.copy(format, v.source(ic, format), id) })
					}
					v.tool("Download SVG", lucide.Download(), nil, func() {
						if v.pack != nil {
							downloadSVG(v.prefix+"-"+id+".svg", v.source(ic, "Styled SVG"))
							return
						}
						downloadSVG(id+".svg", v.licenseComment()+v.style().svg(ic))
					})
				})
				source, appearance := ui.NewSignal(false), ui.NewSignal(false)
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Children(func() {
					v.button("Source", func() { source.Set(!source.Get()) })
					v.button("Appearance", func() { appearance.Set(!appearance.Get()) })
				})
				ui.Show(source.Get, func() {
					format := ui.NewSignal("Styled SVG")
					v.options([]string{"Styled SVG", "Raw SVG", "MyGo"}, format)
					ui.Text(func() string { return v.source(ic, format.Get()) }).Selectable().Style(s.FontSize(12), s.Width(s.Fill), s.NoWrap(false))
				})
				ui.Show(appearance.Get, func() { v.appearance(id) })
				kit.Separator()
				ui.Text(v.title()+" "+v.version+"  ·  "+v.credit()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				for _, group := range []struct {
					name   string
					values []string
				}{{"Categories", ic.Categories}, {"Tags", ic.Tags}} {
					if len(group.values) == 0 || v.pack != nil && group.name == "Tags" {
						continue
					}
					ui.Text(group.name).Style(s.FontSize(13), s.FontWeight(600))
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Wrap(true), s.Width(s.Fill)).Children(func() {
						for _, value := range group.values {
							v.button(v.category(value), func() {
								if group.name == "Tags" {
									v.state.iconQuery.Set(value)
								} else {
									v.state.iconGroup.Set(value)
								}
								closePanel()
							}).Style(s.Radius(16))
						}
					})
				}
			})
		})
	})
}

func (v *iconStudio) source(ic iconcatalog.Item, format string) string {
	if v.pack != nil {
		return v.dynamicSource(ic.ID, format)
	}
	switch format {
	case "Raw SVG":
		return ic.Source
	case "Styled SVG":
		return v.style().svg(ic)
	case "MyGo":
		return v.style().goCode(ic)
	case "ID":
		return ic.ID
	default:
		return "lucide:" + ic.ID
	}
}

func (v *iconStudio) preview(ic iconcatalog.Item) {
	ui.DynamicOn(v.background.Get, func(bg string) {
		color := s.Hex("#fafafa")
		if bg == "Dark" {
			color = s.Hex("#171717")
		} else if bg == "Checkerboard" {
			color = s.Palette.Surface
		}
		canvas := ui.Box().Label("Icon preview").Style(s.Width(s.Fill), s.Height(func() float32 { return max(184, float32(v.zoom.Get())+20) }), s.Align(s.Center), s.Justify(s.Center), s.Background(color), s.Overflow(s.Clip))
		if bg == "Checkerboard" {
			canvas.Draw(func(p *ui.Painter, r ui.Rect) {
				for y := float32(0); y < r.H; y += 12 {
					for x := float32(0); x < r.W; x += 12 {
						if int(x+y)%24 == 0 {
							p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: min(12, r.W-x), H: min(12, r.H-y)}, s.Palette.SurfacePressed, 0)
						}
					}
				}
			})
		}
		canvas.Children(func() {
			var plate iconPlate
			if v.pack != nil {
				plate = v.previewFor(ic.ID).plate
			}
			isDarkCanvas := func() bool {
				switch bg {
				case "Dark":
					return true
				case "Light":
					return false
				default:
					return v.tokens().Dark
				}
			}
			renderIconWithPlate(plate, isDarkCanvas, 12, 14, func() {
				ui.Box().Style(s.Rotate(func() float32 { return float32(v.angle.Get()) })).Children(func() {
					v.graphic(ic).Style(s.Size(func() float32 { return float32(v.zoom.Get()) }), s.TextColor(v.previewInk), s.ScaleX(func() float32 { return float32(v.x.Get()) }), s.ScaleY(func() float32 { return float32(v.y.Get()) }))
				})
			})
		})
	})
	slider("Zoom", v.zoom, 64, 256)
	v.options([]string{"Light", "Dark", "Checkerboard"}, v.background)
	ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
		v.tool("Rotate", lucide.RotateCw(), nil, func() { v.angle.Set((v.angle.Get() + 90) % 360) })
		ui.Text(func() string { return fmt.Sprintf("%d°", v.angle.Get()) }).Style(s.FontSize(13), s.Grow(1))
		v.tool("Flip horizontal", lucide.FlipHorizontal(), func() bool { return v.x.Get() < 0 }, func() { v.x.Set(-v.x.Get()) })
		v.tool("Flip vertical", lucide.FlipVertical(), func() bool { return v.y.Get() < 0 }, func() { v.y.Set(-v.y.Get()) })
	})
}
