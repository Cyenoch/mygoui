package uiarc

import (
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InlineEditPhase is the explicit state machine of InlineEdit.
type InlineEditPhase uint8

const (
	InlineIdle InlineEditPhase = iota
	InlineEditing
	InlineError
)

// InlineEditBlurAction determines how InlineEdit responds when focus leaves the editor.
type InlineEditBlurAction uint8

const (
	InlineBlurCommit InlineEditBlurAction = iota
	InlineBlurCancel
)

// InlineEditVariant selects body or title typography for InlineEdit.
type InlineEditVariant uint8

const (
	InlineBody InlineEditVariant = iota
	InlineTitle
)

// InlineEditOptions configures InlineEdit.
type InlineEditOptions struct {
	Label       string
	Placeholder string
	BlurAction  InlineEditBlurAction
	Variant     InlineEditVariant
	Validate    func(string) string
	OnCommit    func(string) error
	ShowActions bool
	Phase       *ui.Signal[InlineEditPhase]
	Style       []s.Attr
}

func inlineEditFontAttr(v InlineEditVariant) s.Attr {
	if v == InlineTitle {
		return s.Of(s.FontSize(TypeScale.XL), s.FontWeight(TypeScale.HeadingWeight))
	}
	return s.Of(s.FontSize(TypeScale.SM), s.FontWeight(TypeScale.BodyWeight))
}

// InlineEdit renders click-to-edit text that switches in place to a neutral-focus
// input, supporting Enter commit, Escape revert, configurable blur behavior, and placeholders.
func InlineEdit(value *ui.Signal[string], options InlineEditOptions) ui.Element {
	window := ui.Current()
	tokens := CurrentTokens()

	phase := options.Phase
	if phase == nil {
		phase = ui.NewSignal(InlineIdle)
	}
	draft := ui.NewSignal(ui.Untrack(value.Get))
	errMsg := ui.NewSignal("")

	placeholder := options.Placeholder
	if placeholder == "" {
		placeholder = "Click to edit"
	}
	ariaLabel := options.Label
	if ariaLabel == "" {
		ariaLabel = "Edit text"
	}

	var displayBtn ui.Element
	var editor *ui.TextInputElement
	var reverting bool

	isEditing := func() bool {
		p := phase.Get()
		return p == InlineEditing || p == InlineError
	}

	startEdit := func() {
		if phase.Peek() == InlineEditing || phase.Peek() == InlineError {
			return
		}
		draft.Set(value.Peek())
		errMsg.Set("")
		phase.Set(InlineEditing)
		window.Post(func() {
			if editor != nil && editor.Valid() {
				editor.Focus()
			}
		})
	}

	cancelEdit := func(refocus bool) {
		reverting = true
		draft.Set(value.Peek())
		errMsg.Set("")
		phase.Set(InlineIdle)
		reverting = false
		if refocus {
			window.Post(func() {
				if displayBtn.Valid() && phase.Peek() == InlineIdle {
					displayBtn.Focus()
				}
			})
		}
	}

	commitEdit := func(refocus bool) {
		next := draft.Peek()
		if options.Validate != nil {
			if msg := options.Validate(next); msg != "" {
				errMsg.Set(msg)
				phase.Set(InlineError)
				return
			}
		}
		if options.OnCommit != nil {
			if err := options.OnCommit(next); err != nil {
				errMsg.Set(err.Error())
				phase.Set(InlineError)
				return
			}
		}
		value.Set(next)
		errMsg.Set("")
		phase.Set(InlineIdle)
		if refocus {
			window.Post(func() {
				if displayBtn.Valid() && phase.Peek() == InlineIdle {
					displayBtn.Focus()
				}
			})
		}
	}

	ui.Watch(draft.Get, func(_, _ string) {
		if phase.Peek() == InlineError {
			errMsg.Set("")
			phase.Set(InlineEditing)
		}
	})

	fontAttr := inlineEditFontAttr(options.Variant)
	minH := float32(36)
	if options.Variant == InlineTitle {
		minH = ControlHeights.Medium
	}

	root := ui.Column().BaseStyle(s.MinWidth(0)).Style(options.Style...)
	return root.Children(func() {
		ui.Show(isEditing, func() {
			shell := ui.Row().Group().BaseStyle(
				shellBoxFace, s.MinHeight(minH), s.Padding(0, 10), s.Gap(8),
			).Style(s.Dynamic(func() s.Attr {
				t := tokens()
				invalid := phase.Get() == InlineError
				return inputBorderedStyle(t, t.Foreground, true, invalid)
			}))
			shell.Children(func() {
				ed := headless.Input(draft)
				editor = ed
				ed.FocusRing(false)
				ed.BaseStyle(shellEditorFace, fontAttr, s.MinHeight(minH-8)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.TextColor(t.Foreground), s.PlaceholderColor(t.TextMuted))
					})).
					Label(ariaLabel)
				if placeholder != "" {
					ed.Placeholder(placeholder)
				}
				ed.OnSubmit(func() { commitEdit(true) })
				ed.OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						cancelEdit(true)
						return true
					}
					return false
				})
				ed.OnFocus(func(in bool) {
					if in || reverting {
						return
					}
					if p := phase.Peek(); p != InlineEditing && p != InlineError {
						return
					}
					if options.BlurAction == InlineBlurCancel {
						cancelEdit(false)
					} else {
						commitEdit(false)
					}
				})
			})
		}, func() {
			btn := headless.Button(ariaLabel).Group().Role(ui.RoleButton).Ref(&displayBtn).
				BaseStyle(
					s.Direction(s.Horizontal), s.Align(s.Center), s.MinHeight(minH),
					s.Padding(0, 10), s.Gap(8), s.Radius(Radii.Control), s.BorderWidth(1),
					s.Cursor(s.CursorText), inputMotion,
				).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(
						s.Background(s.Transparent), s.BorderColor(s.Transparent),
						s.Hover(s.Background(t.SurfaceMuted), s.BorderColor(t.Border)),
						s.Focused(s.BorderColor(t.Foreground), s.Background(t.SurfaceMuted)),
					)
				})).
				OnClick(startEdit).
				OnKey(func(k ui.KeyEvent) bool {
					if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace || k.Key == ui.KeyF2) {
						startEdit()
						return true
					}
					return false
				})
			btn.Children(func() {
				ui.Text(func() string {
					if v := value.Get(); v != "" {
						return v
					}
					return placeholder
				}).BaseStyle(fontAttr, s.SingleLine(true), s.Grow(1), s.MinWidth(0)).
					Style(s.TextColor(func() s.Color {
						t := tokens()
						if value.Get() == "" {
							return t.TextMuted
						}
						return t.Foreground
					}))
				ui.Icon(lucide.Pencil()).BaseStyle(s.Size(13), s.NoShrink(true)).
					Style(s.Dynamic(func() s.Attr {
						t := tokens()
						return s.Of(s.TextColor(t.TextMuted), s.GroupHover(s.TextColor(t.Foreground)))
					})).
					AccessHidden(true)
			})
		})

		ui.Show(func() bool {
			return errMsg.Get() != "" || (options.ShowActions && isEditing())
		}, func() {
			ui.AttachTo(root, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4}, func(panel ui.Element) {
				panel.BaseStyle(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
					s.Padding(4, 6), s.Radius(Radii.Control), s.BorderWidth(1),
				).Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(s.Background(t.SurfaceRaised), s.BorderColor(t.Border), t.Shadows.RaisedAttr())
				}))
				ui.Show(func() bool { return errMsg.Get() != "" }, func() {
					ui.Text(errMsg).BaseStyle(s.FontSize(TypeScale.XS), s.Padding(0, 4), s.SingleLine(true)).
						Style(s.TextColor(func() s.Color { return tokens().Danger }))
				})
				if options.ShowActions {
					ui.Show(isEditing, func() {
						ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4)).Children(func() {
							headless.Button("Save").KeepFocus().
								BaseStyle(shellIconButtonFace, s.Size(26), s.Radius(Radii.Pill)).
								Style(s.Dynamic(func() s.Attr {
									t := tokens()
									return s.Of(s.Background(t.Foreground), s.TextColor(t.Background))
								})).
								OnClick(func() { commitEdit(true) }).
								Children(func() { ui.Icon(lucide.Check()).BaseStyle(s.Size(13)).AccessHidden(true) })
							headless.Button("Cancel").KeepFocus().
								BaseStyle(shellIconButtonFace, s.Size(26), s.Radius(Radii.Pill)).
								Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
								OnClick(func() { cancelEdit(true) }).
								Children(func() { ui.Icon(lucide.X()).BaseStyle(s.Size(13)).AccessHidden(true) })
						})
					})
				}
			})
		})
	})
}

