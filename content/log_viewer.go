package content

import (
	"slices"
	"strconv"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LogLevel tints a log line. Info and plain lines keep the text color.
type LogLevel uint8

const (
	LogPlain LogLevel = iota
	LogDebug
	LogInfo
	LogWarning
	LogError
)

// LogViewerOptions configures a log. Lines is caller-owned; LinesFunc or Line
// and Count/CountFunc supply the lines when the log updates reactively or is
// not held as a slice. Level tints line i. Follow keeps the newest line in view
// while the user is at the end, and shows a button back to it once they scroll
// away. Height is the viewer's height in DIPs; zero makes it as high as its
// lines, up to 320 DIPs. Toolbar adds a search field, the number of lines
// listed while a filter is on, and a toggle for wrapping lines above the lines,
// with a toggle per level when Level is set: the levels pressed are the only
// ones listed, all of them while none is, and a plain line counts as Info.
// Without a Toolbar the application sets the filter in State. OnError receives
// a clipboard failure of a copy.
type LogViewerOptions struct {
	Lines       []string
	LinesFunc   func() []string
	Line        func(i int) string
	Count       int
	CountFunc   func() int
	Level       func(i int) LogLevel
	LineNumbers bool
	Follow      bool
	Label       string
	Height      float32
	Toolbar     bool
	OnError     func(error)
	// State is caller-owned scroll state; the viewer keeps its own when nil.
	State *LogViewerState
}

// LogViewerState holds a log's scroll position and its filter.
//
// Query lists the lines holding it, whatever their case, and marks it in them;
// Levels lists the lines of its levels, every line while it is the zero set.
// Line numbers stay those of the log. Raise Revision with BumpRevision when
// lines change in place or the log is replaced by one of the same length.
// NoWrap shows each line on one row, cut where it ends, rather than wrapped.
type LogViewerState struct {
	el       *ui.ListElement[int, int]
	query    *ui.Signal[string]
	levels   *ui.Signal[LogLevels]
	noWrap   *ui.Signal[bool]
	rev      *ui.Signal[int]
	chosen   *ui.Signal[int]
	rowsSig  *ui.Signal[[]int]
	searchEl ui.Element

	filter logFilter
}

func (s *LogViewerState) init() {
	if s.query == nil {
		s.query = ui.NewSignal("")
	}
	if s.levels == nil {
		s.levels = ui.NewSignal(LogLevels(0))
	}
	if s.noWrap == nil {
		s.noWrap = ui.NewSignal(false)
	}
	if s.rev == nil {
		s.rev = ui.NewSignal(0)
	}
	if s.chosen == nil {
		s.chosen = ui.NewSignal(-1)
	}
	if s.rowsSig == nil {
		s.rowsSig = ui.NewSignalFunc([]int(nil), slices.Equal)
	}
}

// Query returns the current filter query.
func (s *LogViewerState) Query() string {
	s.init()
	return s.query.Get()
}

// SetQuery sets the filter query.
func (s *LogViewerState) SetQuery(q string) {
	s.init()
	s.query.Set(q)
}

// QuerySignal returns the signal holding the filter query.
func (s *LogViewerState) QuerySignal() *ui.Signal[string] {
	s.init()
	return s.query
}

// Levels returns the active log level filter set.
func (s *LogViewerState) Levels() LogLevels {
	s.init()
	return s.levels.Get()
}

// SetLevels sets the log level filter set.
func (s *LogViewerState) SetLevels(l LogLevels) {
	s.init()
	s.levels.Set(l)
}

// LevelsSignal returns the signal holding the log level filter set.
func (s *LogViewerState) LevelsSignal() *ui.Signal[LogLevels] {
	s.init()
	return s.levels
}

// NoWrap reports whether line wrapping is disabled.
func (s *LogViewerState) NoWrap() bool {
	s.init()
	return s.noWrap.Get()
}

// SetNoWrap sets whether line wrapping is disabled.
func (s *LogViewerState) SetNoWrap(on bool) {
	s.init()
	s.noWrap.Set(on)
}

// NoWrapSignal returns the signal controlling line wrapping.
func (s *LogViewerState) NoWrapSignal() *ui.Signal[bool] {
	s.init()
	return s.noWrap
}

// BumpRevision notifies the viewer that lines changed in place.
func (s *LogViewerState) BumpRevision() {
	s.init()
	s.rev.Set(s.rev.Peek() + 1)
}

// Selected returns the signal holding the chosen line's original log index.
func (s *LogViewerState) Selected() *ui.Signal[int] {
	s.init()
	return s.chosen
}

// Focus gives the log list the keyboard focus and reports whether it was mounted.
func (s *LogViewerState) Focus() bool {
	if s.el == nil || !s.el.Valid() {
		return false
	}
	s.el.Focus()
	return true
}

// ScrollToEnd scrolls the log list to the bottom.
func (s *LogViewerState) ScrollToEnd() {
	if s.el != nil {
		s.el.ScrollToEnd()
	}
}

// ScrollTo scrolls row into view according to align.
func (s *LogViewerState) ScrollTo(row int, align mygostyle.Alignment) {
	if s.el != nil {
		s.el.ScrollTo(row, align)
	}
}

// Visible reports the first and last row indices currently visible.
func (s *LogViewerState) Visible() (first, last int) {
	if s.el == nil {
		return 0, 0
	}
	return s.el.Visible()
}

// AtEnd reports whether the log list is scrolled to the bottom.
func (s *LogViewerState) AtEnd() bool {
	return s.el != nil && s.el.AtEnd()
}

// FocusSearch focuses the toolbar's search field, as Cmd+F (Ctrl+F) does
// inside the viewer, for a Find command of the window.
func (s *LogViewerState) FocusSearch() {
	if s.searchEl.Valid() {
		s.searchEl.Focus()
	}
}

// logDefaultMaxHeight bounds a log without a Height, so that it stays
// virtualized however many lines it holds.
const logDefaultMaxHeight = 320

// LogViewer shows monospace log lines, building only those in view. Each
// line's text is selectable; a selection does not span lines. Up and Down
// choose a line while the lines have the focus, and the context-menu key
// opens the chosen line's menu.
func LogViewer(o LogViewerOptions) ui.Element {
	c := ui.Current()
	label := o.Label
	if label == "" {
		label = locale.M().Log
	}
	root := ui.Column().Style(
		mygostyle.AlignSelf(mygostyle.Stretch),
		mygostyle.MinWidth(0),
		mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Radius(func() float32 { return theme.RadiusScale().XL }),
		mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Code }),
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).CodeForeground }),
		mygostyle.BorderWidth(theme.Hairline),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
	).Role(ui.RoleGroup).Label(label)

	st := o.State
	if st == nil {
		st = &LogViewerState{}
	}
	st.init()

	totalOf := func() int {
		if o.CountFunc != nil {
			return o.CountFunc()
		}
		if o.Line != nil {
			return o.Count
		}
		if o.LinesFunc != nil {
			return len(o.LinesFunc())
		}
		return len(o.Lines)
	}
	lineOf := func(i int) string {
		if o.Line != nil {
			return o.Line(i)
		}
		if o.LinesFunc != nil {
			return o.LinesFunc()[i]
		}
		return o.Lines[i]
	}

	st.refresh(lineOf, o.Level, o.Follow, totalOf())

	type syncKey struct {
		query  string
		levels LogLevels
		rev    int
		total  int
	}
	ui.Watch(func() syncKey {
		return syncKey{
			query:  st.query.Get(),
			levels: st.levels.Get(),
			rev:    st.rev.Get(),
			total:  totalOf(),
		}
	}, func(_, _ syncKey) {
		st.refresh(lineOf, o.Level, o.Follow, totalOf())
	})

	pad := theme.Scale(theme.Space(2))
	gutter := func() float32 { return logGutterWidth(c, totalOf()) }

	return root.Children(func() {
		if o.Toolbar {
			logToolbar(st, &o, totalOf)
		}
		if o.Toolbar {
			root.OnShortcut(ui.Cmd, ui.KeyF, func() { st.FocusSearch() })
		}
		body := ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Position(mygostyle.Relative))
		body.Children(func() {
			listAttrs := []mygostyle.Attr{
				mygostyle.Width(mygostyle.Fill),
				mygostyle.MinWidth(0),
				mygostyle.Dynamic(func() mygostyle.Attr {
					if len(st.rowsSig.Get()) == 0 {
						return mygostyle.Of(mygostyle.Margin(0), mygostyle.Height(0), mygostyle.MinHeight(0))
					}
					if o.Height > 0 {
						return mygostyle.Of(mygostyle.Margin(pad, 0), mygostyle.Height(o.Height))
					}
					return mygostyle.Of(mygostyle.Margin(pad, 0), mygostyle.MaxHeight(logDefaultMaxHeight))
				}),
			}
			st.el = ui.List(st.rowsSig, func(i int) int { return i }, func(orig int, _ ui.ListRow) {
				logLine(&o, st, lineOf, orig, gutter)
			}).Select(st.chosen).
				RowLabel(func(orig int) string {
					if o.Level != nil {
						if _, name, ok := logLevelStyle(theme.ColorsFor(c), o.Level(orig)); ok {
							return lineOf(orig) + ", " + name
						}
					}
					return lineOf(orig)
				}).
				Style(listAttrs...)
			if o.Follow {
				st.el.FollowEnd()
			}
			st.el.Element.Direction(ui.LeftToRight).Label(label)

			ui.Show(func() bool { return len(st.rowsSig.Get()) == 0 && st.filtering() }, func() {
				style.Text(ui.Text(locale.M().NoResults), theme.SM()).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
					mygostyle.Padding(theme.Scale(theme.Space(4))),
					mygostyle.TextAlign(mygostyle.Center),
				).Unselectable()
			})

			if o.Follow {
				ui.Show(func() bool {
					return len(st.rowsSig.Get()) > 0 && st.el != nil && !st.el.AtEnd()
				}, func() {
					m := theme.Motion()
					ui.Row().Style(
						mygostyle.Position(mygostyle.Absolute),
						mygostyle.Bottom(pad),
						mygostyle.InsetEnd(theme.Scale(theme.Space(4))),
						mygostyle.Background(func() mygostyle.Color { return theme.ColorsFor(c).Code }),
						mygostyle.Radius(func() float32 { return theme.RadiusScale().LG }),
						mygostyle.Enter(mygostyle.Opacity(0)),
						mygostyle.Exit(mygostyle.Opacity(0)),
						ui.Animate(&ui.Transition{
							Animation: ui.Animation{Duration: m.State, Ease: m.Ease, NonMotion: true},
							Opacity:   true,
							Shadow:    true,
						}),
					).Children(func() {
						mygoui.Button(mygoui.ButtonOptions{
							Label: locale.M().JumpToLatest, Icon: lucide.ArrowDown(), IconOnly: true,
							Variant: mygoui.ButtonOutline, Size: theme.ButtonSmall,
							// The button goes once the end shows; the lines keep the focus.
							OnClick: func() {
								st.ScrollToEnd()
								st.Focus()
							},
						})
					})
				})
			}
		})
	})
}

