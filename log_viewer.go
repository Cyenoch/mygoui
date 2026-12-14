package mygoui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Cyenoch/mygoicons/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LogLevel identifies the severity of a LogEntry.
type LogLevel uint8

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
)

// String returns the short uppercase label of a LogLevel.
func (l LogLevel) String() string {
	switch l {
	case LogDebug:
		return "DEBUG"
	case LogInfo:
		return "INFO"
	case LogWarn:
		return "WARN"
	case LogError:
		return "ERROR"
	default:
		return "INFO"
	}
}

func logLevelBadgeTone(l LogLevel) BadgeTone {
	switch l {
	case LogDebug:
		return BadgeNeutral
	case LogInfo:
		return BadgeInfo
	case LogWarn:
		return BadgeWarning
	case LogError:
		return BadgeDanger
	default:
		return BadgeNeutral
	}
}

// LogEntry describes a single line in LogViewer.
type LogEntry struct {
	ID        string
	Timestamp string
	Level     LogLevel
	Message   string
}

// LogViewerOptions configures LogViewer.
type LogViewerOptions struct {
	Label       string
	MaxHeight   float32
	Follow      *ui.Signal[bool]
	LevelFilter *ui.Signal[int] // -1 = All, 0..3 = LogLevel
	Query       *ui.Signal[string]
	HideToolbar bool
	OnClear     func()
	Style       []s.Attr
}

func logFilterPill(label string, active func() bool, onClick func(), tokens func() Tokens) ui.Element {
	return ui.ButtonBase().Role(ui.RoleRadio).Label(label).Checked(active).
		BaseStyle(
			s.MinHeight(28), s.Height(28), s.Padding(0, 8), s.Radius(Radii.Pill),
			s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center),
			s.NoShrink(true), s.Cursor(s.CursorPointer), inputMotion,
		).
		Style(s.Dynamic(func() s.Attr {
			t := tokens()
			if active() {
				return s.Of(s.Background(t.Foreground), s.BorderColor(t.Foreground), s.TextColor(t.Background))
			}
			return s.Of(
				s.Background(t.SurfaceMuted), s.BorderColor(t.Border), s.TextColor(t.TextSecondary),
				s.Hover(s.TextColor(t.Foreground), s.BorderColor(t.BorderStrong)),
			)
		})).
		OnClick(onClick).
		Children(func() {
			ui.Text(label).BaseStyle(s.FontSize(TypeScale.XS), s.FontWeight(TypeScale.LabelWeight), s.NoWrap(true))
		})
}

