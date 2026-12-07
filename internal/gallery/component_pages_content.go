package gallery

import (
	"github.com/Cyenoch/mygoicons/lucide"
	uicontent "github.com/Cyenoch/mygoui/content"
	"github.com/Cyenoch/mygoui/form"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// contentState is the caller-owned text behind the content demos.
type contentState struct {
	ready     bool
	copyText  *ui.Signal[string]
	qrValue   *ui.Signal[string]
	lastLink  *ui.Signal[string]
	clipError *ui.Signal[string]
}

func contentStateOf(s *State) *contentState {
	st := StateOf[contentState](s, "content")
	if !st.ready {
		st.ready = true
		st.copyText = ui.NewSignal("go get github.com/Cyenoch/mygoui")
		st.qrValue = ui.NewSignal("https://github.com/Cyenoch/mygoui")
		st.lastLink = ui.NewSignal("")
		st.clipError = ui.NewSignal("")
	}
	return st
}

const contentGoSample = `// Greet returns a greeting for name.
func Greet(name string) string {
	if name == "" {
		return "Hello!"
	}
	return fmt.Sprintf("Hello, %s! You are visitor %d.", name, 42)
}`

const contentMarkdownSample = "## Release notes\n\n" +
	"Version **0.9** adds *native* Markdown with [links](https://github.com/Cyenoch/mygoui) and `inline code`.\n\n" +
	"- Themed headings and lists\n- Highlighted code blocks\n- [x] Task items\n\n" +
	"> Text stays selectable.\n\n" +
	"```go\nfmt.Println(\"hello\")\n```\n\n" +
	"| Key | Action |\n| --- | --- |\n| Enter | Submit |\n| Esc | Cancel |\n"

func init() {
	RegisterComponent(ComponentPage{
		ID: "copybutton", Title: "CopyButton", Group: "Display", Order: 170,
		Description: "An icon button that copies text and confirms with a check.",
		Examples: []ComponentExample{
			{Title: "Variants", Description: "Ghost and outline faces.",
				Demo: func(s *State) { copyButtonVariantsBody(contentStateOf(s)) }},
			{Title: "Live text", Description: "TextFunc reads the text at activation.",
				Demo: func(s *State) { copyButtonLiveBody(contentStateOf(s)) }},
		},
		Code: `content.CopyButton(content.CopyButtonOptions{
    Text:    "go get github.com/Cyenoch/mygoui",
    Label:   "Copy install command",
    Variant: content.CopyOutline,
})`,
		Params: []ComponentParam{
			{"Text", "string", "\"\"", "Text written to the clipboard."},
			{"TextFunc", "func() string", "nil", "Supplies the text at activation instead of Text."},
			{"Label", "string", "locale Copy", "Accessible name and tooltip."},
			{"Variant", "content.CopyButtonVariant", "CopyGhost", "Ghost or outline face."},
			{"Size", "theme.ButtonSize", "ButtonMedium", "Button size."},
			{"Disabled", "bool", "false", "Stops activation."},
			{"OnError", "func(error)", "nil", "Receives a clipboard failure; no copied state shows."},
		},
		Tokens: []string{"Foreground", "Accent", "Input", "Ring"},
	})

	RegisterComponent(ComponentPage{
		ID: "snippet", Title: "Snippet", Group: "Display", Order: 180,
		Description: "One line of monospace text with a copy button.",
		Examples: []ComponentExample{
			{Title: "Command", Description: "The prefix is shown but not copied.",
				Demo: func(s *State) {
					formsFieldStack(func() {
						uicontent.Snippet(uicontent.SnippetOptions{
							Text: "go get github.com/Cyenoch/mygoui", Prefix: "$", Label: "Install command",
						}).Style(style.Width(style.Fill))
					})
				}},
			{Title: "Without copy",
				Demo: func(s *State) {
					uicontent.Snippet(uicontent.SnippetOptions{Text: "MYGOUI_THEME=dark", NoCopy: true})
				}},
		},
		Code: `content.Snippet(content.SnippetOptions{
    Text:   "go get github.com/Cyenoch/mygoui",
    Prefix: "$",
    Label:  "Install command",
})`,
		Params: []ComponentParam{
			{"Text", "string", "required", "The line shown and copied."},
			{"Prefix", "string", "\"\"", "Shown before the text and left out of the copy."},
			{"Label", "string", "\"\"", "Accessible name of the snippet."},
			{"NoCopy", "bool", "false", "Leaves out the copy button."},
		},
		Tokens: []string{"SurfaceSecondary", "Border", "Foreground", "Muted"},
	})

	RegisterComponent(ComponentPage{
		ID: "highlighter", Title: "Highlighter", Group: "Viewers", Order: 190,
		Description: "A read-only code block with syntax colors and a copy button.",
		Examples: []ComponentExample{
			{Title: "Titled", Description: "A header names the file; long lines scroll.",
				Demo: func(s *State) {
					uicontent.Highlighter(uicontent.HighlighterOptions{
						Code: contentGoSample, Language: "go", Title: "greet.go",
					})
				}},
			{Title: "Wrapped", Description: "Without a header the copy button floats.",
				Demo: func(s *State) {
					uicontent.Highlighter(uicontent.HighlighterOptions{
						Code: `{"name": "mygoui", "private": false, "keywords": ["native", "go", "components"]}`,
						Wrap: true,
					})
				}},
		},
		Code: `content.Highlighter(content.HighlighterOptions{
    Code:     "func main() {\n\tfmt.Println(\"hello\")\n}",
    Language: "go",
    Title:    "main.go",
})`,
		Params: []ComponentParam{
			{"Code", "string", "required", "Source text; blank lines around it are trimmed."},
			{"Language", "string", "\"\"", "Name or alias such as go, ts or sh; unknown renders plain."},
			{"Title", "string", "language name", "Header text, as a file name."},
			{"Wrap", "bool", "false", "Wraps long lines instead of scrolling sideways."},
			{"NoCopy", "bool", "false", "Leaves out the copy button."},
		},
		Tokens: []string{"Code", "CodeForeground", "Border", "Muted", "SuccessForeground", "WarningForeground", "Primary"},
	})

	RegisterComponent(ComponentPage{
		ID: "markdown", Title: "Markdown", Group: "Viewers", Order: 200,
		Description: "Native Markdown in the theme's type scale and colors.",
		Examples: []ComponentExample{
			{Title: "Document",
				Demo: func(s *State) { markdownBody(contentStateOf(s), false) }},
			{Title: "Compact", Description: "The denser scale for messages.",
				Demo: func(s *State) { markdownBody(contentStateOf(s), true) }},
		},
		Code: `content.Markdown(content.MarkdownOptions{
    Source:  "## Notes\n\nNative **Markdown** with ` + "`code`" + `.",
    Compact: true,
    OnLink:  func(url string) { destination.Set(url) },
})`,
		Params: []ComponentParam{
			{"Source", "string", "required", "Markdown text."},
			{"Compact", "bool", "false", "14 DIP text with tighter headings and spacing."},
			{"OnLink", "func(url string)", "nil", "Handles link clicks; nil opens web and mail links."},
		},
		Tokens: []string{"Foreground", "Muted", "Link", "Default", "Border", "MutedBackground", "WarningSoft", "Primary"},
	})

	RegisterComponent(ComponentPage{
		ID: "qrcode", Title: "QRCode", Group: "Display", Order: 210,
		Description: "A crisp QR code of a caller-owned value.",
		Examples: []ComponentExample{
			{Title: "Value", Description: "The code follows the input.",
				Demo: func(s *State) { qrCodeValueBody(contentStateOf(s)) }},
			{Title: "With icon", Description: "An icon raises the level to high.",
				Demo: func(s *State) { qrCodeIconBody() }},
		},
		Code: `if _, err := content.QRCode(content.QRCodeOptions{
    Value: "https://github.com/Cyenoch/mygoui",
    Size:  160,
    Level: content.QRQuartile,
}); err != nil {
    form.FieldError(err.Error())
}`,
		Params: []ComponentParam{
			{"Value", "string", "required", "Text to encode; too long a value returns an error."},
			{"Size", "float32", "160", "Side of the square in DIPs, quiet zone included."},
			{"Level", "content.QRLevel", "QRMedium", "Low, medium, quartile or high error correction."},
			{"Foreground", "ui.Color", "light Foreground", "Module color in both appearances."},
			{"Background", "ui.Color", "light Background", "Ground color in both appearances."},
			{"Icon", "func()", "nil", "Content over the middle; raises Level to QRHigh."},
			{"Label", "string", "Value", "Accessible name."},
		},
		Tokens: []string{"Foreground", "Background"},
	})
}

func copyButtonVariantsBody(st *contentState) {
	ui.Row().Style(style.Gap(theme.Space12), style.Align(style.Center)).Children(func() {
		uicontent.CopyButton(uicontent.CopyButtonOptions{Text: st.copyText.Peek(), Label: "Copy command"})
		uicontent.CopyButton(uicontent.CopyButtonOptions{
			Text: st.copyText.Peek(), Label: "Copy command, outline", Variant: uicontent.CopyOutline,
		})
		uicontent.CopyButton(uicontent.CopyButtonOptions{
			Text: st.copyText.Peek(), Label: "Copy command, small",
			Variant: uicontent.CopyOutline, Size: theme.ButtonSmall,
		})
		uicontent.CopyButton(uicontent.CopyButtonOptions{
			Text: st.copyText.Peek(), Label: "Copy command, disabled", Disabled: true,
		})
	})
}

func copyButtonLiveBody(st *contentState) {
	formsFieldStack(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.Space8), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
				form.Input(st.copyText, form.InputOptions{AriaLabel: "Text to copy", FullWidth: true})
			})
			uicontent.CopyButton(uicontent.CopyButtonOptions{
				TextFunc: st.copyText.Get,
				Label:    "Copy typed text", Variant: uicontent.CopyOutline,
				OnError: func(err error) { st.clipError.Set(err.Error()) },
			})
		})
		ui.Dynamic(func() {
			form.FieldError(st.clipError.Get())
		})
	})
}

