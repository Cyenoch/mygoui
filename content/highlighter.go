package content

import (
	"slices"
	"strings"

	"github.com/Cyenoch/mygoui/internal/style"
	"github.com/Cyenoch/mygoui/theme"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HighlighterOptions configures a read-only code block. Language is a name
// or common alias ("go", "ts", "sh"); an unknown or empty one renders the
// code plain. Title replaces the language name in the header, as a file
// name. Wrap wraps long lines instead of scrolling them sideways. NoCopy
// leaves out the copy button.
type HighlighterOptions struct {
	Code     string
	CodeFunc func() string
	Language string
	Title    string
	Wrap     bool
	NoCopy   bool
}

// codeFontSize and codeLineHeight are the monospace metrics of code blocks
// and snippets, in DIPs before the text scale.
const (
	codeFontSize   = 13
	codeLineHeight = 20
)

type highlighted struct {
	code  string
	spans []ui.Span
	name  string
}

// Highlighter shows code in the monospace face, colouring comments,
// strings, numbers and keywords of the languages it knows. The code is
// selectable; the copy button copies all of it. Blank lines around the code
// are trimmed.
func Highlighter(o HighlighterOptions) ui.Element {
	c := ui.Current()
	trimmed := func() string {
		raw := o.Code
		if o.CodeFunc != nil {
			raw = o.CodeFunc()
		}
		return strings.TrimRight(strings.TrimLeft(raw, "\r\n"), " \t\r\n")
	}
	hl := ui.NewMemoFunc(func() highlighted {
		code := trimmed()
		t := theme.ColorsFor(c)
		res := highlighted{code: code, spans: []ui.Span{{Text: code}}}
		if s, ok := syntaxFor(o.Language); ok {
			res.spans, res.name = highlight(code, s, syntaxColorsOf(t)), s.name
		}
		return res
	}, func(a, b highlighted) bool {
		return a.code == b.code && a.name == b.name && slices.EqualFunc(a.spans, b.spans, func(x, y ui.Span) bool {
			return x.Text == y.Text
		})
	})

	initial := hl.Get()
	title := o.Title
	if title == "" {
		title = initial.name
	}
	if title == "" {
		title = o.Language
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
	)
	if title != "" {
		root.Role(ui.RoleGroup).Label(title)
	}
	copyButton := func() ui.Element {
		return CopyButton(CopyButtonOptions{
			TextFunc: func() string { return hl.Peek().code },
			Label:    copyLabel(o.Title),
			Size:     theme.ButtonSmall,
		})
	}
	return root.Children(func() {
		if title != "" {
			highlighterHeader(title, !o.NoCopy, copyButton)
		}
		floats := title == "" && !o.NoCopy
		highlighterBody(func() []ui.Span { return hl.Get().spans }, o.Wrap, floats)
		if floats {
			// Code is laid out left to right, so its free corner is the right.
			inset := theme.Scale(theme.Space(2))
			copyButton().Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Top(inset),
				mygostyle.Right(inset),
			)
		}
	})
}

func highlighterHeader(title string, copies bool, copyButton func() ui.Element) {
	c := ui.Current()
	ts := theme.XS()
	ts.Weight = theme.WeightMedium
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(theme.Scale(40)),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Justify(mygostyle.SpaceBetween),
		mygostyle.Gap(theme.Scale(theme.Space(2))),
		mygostyle.Padding(0, theme.Scale(10), 0, theme.Scale(theme.Space(4))),
		mygostyle.BorderColor(func() mygostyle.Color { return theme.ColorsFor(c).Border }),
		mygostyle.BorderWidth(0, 0, theme.Hairline, 0),
	).Children(func() {
		style.Text(ui.Text(title), ts).Style(
			mygostyle.MinWidth(0),
			mygostyle.SingleLine(true),
		).Unselectable()
		if copies {
			copyButton()
		}
	})
}

// highlighterBody builds the code. reserve keeps wrapped lines clear of a
// copy button floating over the top right corner.
func highlighterBody(spans func() []ui.Span, wrap, reserve bool) {
	c := ui.Current()
	var outer ui.Element
	if wrap {
		outer = ui.Column()
	} else {
		outer = ui.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX))
	}
	// Code reads left to right in a right-to-left interface too.
	outer.Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Direction(ui.LeftToRight).Children(func() {
		pad := theme.Scale(theme.Space(4))
		right := pad
		if reserve {
			right += theme.Scale(theme.ButtonHeight(theme.ButtonSmall))
		}
		innerAttrs := []mygostyle.Attr{mygostyle.Padding(pad, right, pad, pad)}
		if !wrap {
			innerAttrs = append(innerAttrs, mygostyle.NoShrink(true))
		}
		ui.Column().Style(innerAttrs...).Children(func() {
			textAttrs := []mygostyle.Attr{
				mygostyle.Font(func() string { return theme.MonoFontFamily() }),
				mygostyle.FontSize(func() float32 { return theme.ScaleFor(c, codeFontSize) }),
				mygostyle.FixedLineHeight(func() float32 { return theme.ScaleFor(c, codeLineHeight) }),
				mygostyle.TabSize(4),
			}
			if !wrap {
				textAttrs = append(textAttrs, mygostyle.NoWrap(true))
			}
			ui.Spans(spans).Style(textAttrs...).Selectable()
		})
	})
}
