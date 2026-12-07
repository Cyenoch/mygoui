package content

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
)

// LogLevels is a set of levels for LogViewerState: the listing narrows to
// the levels in it. The zero set shows every level.
type LogLevels uint8

// LevelSet returns the set holding levels.
func LevelSet(levels ...LogLevel) LogLevels {
	var s LogLevels
	for _, l := range levels {
		s |= 1 << l
	}
	return s
}

// Shows reports whether a line of level l is listed: any level in the zero
// set. A plain line follows the Info level.
func (s LogLevels) Shows(l LogLevel) bool {
	if l == LogPlain {
		l = LogInfo
	}
	return s == 0 || s.has(l)
}

func (s LogLevels) has(l LogLevel) bool { return s&(1<<l) != 0 }

// toggled returns the set with level l added or removed.
func (s LogLevels) toggled(l LogLevel, on bool) LogLevels {
	if on {
		return s | 1<<l
	}
	return s &^ (1 << l)
}

// logFilter is the index of the lines a query and a level set list, kept
// with what it was built from, so a log that grew is scanned from where the
// last scan stopped.
type logFilter struct {
	ready    bool
	query    string // lower case
	levels   LogLevels
	revision int
	scanned  int
	rows     []int // original index of each listed line
}

// filtering reports whether the state lists fewer lines than the log holds.
func (s *LogViewerState) filtering() bool {
	s.init()
	return s.query.Get() != "" || s.levels.Get() != 0
}

// refresh brings the listing up to date with the state and the log's n lines,
// updates rowsSig, and scrolls when the query or levels changed.
func (s *LogViewerState) refresh(lineOf func(int) string, levelOf func(int) LogLevel, follow bool, n int) {
	changed := s.sync(lineOf, levelOf, n)
	var rows []int
	if s.query.Peek() == "" && s.levels.Peek() == 0 {
		rows = make([]int, n)
		for i := range rows {
			rows[i] = i
		}
	} else {
		rows = slices.Clone(s.filter.rows)
	}
	s.rowsSig.Set(rows)
	if changed && s.el != nil {
		if follow {
			s.el.ScrollToEnd()
		} else {
			s.el.ScrollTo(0, style.Start)
		}
	}
}

// sync brings the index up to date with the query, the levels, the revision
// and the n lines of the log, and reports whether the query or the levels
// changed, which takes the list back to the start. A log that was replaced
// or shrank is listed again in place.
func (s *LogViewerState) sync(lineOf func(int) string, levelOf func(int) LogLevel, n int) (changed bool) {
	f := &s.filter
	q := s.query.Peek()
	lvls := s.levels.Peek()
	rev := s.rev.Peek()
	if q == "" && lvls == 0 {
		changed = f.ready
		*f = logFilter{}
		return changed
	}
	query := strings.ToLower(q)
	changed = !f.ready || f.levels != lvls || query != f.query
	switch {
	case !f.ready || f.revision != rev || n < f.scanned || f.levels != lvls ||
		!strings.Contains(query, f.query):
		f.rows, f.scanned = f.rows[:0], 0
	case query != f.query:
		// A longer query lists a subset of the lines listed so far.
		kept := f.rows[:0]
		for _, i := range f.rows {
			if containsFold(lineOf(i), query) {
				kept = append(kept, i)
			}
		}
		f.rows = kept
	}
	f.ready, f.query, f.levels, f.revision = true, query, lvls, rev
	for i := f.scanned; i < n; i++ {
		if lvls != 0 {
			level := LogPlain
			if levelOf != nil {
				level = levelOf(i)
			}
			if !lvls.Shows(level) {
				continue
			}
		}
		if containsFold(lineOf(i), query) {
			f.rows = append(f.rows, i)
		}
	}
	f.scanned = n
	return changed
}

// containsFold reports whether s holds lower, a lower-case string, whatever
// the case of s, without allocating.
func containsFold(s, lower string) bool {
	if lower == "" {
		return true
	}
	for i := 0; i < len(s); {
		if hasPrefixFold(s[i:], lower) {
			return true
		}
		_, w := utf8.DecodeRuneInString(s[i:])
		i += w
	}
	return false
}

func hasPrefixFold(s, lower string) bool {
	for lower != "" {
		if s == "" {
			return false
		}
		a, w := utf8.DecodeRuneInString(s)
		b, v := utf8.DecodeRuneInString(lower)
		if unicode.ToLower(a) != b {
			return false
		}
		s, lower = s[w:], lower[v:]
	}
	return true
}
