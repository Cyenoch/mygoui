---
name: mygo-maintenance
description: Maintain Go applications using github.com/egoist/mygo, including UI changes, crash fixes, and dependency upgrades. Apply MyGo-specific lifetime, identity, threading, and testing practices.
---

# MyGo app maintenance

Check the app's pinned MyGo version and existing conventions before changing APIs. Locate its source with `go list -m -f '{{.Dir}}' github.com/egoist/mygo`; read `ui/doc.go` and relevant implementation comments. Read `docs/ui/migration.md` only for major-version upgrades, including minor-version bumps while on `0.x` (for example, `0.2.x` to `0.3.x`, or `1.x` to `2.x`). Confirm API availability against the pinned source.

The native UI rules below apply where the app uses package `ui`; preserve a web app's frontend and typed Go/TypeScript bindings.

## UI lifetime and identity

- View functions read the window's active `*ui.Context` via `ui.Current()` rather than taking a context parameter. Keep Context out of app state and workers; read `c := ui.Current()` at build time or inside input callbacks for `c.WriteClipboard`, `c.OpenURL`, `c.Post`, `c.Theme()`, etc.
- Constructors return `ui.Element` values belonging to the active mounted subtree (`Ref(&el)` captures one if needed for `.Focus()`, `.Bounds()`, or `.OnShortcut`). Keep reactive state in signals (`*ui.Signal[T]`), model structs, and package state structs (`ListBoxState`, `TableState`, etc.) rather than rebuilding manually on every mutation.
- Keep focus deliberate via `el.Focus(...)` / `el.AutoFocus(...)` / `el.OnFocus(...)` and scoped shortcuts via `el.OnShortcut(mods, key, fn)`.
- Give controls stable, unique identity when keyed or dynamic with `.Key(key)` (or `Key` fields on collection items / `ui.For`), and compose dynamic regions with `ui.Show`, `ui.Dynamic`, `ui.DynamicOn`, and `ui.For`.

## Input and actions

- Reactive signals (`*ui.Signal[T]`) hold state passed to inputs (`ui.TextInputBase(sig)`, `form.Input(sig, ...)`), overlays (`overlay.Dialog(open, ...)`), and option `*Func` callbacks (`VariantFunc`, `LoadingFunc`, `ItemsFunc`, etc.).
- `OnClick`, `OnShortcut`, `OnChange`, and `OnSubmit` run as handled events. Signal writes belong in handlers or `ui.Watch` apply callbacks — never inside `ui.Effect` or `ui.Dynamic` compute closures (`go tool mygo vet .` reports those).

## State, work, and rendering

- Keep slow I/O and expensive computation off the UI thread. Publish results through `Window.Update` (or `c.Post`) onto signals; it is asynchronous. Cancel obsolete jobs or reject stale results after source changes or window closure.
- Keep drawing callbacks (`Draw` / `DrawOver`) limited to painting; they can run repeatedly. Prefer MyGo widgets/base widgets to preserve keyboard, focus, disabled, and accessibility behavior. Follow the app's theme and sizing conventions.

## Verification

- Reproduce UI failures with `ui.NewTester(func() { ... }, w, h)`. Note `ui.TakeTurn(t)` must run at the start of any parallel test using signals or `Tester`. Cache `Tester.Image()` once before scanning pixels. See [LEARNINGS.md](LEARNINGS.md) for measured pitfalls.
- Run targeted regression tests, `go tool mygo vet .` for reactivity/lifecycle warnings, and `CGO_ENABLED=0 go test ./...`. Use race checks when changing shared state, and inspect rendered output or the native app when changing layout/platform behavior, respecting the user's verification preferences.
