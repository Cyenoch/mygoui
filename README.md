# mygoui

Native UI for MyGo **v1.0.0-beta.12**. This is the foundation milestone of
a breaking rewrite. It replaces the previous packages rather than supporting
both APIs. The Gallery and higher-level components are not in this milestone.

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
`Dark`, `Accent`, `ReduceMotion` and `Reveal` are independent signals. The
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
