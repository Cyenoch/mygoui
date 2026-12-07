// Command shell demonstrates the layout family: a custom title bar, a
// resizable sidebar, an inspector and a status strip, built with
// layout.Scaffold.
package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/Cyenoch/mygoicons/lucide"
	"github.com/Cyenoch/mygoui"
	"github.com/Cyenoch/mygoui/layout"
	"github.com/Cyenoch/mygoui/list"
	"github.com/Cyenoch/mygoui/navigation"
	"github.com/Cyenoch/mygoui/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// titleBarHeight is the native band the window is created with and the
// title bar covers.
const titleBarHeight = 44

// state is the window-owned state. An application that restores its layout
// sets the pane fields before the first build and saves them when it likes;
// the library stores nothing.
type state struct {
	mailboxes list.ListBoxState
	messages  *ui.ScrollState

	sidebarWidth, inspectorWidth *ui.Signal[float32]
	sidebarCollapsed             *ui.Signal[bool]
	sidebarOpen                  *ui.Signal[bool]
	inspectorCollapsed           *ui.Signal[bool]
	inspectorOpen                *ui.Signal[bool]
}

var mailboxes = []list.ListBoxItem{
	{Key: "inbox", Label: "Inbox"},
	{Key: "drafts", Label: "Drafts"},
	{Key: "sent", Label: "Sent"},
	{Key: "archive", Label: "Archive"},
}

func main() {
	mygo.App.SetName("MyGo UI Shell")
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	mygo.App.WhenReady(func() {
		s := &state{
			messages:           ui.NewScrollState(),
			sidebarWidth:       ui.NewSignal[float32](0),
			inspectorWidth:     ui.NewSignal[float32](0),
			sidebarCollapsed:   ui.NewSignal(false),
			sidebarOpen:        ui.NewSignal(false),
			inspectorCollapsed: ui.NewSignal(false),
			inspectorOpen:      ui.NewSignal(false),
		}
		s.mailboxes.SetSelectedKey("inbox")
		o := mygo.WindowOptions{
			Title: "MyGo UI Shell", Width: 1040, Height: 680,
			TitleBarStyle:  mygo.TitleBarHiddenInset,
			TitleBarHeight: titleBarHeight,
			Content:        ui.View(func() { view(s) }),
		}
		if runtime.GOOS == "darwin" {
			// A standard 14 DIP button centered in the band.
			o.TrafficLightPosition = &mygo.Point{X: 14, Y: (titleBarHeight - 14) / 2}
		}
		mygo.NewWindow(o)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func view(s *state) {
	theme.Apply()
	layout.Scaffold(layout.ScaffoldOptions{
		StartBar: layout.TitleBarOptions{Title: "Mail"},
		Start: &layout.PaneOptions{
			Label: "Mailboxes", Size: s.sidebarWidth, Width: 220, Max: 360,
			Collapsed: s.sidebarCollapsed, Open: s.sidebarOpen,
			Body: func() {
				list.ListBox(list.ListBoxOptions{
					Label: "Mailboxes", Items: mailboxes, State: &s.mailboxes,
					Selection: list.SelectionSingle, Padding: theme.Space8,
					// Choosing a mailbox closes the compact sheet.
					OnAction: func(string) { s.sidebarOpen.Set(false) },
				}).Style(style.Width(style.Fill), style.Height(style.Fill))
			},
		},
		TitleBar: layout.TitleBarOptions{
			MinHeight: titleBarHeight,
			Center: func() {
				ui.Text(func() string { return selected(s) }).Style(
					style.FontSize(theme.SM().Size),
					style.FontWeight(style.Weight(theme.WeightSemibold)),
				)
			},
			Leading: func() {
				layout.PaneToggle(layout.PaneToggleOptions{
					Collapsed: s.sidebarCollapsed, Open: s.sidebarOpen,
				})
			},
			Trailing: func() {
				mygoui.Button(mygoui.ButtonOptions{
					Label: "New message", Icon: lucide.SquarePen(), IconOnly: true,
					Variant: mygoui.ButtonGhost, Size: theme.ButtonSmall,
				})
				layout.PaneToggle(layout.PaneToggleOptions{
					Collapsed: s.inspectorCollapsed, Open: s.inspectorOpen, End: true,
				})
			},
		},
		Content: func() { messages(s) },
		End: &layout.PaneOptions{
			Label: "Details", Size: s.inspectorWidth, Width: 260, Max: 400,
			Collapsed: s.inspectorCollapsed, Open: s.inspectorOpen,
			Body: func() { details(s) },
		},
		StatusBar: func() {
			navigation.StatusBar(navigation.StatusBarOptions{
				Message: "Up to date",
				Items:   []navigation.StatusBarItemOptions{{Text: fmt.Sprintf("%d messages", len(subjects))}},
			})
		},
	})
}

func selected(s *state) string {
	key := s.mailboxes.SelectedKey()
	for _, m := range mailboxes {
		if m.Key == key {
			return m.Label
		}
	}
	return ""
}

var subjects = []string{"Release notes for 0.3", "Splitter keyboard review", "Window chrome on Linux"}

func messages(s *state) {
	mygoui.ScrollArea(s.messages, mygoui.ScrollAreaOptions{
		Axis: mygoui.ScrollVertical, Label: "Messages",
	}, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.Space24), style.Gap(theme.Space16)).Children(func() {
			ui.Dynamic(func() {
				mygoui.Heading(4, selected(s))
			})
			for _, subject := range subjects {
				mygoui.Card(mygoui.CardOptions{}, func() {
					mygoui.CardHeader(func() {
						mygoui.CardTitle(subject)
						mygoui.CardDescription("Drag the dividers, or focus one and use the arrow keys.")
					})
				}).Key(subject)
			}
		})
	}).Style(style.Width(style.Fill), style.Height(style.Fill))
}

func details(s *state) {
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.Padding(theme.Space16), style.Gap(theme.Space12)).Children(func() {
		mygoui.Typography("Details", mygoui.TypographyOptions{Type: theme.TypeH6})
		ui.Dynamic(func() {
			mygoui.Descriptions(mygoui.DescriptionsOptions{
				Columns: 1,
				Items: []mygoui.DescriptionsItem{
					{Label: "Mailbox", Value: selected(s)},
					{Label: "Messages", Value: fmt.Sprint(len(subjects))},
				},
			})
		})
	})
}
