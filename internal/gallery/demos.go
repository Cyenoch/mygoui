package gallery

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/Cyenoch/mygoicons/lucide"
	kit "github.com/Cyenoch/mygoui"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demo(title, snippet string, content func()) {
	kit.Card(title, kit.CardOptions{Heading: kit.Override{Trailing: func() {
		ui.Spacer()
		button := small
		button.Override.Leading = func() { ui.Icon(lucide.Copy()).Style(style.Size(14)) }
		kit.CopyButton("Copy Go", func() string { return snippet }, kit.CopyOptions{Button: button})
	}}}, content)
}

func row(content func()) {
	ui.Row().BaseStyle(line, style.Wrap(true)).Children(content)
}

func notify(label string) func() {
	return func() { ui.Current().Toast(label) }
}

func overview() {
	ui.Row().BaseStyle(line, style.Align(style.Stretch), style.Wrap(true)).Children(func() {
		for _, stat := range []struct {
			name, value string
			icon        func() *ui.SVG
		}{
			{"Density presets", fmt.Sprint(len(densities)), lucide.PanelsTopLeft},
			{"Accent colors", "8", lucide.Palette},
			{"Virtual rows", "10,000", lucide.Layers},
		} {
			kit.StatCard(stat.name, stat.value, kit.StatOptions{Card: kit.CardOptions{
				Style:   []style.Attr{style.Grow(1), style.MinWidth(170)},
				Heading: kit.Override{Leading: func() { ui.Icon(stat.icon()).Style(style.Size(18), style.TextColor(style.Palette.Accent)) }},
			}})
		}
	})
	demo("Project access", `kit.SegmentedControl(level, kit.Choices{Label: "Access", Items: []kit.Choice{{Label: "Read"}, {Label: "Write"}, {Label: "Admin"}}})`, func() {
		level := ui.NewSignal(1)
		row(func() {
			kit.Avatar("Maya Lin", nil)
			ui.Text("Maya Lin").Style(style.FontWeight(style.Semibold))
			kit.Tag("Design", kit.Override{Style: []style.Attr{style.AlignSelf(style.Center)}})
			ui.Spacer()
			kit.SegmentedControl(level, kit.Choices{Label: "Access", Items: []kit.Choice{{Label: "Read"}, {Label: "Write"}, {Label: "Admin"}}})
		})
		kit.Separator()
		row(func() {
			kit.Checkbox(ui.NewSignal(true), "Send email notification", kit.CheckOptions{})
			ui.Spacer()
			kit.Button("Save access", kit.ButtonOptions{}).OnClick(func() {
				ui.Current().Toast("Access saved: " + []string{"Read", "Write", "Admin"}[level.Peek()])
			})
		})
	})
	kit.PropertyList(func() {
		kit.KeyValue("UI runtime", "MyGo 1.0.0-beta.12", kit.Override{})
		kit.Separator()
		kit.KeyValue("Platform", runtime.GOOS+" / "+runtime.GOARCH, kit.Override{})
		kit.Separator()
		kit.KeyValue("Quick navigation", ui.ShortcutText(ui.Cmd, ui.KeyK), kit.Override{})
	})
}

func actions() {
	demo("Buttons", `kit.Button("Publish", kit.ButtonOptions{}).OnClick(publish)`, func() {
		row(func() {
			for variant, label := range []string{"Publish", "Preview", "Cancel", "Discard"} {
				kit.Button(label, kit.ButtonOptions{Variant: kit.ButtonVariant(variant)}).OnClick(notify(label))
			}
			kit.Button("Locked", kit.ButtonOptions{}).Disabled(true)
		})
	})
	demo("Menus", `kit.SplitButton("Export", export, buildMenu, kit.SplitButtonOptions{Primary: true})`, func() {
		metadata := ui.NewSignal(true)
		build := func(menu *ui.Menu) {
			kit.MenuCheckbox(menu, "Include metadata", metadata)
			menu.Separator()
			menu.Submenu("Format", func(sub *ui.Menu) {
				for _, format := range []string{"SVG", "PNG", "PDF"} {
					sub.Item(format).OnClick(notify("Exported " + format))
				}
			})
		}
		row(func() {
			kit.SplitButton("Export", notify("Exported"), build, kit.SplitButtonOptions{Primary: true})
			kit.DropdownMenu("Options", build, kit.DropdownOptions{Trigger: kit.ButtonOptions{Variant: kit.Secondary}})
			kit.ContextMenu(kit.Tag("Right-click here", kit.Override{}), build)
		})
	})
	demo("Selection", `kit.Switch(enabled, "Auto-save", kit.CheckOptions{})`, func() {
		row(func() {
			kit.Switch(ui.NewSignal(true), "Auto-save", kit.CheckOptions{})
			kit.RadioGroup(ui.NewSignal(0), kit.Choices{Label: "Visibility", Items: []kit.Choice{{Label: "Public"}, {Label: "Private"}}})
		})
	})
}

