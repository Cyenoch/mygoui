//go:build ignore

package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"

	"github.com/Cyenoch/mygoicons/catalog/lucidemeta"
	"github.com/Cyenoch/mygoui/internal/gallery/iconmatch"
	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

func main() {
	items := iconcatalog.Static()
	digest := lucidemeta.CanonicalDigest()
	data := iconmatch.Header(len(items), digest)
	ids := sha256.New()
	for _, ic := range items {
		fmt.Fprintln(ids, ic.ID)
		raster := iconmatch.Alpha(ic.SVG().Image(iconmatch.Side, iconmatch.Side, nil))
		d := raster.Describe()
		if d == (iconmatch.Descriptor{}) {
			log.Fatalf("empty drawing: %s", ic.ID)
		}
		data = append(data, d[:]...)
	}
	if len(items) != iconcatalog.Count || fmt.Sprintf("%x", ids.Sum(nil)) != digest {
		log.Fatal("Lucide canonical order changed")
	}
	if err := os.WriteFile("shapes.bin", data, 0644); err != nil {
		log.Fatal(err)
	}
}
