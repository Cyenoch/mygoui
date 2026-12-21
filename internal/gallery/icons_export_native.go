//go:build !js || !wasm

package gallery

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"regexp"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func downloadSVG(name, source string) {
	saveIconFile(name, func(w io.Writer) error { _, err := io.WriteString(w, source); return err })
}

func (v *iconStudio) zipButton(batch iconBatch) {
	v.button("Download ZIP", func() { saveIconFile(batch.filename()+".zip", batch.writeZIP) })
}

func (c *iconIndex) writeZIP(w io.Writer, ids []string) error {
	batch := iconBatch{{prefix: "lucide"}}
	for _, id := range ids {
		batch[0].items = append(batch[0].items, bagItem{IconKey: IconKey{"lucide", id}, drawing: drawing{raw: c.item(id).Source}})
	}
	return batch.writeZIP(w)
}

var reservedPath = regexp.MustCompile(`^(con|prn|aux|nul|com[0-9]|lpt[0-9])$`)

func (batch iconBatch) writeZIP(w io.Writer) error {
	flat := len(batch) == 1 && batch[0].prefix == "lucide"
	z := zip.NewWriter(w)
	add := func(name, data string) error {
		file, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(file, data)
		return err
	}
	for _, set := range batch {
		if !validPrefix(set.prefix) || reservedPath.MatchString(set.prefix) {
			return fmt.Errorf("unsafe ZIP directory %q", set.prefix)
		}
		dir := set.prefix + "/"
		if flat {
			dir = ""
		}
		for _, item := range set.items {
			if !validID(item.ID) || reservedPath.MatchString(item.ID) || len(dir+item.ID+".svg") > 255 || item.raw == "" {
				return fmt.Errorf("invalid ZIP entry %q", item.String())
			}
			if err := add(dir+item.ID+".svg", item.raw); err != nil {
				return err
			}
		}
		license := set.attribution()
		if set.prefix == "lucide" {
			license = availableIcons().license
		}
		if err := add(dir+"LICENSE.txt", license); err != nil {
			return err
		}
	}
	if !flat {
		if err := add("ATTRIBUTION.txt", batch.attribution()); err != nil {
			return err
		}
	}
	return z.Close()
}

func saveIconFile(name string, write func(io.Writer) error) {
	window := ui.Current()
	go func() {
		path, err := exportCopy(name, write)
		window.Post(func() {
			if err != nil {
				window.AddToast(ui.Toast{Title: "Couldn’t save " + name, Description: err.Error(), Type: "error"})
			} else if path != "" {
				window.AddToast(ui.Toast{Title: "Saved " + name, Type: "success"})
			}
		})
	}()
}

func exportCopy(name string, write func(io.Writer) error) (string, error) {
	f, err := os.CreateTemp("", "mygoui-*-"+name)
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	err = write(f)
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	return mygo.Dialog.SaveCopy(f.Name(), name)
}
