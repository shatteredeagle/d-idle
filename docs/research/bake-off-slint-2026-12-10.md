# UI bake-off: the Slint entry (2026-12-10)

> status: bake-off entry for the owner's toolkit choice (natively drawn app window, Mac first). Siblings: the Flutter and Gio entries. Background: docs/research/ui-toolkit-landscape-2026-12-10.md (Slint scored 73, strict-identity winner), docs/research/standalone-native-ui-plan-2026-12-10.md, docs/research/ui-side-by-side-2026-12-10.md (same fixture). Card TASK-48400.

## The pictures

1280x800, Slint 1.19.1 software renderer, headless, no display and no GPU:

- `data/bake-slint/slint-live.png`: Live. Hero card (crest with level medallion, name, class, area, life, mana and XP bars, kills, gold, stash, XP per hour), "right now" card with goal and queue, quest strip ("Den of Evil is ready" + Start, and the info row "Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)"), orders strip, activity log of 6 lines.
- `data/bake-slint/slint-vault.png`: Vault. Tabs, search, capacity meter, Identify/Sell/Tidy, a virtualised `ListView` grid of 2000 items (8 per row, scrolled to row 93), rarity colours, ETH and "?" badges. The tooltip is a **real hover**: a pointer-move event dispatched into the window, the cell's `TouchArea` reports `has-hover`, the cell lights up and the tooltip opens beside it (rare name, base, requirement, "+2 to Fire Bolt (Sorceress Only)", "All Resistances +12", magic-blue props, "Sells for 300 gold").
- `data/bake-slint/slint-quests.png`: Quest board. Six quests with ready/running/held/done chips and icons, step progress segments, Start on the ready row, a detail panel with the step checklist, the "between quests" switch, and the keyboard focus ring on "Start now".

Design: my own, not a copy of the web UI. Near-black stone with a little violet, one gold accent, a faint warm light from the top, cards with a hairline border, a soft drop shadow and a top-lit gradient, a single gothic ornament (a rule with a diamond). Type: **Cinzel** (display, small caps feel), **Fira Sans** (text), and **Fira Figures**, a Fira Sans copy with the tabular digits mapped in, for every number (columns of figures line up). Icons: 33 stroke icons drawn for this entry as SVG path strings. Contrast: body text at least 4.5:1 on every surface, control borders at least 3:1, quality colours 5.8:1 or better on the item cells (computed, WCAG formula).

