//go:build !js || !wasm

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Cyenoch/mygoicons/catalog/lucidesvg"
)

func TestCatalog(t *testing.T) {
	data, err := catalogJSON()
	if err != nil {
		t.Fatal(err)
	}
	var asset struct {
		Version    int
		License    string
		Categories []string
		Icons      [][]json.RawMessage
	}
	if err := json.Unmarshal(data, &asset); err != nil {
		t.Fatal(err)
	}
	if asset.Version != 1 || !strings.Contains(asset.License, "ISC") || !strings.Contains(asset.License, "MIT") || len(asset.Categories) != 45 || len(asset.Icons) != 2174 {
		t.Fatal("incomplete Lucide catalog")
	}
	aliases, legacy := 0, 0
	for i, row := range asset.Icons {
		var name, id, svg string
		var categories []int
		var tags, alternate []string
		var hidden bool
		fields := []any{&name, &id, &svg, &categories, &tags, &hidden, &alternate}
		if len(row) != len(fields) {
			t.Fatalf("row %d: %d fields", i, len(row))
		}
		for j, v := range fields {
			if err := json.Unmarshal(row[j], v); err != nil {
				t.Fatal(err)
			}
		}
		wantID, wantName, wantSVG, _ := lucidesvg.At(i)
		if name != wantName || id != wantID || svg != wantSVG {
			t.Fatalf("wrong drawing at %d", i)
		}
		for _, n := range categories {
			if n < 0 || n >= len(asset.Categories) {
				t.Fatalf("%s: category %d", id, n)
			}
		}
		for _, alias := range alternate {
			if src, ok := lucidesvg.Source(alias); !ok || src != svg {
				t.Fatalf("%s: alias %s", id, alias)
			}
		}
		aliases += len(alternate)
		if hidden {
			legacy++
		} else if len(tags) == 0 {
			t.Fatalf("missing tags for %s", id)
		}
	}
	if aliases != 248 || legacy != 86 {
		t.Fatalf("aliases %d, legacy %d", aliases, legacy)
	}
}

const page = `<!doctype html><html><head><title>Gallery</title><style></style></head><body>
<svg class="spinner"></svg><script src="wasm_exec.js"></script>
<script>WebAssembly.instantiateStreaming(fetch("gallery.0123456789ab.wasm"), go.importObject)</script></body></html>`

func TestWebDist(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{"index.html": page, "gallery.0123456789ab.wasm": "123456789", "wasm_exec.js": "runtime"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	var first []byte
	for range 2 {
		if err := build(dir, "0.5.5"); err != nil {
			t.Fatal(err)
		}
		html, err := os.ReadFile(filepath.Join(dir, "index.html"))
		if err != nil {
			t.Fatal(err)
		}
		if first != nil && !bytes.Equal(first, html) {
			t.Fatal("second build changed index.html")
		}
		first = html
		shapes, err := filepath.Glob(filepath.Join(dir, "icons-shapes.*.bin"))
		if err != nil || len(shapes) != 1 {
			t.Fatalf("shape assets: %v, %v", shapes, err)
		}
		shapeData, err := os.ReadFile(shapes[0])
		if err != nil {
			t.Fatal(err)
		}
		shapeHash := sha256.Sum256(shapeData)
		if !strings.Contains(string(html), fmt.Sprintf("iconsShapes: './icons-shapes.%x.bin'", shapeHash[:6])) || !strings.Contains(string(html), "sha256-"+base64.StdEncoding.EncodeToString(shapeHash[:])) {
			t.Fatal("shape manifest missing URL or SRI")
		}
		_, failure, _ := strings.Cut(string(html), "function fail(error) {")
		if !strings.Contains(failure, "if (!loader.isConnected) document.body.append(loader)") ||
			!strings.Contains(failure, "error?.message || String(error)") {
			t.Error("runtime failures must restore the dismissed loader and handle non-Error rejections")
		}
		files, err := filepath.Glob(filepath.Join(dir, "icons-catalog.*.json"))
		if err != nil || len(files) != 1 {
			t.Fatalf("assets: %v, %v", files, err)
		}
		data, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(data)
		name := fmt.Sprintf("icons-catalog.%x.json", hash[:6])
		if filepath.Base(files[0]) != name {
			t.Fatal(files[0])
		}
		for _, want := range []string{"<title>Gallery</title>", `src="wasm_exec.js"`, "gallery.0123456789ab.wasm", "./" + name, "sha256-" + base64.StdEncoding.EncodeToString(hash[:]), "WASM_RAW_BYTES = 9", "v0.5.5"} {
			if strings.Count(string(html), want) != 1 {
				t.Errorf("expected one %q", want)
			}
		}
	}
}

func TestRejectUnexpectedHTML(t *testing.T) {
	dir := t.TempDir()
	index := filepath.Join(dir, "index.html")
	for _, name := range []string{"wasm_exec.js", "gallery.0123456789ab.wasm"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, input := range []string{"<html></html>", strings.Replace(page, "wasm_exec.js", "other.js", 1), strings.Replace(page, "gallery.", "../gallery.", 1), page + page} {
		if err := os.WriteFile(index, []byte(input), 0644); err != nil {
			t.Fatal(err)
		}
		if err := build(dir, "0.5.5"); err == nil {
			t.Fatal("accepted incompatible HTML")
		}
		data, err := os.ReadFile(index)
		if err != nil || string(data) != input {
			t.Fatal("overwrote incompatible HTML")
		}
	}
}
