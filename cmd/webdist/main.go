//go:build !js || !wasm

// Command webdist finishes a MyGo gallery web build from the module root.
package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed loader.html
var loader string

func main() {
	dir := flag.String("dir", "dist/web", "MyGo web output directory")
	flag.Parse()
	config, err := os.ReadFile("mygo.json")
	if err != nil {
		log.Fatal(err)
	}
	var app struct{ Version string }
	if err := json.Unmarshal(config, &app); err != nil {
		log.Fatal(err)
	}
	if err := build(*dir, app.Version); err != nil {
		log.Fatal(err)
	}
}

var wasmFetch = regexp.MustCompile(`fetch\("(?:\./)?([a-zA-Z0-9_-]+\.[a-f0-9]{12}\.wasm)"\)`)

func build(dir, version string) error {
	index := filepath.Join(dir, "index.html")
	data, err := os.ReadFile(index)
	if err != nil {
		return err
	}
	page := string(data)
	head, _, found := strings.Cut(page, "<style>")
	matches := wasmFetch.FindAllStringSubmatch(page, -1)
	if !found || !strings.Contains(head, "<head>") || !strings.Contains(page, `<script src="wasm_exec.js"></script>`) || !strings.Contains(page, "WebAssembly.instantiateStreaming(") || len(matches) != 1 {
		return fmt.Errorf("%s: expected MyGo web loader with one hashed WASM asset", index)
	}
	wasm := matches[0][1]
	info, err := os.Stat(filepath.Join(dir, wasm))
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("invalid WASM file: %s", wasm)
	}
	if _, err := os.Stat(filepath.Join(dir, "wasm_exec.js")); err != nil {
		return err
	}
	catalog, err := catalogJSON()
	if err != nil {
		return err
	}
	digest := sha256.Sum256(catalog)
	name := fmt.Sprintf("icons-catalog.%x.json", digest[:6])
	if err := os.WriteFile(filepath.Join(dir, name), catalog, 0644); err != nil {
		return err
	}
	render := strings.NewReplacer(
		"{{wasm}}", wasm,
		"{{bytes}}", strconv.FormatInt(info.Size(), 10),
		"{{catalog}}", name,
		"{{integrity}}", "sha256-"+base64.StdEncoding.EncodeToString(digest[:]),
		"{{version}}", html.EscapeString(version),
	)
	return os.WriteFile(index, []byte(head+render.Replace(loader)), 0644)
}
