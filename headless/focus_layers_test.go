package headless

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNonModalDialogNestedFocus(t *testing.T) {
	for _, timing := range []string{"immediate", "delayed", "delayed themed", "custom", "controlled", "space", "keep focus"} {
		t.Run(timing, func(t *testing.T) {
			open, child := ui.NewSignal(true), ui.NewSignal(false)
			show := ui.NewSignal(timing == "immediate")
			opts := DialogOptions{Modal: boolPtr(false)}
			tt := ui.NewTester(func() {
				ui.ButtonBase().Label("Background").Style(s.Width(100), s.Height(32))
				Dialog(open, opts).Portal(func(_, panel ui.Element) {
					panel.Style(s.Width(220), s.Height(140))
					build := func() {
						d := Dialog(child, opts)
						var trigger ui.Element
						switch timing {
						case "controlled", "space":
							trigger = Button("More").OnClick(func() { child.Set(true) })
						case "custom":
							trigger = Button("More").OnClick(func() { d.SetOpen(true) })
						case "keep focus":
							trigger = d.Trigger("More").KeepFocus()
						default:
							trigger = d.Trigger("More")
						}
						trigger.Style(s.Width(80), s.Height(32))
						d.Portal(func(_, box ui.Element) {
							box.Style(s.Width(120), s.Height(60))
							d.Close("Done").Style(s.Width(80), s.Height(32))
						})
					}
					ui.Show(show, func() {
						if timing == "delayed themed" {
							ui.Themed(ui.DarkTheme()).Children(build)
						} else {
							build()
						}
					})
				})
			}, 400, 300)
			defer tt.Close()
			defer displayNoReactivityWarnings(t, tt)
			tt.Frame()
			show.Set(true)
			tt.Frame()
			if timing == "keep focus" {
				if err := tt.Click("More"); err != nil {
					t.Fatal(err)
				}
				if err := tt.Click("Done"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				if !open.Peek() || child.Peek() {
					t.Fatal("child click dismissed the parent")
				}
				return
			}
			if err := tt.Focus("More"); err != nil {
				t.Fatal(err)
			}
			if timing == "space" {
				tt.KeyPress(0, ui.KeySpace)
				tt.Frame()
				tt.KeyRelease(0, ui.KeySpace)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			if !child.Peek() || !tt.Focused("More") {
				t.Fatal("Activation should open the child and keep focus on its trigger")
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if !open.Peek() || !child.Peek() || !tt.Focused("Done") {
				t.Fatalf("Tab: parent=%v child=%v focused=%v", open.Peek(), child.Peek(), tt.Focused("Done"))
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if !open.Peek() || child.Peek() || !tt.Focused("More") {
				t.Fatal("Escape should return to the parent trigger")
			}
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Frame()
			if open.Peek() || !tt.Focused("Background") {
				t.Fatal("leaving the parent should dismiss it")
			}
		})
	}
}

func TestNonModalDialogPopoverFocus(t *testing.T) {
	open, child := ui.NewSignal(true), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.ButtonBase().Label("Background").Style(s.Width(100), s.Height(32))
		Dialog(open, DialogOptions{Modal: boolPtr(false)}).Portal(func(_, panel ui.Element) {
			panel.Style(s.Width(220), s.Height(140))
			p := Popover(child)
			trigger := p.Trigger("More").Style(s.Width(80), s.Height(32))
			p.Attach(trigger, func(box ui.Element) {
				box.Style(s.Width(120), s.Height(60))
				p.Close("Done").Style(s.Width(80), s.Height(32))
			})
		})
	}, 400, 300)
	defer tt.Close()
	defer displayNoReactivityWarnings(t, tt)
	tt.Frame()
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Done") || !open.Peek() {
		t.Fatal("Tab should enter the child without dismissing the dialog")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if child.Peek() || !open.Peek() || !tt.Focused("More") {
		t.Fatal("Escape should restore focus to the dialog trigger")
	}
	tt.Key(0, ui.KeyEnter)
	if !child.Peek() || !tt.Focused("More") {
		t.Fatal("expected open popover with focus on its trigger")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("Background") || open.Peek() {
		t.Fatalf("Shift+Tab: background focused=%v dialog open=%v", tt.Focused("Background"), open.Peek())
	}
}

func TestNonModalDialogUnrelatedFocus(t *testing.T) {
	for _, kind := range []string{"popover", "dialog", "dialog press", "delayed dialog", "delayed popover"} {
		t.Run(kind, func(t *testing.T) {
			delayed := kind == "delayed dialog" || kind == "delayed popover"
			open, other := ui.NewSignal(true), ui.NewSignal(!delayed)
			tt := ui.NewTester(func() {
				anchor := ui.ButtonBase().Label("Anchor").Style(s.Width(80), s.Height(32))
				Dialog(open, DialogOptions{Modal: boolPtr(false)}).Portal(func(_, panel ui.Element) {
					panel.Style(s.Width(200), s.Height(120))
					ui.ButtonBase().Label("Inside").Style(s.Width(80), s.Height(32))
				})
				content := func(panel ui.Element) {
					panel.Style(s.Width(120), s.Height(60))
					ui.ButtonBase().Label("Other").Style(s.Width(80), s.Height(32))
				}
				if kind == "popover" || kind == "delayed popover" {
					Popover(other).Attach(anchor, content)
				} else {
					Dialog(other, DialogOptions{Modal: boolPtr(false)}).Portal(func(_, panel ui.Element) { content(panel) })
				}
			}, 400, 300)
			defer tt.Close()
			defer displayNoReactivityWarnings(t, tt)
			tt.Frame()
			if err := tt.Focus("Inside"); err != nil {
				t.Fatal(err)
			}
			other.Set(true)
			tt.Frame()
			move := tt.Focus
			if kind == "dialog press" {
				move = tt.Click
			}
			if err := move("Other"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if open.Peek() || !other.Peek() || !tt.Focused("Other") {
				t.Fatalf("unrelated focus: dialog=%v other=%v focused=%v", open.Peek(), other.Peek(), tt.Focused("Other"))
			}
		})
	}
}

func TestNonModalDialogContextMenuFocus(t *testing.T) {
	open, menu := ui.NewSignal(true), ui.NewSignal(false)
	show := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Dialog(open, DialogOptions{Modal: boolPtr(false)}).Portal(func(_, panel ui.Element) {
			panel.Style(s.Width(220), s.Height(140))
			ui.Show(show, func() {
				target := ui.Box().Focusable().Label("Canvas").Style(s.Width(100), s.Height(60))
				m := ContextMenu(target, menu)
				m.Popup(func(panel ui.Element) {
					m.Item("Paste").Style(s.Width(80), s.Height(32))
				})
			})
		})
	}, 400, 300)
	defer tt.Close()
	defer displayNoReactivityWarnings(t, tt)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if err := tt.Focus("Canvas"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyF10)
	tt.Frame()
	if !open.Peek() || !tt.Focused("Paste") {
		t.Fatal("moving into the context menu dismissed its parent")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if menu.Peek() || !open.Peek() || !tt.Focused("Canvas") {
		t.Fatal("Escape should restore focus to the context menu target")
	}
}
