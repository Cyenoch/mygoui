package content

import (
	"fmt"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/locale"
	"github.com/Cyenoch/mygoui/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CopyButtonVariant selects the copy button face.
type CopyButtonVariant uint8

const (
	CopyGhost CopyButtonVariant = iota
	CopyOutline
)

// CopyButtonOptions configures a copy button. TextFunc, when set, supplies
// the text at activation instead of Text. Label names what is copied for
// assistive technology and the tooltip; it defaults to the locale's "Copy".
// OnError receives a clipboard failure, after which no copied state shows.
type CopyButtonOptions struct {
	Text     string
	TextFunc func() string
	Label    string
	Variant  CopyButtonVariant
	Size     theme.ButtonSize
	Disabled bool
	OnError  func(error)
}

// copyLabel names a copy button after what it copies, or leaves the default
// name when that has no name.
func copyLabel(name string) string {
	if name == "" {
		return ""
	}
	return fmt.Sprintf(locale.M().CopyNamed, name)
}

// copiedFeedback is how long a copy button shows its copied state.
const copiedFeedback = 1500 * time.Millisecond

// CopyButton is an icon-only button that writes the caller's text to the
// clipboard and shows a check for a moment once the text got there.
func CopyButton(o CopyButtonOptions) ui.Element {
	c := ui.Current()
	m := locale.M()
	baseLabel := o.Label
	if baseLabel == "" {
		baseLabel = m.Copy
	}
	copied := ui.NewSignal(false)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	labelFn := func() string {
		if copied.Get() {
			return m.Copied
		}
		return baseLabel
	}
	variant := mygoui.ButtonGhost
	if o.Variant == CopyOutline {
		variant = mygoui.ButtonOutline
	}
	iconSide := theme.Scale(theme.IconMD)
	btn := mygoui.Button(mygoui.ButtonOptions{
		Label:    baseLabel,
		IconOnly: true,
		Variant:  variant,
		Size:     o.Size,
		Disabled: o.Disabled,
		Content: func() {
			ui.Icon(func() *ui.SVG {
				if copied.Get() {
					return lucide.Check()
				}
				return lucide.Copy()
			}).Style(s.Width(iconSide), s.Height(iconSide))
		},
		OnClick: func() {
			text := o.Text
			if o.TextFunc != nil {
				text = o.TextFunc()
			}
			c.WriteClipboardThen(text, func(err error) {
				if err != nil {
					if o.OnError != nil {
						o.OnError(err)
					}
					return
				}
				if cancel != nil {
					cancel()
				}
				copied.Set(true)
				c.Announce(m.Copied)
				cancel = c.After(copiedFeedback, func() {
					cancel = nil
					copied.Set(false)
				})
			})
		},
	})
	return btn.Style(s.NoShrink(true)).Label(labelFn).Tooltip(labelFn)
}
