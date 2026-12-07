package form

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/formstyle"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyValue is one row of a KeyValueEditor. ID keeps the row's identity, and
// so its focus, caret and reveal state, when rows before it come and go; rows
// without an ID are told apart by position. A Secret row shows its value
// concealed behind a reveal toggle.
type KeyValue struct {
	ID         string
	Key, Value string
	Secret     bool
}

// KeyValueEditorOptions configures an editor of key and value rows, such as
// environment variables or request headers. Pairs are caller-owned and never
// modified: OnChange reports the row at index as edited, OnAdd asks for a new
// row at the end and OnRemove for the row at index to go, and the caller
// applies each. A nil OnChange makes the rows read-only; a nil OnAdd or
// OnRemove omits that action.
//
// Text pasted into an editor as KEY=VALUE lines (a .env file, with comments,
// blank lines and "export" skipped) is reported to OnPaste as the rows it
// holds instead of being typed in; a single line is taken only in a key
// editor. Without OnPaste the text is pasted as typed.
//
// MarkDuplicateKeys marks every non-empty key that occurs more than once as
// invalid, with a message. ShowHeaders titles the columns. Enter in a key
// moves to its value and Enter in the last row's value asks for a new row.
// The rows are not virtualized: the editor suits tens of rows.
type KeyValueEditorOptions struct {
	Pairs             []KeyValue
	PairsFunc         func() []KeyValue
	AriaLabel         string
	KeyPlaceholder    string
	ValuePlaceholder  string
	AddLabel          string
	MarkDuplicateKeys bool
	ShowHeaders       bool
	Disabled          bool
	OnChange          func(index int, pair KeyValue)
	OnAdd             func()
	OnRemove          func(index int)
	OnPaste           func(pairs []KeyValue)
}

type keyValueState struct {
	focusRow           int
	removedIdx         int
	focusRemovePending bool
	focusRemoveKey     keyValueRowKey
	generation         int
	lastLen            int
	removeEls          map[keyValueRowKey]ui.Element
}

type (
	keyValueStateKey struct{}
	// keyValueRowKey keeps a row's identity by its ID, else its position
	// within a generation of rows.
	keyValueRowKey struct {
		id                string
		index, generation int
	}
)

type keyValueRowData struct {
	key       keyValueRowKey
	index     int
	total     int
	pair      KeyValue
	duplicate bool
}

// KeyValueEditor renders one row of two native editors per pair, a remove
// button after each row and an add button below. The row added through the
// add button takes the focus in its key.
func KeyValueEditor(o KeyValueEditorOptions) ui.Element {
	c := ui.Current()
	m := locale.M()
	if o.KeyPlaceholder == "" {
		o.KeyPlaceholder = m.Key
	}
	if o.ValuePlaceholder == "" {
		o.ValuePlaceholder = m.Value
	}
	if o.AddLabel == "" {
		o.AddLabel = m.Add
	}
	pairsOf := func() []KeyValue {
		if o.PairsFunc != nil {
			return o.PairsFunc()
		}
		return o.Pairs
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space(2))).
		Role(ui.RoleGroup).Label(o.AriaLabel)
	st := &keyValueState{
		removedIdx: -1,
		lastLen:    len(pairsOf()),
		removeEls:  make(map[keyValueRowKey]ui.Element),
	}
	var addBtn ui.Element

	rowsMemo := ui.NewMemoFunc(func() []keyValueRowData {
		pairs := pairsOf()
		if len(pairs) < st.lastLen {
			st.generation++
		}
		st.lastLen = len(pairs)
		var duplicates map[string]int
		if o.MarkDuplicateKeys {
			duplicates = make(map[string]int, len(pairs))
			for _, p := range pairs {
				duplicates[p.Key]++
			}
		}
		out := make([]keyValueRowData, len(pairs))
		for i, p := range pairs {
			rk := keyValueRowKey{id: p.ID}
			if rk.id == "" {
				rk.index, rk.generation = i, st.generation
			}
			out[i] = keyValueRowData{
				key:       rk,
				index:     i,
				total:     len(pairs),
				pair:      p,
				duplicate: p.Key != "" && duplicates[p.Key] > 1,
			}
		}
		return out
	}, func(a, b []keyValueRowData) bool { return slices.Equal(a, b) })

	ui.WatchFunc(rowsMemo.Get, func(rows, _ []keyValueRowData) {
		if st.removedIdx >= 0 {
			idx := st.removedIdx
			st.removedIdx = -1
			if len(rows) == 0 {
				if addBtn.Valid() {
					addBtn.Focus()
				}
			} else {
				target := rows[min(idx, len(rows)-1)].key
				if el, ok := st.removeEls[target]; ok && el.Valid() {
					el.Focus()
				} else {
					st.focusRemovePending = true
					st.focusRemoveKey = target
				}
			}
		}
	}, func(a, b []keyValueRowData) bool { return slices.Equal(a, b) })

	root.Children(func() {
		if o.ShowHeaders {
			keyValueHeaders(c, o)
		}
		ui.ForStore(rowsMemo, func(r keyValueRowData) keyValueRowKey { return r.key }, func(r *ui.Store[keyValueRowData]) {
			keyValueBuildRow(c, o, pairsOf, st, r)
		})
		if o.OnAdd != nil {
			addBtn = mygoui.Button(mygoui.ButtonOptions{
				Label: o.AddLabel, Icon: lucide.Plus(), Variant: mygoui.ButtonOutline,
				Size: theme.ButtonSmall, Disabled: o.Disabled,
				OnClick: func() {
					st.focusRow = len(pairsOf()) + 1
					o.OnAdd()
				},
			}).Style(s.AlignSelf(s.Start))
		}
	})
	return style.Disabled(root, o.Disabled)
}