// logGutterWidth is the room the widest line number takes, estimated from
// the monospace advance.
func logGutterWidth(c *ui.Context, n int) float32 {
	digits := max(2, len(strconv.Itoa(n)))
	return theme.ScaleFor(c, codeFontSize) * 0.62 * float32(digits)
}

func logLine(o *LogViewerOptions, st *LogViewerState, lineOf func(int) string, i int, gutter func() float32) {
	c := ui.Current()
	ts := theme.Code()
	ts.Size, ts.LineHeight = codeFontSize, codeLineHeight
	row := ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.Align(mygostyle.Start),
		mygostyle.Gap(theme.Scale(theme.Space(3))),
		mygostyle.Padding(0, theme.Scale(theme.Space(4))),
	)
	row.ContextMenu(func(m *ui.Menu) {
		msg := locale.M()
		copied := func(err error) {
			if err != nil && o.OnError != nil {
				o.OnError(err)
			}
		}
		m.Item(msg.CopyLine).OnClick(func() {
			c.WriteClipboardThen(lineOf(i), copied)
		})
		m.Item(msg.CopyAll).OnClick(func() {
			c.WriteClipboardThen(st.listedText(lineOf), copied)
		})
	})
	row.Children(func() {
		if o.LineNumbers {
			style.Text(ui.Text(strconv.Itoa(i+1)), ts).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Muted }),
				mygostyle.Width(gutter),
				mygostyle.NoShrink(true),
				mygostyle.TextAlign(mygostyle.End),
			).Unselectable()
		}
		lineColor := func() mygostyle.Color {
			t := theme.ColorsFor(c)
			if o.Level != nil {
				if ink, _, ok := logLevelStyle(t, o.Level(i)); ok {
					return ink
				}
			}
			return t.CodeForeground
		}
		ui.Dynamic(func() {
			_ = st.rev.Get()
			lineText := lineOf(i)
			q := st.query.Get()
			attrs := []mygostyle.Attr{
				mygostyle.Grow(1),
				mygostyle.Basis(0),
				mygostyle.MinWidth(0),
				mygostyle.TextColor(lineColor),
				mygostyle.Dynamic(func() mygostyle.Attr {
					if st.noWrap.Get() {
						return mygostyle.SingleLine(true)
					}
					return mygostyle.Of()
				}),
			}
			if q != "" {
				style.Text(mygoui.Highlight(mygoui.HighlightOptions{
					Text: lineText, Queries: []string{q}, IgnoreCase: true,
				}), ts).Style(attrs...).Selectable()
			} else {
				style.Text(ui.Text(lineText), ts).Style(attrs...).Selectable()
			}
		})
	})
}

// listedText is the lines the viewer lists, one to a row.
func (s *LogViewerState) listedText(lineOf func(int) string) string {
	var b strings.Builder
	for k, orig := range s.rowsSig.Peek() {
		if k > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(lineOf(orig))
	}
	return b.String()
}

// logLevelStyle returns the ink of a level and its name, which assistive
// technology reads with the line; Info and plain lines keep the block's text
// color and are not described.
func logLevelStyle(t theme.Palette, level LogLevel) (mygostyle.Color, string, bool) {
	m := locale.M()
	switch level {
	case LogDebug:
		return t.Muted, m.LevelDebug, true
	case LogWarning:
		return t.WarningForeground, m.LevelWarning, true
	case LogError:
		return t.DestructiveForeground, m.LevelError, true
	}
	return mygostyle.Color{}, "", false
}
