---
name: mygo-perf-and-responsive
description: >-
  Runbook and verified engineering guardrails for diagnosing and optimizing
  MyGo/WASM performance, responsive mobile layouts (320-390px), WASM browser
  history, and cross-platform UI tests in mygoui and downstream MyGo apps.
  Use when profiling lag, tuning mobile/narrow layouts, wiring WASM routing,
  or fixing Windows/Linux/macOS rendering test regressions.
---

# MyGo / WASM Performance, Mobile Responsiveness & Cross-Platform Runbook

## 1. Profile First — Never Guess Performance Bottlenecks

1. **Measure both Go CPU/Alloc and real WebGL 2 browser frames**:
   - Run `go test -run '^$' -bench <Pattern> -benchmem -cpuprofile cpu.out -memprofile mem.out .` to isolate `Layout` vs `Paint` vs `ClipMask` vs `Text` vs `Draw`.
   - For web/WASM lag, reproduce in headless Chrome (`390×844`, `DPR=3`, `ANGLE WebGL 2`) wrapping `requestAnimationFrame` synchronous callback duration and counting `WebGL2RenderingContext.texImage2D` / `texSubImage2D` uploads.
   - Always validate the primary culprit with a **single-variable A/B experiment** before broad refactoring, and verify idle state (`FrameRequested() == false`, `Timers() == 0`).

## 2. Verified MyGo (`v1.0.0-beta.13`) Rendering & Runtime Pitfalls

- **Share theme-only styles** with one `ui.NewMemo` per popup or homogeneous group. Apply `s.Dynamic(colors)` before row overrides and keep interactive state local.
- **Subscribe once for set aggregates** with `Set.Len()` and scan via `PeekHas`. Equal-size `Replace` can change membership. Keep `Has` for individual rows.
- **Use `ui.For` row values directly** with stable unique keys and immutable snapshots. Copy edited slices including nested replies and reactions. Changed rows remount, moved rows retain identity.
- **Traverse deep trees iteratively** to avoid WASM stack overflow at 10,000 levels. Preserve sibling order with a pending-sibling stack and use reverse preorder for child-before-parent aggregation.
- **Use the two GPU paths for `ScrollArea` edge fades (v0.5.4)**:
  - For a matching opaque background set `FadeEdges: true, FadeColor: s.Palette.Surface` (or `s.Palette.Background`). `DrawOver` paints smooth gradient strips without a framebuffer. Omit `FadeColor` over images, gradients or Vibrancy to fade the composited layer via `ColorEffect`.
  - The 36-card Chrome WebGL 2 prototype (390×844, DPR 3, M5 Pro) measured median synchronous wheel RAF times of 0.7 ms for a matching solid overlay and 2.6 ms for `ColorEffect` on a checkerboard. Profile the actual screen on target hardware.
  - Keep the scrolling viewport rectangular and round the fixed outer frame. `Element.Mask` over moving rounded clips can miss the GPU mask cache every frame, forcing CPU `raster.ClipMask` and large RGBA uploads. Both fade paths replace that mask.
- **Batch dense styled text & memoize tokenization (`CodeBlock`)**:
  - Never create `O(tokens)` `ui.Element` nodes. Cache lexing on source text alone so theme switches only recolor without retokenizing.
  - Render code via batched `ui.Spans` (~8 lines per batch balances low node count with off-screen scroll culling; observed 40-line nodes `219 → 44`, theme allocs `2,380 → 179`).
  - Use `s.FixedLineHeight(...)` (`ExactLineHeight: true`) on batched code & line numbers so fallback glyphs (CJK/Emoji/Linux Pango/Web Canvas) cannot drift line-number alignment.
- **Never construct UI elements inside `ui.Watch`**:
  - `ui.Watch` runs side effects without a `kindGroup` (`c.parent == 0` on reactive updates) and panics `made outside a view` when triggered (e.g., resizing across a breakpoint). Always use `ui.DynamicOn`, `ui.Show`, or `ui.For` for conditional/reactive subtrees.
