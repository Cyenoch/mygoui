# Design and public contract

`github.com/Cyenoch/mygoui` is a native MyGo component library. Root
[DESIGN.md](../DESIGN.md) is the design authority: it records the visual and
motion language this document's contracts implement. The components and
their first design were reconstructed from [coss ui](https://coss.com/ui/docs);
[references.md](references.md) records that provenance.

The [component matrix](components.md) records the complete catalog mapping,
implemented subsets and gaps. Names in that matrix establish correspondence,
not pixel equivalence or completed platform testing.

## Ownership

A component constructor reads the active `*ui.Context` from `ui.Current()` rather
than taking a context parameter. Returned `ui.Element` values and custom parts
belong to one build pass. Retain signals (`*ui.Signal[T]`), model values and
widget state structs per window; keep `ui.Element` references only for active
focus, shortcuts or geometry inside the live subtree, never across unrelated
windows or in workers.

MyGo bases own input, editing, caret and selection, focus routing, scroll
behavior and the accessible control tree. Style those bases rather than
replacing them with pointer-only drawings. Use stable identities: `.Key(key)`
on built elements and `Key` fields on collection entries, plus retained
`ui.Element` references for focus and committed geometry.

Composition uses typed Go options, body callbacks for independent content,
and typed slices for coordinated items. There are no ambient component
providers or child introspection. `GroupItem.Build` receives its segment's
corners explicitly; it must apply them to the control it returns.
Vertical groups own their members' width, including icon-only and explicitly
sized controls, and match their widest member without filling the parent.
`FullWidth` fills the parent instead. Explicit separators are ordinary
`GroupItem` builders, matching the upstream Group examples. Explicit `Corners` changes geometry, not a
button's elevation; specialized ButtonGroup owns its joined-button styling.

Native input is applied as constructors return. Use handled actions such as
`OnClick`, `OnChange` and `OnSubmit` for side effects. Call `c := ui.Current()`
inside build or input callbacks for `c.WriteClipboard`, `c.OpenURL`, etc. Slow
I/O belongs in application workers, with results published through signals on
`Window.Update` (or `c.Post`); invalidation alone does not synchronize model
writes.

Importing the library must not initialize an application, register application
languages or fonts, read files, use persistent storage, or start background
jobs. Application startup owns those policies.

## Packages

| Package | Responsibility |
| --- | --- |
| `mygoui` | Actions, surfaces, text, feedback, Frame, Group, Sidebar, ScrollArea and ScrollFade |
| `effect` | Shader effects for an application's own elements: Mask, Shimmer, Reveal |
| `theme` | The look as one `Theme` value (palettes, radius, type, spacing, elevation, motion and effect tokens) and process-wide host preferences layered on it |
| `form` | Native fields, choices, editors, search and plain-text Composer |
| `list` | Virtualized keyed ListBox, Tree and selection state |
| `navigation` | Accordion/Disclosure, tabs, segments, breadcrumbs, pagination, toolbar, menus and commands |
| `overlay` | Dialogs, sheets, drawers, popovers, previews, tooltips, tours and toast state |
| `layout` | Window shell: custom title bar, split view of side panes, scaffold |
| `date` | Gregorian calendars, date/range pickers and time editing |
| `data` | Native virtualized table and column/selection state |
| `chart` | Native charts, axes, legends, brush, annotations and caller-owned inspection |
| `color` | Additional native color editing components |
| `content` | Copy button, snippet, highlighted code, Markdown, diff, JSON and log viewers, QR code |
| `locale` | Library messages; application language registration remains outside the library |
| `fonts` | Opt-in embedded Cal Sans and explicit startup registration; no import-side registration |

`internal/busy` holds the loading presentation components share: the
crossfade to a spinner, the 150 ms wait before a region shows one, the dimmed
refresh and its top line. `internal/motion` holds the colour and progress
helpers for a state changing in place. Both read their timings from the
published theme (`theme.Motion()`, `theme.Effects()`), as components do; a
timing that belongs to one component is a named constant in its file.
[DESIGN.md](../DESIGN.md) states the rules and [theme.md](theme.md) lists
the tokens. `internal/fx` holds the three shaders (each compiled on first
use), the edge-gradient painter and the layer-limit test that `effect` and
the root's `ScrollFade` both draw with.

Dependencies run one way: `theme` and `locale` import no family; `effect`
imports only `theme` and `internal`; the root imports only those three and
`internal`; `list` and `content` import the root;
`form` imports the root and `list`; `navigation` imports the root, `form`
and `list` (menu accelerators use `form.Hotkey`); `overlay` imports the root,
`content`, `form` and `navigation` (ActionBar, ShortcutsDialog and
AboutDialog build on them); `layout` imports the root and `overlay` (a compact
pane is a Sheet); `date`, `color` and `chart` import `form`; `data`
imports the root. No package imports one that imports it.

Public APIs live at the module root or in coherent family packages.
`internal/gallery` and `examples/` are consumers, not an alternate API layer.
Additional library families can remain useful without matching an upstream catalog.

A window that draws its own title bar builds it with `layout`.
`layout.TitleBar` reads `c.TitleBar()` for the actual left/right system
control insets and reserves them on the edges its `Span` reaches; its surface
is the window's drag region and its controls take their own presses. It
covers at least the native band (`MinHeight`, the window's
`TitleBarHeight`) and grows with zoom or text scale; when its controls no
longer fit between the window controls they move below the band. The window
controls stay the system's. `layout.SplitView` docks side panes on
`ResizablePanel` and shows them as flush Sheets in a compact window;
`layout.Scaffold` composes both: the full-height start pane's top band
reserves the leading insets, the title bar the trailing ones (and the leading
ones while the pane is hidden). Sizes and the collapsed and open flags are
caller-owned; the family persists nothing.

The gallery is a native workbench consumer, not a web documentation clone. Its
shell is a `layout.Scaffold` with native macOS traffic lights. A grouped
sidebar, Cmd/Ctrl+K search and one document per component share
window-owned component state; each example switches between its preview and
its source, and the reference is generated from the library (`make generate`). Compact layouts preserve focus rather
than rebuilding a second application shell. Dialog owns the Modal size
examples; Drawer owns the native floating BottomSheet examples. Their Go APIs
remain available, without duplicate top-level Gallery pages.

Cmd/Ctrl `+`, `-` and `0` use native content zoom, not text-only scaling.
The title bar's native band is 52 DIPs. Windows caption buttons follow the explicit
Gallery appearance. The Popover page demonstrates a Popover opened as a
native flyout, and the appearance panel opens as one; it is not a duplicate
overlay catalog entry.

Install `ToastState.View` once at the window root, after theme application and
before modal views; page navigation must not remove its renderer. Overlay
footers use a full-bleed muted face and top rule. Footer callbacks build their
actions directly; set `ButtonOptions.FullWidth` on narrow layouts rather than
expecting a parent to override a control's explicit alignment. Body scrolling
keeps actions fixed normally; an outer native viewport makes header and footer
reachable when short windows or enlarged text cannot fit the chrome.

## Appearance

Read current semantic roles with `theme.Colors()` (or `theme.ColorsFor(c)`
inside reactive style/paint closures capturing `c := ui.Current()`). `Primary`
is the action color; `Accent` is the subtle interaction surface. `MutedBackground`
and `MutedForeground` have distinct meanings. Preserve translucent border/input
tokens so they composite over the real surface.

`theme.Apply()` installs the native widget theme for the current appearance.
`ApplyMode(dark)` supports explicit previews. Preferences are process-wide;
widget values and focus state remain window-local. `Configure` replaces the
whole preference value, while `UpdatePreferences` preserves fields the host
does not edit. Each appearance has a `PalettePatch`, including canonical
sidebar and chart roles.

The default radius base is 10 DIP, giving SM 6, MD 8, LG 10 and XL 14.
Desktop buttons use 32 DIP by default, 28/36 for small/large and 24/40 for
extra small/extra large. Button press feedback uses color and shadow changes,
without a pressed scale. Native disabled painting uses 50% opacity.

Default body/heading/mono families are native fallbacks. Configurable family
names do not load a font. See [theme.md](theme.md) for role customization and
the documented/runtime dark palette discrepancy, and [fonts.md](fonts.md)
for independently licensed host font sources.

## Native behavior and boundaries

The GPU path was observed to drop an ancestor's rounded clip beneath a
rectangular descendant clip on MyGo 0.7.1; the 0.7.2 upgrade does not establish
that it is fixed. Headless rendering does not expose that backend limitation.
State backgrounds use native per-corner fills; progress and table row painting
apply their final clip directly around the fill. Arbitrary nested content
still requires a toolkit fix. Do not flatten every container into an effect:
that would hide embedded WebViews, change fade behavior and impose texture limits.

- Caller-owned values and callbacks express selection, validation, submission
  and external actions. A nil callback does not fabricate a successful action.
- Labels and help/errors must reach native field and control associations.
  Icon-only actions still need a meaningful accessible name.
- Disabled actions must remain inert. Read-only editors preserve selection.
  Loading/submission policy must be explicit in the owning component.
- Anchors and overlay parts are consumed in the same build. Keep overlay
  constructors installed while closed when native retained exits require it.
  Exit snapshots are inert and must not rebuild consumer content.
- `navigation.ContextMenu` keeps the OS menu by default; `PopoverMenu` opts
  into MyGo's themed in-window menu with toolkit-owned focus, keyboard and
  selection semantics. Neither rebuilds custom pointer-only menu routing.
- Tooltip timing, clipboard services, scrollbars and input methods keep
  toolkit/platform behavior. The matrix names adaptations such
  as plain-text Composer and Drawer without snap points.
- `ScrollFade` offers true subtree alpha masking through `MaskFade`, alongside
  shadow and opaque-surface edge treatments. Native effect layers have an
  8192-pixel side limit and omit embedded webviews.
- An `effect` call changes paint only and installs MyGo's single effect slot
  on the caller's element. Its shader runs on a GPU below the layer limit;
  otherwise the documented fallback is drawn. It keeps no build-scoped value
  and compiles its shader the first time that shader paints, so a build
  and a fallback compile nothing. See [effects.md](effects.md).

The library translates appearance and behavior using the toolkit's contracts.
Tailwind selectors, DOM polymorphism, portals, contenteditable tokens and
React hooks do not become parallel native infrastructure.

## Verification and reference updates

A visual or motion change updates `DESIGN.md` in the same change. The
origin snapshots and licensing boundary are recorded in
[references.md](references.md); the pinned `references/coss` checkout shows
where a component's anatomy came from and is read before reusing any of its
source.

Meaningful tests protect observable editing, activation, focus, selection,
validation, dismissal and retained paint. `ui.NewTester` can exercise native
event routing, semantic metadata and headless paint; it does not prove GPU
presentation, OS gestures, IME integration or screen-reader operation.
Record those separately in [VALIDATION.md](../VALIDATION.md).
