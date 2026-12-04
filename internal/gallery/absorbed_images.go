package gallery

import (
	"image"
	"image/color"
	"sync"

	"github.com/egoist/mygo/ui"
)

// demoPicture is one generated bitmap the image demos keep per window.
type demoPicture struct {
	Label  string
	Source ui.ImageSource
}

type demoGradient struct {
	label string
	rgba  *image.RGBA
}

// demoGradients computes the three 480x300 gradient RGBA images once. Sharing
// only the immutable pixel buffers globally avoids regenerating gradients per
// window while keeping mutable *ui.Bitmap caches isolated per State.
var demoGradients = sync.OnceValue(func() []demoGradient {
	return []demoGradient{
		{"Dawn", gradientRGBA(color.RGBA{255, 190, 120, 255}, color.RGBA{214, 80, 118, 255})},
		{"Lagoon", gradientRGBA(color.RGBA{96, 208, 196, 255}, color.RGBA{40, 92, 190, 255})},
		{"Dusk", gradientRGBA(color.RGBA{150, 120, 232, 255}, color.RGBA{28, 30, 72, 255})},
	}
})

// demoPictures returns the window-owned demo bitmaps retained in s. ui.Bitmap
// caches downscaled mip levels on the drawing thread without locking, so each
// window and parallel ui.Tester owns its own Bitmap wrappers.
func demoPictures(s *State) []demoPicture {
	slot := StateOf[[]demoPicture](s, "demo-pictures")
	if *slot == nil {
		grads := demoGradients()
		pics := make([]demoPicture, len(grads))
		for i, g := range grads {
			pics[i] = demoPicture{Label: g.label, Source: ui.NewBitmap(g.rgba)}
		}
		*slot = pics
	}
	return *slot
}

// gradientRGBA blends from one corner color to the opposite one.
func gradientRGBA(from, to color.RGBA) *image.RGBA {
	const w, h = 480, 300
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	mix := func(a, b uint8, k float64) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*k) }
	for y := range h {
		for x := range w {
			k := (float64(x)/w + float64(y)/h) / 2
			img.SetRGBA(x, y, color.RGBA{mix(from.R, to.R, k), mix(from.G, to.G, k), mix(from.B, to.B, k), 255})
		}
	}
	return img
}
