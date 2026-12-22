# MyGo UI 0.6 · Headless

Import `github.com/Cyenoch/mygoui/headless` in a MyGo view. The application owns the signals, layout, content, icons and theme. The package uses MyGo 1.0.0-beta.14 and MyGoStack 0.6.0 directly. The [UIArc package](../uiarc) consumes these controls and supplies its own tokens and motion. Applications can use Headless independently. See the [Base UI coverage matrix](base-ui-coverage.md) for the differences by component.

## A custom switch

```go
import (
    "github.com/Cyenoch/mygoui/headless"
    s "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
)

func volumeSetting(enabled *ui.Signal[bool]) {
    ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
        label := ui.Text("Normalize volume")
        headless.Switch(enabled, "Normalize volume").LabelledBy(label).
            Style(s.Width(46), s.Height(26), s.Padding(4), s.Radius(13),
                s.Background(s.Hex("#797979")),
                s.Checked(s.Background(s.Hex("#296348")), s.Justify(s.End))).
            Children(func() {
                ui.Box().Style(headless.PositionMotion().Attr(), s.Size(18), s.Radius(9), s.Background(s.Hex("#ffffff")))
            })
    })
}
```

Create elements in the view and use bindings for changing properties. Use `OnChange` for user edits. MyGo replaces an existing activation handler when you call `OnClick`. Reserve it for elements that ask for an action, such as `Button`. Pass text elements to `LabelledBy` because MyGo installs a click handler on the label.

## Motion

Controls interpolate the colors, opacity, shadows, radii and transforms you set for hover, press, focus and selection. Overlays, disclosure panels and determinate fills have built-in transitions. Dragging a slider or drawer follows the pointer directly. With reduced motion, MyGo skips movement and size changes while allowing fades and color changes.

Each preset returns an independent `Motion`. Use `Apply` inside the builder to replace a part’s preset from the first frame. This example also imports `time`.

```go
func renameDialog(open *ui.Signal[bool]) {
    dialog := headless.Dialog(open)
    dialog.Portal(func(back, panel ui.Element) {
        motion := headless.DialogMotion()
        motion.Transition.Animation = ui.Animation{
            Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.1},
        }
        motion.Transition.ExitDuration = 140 * time.Millisecond
        motion.Enter = s.Of(s.Opacity(0), s.Y(12))
        motion.Exit = s.Of(s.Opacity(0), s.Y(4))
        motion.Apply(panel).Style(s.Padding(16), s.Background(s.Palette.Surface))
        dialog.Title("Rename project")
        ui.Button("Cancel").OnClick(func() { dialog.SetOpen(false) })
    })
}
```

- On your own elements, pass `motion.Attr()` to `Style`. Use `ControlMotion` for a track, `PositionMotion` for a moving thumb, `IndicatorMotion` for a check mark inside `headless.Show` and `ProgressMotion` for a fill.
- Choose `FadeMotion`, `PopupMotion`, `DialogMotion`, `DrawerMotion(direction)`, `DisclosureMotion`, `TooltipMotion` or `ToastMotion` for entry and exit. `headless.Show` resumes a keyed subtree if visibility reverses during exit. MyGo retires the outgoing subtree from input and accessibility while it paints the exit. Retained tab panels, avatar fallbacks and password indicators use `Hidden` to release space immediately and fade back in. Use `ContentTransition` for text or icon replacements.
- MyGo retires direct children of attached layers individually. Give a content column `headless.FadeMotion().Attr()` to keep its text and controls together through dismissal. For non-modal dialogs and drawers or those with Escape disabled, the backdrop controls the whole exit. See the [Popover example](../internal/gallery/headlessexamples/popover.go).
- Set `el.Style(ui.Animate(nil))` to disable transitions on that element and repeat for independently animated children. `BaseStyle` replaces the entire widget base, including layout. Reserve it for skins that supply their own defaults.
- `SlidingIndicator` gives your draw callback the current selection rectangle. `AnimatedNumber` interpolates a reactive float64 for text or custom drawing. Use the original value for business logic and accessibility. `Element.Transitioning()` reports motion after each presented frame.

