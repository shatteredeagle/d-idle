# UI toolkit bake-off: the Gio entry (2026-12-10)

> status: one of three bake-off entries (Flutter, Slint, Gio) for the owner's native UI decision (natively drawn, identical within a tolerance, Mac first). Scratch build only: no repo code changed, `go.mod` untouched. Pictures and measurements below; V = verified on this run, U = not verified.

## The pictures (1280x800, scale 1, Linux headless, llvmpipe)

- `docs/research/data/bake-gio/live.png`: Live. Hero card (class medallion, name, class, clvl 4, area, life, mana and segmented XP bars, kills, gold, defense, damage), the quest strip (training info row "Sisters to the Slaughter opens at clvl 10 / you are clvl 4" and "Den of Evil is ready" with Start), the orders strip, a 6-line activity log, resistances and attributes.
- `docs/research/data/bake-gio/vault.png`: Vault. Category tabs with counts, Search, Tidy, Sell junk, Identify; a virtualised 2000-item grid (`layout.List` of rows, 334 rows, scrolled to rows 56 to 62 with a partial row at the top) with rarity colours, drawn item-kind icons and edge fades; the hovered rare amulet with its tooltip (rare-yellow name and base, "+2 to Static Field (Sorceress Only)", "All Resistances +11" in magic blue, "Sells for 300 gold").
- `docs/research/data/bake-gio/quest.png`: Quest board. Act tabs, six Act I quests with ready, running, held, done and locked chips, step progress (5-step bar for The Search for Cain), Start and Stop buttons, the Start button with keyboard focus (blue ring), a "Next up" detail panel (steps, route, readiness, full-width Start).

