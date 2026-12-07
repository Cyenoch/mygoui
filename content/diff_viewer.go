package content

import (
	"strconv"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// DiffLayout places the two texts of a diff.
type DiffLayout uint8

const (
	// DiffUnified shows the new text with deleted lines above their change.
	DiffUnified DiffLayout = iota
	// DiffSplit shows the old text beside the new one, lines aligned.
	DiffSplit
)

// DiffViewerOptions configures a read-only diff of Old against New. Its
// header names the file by Title, which also names the viewer, and shows
// the counts of added and deleted lines, a toggle between the two layouts
// (Layout is where it starts, and follows the option when that changes), a
// way to step through the changes while Height makes the viewer scroll (also
// F7 and Shift+F7) and a button copying New. ContextLines is how many
// unchanged lines stay around each change: 3 when zero, none when negative;
// the rest collapse into separators the user expands, unless ExpandUnchanged
// shows them all. Height makes the viewer scroll within that many DIPs; zero
// makes it as high as its lines. Identical texts show "No changes" in place of
// the lines. OnError receives a clipboard failure of the copy.
type DiffViewerOptions struct {
	Old, New        string
	OldFunc         func() string
	NewFunc         func() string
	Title           string
	Layout          DiffLayout
	LayoutFunc      func() DiffLayout
	ContextLines    int
	ExpandUnchanged bool
	NoLineNumbers   bool
	Wrap            bool
	Height          float32
	OnError         func(error)
}

type diffViewerState struct {
	view           editor.DiffState
	theme          editor.Theme
	added, deleted *ui.Signal[int]
	hunks          *ui.Signal[int]
	hunk           *ui.Signal[int]
	split          *ui.Signal[bool]
	empty          *ui.Signal[bool]
}

// DiffViewer shows what changed between two texts, unified or side by side,
// with line numbers, + and - before the changed lines, added and deleted
// lines tinted in the theme's success and danger roles and the words
// changed within them marked. The texts are selectable. It wraps MyGo's
// native diff viewer, which compares the texts when they change and lays
// out only the lines in view. A unified view numbers a deleted line by the
// old text and any other by the new, in one column.
func DiffViewer(o DiffViewerOptions) ui.Element {
	c := ui.Current()
	root := ui.Column().Style(
		mygostyle.AlignSelf(mygostyle.Stretch),
		mygostyle.MinWidth(0),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Radius(func() float32 { return theme.RadiusScale().XL }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Code }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).CodeForeground }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	)
	if o.Title != "" {
		root.Role(ui.RoleGroup).Label(o.Title)
	}

	oldOf := func() string {
		if o.OldFunc != nil {
			return o.OldFunc()
		}
		return o.Old
	}
	newOf := func() string {
		if o.NewFunc != nil {
			return o.NewFunc()
		}
		return o.New
	}
	layoutOf := func() DiffLayout {
		if o.LayoutFunc != nil {
			return o.LayoutFunc()
		}
		return o.Layout
	}

	st := &diffViewerState{
		added:   ui.NewSignal(0),
		deleted: ui.NewSignal(0),
		hunks:   ui.NewSignal(0),
		hunk:    ui.NewSignal(-1),
		split:   ui.NewSignal(layoutOf() == DiffSplit),
		empty:   ui.NewSignal(false),
	}
	d := &st.view
	applyTexts := func(oldText, newText string) {
		d.Old, d.New = editor.NewBuffer(oldText), editor.NewBuffer(newText)
		added, deleted := d.Stats()
		hunks := len(d.Hunks())
		st.added.Set(added)
		st.deleted.Set(deleted)
		st.hunks.Set(hunks)
		st.hunk.Set(-1)
		st.empty.Set(hunks == 0 && oldText == newText)
	}
	syncLayout := func() {
		if st.split.Peek() {
			d.Layout = editor.DiffSplit
		} else {
			d.Layout = editor.DiffUnified
		}
	}
	applyTexts(oldOf(), newOf())
	syncLayout()

	d.Indicators = editor.DiffClassic
	d.ContextLines, d.ExpandUnchanged = o.ContextLines, o.ExpandUnchanged
	d.NoLineNumbers, d.Wrap, d.FitContent = o.NoLineNumbers, o.Wrap, o.Height <= 0
	d.ScrollPastEnd = o.Height > 0
	d.Font = editor.Font{Family: theme.MonoFontFamily(), Size: theme.Scale(codeFontSize)}
	d.LineHeight = float32(codeLineHeight) / codeFontSize
	d.TabSize = 4
	t := theme.Colors()
	st.theme = editor.Theme{
		Background: t.Code, Text: t.CodeForeground, LineNumber: t.Muted,
		Added: t.Success, Deleted: t.Danger, Modified: t.Info,
	}
	d.Theme = &st.theme

	if o.OldFunc != nil || o.NewFunc != nil || o.LayoutFunc != nil {
		type diffInput struct {
			oldText, newText string
			layout           DiffLayout
		}
		ui.Watch(func() diffInput {
			return diffInput{oldText: oldOf(), newText: newOf(), layout: layoutOf()}
		}, func(next, prev diffInput) {
			if next.layout != prev.layout {
				st.split.Set(next.layout == DiffSplit)
				syncLayout()
			}
			if next.oldText != prev.oldText || next.newText != prev.newText {
				applyTexts(next.oldText, next.newText)
			}
			d.Refresh()
		})
	}

	canStep := func() bool { return o.Height > 0 && st.hunks.Get() > 0 }
	if o.Height > 0 {
		root.OnShortcut(0, ui.KeyF7, func() {
			if st.hunks.Peek() > 0 {
				st.step(1)
			}
		})
		root.OnShortcut(ui.Shift, ui.KeyF7, func() {
			if st.hunks.Peek() > 0 {
				st.step(-1)
			}
		})
	}
	return root.Children(func() {
		diffViewerHeader(st, &o, newOf, canStep, syncLayout)
		ui.Show(st.empty.Get, func() {
			style.Text(ui.Text(locale.M().NoChanges), theme.SM()).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
				mygostyle.Padding(theme.Scale(theme.Space(4))),
			).Unselectable()
		})
		ui.Show(func() bool { return !st.empty.Get() }, func() {
			attrs := []mygostyle.Attr{mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)}
			if o.Height > 0 {
				attrs = append(attrs, mygostyle.Height(o.Height))
			}
			editor.DiffView(d).Style(attrs...)
		})
	})
}

