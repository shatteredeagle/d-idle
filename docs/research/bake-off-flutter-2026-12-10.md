# UI bake-off: the Flutter entry (2026-12-10)

> status: one of three bake-off entries (Flutter, Slint, Gio) for the owner's native UI choice (memory d2-ui-native-decisions; plan docs/research/standalone-native-ui-plan-2026-12-10.md; toolkit survey docs/research/ui-toolkit-landscape-2026-12-10.md). Fixture data only. Scratch build; nothing here is wired to the bot.

## The pictures (1280x800, headless, bundled fonts)

- `docs/research/data/bake-flutter/bake-flutter-live.png`: Live. Hero card (class medallion, life, mana and xp meters, area, kills, gold, deaths), the quest strip with the training info row and "Den of Evil is ready: Start", the orders strip (Go to, Town, Pause, More, two queued orders), a Now card and a six-line activity log.
- `docs/research/data/bake-flutter/bake-flutter-vault.png`: Vault. Five tabs with counts, Identify, Sell junk and Tidy, a virtualised grid of 2000 cells with rarity colours and vector item icons, and the tooltip of a rare amulet (gold name, blue `+2 to Fire Ball (Sorceress Only)`, `All Resistances +12`, grey `Sells for 4,210 gold`). The pointer really hovers the cell: the test moves a mouse onto it.
- `docs/research/data/bake-flutter/bake-flutter-quests.png`: Quest board. Six Act I quests with READY, RUNNING, HELD and DONE chips, step tracks, Start and Pause buttons, and a detail panel with a step list and a keyboard-focused "Start Den of Evil" button (the gold focus ring).

The live PNG is lossless. Vault and quests are 256-colour without dither so they stay under the 256 KB guard; the radial glows band a little in those two files. The lossless originals render the same from `source.dart.txt`.

## Design

This is my own design, not a copy of the web UI. It is dark, warm and restrained. Colours, spacing (4 px steps), radii, shadows and the type ramp live in one `ThemeExtension` (`DTokens`, `Txt`, `Space`, `Radii`). Every widget reads them, so the source has no inline colours outside the tokens file. There is no Blizzard art and no Blizzard font. All 32 icons (item kinds and UI glyphs) are vector paths drawn on a 24-unit grid with `CustomPainter`.

Fonts are bundled and both are SIL Open Font License 1.1:
- Cinzel (display: titles, item names, tooltip header): https://github.com/google/fonts/tree/main/ofl/cinzel
- Inter (text, with `tnum` tabular figures for every number): https://github.com/google/fonts/tree/main/ofl/inter

Shipping them means putting their `OFL.txt` files in the bundle. The fonts are not committed here (about 1 MB); the URLs above are the source.

Fixture: `data/bake-flutter/fixture.json`, made by `mkfixture.py.txt`. The vault items are the 140 items the `tools/uishots` fixture viewer serves at `/api/vault?limit=200`, repeated to fill 2000 cells. The hero, quests, orders, log and tooltip text are the bake-off brief's text. The hero is clvl 4 to match the brief's "you are clvl 4"; the viewer's hero is level 6. Cell 23 is replaced by the rare amulet the tooltip describes. The other two entries can reuse this file as it is.

## Measurements (V = measured on this run, on the worker host under load about 11, everything at nice 19)

