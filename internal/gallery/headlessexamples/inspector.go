package headlessexamples

import (
	"fmt"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

func Inspector() {
	hidden := ui.NewSignal(false)
	zoom := ui.NewSignal(mobile.Zoom{Scale: 1})
	fill := ui.NewSignal(s.Hex("#6856d9"))
	radius := ui.NewSignal(26.0)

	canvas := func() {
		headless.PanZoom("Icon canvas", zoom, mobile.ZoomOptions{Min: .5}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Box().Style(s.Size(112), s.Background(fill), s.Radius(func() float32 { return float32(radius.Get()) }),
					s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(lucide.Layers()).Style(s.Size(60), s.TextColor(s.Hex("#ffffff")))
				})
			})
		}).Style(s.Background(s.Palette.SurfaceHover), s.Focused(s.Background(s.Palette.Selection)), s.Radius(10))
	}
	properties := func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(280), s.Height(s.Fill), s.AlignSelf(s.Center),
			s.Justify(s.Center), s.PaddingX(14), s.Gap(14)).Children(func() {
			picker := headless.ColorPicker(fill, "Icon fill")
			picker.Root.Style(s.Gap(10)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("Fill").Style(s.FontWeight(s.Medium))
					picker.HexInput().Style(s.Width(108), s.Height(32), s.PaddingX(8), s.Radius(7),
						s.Background(s.Palette.Background), s.Focused(s.Background(s.Palette.Selection)))
				})
				ui.Row().Style(s.Justify(s.SpaceBetween)).Children(func() {
					for _, swatch := range []struct{ name, hex string }{
						{"Iris", "#6856d9"}, {"Ocean", "#2674cd"}, {"Pine", "#108273"}, {"Coral", "#d54c58"}, {"Slate", "#425069"},
					} {
						color := s.Hex(swatch.hex)
						picker.Swatch(swatch.name, color).Style(s.Size(28), s.Radius(14), s.Background(color),
							s.BorderWidth(2), s.BorderColor(s.Transparent), s.Checked(s.BorderColor(s.Palette.Text)),
							s.Focused(s.BorderColor(s.Palette.Accent)))
					}
				})
			})
			field := headless.ScrubInput(radius, 0, 56, 1, "Corner radius", ui.ScrubOptions{})
			field.Root.Style(s.Height(36), s.PaddingX(8), s.Gap(6), s.Radius(8),
				s.Background(s.Palette.Background), s.FocusWithin(s.Background(s.Palette.Selection))).Children(func() {
				field.Handle().Style(s.PaddingY(6), s.Hover(s.TextColor(s.Palette.Accent)),
					s.When(field.Scrubbing, s.TextColor(s.Palette.Accent))).Children(func() { ui.Text("↔ Radius") })
				field.Input().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.TextAlign(s.End))
				ui.Text("px").Style(s.TextColor(s.Palette.TextMuted))
			})
		})
	}

	root := ui.Column().Style(s.Width(s.Fill), s.Gap(10))
	size := root.Size()
	root.Children(func() {
		tools := headless.FloatingPanel(ui.NewSignal(false), ui.NewSignal(ui.Rect{X: 80, Y: 130, W: 216, H: 132}), ui.Size{Width: 190, Height: 120})
		tools.Portal(func(box, move, resize ui.Element) {
			box.Style(s.Background(s.Palette.Surface), s.Gap(8), s.Padding(12), s.Radius(12), s.Shadow(s.BoxShadow{Y: 6, Blur: 22, Color: s.RGBA(0, 0, 0, .25)}))
			move.Style(s.Height(26)).Children(func() { tools.Title("Zoom").Style(s.FontWeight(s.Semibold)) })
			ui.Row().Style(s.Gap(6)).Children(func() {
				for _, scale := range []float32{.5, 1, 2} {
					ui.Button(fmt.Sprintf("%.0f%%", scale*100)).OnClick(func() { zoom.Set(mobile.Zoom{Scale: scale}) })
				}
			})
			tools.Close("Done").Style(s.AlignSelf(s.Start), s.Padding(4, 8)).Children(func() { ui.Text("Done") })
			resize.Style(s.Position(s.Absolute), s.Right(6), s.Bottom(6), s.Size(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Text("↘") })
		})
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			headless.Button("Reset zoom").Style(s.Padding(7, 10), s.Radius(8), s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Focused(s.Background(s.Palette.Selection))).OnClick(func() { zoom.Set(mobile.Zoom{Scale: 1}) }).Children(func() {
				ui.Text(func() string { return fmt.Sprintf("↺ %.0f%%", zoom.Get().Scale*100) })
			})
			tools.Trigger("Zoom tools").Style(s.Padding(6), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() { ui.Icon(lucide.Maximize()).Style(s.Size(16)) })
			ui.Button("Properties").Expanded(func() bool { return !hidden.Get() }).OnClick(func() { hidden.Set(!hidden.Peek()) })
		})
		ui.DynamicOn(func() bool { return size.Get().Width < 440 }, func(compact bool) {
			if compact {
				headless.SplitPane(ui.NewSignal[float32](164), headless.SplitOptions{
					Vertical: true, Second: true, Collapsed: hidden.Get, Reset: 164,
					Limits: ui.SplitLimits{FirstMin: 140, SecondMin: 152},
					Style:  []s.Attr{s.Height(348), s.Grow(0)},
				}, canvas, properties)
				return
			}
			headless.Inspector(headless.PaneOptions{
				Collapsed: hidden, Reset: 216, Limits: ui.SplitLimits{FirstMin: 216, SecondMin: 196, SecondMax: 280},
			}, canvas, properties).Style(s.Height(208), s.Grow(0))
		})
	})
}