## Scroll fades and notifications

Set `ScrollAreaOptions.Fade` to `headless.ScrollFade{Size: 28}` to soften edges with more content. The depth follows the remaining distance and is capped at half the viewport. Supply `Background` for an opaque surface or leave it nil to fade the content itself. For a list or grid use `headless.FadeScrollEdges(element, state, ui.Vertical, fade)`. Pass the existing tracked scroll state or nil for private tracking.

Install one `ToastViewport` per window for a custom layout or `ToastDeck` for an edge-anchored stack. MyGo displays the newest three notifications. Use a stable ID to refresh the timeout of an unchanged notification in place. Give independent messages distinct IDs. Set `ToastDeckOptions.Motion` to customize entry, movement and exit. UIArc supplies the card face, spacing and swipe policy.

## Shared selection

```go
// Also import "github.com/Cyenoch/mygostack/selection".
func quality() {
    choices := selection.New[int](selection.Options{
        Mode: selection.Single, DisallowEmpty: true,
    })
    ui.OnCleanup(ui.Current().After(0, func() {
        choices.Sync([]int{0, 1, 2})
    }))
    group := headless.ToggleGroup(choices, "Quality", ui.Horizontal)
    group.Root.Children(func() {
        for key, name := range []string{"Auto", "High", "Lossless"} {
            group.Item(key, name).
                Style(s.Padding(8, 14), s.Checked(s.FontWeight(s.Bold))).
                Children(func() { ui.Text(name) })
        }
    })
}
```

Keep the model synchronized with the visible key order. For disabled entries use `SyncDisabled` and bind the corresponding element's `Disabled` property. The model decides selection and bulk actions. The element decides input, focus and accessibility. Use `selection.Multiple` for independent toggles. An accordion can share the same model.

## A validated form

Use the same submit handler for a button and the editor's Enter key. Prepare the request on the UI thread, then use the captured string in the background. The form owns cancellation when its view disappears.

```go
// Also import "context" and "github.com/Cyenoch/mygostack/form".
func profile(save func(context.Context, string) error) {
    model := form.New()
    name := form.NewField(model, "").WithValidate(form.Required("Enter a name"))
    editor := headless.Form(model, "Profile", func() func(context.Context) error {
        value := name.Peek()
        return func(ctx context.Context) error { return save(ctx, value) }
    })
    editor.Root.Children(func() {
        field := headless.Field(name)
        field.Root.Children(func() {
            field.Label("Display name")
            input := headless.Input(name.Signal()).OnSubmit(editor.SubmitForm)
            field.Control(input.Element)
            field.Error()
        })
        editor.Error()
        editor.Submit("Save").Children(func() { ui.Text("Save") })
    })
}
```

For a composite editor, supply the element that receives focus on validation failure as the second argument to `field.Control`. For example, use `field.Control(otp.Root, first.Element)` where `first` is the first OTP input.

## Composing custom controls

For a toolbar or navigation menu with `NoLoop`, register each custom native focus target with `bar.Item(element)` or `nav.Item(element)`. The built-in constructors register their own controls. Pass a toolbar action directly to `MenuOn` so its disabled policy applies to menu activation. Use its `Element` field for native properties.

`Combobox` and `Autocomplete` share the input, filtering, navigation and popup methods documented on `SuggestParts[T]`. Construct grouped suggestions with `group := picker.Group("Recent")`. Call `group.Item` inside `group.Children` for every member, including items created later by `ui.For`. Set `Disabled` on the group or suggestion to update keyboard navigation and the accessibility tree together.

