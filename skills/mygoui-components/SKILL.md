---
name: mygoui-components
description: "Building MyGo application UI with mygoui components. Use when choosing a component, composing several, or wiring one to application state."
---

# mygoui components

For work on the mygoui repository itself, also read [MAINTAINING.md](MAINTAINING.md).

mygoui builds native MyGo controls from typed Go options. Two lookups answer most questions:

- **API**: `go doc github.com/Cyenoch/mygoui/form SwitchOptions`. Option comments state defaults, required fields and what the caller owns.
- **Records**, shipped with the module version your application uses: `go list -m -f '{{.Dir}}' github.com/Cyenoch/mygoui` (when vendored, the repository at that version), then `docs/components.md` (every component, its Go API, supported subset and gaps) and `docs/design.md` (packages and the ownership contract).

## Choose

Find the need in `docs/components.md`; its row names the constructor and states what the native version leaves out. Prefer a listed component over a hand-drawn one: the component carries native focus, keyboard, selection and accessibility. Where the row records a gap, build on MyGo's own widgets, not on pointer-only drawing.

## Wire

Constructors take a typed options struct, `pkg.Name(pkg.NameOptions{...})` (no `*ui.Context`); editors also take a reactive signal (`form.Input(name, form.InputOptions{...})`), overlays take an open signal (`overlay.Dialog(open, overlay.DialogOptions{...})`), containers take a `body func()` for independent content, and collections take a typed slice (`list.ListBoxItem`, `mygoui.GroupItem`, `navigation.CommandItem`) or `*Func` reactive callbacks for coordinated items.

- **Theme first.** Call `theme.Apply()` at each view root before building children.
- **Caller-owned state.** Reactive values use MyGo signals (`ui.NewSignal(v)`), e.g. `form.Input(m.name, ...)`, `overlay.Dialog(m.open, ...)`; state structs (`list.ListBoxState`, `form.ComboBoxState`, `data.TableState`) live in the window's model, one per component, never copied. Dynamic options (`LoadingFunc`, `ItemsFunc`, `VariantFunc`, `IconFunc`, etc.) read signals directly without rebuilding ancestor elements.
- **Build-scoped values.** `*ui.Context` (`ui.Current()`), `ui.Element` and custom parts belong to a build. Keep signals, model values and state structs per window; keep `ui.Element` references only for focus/bounds/shortcuts inside the active view.
- **Identity.** Give each repeated or conditionally built element `.Key(id)` (or `For` / collection item `Key` fields). A stable key keeps focus, animation and local state with the right item.
- **Actions.** Put side effects in handled callbacks (`OnClick`, `OnChange`, `OnSubmit`) and dynamic readers (`ItemsFunc`, `LoadingFunc`); a view function runs once per mount or when its outer builder rebuilds.
- **Background work.** Run I/O in a goroutine and publish results with `Window.Update` or signal setters posted back to the UI thread (`c.Post`). Read `c := ui.Current()` during build or in callbacks for `c.WriteClipboard`, `c.OpenURL`, etc.
- **`Loading` flags** are caller-owned and start no work: set the flag or signal when work starts, clear it in `Window.Update`. Composed content without a flag goes inside `mygoui.LoadingOverlay`.
- **`Revision`.** `ComboBox`, `Autocomplete`, `Command`, `Tree` and `Table` keep filtered results until the query, the item slices (`ItemsFunc`) or `State.Revision` change; bump `Revision` after editing items in place.
- **Startup policy.** Importing mygoui registers nothing. Register fonts (`fonts.Register`) and library messages (`locale.Set`) at application startup.
- **Toasts.** Install `ToastState.View()` once at the window root, after `theme.Apply()`.
- **Errors.** Constructors returning `(ui.Element, error)` (charts, `content.JSONViewer`, `content.QRCode`) report bad input; handle the error.

```go
type inbox struct {
	win     *mygo.Window
	threads list.ListBoxState
	items   *ui.Signal[[]list.ListBoxItem]
	syncing *ui.Signal[bool]
	notify  *ui.Signal[bool]
}

func (m *inbox) View() {
	theme.Apply()
	ui.Column().Style(s.Gap(theme.Space12), s.Padding(theme.Space16)).Children(func() {
		form.Switch(form.SwitchOptions{Label: "Notifications", On: m.notify})
		mygoui.Button(mygoui.ButtonOptions{
			Label: "Sync", LoadingFunc: m.syncing.Get, OnClick: m.sync,
		})
		list.ListBox(list.ListBoxOptions{
			Label: "Threads", ItemsFunc: m.items.Get, State: &m.threads,
			Selection: list.SelectionSingle, LoadingFunc: m.syncing.Get, Height: 240,
		})
	})
}

func (m *inbox) sync() {
	m.syncing.Set(true)
	go func() {
		items := fetchThreads() // slow I/O stays off the UI thread
		m.win.Update(func() {
			m.items.Set(items)
			m.syncing.Set(false)
		})
	}()
}
```

## Compose

Components compose through Go callbacks: pass each one what it needs in its options or body. `mygoui.Group` hands each `GroupItem.Build` its segment corners, which the builder applies to the control it returns. Card, Frame and overlay sections own their padding; overlay footers take actions built directly, with `ButtonOptions.FullWidth` chosen for narrow layouts. Layout between components uses MyGo's `ui.Row`/`ui.Column` with `style.Gap(theme.Space*)`; `docs/mygo-vs-css.md` maps CSS habits to MyGo layout.

An icon-only button still takes `ButtonOptions.Label`: with `IconOnly` it becomes the accessible name.

## Window shell (`layout`)

A window that draws its own title bar (`mygo.WindowOptions.TitleBarStyle`) starts from `layout.Scaffold`: a `TitleBar` with `MinHeight` set to the window's title bar height, a `Start` sidebar with its `StartBar`, an optional `End` inspector and an optional `StatusBar`. Reach for `layout.SplitView` alone for panes inside a page and `layout.TitleBar` alone for a bar without panes.

Each pane's `Size`, `Collapsed` and `Open` live in window signals. Give every collapsible pane a `layout.PaneToggle` in the title bar with the same `Collapsed` and `Open` signals and `Compact` mode: it is the built-in way to reopen a pane that has left the row in a compact window. Read `layout.Compact(mode)` (or compute with captured `c := ui.Current()` / `c.Size()`) when content adapts with the shell.

```go
layout.Scaffold(layout.ScaffoldOptions{
	TitleBar: layout.TitleBarOptions{
		MinHeight: titleBarHeight, Title: "Inbox",
		Leading: func() {
			layout.PaneToggle(layout.PaneToggleOptions{Collapsed: m.collapsed, Open: m.open})
		},
	},
	Start: &layout.PaneOptions{
		Label: "Sidebar", Size: m.sidebar, Collapsed: m.collapsed, Open: m.open,
		Body: func() { /* navigation */ },
	},
	StartBar: layout.TitleBarOptions{Title: "Mail"},
	Content:  func() { /* page */ },
})
```

Related skills: `mygoui-theme` for colors and sizes, `mygoui-design` for layout, feedback and testing, `mygoui-motion` for animation, `mygoui-effects` for shader effects.
