package headless

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
)

func BenchmarkPickerArrow(b *testing.B) {
	for _, size := range []int{32, 1000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			var picker *ComboboxParts[int]
			tt := ui.NewTester(func() {
				picker = Combobox[int](nil, nil, nil)
				picker.Input.Label("Search")
				picker.Inline(func(ui.Element) {
					values := make([]int, size)
					for i := range values {
						values[i] = size - i
					}
					items := ui.Untrack(func() []FilteredItem[int] {
						return picker.Filtered(values, strconv.Itoa)
					})
					for _, item := range items {
						picker.Item(item.Value, item.Label)
					}
				})
			}, 320, 240)
			defer tt.Close()
			if err := tt.Focus("Search"); err != nil {
				b.Fatal(err)
			}
			tt.Key(0, ui.KeyDown)
			b.ReportAllocs()
			dir := 1
			for b.Loop() {
				picker.ps.moveHighlight(dir)
				dir = -dir
			}
		})
	}
}
