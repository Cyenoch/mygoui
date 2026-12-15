//go:build !js || !wasm

package gallery

import (
	"errors"
	"os"
	"path/filepath"
)

func iconsPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "mygoui", "icons-v2.json"), err
}

func readIcons() ([]byte, error) { return readLibrary(false) }
func readLibrary(legacy bool) ([]byte, error) {
	path, err := iconsPath()
	if err != nil {
		return nil, err
	}
	if legacy {
		path = filepath.Join(filepath.Dir(path), "icons.json")
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

func writeIcons(data []byte) error {
	path, err := iconsPath()
	if err != nil {
		return err
	}
	return atomicWrite(path, data)
}
func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "icons-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
