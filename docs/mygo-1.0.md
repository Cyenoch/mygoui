# MyGo 1.0.0-beta.12 integration

The library and `go tool mygo` both resolve `github.com/egoist/mygo v1.0.0-beta.12`.
The minimum Go version stays 1.27.3. The [0.11.1 record](mygo-0.11.md)
is historical; earlier ownership, flyout and automation guidance still applies
unless this page says otherwise.

## Toolkit behavior changes handled

| Toolkit change | Native integration |
| --- | --- |
| `mygo vet` view-body window-value diagnostics (`c.Theme()`, `c.Direction()`) | Components read `c.Direction()` and `c.Theme()` inside reactive bindings (`style.Shadow`, `ButtonOptions.IconFunc`, `ui.Themed`, `ui.NewMemo`), event handlers, `Draw`/`DrawOver` with `ui.Effect` invalidation, or `ui.Untrack` for fixed branch/flyout snapshots (`internal/anchored/flyout.go`, `data/table.go`, `data/empty.go`, `overlay/motion.go`). |
| `loading.Options.FrameRate` and `ui.KeyboardASCII` | `internal/busy.Spinner`, `mygoui.Spinner` and indeterminate `mygoui.ProgressCircle` pace at `busy.FrameRate` (60 FPS); `form.InputOTP` applies `ui.KeyboardASCII` when using the default ASCII filter so desktop IMEs start in alphanumeric mode. |
| `ui.NewTesterWith` initial preferences (`ReduceMotion`) and `SetReduceMotion` repaint marking | `motion_state_test.go` constructs initial-state reduced-motion testers with `ui.NewTesterWith(..., ui.TesterOptions{ReduceMotion: reduced})` so frame 0 starts with reduced motion instead of scheduling a preference-change repaint afterward. |
| `ScrollView` streaming-column `MaxX` reporting on wider children | `ScrollArea` defaults `Fade.Edges` to `FadeTop \| FadeBottom` on `ScrollVertical` (and `FadeLeft \| FadeRight` on `ScrollHorizontal`) when `Edges == 0`, preventing horizontal edge fades on single-axis scroll areas; `scroll_fade_test.go` asserts wheel and keyboard axis isolation alongside fade edges. |
| Project-scoped `mygo skills` / `mygo install-skills` | `.agents/skills/mygo-skills/SKILL.md` replaces the copied `mygo-maintenance` guide (`go tool mygo skills get maintenance`); `.agents/skills/mygo-skills/LEARNINGS.md` preserves measured repository maintenance notes. |

## Verification

Run `make generate`, `make check`, `make race`, `make wasm`, `make lint`,
`make spec-check` and `make design-doctor`. `go tool mygo vet .` reports 0
issues. Current results and platform gaps belong in
[VALIDATION.md](../VALIDATION.md).
