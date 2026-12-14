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
	for _, src := range []string{style.goCode(c.item("search")), style.goCode(filled), c.bagCode(bag)} {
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
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, t.TempDir())
	}
	tt := ui.NewTesterWith(func() { ViewWith(Options{Section: "Icons"}) }, 1440, 900, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		for range 30 {
			tt.Frame()
		}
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
	click("Undo")
	data, err := readIcons()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := desktopIcons.decodeLibrary(data)
	if err != nil || !slices.Equal(lib.Bag, []string{"a-arrow-down", "a-large-small"}) {
		t.Fatal(lib, err)
	}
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
