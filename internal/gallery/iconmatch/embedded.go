//go:build (!js || !wasm) && !iconmatch_generate

package iconmatch

import _ "embed"

//go:embed shapes.bin
var Embedded []byte
