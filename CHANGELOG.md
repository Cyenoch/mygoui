# Changelog

All notable changes to **MyGo UI** are documented in this file.

## [v0.6.0](https://github.com/Cyenoch/mygoui/compare/v0.5.11...v0.6.0) — 2026-12-22

**Migrating from 0.5** — Import `github.com/Cyenoch/mygoui/uiarc` for styled controls or `github.com/Cyenoch/mygoui/headless` for custom visuals. Sidebar builders now receive their own `*SidebarItems`. See the [migration notes](./README.md#headless-ui--06) for sidebar callbacks, tree loading and multi-select changes.

### Features

- Add editable data grids and keep tree table columns aligned ([416947a](https://github.com/Cyenoch/mygoui/commit/416947a008588c687b620edb7de362507442bed6))
- Build responsive workspaces, navigation and recoverable document tabs on Headless ([a15be1f](https://github.com/Cyenoch/mygoui/commit/a15be1f31d7326eb4030a08326929d3fef875a9b))
- **headless:** Add customizable motion, scroll fades and anchored toast stacks ([4bb5b46](https://github.com/Cyenoch/mygoui/commit/4bb5b4605f78088fff76b2886647bb645ff1bc6b))
- **uiarc:** Share all 39 Headless component families and link their Gallery examples ([9797f99](https://github.com/Cyenoch/mygoui/commit/9797f99c305bb5d3c2b4e6ea83bbd0ad81ccc8e7))
- **uiarc:** Build styled controls on Headless and showcase both in Gallery ([33e2f49](https://github.com/Cyenoch/mygoui/commit/33e2f49075e0a4fd9bf0bc6b2781837ddb3eb2eb))
- **headless:** Add composable native controls for MyGo UI 0.6 ([1c57243](https://github.com/Cyenoch/mygoui/commit/1c57243839d5de28e1155d8854fd61e277afbd28))
- **ui:** Adopt mygo beta.14 style.HitSlop on compact icon controls and thumbs ([942f69a](https://github.com/Cyenoch/mygoui/commit/942f69a4ad998dbfd81353c58b283b5fe485bc2c))
- **ai:** Add kit.AIChatThread binding helper for mygostack/ai ([5b651fa](https://github.com/Cyenoch/mygoui/commit/5b651fac53b17e8526709991fc582a678c15fd71))
- **gallery:** Adopt fuzzy search, router codec, persisted prefs, and icons stack ([1c95f05](https://github.com/Cyenoch/mygoui/commit/1c95f055ae79e07967a7cec973ca14ce05faef7b))
- **command:** Add ActionPalette backed by action and fuzzy ([d55aa09](https://github.com/Cyenoch/mygoui/commit/d55aa09cd73310e5274019f066d6adbef8415014))
- **form:** Add BoundField and migrate workspace blocks to form and fsm ([09bc954](https://github.com/Cyenoch/mygoui/commit/09bc9540e445a797af569b1b25c0de9f8efc834e))
- **stacktable:** Add typed DataTable adapter backed by mygostack/table ([80772da](https://github.com/Cyenoch/mygoui/commit/80772da62938d770346129a9a977300ae237bd60))
- **deps:** Wire mygostack v0.3.0 and gallery stack services ([022254d](https://github.com/Cyenoch/mygoui/commit/022254d02806b8c18b527a7775209404ee751177))


### Bug Fixes

- **headless:** Let pointer input pass through controlled tooltips ([c1bccd2](https://github.com/Cyenoch/mygoui/commit/c1bccd2154a79bf5e28119dd94074dd8841160cf))
- **headless:** Preserve filtered grid ranges and clear only confirmed current cuts ([90f7a6b](https://github.com/Cyenoch/mygoui/commit/90f7a6b6148d93fc8bf6c825918d1875f4cd7409))
- **uiarc:** Preserve extreme chart values and round only exposed stack edges ([a6d9d2b](https://github.com/Cyenoch/mygoui/commit/a6d9d2be59a05fc639773b74a49c903506a836ed))
- **motion:** Animate checkbox exits and keep edited tab actions in place ([ebc45f0](https://github.com/Cyenoch/mygoui/commit/ebc45f0d4222e0ebf864b1a1eecfe7ba7acbd683))
- **uiarc:** [**breaking**] Bind sidebar items to their owning tree and navigation region ([a92bb33](https://github.com/Cyenoch/mygoui/commit/a92bb3317744908ca49006294fb773fc2aba30e1))
- **overlays:** Share drawer dismissal and respect controlled confirmation state ([12772a6](https://github.com/Cyenoch/mygoui/commit/12772a68757224799b181c8a9a678f746337bbe7))
- Bind task batches and selection updates to their original data ([5cac9c4](https://github.com/Cyenoch/mygoui/commit/5cac9c4a9ce2515d90a34aacb87c65cbf181479f))
- **headless:** Fit action buttons to content and preserve full-row targets ([f05f70a](https://github.com/Cyenoch/mygoui/commit/f05f70ad67d4a79b37b684e8a1d3cb8eee5bff5c))
- **motion:** Keep controls, overlays and toast stacks stable across rapid updates ([862355b](https://github.com/Cyenoch/mygoui/commit/862355bdef055b39e3dda1afa3664c6ac1cec20b))
- **gallery:** Retain icon undo and previews and cancel obsolete bag work ([28839be](https://github.com/Cyenoch/mygoui/commit/28839bef34089f51d48a8c87240725da11c4143b))
- **uiarc:** Retain typed tree rows and bound cancellable loading with MyGoStack ([52cabab](https://github.com/Cyenoch/mygoui/commit/52cabab0474358c046e76960250babb7220bad4c))
- **headless:** Reconcile picker edits and navigate retained menus in layout order ([afb3e59](https://github.com/Cyenoch/mygoui/commit/afb3e59dac622eaf25f27d02d7691809344fac6d))
- **uiarc:** Preserve JSON snapshots and upload state, handle OTP filtering and share pagination ([2dabfcb](https://github.com/Cyenoch/mygoui/commit/2dabfcb68733e6b6adf607e20fa953d49e8a1553))
- **ci:** Format ai_stack_test.go and scroll gallery targets into view on 14px fonts ([566e1fb](https://github.com/Cyenoch/mygoui/commit/566e1fb746b5f92789ac5c4c178b8c8e0a852e2d))


### Performance

- **uiarc:** Cache chart geometry and sample dense traces at display resolution ([7a11681](https://github.com/Cyenoch/mygoui/commit/7a11681b090ffe8668511db2aebe161d6c3041bf))
- **headless:** Share suggestion parts and index keyboard navigation ([c25904b](https://github.com/Cyenoch/mygoui/commit/c25904b3e11dbb99a5da22d4a1646102fd4af09f))
- Share motion, focus and nested overlay behavior across native panels ([98333eb](https://github.com/Cyenoch/mygoui/commit/98333eb9b9921700e6f4904d6bfbb86d9d1e3b81))


### Documentation

- **readme:** Update pinned mygo version to v1.0.0-beta.14 ([ce831ff](https://github.com/Cyenoch/mygoui/commit/ce831ff03aa464adf5deb75237ccfd009ab6b811))


### Refactor & Chore

- **headless:** Use platform-native absolute paths for file clipboard checks ([078c93e](https://github.com/Cyenoch/mygoui/commit/078c93efe81260c9fe1a2c21e2eaac128b7b726d))
- Center and animate vector selection marks in Headless Gallery examples ([35b8ee7](https://github.com/Cyenoch/mygoui/commit/35b8ee70d43171897929b94786b71c633e9aa5b9))
- Show native Headless workflows in 47 additional Gallery examples ([81e3e73](https://github.com/Cyenoch/mygoui/commit/81e3e73590b2369c6cb9ac6913dd797039f2f5e0))
- Coordinate native windows, clipboard, notifications and background tasks ([f99cb09](https://github.com/Cyenoch/mygoui/commit/f99cb098eb1de4a103e555340899d12a0f5369bb))
- Connect virtual collections, selection and gestures to native controls ([067e226](https://github.com/Cyenoch/mygoui/commit/067e226887fb5649f23342c74b0cdac3b771527d))
- Extract native command, search and editing behavior into Headless ([aef4404](https://github.com/Cyenoch/mygoui/commit/aef44042c3661073f1b94e4c06495712723a78d5))
- **gallery:** Adopt Go 1.27 errors.AsType and beta.14 version metadata ([3bbe978](https://github.com/Cyenoch/mygoui/commit/3bbe978c231841c9c8c7a0a51a1cb7a8f30498f0))
- **deps:** Upgrade egoist/mygo to v1.0.0-beta.14 and mygostack to v0.6.0 ([9e2095a](https://github.com/Cyenoch/mygoui/commit/9e2095ae58c846bb3beb08e1f4ba30e7d6bd25a9))
- **gallery:** Adopt mygostack/ai across AICopilotPanel, PromptStudio, and AIWorkbench ([f1f07b3](https://github.com/Cyenoch/mygoui/commit/f1f07b3faa33ebd437c96d6b519ffa1c8d488643))
- **deps:** Upgrade mygostack to v0.5.0 ([893b9e6](https://github.com/Cyenoch/mygoui/commit/893b9e652d45d0d853625a58e558dd5320aed56e))

## [v0.5.11](https://github.com/Cyenoch/mygoui/compare/v0.5.10...v0.5.11) — 2026-12-15


### Bug Fixes

- **calendar,gallery:** Preserve calendar preferred widths and widen clipped table columns ([89c04b2](https://github.com/Cyenoch/mygoui/commit/89c04b281f376505019fab62dcbe07784b7dbe99))
- **gallery:** Prevent calendar sidebar and table action clipping ([0773288](https://github.com/Cyenoch/mygoui/commit/07732886c875ef92e5b0b21369cfe3ebc6a82a90))


### Performance

- **gallery:** Add layered throttle and debounce to Draw to Match ([79e8660](https://github.com/Cyenoch/mygoui/commit/79e866011d8ab13cd4b7c25cb37abca5ce127a0e))

## [v0.5.10](https://github.com/Cyenoch/mygoui/compare/v0.5.9...v0.5.10) — 2026-12-15


### Features

- **icons:** Add 538k-icon neural Draw to Match, bilingual search and a compact matcher ([c55f19b](https://github.com/Cyenoch/mygoui/commit/c55f19bbe49c4712f0ffa6ff924505474afab8bf))


### Bug Fixes

- **icons:** Refresh rotated indexes, tolerate cache failures and preserve category counts ([97c7255](https://github.com/Cyenoch/mygoui/commit/97c72554f58a8f60ee180c2db71fd5155dab25c8))

## [v0.5.9](https://github.com/Cyenoch/mygoui/compare/v0.5.8...v0.5.9) — 2026-12-15


### Features

- **gallery:** Add checkerboard icon contrast plates and expand to 22 blocks & 12 screens ([243f782](https://github.com/Cyenoch/mygoui/commit/243f78260b319f834bf7713e2dda3f9e1289e22f))
- **gallery:** Add shared workspace kit, polish 14 blocks & 6 screens, add Kanban DnD, iPhone 18 PM frame, and MyGo UI brand ([23b924c](https://github.com/Cyenoch/mygoui/commit/23b924c6b55d1a2f93fd5d6334982ef50fa1745a))


### Bug Fixes

- **kit:** Eliminate root layout shifts, add Scaffold spring collapse, Select.OnChange, ScrollArea.FadeColorFunc, and flush CommandPalette headers ([b1b3f64](https://github.com/Cyenoch/mygoui/commit/b1b3f64510e5dd15c8066f9aae25109a81b412c2))


### Documentation

- **release:** Overhaul README with MyGo UI showcase, fix NumberInput/Steps layout, add git-cliff changelog, bump v0.5.9 ([9d28d0b](https://github.com/Cyenoch/mygoui/commit/9d28d0be8351e39aa4bb696ebd631c391971efb0))

## [v0.5.8](https://github.com/Cyenoch/mygoui/compare/v0.5.7...v0.5.8) — 2026-12-15


### Features

- Keep shape worker URLs alive until first reply and preserve icon indices ([4e5d7a8](https://github.com/Cyenoch/mygoui/commit/4e5d7a8217de8e530aae43efb92869e44e3be228))
- Fade overflowing icon browser edges with theme-aware GPU gradients ([b980852](https://github.com/Cyenoch/mygoui/commit/b980852474c1f9c7d27e4241a1d878a959cb234d))
- Stream collection-wide shape matches from native and browser workers for v0.5.8 ([b9133a3](https://github.com/Cyenoch/mygoui/commit/b9133a3f3e3ffd77ee321e96ee9c939955af21fe))

## [v0.5.7](https://github.com/Cyenoch/mygoui/compare/v0.5.6...v0.5.7) — 2026-12-15


### Features

- **gallery:** Export mixed icon bags and index filtered Iconify shapes on demand ([9dba484](https://github.com/Cyenoch/mygoui/commit/9dba484e9b683479885f333b307d5f549ae2ef21))
- **gallery:** Browse and cache Iconify collections with safe SVG previews ([29fae91](https://github.com/Cyenoch/mygoui/commit/29fae91fe0879384c90dd427329b194973c70d23))


### Bug Fixes

- **gallery:** Stream icon exports, fit compact actions and throttle shape progress ([475fe72](https://github.com/Cyenoch/mygoui/commit/475fe72ebafc1ff8cf74b8b992acdcb98e553ca6))
- **gallery:** Validate Iconify transforms and settle IndexedDB callbacks once ([d5e20e4](https://github.com/Cyenoch/mygoui/commit/d5e20e42fddcb649b587629735e2b9dc01848c5b))


### Documentation

- Update mygo-perf-and-responsive skill with v0.5.4-v0.5.6 WASM and UI test lessons ([75aafe3](https://github.com/Cyenoch/mygoui/commit/75aafe338c5c1dc2d29af543f11fa7ed3400b5f4))

## [v0.5.6](https://github.com/Cyenoch/mygoui/compare/v0.5.5...v0.5.6) — 2026-12-14


### Features

- Add sketch matching, visual neighbors and bilingual fzf search to Icons Studio ([eee0a0e](https://github.com/Cyenoch/mygoui/commit/eee0a0e336fe7aecf08d050c745031f96fe42155))
- Build a responsive Lucide studio with virtual browsing, deep links and icon exports ([e1da6bc](https://github.com/Cyenoch/mygoui/commit/e1da6bcb3e1d7c445b60ea4433a490d812f90044))


### Bug Fixes

- Wait for shape indexing in gallery tests, center brush width and disambiguate 移动端 ([c96b402](https://github.com/Cyenoch/mygoui/commit/c96b4020c17584c713c35318af7d7f2b0becf2df))
- Fix icon picker opacity, preview contrast, long labels and Web download lifetime ([328eab1](https://github.com/Cyenoch/mygoui/commit/328eab1d02f6c1d23d1212dc68ad95953acdcb53))


### Refactor & Chore

- Wait deterministically for async ConfirmMorph and TreeTable lazy loads with synctest ([7d23484](https://github.com/Cyenoch/mygoui/commit/7d2348459b72aa206cae9811362bfa33ad0bd0e4))

## [v0.5.5](https://github.com/Cyenoch/mygoui/compare/v0.5.4...v0.5.5) — 2026-12-14


### Features

- Restore the web retry overlay when the gallery exits after startup ([83ff38a](https://github.com/Cyenoch/mygoui/commit/83ff38ab326aaac1e5ffda5bcf0ad89b277bc94f))
- Load the web Lucide catalog on demand and stream gallery startup progress for v0.5.5 ([f3d66c5](https://github.com/Cyenoch/mygoui/commit/f3d66c5b312dbd56bf99f7bda349d878c38cdb0d))

## [v0.5.4](https://github.com/Cyenoch/mygoui/compare/v0.5.3...v0.5.4) — 2026-12-14


### Features

- Render ScrollArea edge fades with GPU gradients and transparent layer effects ([6a7f00d](https://github.com/Cyenoch/mygoui/commit/6a7f00dcfecffe7b9e06415d95445b9ea4994ec3))


### Bug Fixes

- Clamp scroll fades on resize, follow scoped themes and drop idle effect layers ([aa0f007](https://github.com/Cyenoch/mygoui/commit/aa0f00714b833f6a95ebc18be82be767287b7aa2))


### Performance

- Share component styles and row snapshots, make deep TreeTables stack-safe, and prepare v0.5.4 ([9d57e29](https://github.com/Cyenoch/mygoui/commit/9d57e29e872c64ad2866bed69ea19e8286e17613))
- Sample CodeBlock highlight in row padding and document MyGo performance practices ([e433c51](https://github.com/Cyenoch/mygoui/commit/e433c51442ca802d241f9115e3e98a15c0bc2fc9))

## [v0.5.3](https://github.com/Cyenoch/mygoui/compare/v0.5.2...v0.5.3) — 2026-12-14


### Bug Fixes

- Rebuild inspector panes safely on resize and align mobile dialogs, navigation and code rows ([ec36e5c](https://github.com/Cyenoch/mygoui/commit/ec36e5c1992596dfb8c8cf0628316274956a60ab))
- Improve mobile gallery scrolling, responsive previews and browser history for 0.5.3 ([177e142](https://github.com/Cyenoch/mygoui/commit/177e142bed8991b2d974205cd4c3554a43550d89))


### Refactor & Chore

- **gallery:** Scroll off-viewport controls into view before clicking on Win/Linux ([957a398](https://github.com/Cyenoch/mygoui/commit/957a3986ea285f5e83d14457502bbe73de655d66))

## [v0.5.2](https://github.com/Cyenoch/mygoui/compare/v0.5.1...v0.5.2) — 2026-12-14


### Features

- **kit,gallery:** Complete uiarc-grade docs, text motion primitives, ColabPool fixes, and v0.5.2 prep ([e0718cb](https://github.com/Cyenoch/mygoui/commit/e0718cbfa20e558a3ffbfda99a31cdf6c84473e8))
- **gallery:** Add Screens catalog with 6 full desktop application views ([cf71a83](https://github.com/Cyenoch/mygoui/commit/cf71a835672187882aea64ac0f08da6d9949de5c))
- **gallery:** Upgrade Blocks catalog with 14 interactive Web & Desktop blocks ([953e189](https://github.com/Cyenoch/mygoui/commit/953e189a4004102941642485e2cc66de9ec8e30b))


### Bug Fixes

- **docs,motion:** Resolve Neon R1 API doc inaccuracies and P2 motion edge cases ([0245022](https://github.com/Cyenoch/mygoui/commit/0245022cd5a266651fd90047ec0c7b18455cbf64))
- **gallery:** Resolve Neon R1 review P1 defects and P2 polish across Screens ([ef05ebe](https://github.com/Cyenoch/mygoui/commit/ef05ebe157d94566c12ee2e49a628b2bcded6107))
- **gallery:** Resolve Neon R1 review P1 bugs, layout polish, and P2 closures ([aeebf16](https://github.com/Cyenoch/mygoui/commit/aeebf16c80df0c8b850ccc7480995cb3507c1851))


### Refactor & Chore

- Verify Sidebar Neutral vs Violet zero-pixel parity ([f8ae0c9](https://github.com/Cyenoch/mygoui/commit/f8ae0c911bf22629b197e0f42591bc6e1629c9a7))
- Distinguish true Violet hue from Windows ClearType magenta fringes ([f211baf](https://github.com/Cyenoch/mygoui/commit/f211bafbaaca7071a7b85928558b13cdbd36bee4))

## [v0.5.1](https://github.com/Cyenoch/mygoui/compare/v0.5.0...v0.5.1) — 2026-12-14


### Bug Fixes

- Unify ContextMenu focus background without TextColor override ([4d36a8b](https://github.com/Cyenoch/mygoui/commit/4d36a8b59d43e81dadfdd2f328fea66947e42924))
- Resolve R1 review ContextMenu Windows focus, Drawer sidebar refs, and cleanup ([eade385](https://github.com/Cyenoch/mygoui/commit/eade385fb2fc16219e46a32c1e8c31ef0359d499))
- **gallery,chrome,ci:** Polish v0.5.1 UX, embedded TitleBar/Scaffold insets, cross-platform tests, and README screenshots ([d52c328](https://github.com/Cyenoch/mygoui/commit/d52c3283ac65f2ae7a10c3a06c23e2ab64d4677a))

## [v0.5.0](https://github.com/Cyenoch/mygoui/compare/v0.4.2...v0.5.0) — 2026-12-14


### Features

- **m5b:** Add 8 P2 social/media/motion components and 6 core charts, wire 110 Gallery pages, bump v0.5.0 ([f26c1b2](https://github.com/Cyenoch/mygoui/commit/f26c1b231391e3e333a4b30d65321a7a7639a9b3))
- **m5a:** Add 14 P1 interaction, form, and developer viewer components and wire Gallery ([16db3b3](https://github.com/Cyenoch/mygoui/commit/16db3b301f843323d4f12c15b34588843f226893))
- **m4b:** Rebuild Gallery as uiarc-aligned 3-column docs site with native TitleBar ([dd881e7](https://github.com/Cyenoch/mygoui/commit/dd881e7de00e4d9de07e0ef9e52bc5f1a48419a0))
- **m4a:** Restore native custom titlebar, desktop chrome, flyout, scrollarea, and codeblock ([8a18e74](https://github.com/Cyenoch/mygoui/commit/8a18e7412f5da5060ec8623d0f52afcb2f263568))
- **m3b:** Rebuild display, feedback, navigation, calendar, color, files, and blocks to align with uiarc ([6ea6b2c](https://github.com/Cyenoch/mygoui/commit/6ea6b2c1743588d37b9856073d032b22bee4e70d))
- **m3a:** Rebuild ToastStack deck, overlays, menus, and CommandPalette to align with uiarc ([9d2347c](https://github.com/Cyenoch/mygoui/commit/9d2347c184ac2867639a33dbacd6537ccf74552f))
- **m2:** Rebuild tables, tree table, collections, reorderable list, and filter toolbar to match uiarc ([665e0ce](https://github.com/Cyenoch/mygoui/commit/665e0ce74c819abf7c9e9411929b3f5c91eba0fb))
- **inputs,pickers,numeric,form:** Rebuild M1b controls to 100% match uiarc ([27a417c](https://github.com/Cyenoch/mygoui/commit/27a417cfdb73bd6fba425195fb96e43341dbbdee))
- **controls,checks,choices:** Align M1a basic controls and choices with uiarc ([7f206e9](https://github.com/Cyenoch/mygoui/commit/7f206e9afe683cefc832cf3508a56210da4291ff))


### Bug Fixes

- **m5b:** Resolve all R1 review findings, add Carousel ScrollFade, and harden chart/motion boundaries ([8d4f6f8](https://github.com/Cyenoch/mygoui/commit/8d4f6f882f9f1d21a6baceacae7c679796d18081))
- **m5a:** Resolve all 12 R1 review defects, deduplicate viewers, and harden tests ([6335880](https://github.com/Cyenoch/mygoui/commit/63358805b6505bbb7e32cccc3c140b97d6bc3179))
- **m4b:** Resolve R1 inspector, sidebar filter, narrow toggle, block jump, race, and control reuse findings ([5afb391](https://github.com/Cyenoch/mygoui/commit/5afb391e0374ac6631dff7db3562d760a0730731))
- **m4a:** Resolve R1 P0/P1 chrome, alignment, vibrancy, flyout, and sidebar issues ([cae5ac0](https://github.com/Cyenoch/mygoui/commit/cae5ac0a68a54b727534e9c7f4a7a6e34f4d05c1))
- **m3b:** Resolve R1 review findings across display, calendar, files, nav, and feedback ([c1586ea](https://github.com/Cyenoch/mygoui/commit/c1586eabaee52baa04e1bed7259afca35f19d473))
- **m3a:** Keep ContextMenu highlight contrast high without highlighting disabled rows ([fb9c6e7](https://github.com/Cyenoch/mygoui/commit/fb9c6e7bcb353e6b557c049643a565aba7fe75b4))
- **m3a:** Address R1 P0/P1/P2 findings across ToastStack, overlays, menus, and CommandPalette ([eba680c](https://github.com/Cyenoch/mygoui/commit/eba680cfdc63123a0d2e9f2422fe60db91bb59ce))
- **m2:** Resolve R1 P0/P1/P2 findings, deduplicate helpers, and align tree guides ([4770158](https://github.com/Cyenoch/mygoui/commit/4770158c25864835c9acbdf7dee7e246fd282f24))
- **m1b:** Address R1 combobox, taginput, readonly, slider ticks, and form stack findings ([f1ce89f](https://github.com/Cyenoch/mygoui/commit/f1ce89fab217688b29abd7f603df9c3ed470501d))
- **controls,checks,choices:** Resolve M1a R1 review findings ([e99d8c9](https://github.com/Cyenoch/mygoui/commit/e99d8c9f968bb3192be540a84ff7baf2d74227c0))
- **tokens,provider:** Fix ThemeScope deferred lookup, ref isolation, Oklab AccentBorder, and cleanup ([ec7599f](https://github.com/Cyenoch/mygoui/commit/ec7599f92bd6d0919839073e7682fc05195e6140))


### Refactor & Chore

- **m1b:** Deduplicate pickers/numeric helpers and polish spring micro-interactions ([5568a9a](https://github.com/Cyenoch/mygoui/commit/5568a9a03d76d84a65ebdf7fde63fffb11f8e64c))
- **tokens:** Upgrade mygo to beta.13 and rebuild uiarc foundation tokens ([ef59075](https://github.com/Cyenoch/mygoui/commit/ef59075b1013e948e9014f3165cb022aa9e94d80))

## [v0.4.2](https://github.com/Cyenoch/mygoui/compare/v0.4.1...v0.4.2) — 2026-12-14


### Bug Fixes

- **layout,overlay:** Improve narrow CJK bar/banner wrapping and add modal regression tests (v0.4.2) ([6b298bc](https://github.com/Cyenoch/mygoui/commit/6b298bc862ecb5209d3cfb556649b06d3fe24bdb))

## [v0.4.1](https://github.com/Cyenoch/mygoui/compare/v0.4.0...v0.4.1) — 2026-12-13


### Bug Fixes

- **tokens:** Initialize semantic colors on base light and dark tokens ([3e164c6](https://github.com/Cyenoch/mygoui/commit/3e164c6b3e5e4b81d1607c9981471dc3d67ae943))
- **release:** Set GH_REPO for pre-checkout gh checks and tighten tag regex ([b19dd0e](https://github.com/Cyenoch/mygoui/commit/b19dd0ef419cafb640406192c44cc3340ed040e8))


### Refactor & Chore

- Restore release packaging config and workflow for gallery ([f287c2c](https://github.com/Cyenoch/mygoui/commit/f287c2c993202c08fc1e34cd5d4d4a5928388ff6))

## [v0.4.0](https://github.com/Cyenoch/mygoui/compare/v0.3.1...v0.4.0) — 2026-12-13


### Features

- Build a native and WebAssembly gallery with live kit demos and Pages deployment ([32fa70e](https://github.com/Cyenoch/mygoui/commit/32fa70e573c5e8ae376f82e4414641efd60ffeaa))
- Compose dashboard, settings, master-detail and confirmation blocks ([5696f88](https://github.com/Cyenoch/mygoui/commit/5696f88d8c000bcb40cf8e9594b68e4aa268b507))
- Add native desktop layouts, back gestures and rebindable shortcuts ([4e5b193](https://github.com/Cyenoch/mygoui/commit/4e5b193b70a841e6e7a546d505a5bb561a394dc7))
- Add native data tables with stable sorting, filtering and empty states ([7bbba4c](https://github.com/Cyenoch/mygoui/commit/7bbba4cda5ea07269ce5d101762184cbe6c8755d))
- Add native virtual lists and trees with shared row styling ([425bfc3](https://github.com/Cyenoch/mygoui/commit/425bfc3d675856b267f50e545acdf570446fa786))
- Add native command palette groups and a desktop file dropzone ([2ff53c2](https://github.com/Cyenoch/mygoui/commit/2ff53c244729f722e1ce976659aaddc9fc99b4c4))
- Add native dropdown and context menus, split actions and menu bindings ([55be455](https://github.com/Cyenoch/mygoui/commit/55be455388d8a84e87d8edf58194d1510ef9b129))
- Add native modal and anchored overlay components ([da35459](https://github.com/Cyenoch/mygoui/commit/da354596b8b58fc7872eec4e71ca1293aead5f33))
- Add a native toast stack and clipboard-confirmed copy feedback ([4100b45](https://github.com/Cyenoch/mygoui/commit/4100b4576425c530cf70befeddaa87e3880b5623))
- Add native disclosures, breadcrumbs and bounded pagination ([0a51f53](https://github.com/Cyenoch/mygoui/commit/0a51f53b958e74598ae9b585895942175ec27488))
- Add accessible notices, empty state and loading indicators ([e6e81f3](https://github.com/Cyenoch/mygoui/commit/e6e81f31e43857dd4a4bb7c4e0894a77a3fd3d66))
- Add surfaces, cards, badges, tags and native display helpers ([4f08db7](https://github.com/Cyenoch/mygoui/commit/4f08db783b8670b89729a9e97c0b4dc3859da99b))
- Add cancellable field validation and snapshot-bound form submission ([76fec40](https://github.com/Cyenoch/mygoui/commit/76fec4055a4ee77213c99296ce5f62ee1bc31342))
- Add view-scoped debounce and retryable MyGo async resources ([2c8b83f](https://github.com/Cyenoch/mygoui/commit/2c8b83f6decdedb23f3b7978de1ed720fedc4f53))
- Add native form layout and synchronous field validation ([368740f](https://github.com/Cyenoch/mygoui/commit/368740f2544d307d0e9d773d940e111021fded39))
- Add native calendars, date and time pickers and color controls ([aa18410](https://github.com/Cyenoch/mygoui/commit/aa18410c3ab54192df6d042b3fbed3a5508c0c6e))
- Add native select menus, combobox, autocomplete and tag input ([3265a4d](https://github.com/Cyenoch/mygoui/commit/3265a4d5651646b036dad04633652086f10e7d76))
- Add native numeric inputs, scrubbing, sliders and rating ([d64c76b](https://github.com/Cyenoch/mygoui/commit/d64c76b26139a1c4a69c88268ef156af550c5658))
- Add retained text, search, password and multiline inputs ([2780424](https://github.com/Cyenoch/mygoui/commit/2780424be112892aa33840e2362ab09d486cf03a))
- Add native selection controls and keyboard-accessible tab navigation ([697d45f](https://github.com/Cyenoch/mygoui/commit/697d45f0a8595b0c4c2887170fef7a5cc01baddb))
- [**breaking**] Replace legacy kit with native MyGo theme, motion and overridable controls ([8397bb0](https://github.com/Cyenoch/mygoui/commit/8397bb0c1f1c2fc4f857505448378f2da4fbf78e))
- Adopt MyGo 0.10 DiffViewer and PopoverMenu features ([ff49eaa](https://github.com/Cyenoch/mygoui/commit/ff49eaa95315d40ee6d27144e4c64ea3277ab94e))


### Bug Fixes

- Keep gallery controls visible on narrow screens and align inline demos ([91390a7](https://github.com/Cyenoch/mygoui/commit/91390a79c238b92f0f2ef6a242b7248607400f1a))
- Preserve file drag highlight over resting border overrides ([5f8bdf1](https://github.com/Cyenoch/mygoui/commit/5f8bdf1e1874929e6a70d16bb7809bbeea075b6b))
- Center empty state content without stretching the text column ([27c209a](https://github.com/Cyenoch/mygoui/commit/27c209a341178c423326fe677df74dcac48f5cf8))
- Keep async form requests independent of loading boundaries ([0edb249](https://github.com/Cyenoch/mygoui/commit/0edb24986099234e50b70817997aab9a11edefaf))
- Center password reveal across input sizes and share toggle icons ([1ca5bf7](https://github.com/Cyenoch/mygoui/commit/1ca5bf7ce84d1c750e57ac5e3a8cef58a2250cca))
- Preserve choice sizing and checked styles across theme and slot overrides ([10d7adf](https://github.com/Cyenoch/mygoui/commit/10d7adfaa9b349319e9a5d47695dc232d635b211))
- Expose theme toggle state and isolate theme preference changes ([7a1e4a4](https://github.com/Cyenoch/mygoui/commit/7a1e4a41f60c937f8036eb9d2359b334fe9432dd))
- **scroll:** Scope ScrollShadow edges, guard RTL scroll offset, and sync docs for MyGo 1.0 ([2dab1db](https://github.com/Cyenoch/mygoui/commit/2dab1db706c14aa242e4b3ec804b0c6d64a442b6))
- **ci:** Tidy go.sum, capture context in carousel, and clean up gallery testers ([86d8e0b](https://github.com/Cyenoch/mygoui/commit/86d8e0bbddcff3c3ff74e89163f618b285e8e1df))


### Documentation

- Record the per-Tester text system under MyGo 0.10 ([d242e19](https://github.com/Cyenoch/mygoui/commit/d242e19c3fe06c14057ba1147c7c250188b252d0))


### Refactor & Chore

- Upgrade MyGo to v1.0.0-beta.12 and adopt reactive/vet fixes ([971f7f8](https://github.com/Cyenoch/mygoui/commit/971f7f8078bbe8342fab2f68675a9bc3dae7d2ad))
- Migrate mygoui to MyGo v1.0.0-beta.2 ([c5e1102](https://github.com/Cyenoch/mygoui/commit/c5e1102847304da976797b671938076a61baa116))
- **navigation:** Handle Windows reachable disabled menu items under MyGo 0.11 ([6b8552b](https://github.com/Cyenoch/mygoui/commit/6b8552b9c114ae9150925932a3bc32e6097b8678))
- **gallery:** Run page Testers in parallel under MyGo 0.11.1 ([29812c8](https://github.com/Cyenoch/mygoui/commit/29812c86defa7cde53485fdf382a4398423f52d8))
- Upgrade MyGo to v0.11.1 ([b66f4da](https://github.com/Cyenoch/mygoui/commit/b66f4da4409b013bd10a4db9cf3b1936d801285a))
- Use mygoicons v0.4.0 ([26b42fb](https://github.com/Cyenoch/mygoui/commit/26b42fb83ee1553334ba49e1cd0dc7da5c4eec9d))
- Restore the 180s test timeout ([afe5195](https://github.com/Cyenoch/mygoui/commit/afe519510fed3e1ae3086633bce44841059d11ca))
- **gallery:** Route every page through one Tester per width ([5c4aab4](https://github.com/Cyenoch/mygoui/commit/5c4aab4bd73db94476cada316fc3fa7c2ec3c0ae))
- **gallery:** Visit every page in one Tester per mode ([98601cc](https://github.com/Cyenoch/mygoui/commit/98601cccf733a208cd5313e793a4cff4b1dbca14))
- Allow the gallery suite 600s ([6a00138](https://github.com/Cyenoch/mygoui/commit/6a001387eefb202987900a2d6cfcf52dc9778237))
- Prune tests that guard no behavior ([3cdca9b](https://github.com/Cyenoch/mygoui/commit/3cdca9b8b18c6c87a9fc77b02414e292c9da9d8b))
- Upgrade to MyGo 0.10.0 ([21bc1b1](https://github.com/Cyenoch/mygoui/commit/21bc1b170f61c9fb26e9c48cf599b265a51160da))
- **deps:** Bump actions/setup-node from 6.5.0 to 7.1.0 (#4) ([f668376](https://github.com/Cyenoch/mygoui/commit/f668376f84266a6e771597836e6d3bf22a34a7b1))
- **deps:** Bump actions/checkout from 5.1.0 to 7.0.1 (#2) ([378011f](https://github.com/Cyenoch/mygoui/commit/378011fcb69f8b13baf588b3c81847d55a98c99c))
- **deps:** Bump actions/setup-go from 6.5.0 to 7.0.0 (#1) ([f33e05d](https://github.com/Cyenoch/mygoui/commit/f33e05d7e3842dae6f2b878321d65777c2adf810))

## [v0.3.1](https://github.com/Cyenoch/mygoui/compare/v0.3.0...v0.3.1) — 2026-11-14


### Features

- **gallery:** Browse and copy Lucide icons, give navigation groups an icon ([af731ff](https://github.com/Cyenoch/mygoui/commit/af731ffedf79e9d3d34686d16fc22077b499680a))


### Bug Fixes

- **gallery:** Scroll sideways with a finger, open navigation on the current page ([474f1bf](https://github.com/Cyenoch/mygoui/commit/474f1bfc1c7cbc5505a4d252f583977247f15629))
- **gallery:** Scroll with a finger in a phone's browser ([34019a8](https://github.com/Cyenoch/mygoui/commit/34019a855d1f5ce1cbca969cbf8583a9d224f383))


### Documentation

- Rewrap a changelog line ([9baf9b8](https://github.com/Cyenoch/mygoui/commit/9baf9b86541d675d9bac6dbfc4979a1d81eb2f10))
- Rewrite the README around what the library delivers ([fbd6f2d](https://github.com/Cyenoch/mygoui/commit/fbd6f2dd87f29f7d5b236031b70f74cece6a6302))


### Refactor & Chore

- Release 0.3.1 ([5ec1792](https://github.com/Cyenoch/mygoui/commit/5ec179203c28b440129b26dc3a3114e4a27179f7))

## [v0.3.0](https://github.com/Cyenoch/mygoui/compare/v0.2.0...v0.3.0) — 2026-11-13


### Features

- A complete native UI solution: theme, layout, effects, behavior reference, skills ([872701d](https://github.com/Cyenoch/mygoui/commit/872701de97fbb457f59fdbadd0ff53b5fb0ad4ca))


### Refactor & Chore

- Release 0.3.0 ([7c33cfd](https://github.com/Cyenoch/mygoui/commit/7c33cfd783271dedf8d39ac3e8e70b0a7cdf06fa))

## [v0.2.0](https://github.com/Cyenoch/mygoui/compare/v0.1.0...v0.2.0) — 2026-11-13


### Features

- Workspace components, one loading state and state motion ([c73e36e](https://github.com/Cyenoch/mygoui/commit/c73e36e7e29ad01e9b4e0cf9242275762574bbc4))


### Bug Fixes

- Keep state motion and loading height the same on every platform ([a28585a](https://github.com/Cyenoch/mygoui/commit/a28585a26b550a944647d66d3bb3f4aa6bbea9c8))


### Refactor & Chore

- Release 0.2.0 ([85a177c](https://github.com/Cyenoch/mygoui/commit/85a177cfd759670c098e49394be6c9c7845b0092))

## [v0.1.0](https://github.com/Cyenoch/mygoui/releases/tag/v0.1.0) — 2026-11-13


### Features

- **gallery:** Document-style component pages and a landing page ([76c895d](https://github.com/Cyenoch/mygoui/commit/76c895d865f555baaa789ef0c78dcf2761141fc8))
- Absorb sixteen Lobe MyGo components and cut chart frame cost ([0455c4d](https://github.com/Cyenoch/mygoui/commit/0455c4d91da36ab61a4c88754eccd366b7f04409))
- Coss component motion and cross-platform test fixes ([a4bc33b](https://github.com/Cyenoch/mygoui/commit/a4bc33bdf2474927688615f0ae6109b82290abb2))
- Coss fidelity, refreshed gallery and optional flyout popups ([d8f83f7](https://github.com/Cyenoch/mygoui/commit/d8f83f722184659fc1497ac7a66cf83d6438ff90))
- Add native Bklit-inspired chart components ([ea8a4b2](https://github.com/Cyenoch/mygoui/commit/ea8a4b20170b988a1903f991e248399801425a37))
- Share agent workflows across Claude Code and Codex ([04eeeaa](https://github.com/Cyenoch/mygoui/commit/04eeeaaddbf83005b7fc453a1c0923e6d2c9be87))
- Adopt Impeccable and OpenSpec workflows ([6dd9502](https://github.com/Cyenoch/mygoui/commit/6dd9502a1b660716256c980fa99e117f073522f8))
- Adopt MyGo 0.7.1 and refine native coss components ([215767b](https://github.com/Cyenoch/mygoui/commit/215767b33535ac4819888cdc38cb5a0a92e5c461))
- Rebuild as native coss ui component library ([a8cd38e](https://github.com/Cyenoch/mygoui/commit/a8cd38e99fa564e4b162620d6313085e5476de3a))
- Align component chrome, motion and hot paths with HeroUI ([7443d88](https://github.com/Cyenoch/mygoui/commit/7443d88eafff404caea3997d966cd199d5922efc))
- **overlay:** Restore toast motion and animate popup surfaces ([e6a1470](https://github.com/Cyenoch/mygoui/commit/e6a14704403c3d14b7d0195f42a5e08caa706c2c))
- **theme:** Inject host palettes and add ColorInfo ([4cc9517](https://github.com/Cyenoch/mygoui/commit/4cc9517a7f457651a82b3455717aeeca708d9dea))
- Rebuild as native HeroUI component library with docs gallery ([46bd14f](https://github.com/Cyenoch/mygoui/commit/46bd14f103680c3aba499e0d994d1074c97b027c))
- Add CI workflow skills and lockfile ([61986a2](https://github.com/Cyenoch/mygoui/commit/61986a21464ee3d29f7cd7205541e05ed83bc406))


### Bug Fixes

- **gallery:** Leave the browser its own shortcuts on the web ([0cbe931](https://github.com/Cyenoch/mygoui/commit/0cbe931cf3fd8200f3f1287ba714c34a07a1bb13))
- **overlay:** Keep the dialog enter motion in a browser ([f48e2c7](https://github.com/Cyenoch/mygoui/commit/f48e2c79d8b25fee966aeacc7ddf68e98a6b8752))
- **ci:** Avoid stalled Azure apt downloads ([674e53d](https://github.com/Cyenoch/mygoui/commit/674e53d1b666ad00f01b4804b9fb58698e558cfb))
- Increase race test timeout to 600 seconds in CI and Makefile ([3544386](https://github.com/Cyenoch/mygoui/commit/35443866f6625b5fe58ba015a4342a3ca2fff7fa))
- **gallery:** Size table examples to whole rows ([482d1c8](https://github.com/Cyenoch/mygoui/commit/482d1c86cfff0dc287d191b16bf9daf76a250e7d))
- **data:** Keep table row tints inside the rounded card ([793f106](https://github.com/Cyenoch/mygoui/commit/793f106fd80a9ae85795e083cee8f1e4b3e393b1))
- Finish bottom sheet and toast motion edge cases ([ebe9a85](https://github.com/Cyenoch/mygoui/commit/ebe9a853eca06727ec3e03faa371a7e1fc00c8ef))
- **overlay:** Name toast status controls from their messages ([78190e8](https://github.com/Cyenoch/mygoui/commit/78190e8d67b5769481a2ab6d2280448a7d4df112))
- Fix Linux font fixtures and use patched Go in CI ([9109660](https://github.com/Cyenoch/mygoui/commit/9109660299a78b323019210c9c1945fe0db6aa48))


### Performance

- Cache filtered lists, virtualize long menus, drop panel clip masks; 0.1.0 ([521aaa8](https://github.com/Cyenoch/mygoui/commit/521aaa8e5354a1b5ae03d4395ce976d06ed31e0d))
- Cut per-frame costs found in a component review; shorten the race job ([d7bcf41](https://github.com/Cyenoch/mygoui/commit/d7bcf4159b3c63c1ebb850be4c5a05fb785033c7))


### Documentation

- Clarify bottom sheet dismissal routes ([eea10ac](https://github.com/Cyenoch/mygoui/commit/eea10ac2feb7aba26d875da178c060894b029503))
- Update overlay motion validation evidence ([95e3139](https://github.com/Cyenoch/mygoui/commit/95e31399c8df4fdba5e39c961f5e9f35be64d76a))


### Refactor & Chore

- **openspec:** Scaffold absorb-lobe-components change ([7855b5b](https://github.com/Cyenoch/mygoui/commit/7855b5bb8c9a6768dbea9906763e056343635b28))
- Read token palettes after the gallery publishes its preferences ([35e0540](https://github.com/Cyenoch/mygoui/commit/35e05404e655262be0a7130e9d36d216053e0465))
- Give the serial race job a 900 s package budget ([cc013e3](https://github.com/Cyenoch/mygoui/commit/cc013e3cb241e11b9abc6f1f09d7c03e3ac23cdb))
- Avoid redundant raster work and serialize race packages ([cfb0515](https://github.com/Cyenoch/mygoui/commit/cfb0515d8bb9b4def8434ac08599f0a3828d71c0))
- Distinguish overlay motion markers from ClearType fringes ([4502b4e](https://github.com/Cyenoch/mygoui/commit/4502b4eb2d889d87c384474f894e039237204677))
- Prune duplicate and low-value coverage ([8d1d2a3](https://github.com/Cyenoch/mygoui/commit/8d1d2a336da159998edbedf2d12bd505b5f8cebe))
- Measure button label spans from the face, not bright pixels ([8242387](https://github.com/Cyenoch/mygoui/commit/824238757fba23dafd90bae40c893e717f30385e))
- Simplify gallery and speed up CI validation ([088926b](https://github.com/Cyenoch/mygoui/commit/088926bcf01528706a35e7065bad7c83ca0f6d75))
- Initialize native MyGo component library ([6304540](https://github.com/Cyenoch/mygoui/commit/63045404b8c19d8c2463bc7e7589a579e2ab6491))


