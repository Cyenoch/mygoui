//go:build js && wasm

package gallery

import (
	"errors"
	"syscall/js"
)

const iconsKey = "mygoui.icons"

func browserError(err *error) {
	if problem := recover(); problem != nil {
		if e, ok := problem.(js.Error); ok {
			*err = e
			return
		}
		panic(problem)
	}
}

func storage() (js.Value, error) {
	// Reflect.get surfaces a throwing privacy-mode getter through Value.Call.
	v := js.Global().Get("Reflect").Call("get", js.Global(), "localStorage")
	if !v.Truthy() {
		return v, errors.New("localStorage unavailable")
	}
	return v, nil
}

func readIcons() ([]byte, error) { return readLibrary(false) }
func readLibrary(legacy bool) (data []byte, err error) {
	defer browserError(&err)
	store, err := storage()
	if err != nil {
		return nil, err
	}
	key := iconsKey + ".v2"
	if legacy {
		key = iconsKey
	}
	v := store.Call("getItem", key)
	if v.IsNull() {
		return nil, nil
	}
	return []byte(v.String()), nil
}

func writeIcons(data []byte) (err error) {
	defer browserError(&err)
	store, err := storage()
	if err != nil {
		return err
	}
	store.Call("setItem", iconsKey+".v2", string(data))
	return nil
}