func inputs() {
	demo("People", `kit.Combobox(person, people, kit.InputOptions{Label: "Owner"})`, func() {
		people := []string{"Alex", "Lea", "Sam", "Taylor"}
		row(func() {
			kit.Select(ui.NewSignal("Alex"), people, kit.SelectOptions{Label: "Reviewer"})
			kit.Combobox(ui.NewSignal(""), people, kit.InputOptions{Label: "Owner", Placeholder: "Choose owner", Style: []style.Attr{style.Width(220)}})
		})
		kit.TagInput(ui.NewSignalFunc([]string{"Lea"}, nil), people, kit.InputOptions{Label: "Collaborators", Placeholder: "Add collaborator"})
	})
	demo("Schedule", `kit.DatePicker(date, "Delivery")`, func() {
		date := ui.NewSignal(time.Now())
		row(func() {
			kit.DatePicker(date, "Delivery")
			kit.TimePicker(date, "Time")
			kit.ColorWell(ui.NewSignal(style.Hex("#7854d6")), "Event color")
		})
	})
	demo("Volume", `kit.Slider(volume, kit.NumberOptions{Label: "Volume", Max: 100, Step: 1})`, func() {
		volume := ui.NewSignal(65.0)
		options := kit.NumberOptions{Label: "Volume", Max: 100, Step: 1}
		kit.Slider(volume, options)
		row(func() {
			kit.NumberInput(volume, options).Style(style.Width(128))
			kit.Stepper(volume, options)
			kit.Rating(ui.NewSignal(4), 5, "Rating")
		})
	})
}

func forms() {
	demo("Workspace profile", `field := kit.NewAsyncField(name, validate, checkAvailability)
save := kit.NewSubmission(kit.NewForm(field), name.Get, submit)`, func() {
		name := ui.NewSignal("")
		field := kit.NewAsyncField(name, func(value string) string {
			if len(strings.TrimSpace(value)) < 3 {
				return "Enter at least three characters"
			}
			return ""
		}, func(ctx context.Context, value string) string {
			select {
			case <-ctx.Done():
			case <-time.After(300 * time.Millisecond):
				if strings.EqualFold(strings.TrimSpace(value), "demo") {
					return "This name is taken"
				}
			}
			return ""
		})
		form := kit.NewForm(field)
		save := kit.NewSubmission(form, name.Get, func(ctx context.Context, value string) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(600 * time.Millisecond):
				return nil
			}
		})
		kit.Form(func() {
			kit.Field("Workspace name", kit.FieldOptions{State: field, Description: "Try “demo” to check availability."}, func() {
				kit.TextInput(name, kit.InputOptions{Placeholder: "Studio"})
			})
			row(func() {
				kit.Button("Save profile", kit.ButtonOptions{}).Disabled(func() bool {
					return form.Pending() || save.Phase() == kit.SubmitRunning
				}).OnClick(func() { save.Submit() })
				kit.Button("Reset", small).OnClick(form.Reset)
				ui.Text(func() string {
					if form.Pending() {
						return "Checking…"
					}
					return [...]string{"", "Saving…", "Saved locally", "Failed"}[save.Phase()]
				})
			})
		})
	})
	demo("Import", `kit.FileDropzone("Choose a file", receive, kit.FileDropOptions{})`, func() {
		if runtime.GOOS == "js" {
			kit.Callout("Desktop file picker only", kit.NoticeOptions{})
			return
		}
		kit.FileDropzone("Drop files or click to browse", func(paths []string, err error) {
			if err != nil {
				ui.Current().Toast(err.Error())
				return
			}
			ui.Current().Toast(fmt.Sprintf("Selected %d file(s)", len(paths)))
		}, kit.FileDropOptions{})
	})
}

