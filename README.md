<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/logo-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./docs/assets/logo-light.svg" />
    <img alt="MyGo UI" src="./docs/assets/logo-light.svg" width="280" />
  </picture>

  <p><strong>Native, retained-mode Go UI kit for macOS, Windows, Linux, and WebAssembly.</strong></p>

  <p>
    <a href="https://cyenoch.github.io/mygoui/">Live Gallery</a>
    ·
    <a href="https://cyenoch.github.io/mygoui/#/icons">Icons Studio</a>
    ·
    <a href="./CHANGELOG.md">Changelog</a>
    ·
    <a href="https://github.com/Cyenoch/mygoui/releases">Releases</a>
    ·
    <a href="https://pkg.go.dev/github.com/Cyenoch/mygoui">Go Reference</a>
  </p>

  <p>
    <a href="https://pkg.go.dev/github.com/Cyenoch/mygoui"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/Cyenoch/mygoui.svg" /></a>
    <a href="https://github.com/Cyenoch/mygoui/releases"><img alt="Release" src="https://img.shields.io/github/v/release/Cyenoch/mygoui?sort=semver&color=5FA8D3" /></a>
    <a href="./LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-52B256.svg" /></a>
  </p>
</div>

<p align="center">
  <img alt="MyGo UI component mosaic in Light and Dark themes" src="./docs/assets/hero-showcase.png" width="100%" />
</p>

---

## Headless UI · 0.6

Use `github.com/Cyenoch/mygoui/headless` for native interaction, keyboard navigation and accessibility with application-defined visuals. The [component guide](./docs/headless.md) includes a custom switch, shared selection and the native scope of each Base UI component.

Headless includes [motion presets](./docs/headless.md#motion) for interaction states, overlays and disclosures. Try **Headless → Popover** to compare the default transition, a custom spring and instant updates.

The Gallery opens on **Headless → Button**. Its 86 runnable examples cover 39 Base UI component families and 47 additional [native examples](./docs/headless.md#native-application-patterns). Each page shows the source it runs and links to related UIArc components. See the [Base UI coverage matrix](./docs/base-ui-coverage.md) for API differences and platform limits.

**UIArc** is the first styled library built on Headless. It owns the theme, layout, motion and drawing. It also provides native menus, composite editors, tables, charts and application shells. Choose UIArc in the Gallery to browse the styled components. Existing `#/components/…` links still work.

To migrate a 0.5 application, change the styled import to `kit "github.com/Cyenoch/mygoui/uiarc"`. If you previously used the default package name, use the alias `mygoui` or rename the qualifier to `uiarc`.

For `TreeTable`, add a leading `context.Context` parameter to `LoadChildren` and pass it to your I/O calls. Each table runs up to four loads concurrently and cancels work when branches disappear or the table unmounts. Read `TreeTableCell.Expanded`, `HasChildren`, `Loading` and `LoadError` inside reactive bindings, e.g. `ui.Show(cell.Loading, renderSpinner)`.

For `Sidebar` and `SidebarWith`, accept `func(sidebar *kit.SidebarItems)` and call `sidebar.Item(id, label, options)` inside it. Capture the same instance in dynamic sections. Header, footer and `SettingsShell` navigation callbacks also receive the sidebar instance.

Clearing a `MultiSelect` now sets the selection to a nil slice and fires `OnChange`. If your wire format requires an empty JSON array, normalize the slice before encoding it.

## Install

For the UIArc quick start below, run

```sh
go get github.com/Cyenoch/mygoui/uiarc@v0.6.0
```

For custom controls built directly on Headless, run

```sh
go get github.com/Cyenoch/mygoui/headless@v0.6.0
```

Run `go run ./cmd/gallery` from a checkout to explore both packages.

Requires Go `1.27.3` or newer. Zero-CGO builds powered by [`github.com/egoist/mygo`](https://github.com/egoist/mygo).

## Quick Start

```go
package main

import (
	"log"

	kit "github.com/Cyenoch/mygoui/uiarc"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	app := kit.NewAppearance(false, kit.Neutral)
	chrome := kit.WindowChrome{
		Title: "MyGo UI", Width: 960, Height: 640,
		Appearance: app,
		Content:    ui.View(func() { counterView(app) }),
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(kit.WindowOptions(chrome))
	})
	log.Fatal(mygo.App.Run())
}

func counterView(app *kit.Appearance) {
	count := ui.NewSignal(0.0)
	kit.KitProvider(app, func() {
		counterCard(app, count)
	})
}

func counterCard(app *kit.Appearance, count *ui.Signal[float64]) {
	btn := kit.ButtonOptions{Variant: kit.Primary}
	ctr := kit.AnimatedCounterOptions{Label: "Requests"}
	inc := func() { count.Set(count.Peek() + 1) }
	kit.Surface(func() {
		kit.ThemeSwitch(app, kit.Override{})
		kit.AnimatedCounter(count, ctr)
		kit.Button("Increment", btn).OnClick(inc)
	}, s.Padding(24), s.Gap(16))
}
```

## Capabilities

- **121 UIArc Components (50+ Core Primitives)** — Light/Dark Oklab-calibrated palettes, 8 accent ramps, controls, pickers, 10k-row virtualized `DataTable` / `TreeTable`, overlays, developer viewers (`CodeBlock`, `DiffViewer`, `JSONViewer`, `LogViewer`), and GPU-accelerated `ui/chart` visualizations (`LineChart`, `BarChart`, `DonutChart`, `Gauge`, `Sparkline`, `ActivityHeatmap`).
- **22 Interactive Blocks** — Composed analytics KPIs, cohort retention matrices, subscription & pricing calculators, kanban drag-and-drop boards, code review panels, and release readiness gates.
- **12 Full Screens** — End-to-end desktop and mobile workspace views (including `19.5:9` phone preview frames) built purely from `MyGo UI` primitives.
- **273-Set Icons Studio** — On-demand Iconify collection browser with **Draw to Match** sketch search, visually similar neighbors, high-contrast checkerboard plates, multi-format copy/export, and offline bilingual Lucide search.
- **Desktop + Web/WASM Single-Repo Delivery** — Cross-compile native apps for macOS, Windows, and Linux alongside a static WebAssembly bundle from one Go codebase.

## Running the Gallery

Press **Cmd/Ctrl+K** inside the Gallery to jump across components, blocks, screens, and theme presets.

```sh
# Native desktop window with custom integrated TitleBar
go run ./cmd/gallery

# Static WebAssembly bundle
GOFLAGS='-gcflags=github.com/Cyenoch/mygoui/...=-l' \
  go tool mygo build -platform web -o "$PWD/dist" ./cmd/gallery
go run ./cmd/webdist -dir "$PWD/dist/web"
python3 -m http.server 8080 --directory dist/web
```

## Attribution

- **[uiarc.dev](https://uiarc.dev/)** ([`kuratlielia/uiarc`](https://github.com/kuratlielia/uiarc)) — Deeply inspired our Oklab token calibration, concentric radii, elevation hierarchy, tactile spring motion, and the craft behind our components, Blocks, and Screens. If you build for React or the web, support the original **[uiarc.dev](https://uiarc.dev/)**.
- **[Icônes](https://icones.js.org/)** — Inspired the browsing ergonomics, inspector workflow, and collection discovery experience in **Icons Studio**.
- **[`github.com/egoist/mygo`](https://github.com/egoist/mygo)** — Pure Go retained-mode GPU UI engine (`v1.0.0-beta.14`), reactive signals, `ui/chart`, `ui/markdown`, and cross-platform native/WASM packaging.

## License

MIT — see [LICENSE](./LICENSE).