// LogViewer renders a virtualized log stream with level filter pills, SearchInput
// keyword filtering, newMatchHighlight highlighting, beta.13 FollowEnd streaming,
// and copy/clear actions.
func LogViewer(entries *ui.Signal[[]LogEntry], options LogViewerOptions) ui.Element {
	tokens := CurrentTokens()

	maxH := options.MaxHeight
	if maxH <= 0 {
		maxH = 300
	}
	follow := options.Follow
	if follow == nil {
		follow = ui.NewSignal(true)
	}
	levelFilter := options.LevelFilter
	if levelFilter == nil {
		levelFilter = ui.NewSignal(-1)
	}
	query := options.Query
	if query == nil {
		query = ui.NewSignal("")
	}

	searchTerms := ui.NewMemoFunc(func() []string {
		q := strings.TrimSpace(query.Get())
		if q == "" {
			return nil
		}
		return []string{q}
	}, slices.Equal)
	hl := newMatchHighlight(searchTerms.Get, tokens)

	filtered := ui.NewMemoFunc(func() []LogEntry {
		all := entries.Get()
		lvl := levelFilter.Get()
		needle := strings.ToLower(strings.TrimSpace(query.Get()))
		out := make([]LogEntry, 0, len(all))
		for _, e := range all {
			if lvl >= 0 && int(e.Level) != lvl {
				continue
			}
			if needle != "" {
				hay := strings.ToLower(e.Timestamp + " " + e.Level.String() + " " + e.Message)
				if !strings.Contains(hay, needle) {
					continue
				}
			}
			out = append(out, e)
		}
		return out
	}, nil)

	formatCopyText := func() string {
		rows := filtered.Peek()
		var b strings.Builder
		for i, r := range rows {
			if i > 0 {
				b.WriteByte('\n')
			}
			if r.Timestamp != "" {
				b.WriteString(r.Timestamp)
				b.WriteByte(' ')
			}
			b.WriteByte('[')
			b.WriteString(r.Level.String())
			b.WriteString("] ")
			b.WriteString(r.Message)
		}
		return b.String()
	}

	var list *ui.ListElement[LogEntry, string]

	root := ui.Column().BaseStyle(
		s.Width(s.Fill), s.MinWidth(0), s.Radius(Radii.Panel), s.BorderWidth(1), s.Overflow(s.Clip),
	).Style(s.Dynamic(func() s.Attr {
		t := tokens()
		return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.TextColor(t.Foreground), t.Shadows.RestingAttr())
	})).Style(options.Style...)
	if options.Label != "" {
		root.Role(ui.RoleGroup).Label(options.Label)
	}

	return root.Children(func() {
		if !options.HideToolbar {
			ui.Row().BaseStyle(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Wrap(true),
				s.Width(s.Fill), s.Padding(8, 10), s.Gap(6), s.BorderWidth(0, 0, 1, 0),
			).Style(s.Dynamic(func() s.Attr {
				return s.BorderColor(tokens().BorderSubtle)
			})).Children(func() {
				ui.Row().Role(ui.RoleRadioGroup).Label("Log levels").
					BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(3), s.NoShrink(true)).
					Children(func() {
						filters := []struct {
							label string
							val   int
						}{
							{"All", -1},
							{"Debug", int(LogDebug)},
							{"Info", int(LogInfo)},
							{"Warn", int(LogWarn)},
							{"Error", int(LogError)},
						}
						for _, f := range filters {
							item := f
							logFilterPill(item.label, func() bool { return levelFilter.Get() == item.val }, func() {
								levelFilter.Set(item.val)
							}, tokens)
						}
					})

				SearchInput(query, InputOptions{
					Label:       "Filter logs",
					Placeholder: "Filter logs...",
					Style:       []s.Attr{s.Grow(1), s.MinWidth(96), s.MinHeight(30), s.Height(30), s.Radius(10)},
				})

				ui.ButtonBase().Role(ui.RoleToggleButton).Label("Follow").Checked(follow).
					BaseStyle(
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
						s.Height(28), s.MinHeight(28), s.Padding(0, 9), s.Radius(Radii.Pill),
						s.BorderWidth(1), s.NoShrink(true), s.Cursor(s.CursorPointer), inputMotion,
					).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						if follow.Get() {
							return s.Of(s.Background(t.Control.OnSubtle), s.BorderColor(t.Control.On.Alpha(.35)), s.TextColor(t.Foreground))
						}
						return s.Of(s.Background(t.Surface), s.BorderColor(t.Border), s.TextColor(t.TextSecondary), s.Hover(s.TextColor(t.Foreground)))
					})).
					OnClick(func() {
						next := !follow.Peek()
						follow.Set(next)
						if next && list != nil && list.Valid() {
							list.ScrollToEnd()
						}
					}).
					Children(func() {
						ui.Icon(lucide.ArrowDownToLine()).BaseStyle(s.Size(13), s.NoShrink(true)).AccessHidden(true)
						ui.Text("Follow").BaseStyle(s.FontSize(TypeScale.XS), s.FontWeight(TypeScale.LabelWeight), s.NoWrap(true))
					})

				CopyButton("", formatCopyText, CopyOptions{
					Button: ButtonOptions{
						Variant: Ghost,
						Size:    Small,
						Override: Override{
							Style: []s.Attr{s.Size(28), s.MinHeight(28), s.Radius(9)},
						},
					},
				}).Label("Copy logs")

				ui.ButtonBase().Label("Clear logs").
					BaseStyle(shellIconButtonFace, s.Size(28), s.Radius(9)).
					Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
					OnClick(func() {
						if options.OnClear != nil {
							options.OnClear()
							return
						}
						entries.Set(nil)
					}).
					Children(func() { ui.Icon(lucide.Trash2()).BaseStyle(s.Size(14)).AccessHidden(true) })
			})
		}

		body := ui.Box().BaseStyle(s.Width(s.Fill), s.Height(maxH), s.MinWidth(0))
		body.Children(func() {
			list = VirtualList(filtered, func(e LogEntry) string {
				if e.ID != "" {
					return e.ID
				}
				return fmt.Sprintf("%s|%d|%s", e.Timestamp, e.Level, e.Message)
			}, func(entry LogEntry, _ ui.ListRow) {
				if entry.Timestamp != "" {
					ui.Text(entry.Timestamp).BaseStyle(
						s.Font(monoFontFamily), s.FontSize(TypeScale.XS), s.FontFeatures("tnum"),
						s.NoWrap(true), s.NoShrink(true),
					).Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
				}
				BadgeWith(entry.Level.String(), BadgeOptions{
					Tone: logLevelBadgeTone(entry.Level),
					Size: Small,
					Override: Override{
						Style: []s.Attr{s.MinWidth(52), s.Justify(s.Center), s.NoShrink(true)},
					},
				})
				ui.Text(entry.Message).BaseStyle(
					s.Font(monoFontFamily), s.FontSize(codeBlockFontSize),
					s.SingleLine(true), s.Grow(1), s.MinWidth(0),
				).HighlightText(hl).Style(s.TextColor(func() s.Color { return tokens().Foreground }))
			}, ListOptions{
				Label:      "Log entries",
				RowHeight:  32,
				Borderless: true,
				Style:      []s.Attr{s.Width(s.Fill), s.Height(s.Fill), s.Radius(0), s.Padding(6)},
			})

			list.FollowEnd().FollowAnimation(defaults.Spring.Smooth)
			if !follow.Peek() {
				list.HoldPlace()
			}
			ui.Effect(func() {
				_ = filtered.Get()
				if !follow.Peek() && list.Valid() {
					list.HoldPlace()
				}
			})

			collectionEmpty(body, list, filtered, func() {
				ui.Box().BaseStyle(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).
					Children(func() {
						EmptyState("No matching log entries", NoticeOptions{
							Description: "Adjust the level filter or search query, or wait for new events.",
						})
					})
			})
		})
	})
}
