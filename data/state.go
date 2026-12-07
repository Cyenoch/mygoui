package data

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// noSelection distinguishes an unset single-row key from any valid caller key,
// including numeric 0.
type noSelection struct{}

// tableRowEntry is the internal item passed to ui.Table.
type tableRowEntry struct {
	pos      int
	under    int
	key      any
	disabled bool
	rev      uint64
}

func rowEntryKey(r tableRowEntry) any { return r.key }

// init initializes the reactive signals and collections backing TableState
// once per state instance.
func (s *TableState) init() {
	s.Selection.ensure()
	if s.Cells == nil {
		s.Cells = ui.NewSignal(ui.ColumnRange{})
	}
	if s.Columns == nil {
		s.Columns = ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	}
	if s.sortSig == nil {
		s.sortSig = ui.NewSignal(ui.SortOrder{Column: s.Sort.Column, Descending: s.Sort.Descending})
		s.lastSort = s.Sort
	}
	if s.revSig == nil {
		s.revSig = ui.NewSignal(s.Revision)
	}
	if s.hiddenRev == nil {
		s.hiddenRev = ui.NewSignal[uint64](0)
	}
	if s.modeSig == nil {
		s.modeSig = ui.NewSignal(s.Selection.Mode)
	}
	if s.cellsStyleSig == nil {
		s.cellsStyleSig = ui.NewSignal(s.CellsStyle)
	}
}

// syncPublic writes back public signals when the caller mutated CellsStyle or
// Selection.Mode on the struct directly between callbacks/builds.
func (s *TableState) syncPublic() {
	if s.cellsStyleSig != nil && s.cellsStyleSig.Peek() != s.CellsStyle {
		s.cellsStyleSig.Set(s.CellsStyle)
	}
	if s.modeSig != nil && s.modeSig.Peek() != s.Selection.Mode {
		s.modeSig.Set(s.Selection.Mode)
	}
	if s.sortSig != nil && s.Sort != s.lastSort {
		s.lastSort = s.Sort
		s.sortSig.Set(ui.SortOrder{Column: s.Sort.Column, Descending: s.Sort.Descending})
	}
}

func keyRow(rowKey func(int) any, row int) any {
	if rowKey != nil {
		return rowKey(row)
	}
	return row
}

// buildEntries builds the sorted, keyed row slice for n caller rows.
func buildEntries(o *TableOptions, n int, sort TableSort, rev uint64) ([]tableRowEntry, map[int]struct{}, map[any]struct{}) {
	disabledSet := map[int]struct{}{}
	disabledKeys := map[any]struct{}{}
	order := make([]int, n)
	for i := range order {
		order[i] = i
		if o.RowDisabled != nil && o.RowDisabled(i) {
			disabledSet[i] = struct{}{}
			disabledKeys[keyRow(o.RowKey, i)] = struct{}{}
		}
	}
	if o.Compare != nil && sort.Column != "" {
		rows := make([]TableRow, n)
		for i := range rows {
			_, dis := disabledSet[i]
			rows[i] = TableRow{Index: i, Key: keyRow(o.RowKey, i), Disabled: dis}
		}
		descending := sort.Descending
		slices.SortStableFunc(order, func(a, b int) int {
			cmp := o.Compare(rows[a], rows[b])
			if descending {
				return -cmp
			}
			return cmp
		})
	}
	entries := make([]tableRowEntry, n)
	for pos, under := range order {
		_, dis := disabledSet[under]
		entries[pos] = tableRowEntry{
			pos:      pos,
			under:    under,
			key:      keyRow(o.RowKey, under),
			disabled: dis,
			rev:      rev,
		}
	}
	return entries, disabledSet, disabledKeys
}

func (s *TableState) isDisabled(under int) bool {
	if s.disabledSet == nil {
		return false
	}
	_, ok := s.disabledSet[under]
	return ok
}

func (s *TableState) positionOfUnder(under int) int {
	for i, e := range s.order {
		if e.under == under {
			return i
		}
	}
	return -1
}

func (s *TableState) positionOfKey(k any) int {
	if _, none := k.(noSelection); none {
		return -1
	}
	for i, e := range s.order {
		if e.key == k {
			return i
		}
	}
	return -1
}

func (s *TableState) underlying(pos int) int {
	if pos < 0 || pos >= len(s.order) {
		return -1
	}
	return s.order[pos].under
}

func (s *TableState) keyAt(pos int) any {
	if pos < 0 || pos >= len(s.order) {
		return noSelection{}
	}
	return s.order[pos].key
}

func (s *TableState) keySelected(k any) bool {
	if _, none := k.(noSelection); none {
		return false
	}
	switch s.Selection.Mode {
	case TableSelectionSingle:
		return s.selKey != nil && s.selKey.Peek() == k
	case TableSelectionMultiple:
		return s.Selection.Rows != nil && s.Selection.Rows.PeekHas(k)
	}
	return false
}

// removeDisabledKeys takes disabled rows out of a multiple selection, walking
// the smaller of the selection and the disabled keys.
func (s *TableState) removeDisabledKeys() {
	if s.Selection.Rows == nil || len(s.disabledKeys) == 0 {
		return
	}
	if s.Selection.Rows.PeekLen() > len(s.disabledKeys) {
		for key := range s.disabledKeys {
			s.Selection.Rows.Delete(key)
		}
		return
	}
	for _, key := range s.Selection.Rows.PeekKeys() {
		if _, ok := s.disabledKeys[key]; ok {
			s.Selection.Rows.Delete(key)
		}
	}
}

