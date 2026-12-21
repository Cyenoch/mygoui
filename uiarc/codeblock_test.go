package uiarc_test

import (
	"image/color"
	"math"
	"strings"
	"testing"

	kit "github.com/Cyenoch/mygoui/uiarc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/syntax"
)

func TestSnippetCopiesWithoutPrefix(t *testing.T) {
	appearance := kit.NewAppearance(false, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Box().Style(s.Padding(16), s.Width(520)).Children(func() {
				kit.Snippet("go get github.com/Cyenoch/mygoui", kit.SnippetOptions{
					Prefix: "$",
					Label:  "install command",
				})
			})
		})
	}, 560, 140, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	if !tester.HasExactText("$") || !tester.HasExactText("go get github.com/Cyenoch/mygoui") {
		t.Fatalf("missing snippet text: %v", tester.Texts())
	}
	row, ok := tester.AccessByRole(ui.RoleGroup, "install command")
	copyBtn, hasBtn := tester.Find("Copy install command")
	if !ok || !hasBtn {
		t.Fatalf("missing snippet row or copy button: row=%v btn=%v", ok, hasBtn)
	}
	if diff := math.Abs(float64(copyBtn.Center().Y - row.Bounds.Center().Y)); diff > 1.0 {
		t.Fatalf("Snippet copy button off-center: btn.Center.Y=%.2f row.Center.Y=%.2f", copyBtn.Center().Y, row.Bounds.Center().Y)
	}
	if err := tester.Click("Copy install command"); err != nil {
		t.Fatal(err)
	}
	if got := tester.Clipboard(); got != "go get github.com/Cyenoch/mygoui" {
		t.Fatalf("clipboard got %q, want command without $ prefix", got)
	}
}

func TestCodeBlockSyntaxLineNumbersHighlightSearchAndCollapse(t *testing.T) {
	sample := strings.Join([]string{
		`package main`,
		``,
		`import "fmt"`,
		``,
		`// greet prints a welcome message.`,
		`func greet(name string) {`,
		`	fmt.Println("hello", name, 42)`,
		`}`,
	}, "\n")

	query := ui.NewSignal("greet")
	appearance := kit.NewAppearance(false, kit.Blue)

	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Box().Style(s.Padding(16), s.Width(640)).Children(func() {
				kit.CodeBlock(sample, kit.CodeBlockOptions{
					Filename:          "main.go",
					Language:          "go",
					LineNumbers:       true,
					LineNumbersToggle: true,
					HighlightLines:    []int{6},
					MaxLines:          5,
					MatchQuery:        query.Get,
				})
			})
		})
	}, 680, 480, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	if !tester.HasExactText("main.go") || !tester.HasExactText("go") {
		t.Fatalf("missing CodeBlock header labels: %v", tester.Texts())
	}
	toggleBtn, hasToggle := tester.Find("Toggle line numbers")
	copyBtn, hasCopy := tester.Find("Copy code")
	if !hasToggle || !hasCopy {
		t.Fatalf("missing CodeBlock header buttons: toggle=%v copy=%v", hasToggle, hasCopy)
	}
	if diff := math.Abs(float64(toggleBtn.Center().Y - copyBtn.Center().Y)); diff > 1.0 {
		t.Fatalf("CodeBlock header buttons vertically misaligned: toggle=%.2f copy=%.2f", toggleBtn.Center().Y, copyBtn.Center().Y)
	}
	// Collapsed at MaxLines=5 -> line 6 ("func greet") is hidden until expanded.
	if tester.HasExactText("8") {
		t.Fatalf("expected collapsed CodeBlock to hide line 8, texts=%v", tester.Texts())
	}
	if err := tester.Click("Show all 8 lines"); err != nil {
		t.Fatal(err)
	}
	if !tester.HasExactText("8") || !tester.HasExactText("Show fewer lines") {
		t.Fatalf("expected expanded CodeBlock to show all 8 lines, texts=%v", tester.Texts())
	}

	// Sample each row's right padding, clear of glyphs and search matches.
	img := tester.Image()
	background := func(line string) color.RGBA {
		t.Helper()
		r, ok := tester.Find(line)
		if !ok {
			t.Fatalf("missing code line %q", line)
		}
		return img.RGBAAt(int(r.X+r.W+8), int(r.Center().Y))
	}
	bgPx := background(`func greet(name string) {`)
	plain := background(`	fmt.Println("hello", name, 42)`)
	if bgPx.B <= bgPx.R || bgPx.R >= plain.R || plain.B != plain.R {
		t.Fatalf("expected Blue AccentSubtle on line 6 and a neutral line 7, got %v and %v", bgPx, plain)
	}

	// Verify syntax highlighting produces chromatic token pixels (not monochrome).
	hasChromaticToken := false
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if maxDiff(c) > 25 && c != bgPx {
				hasChromaticToken = true
				break
			}
		}
		if hasChromaticToken {
			break
		}
	}
	if !hasChromaticToken {
		t.Fatal("expected syntax-highlighted chromatic tokens in CodeBlock")
	}

	// Toggle line numbers off and back on.
	if err := tester.Click("Toggle line numbers"); err != nil {
		t.Fatal(err)
	}
	if tester.HasExactText("8") {
		t.Fatal("expected line numbers to hide after toggle")
	}
	if err := tester.Click("Toggle line numbers"); err != nil {
		t.Fatal(err)
	}
	if !tester.HasExactText("8") {
		t.Fatal("expected line numbers to reappear after second toggle")
	}

	// Copy button copies full source.
	if err := tester.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if tester.Clipboard() != sample || !tester.HasExactText("Copied") {
		t.Fatalf("clipboard mismatch or missing Copied label: %q texts=%v", tester.Clipboard(), tester.Texts())
	}
}