Source: `docs/research/data/bake-gio/src/` (`.go.txt` so the repo does not compile it; `ds-*` is the component library, `app-*` the views and the headless harness; `go.mod.txt` pins gioui.org v0.10.3, the version the plan's spike used).

## What was built

A small component library, package `ds` (1,293 lines, 7 files), on top of Gio's layout and paint ops; it does not use `gioui.org/widget/material`:

- Tokens (`Theme`): palette from `internal/watch/web/tokens.css` (stone, gold, state and item-quality colours) with a few new values (life, mana and XP highlight stops), a type scale in sp, a 4-point spacing scale, radii.
- Paint helpers: rounded fills and strokes, two-stop vertical and horizontal gradients, soft shadow, coloured glow, fading hairline.
- Text roles (title, heading, overline, body, muted, number, timestamp) so views never pick a size by hand.
- Components: Card (shadow, top-lit gradient, hairline, header with icon and trailing widget, optional accent bar), Button (primary gold, secondary, ghost; hover, press, keyboard focus ring), Chip, ProgressBar (lit fill, sheen, leading edge, ticks), Steps, TabBar (counts, underline glow, focus ring), Stat, Tooltip (frame with corner studs, centred coloured lines) with `PlaceTip` (an `op.Defer` overlay kept inside the window), Grid (virtualised, one pointer area mapped to a cell index, scrollbar, edge fades).
- 35 line icons drawn for this project as path strings on a 24 grid (navigation, stats, states, ten item kinds), parsed into `clip.Path`.

The views (1,298 lines, 6 files) read the fixture JSON the other entries use (`/api/hero`, `/api/vault`, the quests offer state from the `tools/uishots` fixture viewer), repeat the 140 vault items to 2000, and set the hero to clvl 4 as the slice asks (the fixture says 6).

Fonts, bundled with `go:embed`, all SIL Open Font License 1.1: Cinzel 600 and 700 (display; https://github.com/NDISCOVER/Cinzel), IBM Plex Sans 400, 500, 600 (text) and IBM Plex Mono 500 (timestamps) (https://github.com/IBM/plex). Static Latin subsets from fontsource (`cdn.jsdelivr.net/fontsource/fonts/<family>@latest/latin-<weight>-normal.ttf`), licence texts from the google/fonts repository. Plex Sans has the "Plex" reserved font name; the fontsource subset is a modified copy, which a shipping build should check against OFL section 3 (U). The TTFs are not committed here. Plex Sans figures are tabular by default (V: ten 1s, 0s and 4s measure the same width in the Gio shaper), which matters because Gio's label API has no OpenType feature switch.

## Measurements

| Thing | Value |
|---|---|
| Agent wall time | 19:29 first font download, 19:36 first three renders, 19:46 final pictures including the lab Mac run: about 17 minutes for the whole slice (V, file timestamps). The views were not timed separately: the library took most of it, then each view about 3 to 5 minutes of fixing from the pictures. Round trip edit, build (10 s), render (0.3 s), look at PNG. |
| Lines of Go, files | 2,591 lines in 13 files (library 1,293 in 7, views and harness 1,298 in 6) (V `wc -l`) |
| 2000-item grid, layout per frame | Linux p50 1.9 ms, p95 2.8 ms; lab Mac p50 1.5 ms, p95 2.1 ms (V, 200 frames, a different scroll row each frame) |
| 2000-item grid, draw plus readback | Linux llvmpipe p50 128 ms, p95 241 ms under load about 30 on 16 cores: software GL plus a 4 MB pixel readback, not a window frame. Lab Mac Metal p50 19 ms, p95 24 ms including readback (V). A real window frame without readback: U |
| Binary size, stripped | Linux amd64 9.7 MB, macOS arm64 7.9 MB, Windows amd64 8.5 MB (V) |
| Cold start (process start to PNG written) | Linux about 300 ms (llvmpipe, loaded box), lab Mac about 155 ms (V, 3 runs each) |
| Same render twice | identical bytes on Linux and on the Mac, all three views (V, sha256) |
| Linux (llvmpipe) against the lab Mac (Metal), any difference | live 37.6%, vault 41.1%, quest 39.9% of pixels (V) |
| Same, more than 2 of 255 | 1.7%, 3.2%, 2.0% (V) |
| Same, more than 8 of 255 | 0.63% in every view: the five pixel rows of the top bar's shadow (V) |
| Max channel delta | 15 (V) |
| Scale 2 (2560x1600) | renders, hover and tooltip land on the right cell (V, not committed) |

The cross-OS number is far above the plan spike's 3.4% because this design paints gradients everywhere (page, cards, cells, buttons). GL and Metal round gradient interpolation differently by one or two levels, invisible to the eye, and the stacked-layer shadow amplifies it to 9. The plan's proposed tolerance (at most 5% of pixels differ, no channel over 16) would fail this entry on the count and pass on the delta; counting only pixels that differ by more than 2 (1.7% to 3.2%) passes. If the owner keeps a gradient-rich look, the golden-test metric should ignore differences of 1 or 2.

Contrast (WCAG 2.x, computed from the token values, V): body text 13:1, secondary 7.9:1, the faintest text roles (overline 4.96:1, timestamp on a striped row 4.61:1), quality colours on cells 6.1 to 12.9:1, primary button label on the darkest gold stop 5.2:1, state chips 6.2 to 8:1. The LOCKED chip was 4.18:1 and was raised to 5.1:1. Focus ring against the surface 8.9:1. Every text role passes AA.

## What was hard or awkward

- `widget.Clickable` clips whatever it wraps to its own size, so a hover glow or focus ring drawn inside it disappears. It took a debug print to find (focus was true, ring invisible). The Button now updates its clickable first and paints halo effects before `Clickable.Layout`.
- A `layout.Flex` with Middle alignment passes its height down as the child's minimum, so a label stretched to the row height and drew its text at the top. Fixed by resetting `Min.Y` in the label helper and the multi-span line.
- `layout.Flexed(1, w)` is only a spring if `w` returns the minimum it is given; an empty widget returns zero and nothing moves. Wrote `ds.Grow` (Gio has `layout.Spacer` too).
- No blur: soft shadows are 12 to 16 stacked translucent rounded rectangles. Only two-stop linear gradients, no radial gradient (no vignette or torchlight glow). Strokes have no cap or join options; round caps are hand-drawn dots.
- No letter spacing, no OpenType feature switches, no rich-text label (one label per run in a Flex; fine on one line, wrapping mixed styles would need the shaper directly).
- Keyboard focus by command (`key.FocusCmd`) works only after the button has been laid out once.
- Nothing ready-made looks finished: every widget here was drawn by hand. That is the point for a bespoke look, and it went fast, but a second screen still means new components.

## What came for free

Virtualised lists (`layout.List` lays out visible rows only), real hover, press and focus state from the input router (the vault hover is a real `pointer.Move` queued into `input.Router`, not a forced flag), Tab traversal, HarfBuzz-quality shaping with ellipsis truncation, overlays with `op.Defer`, deterministic headless rendering at any scale on Linux and the Mac, Windows cross-build with no C compiler.

## Accessibility

Keyboard focus and a visible focus ring: yes (V, quest picture). Contrast: AA for every text role (above). Screen readers: no; Gio exposes semantics only on Android, so VoiceOver, Narrator and Orca see nothing (S, plan section 1). Reduced motion: nothing animates in this slice. Text scaling: everything is in dp and sp, the 2x render lays out correctly (V); a user font-size setting is not wired (U).

## Agent-friendliness

Gio's API changed a lot between 0.5 and 0.10 (event filters through `gtx.Event`, `new(app.Window)`, `input.Router`), and most examples online and in training data are older. What worked was grepping the module source in the Go module cache for each signature; every mistake was visible in the next PNG within seconds. The three layout bugs above are the kind an agent only finds by looking at pictures, so a headless render loop is required, not optional. No API call had to be guessed twice.

## Toolchain for a release build

- macOS: cgo with the Xcode command line tools; build on a Mac (V: 10 s on the lab Mac; `CGO_ENABLED=0 GOOS=darwin` fails, V). Window over ssh not possible (plan, V); this entry's window mode (`-window`) compiles but was not opened (U).
- Linux: cgo plus X11, Wayland, xkbcommon and EGL headers at build time (V, this box).
- Windows: pure Go, cross-built from Linux, 8.5 MB (V); not run on Windows (U).

## Honest limits of the pictures

- Kills (142), the XP figures for clvl 4, the 12-of-30-minutes order progress, the activity lines and the quest states (one running, two held, one done) are written for the picture; the fixture has every Act I quest ready or available and an order at 0%.
- The fixture's item properties are placeholders ("+20 to Strength" on everything), so the hovered rare amulet gets the slice's lines in code (`tipFor`). Item base names come from the fixture as served (an amulet's base reads "Jewel").
- One fixed window size; layouts below 1100 px wide, the light theme, animation, text input and the window itself were not built.

## Verdict

Gio drew a polished, consistent dark UI quickly, with a real component layer and real input state, and its headless renders are deterministic on both systems, which makes picture-based review and golden tests cheap. The costs are what the plan already said: every widget is ours, no screen reader support on the desktop, cgo on Mac and Linux. New from this run: a gradient-heavy look pushes the Linux-against-Mac pixel difference to about 40% at one or two levels, so the "identical" tolerance has to be defined on larger differences.