Single-selection Combobox accepts zero as a value. Supply `FormatLabel` for selections whose rows may be unmounted. To represent an empty selection, reserve a distinct key, return an empty label for it and pass that key to `Clear`. Fuzzy searches split terms by default. Set `DisableMultiTerm` to match the entire query as one pattern.

MyGo has one hover handler per element. When a controlled Tooltip shares an anchor with another hover interaction, pass the existing hover signal's `Get` as `TooltipOptions.Hovered`. For a hover-triggered Popover, pass `popover.TriggerHovered`. Use `OnAnchorMove` to share pointer movement with a tooltip that follows the pointer.

## Native fit by component

The reference is the [Base UI React 1.10.0 release](https://base-ui.com/react/overview/releases/v1-10-0). Each link below identifies the reference behavior. The right column describes the native scope and important differences. The preview labels follow Base UI.

| Component | MyGo implementation and limits |
| --- | --- |
| [Accordion](https://base-ui.com/react/components/accordion) | `Accordion` combines MyGo disclosures with a selection model for exclusive, multiple or required expansion. Arrow keys, Home and End move between headers. |
| [Alert Dialog](https://base-ui.com/react/components/alert-dialog) | `AlertDialog` blocks outside dismissal, exposes the alert role and permits a separate Escape policy. |
| [Autocomplete](https://base-ui.com/react/components/autocomplete) | `Autocomplete` keeps free text and suggests matches using MyGoStack fuzzy filtering or caller results. Suggestions use a one-dimensional list. |
| [Avatar](https://base-ui.com/react/components/avatar) | `Avatar` switches between an image and a delayed fallback. The app supplies the image and loading status. |
| [Button](https://base-ui.com/react/components/button) | `Button` gives arbitrary content a named native activation target. Ordinary disabled buttons leave the focus order. |
| [Checkbox](https://base-ui.com/react/components/checkbox) | `Checkbox` and `TriStateCheckbox` expose binary and mixed state. Render the indicator in children. |
| [Checkbox Group](https://base-ui.com/react/components/checkbox-group) | `CheckboxGroup` supports a mixed parent and bulk selection of enabled visible items. |
| [Collapsible](https://base-ui.com/react/components/collapsible) | `Collapsible` mounts the panel while open. Keep persistent state outside its callback. |
| [Combobox](https://base-ui.com/react/components/combobox) | `Combobox` and `ComboboxMultiple` separate query and selection, support filtering, keyboard navigation and removable chips. Clicking a chip outside the popup can dismiss it. |
| [Context Menu](https://base-ui.com/react/components/context-menu) | `ContextMenu` attaches to an existing element with MyGo secondary-click and keyboard invocation. Touch long-press requires host support. |
| [Dialog](https://base-ui.com/react/components/dialog) | `Dialog` combines triggers, backdrop, title, description, focus management and cancellable dismissal. Layers own mounting and focus restoration. |
| [Drawer](https://base-ui.com/react/components/drawer) | `Drawer` adds directional dragging and snap points. Nested scroll handoff and virtual keyboard insets belong to the host. |
| [Field](https://base-ui.com/react/components/field) | `Field` binds a MyGoStack field to its control, accessible labels, descriptions, blur validation and errors. |
| [Fieldset](https://base-ui.com/react/components/fieldset) | `Fieldset` provides a named group and legend. Disable its root to disable descendants. |
| [Form](https://base-ui.com/react/components/form) | `Form` uses MyGoStack validation and submission. Capture values in prepare and return the background operation. Connect `SubmitForm` to an input's `OnSubmit` for Enter. |
| [Input](https://base-ui.com/react/components/input) | `Input` exposes MyGo's text editor with native selection, composition and clipboard support. |
| [Listbox](https://base-ui.com/react/components/listbox) (preview) | `Listbox` supports single, multiple, range and keyboard selection. Set the multiselect accessibility flag for modifier-based multiple selection. Typeahead uses ASCII keys. |
| [Menu](https://base-ui.com/react/components/menu) | `Menu` and `MenuOn` cover actions, groups, radio and check items, submenus and keyboard navigation. Use `KeepOpen` for persistent items. Searchable dropdowns use Combobox. |
| [Menubar](https://base-ui.com/react/components/menubar) | `Menubar` coordinates sibling popups, hover switching and arrow navigation within an application window. |
| [Meter](https://base-ui.com/react/components/meter) | `Meter` exposes a bounded measurement, formatted value and indicator fraction. |
| [Navigation Menu](https://base-ui.com/react/components/navigation-menu) | `NavigationMenu` uses MyGoStack pace for delayed hover. Reserve the key's zero value for closed. Use `nav.Link` for top-level destinations and `panel.Link` inside the `Content` callback receiving `*headless.NavigationMenuPanel`, including links added later by `ui.For`. |
| [Number Field](https://base-ui.com/react/components/number-field) | `NumberField` supports text edits, stepping, scrubbing and custom parsing and formatting. The model holds a float64. |
| [OTP Field](https://base-ui.com/react/components/otp-field) | `OTPField` distributes typing and paste across slots, validates characters and reports completion. `NativeOTPField` shares code validation and completion with a single native editor. The app chooses when to submit. |
| [Password Field](https://base-ui.com/react/components/password-field) (preview) | `PasswordField` links masking, reveal toggle and autofill. The app owns the reveal signal across form resets. |
| [Popover](https://base-ui.com/react/components/popover) | `Popover` attaches a layer to an anchor with dismissal, optional hover and native placement. |
| [Preview Card](https://base-ui.com/react/components/preview-card) | `PreviewCard` uses native hover intent and placement. Its change callback observes the updated state. |
| [Progress](https://base-ui.com/react/components/progress) | `Progress` exposes determinate, complete and indeterminate states. Supply the animation for an unknown duration. |
| [Radio Group](https://base-ui.com/react/components/radio-group) | `RadioGroup` gives typed radio choices a common value, one tab stop and arrow selection. |
| [Scroll Area](https://base-ui.com/react/components/scroll-area) | `ScrollArea` exposes viewport, content, adaptive fades, overflow distances, scrollbars, draggable thumbs and corner. Offset changes drive the scrolling state. |
| [Select](https://base-ui.com/react/components/select) | `Select` and `SelectMultiple` support native dropdowns. Zero is a valid selection. A formatter returning an empty string requests the placeholder. `SetOpen` reports whether the requested state was reached. MyGo owns multiple-selection popup visibility. Use Combobox for text filtering. |
| [Separator](https://base-ui.com/react/components/separator) | `Separator` supplies orientation and an accessibility role. Give it dimensions and a visual treatment. |
| [Slider](https://base-ui.com/react/components/slider) | `Slider` uses one thumb, with orientation, steps, drag and commit. `RangeSlider` handles two horizontal thumbs, clamping each at the other and resolving overlaps by drag direction. |
| [Switch](https://base-ui.com/react/components/switch) | `Switch` binds a binary setting to a switch role. The app draws both track and thumb. |
| [Tabs](https://base-ui.com/react/components/tabs) | `Tabs` uses automatic activation. `Panel` keeps inactive children mounted and links the tab to a named panel. |
| [Toast](https://base-ui.com/react/components/toast) | `ToastViewport` renders native notifications with optional swipe dismissal. MyGo manages timeouts and limits the visible stack to three. |
| [Toggle](https://base-ui.com/react/components/toggle) | `Toggle` exposes persistent pressed state through a boolean signal and checked styles. |
| [Toggle Group](https://base-ui.com/react/components/toggle-group) | `ToggleGroup` uses MyGoStack selection and roving focus. Use `ToggleSignals` for independent switches, and `ToggleGroupOptions.NoLoop` to stop at either end. |
| [Toolbar](https://base-ui.com/react/components/toolbar) | `Toolbar` groups actions, links, toggles and text inputs with one tab stop. Pass actions to the constructors so disabled controls stay inert. |
| [Tooltip](https://base-ui.com/react/components/tooltip) | `Tooltip` accepts custom contents and optional controlled visibility. Supply children to the tip to override MyGo's fallback presentation. |

## Native application patterns

Use one source of state for each interaction. The Gallery embeds the same Go files that it runs. These examples show where to keep that state when views change.

| Example | Composition and ownership |
| --- | --- |
| [Mail](../internal/gallery/headlessexamples/workspace.go) | `Workspace` combines navigation, content and an inspector. Keep selection and undo history above the compact and wide layouts. `SwipeActions` and toolbar actions can share one command. |
| [Files](../internal/gallery/headlessexamples/virtualgrid.go) | Use stable keys across `VirtualGrid` and `VirtualList`. Share the selected key with `QuickPreview` and validate the destination in `DropZone`. For rectangle selection, register mounted cells with `BoxSelect` and pass the viewport’s scroll state to `AutoScroll`. |
| [Notes](../internal/gallery/headlessexamples/documenttabs.go) | `DocumentTabs` manages order, dirty-close requests and reopening. Store buffers by document key. `FindReplace` returns half-open rune offsets for literal, case-sensitive matches. Pass the editor’s `ReplaceText` operation to make replace-all one undo step. |
| [Settings](../internal/gallery/headlessexamples/navigationsplitview.go) | Keep form fields and the command registry above `NavigationSplitView`. Scope the appearance preview with `ui.Themed`. |
| [Design tools](../internal/gallery/headlessexamples/inspector.go) | Share color and radius signals between the canvas and `Inspector`. `PanZoom` owns gesture handling. The application draws the result. |
| [Spreadsheet](../internal/gallery/headlessexamples/datagrid.go) | `DataGrid` uses MyGo’s table selection and column layout. Supply a sorted row source, a cell formatter and an edit callback for tab-separated clipboard data. `Copy` and `Cut` return the submitted text. Use `OnClipboardWrite` to report the result, including failures from keyboard shortcuts. A cut waits for a successful write before clearing cells. |
| [Background work](../internal/gallery/headlessexamples/taskcenter.go) | `TaskCenter` and `NotificationCenter` render separate stores. Report progress through the task reporter, observe context cancellation in the worker and update views on the UI thread. |

For a `Sidebar` with fixed rows, set `SidebarItemOptions.Region` to `SidebarHeader` or `SidebarFooter` on those rows. The default is `SidebarBody`. Keyboard navigation follows these regions in order even when the body scrolls. Capture the owning sidebar in dynamic row builders.

For shared multi-selection, register `WatchCollectionSelection` once per model to observe accepted changes, including programmatic changes. MyGo's native `OnChange` reports edits to the view and can also fire when the model rejects an empty selection.

### Commands, navigation and editing

Register actions once in a MyGoStack action registry. `CommandScope`, `CommandPalette`, `CommandMenu`, `ContextActions`, `KeyboardHint` and `ShortcutRecorder` share those IDs. `UndoRedo` exposes a history stack as actions. For document search, mount `FindBar` in the editor and bind the shortcut to the editor. For filtering a collection, use `SearchField` or `SearchTokens`.

Use `NavigationStack` with a MyGo router for page history. Set the router’s system stack before mounting on phones. Use `SplitPane` or `ResizableGroup` for independent panes, and `TitleBar` for window controls. `InlineEdit`, `InputGroup`, `ScrubInput`, date, range, time and color pickers expose native editor behavior separately from UIArc styling.

### Layers and motion

`Overlays().DismissTop()` requests dismissal of the top registered layer. Use `NewFocusScope` to group related controls. `BottomSheet` takes ascending fractions of the available height and handles dragging on its grip. Put scrolling on the body. `ActionSheet` invokes the chosen action after the close request succeeds. Apply `SafePadding` to edge-to-edge overlays whose parent has yet to account for system insets.

`LayoutMotion().SharedElement(key)` pairs views across parents. Give each object a unique, comparable key. `FadeMotion().Stagger(i, interval)` delays entry by visible index. `TextMorph` animates glyphs and width. Use `NewMotionGroup` to coordinate multiple properties during a gesture. Call `Jump` with the drag fraction, then `Set` to commit or `Cancel` to return. `ScrollProgress` maps a scroll offset to a clamped fraction.

### Host integration

Use `NewWindowRegistry` to reuse open windows by key. Persist its snapshot in the application and supply a factory to restore it. `NewCloseGuard` coordinates save, discard and cancellation. `NewFlyout` supports parent windows, tray anchors and standalone panels. `SyncMenuActions` updates native menu items. `NewFileClipboard` tracks pending cuts while the application performs file operations. `NewSystemNotifier` handles notification delivery and permission outcomes. These services depend on the host platform. The embedded Gallery uses in-app controls for demonstrations.

## UIArc integration

Each Headless page links to related UIArc examples under **Related**. UIArc supplies tokens, drawing, custom motion settings and convenience APIs. Applications can also compose the underlying parts directly.

| UIArc entry points | Shared behavior |
| --- | --- |
| `CheckboxGroup`, `ToggleGroup`, `ChipGroup`, `Accordion` | Parent selection, roving focus and disclosure state. `ToggleSignals` reads and writes independent signals directly. |
| `Combobox`, `Autocomplete`, `TagInput`, `Listbox` | The string adapters use `Combobox`, `Autocomplete` and `ComboboxMultiple` for editing, keyboard navigation and selection. The listbox uses the caller’s selection model. With MyGoStack v0.6.0, pass the same disabled predicate to `SyncDisabled` and `uiarc.ListboxOptions.ItemDisabled`, and set `Multiselectable` for multi-selection. |
| `BoundForm`, `BoundField`, `Fieldset` | MyGoStack validation and submission, focus registration and error state. `FieldBehavior` also binds the native field container. |
| `NumberInput`, `ScrubInput`, `Stepper`, `RangeSlider` | The numeric editor, stepping and scrub gestures use `NumberField`. Range drawing uses the two Headless thumb targets. |
| `PasswordInput`, `OTPInput` | `PasswordField.InputWithAutofill` preserves caller overrides across reveal changes. `NativeOTPField` uses a single autofill and IME target. |
| `Menu`, `DrawnContextMenu`, `Menubar`, `NavigationMenu`, `Toolbar` | Element-based menu parts handle focus and activation. The builder APIs using `*ui.Menu` retain platform menus. `OverflowToolbar` delegates overflow handling to MyGo. |
| `AlertDialog`, `Drawer`, `Sheet`, `ToastStack` | Modal dismissal, action handling, directional drag thresholds and cancellation run in Headless. |
| `Avatar`, `Progress`, `UsageMeter`, `ScrollArea`, `Separator` | Image fallback, value ranges, progress status, viewport overflow and accessibility roles. `ScrollViewport` supports the single-layer UIArc viewport. |

## Platform utilities and composition

- [Direction Provider](https://base-ui.com/react/utils/direction-provider) maps to `Element.Direction` before building children. Use logical insets and verify both reading directions.
- [useRender](https://base-ui.com/react/utils/use-render) maps to native part constructors and `Children`. Use native element references for focus and measurement.
- [mergeProps](https://base-ui.com/react/utils/merge-props) maps to MyGo's own composition rules. Styles merge in order. `OnChange` chains, `OnKey` runs the latest handler first and a true result consumes the key.
- [CSP Provider](https://base-ui.com/react/utils/csp-provider) concerns inline browser scripts and styles. The web host controls its content security policy.

Use signals and style predicates for state, MyGo layers for portals, and native transitions for motion. HTML form serialization, DOM attributes and CSS variables have no direct role in the native element tree.
