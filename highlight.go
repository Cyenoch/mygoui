package mygoui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HighlightOptions configures marked text. Every occurrence of each query
// in Text is marked; queries are trimmed and blank ones ignored. IgnoreCase
// matches letters whatever their case.
type HighlightOptions struct {
	Text        string
	TextFunc    func() string
	Queries     []string
	QueriesFunc func() []string
	IgnoreCase  bool
}

// Highlight shows Text as one paragraph with the matches of Queries marked,
// as the hits of a search. Matches are found rune by rune, so text in any
// script keeps its characters whole, and overlapping or touching matches
// share one mark. The matches are found again only when the options change.
// Style the returned paragraph as any text.
func Highlight(o HighlightOptions) ui.Element {
	c := ui.Current()
	spans := func() []ui.Span {
		text := o.Text
		if o.TextFunc != nil {
			text = o.TextFunc()
		}
		queries := o.Queries
		if o.QueriesFunc != nil {
			queries = o.QueriesFunc()
		}
		t := theme.ColorsFor(c)
		mark := statusColors(&t, ColorWarning)
		look := mygostyle.Of(
			mygostyle.Background(mark.Soft),
			mygostyle.TextColor(mark.SoftForeground),
			mygostyle.Radius(theme.RadiusScale().SM),
		)
		var out []ui.Span
		at := 0
		plain := func(end int) {
			if end > at {
				out = append(out, ui.Span{Text: text[at:end]})
			}
		}
		for _, r := range highlightRanges(text, queries, o.IgnoreCase) {
			plain(r.start)
			out = append(out, ui.Span{Text: text[r.start:r.end], Style: look})
			at = r.end
		}
		plain(len(text))
		return out
	}
	return style.Text(ui.Spans(spans), theme.SM()).Style(
		mygostyle.TextColor(func() mygostyle.Color { return theme.ColorsFor(c).Foreground }),
		mygostyle.MinWidth(0),
	)
}

// highlightRange is a marked run of text, in bytes.
type highlightRange struct{ start, end int }

// highlightRanges returns the runs of text matched by a query, in order,
// with the runs that overlap or touch joined.
func highlightRanges(text string, queries []string, ignoreCase bool) []highlightRange {
	wanted := make([]string, 0, len(queries))
	for _, q := range queries {
		if q = strings.TrimSpace(q); q != "" {
			wanted = append(wanted, q)
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	var ranges []highlightRange
	for i := 0; i < len(text); {
		end := i
		for _, q := range wanted {
			if n, ok := highlightPrefix(text[i:], q, ignoreCase); ok {
				end = max(end, i+n)
			}
		}
		if last := len(ranges) - 1; end > i && last >= 0 && ranges[last].end >= i {
			ranges[last].end = max(ranges[last].end, end)
		} else if end > i {
			ranges = append(ranges, highlightRange{i, end})
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
	}
	return ranges
}

// highlightPrefix reports how many bytes of text the query matches at its
// start. Folding compares runes, since a letter and its other case may
// differ in length.
func highlightPrefix(text, query string, ignoreCase bool) (int, bool) {
	if !ignoreCase {
		return len(query), strings.HasPrefix(text, query)
	}
	n := 0
	for _, want := range query {
		got, size := utf8.DecodeRuneInString(text[n:])
		if size == 0 || !sameLetter(got, want) {
			return 0, false
		}
		n += size
	}
	return n, true
}

func sameLetter(a, b rune) bool {
	if a == b {
		return true
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
}
