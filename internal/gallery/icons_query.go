package gallery

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Cyenoch/mygoui/internal/iconcatalog"
)

const (
	maxQueryRunes = 160
	maxTerms      = 16
	exactScore    = 120
)

func limitQuery(s string) string {
	count := 0
	for i, r := range s {
		if count == maxQueryRunes || r == utf8.RuneError {
			return s[:i]
		}
		count++
	}
	return s
}

type iconTerm struct {
	text                                 string
	or, exclude, literal, prefix, suffix bool
}

func (c *iconIndex) parse(query string) []iconTerm {
	q := strings.ToLower(limitQuery(query))
	var terms []iconTerm
	or := false
	for len(q) > 0 && len(terms) < maxTerms {
		switch q[0] {
		case ' ', '\t', '\n', '\r':
			q = q[1:]
			continue
		case '|':
			or = len(terms) > 0
			q = q[1:]
			continue
		}
		t := iconTerm{or: or}
		or = false
		q, t.exclude = strings.CutPrefix(q, "!")
		q, t.literal = strings.CutPrefix(q, "'")
		if !t.literal {
			q, t.prefix = strings.CutPrefix(q, "^")
		}
		if t.prefix {
			q = strings.TrimPrefix(q, "lucide:")
		}
		var word strings.Builder
		for len(q) > 0 && !strings.ContainsRune(" \t\n\r|", rune(q[0])) {
			if q[0] == '\\' && len(q) > 1 {
				q = q[1:]
			} else if q[0] == '$' && (len(q) == 1 || strings.ContainsRune(" \t\n\r|", rune(q[1]))) {
				t.suffix = true
				q = q[1:]
				break
			}
			word.WriteByte(q[0])
			q = q[1:]
		}
		t.text = word.String()
		t.literal = t.literal || t.exclude || t.prefix || t.suffix
		if t.text == "" {
			continue
		}
		for !t.literal && len(t.text) > 0 && t.text[0] >= utf8.RuneSelf && len(terms) < maxTerms {
			n := len(t.text)
			for n > 0 && c.concepts[t.text[:n]] == nil {
				_, size := utf8.DecodeLastRuneInString(t.text[:n])
				n -= size
			}
			if n == 0 {
				break
			}
			terms = append(terms, iconTerm{text: t.text[:n], or: t.or})
			t.text, t.or = t.text[n:], false
		}
		if t.text != "" && len(terms) < maxTerms {
			terms = append(terms, t)
		}
	}
	return terms
}

func (t iconTerm) nameScore(id string) int {
	q := t.text
	if id == q {
		return exactScore
	}
	if t.suffix {
		if !t.prefix && strings.HasSuffix(id, q) {
			return 75
		}
		return 0
	}
	if strings.HasPrefix(id, q) {
		return 90
	}
	if t.prefix {
		return 0
	}
	if pos := strings.Index(id, q); pos > 0 {
		if id[pos-1] == '-' {
			return 75
		}
		return 60
	}
	if !t.literal && len(q) >= 3 && len(q) <= len(id) {
		j := 0
		for i := 0; i < len(id); i++ {
			if id[i] == q[j] {
				j++
				if j == len(q) {
					return 22
				}
			}
		}
	}
	return 0
}

func (c *iconIndex) scoreTerm(t iconTerm, group *[iconcatalog.Count]int) {
	if !t.literal {
		for n, i := range c.concepts[t.text] {
			group[i] = max(group[i], 105-n)
		}
		for _, i := range c.postings[t.text] {
			group[i] = max(group[i], 55)
		}
		if len(t.text) >= 3 {
			start, _ := slices.BinarySearch(c.tags, t.text)
			for _, tag := range c.tags[start:min(start+32, len(c.tags))] {
				if !strings.HasPrefix(tag, t.text) {
					break
				}
				for _, i := range c.postings[tag] {
					group[i] = max(group[i], 50)
				}
			}
		}
		if cat := c.masks[t.text]; cat != nil {
			for i := range c.items {
				if cat.has(i) {
					group[i] = max(group[i], 40)
				}
			}
		}
	}
	if t.text[0] >= utf8.RuneSelf && !t.exclude {
		return
	}
	t.text = strings.ReplaceAll(t.text, " ", "-")
	for i, name := range c.names {
		score := t.nameScore(name.id)
		if t.text == name.goName || t.text == name.joined {
			score = exactScore
		}
		if score < 60 && !t.literal && strings.Contains(name.joined, t.text) {
			score = 60
		}
		for _, alias := range c.items[i].Aliases {
			score = max(score, min(110, t.nameScore(alias)))
		}
		if t.exclude {
			if score == 0 {
				group[i] = max(group[i], 1)
			}
		} else {
			group[i] = max(group[i], score)
		}
	}
}
