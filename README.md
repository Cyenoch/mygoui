# mygoui

Native, retained-mode Go UI component kit built on [`github.com/egoist/mygo`](https://github.com/egoist/mygo) (`v1.0.0-beta.13`), targeting macOS, Windows, Linux, and WebAssembly.

Design system, visual tokens, interaction choreography, and 3-column gallery architecture are **deeply inspired by [uiarc](https://uiarc.dev/)** ([`kuratlielia/uiarc`](https://github.com/kuratlielia/uiarc)).

- **Live WebAssembly Gallery**: https://cyenoch.github.io/mygoui/
- **Native Desktop Gallery**: `go run ./cmd/gallery`

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/gallery-dark.png" />
  <source media="(prefers-color-scheme: light)" srcset="./docs/assets/gallery-light.png" />
  <img alt="mygoui 3-column component gallery" src="./docs/assets/gallery-light.png" width="100%" />
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/screens-dark.png" />
  <source media="(prefers-color-scheme: light)" srcset="./docs/assets/screens-light.png" />
  <img alt="mygoui full desktop application screens" src="./docs/assets/screens-light.png" width="100%" />
</picture>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/charts-dark.png" />
  <source media="(prefers-color-scheme: light)" srcset="./docs/assets/charts-light.png" />
  <img alt="mygoui native data visualization charts" src="./docs/assets/charts-light.png" width="100%" />
</picture>

---

## Installation

```sh
go get github.com/Cyenoch/mygoui@latest
```

Requires Go `1.27.3` or newer.

## Quick Start

```go
package main

import (
	kit "github.com/Cyenoch/mygoui"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	appearance := kit.NewAppearance(false, kit.Neutral)
	opts := kit.WindowOptions(kit.WindowChrome{
		Title:      "App",
		Width:      1040,
		Height:     720,
		Appearance: appearance,
		Content: ui.View(func() {
			count := ui.NewSignal(0)
			kit.KitProvider(appearance, func() {
				kit.Scaffold(kit.ScaffoldOptions{
					TitleBar: kit.TitleBarOptions{
						Title:    "Workspace",
						Trailing: func() { kit.ThemeSwitch(appearance, kit.Override{}) },
					},
					Content: func() {
						kit.Surface(func() {
							kit.AnimatedCounter(count, kit.AnimatedCounterOptions{Label: "Requests"})
							kit.Button("Increment", kit.ButtonOptions{Variant: kit.Primary}).
								OnClick(func() { count.Set(count.Peek() + 1) })
						}, s.Padding(24), s.Gap(16))
					},
				})
			})
		}),
	})
	mygo.Run(opts)
}
```

## Run the Gallery Locally

Browse all **113 documented components**, **14 Web & Desktop blocks**, **6 interactive desktop screens**, and **2,174 Lucide icons**:

```sh
# Desktop app (native window & integrated custom titlebar)
go run ./cmd/gallery

# Static WebAssembly bundle
GOFLAGS='-gcflags=github.com/Cyenoch/mygoui/...=-l' go tool mygo build -platform web -o "$PWD/dist" ./cmd/gallery
go run ./cmd/webdist -dir "$PWD/dist/web"
python3 -m http.server 8080 --directory dist/web
```

Press **Cmd/Ctrl+K** inside the Gallery to search components, blocks, accents, and actions. Use **Appearance** in the titlebar to switch light/dark theme, accent palette (`Neutral` through `Rose`), density, reveal effect, or `ReduceMotion`.

**Icons Studio** supports Draw to Match, visually similar icons, and offline Chinese and English search with `fzf` operators. The web gallery loads the catalog on entry and the shape index on first use, keeping both out of the initial WASM download.

## Capabilities Overview

- **Tokens & Theming**: Light/Dark calibrated Oklab/OKLCH palette ramps, 12-step neutral scale, `Radii`, `Shadows`, `TypeScale`, `ControlTokens`, `MotionTokens`, `Appearance`, `KitProvider`, `ThemeScope`, and custom slot overrides via `Override` / `Slot`.
- **Desktop Chrome & Layout**: `WindowOptions` / `ConfigureWindow`, draggable `TitleBar` (macOS traffic-light & Windows/Linux inset clearing, RTL support, `Embedded` preview mode), `Scaffold`, `SplitPane`, collapsible `Sidebar` / `SidebarSectionWith`, `Toolbar`, and `StatusBar`.
- **Controls, Inputs & Pickers**: `Button`, `CopyButton`, `ButtonGroup`, `ActionButton`, `ConfirmMorph`, `TextInput`, `SearchInput`, `PasswordInput`, `TextArea`, `NumberInput`, `ScrubInput`, `Stepper`, `Slider`, `RangeSlider`, `Rating`, `InlineEdit`, `OTPInput`, `ShortcutRecorder`, `FileUpload`, `FileDropzone`, `Select`, `MultiSelect`, `Combobox`, `Autocomplete`, `TagInput`, `Calendar`, `RangeCalendar`, `DatePicker`, `DateRangePicker`, `TimePicker`, `ColorPicker`, `ColorWell`, and validated `Form` / `FieldState`.
- **Tables, Overlays & Navigation**: 10k-row virtualized `DataTable`, lazy-loading `TreeTable`, `VirtualList`, `TreeView`, `ReorderableList`, `FilterToolbar`, `Dialog`, `Sheet`, `Drawer`, `Popover`, `TooltipWith`, `ContextMenu`, `DropdownMenu`, `CommandPalette`, `ToastStack`, `DocumentTabs`, `Breadcrumb`, `Pagination`, `Accordion`, `Timeline`, and `Steps`.
- **Developer Viewers & Media**: `JSONViewer`, `MarkdownView`, `DiffViewer`, `LogViewer`, `CodeBlock`, `ChatThread` (`FollowEnd`), `CommentThread`, `NotificationCenter`, `Carousel` (`SnapPaged` + edge fade), `ImageCompare`, `ExpandableCard`, `AnimatedCounter`, `TextReveal`, `TextMorph`, `SlotText`, and shader-driven `TextShimmer`.
- **Blocks, Screens & Documentation**: 14 composed Web & Desktop blocks, 6 full-size interactive application screens, and structured `Usage` / `Examples` / `API reference` / `Keyboard interactions` / `Notes for AI` / `Related` documentation on every page.
- **Data Visualization (`ui/chart`)**: `LineChart`, `BarChart` (grouped & stacked), `DonutChart`, `Sparkline`, `Gauge` (thresholds & semicircle), and `ActivityHeatmap`.

---

## Design Inspiration & Credits

`mygoui` owes its visual clarity and component craftsmanship first and foremost to **[uiarc](https://uiarc.dev/)** ([`kuratlielia/uiarc`](https://github.com/kuratlielia/uiarc)):

- Our Oklab color calibration, semantic neutral/control token model, nested radii (`Radii.Inner`), multi-layer elevation shadows, typographic hierarchy, tactile spring choreography, and 3-column documentation gallery are directly inspired by **uiarc** and adapted/expanded natively in Go for [`egoist/mygo`](https://github.com/egoist/mygo) desktop and WebAssembly applications.
- If you build for React / the web, please support and use the original **[uiarc.dev](https://uiarc.dev/)**.

Special thanks as well to:
- **[MyGo](https://github.com/egoist/mygo)** (`v1.0.0-beta.13`) — retained-mode Go UI engine, signals, layout, GPU shaders, `ui/chart`, `ui/markdown`, and cross-platform native/WASM packaging.
- **[Lucide](https://lucide.dev/)** (via [`mygoicons`](https://github.com/Cyenoch/mygoicons)) — clean, consistent vector iconography.

## License

See [LICENSE](./LICENSE).