- **Lazy-mount heavy inactive trees**:
  - Mount inactive `Code` tabs, narrow-screen desktop sidebars, and drawers on demand so mobile first-paint node counts stay low (~50% fewer nodes).

## 3. Responsive Mobile (`320-390px`) & Narrow-Container Guardrails

- **Scale spacing with available width** (`compact <600px` / `medium 600-1023px` / `wide >=1024px`):
  - Avoid triple/quadruple nested desktop borders on `390px` phones; collapse redundant outer stage wrappers for already-framed Blocks/Screens and tighten outer padding to `12px` so usable content stays `>= 340px`.
  - Hide desktop-only device-frame toggles (`[⊞ | 📱]`) on real phones (`<640px`).
- **Keep primary chrome reachable on `320-390px`**:
  - Never let top-level text tabs push Search / Appearance / Theme controls off-screen; move section tabs to a clean secondary bar (and drawer header) on compact widths.
  - Set `s.Overflow(s.Clip)` on drawers whose inner sidebar already owns scrolling, preventing stray outer scrollbars.
- **Prevent horizontal overflow & text clipping at the component root**:
  - Wrap horizontal control/filter rows (`s.Wrap(true)` + `RowGap`/`ColumnGap`).
  - Allow labels in `Switch`, `Checkbox`, `RadioGroup`, and `RadioCards` to shrink & wrap (`MinWidth(0), Shrink(1), NoWrap(false)`) while keeping the control glyph `NoShrink(true)`.
  - Give inline `TagInput` editors a clean flex basis (`Grow(1), Basis(172), MinWidth(0), Shrink(1)`) so placeholders wrap to a new line instead of truncating next to chips.
  - Adapt modal/dialog margins on `<600px`, keep bottom scroll breathing room, and guard `Footer`-adjacent scroll margins so content is not clipped into a dead gap.

## 4. Web/WASM Build and Browser History (GitHub Pages Compatible)

- Limit `GOFLAGS='-gcflags=github.com/Cyenoch/mygoui/...=-l'` to the Gallery web build. Keep engine and runtime inlining for scrolling performance.
- Run `go run ./cmd/webdist -dir dist/web` after the build. Keep full icon catalogs out of WASM, fetch the hashed JSON on entry, and parse SVGs only in visible rows.

- Keep a pure Go hash route codec (`route.go`: `#/components/<slug>`, `#/blocks/<slug>`, `#/screens/<slug>`, `#/icons`) with strict allowlist validation and safe fallback, unit-tested on all platforms.
- Bridge `window.history.pushState`/`replaceState` and `popstate`/`hashchange` in a thin `//go:build js && wasm` file:
  - Dispatch inbound browser events through `window.Post(...)` so multi-signal navigation commits atomically without pushing intermediate routes.
  - Compare target hash against current hash before `pushState` to prevent feedback loops and duplicate stack entries.
  - Always remove listeners and call `js.Func.Release()` inside `ui.OnCleanup`.

## 5. Cross-Platform Go / MyGo Verification Rules

- **Anti-accent pixel tests**: Never use RGB chroma heuristics (Windows ClearType generates magenta `{66,11,66}` and `{66,11,114}` glyph fringes). Render identical scenes under `kit.Neutral` vs `kit.Violet` and assert **0-pixel RGBA diff**.
- **Row background tests**: Sample the blank right padding relative to each text box or use the most frequent background pixel in the row. Compare highlighted and ordinary rows. A hard-coded x coordinate can land on a glyph or ClearType fringe as font metrics vary across platforms.
- **Cross-OS click scrolling**: Font metrics vary across Windows, Linux and macOS; always scroll targets into the visible stage band before `tester.Click`.
- **Platform nuances**: Use `t.TempDir()` + `filepath.Join` for file paths; check `AccessDisabled` vs `Disabled` on Windows drawn menus (`menusReachUnavailable`); run `go tool mygo vet` one package directory per invocation.
