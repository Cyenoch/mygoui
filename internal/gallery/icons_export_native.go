//go:build !js || !wasm

package gallery

import (
	"archive/zip"
	"io"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func downloadSVG(name, source string) {
	saveIconFile(name, func(w io.Writer) error { _, err := io.WriteString(w, source); return err })
}

func (v *iconStudio) zipButton() {
	v.button("Download ZIP", func() {
		ids := v.bag.Get()
		c := v.iconIndex
		saveIconFile("lucide.zip", func(w io.Writer) error { return c.writeZIP(w, ids) })
	})
}

func (c *iconIndex) writeZIP(w io.Writer, ids []string) error {
	z := zip.NewWriter(w)
	add := func(name, data string) error {
		file, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(file, data)
		return err
	}
	for _, id := range ids {
		if err := add(id+".svg", c.item(id).Source); err != nil {
			return err
		}
	}
	if err := add("LICENSE.txt", c.license); err != nil {
		return err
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