// afterUserChange corrects a selection that landed on a disabled row, keeps
// TableSelection.Row synchronized with the displayed row position, and reports
// whether the user-visible selection changed compared to the last snapshot.
func (s *TableState) afterUserChange(o *TableOptions, navKeys, extend bool) bool {
	if !s.snapshotOK {
		s.takeSnapshot()
		s.leadUnder = s.underlying(s.Selection.Row)
		s.rememberLead(o, s.leadUnder)
	}

	pos := s.positionOfKey(s.selKey.Peek())
	restored := false
	if navKeys && pos >= 0 && pos < len(s.order) && s.order[pos].disabled {
		from := s.savedPosition()
		dir := 1
		if from > pos {
			dir = -1
		}
		if !s.passDisabled(pos, dir, extend) && !extend {
			s.passDisabled(pos, -dir, false)
		}
		pos = s.positionOfKey(s.selKey.Peek())
	}

	if pos >= 0 && pos < len(s.order) && s.order[pos].disabled {
		switch s.Selection.Mode {
		case TableSelectionMultiple:
			s.restoreSnapshot()
		default:
			prev := s.savedPosition()
			s.Selection.Row = prev
			s.selKey.Set(s.keyAt(prev))
		}
		restored = true
	} else {
		s.Selection.Row = pos
		if s.Selection.Mode == TableSelectionMultiple {
			s.removeDisabledKeys()
		}
	}

	under := s.underlying(s.Selection.Row)
	changed := false
	if !restored {
		if o.RowKey != nil {
			changed = s.leadKeyDiffers(o, under)
		} else {
			changed = under != s.leadUnder
		}
		if s.Selection.Mode == TableSelectionMultiple {
			changed = changed || s.Selection.Rows.PeekLen() != s.snapshotLen || s.selectionSetChanged()
		}
	}

	s.leadUnder = under
	s.rememberLead(o, under)
	if changed {
		s.takeSnapshot()
	}
	return changed
}

// passDisabled moves the choice from disabled position pos to the next
// enabled row in dir, choosing it alone or extending the range when extend is set.
func (s *TableState) passDisabled(pos, dir int, extend bool) bool {
	for pos += dir; pos >= 0 && pos < len(s.order); pos += dir {
		if s.order[pos].disabled {
			continue
		}
		k := s.order[pos].key
		s.Selection.Row = pos
		s.selKey.Set(k)
		if s.Selection.Mode == TableSelectionMultiple {
			if !extend {
				s.Selection.Rows.Replace(k)
			} else {
				// Restore snapshot keys first so skipped disabled rows aren't kept,
				// then include everything up to the passed enabled row.
				s.restoreSnapshotKeysOnly()
				s.Selection.Rows.Add(k)
			}
		}
		if s.rows != nil {
			s.rows.ScrollTo(pos, 0)
		}
		return true
	}
	return false
}

func (s *TableState) rememberLead(o *TableOptions, under int) {
	s.leadHas = under >= 0
	s.leadKey = nil
	if s.leadHas {
		s.leadKey = keyRow(o.RowKey, under)
	}
}

func (s *TableState) leadKeyDiffers(o *TableOptions, under int) bool {
	if under < 0 {
		return s.leadHas
	}
	if !s.leadHas {
		return true
	}
	return keyRow(o.RowKey, under) != s.leadKey
}

func (s *TableState) savedPosition() int {
	if s.leadUnder < 0 || s.isDisabled(s.leadUnder) {
		return -1
	}
	return s.positionOfUnder(s.leadUnder)
}

func (s *TableState) restoreSnapshotKeysOnly() {
	if s.Selection.Rows == nil {
		return
	}
	s.Selection.Rows.Replace(s.snapshot...)
}

func (s *TableState) restoreSnapshot() {
	s.restoreSnapshotKeysOnly()
	prev := s.savedPosition()
	s.Selection.Row = prev
	s.selKey.Set(s.keyAt(prev))
}

func (s *TableState) takeSnapshot() {
	s.snapshot = s.snapshot[:0]
	s.snapshotLen = 0
	s.snapshotOK = true
	if s.Selection.Mode != TableSelectionMultiple || s.Selection.Rows == nil {
		if s.snapshotSet != nil {
			clear(s.snapshotSet)
		}
		return
	}
	keys := s.Selection.Rows.PeekKeys()
	if s.snapshotSet == nil {
		s.snapshotSet = make(map[any]struct{}, len(keys))
	} else {
		clear(s.snapshotSet)
	}
	for _, key := range keys {
		s.snapshot = append(s.snapshot, key)
		s.snapshotSet[key] = struct{}{}
	}
	s.snapshotLen = len(keys)
}

func (s *TableState) selectionSetChanged() bool {
	if s.Selection.Rows == nil {
		return len(s.snapshotSet) > 0
	}
	if s.Selection.Rows.PeekLen() != len(s.snapshotSet) {
		return true
	}
	for _, key := range s.Selection.Rows.PeekKeys() {
		if _, ok := s.snapshotSet[key]; !ok {
			return true
		}
	}
	return false
}
