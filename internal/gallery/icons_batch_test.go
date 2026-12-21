//go:build !js || !wasm

package gallery

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func batchFixture(prefix, id string) *iconPack {
	p := &iconPack{Prefix: prefix, Icons: map[string]iconData{id: {Body: `<defs><linearGradient id="a"><stop stop-color="red"/></linearGradient><path id="b" d="M0 0H16V16Z"/></defs><use href="#b" fill="url(#a)"/>`}}}
	p.Info.Name = "Test -- <Studio>"
	p.Info.Author.Name = "A & B\n//go:bad"
	p.Info.Author.URL = "https://example.org"
	p.Info.License.Title = "MIT"
	p.Info.License.URL = "https://example.org/license"
	return p
}

func TestMixedPackage(t *testing.T) {
	packs := map[string]*iconPack{"a-b": batchFixture("a-b", "c"), "a": batchFixture("a", "b-c")}
	packs["a"].Icons["b-c2"] = iconData{Body: `<path d="M0 0H16V16Z" fill="currentColor"/>`}
	keys := []string{"a:b-c2", "a:b-c", "a-b:c", "lucide:house"}
	bag, err := prepareBag(t.Context(), keys, packs)
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range bag {
		for _, item := range set.items {
			if item.svg == nil {
				t.Fatalf("missing prepared drawing for %s", item.String())
			}
		}
	}
	src := bag.goCode()
	if !strings.Contains(src, "ui.Image(") || !strings.Contains(src, "ui.Icon(") || strings.Count(src, "sync.OnceValue(") != 4 {
		t.Fatal(src)
	}
	file := filepath.Join(t.TempDir(), "icons.go")
	if err := os.WriteFile(file, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("go", "test", file).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s\n%s", err, out, src)
	}
}

func TestBagRefusesPartialExport(t *testing.T) {
	p := batchFixture("a", "home")
	p.Info.License.URL = ""
	_, err := prepareBag(t.Context(), []string{"lucide:search", "a:home", "b:lost"}, map[string]*iconPack{"a": p})
	if err == nil || !strings.Contains(err.Error(), "b:lost") || !strings.Contains(err.Error(), "a:home") {
		t.Fatal(err)
	}
	for _, bad := range []string{"a:home;echo", "../x:icon", "a:icon\n"} {
		if _, err := prepareBag(t.Context(), []string{bad}, nil); err == nil {
			t.Fatal(bad)
		}
	}
}
func TestMixedSprite(t *testing.T) {
	bag, err := prepareBag(t.Context(), []string{"a:b-c", "a-b:c", "lucide:search"}, map[string]*iconPack{"a-b": batchFixture("a-b", "c"), "a": batchFixture("a", "b-c")})
	if err != nil {
		t.Fatal(err)
	}
	src, err := bag.sprite()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Metadata string `xml:"metadata"`
		Symbols  []struct {
			ID   string `xml:"id,attr"`
			Body string `xml:",innerxml"`
		} `xml:"symbol"`
	}
	if err := xml.Unmarshal([]byte(src), &doc); err != nil || len(doc.Symbols) != 3 || doc.Symbols[2].ID != "lucide-search" || !strings.Contains(doc.Metadata, "Test -- <Studio>") {
		t.Fatal(err, src)
	}
	if strings.Contains(src, "_xmlns") {
		t.Fatal("invalid namespace in Lucide symbol", src)
	}
	for n, id := range []string{"a-b-c", "a-b-c--2"} {
		s := doc.Symbols[n]
		if s.ID != id {
			t.Fatal(s)
		}
		for _, want := range []string{`id="` + id + `--ref-1"`, `id="` + id + `--ref-2"`, `href="#` + id + `--ref-2"`, `url(#` + id + `--ref-1)`} {
			if !strings.Contains(s.Body, want) {
				t.Fatal(want, s)
			}
		}
	}
}
func TestMixedArchiveAndSubset(t *testing.T) {
	p := batchFixture("go", "123")
	bag, err := prepareBag(t.Context(), []string{"go:123", "lucide:search"}, map[string]*iconPack{"go": p})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = bag.writeZIP(&out); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"go/123.svg": "linearGradient", "go/LICENSE.txt": "MIT", "lucide/search.svg": "viewBox", "lucide/LICENSE.txt": desktopIcons.license, "ATTRIBUTION.txt": "A & B"} {
		data, err := fs.ReadFile(z, path)
		if err != nil || !strings.Contains(string(data), want) {
			t.Fatal(path, err, string(data))
		}
	}
	for _, set := range bag {
		data, err := set.subset()
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, set.prefix+"-subset.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
		args := strings.Fields(set.command())
		args[4] = filepath.Join(dir, args[4])
		args[6] = filepath.Join(dir, args[6])
		if output, err := exec.Command("go", args[1:]...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s %v", err, output, args)
		}
	}
	bag[0].items[0].ID = "con"
	if err = bag.writeZIP(&out); err == nil {
		t.Fatal("reserved filename")
	}
}

func TestCanceledBagPreparation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, keys := range [][]string{{"lucide:house"}, {"lucide:house", "test:home"}} {
		batch, err := prepareBag(ctx, keys, nil)
		if !errors.Is(err, context.Canceled) || len(batch) != 0 {
			t.Fatalf("%v: got %d collections, %v", keys, len(batch), err)
		}
	}
}
