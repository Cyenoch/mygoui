// Package iconcatalog describes the gallery's canonical Lucide drawings.
package iconcatalog

import "github.com/egoist/mygo/ui"

const (
	Version = 1
	Count   = 2174
)

type Item struct {
	Name, ID         string
	SVG              func() *ui.SVG
	Categories, Tags []string
	Legacy           bool
	Aliases          []string // Iconify IDs
}