// step scrolls to the change d places after the one last shown, wrapping
// around, and hands keyboard focus to the active diff editor.
func (s *diffViewerState) step(d int) {
	hunks := s.hunks.Peek()
	if hunks <= 0 {
		return
	}
	cur := s.hunk.Peek()
	next := cur + d
	switch {
	case cur < 0 && d < 0:
		next = hunks - 1
	case cur < 0:
		next = 0
	}
	idx := (next + hunks) % hunks
	s.hunk.Set(idx)
	s.view.GoToHunk(idx)
	s.view.Focus()
}

func diffViewerHeader(st *diffViewerState, o *DiffViewerOptions, newOf func() string, canStep func() bool, syncLayout func()) {
	c := ui.Current()
	m := locale.M()
	ts := theme.XS()
	ts.Weight = theme.WeightMedium
	count := theme.XS()
	count.Mono = true
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(theme.Scale(40)),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Gap(theme.Scale(theme.Space(2))),
		mygostyle.Padding(0, theme.Scale(10), 0, theme.Scale(theme.Space(4))),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.BorderWidth(0, 0, theme.Hairline, 0),
	).Children(func() {
		// The title, or the room it would take, keeps the rest at the end.
		style.Text(ui.Text(o.Title), ts).Style(
			mygostyle.Grow(1),
			mygostyle.MinWidth(0),
			mygostyle.SingleLine(true),
		).Unselectable()
		ui.Show(func() bool { return st.hunks.Get() > 0 }, func() {
			// Counts read left to right, as the code does.
			ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Gap(theme.Scale(theme.Space(2)))).Direction(ui.LeftToRight).Children(func() {
				style.Text(ui.Text(func() string { return "+" + strconv.Itoa(st.added.Get()) }), count).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).SuccessForeground }),
				).Unselectable()
				style.Text(ui.Text(func() string { return "−" + strconv.Itoa(st.deleted.Get()) }), count).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).DestructiveForeground }),
				).Unselectable()
			})
		})
		// A button keeps its own alignment, so the row around them
		// centers them in the header.
		ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Scale(theme.Space(1)))).Children(func() {
			ui.Show(canStep, func() {
				ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(theme.Scale(theme.Space(1)))).Children(func() {
					style.Text(ui.Text(func() string {
						total := strconv.Itoa(st.hunks.Get())
						if h := st.hunk.Get(); h >= 0 {
							return strconv.Itoa(h+1) + " / " + total
						}
						return total
					}), count).Style(
						mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
						mygostyle.NoShrink(true),
					).Direction(ui.LeftToRight).Unselectable().Role(ui.RoleStatus)
					for _, b := range []struct {
						label string
						icon  *ui.SVG
						by    int
					}{{m.Previous, lucide.ChevronUp(), -1}, {m.Next, lucide.ChevronDown(), 1}} {
						mygoui.Button(mygoui.ButtonOptions{
							Label: b.label, Icon: b.icon, IconOnly: true, Variant: mygoui.ButtonGhost,
							Size: theme.ButtonSmall, OnClick: func() { st.step(b.by) },
						})
					}
				})
			})
			mygoui.ToggleButton(mygoui.ToggleButtonOptions{
				Label: m.SideBySide, Icon: lucide.Columns2(), IconOnly: true, Variant: mygoui.ToggleOutline,
				Size: theme.ButtonSmall, Selected: st.split,
				OnChange: func(bool) {
					syncLayout()
					st.view.Refresh()
				},
			})
			CopyButton(CopyButtonOptions{TextFunc: newOf, Label: copyLabel(o.Title), Size: theme.ButtonSmall, OnError: o.OnError})
		})
	})
}