// keyValueColumns lays a row out as key, value and the remove button.
func keyValueColumns(key any) ui.Element {
	return ui.Box().Key(key).Style(
		s.Columns(s.Tracks(s.Fr(1), s.Fr(1), s.FitContent())),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.Space(2)),
		s.Align(s.Start),
	)
}

// keyValueActionSize is the width and height of the remove button.
func keyValueActionSize() float32 {
	return theme.Scale(theme.ButtonHeight(theme.ButtonSmall))
}

// keyValueHeaders titles the key and value columns.
func keyValueHeaders(c *ui.Context, o KeyValueEditorOptions) {
	keyValueColumns(keyValueStateKey{}).Children(func() {
		for _, title := range []string{o.KeyPlaceholder, o.ValuePlaceholder} {
			style.Text(ui.Text(title), theme.XS()).Style(
				s.FontWeight(s.Weight(theme.WeightMedium)),
				s.TextColor(func() s.Color { return theme.ColorsFor(c).MutedForeground }),
				s.SingleLine(true),
				s.Padding(0, theme.Space(3), 0, theme.Space(3)),
			)
		}
		if o.OnRemove != nil {
			ui.Box().Style(s.Width(keyValueActionSize()))
		} else {
			ui.Box()
		}
	})
}

func keyValueBuildRow(c *ui.Context, o KeyValueEditorOptions, pairsOf func() []KeyValue, st *keyValueState, r *ui.Store[keyValueRowData]) {
	initRow := r.Peek()
	number := strconv.Itoa(initRow.index + 1)
	grid := keyValueColumns(initRow.key)
	revealed := ui.NewSignal(false)
	keySig := ui.NewSignal(initRow.pair.Key)
	valSig := ui.NewSignal(initRow.pair.Value)
	syncing := false

	ui.Watch(func() KeyValue { return r.Select(func(d *keyValueRowData) KeyValue { return d.pair }).Get() }, func(next, _ KeyValue) {
		if syncing {
			return
		}
		if keySig.Peek() != next.Key {
			keySig.Set(next.Key)
		}
		if valSig.Peek() != next.Value {
			valSig.Set(next.Value)
		}
	})

	emitChange := func() {
		if o.OnChange == nil {
			return
		}
		cur := r.Peek()
		next := KeyValue{
			ID:     cur.pair.ID,
			Key:    keySig.Peek(),
			Value:  valSig.Peek(),
			Secret: cur.pair.Secret,
		}
		if next != cur.pair {
			syncing = true
			o.OnChange(cur.index, next)
			syncing = false
			after := pairsOf()
			if cur.index < len(after) && after[cur.index] != next {
				keySig.Set(after[cur.index].Key)
				valSig.Set(after[cur.index].Value)
			}
		}
	}

	var valEl ui.Element
	grid.Children(func() {
		makeEditor := func(sig *ui.Signal[string], placeholder string, isKey bool, inv func() bool, password func() bool) (*ui.TextInputElement, ui.Element) {
			ed := ui.TextInputBase(sig).Placeholder(placeholder).ReadOnly(o.OnChange == nil)
			if password != nil {
				ed.Password(password)
			}
			if o.OnChange != nil {
				ed.OnChange(emitChange)
			}
			if o.OnPaste != nil {
				ed.OnPaste(func(text string) bool {
					pairs, ok := keyValueParse(text, isKey)
					if ok {
						o.OnPaste(pairs)
					}
					return ok
				})
			}
			rowNum := r.Select(func(d *keyValueRowData) int { return d.index })
			el := fieldText(ed.Element).Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(theme.Scale(5), theme.Space(3), theme.Scale(5), theme.Space(3)),
				s.MinHeight(theme.Scale(32)),
				s.Shrink(0),
			).Label(func() string {
				return placeholder + " " + strconv.Itoa(rowNum.Get()+1)
			})
			el = formstyle.SurfaceFocusedFunc(
				el,
				el.Focused,
				func() bool { return inv != nil && inv() },
				func() bool { return o.Disabled },
			)
			return ed, el
		}

		ui.Column().Style(s.MinWidth(0), s.Gap(theme.Space(1))).Children(func() {
			dupSel := r.Select(func(d *keyValueRowData) bool { return d.duplicate })
			keyEd, keyEl := makeEditor(keySig, o.KeyPlaceholder, true, dupSel.Get, nil)
			keyEd.OnSubmit(func() {
				if valEl.Valid() {
					valEl.Focus()
				}
			})
			keyEl.Invalid(dupSel.Get)
			if st.focusRow == initRow.total && initRow.index == initRow.total-1 {
				keyEl.AutoFocus()
				st.focusRow = 0
			}
			ui.Show(dupSel.Get, func() {
				msg := locale.M().DuplicateKey
				keyEl.Description(msg)
				style.Text(ui.Text(msg), theme.HelpText()).Style(
					s.TextColor(func() s.Color { return theme.ColorsFor(c).Destructive }),
					s.Padding(0, theme.Space(0.5), 0, theme.Space(0.5)),
				)
			})
		})
		ui.Box().Style(s.MinWidth(0)).Children(func() {
			var pw func() bool
			if initRow.pair.Secret {
				pw = func() bool { return !revealed.Get() }
			}
			valEd, ve := makeEditor(valSig, o.ValuePlaceholder, false, nil, pw)
			valEl = ve
			valEd.OnSubmit(func() {
				cur := r.Peek()
				if cur.index == cur.total-1 && o.OnChange != nil && o.OnAdd != nil {
					p := KeyValue{ID: cur.pair.ID, Key: keySig.Peek(), Value: valSig.Peek(), Secret: cur.pair.Secret}
					if p != (KeyValue{ID: p.ID, Secret: p.Secret}) {
						st.focusRow = cur.total + 1
						o.OnAdd()
					}
				}
			})
			if initRow.pair.Secret {
				size := keyValueActionSize()
				valEl.Style(s.PaddingEnd(size + theme.Scale(theme.Space(0.5))))
				passwordToggle(revealed, size, o.Disabled, initRow.pair.Key).Style(
					s.Position(s.Absolute),
					s.InsetEnd(theme.Scale(theme.Space(0.5))),
					s.Top(0),
				)
			}
		})
		if o.OnRemove == nil {
			ui.Box()
			return
		}
		name := initRow.pair.Key
		if name == "" {
			name = number
		}
		ui.Box().Style(s.Height(theme.Scale(32)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			remove := mygoui.Button(mygoui.ButtonOptions{
				Label: fmt.Sprintf(locale.M().RemoveNamed, name), Icon: lucide.X(), IconOnly: true,
				Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall, Disabled: o.Disabled,
				OnClick: func() {
					cur := r.Peek()
					st.removedIdx = cur.index
					o.OnRemove(cur.index)
				},
			})
			st.removeEls[initRow.key] = remove
			if st.focusRemovePending && initRow.key == st.focusRemoveKey {
				st.focusRemovePending = false
				remove.AutoFocus()
			}
			ui.OnCleanup(func() { delete(st.removeEls, initRow.key) })
		})
	})
}

// keyValueParse reads KEY=VALUE lines. Blank lines, # comments and a leading
// "export" are skipped, and a value in matching quotes loses them. It
// reports false unless every other line is a pair, and for a single line
// outside a key editor, which is a value being pasted.
func keyValueParse(text string, inKey bool) ([]KeyValue, bool) {
	var pairs []KeyValue
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" || strings.ContainsAny(key, " \t") {
			return nil, false
		}
		value = strings.TrimSpace(value)
		if n := len(value); n >= 2 && (value[0] == '"' || value[0] == '\'') && value[n-1] == value[0] {
			value = value[1 : n-1]
		}
		pairs = append(pairs, KeyValue{Key: key, Value: value})
	}
	return pairs, len(pairs) > 1 || (len(pairs) == 1 && inKey)
}