func markdownBody(st *contentState, compact bool) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.Space12)).Children(func() {
		uicontent.Markdown(uicontent.MarkdownOptions{
			Source: contentMarkdownSample, Compact: compact,
			OnLink: func(url string) { st.lastLink.Set(url) },
		})
		ui.Show(func() bool { return st.lastLink.Get() != "" }, func() {
			ui.Dynamic(func() {
				formsMutedText(st.lastLink.Get())
			})
		})
	})
}

func qrCodeValueBody(st *contentState) {
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(theme.Scale(320)), style.Gap(theme.Space16), style.Align(style.Center)).Children(func() {
		var errText string
		ui.Dynamic(func() {
			if _, err := uicontent.QRCode(uicontent.QRCodeOptions{Value: st.qrValue.Get()}); err != nil {
				errText = err.Error()
			} else {
				errText = ""
			}
		})
		form.Input(st.qrValue, form.InputOptions{AriaLabel: "QR value", FullWidth: true})
		ui.Dynamic(func() {
			_ = st.qrValue.Get()
			form.FieldError(errText)
		})
	})
}

func qrCodeIconBody() {
	// The value is a constant that always encodes.
	_, _ = uicontent.QRCode(uicontent.QRCodeOptions{
		Value: "https://github.com/Cyenoch/mygoui", Size: 200,
		Icon: func() {
			size := theme.Scale(theme.IconLG)
			ui.Icon(lucide.Github()).Style(
				style.Width(size), style.Height(size),
				style.TextColor(func() style.Color { return theme.ColorsForMode(false).Foreground }),
			)
		},
	})
}
