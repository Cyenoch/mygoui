# MyGo 0.11.1 integration

Historical: superseded by [the 1.0 integration record](mygo-1.0.md).
The library and `go tool mygo` both resolved `github.com/egoist/mygo v0.11.1`.
The minimum Go version stays 1.27.3. The [0.10.0 record](mygo-0.10.md)
is historical; earlier ownership, flyout and automation guidance still applies
unless this page says otherwise.

Upstream release notes: [0.11.0](https://github.com/egoist/mygo/releases/tag/v0.11.0),
[0.11.1](https://github.com/egoist/mygo/releases/tag/v0.11.1).

## Toolkit behavior changes handled

| Toolkit change | Native integration |
| --- | --- |
| `TableState.CellsStyle` (`ui.CellsStyle` from 0.10.0) | `data.TableState` adds `CellsStyle ui.CellsStyle`; for populated tables `wire` sets `List.CellsStyle` on every build (empty tables bypass `wire`, and `wireSkeleton` clears `List.CellsStyle` during loading). `TablePrimary` forwards `st.CellsStyle`, while `TableSecondary` zeroes `List.CellsStyle` and `clipBody` paints `st.CellsStyle` once inside the rounded card with `ui.Table` cell geometry (including `RowHeight > 0`). |
| Movable header drag layering (0.11.x) | `data.Table` card headers wrap each non-fixed column header and raise a dragged cell with `ZIndex(1)` once drag passes the threshold so reordering paints above sibling headers in both directions. |
| `0.11` modal focus behavior (`Element.Modal()` from 0.10.0) | `overlay.Tour` is adapted for `0.11` focus behavior by building its dialog panel inside the modal `scrim` element subtree rather than as a sibling, keeping focus trapped within the tour panel while preserving Escape dismissal and focus restoration natively. |
| Unfocused list and table selection paint (0.11.0) | Unfocused list selections paint `SurfacePressed` unless `KeepAccent` or a custom `SelectionColor` is set (`palette_flow_test.go`). On `TableSecondary`, default unfocused cell selection derives colors from `Card` and `CardForeground` composited over theme `Background` via `internal/style/contrast.go` to preserve `min(4.5:1, base contrast)` (custom `CellsStyle` overrides those colors). |
| Image transform bounds and sub-pixel layout snapping (0.11.0–0.11.1) | `overlay/image_viewer_test.go` verifies zoomed pan by sampling painted pixels rather than accessibility bounds; `navigation/document_tabs_test.go` allows 0.01 DIP tolerance on sliding tab width across `snapTo`. |
| Windows disabled menu-item keyboard navigation (0.11.x) | On Windows (`menusReachUnavailable = runtime.GOOS == "windows"`), drawn menus (`PopoverMenu`) let arrow keys land on disabled items with Enter inert so tooltips stay reachable, whereas macOS and Linux skip them; `navigation/context_menu_test.go` (`TestPopoverMenuKeyboardSelectionAndFocus`) verifies both platform behaviors. |
| `Tester` text-system pooling and concurrency (0.11.0–0.11.1, #1722, #1902, #1944, #2085, #2432) | `#1722` isolated each `Tester`'s text system in `0.9.1`, and `0.11` fixed remaining process-wide races across styled text, `ZIndex`, touch linking and text decorations; `#1902` releases Linux fontconfig threads and Pango engines; `#1944` deduplicates Linux registered app fonts; `#2085` pools ended Testers' text systems (`testerTexts`), buffering up to `256` on return and trimming to `GOMAXPROCS` on the next take. Gallery per-page rendering and navigation subtests (`TestEveryPageRendersAtDesktopAndCompactWidths`, `TestPagesRenderWithEnlargedText`, `TestEveryPageRoutesThroughNativeNavigation`, `TestCossExamplesUseNativeInputAndCallerState`) run with `t.Parallel()` and one `*ui.Tester` per subtest; gallery demo bitmaps (`internal/gallery/absorbed_images.go`) are retained per `State` because `ui.Bitmap` caches downscaled mip levels without locking; top-level tests calling `theme.Configure` or `theme.Use` remain serial. |

## Verification

Run `make check`, `make race`, `make wasm`, `golangci-lint run ./...`,
`make workflows` and `make spec-check`. `go tool mygo migrate-ui .` reports only
the existing callback-element key notices in `overlay/popover.go` and
`overlay/tooltip.go`. Current results and platform gaps belong in
[VALIDATION.md](../VALIDATION.md).
