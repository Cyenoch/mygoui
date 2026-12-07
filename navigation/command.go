package navigation

import (
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommandItem is an action found by its label or keywords. Key defaults to
// Label; keys must be unique across the command list and its groups.
type CommandItem struct {
	Key, Label, Keywords, Shortcut string
	Disabled                       bool
	OnSelect                       func()
}

// CommandGroup is a named group of actions in a command list.
type CommandGroup struct {
	Key, Label string
	Items      []CommandItem
}

// CommandState holds the query, list highlight and focus for one command,
// and a revision for item changes a frame cannot see.
//
// Increment Revision (via BumpRevision) when an item or group is edited in place
// without changing the slice or its length.
type CommandState struct {
	Query    *ui.Signal[string]
	Input    ui.Element
	List     list.ListBoxState
	Revision *ui.Signal[uint64]

	results commandResults

	keyQuery     string
	keyHighlight string
	keyPending   bool
}

func (s *CommandState) init() {
	if s.Query == nil {
		s.Query = ui.NewSignal("")
	}
	if s.Revision == nil {
		s.Revision = ui.NewSignal(uint64(0))
	}
}

// BumpRevision tells the command that items changed in place.
func (s *CommandState) BumpRevision() {
	s.init()
	s.Revision.Set(s.Revision.Peek() + 1)
}

// CommandOptions configures a searchable command list.
type CommandOptions struct {
	Label, Placeholder, Empty string
	Items                     []CommandItem
	ItemsFunc                 func() []CommandItem
	Groups                    []CommandGroup
	GroupsFunc                func() []CommandGroup
	State                     *CommandState
	MaxHeight                 float32
	MaxHeightFunc             func() float32
	// Loading marks the results as on their way. The input stays editable;
	// with no results the list shows placeholder rows, with results it dims
	// them and draws a progress line under the input.
	Loading     bool
	LoadingFunc func() bool
	OnSelect    func(key string)
}

func commandItemsOf(o CommandOptions) ([]CommandItem, []CommandGroup) {
	items := o.Items
	if o.ItemsFunc != nil {
		items = o.ItemsFunc()
	}
	groups := o.Groups
	if o.GroupsFunc != nil {
		groups = o.GroupsFunc()
	}
	return items, groups
}

// Command filters caller-supplied actions and activates a highlighted action
// by Enter or a pointer click. The query and highlight survive rebuilds. The
// input is the one Tab stop and controls the list; Escape clears the query.
func Command(o CommandOptions) ui.Element {
	if o.State == nil {
		panic("navigation: Command requires a caller-owned State")
	}
	s := o.State
	s.init()
	c := ui.Current()
	loadingFn := func() bool {
		if o.LoadingFunc != nil {
			return o.LoadingFunc()
		}
		return o.Loading
	}
	activate := func(key string) {
		// Results being replaced are stale: neither Enter nor a press runs one.
		if loadingFn() {
			return
		}
		items, groups := commandItemsOf(o)
		run := func(list []CommandItem) bool {
			for _, item := range list {
				itemKey := item.Key
				if itemKey == "" {
					itemKey = item.Label
				}
				if itemKey == key && !item.Disabled {
					if item.OnSelect != nil {
						item.OnSelect()
					}
					if o.OnSelect != nil {
						o.OnSelect(key)
					}
					return true
				}
			}
			return false
		}
		if run(items) {
			return
		}
		for _, group := range groups {
			if run(group.Items) {
				return
			}
		}
	}
	empty := o.Empty
	if empty == "" {
		empty = locale.M().NoResults
	}
	height := o.MaxHeight
	if height <= 0 {
		height = 320
	}
	maxHeightFn := o.MaxHeightFunc
	if maxHeightFn == nil {
		maxHeightFn = func() float32 { return height }
	}
	label := o.Label
	if label == "" {
		label = locale.M().Search
	}
	root := ui.Column().Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Popover }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).PopoverForeground }),
		mygostyle.Radius(func() float32 { return theme.RadiusScale().LG }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.Overflow(mygostyle.Clip),
	).Busy(loadingFn)

	if s.results.shortcut == nil {
		s.results.shortcut = new(func(string))
	}
	*s.results.shortcut = func(shortcut string) {
		style.Text(ui.Text(shortcut), theme.XS()).Style(mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }))
	}

	root.Children(func() {
		inputFocused := ui.NewSignal(false)
		var input ui.Element
		ui.Row().Style(
			mygostyle.Width(mygostyle.Fill),
			mygostyle.Align(mygostyle.Center),
			mygostyle.Padding(theme.ScaleFor(c, theme.Space(1.5)), theme.ScaleFor(c, theme.Space(3))),
			mygostyle.Gap(theme.ScaleFor(c, theme.Space(2))),
		).Children(func() {
			ui.Icon(lucide.Search()).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).MutedForeground }))
			ed := ui.TextInputBase(s.Query).
				Placeholder(o.Placeholder)
			ed.OnTextKey(func(k ui.TextKey) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyDown, ui.KeyUp, ui.KeyEnter:
				case ui.KeyEscape:
					// A query clears first; Escape on none goes on, as
					// to the dialog holding the command.
					if k.Text() == "" {
						return false
					}
					k.SetText("")
					s.Query.Set("")
					return true
				default:
					return false
				}
				text := k.Text()
				key := commandKeySelection(o, s, text, k.Key)
				if key != "" && k.Key == ui.KeyEnter {
					s.Query.Set(text)
					activate(key)
					if q := s.Query.Peek(); q != text {
						k.SetText(q)
					}
				}
				return true
			})
			input = ed.Element.Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinWidth(0)).
				Label(label).Ref(&s.Input).
				OnFocus(func(focused bool) { inputFocused.Set(focused) })
			style.Text(input, theme.SM()).Style(mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }))
		})

		type commandSnap struct {
			rows     []list.ListBoxItem
			sections []list.ListBoxSection
			keys     []string
			version  uint64
		}
		filtered := ui.NewMemoFunc(func() commandSnap {
			r := s.results.update(o, s.Revision.Get(), s.Query.Get())
			return commandSnap{rows: r.rows, sections: r.sections, keys: r.keys, version: r.version}
		}, func(a, b commandSnap) bool {
			return a.version == b.version
		})

		// The input drives the list: the list is no second Tab stop.
		results := list.ListBox(list.ListBoxOptions{
			Label:                 label,
			ItemsFunc:             func() []list.ListBoxItem { return filtered.Get().rows },
			SectionsFunc:          func() []list.ListBoxSection { return filtered.Get().sections },
			State:                 &s.List,
			Padding:               theme.ScaleFor(c, theme.Space(2)),
			MaxHeightFunc:         maxHeightFn,
			Empty:                 empty,
			NoFocusOnClick:        true,
			KeyboardHighlightFunc: inputFocused.Get,
			Editor:                &s.Input,
			LoadingFunc:           loadingFn,
			OnAction:              activate,
		}).TabStop(false).Label(label)
		input.Controls(results)

		ui.Watch(s.Query.Get, func(q, _ string) {
			if s.keyPending && s.keyQuery == q && s.keyHighlight != "" {
				s.List.SetHighlight(s.keyHighlight)
			} else {
				s.List.HighlightEdge(false)
			}
			s.keyPending = false
		})
	})
	return root
}

