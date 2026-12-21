//go:build !js || !wasm

package gallery

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestIconFilter(t *testing.T) {
	c := desktopIcons
	all := c.filter("", "", nil)
	if len(all.counts) != 45 || len(all.ids) != 2174 || len(c.legacy) != 86 || all.counts["arrows"] != 209 {
		t.Fatal(all.counts, len(all.ids), len(c.legacy))
	}
	got := c.filter("arrow down", "text,design", []string{"search", "a-arrow-down", "arrow-up", "arrow-down"})
	if !slices.Equal(got.ids, []string{"a-arrow-down"}) || got.counts["arrows"] != 1 || got.counts["text"] != 1 || got.counts["design"] != 1 {
		t.Fatal(got)
	}
	if ids := c.filter("magnifier text", "", nil).ids; !slices.Contains(ids, "search") {
		t.Fatal(ids)
	}
}

func TestIconSearch(t *testing.T) {
	c := desktopIcons
	for q, want := range map[string]string{
		"垃圾桶": "trash", "删除": "trash", "设置": "settings", "支付": "credit-card",
		"智能": "sparkles", "人工智能": "sparkles", "安全": "lock", "图表": "chart-bar",
		"home": "house", "bin": "trash", "ai": "sparkles", "arrow up": "arrow-up",
		"^lucide:mail$": "mail", "'home": "house", "删除垃圾桶": "trash", "ArrowRight": "arrow-right",
	} {
		ids := c.filter(q, "", nil).ids
		if len(ids) == 0 || ids[0] != want {
			t.Errorf("%q: %v", q, ids[:min(len(ids), 5)])
		}
	}
	if !slices.Contains(c.filter("pref", "", nil).ids, "settings") {
		t.Error("missing tag prefix")
	}
	scope := []string{"mail", "mail-open", "arrow-up", "arrow-down", "chevron-up", "wifi-off", "wifi", "house"}
	for q, want := range map[string][]string{
		"^mail$": {"mail"}, "^arrow": {"arrow-up", "arrow-down"}, "up$": {"arrow-up", "chevron-up"},
		"arrow | chevron up$": {"arrow-up", "chevron-up"}, "wifi !off": {"wifi"}, "!mail !arrow !chevron !off": {"wifi", "house"},
		"arrow | chevron": {"arrow-up", "arrow-down", "chevron-up"}, "!设置": scope,
		`arrow\ up`: {"arrow-up"}, `\!mail`: nil, "中文未收录": nil, "^other:mail": nil,
	} {
		if got := c.filter(q, "", scope).ids; !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", q, got, want)
		}
	}
}

func TestConceptTargets(t *testing.T) {
	seen := make(map[string]bool)
	for line := range strings.SplitSeq(iconConcepts, "\n") {
		words, targets, _ := strings.Cut(line, ":")
		for word := range strings.FieldsSeq(words) {
			if seen[word] || word != strings.ToLower(word) {
				t.Errorf("duplicate or non-lowercase keyword %q", word)
			}
			seen[word] = true
		}
		for id := range strings.FieldsSeq(targets) {
			if desktopIcons.canonical(id) != id {
				t.Errorf("%s is not a canonical ID", id)
			}
		}
	}
}

func TestLongIconQuery(t *testing.T) {
	q := strings.Repeat("图", 10000)
	r := buildCatalog().parseHash("#/icons?q=" + q)
	if r.query != strings.Repeat("图", maxQueryRunes) {
		t.Fatal("URL did not preserve complete characters")
	}
	ids := desktopIcons.filter(strings.Repeat("mail ", maxTerms)+"!mail", "", nil).ids
	if len(ids) == 0 || ids[0] != "mail" {
		t.Fatal("long search lost highest ranked match")
	}
}

