# UI bake-off: decision pack (2026-12-10)

> status: decision pack for the owner, card bakecmp (TASK-49100). Inputs: the three entries [Flutter](bake-off-flutter-2026-12-10.md), [Slint](bake-off-slint-2026-12-10.md), [Gio](bake-off-gio-2026-12-10.md) and their nine PNGs under `docs/research/data/bake-*`; the toolkit survey [ui-toolkit-landscape-2026-12-10.md](ui-toolkit-landscape-2026-12-10.md); the plan [standalone-native-ui-plan-2026-12-10.md](standalone-native-ui-plan-2026-12-10.md); the API inventory `docs/research/native-client-api-inventory-2026-12-10.md` (branch `agent/apiinv`, not on main when this was written). No builds were run for this pack. V = verified by me on this run (the pictures looked at, the pixel diffs recomputed from the entries' raw renders), S = taken from an entry or the survey, U = not verified.

The owner's terms (2026-12-10): a natively drawn window (no webview, CEF or Electron); "identical" means the same layout, fonts and colours on every system within a small tolerance, window chrome excluded; any language as a client of the bot's local API; Mac first.

## 1. Executive summary

**Recommendation, ranked: 1. Slint, 2. Flutter (close), 3. Gio.**

The pictures do not decide this. All three agents drew a dark, warm, gold-accented UI that a Mac user would call good, in 14 to 17 agent-minutes each. What looks different between the three is the work of three different designers, not the toolkits: each could draw the other two's design. Where a toolkit did limit the picture, it was Gio (no blur, no radial gradient, no letter spacing) and, less, Slint (no OpenType switch, so tabular figures needed a baked font). So the decision comes from what the pictures cannot show.

Why Slint first, in plain words:
- **It is the only one that is identical, not "identical to the eye".** Live and the Quest board came out byte for byte the same on Linux and on the Mac; the Vault differs in 20 pixels by one level (V, section 3). The headless picture is exactly what the real window shows (0 pixels differ, V). So an agent can check its own work on Linux with an exact picture test and know the Mac shows the same thing. With Flutter and Gio every cross-system test needs a fuzzy rule.
- **It is the lightest.** 40 MB of memory for the real window against Flutter's 326 MB (both on a software GPU, S), one 15 to 26 MB binary, about 0.1 s to a first picture, and the fastest measured grid repaint on the Mac (3.0 ms for the full window, S). d.idle runs next to the game, so this matters.
- **It looked as good as Flutter** with the least code (1,591 lines against about 2,600 for the others) and the most Mac-like shell of the three (sidebar, quiet header).
- **It has a screen-reader path on the Mac** (AccessKit to VoiceOver, untested, S). Gio has none on the desktop.

Why not Flutter, which is very close: it has the highest ceiling (animation, text input, scrolling feel, the best-tested accessibility, the most examples for agents), and its agent made the fewest mistakes. Against it: a 2.6 GB SDK, about eight times Slint's memory, the largest cross-system glyph differences (up to 225 of 255 on text edges, S), a nested `.app` with frameworks to sign inside our `.app`, and its Mac build was not made in this bake-off. If the owner weighs "the next twenty screens and animation" above "exact identity and a small footprint", Flutter is the right pick and this pack's plan applies to it with the changes in section 4.

Why Gio last: its one real advantage, Go, matters less than it seemed, because the owner allows any language and the Go core stays standard-library only either way (Gio is a third-party module with cgo). Its costs are real: no screen reader on the desktop, every widget hand-made, no blur or radial gradient, an API that changed under the agent (it had to read the module source), and 38 to 41% of pixels differing between Linux and the Mac (by 1 or 2 levels; section 3).

**The three honest risks of picking Slint:**
1. **Identity rests on the software renderer.** The exact match is the CPU renderer. On a Retina Mac at 2x it paints four times the pixels; 3.0 ms at 1x on the M4 suggests about 12 ms at 2x (U), which is inside 60 Hz and tight for 120 Hz animation. If we must switch to the GPU renderer (FemtoVG or Skia), identity is gone: FemtoVG against the software render differed in 65% of pixels, max 249 (V), worse than Flutter.
2. **A second toolchain and a smaller knowledge base.** Rust and the `.slint` language are less well known to agents than Dart and Flutter; this agent hit two build errors and had to look up which property exists where. Everything beyond the slice is unproven: text input, window resize and narrow layouts, scroll feel, menus, the remaining pages. Std widgets bring their own style (the grid's scroll bar was the Fluent one, S).
3. **One small vendor and a licence string to get right.** Slint is one company. Its GPL option is `GPL-3.0-only`; d.idle is `GPL-3.0-or-later` (README, ADR 0010). A separate UI process that talks HTTP is most likely a separate program, not a combined work (U, not legal advice); if it were combined, the combination is distributed under GPL-3.0 only. The royalty-free licence is the fallback, at the cost of an "About Slint" credit.

**What decides it if the owner is torn between Slint and Flutter:** one day on a real Mac (section 5, "second opinion"): both as a real window at 2x inside a signed bundle, scroll the 2000-item Vault, measure frame time and memory, and let VoiceOver read the Live hero. None of the three entries opened a window on a Mac, so this is the biggest unknown for all of them.

## 2. Visual critique of the nine pictures

I looked at each PNG at 1280x800 as a design reviewer. Fixture differences (hero level 4 or 6, made-up kills, the tooltip's affixes) are the entries' own choices and are not scored. Remember that each look is one agent's design and could be ported to the other toolkits, with the limits named above.

### Live

- **Flutter.** Top tab bar with an underlined active tab, hero card on the left, Now and Activity on the right. Cinzel for the name and section labels, Inter for text; numbers line up (tabular). The clearest hierarchy of the three: the name, then the meters, then four stat tiles. Spacing is generous and even (4 px steps). Cards have a soft shadow and a hairline; the gold Start button has a gentle lift. The medallion glow is subtle. Weak points: the four stat tiles are a little web-dashboard; the orders card is half empty; Activity icons in tinted circles are nice but the log is the same weight as everything else. Diablo feel: restrained, "premium dark app" more than "Sanctuary".
- **Slint.** A left sidebar with Live, Vault, Quest board, Gear, Skills, a character card at the bottom and the version: the most Mac-native shell. Hero card with a gold outline and a level badge on the medallion, a diamond-ornament rule, four stat columns. The quest strip spans the width with a gold left bar, a ghost "Quest board" link and a strong Start button with a soft gold glow. Activity is a vertical timeline with coloured dots: the nicest log of the three. Weak points: the hero's level 6 next to "you are clvl 4" (fixture), a slightly dense bar row in the hero (labels, bars and numbers close together), small-caps section labels very faint. Diablo feel: good, quiet gothic.
- **Gio.** Top nav in Cinzel caps with icons (Live, Vault, Quests, Gear, Settings), a Running pill and a Pause button in the header. The richest content: resistances with a warning row, attributes, a segmented XP bar, stat tiles with icon squares, coloured words in the log (gold amounts, item names in magic blue). Strongest Diablo flavour (Cinzel headings everywhere, warm glow around the medallion). Weak points: the busiest page; many small labels compete; the medallion glow is a stacked-ring glow, a bit heavy; Activity's alternate-row striping looks like a table. No blur in shadows, but at 1x it reads fine.

### Vault

- **Flutter.** Ten columns of large square cells with a soft radial glow in the rarity colour, vector item icons, names in rarity colours, ETH and "?" badges, a gold-ringed hovered cell. Tooltip: a dark panel with Cinzel gold name, ornament rule, white requirement, blue affixes, grey "Sells for": the most D2-correct tooltip. Weak points: this PNG is 256-colour (to fit the size guard) and the cell glows band visibly; the tooltip sits on top of neighbouring cells without a drop shadow strong enough to separate it; the cells are big for a 2000-item stash (about 30 per screen).
- **Slint.** Eight columns, each cell an icon in a tinted circle plus a centred name; tabs as pills, a search field, a green capacity bar. Tooltip: gold Cinzel name, gold base, white requirement, every other line in blue including "Sells for 300 gold" (should be grey or white). Weak points: lowest density (about 40 cells, lots of padding); the capacity bar is green when the rest of the palette is gold; the Fluent scroll bar barely shows. Polish of the cells is the highest (even borders, crisp icons, no banding: lossless).
- **Gio.** Six columns of wide row cells: an icon in a rounded square, name, base and item level, a blue dot for new, top and bottom edge fades, a footer saying which rows are laid out and a rarity legend. Tooltip has corner studs and a gold frame: the most "Diablo" tooltip frame. The hovered cell glows gold. Weak points: names are cut with an ellipsis ("Rune Spiral (Amu..."), bases are wrong in places ("Cap" under gloves; fixture data, but it shows), "Unidentified" in red reads like an error. Most useful layout for a real stash (density and information), least elegant.

### Quest board

- **Flutter.** List of quest cards with a Roman-numeral medallion, Cinzel titles, state chips with icons, segmented step bars and a counter, Start and Pause buttons, a lock for held quests; a detail panel with numbered steps on a line, an info box, a full-width gold Start with a visible keyboard focus ring, "Start by itself: off" and Hold. Clean and consistent. Weak points: the list overflows the window at the bottom (cut card, no fade); the detail panel ends at mid-height, leaving a dark void.
- **Slint.** An Act header with counts as chips, quest rows with an icon medallion, Cinzel titles with a small-caps kind label, mini step segments, chips on the right; a "Between quests" segmented control (Train, Idle, Farm); a detail panel with description, check-marked steps and the two buttons pinned to the bottom with a blue focus ring. The most finished composition of the three. Weak points: the detail panel has a large empty middle; the gold-outlined detail card and the gold-outlined selected row compete.
- **Gio.** Act tabs with counts, rows with a coloured left accent bar per state, chips, a 5-step bar on the running quest, a "Next up" panel with route nodes and readiness chips (Safe, 2 potions low), and an act progress footer. Most informative and the best "game" feel (the route line). Weak points: titles in Plex rather than Cinzel in the list (flatter than the others), the empty band above the footer, the blue focus ring on the gold button clashes slightly.

### Scores (1 to 5)

Dimensions: **Type** (typography quality), **Layout** (hierarchy and spacing), **Colour** (colour and contrast), **Polish** (cards, shadows, glows, banding and artefacts), **D2** (Diablo feel). "Beautiful for a Mac user" is the sum read as a whole.

| Entry, view | Type | Layout | Colour | Polish | D2 | Reasons in one line |
|---|---|---|---|---|---|---|
| Flutter, Live | 5 | 5 | 4 | 5 | 3 | Best hierarchy and type; restrained to the point of generic |
| Flutter, Vault | 4 | 4 | 4 | 3 | 4 | Best tooltip text colours; 256-colour banding in the glows, big cells |
| Flutter, Quests | 4 | 4 | 4 | 4 | 4 | Clean cards and focus ring; list cut at the bottom, half-empty detail |
| Slint, Live | 4 | 4 | 4 | 5 | 4 | Most Mac-like shell, best log; dense hero bars, faint labels |
| Slint, Vault | 4 | 4 | 3 | 5 | 3 | Crisp lossless cells; sparse grid, green bar, all-blue tooltip lines |
| Slint, Quests | 4 | 5 | 4 | 5 | 4 | Most finished composition; empty middle in the detail panel |
| Gio, Live | 4 | 3 | 4 | 4 | 5 | Richest and most Diablo; busy, heavy medallion glow |
| Gio, Vault | 3 | 4 | 4 | 4 | 5 | Best stash density and tooltip frame; ellipsised names, odd red |
| Gio, Quests | 3 | 4 | 4 | 4 | 4 | Route line and readiness are great; flat list titles, dead band |
Totals over the three views (75 possible): Flutter 61 (Live 22, Vault 19, Quests 20), Slint 62 (21, 19, 22), Gio 59 (20, 20, 19). Read them as a tie: a three-point spread from one reviewer is noise. By column, the toolkits differ in Polish (Slint 15, Flutter 12 because of the 256-colour PNGs, Gio 12) and D2 (Gio 14, Flutter 11, Slint 11), which are mostly design choices.

**What each needs to reach shipping quality (beyond porting the remaining pages):**
- Flutter: ship lossless images (the banding is the PNG, not the app, S); a stronger tooltip shadow; more D2 character (ornament, texture, frame); a real Mac build checked at 2x.
- Slint: restyle the std widgets (scroll bar, any std control) to the tokens; fix the tooltip line colours; denser vault option; a 2x Retina check of software-render cost; text input and resize, which nobody drew.
- Gio: blur-free shadows look fine at 1x but heavy at 2x (U); no radial gradient means no vignette or torch light; wrap names instead of ellipsis; a screen-reader answer (there is none on the desktop); widgets for everything not in the slice.

## 3. Measured comparison

From the three write-ups (S) except the pixel-difference rows, which I recomputed on this run (V) from the raw renders the entries left in the scratch area, with one tool and the same thresholds (share of pixels whose largest channel difference is above 0, 2, 8 and 16 of 255).

| Measure | Flutter | Slint | Gio |
|---|---|---|---|
| Agent time to three finished pictures | about 15 min (45 with measuring and write-up) | about 14 min (+25 measuring, Mac, window, doc) | about 17 min (whole slice incl. Mac run) |
| Fix rounds, build errors | 2 fix rounds (overflow, contrast), 4 name clashes in one analyzer pass | 3 visual rounds, 2 build errors | 3 layout bugs found from pictures, focus-ring clipping found by debug print |
| Lines of code | 2,663 Dart (10 files) + 86 test | 1,208 `.slint` (7) + 383 Rust (3) = 1,591 | 2,591 Go (13: library 1,293, views 1,298) |
| Shipped size | 23 MB Linux bundle (21 MB engine + AOT) | 15.3 MB headless, 26.4 MB with window, FemtoVG, AccessKit | 9.7 MB Linux, 7.9 MB macOS, 8.5 MB Windows |
| Start to first frame | 0.67 to 1.0 s real window (Xvfb, software GL) | 0.55 s real window (software), 0.1 s headless Linux, 0.05 to 0.07 s Mac | 0.3 s headless Linux, 0.155 s Mac; window U |
| Memory, real window | 326 MB (llvmpipe) | 40 MB (software), 192 MB (FemtoVG, llvmpipe) | U |
| 2000-item grid frame | build p50 3.0 ms; raster p50 35.6 ms on llvmpipe (about 22 fps, loaded host); GPU U | full repaint 9.2 ms Linux (loaded), **3.0 ms Mac M4** | layout p50 1.9 ms Linux, 1.5 ms Mac; draw plus readback 128 ms llvmpipe, **19 ms Mac Metal** (readback included, window frame U) |
| Same render twice | sha256 identical (V by entry) | byte-identical | byte-identical, Linux and Mac |
| Linux vs Mac, any difference | not built on the Mac in the bake-off. Survey spike (different design, Flutter 3.50.2 against 3.50.3): **5.76%** | Live **0**, Vault **0.002%** (20 px), Quest **0** | Live **37.5%**, Vault **41.1%**, Quest **39.9%** |
| Linux vs Mac, > 2 levels | survey spike **5.14%** | **0** all three | **1.7%, 3.2%, 2.0%** |
| Linux vs Mac, > 8 levels | survey spike **3.85%** | **0** | **0.63%** each (top-bar shadow) |
| Linux vs Mac, > 16 levels, max | survey spike **2.66%**, max **225** (glyph sub-pixel offsets) | **0**, max **1** | **0**, max **15** |
| Headless picture vs real window | 0.65% differ, 0.036% beyond 10% fuzz (test renderer vs Impeller, S) | **0** (software); FemtoVG: 65.1% / 8.7% / 3.5% / 2.6% at >0/>2/>8/>16, max 249 (V) | U (window not opened) |
| Accessibility | semantics tree to VoiceOver and Narrator (S); contrast checked by an automated test that caught 2 real failures (V by entry) | `accessible-*` on every control, AccessKit to NSAccessibility (S); untested | keyboard focus and contrast only; **no desktop screen reader** (S) |
| Licence fit with GPL-3.0-or-later | BSD-3 engine and framework: fits | `GPL-3.0-only` option fits (see risk 3) or royalty-free with credit | Unlicense or MIT: fits |
| Fonts | Cinzel, Inter (OFL) | Cinzel, Fira Sans, Fira Figures (modified Fira, OFL) | Cinzel, IBM Plex (OFL; the "Plex" reserved name against a modified subset needs a check, U) |
| Toolchain | Flutter SDK about 2.6 GB; per-OS builds; Mac build needs a Mac with Xcode | rustup and cargo (about 1 min cold crate build); Mac build on a Mac (cross build U) | Go (already here) but cgo: Xcode CLT on the Mac, X11/Wayland/EGL headers on Linux; Windows cross-builds with no C compiler |
| Agent-friendliness | **highest**: one analyzer round, big training base, overflow band and contrast test catch mistakes | **good**: small regular language, precise compiler errors; less known, feature flags and property names had to be looked up | **medium**: API churn 0.5 to 0.10, the agent grepped the module cache for signatures; bugs visible only in pictures; every widget is ours |
| Iteration loop | hot reload 544 ms | 15 s rebuild per `.slint` edit; live preview exists (U) | 10 s build + 0.3 s render |

How to read the pixel rows: all three pass a tolerance-based "identical" if the metric is chosen for them. A rule like "no pixel differs by more than 16 and at most 1% differ by more than 2" passes Slint and Gio and fails Flutter (survey spike). A rule like "at most 5% of pixels differ at all" fails Gio (about 40%, all tiny, from gradients) and passes Flutter and Slint. Slint is the only entry where an exact rule works, which is what makes an agent's own picture check reliable across systems.

Caveat on the grid numbers: none of them is the same measurement. Slint's 3.0 ms on the Mac is a full software repaint; Gio's 19 ms includes a 4 MB GPU readback a window does not do; Flutter has no Mac number. The second-opinion day fixes this.

## 4. The architecture each one implies

Common to all three (from the plan and the API inventory): the UI is a separate process, `didle-ui`, a client of the bot's local watch API. Reads come from the viewer listener (default `127.0.0.1:8891`: `GET /api/hero`, `/api/vault`, `/api/quests`, ...) and the `GET /api/events` SSE stream, which today carries only a sequence number ("something changed, re-poll"). Writes go to the separate answer listener (default `127.0.0.1:8892`) as JSON with `Authorization: Bearer <token>`. Before a native client the server needs the toolkit-independent cards C1 (contract fixtures and schemas), C2 (client token and the passcode bearer path), C3 to C5 (view models moved from JavaScript to Go: tooltip, vault, quests), C6 (SSE topics), C7 (formatting rules): about 74 agent-hours for the first slice (U, inventory section 6). These cards should land in 0.1.8, while the ship digest is report-only (inventory section 7). The Swift menu bar helper stays: it starts or raises `didle-ui`, and the window's chrome, tray, menus and file dialogs stay platform code as they are.

| | Flutter | Slint | Gio |
|---|---|---|---|
| UI process and language | Dart on the Flutter engine (Impeller on Metal) | Rust plus `.slint` markup; software renderer (identity) or FemtoVG/Skia (GPU, no identity) | Go with cgo, Metal on the Mac |
| Speaking the API | `dart:io` HttpClient, a small SSE line reader, JSON classes generated from the C1 schemas | std-only reader thread (sketch `api.rs`) or a small HTTP crate; events handed to the UI thread with `upgrade_in_event_loop`; lists as `VecModel` updated row by row | `net/http` in the same language; could reuse the Go view-model types directly from a nested module, no schema duplication (the one real Go advantage) |
| In the Mac app | a nested `didle-ui.app` (Runner plus `FlutterMacOS.framework` and `App.framework`) under `Contents/Helpers/`; every framework signed, hardened runtime, notarized with the outer app | one Mach-O `didle-ui` in `Contents/MacOS/` next to `didle`; signed with the existing identity, notarized with the app | one Mach-O `didle-ui` in `Contents/MacOS/`; Metal and hardened runtime U until the plan's spike S1 |
| Update path | ships in the release bundle like `didle`; the plan's open question (may a self-updated, non-notarized binary in the working copy open a window under Gatekeeper, U) is hardest here because it is a bundle of frameworks | same as `didle`; a single binary, the simplest case | same as `didle`; a single binary |
| Crash handling | separate process: a UI crash never stops the bot; the helper relaunches on exit; Dart errors go through `FlutterError.onError` to a log | separate process; `panic = "abort"` plus a panic hook writing a crash line; the helper relaunches | separate process; a Go panic exits, the helper relaunches; a cgo or Metal fault does the same |
| Windows and Linux later | per-OS builds, each on its own system | per-OS builds; software renderer gives the same pixels everywhere | Windows cross-builds from Linux; Linux needs system headers; no software fallback on GPU-less Windows (S) |

## 5. Staged plan for the winner (Slint)

Prerequisite in parallel, toolkit-independent: C1 and C2 from the API inventory (22 agent-hours, U), in 0.1.8.

**Second opinion, one day (do this if the owner is torn, before any commitment).** On a Mac with a GUI session (not the owner's desktop session; the lab Mac or a separate user): build the Slint and Flutter slices as real windows at 2x, wrapped in a minimal signed `.app` started the way the helper would start it. Measure, same script for both: Vault scroll frame time p50 and p95 over 300 frames, RSS after 60 s, cold start to first frame, a VoiceOver pass over the Live hero and the Start button, and the Slint 2x window against its 2x headless render (expect 0). One agent, about 4 to 8 hours (U); the Gio slice can be added for free since it already builds on that Mac. If Slint's 2x software frame p95 is over 16 ms, Slint's identity edge costs too much and Flutter wins.

**N1, first milestone: the Mac Live window.** A read-mostly Live window (hero, meters, quest strip with Start, orders strip with Pause and Town, activity log) in a nested Rust crate outside the Go module, fed from the C1 fixtures in tests and from the real viewer API at runtime, Start and Pause through the answer listener with a C2 token, started by the Swift helper, signed and notarized inside the app. "Open in browser" stays one click away for every other page.
- Effort: 3 to 6 agent-days for the client (U; the slice took 14 minutes at a fixed size with fixture data, the real cost is resize, live data, reconnects, empty and error states), plus the C1 and C2 server cards, plus the coordinator's ADR for the second toolchain.
- Evidence gates: (G1) Live goldens byte-identical between the worker host and the lab Mac in CI-style runs; (G2) the real window equals the headless render at 1x and 2x on the Mac; (G3) idle CPU 0 and RSS under 80 MB after 10 minutes against a live bot; (G4) frame p95 under 16 ms at 2x while meters and log update; (G5) the bot keeps running when `didle-ui` is killed with -9, and the helper brings it back within 2 s; (G6) VoiceOver reads the hero name, life, mana and the Start button; (G7) a notarized build opens its window on a clean Mac account from the helper; (G8) pause and start orders round-trip with the token and are refused without it.
- Kill criteria: (K1) notarization or launch from the bundle fails and is not fixed within a day; (K2) G4 needs the GPU renderer, which loses identity (then Slint's lead is gone; reopen with Flutter); (K3) AccessKit gives VoiceOver nothing usable and Slint has no fix on its roadmap; (K4) the second screen (Vault with search text input, real tooltips and a restyled scroll bar) takes more than three times the first screen's agent time or needs repeated workarounds for std widgets.

**N2 and later:** Vault, Quest board, then Orders and Settings, one page per card, each with fixtures from C3 to C5; Windows build once the Mac is stable.

## 6. Decisions the owner must make

1. **The toolkit:** Slint (recommended), Flutter, or Gio; or approve the one-day second opinion first (section 5).
2. **A second toolchain:** Rust (Slint) or Dart (Flutter) joins Go. The coordinator writes the ADR once the owner picks.
3. **The meaning of "identical" for tests:** exact (only Slint, software renderer) or a numeric tolerance (for example "no pixel over 16 levels, at most 1% over 2"), which every later picture test uses.
4. **Software renderer as policy (Slint only):** accept that identity holds only while the app uses the CPU renderer, and that a GPU switch for performance would give it up.
5. **The look to carry forward:** the three designs are portable. Pick one, or a mix (for example Slint's sidebar shell and tooltip discipline, Gio's stash density, route line and tooltip frame, Flutter's type hierarchy).
6. **Accessibility as a gate:** whether VoiceOver must work at N1 (recommended: yes, G6). This alone rules out Gio.
7. **Slint licence route:** GPL-3.0-only for the UI binary (d.idle stays GPL-3.0-or-later) or the royalty-free licence with a credit.
8. **Start the server cards C1 and C2 now in 0.1.8**, whatever the toolkit: recommended, they are needed by every choice and are cheaper before the ship digest becomes blocking.