Data: the same fixture JSON as the side-by-side spike (`/api/hero`, `/api/vault` from the uishots fixture viewer). Not in the fixture, so typed in: kills (137), XP 62% and the rates (the Gio mockup's numbers), the quest list and steps, the log lines, the tab counts. The fixture's item props are the same three lines everywhere, so two extra lines per magic-or-better item give the tooltip the line types the brief asks for. The brief's training text says "you are clvl 4" while the fixture hero is level 6; I kept both verbatim.

## Determinism and identity (V = verified on this run)

| check | result |
|---|---|
| each view rendered twice, Linux | byte-identical, all three (V) |
| Linux x86-64 vs lab Mac arm64, Live | **byte-identical**, same sha256 (V) |
| Linux vs Mac, Quest board | **byte-identical** (V) |
| Linux vs Mac, Vault | **not identical: 20 of 1,024,000 pixels differ by 1 level**, all on the top edge of the 30 px vector item icons (V) |
| real window (winit + software renderer) on a private Xvfb, real X pointer hovering the same cell | **0 pixels differ** from the headless PNG (V) |
| real window with FemtoVG (OpenGL) | same layout, glyphs and gradients rasterised differently (65% of pixels, mostly by small amounts) (V) |

So the uitk finding holds for text, rectangles, gradients, shadows and the small icons, but **not for every vector path**: Slint's software path rasteriser (zeno) gave 1-level differences on a few edge pixels of the larger icons between x86-64 and arm64 (U why: probably floating-point contraction or rounding in the rasteriser). For a strict cross-OS golden test: either draw icons from an icon font (text was identical everywhere) or pre-rendered images, or accept a tolerance of 1 level. The headless PNG equals the real software-rendered window, so goldens test what users see when the app uses the software renderer.

## Measurements

Full table: `data/bake-slint/results.tsv`. The headline numbers:

- **Time**: about 14 agent-minutes from the first command to three finished pictures (fonts 2, tokens/components/shell 5, Live 4, Vault 4, Quest board 3, plus 3 visual rounds); 25 more for measurements, the Mac, the window and this doc. Two build failures, both cheap (below).
- **Size of the code**: 1208 lines of `.slint` in 7 files, 383 lines of Rust in 3 files.
- **2000-item grid**: building the 2000-item model with tooltip lines 2 to 6 ms; first Vault frame (layout, only the visible rows instantiated, full software raster) 11 to 17 ms; a full-window repaint while scrolling 9.2 ms on the loaded Linux host, 3.0 ms on the M4.
- **Binary**: 15.3 MB headless (fonts are 2.7 MB of that), 26.4 MB with the window, FemtoVG and AccessKit; stripped release.
- **Cold start**: about 0.1 s from process start to PNG on Linux, 0.05 to 0.07 s on the Mac; the real window maps in 0.55 s (software) or 1.0 s (FemtoVG) on the loaded host; RSS 40 MB software, 192 MB FemtoVG on llvmpipe; idle CPU 0.
- **Iteration**: a `.slint` edit rebuilds in 15 s (release). Slint has a live preview (`slint-viewer --auto-reload` and the VS Code/LSP preview); not tried here (U), the bake-off used render-and-look.

## What was hard, what came free

Hard or awkward:
- A callback named `start` made `alignment: start` in the same component a compile error ("Callback must be called"): names in scope shadow enum values. Renamed to `start-clicked`.
- With `default-features = false`, `ListView` from std-widgets failed to link because its style embeds SVGs and nothing enabled `i-slint-core/image-decoders`; fixed by adding `i-slint-core` with that feature to `Cargo.toml`. A real build would keep Slint's default features.
- No OpenType feature switch on `Text` (no `tnum`), so tabular figures needed a baked font (`fonts/fontprep.py.txt`). Variable fonts: I instanced Cinzel to static weights rather than test how the software renderer handles `wght`.
- Virtualisation is only for `ListView`'s direct `for`; a grid is a list of rows. The grid's scroll bar comes from the std style (fluent-dark here), not my design.
- Tooltips: no built-in popup for a hovered list cell; the cell reports `has-hover` plus `absolute-position` up through a callback and the view places one tooltip (about 20 lines).
- One misstep of mine, not Slint's: the first window run inherited the desktop session's Wayland variable and opened on the worker's desktop instead of the private Xvfb (stopped after about 3 minutes; nothing captured from the desktop). Unset `WAYLAND_DISPLAY` and set `WINIT_UNIX_BACKEND=x11` for private-display runs.

Free and good:
- Rounded rectangles, borders, drop shadows with blur, linear and radial gradients, opacity, SVG-path icons with round caps: all in the CPU renderer, all crisp.
- Text shaping and kerning with bundled TTFs, word wrap and elide; `letter-spacing` for the small-caps labels.
- `states` / `animate` for hover transitions (120 ms on buttons), `has-hover`, `FocusScope`; layouts with stretch factors; globals as design tokens; pure functions in globals for quality colours and icons.
- A headless renderer that needs 20 lines of Rust and gives the same pixels as the real window.

## Accessibility

Every control here carries `accessible-role`, `accessible-label` and, where it applies, `accessible-item-selected`, `accessible-value` or `accessible-action-default` (buttons, tabs, chips, meters, item cells, quest rows). With the `accessibility` feature the winit backend exposes the tree through AccessKit (Windows UI Automation, macOS NSAccessibility, Linux AT-SPI). Not checked with a screen reader here (U). Keyboard: Tab focus works through `FocusScope`; the focus ring shown in the quest picture is drawn by the Button component (forced on for the still).

## How a Go core would talk to it

Slint has Rust, C++, JavaScript and Python bindings, no Go. So the UI is its own Rust process speaking the bot's versioned local JSON API, as the landscape doc proposes: `GET /api/hero`, `/api/vault`, `/api/quests` for snapshots, the SSE stream for changes, `POST /api/orders` for Start and the order buttons. `src/src/api.rs.txt` is the sketch (std only): a reader thread follows `/api/events`, parses each `data:` line and hands the new struct to the UI thread with `upgrade_in_event_loop(|ui| ui.set_hero(..))`, the one Slint rule for cross-thread updates. Callbacks from `.slint` (`start-quest(i)`) land in Rust closures that send the order. Lists are `VecModel`s, so an event updates one row (`set_row_data`) instead of rebuilding the grid.

## Licence

Slint 1.19.1 is `GPL-3.0-only OR LicenseRef-Slint-Royalty-free-2.0 OR LicenseRef-Slint-Software-3.0` (its Cargo.toml). d.idle is GPLv3, so the GPL option fits: a GPLv3 program may link a GPL-3.0-only library and the combination ships under GPLv3. The Royalty-free 2.0 option is also open for a desktop app, at the cost of an "About Slint" widget or an attribution badge. Fonts: Cinzel and Fira Sans under SIL OFL 1.1 (`data/bake-slint/fonts/OFL-*.txt`), which allows bundling with any program; Fira Figures is a modified Fira Sans and, under the OFL, carries the same licence (the Google Fonts copies declare no Reserved Font Name).

## How agent-friendly it was

Good. The `.slint` language is small and regular, the compiler's errors point at the right line with a useful message, and the generated Rust API is predictable (`set_vault_rows`, `on_start_quest`). The two failures above cost one build each. Less known to me than Flutter: which properties exist on which element (`stroke-line-cap` yes, `viewport-y` deprecated for `content-y`), how a `changed has-hover =>` handler and `absolute-position` combine, and which crate feature pulls what. No guessing needed for drawing: everything I wanted to draw had a property.

## Verdict (honest)

- **Looks**: the CPU renderer draws a polished dark UI with gradients, blurred shadows, crisp icons and well-shaped text; nothing in the pictures looks "software rendered".
- **Identical**: strict pixel identity across Linux and Mac held for two of three views; the third differs in 20 icon-edge pixels by 1 level. Grade A identity is reachable with icons as font glyphs or images; grade B (tolerance 1) is reached today.
- **Cost**: the slice took about 14 agent-minutes at fixed size with fixture data. Not done here and where the real cost sits: window resizing and the narrow layouts, text input, scrolling feel, the other twenty-odd pages, a real API client, Windows.
- **Risk**: the UI must be Rust (or C++, JS, Python), a second language next to the Go core; the grid's scroll bar and other std widgets bring their own style unless restyled.

## Reproduce

Scratch crate outside the repo: `Cargo.toml.txt`, `build.rs.txt`, `ui/*.slint.txt`, `src/*.rs.txt` under `data/bake-slint/src/` (drop the `.txt`), fonts per `fonts/fontprep.py.txt` into `fonts/`, the two fixture files into `data/`. Then `cargo build --release` and `didle-slint --view live|vault|quests --out X.png [--hover 807,450] [--focus] [--row N]`; `BENCH_SCROLL=1` prints the scroll timing; `--features window` plus `--window` opens the real window.