func TestDrawToMatch(t *testing.T) {
	tt := inspectIcon(t, "mail", 1440, true)
	if err := tt.Click("Edit in Draw"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Match mail"); !ok {
		t.Fatal("imported drawing not matched")
	}
	if err := tt.Click("Undo stroke"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Match mail"); ok {
		t.Fatal("results survived undo")
	}
	pad, ok := tt.Find("Drawing canvas")
	if !ok {
		t.Fatal("no canvas")
	}
	tt.Press(ui.Point{X: pad.X + pad.W*.15, Y: pad.Y + pad.H*.5}, 0)
	tt.MoveTo(ui.Point{X: pad.X + pad.W*.4, Y: pad.Y + pad.H*.75})
	tt.Release(ui.Point{X: pad.X + pad.W*.9, Y: pad.Y + pad.H*.23})
	tt.Frame()
	if err := tt.Click("Match check"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("lucide.Check()") || !tt.HasText("Visually similar") {
		t.Fatal("match did not open inspector")
	}
}

func TestSimilarKeepsGridPosition(t *testing.T) {
	tt := inspectIcon(t, "mail", 1440, true)
	grid, ok := tt.Find("Lucide icon grid")
	if !ok {
		t.Fatal("missing grid")
	}
	tt.Scroll(grid.Center(), 0, 430)
	tt.Frame()
	var similar, anchor string
	var before ui.Rect
	for _, item := range tt.AccessAll() {
		if strings.HasPrefix(item.Name, "Similar ") {
			similar = item.Name
		}
		if item.Selectable && item.Bounds.Y > grid.Y && item.Bounds.Y+item.Bounds.H < grid.Y+grid.H && item.Bounds.X > grid.X && item.Bounds.X < grid.X+grid.W {
			anchor = item.Name
			before, _ = tt.Find(anchor)
		}
	}
	if anchor == "" || similar == "" {
		t.Fatalf("missing anchor %q or similar icon %q", anchor, similar)
	}
	if err := tt.Click(similar); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if after, found := tt.Find(anchor); !found || before != after {
		t.Fatalf("%s moved from %v to %v", anchor, before, after)
	}
	if !tt.HasText(expression(desktopIcons.item(strings.TrimPrefix(similar, "Similar ")))) {
		t.Fatal("inspector did not switch")
	}
}

func TestIconExports(t *testing.T) {
	c := desktopIcons
	style := iconStyle{size: 32, stroke: "1.5", color: "#2563eb", angle: 90, x: -1, y: 1}
	source := style.svg(c.item("search"))
	for _, attr := range []string{`stroke-width="1.5"`, `viewBox="0 0 24 24"`, `width="32"`, `stroke="#2563eb"`, `translate(12 12) rotate(90) scale(-1 1) translate(-12 -12)`} {
		if !strings.Contains(source, attr) {
			t.Fatal(source)
		}
	}
	filled := c.item("search-large")
	if hasStroke(filled) || strings.Contains(style.svg(filled), "stroke-width") {
		t.Fatal("fill only")
	}
	bag := []string{"search", "house"}
	sprite := c.sprite(bag)
	if !strings.Contains(sprite, `<symbol id="lucide-search"`) || !strings.Contains(sprite, "ISC License") || !strings.Contains(sprite, "MIT License") {
		t.Fatal(sprite)
	}
	var root struct {
		Symbols []struct{} `xml:"symbol"`
	}
	if err := xml.Unmarshal([]byte(sprite), &root); err != nil || len(root.Symbols) != 2 {
		t.Fatal(err, len(root.Symbols))
	}
	sources := []string{style.goCode(c.item("search")), style.goCode(filled), c.bagCode(bag)}
	for _, fill := range []string{"currentColor", "#ff0000"} {
		d, err := safeDrawing(`<rect width="16" height="16" fill="`+fill+`"/>`, viewBox{-1, -2, 16, 25.22}, false)
		if err != nil {
			t.Fatal(err)
		}
		sources = append(sources, d.goCode(style))
	}
	for _, src := range sources {
		file := filepath.Join(t.TempDir(), "icons.go")
		if err := os.WriteFile(file, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("go", "build", file).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s\n%s", err, out, src)
		}
	}
}

func TestIconLibrary(t *testing.T) {
	data := []byte(`{"version":1,"bag":["home","missing","house","search"]}`)
	library, err := desktopIcons.decodeLibrary(data)
	if err != nil || !slices.Equal(library.Bag, []string{"house", "search"}) {
		t.Fatal(library, err)
	}
	before := library.Bag
	library.Bag = toggleID(library.Bag, "house")
	if !slices.Equal(library.Bag, []string{"search"}) {
		t.Fatal(library)
	}
	library.Bag = appendIDs(nil, "github", "github")
	library.Bag = appendIDs(before, library.Bag...)
	if !slices.Equal(library.Bag, []string{"house", "search", "github"}) {
		t.Fatal(library)
	}
}

func TestIconStudio(t *testing.T) {
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, t.TempDir())
	}
	hash := "#/icons"
	var pop func()
	pushes := 0
	history := &browserHistory{read: func() string { return hash }, write: func(next string, replace bool) {
		hash = next
		if !replace {
			pushes++
		}
	}, listen: func(fn func()) { pop = fn }}
	tt := ui.NewTesterWith(func() { viewWith(Options{}, history) }, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	tt.Key(0, ui.KeySlash)
	tt.Type("arrow-right")
	tt.Frame()
	if hash != "#/icons" {
		t.Fatal(hash)
	}
	tt.Advance(250 * time.Millisecond)
	if hash != "#/icons?q=arrow-right" || pushes != 0 {
		t.Fatal(hash, pushes)
	}
	click("ArrowRight")
	if hash != "#/icons/arrow-right?q=arrow-right" || pushes != 1 || !tt.HasText("lucide.ArrowRight()") {
		t.Fatal(hash, pushes)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	tt.Frame()
	if tt.Clipboard() != "lucide.ArrowRight()" {
		t.Fatal(tt.Clipboard())
	}
	click("Icon appearance")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, open := tt.Find("Close inspector"); !open {
		t.Fatal("Escape dismissed inspector before appearance")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if hash != "#/icons?q=arrow-right" {
		t.Fatal(hash)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, open := tt.Find("Close inspector"); !open {
		t.Fatal("Enter failed", hash)
	}
	hash = "#/icons?q=arrow-right"
	pop()
	pop()
	tt.Frame()
	if _, open := tt.Find("Close inspector"); open || pushes != 2 {
		t.Fatal(hash, pushes)
	}
	for _, view := range []string{"Compact", "List", "Grid"} {
		click(view)
		click("ArrowRight")
		if _, open := tt.Find("Close inspector"); !open {
			t.Fatal(view, hash)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
}

func TestIconBagUndo(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		var state *galleryState
		tt := ui.NewTesterWith(func() {
			state = viewWithOptions(Options{Section: "Icons"}, nil, stackServicesOptions{memoryPrefs: true})
		}, 1440, 900, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		click := func(label string) {
			t.Helper()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			settleFrames(tt, 2)
		}
		click("Select multiple")
		click("AArrowDown")
		rect, ok := tt.Find("ALargeSmall")
		if !ok {
			t.Fatal("expected third grid item")
		}
		tt.Press(rect.Center(), ui.Shift)
		tt.Release(rect.Center())
		tt.Frame()
		click("Add 3 to Bag")
		click("Icon Bag")
		click("Remove a-arrow-up")
		click("Clear bag")
		state.activeSection.Set("Blocks")
		settleTester(tt)
		click("Undo")
		state.activeSection.Set("Icons")
		settleTester(tt)
		if got := tt.OwnedWrites(); len(got) != 0 {
			t.Errorf("unexpected signal writes: %v", got)
		}
		if !tt.HasText("Bag 2") {
			t.Error("restored bag missing after navigation")
		}
		data, err := readIcons()
		if err != nil {
			t.Fatal(err)
		}
		lib, err := desktopIcons.decodeLibrary(data)
		if err != nil || !slices.Equal(lib.Bag, []string{"a-arrow-down", "a-large-small"}) {
			t.Fatal(lib, err)
		}
	})
}

func TestIconZIP(t *testing.T) {
	var data bytes.Buffer
	if err := desktopIcons.writeZIP(&data, []string{"house", "search"}); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data.Bytes()), int64(data.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"house.svg": desktopIcons.item("house").Source, "search.svg": desktopIcons.item("search").Source, "LICENSE.txt": desktopIcons.license} {
		content, err := fs.ReadFile(z, name)
		if err != nil || string(content) != want {
			t.Fatal(name, err)
		}
	}
}

func TestIconPhoneSelection(t *testing.T) {
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, t.TempDir())
	}
	tt := ui.NewTesterWith(func() { ViewWith(Options{Section: "Icons"}) }, 320, 720, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	for _, label := range []string{"Select multiple", "AArrowDown", "AArrowUp", "Add 2 to Bag", "AArrowDown"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Frame()
	if !tt.HasText("lucide.AArrowDown()") {
		t.Fatal("details missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("lucide.AArrowDown()") {
		t.Fatal("sheet still open")
	}
}

func inspectIcon(t *testing.T, id string, width float32, dark bool) *ui.Tester {
	t.Helper()
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, t.TempDir())
	}
	tt := ui.NewTesterWith(func() { ViewWith(Options{Section: "Icons", Page: id, Dark: &dark}) }, width, 844, ui.TesterOptions{ReduceMotion: true})
	t.Cleanup(tt.Close)
	// A slow race build can expand just one batch per frame (182 frames).
	for range 256 {
		tt.Frame()
		if !tt.HasText("Preparing shapes…") {
			return tt
		}
	}
	t.Fatal("shape index still loading after 256 frames")
	return nil
}

func TestIconColorWellFromAuto(t *testing.T) {
	tt := inspectIcon(t, "plus", 1440, false)
	if err := tt.Click("Icon appearance"); err != nil {
		t.Fatal(err)
	}
	well, ok := tt.AccessByRole(ui.RoleColorWell, "Custom color")
	if !ok {
		t.Fatal("missing color well")
	}
	hex, ok := tt.Find(well.Value)
	if !ok || hex.X+hex.W > well.Bounds.X+well.Bounds.W {
		t.Errorf("color readout %v outside %v", hex, well.Bounds)
	}
	if err := tt.Click("Custom color"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Saturation"); err != nil {
		t.Fatal(err)
	}
	picked, ok := tt.AccessByRole(ui.RoleColorWell, "Custom color")
	if !ok || picked.Value == well.Value || len(picked.Value) != 7 {
		t.Fatalf("Auto %s -> picked %s", well.Value, picked.Value)
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("Styled SVG"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tt.Clipboard(), picked.Value) {
		t.Fatalf("picked %s, exported %s", picked.Value, tt.Clipboard())
	}
}

func TestLongIconCopy(t *testing.T) {
	const expr = "lucide.SquareCenterlineDashedHorizontal()"
	for _, width := range []float32{1440, 390} {
		tt := inspectIcon(t, "square-centerline-dashed-horizontal", width, false)
		button, ok := tt.Find("Copy " + expr)
		text, found := tt.Find(expr)
		if !ok || !found || text.X < button.X || text.X+text.W > button.X+button.W || text.H > button.H {
			t.Fatalf("width %g: label %v outside %v", width, text, button)
		}
		if err := tt.Click(expr); err != nil || tt.Clipboard() != expr {
			t.Fatal(width, err, tt.Clipboard())
		}
	}
}

func TestAutoPreviewContrast(t *testing.T) {
	for _, bg := range []string{"Dark", "Light"} {
		tt := inspectIcon(t, "plus", 1440, bg == "Light")
		if err := tt.Click(bg); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		canvas, ok := tt.Find("Icon preview")
		if !ok {
			t.Fatal("missing preview")
		}
		img := tt.Image()
		center := canvas.Center()
		ink := img.RGBAAt(int(center.X), int(center.Y))
		paper := img.RGBAAt(int(canvas.X)+8, int(center.Y))
		if diff := int(ink.R) - int(paper.R); diff > -150 && diff < 150 {
			t.Fatalf("%s preview: ink %v background %v", bg, ink, paper)
		}
	}
}

func TestIconGridScrollFadeFollowsTheme(t *testing.T) {
	tt := inspectIcon(t, "", 1440, false)
	grid, ok := tt.Find("Lucide icon grid")
	if !ok {
		t.Fatal("missing grid")
	}
	tt.Scroll(grid.Center(), 0, 240)
	for _, dark := range []bool{false, true} {
		if dark {
			if err := tt.Click("Dark mode"); err != nil {
				t.Fatal(err)
			}
		}
		tt.MoveTo(ui.Point{X: grid.X + 18, Y: grid.Y + 32})
		tt.Advance(400 * time.Millisecond)
		img := tt.Image()
		x, y := int(grid.X)+18, int(grid.Y)
		bg := int(img.RGBAAt(x, y-4).G)
		edge := int(img.RGBAAt(x, y+1).G)
		row := int(img.RGBAAt(x, y+32).G)
		if (bg < 128) != dark || edge < bg-2 || edge > bg+2 || row == edge {
			t.Fatalf("dark=%v, background %d, faded top %d, hovered row %d", dark, bg, edge, row)
		}
	}
}

func TestBagPreparation(t *testing.T) {
	isolateIcons(t)
	synctest.Test(t, func(t *testing.T) {
		bag := ui.NewSignalFunc([]string(nil), slices.Equal)
		tt := ui.NewTester(func() {
			v := &iconStudio{iconIndex: desktopIcons, iconStore: iconStore{bag: bag}, window: ui.Current()}
			ui.Column().Children(v.bagContents)
		}, 420, 720)
		defer tt.Close()
		bag.Set([]string{"lucide:search"})
		tt.Frame()
		if !tt.HasText("Checking sources…") {
			t.Error("Lucide bag prepared synchronously")
		}
		bag.Set([]string{"lucide:house", "missing:icon"})
		settleFrames(tt, 2)
		if !tt.HasText("Export blocked") || tt.HasText("lucide:search") {
			t.Fatal("expected only current mixed bag")
		}
	})
}
