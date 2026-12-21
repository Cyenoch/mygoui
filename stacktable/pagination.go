package stacktable

import (
	"github.com/Cyenoch/mygostack/table"
	"github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo/ui"
)

type tablePages[T any] struct {
	model *table.Table[T]
}

func (p tablePages[T]) Pages() int { return p.model.PageCount() }

func (p tablePages[T]) Page() int {
	if p.Pages() == 0 {
		return 0
	}
	return p.model.PageIndex() + 1
}

func (p tablePages[T]) GoTo(page int) {
	if total := p.Pages(); total > 0 && p.model.PageSize() > 0 {
		p.model.SetPageIndex(max(1, min(page, total)) - 1)
	}
}

// Pagination displays one-based page numbers for the table's zero-based index.
func Pagination[T any](m *table.Table[T], opts uiarc.PaginationOptions) ui.Element {
	if m == nil {
		panic("stacktable: Pagination requires a non-nil table")
	}
	return uiarc.Pagination(tablePages[T]{m}, opts)
}