func TestCodeBlockBatchedLines(t *testing.T) {
	lang := syntax.LanguageNamed("go")
	lexer := lang.Tokenizer
	t.Cleanup(func() { lang.Tokenizer = lexer })
	calls := 0
	lang.Tokenizer = syntax.TokenizerFunc(func(line string, state uint64, tokens []syntax.Token) ([]syntax.Token, uint64) {
		calls++
		return lexer.Tokenize(line, state, tokens)
	})
	const first = "package demo\n\n// 字形 🌐\nfunc run() {\n\tstart()\n\tstop()\n}\n"
	const tail = "var a = 1\nvar b = 2"
	const extra = "\nvar c = 3\nvar d = 4"
	appearance := kit.NewAppearance(false, kit.Neutral)
	tt := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			kit.CodeBlock(first+"\n"+tail+extra, kit.CodeBlockOptions{Language: "go", LineNumbers: true, MaxLines: 10})
		})
	}, 390, 600, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tt)
	code, ok := tt.Find(first)
	gutter, numbered := tt.Find("1\n2\n3\n4\n5\n6\n7\n8")
	if !ok || !numbered || code.Y != gutter.Y || code.H != gutter.H || code.H != 8*22 {
		t.Fatalf("code and gutter must span eight aligned rows including the blank line: %v %v", code, gutter)
	}
	if !tt.HasExactText(tail) || !tt.HasExactText("9\n10") {
		t.Fatalf("missing collapsed lines: %v", tt.Texts())
	}
	if err := tt.Click("Show all 12 lines"); err != nil {
		t.Fatal(err)
	}
	before := calls
	appearance.Dark.Set(true)
	tt.Frame()
	if before == 0 || calls != before || !tt.HasExactText(tail+extra) || !tt.HasExactText("9\n10\n11\n12") {
		t.Fatalf("theme change lost expanded lines or repeated tokenization (%d → %d): %v", before, calls, tt.Texts())
	}
	if err := tt.Click("Show fewer lines"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText(tail) || !tt.HasExactText("9\n10") || tt.HasText("var d = 4") {
		t.Fatalf("collapse did not restore ten lines: %v", tt.Texts())
	}
}

func TestCodeBlockLanguagesWrapHideHeaderAndReactiveCode(t *testing.T) {
	codeSig := ui.NewSignal(`{"name": "mygoui", "version": 4}`)
	appearance := kit.NewAppearance(true, kit.Neutral)
	tester := ui.NewTesterWith(func() {
		kit.KitProvider(appearance, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(520)).Children(func() {
				kit.CodeBlock(codeSig, kit.CodeBlockOptions{
					Language:   "json",
					HideHeader: true,
					Wrap:       true,
				})
				kit.CodeBlock(`$ echo "hello"`, kit.CodeBlockOptions{Language: "sh"})
				kit.CodeBlock(`.card { border-radius: 18px; }`, kit.CodeBlockOptions{Language: "css"})
			})
		})
	}, 560, 420, ui.TesterOptions{ReduceMotion: true})
	checkRetained(t, tester)

	if !tester.HasExactText("sh") || !tester.HasExactText("css") {
		t.Fatalf("missing sh/css language labels: %v", tester.Texts())
	}
	// HideHeader floats compact CopyButton -> clicking Copy code copies JSON signal text.
	if err := tester.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if tester.Clipboard() != `{"name": "mygoui", "version": 4}` {
		t.Fatalf("unexpected clipboard: %q", tester.Clipboard())
	}
	codeSig.Set(`{"name": "mygoui", "version": 5}`)
	tester.Frame()
	if err := tester.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if tester.Clipboard() != `{"name": "mygoui", "version": 5}` {
		t.Fatalf("reactive CodeBlock did not update copied text: %q", tester.Clipboard())
	}
}

func maxDiff(c color.RGBA) int {
	hi := max(int(c.R), max(int(c.G), int(c.B)))
	lo := min(int(c.R), min(int(c.G), int(c.B)))
	return hi - lo
}