// commandKeySelection uses the editor's current text, which can be ahead of
// Query when several native input events arrive before the next frame.
func commandKeySelection(o CommandOptions, s *CommandState, text string, key ui.Key) string {
	s.init()
	keys := s.results.update(o, s.Revision.Peek(), text).keys
	highlight := ""
	if s.keyPending && s.keyQuery == text {
		highlight = s.keyHighlight
	} else if text == s.Query.Peek() {
		highlight = s.List.HighlightKey()
	}
	index := -1
	for i, candidate := range keys {
		if candidate == highlight {
			index = i
			break
		}
	}
	if index < 0 && len(keys) > 0 {
		index = 0
	}
	if key == ui.KeyDown && index >= 0 {
		index = min(index+1, len(keys)-1)
	} else if key == ui.KeyUp && index >= 0 {
		index = max(index-1, 0)
	}
	highlight = ""
	if index >= 0 {
		highlight = keys[index]
	}
	s.keyQuery, s.keyHighlight, s.keyPending = text, highlight, true
	if highlight != "" {
		s.List.SetHighlight(highlight)
	}
	return highlight
}

// commandResults is a command's filtered rows and the enabled keys among
// them in order, rebuilt only when the query, the items or groups, or the
// revision change. The rows' End closures stay valid across frames; they
// draw through shortcut, which Command sets on every build and a long list
// calls later, as its rows come into view during layout.
// It is shared rather than reached through the state, which the caller may
// move.
type commandResults struct {
	items      []CommandItem
	groups     []CommandGroup
	groupItems [][]CommandItem
	revision   uint64
	query      string
	valid      bool
	version    uint64

	rows     []list.ListBoxItem
	sections []list.ListBoxSection
	keys     []string
	shortcut *func(string)
}

// update refilters for text when it or the source changed, and returns r.
func (r *commandResults) update(o CommandOptions, revision uint64, text string) *commandResults {
	items, groups := commandItemsOf(o)
	query := strings.ToLower(strings.TrimSpace(text))
	if r.valid && query == r.query && r.same(items, groups, revision) {
		return r
	}
	r.version++
	r.items, r.groups, r.revision, r.query, r.valid = items, groups, revision, query, true
	r.groupItems = r.groupItems[:0]
	r.keys = nil
	if r.shortcut == nil {
		r.shortcut = new(func(string))
	}
	// Fresh slices: a ListBox built from the previous result may still
	// hold them.
	r.rows = r.filter(items, query)
	r.sections = nil
	for _, group := range groups {
		r.groupItems = append(r.groupItems, group.Items)
		if matches := r.filter(group.Items, query); len(matches) != 0 {
			r.sections = append(r.sections, list.ListBoxSection{Key: group.Key, Label: group.Label, Items: matches})
		}
	}
	return r
}

// same reports whether items and groups are the slices, of the same
// lengths, that the result was filtered from, at the same revision. It keeps
// the slices themselves, so the collector cannot give a new slice the
// address of a remembered one.
func (r *commandResults) same(items []CommandItem, groups []CommandGroup, revision uint64) bool {
	if revision != r.revision || !sameSlice(items, r.items) || !sameSlice(groups, r.groups) {
		return false
	}
	for i := range groups {
		if !sameSlice(groups[i].Items, r.groupItems[i]) {
			return false
		}
	}
	return true
}

func (r *commandResults) filter(source []CommandItem, query string) []list.ListBoxItem {
	var items []list.ListBoxItem
	for _, item := range source {
		if query != "" && !strings.Contains(strings.ToLower(item.Label+" "+item.Keywords), query) {
			continue
		}
		key := item.Key
		if key == "" {
			key = item.Label
		}
		if !item.Disabled {
			r.keys = append(r.keys, key)
		}
		var end func()
		if shortcut := item.Shortcut; shortcut != "" {
			draw := r.shortcut
			end = func() { (*draw)(shortcut) }
		}
		items = append(items, list.ListBoxItem{Key: key, Label: item.Label, Disabled: item.Disabled, End: end})
	}
	return items
}

// sameSlice reports whether a and b are the same elements of the same array.
func sameSlice[T any](a, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}
