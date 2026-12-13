# mygoui

Native, retained Go UI for MyGo **v1.0.0-beta.12**, with a desktop and
WebAssembly gallery. This rewrite replaces the previous packages.

## Quick start

From this checkout with Go 1.27.3 or newer:

```sh
go run ./cmd/gallery
```

Use **Cmd/Ctrl+K** or **Find** to jump to an example. Filter the sidebar by
name or keyword. Change the accent, density, reveal or motion settings in
the toolbar. **Copy Go** copies a usage snippet for the current example;
the snippets assume the imports and application state shown in this guide.
The form simulates validation and submission locally; it sends no data.
Changing pages resets demo state, not the global appearance.

For a static browser build, serve the generated directory over HTTP:

```sh
go tool mygo build -platform web -o "$PWD/dist" ./cmd/gallery
python3 -m http.server 8080 --directory dist/web
```

Visit `http://localhost:8080/`. The Pages workflow publishes `dist/web` on
pushes to `main` or manual dispatch when GitHub Actions is the Pages source.
Browsers do not expose native desktop file paths. Clipboard access depends
on browser permissions and a secure context (HTTPS or localhost).

## Kit map

| Area | Components and helpers |
| --- | --- |
| Appearance | [KitProvider, ThemeScope, ThemeSwitch, palette, motion, Override and Slot](#customization) |
| Actions | [Button, Checkbox, Switch, radio, segmented controls, chips, tabs](#choices-and-navigation), [menus and SplitButton](#menus-and-split-actions) |
| Editors | [Text, search, password, multiline](#text-editing), [numbers, steps, sliders, rating](#numeric-controls), [select, suggestions and tags](#selection-and-suggestions), [date, time and color](#dates-times-and-colors) |
| Workflows | [Fields and forms](#form-validation), [async validation and submission](#asynchronous-validation-and-submission), [Resource and Debounce](#asynchronous-resources), [file drop and picker](#file-drops-and-picking) |
| Display | [Surface, Card, Badge, Tag, Avatar, Kbd, Separator](#surfaces-and-display), [alerts, progress and empty states](#feedback-and-loading), [toast and clipboard](#toasts-and-clipboard-feedback) |
| Navigation | [Disclosure, accordion, breadcrumb and pagination](#disclosure-and-navigation), [dialogs, drawers, sheets, popovers and tips](#modal-and-anchored-overlays), [command palette](#command-palette) |
| Collections | [VirtualList, FollowEnd and TreeView](#virtual-lists-and-trees), [DataTable, filtering, sorting and editing](#data-tables) |
| Desktop | [SplitPane, ZStack, sidebar, toolbar, status, back gestures and shortcuts](#desktop-layout-and-navigation) |
| Blocks | [Stats, properties, page header, settings, filterable collection, master-detail and confirmation](#application-blocks) |

## A window view

```go
import (
    kit "github.com/Cyenoch/mygoui"
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
)

func view() {
    dark := ui.Untrack(func() bool { return ui.Current().Theme().Dark })
    appearance := kit.NewAppearance(dark, kit.Violet)
    kit.KitProvider(appearance, func() {
        kit.ThemeSwitch(appearance, kit.Override{})
        kit.Button("Use blue", kit.ButtonOptions{
            Override: kit.Override{
                Style: []s.Attr{s.Radius(8), s.PaddingX(18)},
                Content: kit.Slot{Style: []s.Attr{s.FontWeight(s.Semibold)}},
            },
        }).OnClick(func() { appearance.Accent.Set(kit.Blue) })
    }).Style(s.Padding(24), s.Gap(12), s.Align(s.Start))
}
```

Use `ui.View(view)` for window content. Mount `KitProvider` once per window.
`Dark`, `Accent`, `Spacing`, `ReduceMotion` and `Reveal` are independent signals.
`Spacing` defaults to 4; the Gallery also offers 3.5 and 4.5. The
motion switch can reduce motion but cannot override a desktop request for
less motion. The four reveals (crossfade, eclipse, split, rise) draw the
previous background over the new appearance, without a second view tree.

## Customization

- Use `Palette(dark, accent)` for concrete colors, elevation shadows and
  categorical tones. `NeutralScale()` returns the 12 absolute OKLCH grays.
  Use the named accents `Neutral`, `Violet`, `Blue`, `Green`, `Amber`,
  `Orange`, `Coral` and `Rose`; validate external values before conversion.
- Use `s.Palette` in retained styles. For a local palette, edit a copy of
  `Palette(...).Theme()` and pass it to `ThemeScope`. A signal or memo of
  `*ui.Theme` updates an existing scope. Publish new pointers, don't mutate
  a theme after passing it to MyGo.
- `Override.Style` accepts native attributes, including `s.Shadow`,
  `s.Hover` and `ui.Animate`. `Leading` and `Trailing` build adjacent
  elements. `Content.Render` replaces the content, not the focusable root;
  `Content.Style` also applies to replacement content. The returned element
  accepts further native styles, handlers and bindings such as `Disabled`.
- `MotionTokens()` returns independent duration, cubic easing, spring and
  stagger presets. The physical springs round damping up to critical damping;
  the duration-based springs use zero bounce. MyGo drives each transition.

## Choices and navigation

```go
period := ui.NewSignal(0)
kit.SegmentedControl(period, kit.Choices{
    Label: "Time period",
    Items: []kit.Choice{{Label: "Day"}, {Label: "Week"}, {Label: "Month"}},
})
```

`Tabs`, `SegmentedControl`, `RadioGroup` and `RadioCards` share this
zero-based index API for fixed option lists. Pair `Tabs` with `ui.TabPanels`
using the same signal. Name each group and item, even with custom content.
Set `Choices.Style` for the group, `Choice.Override` for each item, and
`Choice.RadioIndicator` for a custom radio mark. `Choice.Disabled` takes a
reactive function such as `locked.Get`.

`ToggleGroup` and `ChipGroup` take a group label, a `[]kit.ToggleItem`
and optional root styles. Each item embeds a `Choice` and has its own `On`
boolean signal. Arrow keys move focus without changing these selections.

`Checkbox` and `Switch` take a boolean signal, a label and `CheckOptions`.
For tri-state selection, use `CheckboxState` with a `ui.CheckState` signal.
`CheckOptions.Indicator` styles or replaces the mark or switch track;
`CheckOptions.Override` customizes the row and label. Replacement slots
should be noninteractive: the native control owns focus and activation.

## Text editing

```go
email := ui.NewSignal("")
ui.Field("Email", func() {
    kit.TextInput(email, kit.InputOptions{Placeholder: "name@example.org"}).
        Keyboard(ui.KeyboardEmail)
})
```

`TextInput`, `SearchInput` and `PasswordInput` return native
`*ui.TextInputElement` values. `TextArea` returns a `*ui.TextAreaElement`
and grows from three to eight lines by default; use `.Lines(min, max)` to
adjust it. Supply `InputOptions.Label` unless a surrounding `ui.Field`
provides the name. `InputOptions.Style` overrides the editor's base style.

`SearchInput` uses MyGo's `SearchField` so clearing a query is undoable and
Escape in an empty field reaches its parent. MyGo owns the magnifier and
clear button; they are not independent kit slots. `PasswordOptions` embeds
`InputOptions` and exposes `Reveal` (an `Override`) and `RevealLabel` for
the visibility toggle. While revealed, the text is readable and copyable.

## Numeric controls

```go
width := ui.NewSignal(80.0)
limits := kit.NumberOptions{Label: "Width", Min: 1, Max: 200, Step: 0.5}
kit.ScrubInput(width, kit.ScrubInputOptions{NumberOptions: limits})
kit.Slider(width, limits)
```

`NumberInput`, `ScrubInput`, `Stepper` and `Slider` share a `float64`
signal and `NumberOptions`. `RangeSlider` takes two ordered signals. Use a
positive step, or zero for continuous sliders. `Rating` takes an integer
signal, maximum, accessible name and optional styles.

Use `DecimalInput` for exact amounts. `DecimalOptions` takes string bounds
(empty means unbounded) and a positive decimal step such as `"0.01"`.
Excess precision marks the editor invalid without changing the last valid amount.

`Style` overrides the native control root. MyGo owns the numeric editor's
buttons, stepper arrows, slider tracks and thumbs, and rating stars; they
aren't separate kit slots. `ScrubInputOptions` adds `RowStyle` for the pair,
`Handle` for the draggable label and `Drag` for native `ui.ScrubOptions`.
Use `Drag.OnScrubEnd` to record one undo entry for a whole drag.

## Selection and suggestions

```go
unit := ui.NewSignal("km")
kit.Select(unit, []string{"km", "mi"}, kit.SelectOptions{
    Label: "Distance",
    Trigger: kit.Override{Style: []s.Attr{s.Width(180)}},
})
```

`Select` and `MultiSelect` take unique, nonempty string values. Pass a slice
or a MyGo list source. `Name` formats stored values for display and keyboard
search. `Placeholder` appears when nothing is selected. `Trigger`, `PanelStyle`
and `Item` customize the button, popup and individual rows. Keep replacement
content noninteractive so the native options retain keyboard focus.

`Combobox` commits a choice, whereas `Autocomplete` accepts free text.
`TagInput` commits unique tokens on comma or Enter and removes the last
token on Backspace in an empty editor. Like `MultiSelect`, it takes a slice
signal such as `ui.NewSignalFunc([]string{}, slices.Equal[[]string])`.
These three editors accept `InputOptions`; MyGo owns their suggestion rows
and token chips, which are not independent kit slots.

Use bounded option lists: popup rows mount on demand but are not virtualized.
For a large tag directory, bind `TagInput(...).Query(query)` and provide a
short result list from the application instead of the whole directory.

## Dates, times and colors

`Calendar` and `RangeCalendar` are inline controls. `DatePicker` and
`DateRangePicker` open the corresponding native calendar in a popover.
Share a `*ui.Signal[time.Time]` with `TimePicker` to edit the date and time
independently. `DateRangePicker` uses an inclusive `ui.DateRange`; the zero
value means no selection. Use a watch to configure the visible month count
because MyGo's `Months` setter writes a signal:

```go
period := ui.NewSignal(ui.DateRange{})
months := ui.NewSignal(2)
calendar := kit.RangeCalendar(period, "Stay")
ui.Watch(months.Get, func(count, _ int) { calendar.Months(count) })
```

`ColorPicker` is an inline editor; `ColorWell` opens one from a swatch.
Bind both to the same `*ui.Signal[style.Color]` to share an RGBA value.
All seven controls take a signal, an accessible label and optional root
styles. MyGo owns the day cells, time segments, color sliders, swatches
and popup contents; those internal parts do not expose separate slots.

## Form validation

```go
name := ui.NewSignal("")
identity := kit.NewField(name, func(value string) string {
    if strings.TrimSpace(value) == "" {
        return "Enter your name"
    }
    return ""
})
state := kit.NewForm(identity)
kit.Form(func() {
    kit.Field("Name", kit.FieldOptions{State: identity, Description: "Public profile"}, func() {
        kit.TextInput(name, kit.InputOptions{})
    })
    kit.Button("Save", kit.ButtonOptions{}).OnClick(func() {
        if state.Validate() {
            save(name.Peek())
        }
    })
})
```

Create each `FieldState` in the view that owns the form. It captures the
initial value of a comparable signal. The synchronous validator returns an
empty string for success and can read other signals for cross-field rules.
`Valid()` includes untouched fields. `Error()` exposes the message after
focus leaves the field or `Validate()` touches every registered field.
`Dirty()` compares current and initial values. `Reset()` restores the initial
values and clears touched state. Register only fields relevant to submission;
the form does not infer membership from layout, visibility or disabled state.

`Form` aligns native labels; `Fieldset` groups related controls. Both accept
root styles after the content function. `FieldOptions.Style` styles the field
root. MyGo owns the label, description and error rows and their accessibility
links. `Validate()` checks the registered validators, not a native editor's
uncommitted draft.

## Asynchronous validation and submission

```go
name := ui.NewSignal("")
field := kit.NewAsyncField(name, requiredName, checkAvailability)
form := kit.NewForm(field)
save := kit.NewSubmission(form, name.Get, saveName)
kit.Field("Name", kit.FieldOptions{State: field}, func() {
    kit.TextInput(name, kit.InputOptions{})
})
kit.Button("Save", kit.ButtonOptions{}).
    Disabled(func() bool { return form.Pending() || save.Phase() == kit.SubmitRunning }).
    OnClick(func() { save.Submit() })
```

`requiredName` is a synchronous validator. When it returns an empty string,
`checkAvailability(context.Context, string) string` runs off the UI thread,
including for a locally valid initial value. Return an empty string only for
success and a user-facing message for rejection or unavailable validation.
An edit cancels the previous check. `Pending()` prevents validation from
succeeding before the current result arrives. `Submit()` touches all fields
and returns false for pending or invalid input or a duplicate in-flight call;
it does not queue a submission.

Provide a tracked snapshot function containing every value to submit. Keep
the snapshot comparable and immutable; neither background callback may read
signals. `saveName(context.Context, string) error` receives the accepted
snapshot. Read `Phase()` for `SubmitIdle`, `SubmitRunning`, `SubmitFailed`
or `SubmitSucceeded`, and `Err()` for a failed attempt. Call `Submit()` again
to retry. `Cancel()` or a changed snapshot resets the submission to idle;
unmounting cancels outstanding work. Cancellation prevents stale UI updates,
not side effects already committed by the server. `FormState.Reset()` restores
inputs; call `Cancel()` explicitly to discard a result for unchanged input.

## Asynchronous resources

```go
query := ui.NewSignal("")
kit.SearchInput(query, kit.InputOptions{Label: "Search"})
settled := kit.Debounce(query, 250*time.Millisecond)
result := kit.Resource(settled.Get, lookup, kit.ResourceView[string]{
    Loading: func() { ui.Spinner() },
    Failed: func(err error, retry func()) {
        kit.Button("Retry", kit.ButtonOptions{}).OnClick(retry)
    },
    Content: func(value *ui.Async[string]) { ui.Text(value) },
})
kit.Button("Refresh", kit.ButtonOptions{}).OnClick(func() { ui.Refresh(result) })
```

`Debounce` publishes the initial value immediately, then waits for a quiet
interval before publishing changes. It cancels obsolete timers on changes
and unmount. The running resource sees only the published key.

`lookup` has signature `func(context.Context, string) (string, error)`.
MyGo runs it off the UI thread, cancels its context when the key changes or
the view unmounts, and ignores superseded results. Pass immutable data in
the key, not UI objects. `Loading` and `Content` are required builders;
bind the async value inside `Content`. The first load shows the fallback;
subsequent key changes keep the previous value visible. `Failed` is optional:
omit it only when an enclosing `ui.Errored` handles failures. Its retry
callback belongs to MyGo's error boundary, which also handles render failures.

## Surfaces and display

```go
status := ui.NewSignal("Draft")
kit.Card("Project", kit.CardOptions{
    Heading: kit.Override{Trailing: func() { kit.Badge(status, kit.Override{}) }},
    Footer: func() {
        kit.Button("Publish", kit.ButtonOptions{}).OnClick(func() { status.Set("Public") })
    },
}, func() {
    kit.Tag("Design", kit.Override{})
})
```

`Surface` is a bordered column without card padding or a heading. `Card`
adds spacing, a resting shadow, a title row and an optional footer. Use
`CardOptions.Style` for the container and `Heading` for the title row.
`Badge` and `Tag` accept reactive labels. `Kbd` displays a `ui.KeyShortcut`
using platform notation without registering a shortcut. All three support
`Override` for content and adjacent slots. `Avatar` and `Separator` accept
root styles; MyGo owns the avatar's image crop and initials fallback.

## Feedback and loading

Use `Alert` for urgent announcements, `Banner` for polite status updates,
`Callout` for persistent guidance and `EmptyState` for an empty view. Each
accepts a reactive title and `NoticeOptions`. Tone sets the icon and color,
not the urgency. Use `Icon` for a custom mark, `Override.Content` to replace
the title and description together, and `Override.Trailing` for actions.

```go
kit.EmptyState("No projects", kit.NoticeOptions{
    Description: "Start with a blank project.",
    Override: kit.Override{Trailing: func() {
        kit.Button("Create", kit.ButtonOptions{}).OnClick(createProject)
    }},
})
```

`Progress` uses MyGo's native bar for fractions from 0 to 1. Its track and
fill follow `Background` and `TextColor`. Use `Spinner` for unknown duration:
it switches to a static icon when motion is reduced. `Skeleton` reserves
space without taking pointer input or appearing in the accessibility tree.
Give the progress indicator an accessible name; don't rely on skeletons
alone to announce loading.

## Disclosure and navigation

`Collapsible` takes one `Disclosure`; `Accordion` takes a slice. Give each
section a title, its own `Open` signal and a `Content` function. Panels mount
when expanded and dispose when closed. Keep any state that needs to survive
outside `Content`. `Trigger` accepts an `Override`; `PanelStyle` styles the
panel. Accordion arrow keys, Home and End skip disabled triggers.

`Breadcrumb(path, label, choose)` uses MyGo's native navigation landmark.
The callback receives the zero-based index of an ancestor. MyGo owns the
individual links, separators and current-page marker; style the root with
optional trailing attributes.

```go
count := ui.NewSignal(21)
pages := kit.NewPagination(count, 10)
kit.Pagination(pages, kit.PaginationOptions{Label: "Results"})
```

Create `PaginationState` in the view with a positive page size. `Page()`
and `GoTo` use one-based page numbers. `Bounds()` gives zero-based slice
bounds with an exclusive end. An empty collection has page zero and bounds
`[0:0]`. `Previous`, `Next` and `Summary` customize the controls without
creating a button for every page.

## Toasts and clipboard feedback

Install `kit.ToastStack(kit.ToastOptions{})` once in the window view, before
posting notifications. MyGo owns the queue, timers, live announcements and
keyboard handling. Call `ui.Current().AddToast(ui.Toast{Title: "Saved"})`
from a handler and keep the returned ID to update or close that message.
The newest three are visible. Older entries still expire; hovering the stack
or focusing a toast button pauses timers. Zero timeout means four seconds,
negative means persistent. Escape dismisses the toast containing focus.

`ToastOptions.Style` positions the viewport. `RowStyle`, `Body`, `Action`
and `Close` customize each toast. Set `CloseLabel` for localization. The
native action closes the toast before running `OnAction`.

`kit.CopyButton("Copy", text.Peek, kit.CopyOptions{})` reads the value when
clicked. Each button updates its own toast after the clipboard confirms or
rejects the write. `Success` and `Failure` replace the default messages;
`OnError` receives the original error. Only the latest attempt on a still
mounted button reports feedback.

## Modal and anchored overlays

```go
open := ui.NewSignal(false)
kit.Button("Edit", kit.ButtonOptions{}).OnClick(func() { open.Set(true) })
kit.Dialog(open, kit.ModalOptions{Label: "Edit project"}, func() {
    ui.Text("Edit project")
    kit.Button("Done", kit.ButtonOptions{}).OnClick(func() { open.Set(false) })
})
```

`Dialog`, `Sheet` and `Drawer` place content at the center, bottom and
trailing edge respectively. `ModalOptions.Label` supplies an accessible name,
not a visible heading. Use `Style` for the panel and `BackdropStyle` for the
scrim. MyGo replaces the backdrop's base style when adding its fade, so the
kit applies backdrop placement through `Style` before caller overrides.
MyGo traps focus, dismisses on Escape or backdrop press, and restores focus
when the modal closes. Keep state outside the content function to preserve
it across openings.

`AlertDialog` uses MyGo's native alert layout and `ui.AlertButton` values.
Outside presses do nothing and destructive actions are never the default.
MyGo does not expose the alert's internal slots. For custom content, use
`Dialog` and account for its different dismissal behavior.

`Popover` attaches to a caller-owned trigger. The caller toggles its open
signal. An outside press dismisses the popover and reaches its target.
`HoverCard` accepts native `ui.PreviewCardOptions` and optional panel styles.
`Tooltip` accepts a reactive description and an `Override`; its content is
noninteractive. Use the description for the accessible meaning even when
replacing the visible content.

## Menus and split actions

```go
pinned := ui.NewSignal(false)
order := ui.NewSignal("Name")
build := func(menu *ui.Menu) {
    kit.MenuCheckbox(menu, "Pin", pinned)
    menu.Separator()
    menu.Submenu("Sort by", func(sub *ui.Menu) {
        for _, key := range []string{"Name", "Date"} {
            kit.MenuRadio(sub, key, order, key)
        }
    })
}
kit.DropdownMenu("View", build, kit.DropdownOptions{})
kit.ContextMenu(ui.Button("Document"), build)
```

`DropdownMenu` and `SplitButton(label, action, build, options)` draw menus
in the window. Their `Menu` options accept MyGo's `Open` signal, placement
and panel, item and separator styles. MyGo applies these beneath the item
highlight; `menu.Style`, `ItemStyle` and `SeparatorStyle` in `build` take
precedence over the options. Set them before adding submenus. Use
`MenuItem.Content` for custom rows and `Shortcut` for hints only; register
the actual shortcut separately. Disabled items cannot run, though keyboard
navigation can highlight them on Windows.

`DropdownOptions.Trigger` takes `ButtonOptions`; `Override.Trailing` replaces
the chevron. Split buttons retain MyGo's joined segments and built-in text
and arrow. Use `Style`, `ButtonStyle`, `ArrowStyle` and `ArrowLabel` to
customize them. Disable the returned `Group` for both segments or `Button`
for the action alone. Alt+Down opens the menu from the main button.

`ContextMenu` respects window menu presentation. System menus take a
snapshot on open and ignore custom styles and content. In-window menus
follow signals read with `Get`. `MenuCheckbox` and `MenuRadio` bind signals
through the native item's click handler; setting `OnClick` replaces it.

## Command palette

```go
// import "github.com/egoist/mygo/ui/command"
state := command.NewState()
state.Label = "Commands"
items := kit.GroupCommands(kit.CommandGroup{
    Label: "Files",
    Items: []command.Item{
        {ID: "open", Title: "Open file", Keywords: "browse", Shortcut: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyO}},
        {ID: "save", Title: "Save", Disabled: true},
    },
})
kit.CommandPalette(state, items, runCommand)
```

Mount once per window for Cmd/Ctrl+K. `runCommand` receives a unique,
nonempty ID after the palette closes. The native `command.Palette` accepts
reactive catalogs too. It searches titles and keywords using fuzzy terms,
skips disabled commands and scrolls the selected row into view while the
input keeps focus. Shortcut hints do not register individual commands.

MyGo exposes labels and dimensions on `command.State`, not panel, row or
header slots. `GroupCommands` copies items in group order and adds each
group name to the detail and keywords. Searches rank across groups.
MyGo virtualizes rows and uses a keyed selector for O(1) highlight updates,
but beta.12 also copies the matched slice on each navigation step, so the
whole keystroke is O(matches).

## File drops and picking

```go
// import "github.com/egoist/mygo"
kit.FileDropzone("Drop or choose files", receive, kit.FileDropOptions{
    Dialog: mygo.OpenDialogOptions{Multiple: true},
})
```

`Override` customizes the button and content. Dragging files over it changes
the border through a dynamic style layer; `BaseStyle` accepts only constants.
Clicks and keyboard activation run `mygo.Dialog.Open` off the UI thread.
Set `Pick` to replace that blocking operation. Only one picker runs per
zone. Unmounting ignores its result but cannot close the native dialog.
Cancellation is silent; `receive(paths []string, err error)` runs on the UI
thread for selections, errors and drops. Validate paths before using them:
dialog filters, directory mode and selection limits do not constrain drops.
MyGo's WASM backend compiles but returns an unsupported error for the native
picker. Browser files are not desktop paths; use a browser-specific importer.

## Virtual lists and trees

```go
selected := ui.NewSignal("")
names := []string{"Inbox", "Archive", "Sent"}
name := func(value string) string { return value }
kit.VirtualList(names, name, func(value string, row ui.ListRow) {
    ui.Text(value)
}, kit.ListOptions{Label: "Folders", RowHeight: 36}).RowLabel(name).Select(selected)
```

Give the list a bounded parent or a height in `ListOptions.Style`. A list
inside an unbounded `ScrollView` can mount thousands of rows. Use stable,
unique keys, including across branches of a `TreeView`. Both take MyGo
`ListValue` sources. Keep frequently edited fields in signals on each item
so changing one field does not rebuild the row.

The row callback is the content slot. `RowStyle` takes constant attributes
and state selectors, merged under MyGo's selection colors. Use `Style` for
the viewport, not individual rows. Zero `RowHeight` measures content; for
large uniform rows set a fixed height in DIPs that fits the text and
theme-scaled padding. Native `RowLabel` enables type-ahead and names rows
for assistive technology. Chain `SelectMany` for range selection and
`OnActivate` for Enter or double click.

For logs, chain `FollowEnd()` on the returned list. It follows appends until
the reader scrolls away. `AtEnd()` reports whether the end is visible;
`ScrollToEnd()` resumes following.

`TreeView(roots, key, children, row, options)` passes a `ui.TreeRow` after
the native disclosure arrow. Return nil children for leaves and non-nil
empty slices for empty folders. Pass a `ui.Set` to `Expanded` to control
expansion. `Prefix` replaces the native indent, arrow and row styling;
configure it before any further native row styles. MyGo mounts only viewport
rows plus overscan, but rebuilding the flattened tree visits every node
outside collapsed branches, not just those on screen.

## Data tables

```go
names := []string{"Jane", "Alex", "Sam"}
query := ui.NewSignal("")
order := ui.NewSignal(ui.SortOrder{})
selected := ui.NewSignal("")
kit.SearchInput(query, kit.InputOptions{Label: "Filter names"})
rows := func() []string {
    prefix := query.Get()
    var match func(string) bool
    if prefix != "" {
        match = func(name string) bool { return strings.HasPrefix(name, prefix) }
    }
    return kit.TableRows(names, match, order.Get(), func(column, left, right string) int {
        return strings.Compare(left, right)
    })
}
columns := []ui.TableColumn{{Title: "Name", ID: "name", Sortable: true}}
kit.DataTable(rows, func(name string) string { return name }, columns,
    func(name string, column int) { ui.Text(name) }, kit.TableOptions{
        Label: "People", Style: []s.Attr{s.Height(320)},
        Empty: func() { kit.EmptyState("No matches", kit.NoticeOptions{}) },
    }).Sort(order).Select(selected)
```

Compose a search field or toolbar above the bounded table. Use unique,
stable keys independent of editable values. `Sort` updates the header and
order signal, not the data. `TableRows` filters then stably sorts a copy by
column ID (title by default); provide a comparator for every active order.
With no predicate or sort it returns the original slice. Filtering scans the
source and sorting processes all matches; neither runs on scroll or selection
unless your source reads those signals. For remote sorting pass the results
directly. `Empty` replaces the body while keeping the headers mounted.

`Style`, `HeaderStyle` and constant `RowStyle` customize the table, header
cells and rows. `HeaderCell` adds content after the native title and sort
arrow. The cell callback styles its own content; MyGo owns the cell box,
alignment, padding and editing controls. Leave `RowHeight` zero for native
theme-scaled rows or chain `.RowHeight(0)` for measured, wrapping rows.
Use `Columns` to persist native resizing and reordering.

Rows are virtual by default. For wide read-only tables set every column's
`Width` and chain `VirtualColumns()` to limit body cells to the horizontal
viewport plus overscan. Headers are still built for every column. In beta.12
enabling `VirtualColumns()` prevented `TypeToEdit()` from activating the
selected cell's editor in testing. For spreadsheets omit `VirtualColumns`,
render `ui.EditableText` with a per-cell signal, then chain
`SelectMany(rows).CellSelect(cells).TypeToEdit()` with a `ui.Set` of row
keys and a `ui.Signal[ui.ColumnRange]`. Typing replaces the cursor cell's
text instead of using type-ahead. Enter commits and Escape cancels.

## Desktop layout and navigation

```go
width := ui.NewSignal[float32](224)
selected := ui.NewSignal("inbox")
open := ui.NewSignal(true)
kit.Toolbar("Mail", func() { ui.Button("Compose").OnClick(compose) })
kit.SplitPane(width, kit.SplitOptions{}, func() {
    kit.Sidebar(selected, "Mailboxes", func() {
        kit.SidebarSection("Folders", open, nil, func() {
            kit.SidebarItem("inbox", "Inbox", kit.SidebarItemOptions{})
            kit.SidebarItem("sent", "Sent", kit.SidebarItemOptions{})
        })
    }, s.Width(s.Fill), s.Height(s.Fill))
}, messageList).Limits(ui.SplitLimits{FirstMin: 160, SecondMin: 240})
kit.StatusBar("Connection", func() { ui.Text("Online") })
```

`SplitPane` grows into available space. `Vertical` stacks panes top to bottom;
`Percent` interprets the signal as 0–100 rather than DIPs. The native split
also supports `Second`, `Gap` and `Reset`. `ZStack` centers overlapping
children by default. Use `Toolbar` for native arrow-key focus and overflow
menus (`ui.ToolbarOverflow` adds commands); `StatusBar` is a nonshrinking
row with the status accessibility role, not a second toolbar.

`SidebarSection` takes a nil open signal for an always-open section and an
optional `*ui.SidebarAction` for an independent header button. `SidebarItem`
keeps MyGo's icon and label; `Trailing` appends content. Its `Style` takes
constant attributes under native focus and selection colors. A later direct
`.Style()` call on the returned item can override those colors.

`BackDrag(handle, router, distance)` attaches `Router.BeginBack` to a dedicated
pointer target. Use the page width in DIPs, negative for a leftward drag.
Releasing past halfway goes back; shorter or cancelled drags stay put.
The native router owns preview animation, reduced motion and page history.
`BindShortcut(key, run)` follows a `ui.KeyShortcut` signal or memo, such as
the value of `ui.ShortcutRecorder`. Clearing the key or unmounting removes
the binding. For fixed shortcuts use `ui.Shortcut` directly.

## Application blocks

`PageHeader` gives a page a level-one heading, optional description and
leading/trailing actions. `StatCard` combines `CardOptions` with an
independently replaceable metric. Use `KeyValue` rows inside `PropertyList`
for metadata. Metric and property values accept signals directly.

`SettingsShell` puts sidebar navigation and a scrollable body in a resizable
split. Pass a sidebar builder and a body builder, using `ui.Show` for
sections that depend on the selection. `SettingsSection` uses the card
heading and footer slots, with a level-two heading by default. Keep edited
values outside branches that unmount.

```go
names := []string{"Archive", "Inbox", "Sent"}
name := func(value string) string { return value }
selected := ui.NewSignal("")
folders := kit.Collection[string, string]{
    Items: func() []string { return names }, Key: name, Name: name,
    Query: ui.NewSignal(""), Selected: selected,
    Search: kit.InputOptions{Label: "Search folders"},
    List: kit.ListOptions{Label: "Folders", RowHeight: 36}, Empty: "No matches",
}
kit.MasterDetail(ui.NewSignal[float32](240), folders, kit.DetailOptions{
    Present: func() bool { return selected.Get() != "" }, Empty: "Choose a folder",
    Content: func() { kit.PageHeader(selected, "", kit.Override{}) },
})
```

`FilterableCollection(folders)` also works on its own. `Items` supplies
the source, `Key` the stable identity, and `Name` the search and type-ahead
label. `Row` replaces the default text. Search trims the query and matches
case-insensitive substrings. Filtering scans the source, but only visible
rows plus overscan are mounted. Selection does not rerun the filter unless
the source or names themselves read it. Filtering never clears selection.
`DetailOptions.Present` controls the detail branch; bind its content to the
selection so switching between two valid keys updates it in place.

`ConfirmFlow(label, options, run)` adds a button and native confirmation
dialog. Supply `Title`, `Confirm` and `Cancel` labels. With `Destructive`
set, Enter defaults to cancellation. `Disabled` gates the trigger and
closes a pending prompt. For async work, start the operation in `run` and
bind `Disabled` to its pending state (for example, `SubmitRunning`).

## Performance

Representative headless measurements on an Apple M5 Pro (darwin/arm64,
Go 1.27.4). Run `go test -bench='VirtualList|DataTable' -benchmem .` to
compare on your own machine. These measure a selection change or a viewport
jump after mount, not loading, sorting or filtering the entire source.

| Operation | 10,000 rows | 1,000,000 rows | Allocations/op |
| --- | ---: | ---: | ---: |
| VirtualList select | 2.77 µs | 2.76 µs | 0 |
| VirtualList jump | 10.15 µs | 9.67 µs | 104 |
| DataTable select | 3.07 µs | 3.03 µs | 0 |
| DataTable jump | 18.74 µs | 17.87 µs | 164 |

## Verification

```sh
go test -count=1 ./...
go test -race -short ./...
go test -bench=. -benchmem ./...
CGO_ENABLED=0 go vet ./...
go tool mygo vet .
GOOS=js GOARCH=wasm go build ./...
```

Design and motion values adapted from [Arc](https://github.com/kuratlielia/uiarc/tree/8302b52ed9dc79ae7ca699b158a98dfdf09656f7)
under the [MIT license](NOTICE.md). Controls use MyGo and mygoicons/Lucide.