// OTPInputOptions configures OTPInput.
type OTPInputOptions struct {
	Label        string
	Length       int
	Groups       []int
	Alphanumeric bool
	Masked       bool
	Error        string
	Invalid      bool
	InvalidFunc  func() bool
	Disabled     bool
	DisabledFunc func() bool
	OnComplete   func(string)
	OnSubmit     func()
	Style        []s.Attr
}

// OTPInput renders a segmented verification code input backed by beta.13 ui.OneTimeCodeInput
// with tabular-nums alignment, neutral Foreground focus borders, paste distribution, and error/disabled states.
func OTPInput(value *ui.Signal[string], options OTPInputOptions) ui.Element {
	tokens := CurrentTokens()
	isInvalid := func() bool {
		if options.Error != "" || options.Invalid {
			return true
		}
		if options.InvalidFunc != nil {
			return options.InvalidFunc()
		}
		return false
	}
	isDisabled := func() bool {
		if options.Disabled {
			return true
		}
		if options.DisabledFunc != nil {
			return options.DisabledFunc()
		}
		return false
	}

	neutralTheme := ui.NewMemo(func() *ui.Theme {
		t := tokens()
		th := t.Theme()
		// Force neutral Foreground focus ring/border on active slot regardless of outer accent.
		th.Accent = t.Foreground
		th.Focus = t.Foreground
		th.Border = t.BorderStrong
		return th
	})

	root := ui.Column().BaseStyle(s.Gap(6), s.MinWidth(0)).Style(options.Style...)
	return root.Children(func() {
		ui.Themed(neutralTheme.Get).Style(s.Background(s.Transparent)).Children(func() {
			otp := ui.OneTimeCodeInput(value)
			if options.Length > 0 {
				otp.Length(options.Length)
			}
			if len(options.Groups) > 0 {
				otp.Groups(options.Groups...)
			}
			if options.Alphanumeric {
				otp.Alphanumeric()
			}
			if options.Masked {
				otp.Masked(true)
			}
			if options.Label != "" {
				otp.Label(options.Label)
			}
			if options.OnComplete != nil {
				otp.OnComplete(options.OnComplete)
			}
			if options.OnSubmit != nil {
				otp.OnSubmit(options.OnSubmit)
			}
			otp.Invalid(isInvalid).Disabled(isDisabled).
				BaseStyle(
					s.Gap(8), s.Radius(Radii.Inner(Radii.Control, 6)),
					s.FontSize(TypeScale.LG), s.FontWeight(TypeScale.LabelWeight),
					s.FontFeatures("tnum"),
				).
				Style(s.Dynamic(func() s.Attr {
					t := tokens()
					return s.Of(
						s.BorderColor(t.BorderStrong),
						s.Hover(s.BorderColor(t.Foreground)),
						s.Invalid(s.BorderColor(t.Danger)),
					)
				})).
				FocusRingColor(s.Transparent)
		})
		if options.Error != "" {
			ui.Text(options.Error).BaseStyle(s.FontSize(TypeScale.XS)).
				Style(s.TextColor(func() s.Color { return tokens().Danger }))
		}
	})
}