| What | Result |
|---|---|
| Agent time, `flutter create` to all three views first rendered | about 6 min (V, wall clock). Two fix rounds followed: a 30 px overflow on Live and two WCAG contrast failures that the test itself caught. All three views were finished after about 15 agent-minutes. The whole entry, with measuring and this write-up, took about 45 min. |
| Per view | Live about 5 min plus a 2 min fix. Vault about 4 min. Quest board about 4 min plus a 3 min contrast fix. Tokens, widgets and icons about 5 min. |
| Code | 2,663 lines of Dart in 10 files under `lib/`, formatted at 140 columns, plus an 86-line test. 31 widget classes, 32 vector glyphs. |
| Golden suite (3 goldens and an a11y test) | 6.8 s wall warm, 2 runs, **sha256 identical** for all three PNGs (V) |
| Vault first frame (test, debug JIT) | about 250 ms (V) |
| Grid scroll, test harness (debug JIT, no raster) | median 54 ms per jump frame. Not representative: JIT with asserts on. |
| Grid scroll, **release** Linux window, Xvfb, software GL (llvmpipe) | build p50 3.0 ms, p90 12.8 ms. Raster p50 35.6 ms, so about 22 fps on the first run. The second run under heavier load gave 5 fps. The raster figure is the software rasteriser on a loaded CPU, not Flutter on a GPU (U on a real GPU). |
| RSS, release window | 326 MB (llvmpipe) (V) |
| Release bundle `flutter build linux --release` | 23 MB: 21 MB engine and AOT code, 2.1 MB data with fonts. 9.6 MB as a tgz. Incremental build 22 s. (V) |
| Cold start, release, exec to first frame | 0.67 to 1.0 s on Xvfb with software GL. Dart `main` to first frame: 0.2 to 0.27 s. (V) |
| Hot reload (`flutter run -d linux`, debug) | launch 16.8 s, reload 544 ms after a text edit (V) |
| Real window against the test golden (Live) | The release engine (Impeller, OpenGL ES) and the `flutter test` renderer differ in 0.65% of pixels, and in 0.036% beyond a 10% fuzz: anti-aliasing only (V). An external `import`/`xwd` grab of the GL window on Xvfb came back blank, so the real-window PNG was taken inside the app with `RepaintBoundary.toImage` (`BENCH=shot-live`). |
| Mac / Windows | not built on this run (U). The survey measured 5.8% of pixels differing between Linux and Mac goldens. |

## What Flutter gave for free

- Text shaping and font features. Tabular figures are one `FontFeature`.
- A virtualised grid (`GridView.builder`: only the cells near the viewport are built, not the 2000) with platform scrolling physics and a themed scrollbar.
- Implicit animations for hover, press and tab switches (`AnimatedContainer`, `AnimatedScale`, `AnimatedSwitcher`) with no animation code of my own.
- Keyboard focus, traversal and activation (`FocusableActionDetector`).
- Theming through `ThemeExtension`.
- Golden tests with no display.
- An accessibility tree. `Semantics` labels are on buttons, chips, meters, cells, tooltip and step lines. `meetsGuideline(textContrastGuideline)` runs as a test and found two real WCAG AA failures (11 px step numbers), which I fixed.
- Overflow shows on screen as a striped band, so layout bugs are visible in the golden.

## What was hard or awkward

- **Name clashes with SDK classes.** This was the only "API confusion", hit four times: my `Hero`, `Tooltip`, `Type` and `Page` names collide with Flutter or Dart names, plus one duplicate member. `flutter analyze` reported them all in one pass, and the renames took about a minute. Otherwise there were no widget API errors; the analyzer was clean after one round.
- **Material is a separate package in 3.50.** It is now `package:material_ui`. `flutter create` set this up, but older examples import `flutter/material.dart`.
- **Variable fonts.** I set both `fontWeight` and `FontVariation('wght')` through one helper. I did not check whether `fontWeight` alone now drives the axis (U).
- **The contrast checker can be wrong.** It sampled a circle border as the text colour. I fixed it by giving the step line one merged semantics label, which is also better for a screen reader.
- **Toolchain.** A 2.6 GB SDK. Desktop builds are per OS (no cross-compiling), so a Mac build needs a Mac.

## Accessibility

Flutter exposes the semantics tree to the platform screen readers on macOS and Windows (S, survey). On this run I tested the tree only in `flutter test`: labels were found, and contrast passes the guideline. No real screen reader was tried (U).

## Agent-friendliness

High. The slice compiled after one analyzer round. Composing widgets reads naturally, and the yellow and black overflow band plus the contrast test catch layout and a11y mistakes before a human looks. Goldens are deterministic, so an agent can check its own picture.

## Verdict (mine; the owner judges the pictures)

The pictures look like a finished product. Text is crisp, the gradients and shadows are soft, and the hover, focus and tooltip states are real, not painted. Getting there took about 15 agent-minutes and caused no pain beyond renaming. The costs are the ones the survey named: a second toolchain, per-OS builds, a 23 MB bundle and about 300 MB RSS with software GL. Pixel identity across systems is only "to the eye". Not shown: a real GPU, a Mac build, window resize and phone sizes.