func feedback() {
	demo("Notifications", `kit.ToastStack(kit.ToastOptions{})
ui.Current().Toast("Changes saved")`, func() {
		kit.Alert("Backup paused", kit.NoticeOptions{Tone: kit.WarningTone, Description: "Waiting for a network connection."})
		kit.Callout("All changes saved", kit.NoticeOptions{Tone: kit.SuccessTone})
		row(func() {
			kit.Button("Show toast", kit.ButtonOptions{}).OnClick(func() {
				ui.Current().ToastAction("Message archived", "Undo", notify("Restored"))
			})
			kit.Spinner("Syncing")
			kit.Badge("Syncing", kit.Override{Style: []style.Attr{style.AlignSelf(style.Center)}})
		})
	})
	demo("Progress", `kit.Progress(progress, "Upload")`, func() {
		progress := ui.NewSignal(.6)
		kit.Progress(progress, "Upload")
		kit.Slider(progress, kit.NumberOptions{Label: "Completion", Max: 1})
	})
}

func overlays() {
	demo("Modal layers", `kit.Dialog(open, kit.ModalOptions{Label: "Editor"}, content)`, func() {
		row(func() {
			for _, modal := range []struct {
				name string
				show func(*ui.Signal[bool], kit.ModalOptions, func())
			}{{"Dialog", kit.Dialog}, {"Sheet", kit.Sheet}, {"Drawer", kit.Drawer}} {
				open := ui.NewSignal(false)
				kit.Button(modal.name, kit.ButtonOptions{Variant: kit.Secondary}).OnClick(func() { open.Set(true) })
				modal.show(open, kit.ModalOptions{Label: modal.name}, func() {
					kit.PageHeader(modal.name, "Press Escape to dismiss.", kit.Override{})
					kit.Button("Done", kit.ButtonOptions{}).Style(style.AlignSelf(style.Start)).OnClick(func() { open.Set(false) })
				})
			}
			kit.ConfirmFlow("Delete", kit.ConfirmOptions{Title: "Delete this draft?", Confirm: "Delete draft", Cancel: "Keep", Destructive: true, Trigger: kit.ButtonOptions{Variant: kit.Danger}}, notify("Draft deleted"))
		})
	})
	demo("Anchored layers", `kit.Tooltip(anchor, "Quick tip", kit.Override{})`, func() {
		row(func() {
			open := ui.NewSignal(false)
			anchor := kit.Button("Popover", kit.ButtonOptions{}).OnClick(func() { open.Set(!open.Peek()) })
			kit.Popover(anchor, open, kit.PopoverOptions{}, func() { ui.Text("Anchored to the button") })
			kit.Tooltip(kit.Button("Hover for tip", small), "Quick tip", kit.Override{})
		})
	})
}

func overrides() {
	demo("Leading and trailing slots", `kit.Button("Create", kit.ButtonOptions{Override: kit.Override{
    Leading: func() { ui.Icon(lucide.Plus()) },
    Style: []style.Attr{style.Radius(24)},
}})`, func() {
		row(func() {
			kit.Button("Default", kit.ButtonOptions{}).OnClick(notify("Default"))
			kit.Button("Create", kit.ButtonOptions{Override: kit.Override{
				Leading: func() { ui.Icon(lucide.Plus()).Style(style.Size(16)) },
				Style:   []style.Attr{style.Radius(24)},
			}}).OnClick(notify("Created"))
			kit.Button("Next", kit.ButtonOptions{Variant: kit.Secondary, Override: kit.Override{
				Trailing: func() { ui.Icon(lucide.ArrowRight()).Style(style.Size(16)) },
			}}).OnClick(notify("Next"))
		})
	})
	demo("Replace content", `kit.Badge("Active", kit.Override{Content: kit.Slot{Render: func() ui.Element { return ui.Icon(lucide.Check()) }}})`, func() {
		row(func() {
			kit.Badge("Active", kit.Override{})
			kit.Badge("Active", kit.Override{Content: kit.Slot{Render: func() ui.Element { return ui.Icon(lucide.Check()).Style(style.Size(16)) }}})
			kit.Tag("Custom typography", kit.Override{Content: kit.Slot{Style: []style.Attr{style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent)}}})
		})
	})
}