// ShortcutRecorderOptions configures ShortcutRecorder.
type ShortcutRecorderOptions struct {
	Label           string
	Placeholder     string
	RecordingPrompt string
	Validate        func(ui.KeyShortcut) error
	OnRecording     func(bool)
	Disabled        bool
	Style           []s.Attr
}

func shortcutKeyTokens(k ui.KeyShortcut) []string {
	raw := k.String()
	if raw == "" {
		return nil
	}
	if runtime.GOOS == "darwin" {
		var out []string
		rest := raw
		for len(rest) > 0 {
			r, size := utf8.DecodeRuneInString(rest)
			if r == '⌃' || r == '⌥' || r == '⇧' || r == '⌘' {
				out = append(out, string(r))
				rest = rest[size:]
				continue
			}
			break
		}
		if rest != "" {
			out = append(out, rest)
		}
		return out
	}
	parts := strings.Split(raw, "+")
	out := make([]string, 0, len(parts))
	for i, part := range parts {
		if part == "" {
			if i == len(parts)-1 && len(out) > 0 {
				out = append(out, "+")
			}
			continue
		}
		out = append(out, part)
	}
	return out
}

// ShortcutRecorder wraps beta.13 ui.ShortcutRecorder to capture native keyboard
// shortcuts and render recorded key combinations as flat centered Kbd caps.
func ShortcutRecorder(value *ui.Signal[ui.KeyShortcut], options ShortcutRecorderOptions) ui.Element {
	tokens := CurrentTokens()
	placeholder := options.Placeholder
	if placeholder == "" {
		placeholder = "Record shortcut"
	}
	recPrompt := options.RecordingPrompt
	if recPrompt == "" {
		recPrompt = "Press shortcut..."
	}
	ariaLabel := options.Label
	if ariaLabel == "" {
		ariaLabel = "Shortcut"
	}

	recording := ui.NewSignal(false)
	refused := ui.NewSignal("")

	shell := ui.Row().Group().BaseStyle(
		shellBoxFace, s.Position(s.Relative), s.MinWidth(210),
		s.Padding(0, 34, 0, 12), s.Gap(8),
	).Style(s.Dynamic(func() s.Attr {
		t := tokens()
		border := t.BorderStrong
		bg := t.Surface
		if refused.Get() != "" {
			border = t.Danger
		} else if recording.Get() {
			border = t.Foreground
			bg = t.SurfaceMuted
		}
		attr := s.Of(
			s.Background(bg), s.BorderColor(border), s.TextColor(t.Foreground),
			s.Hover(s.BorderColor(t.Foreground)),
			s.FocusWithin(s.BorderColor(t.Foreground)),
		)
		if options.Disabled {
			attr = s.Of(attr, s.Opacity(.5), s.Background(t.SurfaceMuted))
		}
		return attr
	})).Style(options.Style...)
	if options.Disabled {
		shell.Disabled(true)
	}

	var nativeRec *ui.ShortcutRecorderElement
	return shell.Children(func() {
		nativeRec = ui.ShortcutRecorder(value)
		nativeRec.Label(ariaLabel)
		if options.Validate != nil {
			nativeRec.Validate(func(k ui.KeyShortcut) error {
				err := options.Validate(k)
				if err != nil {
					refused.Set(err.Error())
				} else {
					refused.Set("")
				}
				return err
			})
		}
		nativeRec.OnRecording(func(on bool) {
			recording.Set(on)
			if !on {
				refused.Set("")
			}
			if options.OnRecording != nil {
				options.OnRecording(on)
			}
		})
		nativeRec.Style(
			s.Position(s.Absolute), s.Insets(0), s.Width(s.Fill), s.Height(s.Fill),
			s.Opacity(0), s.ZIndex(1),
		)

		keyCaps := ui.NewMemoFunc(func() []string {
			if recording.Get() {
				return nil
			}
			k := value.Get()
			if k.IsZero() {
				return nil
			}
			return shortcutKeyTokens(k)
		}, nil)

		ui.Row().PassThrough(true).BaseStyle(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.MinWidth(0), s.Gap(6),
		).Children(func() {
			ui.Show(recording, func() {
				ui.Box().BaseStyle(s.Size(7), s.Radius(Radii.Pill), s.NoShrink(true)).
					Style(s.Background(func() s.Color {
						t := tokens()
						if refused.Get() != "" {
							return t.Danger
						}
						return t.Foreground
					})).AccessHidden(true)
				ui.Text(func() string {
					if errText := refused.Get(); errText != "" {
						return errText
					}
					return recPrompt
				}).BaseStyle(s.FontSize(TypeScale.SM), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color {
						t := tokens()
						if refused.Get() != "" {
							return t.Danger
						}
						return t.TextSecondary
					}))
			})

			ui.Show(func() bool { return !recording.Get() && !value.Get().IsZero() }, func() {
				ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.For(keyCaps, func(tok string) string { return tok }, func(tok string) {
						KbdText(tok, KbdOptions{})
					})
				})
			})

			ui.Show(func() bool { return !recording.Get() && value.Get().IsZero() }, func() {
				ui.Text(placeholder).BaseStyle(s.FontSize(TypeScale.SM), s.SingleLine(true)).
					Style(s.TextColor(func() s.Color { return tokens().TextMuted }))
			})
		})

		ui.Show(func() bool { return !options.Disabled && (recording.Get() || !value.Get().IsZero()) }, func() {
			ui.Box().PassThrough(true).BaseStyle(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetEnd(6),
				s.Align(s.Center), s.Justify(s.Center), s.ZIndex(2),
			).Children(func() {
				var clearBtn ui.Element
				clearBtn = headless.Button(func() string {
					if recording.Get() {
						return "Cancel recording"
					}
					return "Clear shortcut"
				}).Ref(&clearBtn).KeepFocus().
					BaseStyle(shellIconButtonFace, s.Size(24), s.Radius(Radii.Pill)).
					Style(s.Dynamic(func() s.Attr { return shellIconColors(tokens()) })).
					OnClick(func() {
						if recording.Peek() {
							// Moving focus away from the native recorder triggers its clean stop() + captureKeys(false).
							clearBtn.Focus()
							return
						}
						value.Set(ui.KeyShortcut{})
						nativeRec.Focus()
					})
				clearBtn.Children(func() {
					ui.Icon(lucide.X()).BaseStyle(s.Size(13)).AccessHidden(true)
				})
			})
		})
	})
}
