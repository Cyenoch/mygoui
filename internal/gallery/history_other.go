//go:build !(js && wasm)

package gallery

func tabHistory() *browserHistory { return nil }
