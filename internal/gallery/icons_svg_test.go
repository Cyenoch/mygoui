package gallery

import (
	"strings"
	"testing"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIconDrawingSafety(t *testing.T) {
	for _, bad := range []string{`<script/>`, `<foreignObject/>`, `<path onclick="x"/>`, `<path OnLoad="x"/>`, `<use href="javascript:alert(1)"/>`, `<use href="http://example.org"/>`, `<use href="data:abc"/>`, `<use href="//example.org"/>`, `<style/>`, `<filter/>`, `<animate/>`, `<set/>`, `<!DOCTYPE svg>`, `<?evil?>`, `<g style="color:red"/>`, `<g xml:base="a"/>`, `<path fill="url(#x) red"/>`, `<path fill="url(#missing)"/>`, `<g id="a"><use href="#a"/></g>`, `<path id="a"/><path id="a"/>`, `<g xmlns="evil"/>`, `<g fill="red" fill="blue"/>`, `<svg/>`, strings.Repeat("<g>", 65) + strings.Repeat("</g>", 65), strings.Repeat("<path/>", 4097), strings.Repeat(" ", 256<<10) + "<g/>"} {
		if _, err := safeDrawing(bad, viewBox{0, 0, 24, 24}, false); err == nil {
			t.Errorf("accepted %.80s", bad)
		}
	}
	good := `<defs><linearGradient id="g"><stop stop-color="#f00"/></linearGradient><clipPath id="c"><rect width="8" height="8"/></clipPath><mask id="m"><circle cx="4" cy="4" r="2" fill="white"/></mask><path id="p" d="M0 0H8V8Z"/></defs><use href="#p" mask="url(#m)" clip-path="url(#c)" fill="url(#g)"/>`
	if d, err := safeDrawing(good, viewBox{0, 0, 24, 24}, false); err != nil || d.mono {
		t.Fatal(err)
	}
}
func TestIconifyInheritance(t *testing.T) {
	data := []byte(`{"prefix":"example","width":24,"top":-4,"icons":{"x":{"body":"<path fill='none' stroke='currentColor' stroke-width='1.5' d='M0 0L4 4'/>","left":-3,"height":25.22}},"aliases":{"a":{"parent":"x","hFlip":true},"x-16-solid":{"parent":"a","vFlip":true,"rotate":3,"left":0}},"suffixes":{"solid":"Solid","16-solid":"Small"}}`)
	p, err := decodePack("example", data)
	if err != nil {
		t.Fatal(err)
	}
	d, err := p.draw("x-16-solid")
	if err != nil || d.box != (viewBox{-4, 0, 25.22, 24}) || !strings.Contains(d.raw, "rotate(90) scale(1 1)") || d.stroke != "1.5" {
		t.Fatal(d, err)
	}
	if p.variant("x-16-solid") != "Small" {
		t.Fatal("wrong suffix")
	}
	p.Aliases["a"] = iconData{Parent: "a"}
	if _, err = p.draw("a"); err == nil {
		t.Fatal("alias cycle accepted")
	}
}

func TestDynamicPreviewPixels(t *testing.T) {
	for _, tc := range []struct {
		body string
		red  bool
	}{
		{`<rect width="24" height="24" fill="currentColor"/>`, false},
		{`<rect width="12" height="24" fill="#ff0000"/><rect x="12" width="12" height="24" fill="currentColor"/>`, true},
	} {
		d, err := safeDrawing(tc.body, viewBox{0, 0, 24, 24}, false)
		if err != nil {
			t.Fatal(err)
		}
		tt := ui.NewTester(func() {
			v := iconStudio{iconIndex: &iconIndex{pack: &iconPack{}}, stroke: ui.NewSignal(""), dynamic: map[string]iconPreview{"sample": {drawing: d}}}
			v.graphic(iconcatalog.Item{ID: "sample"}).Style(s.Size(96), s.TextColor(s.Hex("#00ff00")))
		}, 96, 96)
		img := tt.Image()
		tt.Close()
		a, b := img.RGBAAt(24, 48), img.RGBAAt(72, 48)
		if b.G != 255 || tc.red && a.R != 255 || !tc.red && a.G != 255 {
			t.Fatal(a, b)
		}
	}
}
func TestIconStrokeRules(t *testing.T) {
	for body, width := range map[string]string{
		`<g fill="none" stroke="currentColor" stroke-width="1.5"><path d="M1 1H8"/></g>`:                                  "1.5",
		`<path fill="currentColor" d="M1 1H8V8Z"/>`:                                                                       "",
		`<g fill="none" stroke="currentColor"><path stroke-width="1" d="M1 1H8"/><path stroke-width="2" d="M1 2H8"/></g>`: "",
	} {
		d, err := safeDrawing(body, viewBox{0, 0, 24, 24}, false)
		if err != nil || d.stroke != width {
			t.Fatal(d, err)
		}
	}
}

func TestIconScaleTransforms(t *testing.T) {
	for _, body := range []string{
		`<g transform="translate(24 0) scale(-1 1)"><path fill="currentColor" d="M0 0H8V8Z"/></g>`,
		`<defs><linearGradient id="g" gradientTransform="scale(.5)"><stop stop-color="#f00"/></linearGradient></defs><rect width="8" height="8" fill="url(#g)"/>`,
	} {
		if _, err := safeDrawing(body, viewBox{0, 0, 24, 24}, false); err != nil {
			t.Error(err)
		}
	}
	for _, value := range []string{"scale(1) evil(2)", "scale(1e999)", "scale(1 2 3)", "rotate(1 2)", "scale(1) url(#p)"} {
		if _, err := safeDrawing(`<path transform="`+value+`" d="M0 0H8V8Z"/>`, viewBox{0, 0, 24, 24}, false); err == nil {
			t.Error(value)
		}
	}
}

func TestIconXLinkFragment(t *testing.T) {
	const defs = `<defs><path id="p" d="M0 0H8V8Z"/></defs>`
	d, err := safeDrawing(defs+`<use xlink:href="#p"/>`, viewBox{0, 0, 24, 24}, false)
	if err != nil || !strings.Contains(d.raw, `<use href="#p"`) {
		t.Error(d.raw, err)
	}
	for _, ref := range []string{`<use xmlns:xlink="http://evil" xlink:href="#p"/>`, `<use xlink:href="https://example.org/#p"/>`, `<use xlink:href="#absent"/>`, `<use href="#p" xlink:href="#p"/>`} {
		if _, err := safeDrawing(defs+ref, viewBox{0, 0, 24, 24}, false); err == nil {
			t.Error(ref)
		}
	}
}

func TestIconContrastPlateDetection(t *testing.T) {
	cases := []struct {
		name string
		body string
		want iconPlate
	}{
		{"pure-white-hex", `<path fill="#ffffff" d="M0 0H24V24Z"/>`, plateDark},
		{"pure-white-short", `<path fill="#FFF" d="M0 0H24V24Z"/>`, plateDark},
		{"pure-white-upper-rgb", `<path fill="rgb(255, 255, 255)" d="M0 0H24V24Z"/>`, plateDark},
		{"pure-white-name", `<rect width="24" height="24" fill="white" stroke="#fafafa"/>`, plateDark},
		{"pure-black-hex", `<path fill="#000000" d="M0 0H24V24Z"/>`, plateLight},
		{"pure-black-upper-rgb", `<path stroke="rgb(10, 10, 12)" fill="none" d="M0 0H24V24Z"/>`, plateLight},
		{"white-mask-dark-glyph", `<defs><mask id="m"><rect width="24" height="24" fill="white"/></mask></defs><rect width="24" height="24" fill="#09090b" mask="url(#m)"/>`, plateLight},
		{"current-color-mono", `<path fill="currentColor" d="M0 0H24V24Z"/>`, plateNone},
		{"multicolor-brand", `<rect width="12" height="24" fill="#5FA8D3"/><rect x="12" width="12" height="24" fill="#ffffff"/>`, plateNone},
		{"mid-gray", `<rect width="24" height="24" fill="#808080"/>`, plateNone},
	}
	for _, tc := range cases {
		d, err := safeDrawing(tc.body, viewBox{0, 0, 24, 24}, false)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if d.plate != tc.want {
			t.Errorf("%s: got plate=%v, want %v (raw=%s)", tc.name, d.plate, tc.want, d.raw)
		}
		if strings.Contains(d.raw, "18181b") || strings.Contains(d.raw, "f4f4f5") {
			t.Errorf("%s: backing plate leaked into sanitized SVG XML: %s", tc.name, d.raw)
		}
	}
	for _, raw := range []string{" #FFF ", " RGB(255, 255, 255) ", " White "} {
		if l, ok := parseSVGLuminance(raw); !ok || l <= 0.78 {
			t.Errorf("parseSVGLuminance(%q) = (%v, %v), want > 0.78", raw, l, ok)
		}
	}
	for _, raw := range []string{" #000 ", " RGB(0, 0, 0) ", " Black "} {
		if l, ok := parseSVGLuminance(raw); !ok || l >= 0.08 {
			t.Errorf("parseSVGLuminance(%q) = (%v, %v), want < 0.08", raw, l, ok)
		}
	}
}

func TestIconPlateRenderedVisibilityInLightAndDark(t *testing.T) {
	whiteDraw, err := safeDrawing(`<circle cx="12" cy="12" r="6" fill="#ffffff"/>`, viewBox{0, 0, 24, 24}, false)
	if err != nil || whiteDraw.plate != plateDark {
		t.Fatalf("unexpected white drawing: plate=%v err=%v", whiteDraw.plate, err)
	}
	blackDraw, err := safeDrawing(`<circle cx="12" cy="12" r="6" fill="#000000"/>`, viewBox{0, 0, 24, 24}, false)
	if err != nil || blackDraw.plate != plateLight {
		t.Fatalf("unexpected black drawing: plate=%v err=%v", blackDraw.plate, err)
	}

	renderPlate := func(dark bool, draw drawing, plate iconPlate) (c1, c2 [3]uint8) {
		tt := ui.NewTester(func() {
			bg := s.Hex("#ffffff")
			if dark {
				bg = s.Hex("#09090b")
			}
			ui.Box().BaseStyle(s.Size(96), s.Align(s.Center), s.Justify(s.Center)).
				Style(s.Background(bg)).
				Children(func() {
					v := iconStudio{
						iconIndex: &iconIndex{pack: &iconPack{}},
						stroke:    ui.NewSignal(""),
						dynamic:   map[string]iconPreview{"sample": {drawing: draw}},
					}
					renderIconWithPlate(plate, func() bool { return dark }, 8, 10, func() {
						v.graphic(iconcatalog.Item{ID: "sample"}).Style(s.Size(44))
					})
				})
		}, 96, 96)
		defer tt.Close()
		img := tt.Image()
		// Probe two adjacent 5px checkerboard squares inside the 60x60 plate centered in 96x96 (plate spans [18..78], away from radius=10 corners and center circle [37..59]).
		px1 := img.RGBAAt(23, 22)
		px2 := img.RGBAAt(28, 22)
		return [3]uint8{px1.R, px1.G, px1.B}, [3]uint8{px2.R, px2.G, px2.B}
	}

	// White glyph in light mode gets dark checkerboard plate (distinct low-luminance squares).
	cL1, cL2 := renderPlate(false, whiteDraw, plateDark)
	if cL1[0] > 90 || cL1[1] > 90 || cL1[2] > 90 || cL2[0] > 90 || cL2[1] > 90 || cL2[2] > 90 || cL1 == cL2 {
		t.Fatalf("expected dark checkerboard plate for white glyph in light mode, got c1=%v c2=%v", cL1, cL2)
	}
	// Black glyph in dark mode gets light checkerboard plate (distinct high-luminance squares).
	cD1, cD2 := renderPlate(true, blackDraw, plateLight)
	if cD1[0] < 180 || cD1[1] < 180 || cD1[2] < 180 || cD2[0] < 180 || cD2[1] < 180 || cD2[2] < 180 || cD1 == cD2 {
		t.Fatalf("expected light checkerboard plate for black glyph in dark mode, got c1=%v c2=%v", cD1, cD2)
	}
	// White glyph in dark mode should NOT add a light/checkerboard contrast plate (blends near dark bg).
	cOpp1, cOpp2 := renderPlate(true, whiteDraw, plateDark)
	if cOpp1[0] > 60 || cOpp1[1] > 60 || cOpp1[2] > 60 || cOpp1 != cOpp2 {
		t.Fatalf("white glyph in dark mode should not render contrast plate, got c1=%v c2=%v", cOpp1, cOpp2)
	}
}
