# UI toolkit landscape: is Gio the best way forward? (2026-12-10)

> status: research for an owner decision (card uitk, TASK-47300). Third paper in a row on the app window: it follows [standalone-app-feasibility-2026-12-10.md](standalone-app-feasibility-2026-12-10.md) (the "first plan", webview) and [standalone-native-ui-plan-2026-12-10.md](standalone-native-ui-plan-2026-12-10.md) (the "Gio plan"). Docs and scratch spikes only: no repo code changed, nothing pushed or posted. ADR 0032 stands until the owner decides. Not legal advice where it reads licences.

Tags: **V** = run or read today (command, file or data row named); **S** = an outside source (URL given), fetched today by me or a research subagent; **S-m** = a well-known fact about a shipped product that was not re-fetched today (treat as likely, not proven); **U** = unverified or my estimate. Every effort figure is U. An **agent-week** is 5 agent-days of one agent working on cards.

Spike data: [data/uitk-results.tsv](data/uitk-results.tsv) (all new measurements), spike sources `data/uitk-spike-*.txt`, pictures `data/uitk-*.png`. The Gio, Fyne and Ebitengine numbers are the Gio plan's ([data/nativeui-results.tsv](data/nativeui-results.tsv)). Every new spike draws the Gio plan's exact scene (2000 x 10 item grid scrolled to row 700, a nine-line tooltip in item-quality colours, 1280x800, the Go Regular font embedded, no system fonts), so the pictures can be laid side by side.

## 0. Executive summary (one page)

**Is Gio the best way forward? No, conditionally.** Gio is the best choice only if the UI itself must be written in Go. The key observation in the brief holds (V, section 4): the window is a client of the bot's local HTTP and SSE API, in its own process, so its language is free. Once that is allowed, Gio comes 10th of 14 in the weighted matrix (section 6, score 60 of 100). Two own-renderer toolkits beat it on almost every criterion:

- **Flutter** (score 77): the highest visual ceiling, best-in-class hot reload, golden screenshots with no display in about 10 s from a cold start (V), desktop accessibility, and Google's maintenance. Linux and Mac goldens differ in 5.8% of pixels (V). Gio's figure is 3.4%, so Flutter is "identical to the eye", like Gio, but not better.
- **Slint** (score 73): its CPU software renderer produced **byte-identical PNGs on Linux x86-64 and on the lab Mac (arm64)**, with the same sha256 (V). No other candidate did that. It needs no GPU, so VMs and remote desktop are safe, and the same renderer can draw the real window. It is the only toolkit that meets a strict pixel reading of "identical".

**Recommended toolkit and architecture.** Keep the split the Gio plan proposed: a Go stdlib-only core and a separate UI program that talks to the core only over a **versioned** local API (section 4 lists the three server changes this needs). For the UI program, **Flutter is my recommendation** if the owner wants a self-drawn native window, with Slint as the named alternative if strict pixel identity or no-GPU operation becomes a requirement. Before anything merges, run a one-week bake-off: the Gio plan's N1 slice (hero card, orders, Vault tooltip from recorded JSON) built in Flutter, Slint and Gio, with the owner judging the pictures (section 9).

**I still disagree on one point and say so plainly.** On the same matrix the cheapest path that meets "identical to the eye" is still the webview with bundled fonts (86). Today's pages differ visibly between Chromium and WebKit: different typefaces and different line breaks (V: `data/uitk-today-vault-*.png`). With one bundled font, the same scene keeps identical layout boxes, and WebKit draws every text line 1 px lower (V). That is a smaller visible difference than Flutter's glyph differences across systems. The best-looking launchers (Steam, Battle.net, Epic, Spotify) all ship a web UI in a bundled Chromium (S, section 1). Their identical look comes from one engine plus a design system, not from a native toolkit.

**Top 3 risks of the recommendation (Flutter).**

1. **A second language and toolchain.** The Dart SDK is 2.6 GB unpacked (V). Flutter cannot cross-compile desktop builds (S/V), so Windows needs a Windows build host (CI runner) and macOS needs Xcode on a Mac. Agents write Dart less reliably than TypeScript (S: arXiv 2509.19918). There is a new review surface.
2. **Two UIs forever, unchanged from the Gio plan.** That lasts until the native client also replaces the web UI. Flutter can target the web, so one codebase for desktop, phone and overlay is possible (S-m), but that is a migration of about 13,500 lines of page JS (V: `wc -l internal/watch/web/*.js`) and the 21,000-line total the Gio plan counted.
3. **"Identical" stays "to the eye".** Flutter's largest per-pixel difference across systems is 225 of 255, against Gio's 13. Glyphs land on different sub-pixels (V), so a cross-system golden test needs a tolerance or a per-system baseline. If the owner wants strict identity, the answer is Slint's software renderer, not Flutter.

**Effort against the Gio plan** (U, same screen inventory, section 7): Flutter **13 to 21** agent-weeks to parity (N1: 2.5 to 4), Slint 16 to 26, Qt Quick 15 to 24, Gio 19 to 30 (N1: 3 to 5), webview with pinned fonts 5.5 to 8.5.

**What the best-looking shipped products actually do** (section 1):

- **Launchers and stores:** web UI in a bundled Chromium (Steam, Battle.net, Epic, Spotify) or Electron (Discord, Slack, VS Code).
- **Games:** HTML/CSS-like UI inside the engine (Valve Panorama, Coherent Gameface at Firaxis).
- **Pro tools with large teams:** their own renderer (Figma, Zed, Blender). Zed still uses each system's text shaping, so even it is not pixel-identical.
- **Small teams that want one look on desktop without the web:** Flutter (Canonical's installer) or Compose (JetBrains Toolbox, which left CEF).

**Decisions needed** (section 10):

- D1: is the tolerance-based definition of identical accepted, or must output be byte-identical?
- D2: may the UI be written in a language other than Go?
- D3: does "not Electron" also rule out a bundled Chromium (CEF)?
- D4: should the native client eventually replace the web UI?
- D5: may a second toolchain be added (ADR)?
- D6: run the one-week bake-off?

## 1. How shipped products get beautiful, identical UIs

Sources: the research subagent's fact table (S, URLs below) and my own knowledge marked S-m.

| Product | Stack class | Technology | What it tells us | Source |
|---|---|---|---|---|
| Steam client (2023 UI), library and chat since 2019 | bundled Chromium | CEF hosting a web UI over a C++ backend | The biggest PC game store rebuilt its whole UI as web pages in its own Chromium | S https://developer.valvesoftware.com/wiki/Chromium_Embedded_Framework |
| Battle.net, Epic Games Launcher, GOG Galaxy, Ubisoft Connect | bundled Chromium | CEF | The ARPG publisher's own launcher is a web UI | S (secondary) https://www.guildwars2.com/en/news/inside-arenanet-chromium-embedded-framework-in-guild-wars-2/ |
| Spotify desktop | bundled Chromium | CEF + React, the same code as the web player | Merged desktop and web onto one codebase (about a year to parity). The old desktop UI was "nearly impossible" to make accessible | S https://engineering.atspotify.com/2021/4/building-the-future-of-our-desktop-apps |
| Discord, Slack, VS Code, Linear, Notion, 1Password 8 (Rust core) | Electron | Chromium + Node | The consumer default; 1Password keeps its logic in Rust and the UI in web tech, the same split as Go core + UI client | S-m |
| Valve Panorama (CS2, Dota 2) | in-engine web-like UI | XML layout, CSS, JS on Source 2 | Replaced Scaleform; games want web-style authoring inside their renderer | S https://developer.valvesoftware.com/wiki/Panorama/Overview |
| Coherent Gameface (Firaxis, Civilization) | HTML/CSS in the game renderer | cohtml + Renoir | The commercial version of "HTML in a renderer" | S https://coherent-labs.com/blog/casestudies/firaxis-case-study/ |
| Path of Exile, Diablo IV in-game UI | in-house engine UI | not public | No public statement; no evidence of middleware | S (searched, none found) |
| Path of Building Community | own Lua host | LuaJIT + SimpleGraphic, a custom 2D host | The ARPG community's favourite tool is drawn by its own tiny host | S https://github.com/PathOfBuildingCommunity/PathOfBuilding-SimpleGraphic |
| Figma | own renderer | C++ to WebAssembly on WebGL/WebGPU; the same C++ builds natively for tests | Tests run the real renderer outside the browser | S https://www.figma.com/blog/figma-rendering-powered-by-webgpu/ |
| Zed | own renderer | GPUI (Rust), a shader per primitive, the system's text shaping | Built after Electron frame drops. Text comes from the system, so Zed is not pixel-identical across systems either | S https://zed.dev/blog/videogame |
| Warp | own renderer | Rust, GPU | Their blog explains why a Rust UI is hard to build | S https://warp.dev/blog/why-is-building-a-ui-in-rust-so-hard |
| Blender, Godot editor | own renderer | their own GL/Vulkan widget toolkits | Large teams with decades of investment | S-m |
| OBS, Krita, Telegram Desktop, DaVinci Resolve | Qt | Qt Widgets / QML, custom styling | Long-lived cross-platform pro apps | S-m |
| JetBrains Toolbox App | Compose Multiplatform | Kotlin on Skia; previously C++ + CEF/React | Left CEF; the old app used 200+ MiB idle. Smaller artifacts after the move (exact figures not retrieved) | S https://blog.jetbrains.com/kotlin/2021/12/compose-multiplatform-toolbox-case-study/ |
| Ubuntu desktop installer, App Center | Flutter | Dart on the GTK embedder | Canonical chose Flutter as its default for new desktop apps | S https://canonical.com/blog/flutter-and-ubuntu-so-far |
| Tauri apps | system webview | Rust + WebView2 / WKWebView / WebKitGTK | Hello world about 3 MB against 60 to 95 MB for Electron (low-rigour blog tests) | S https://v2.tauri.app/concept/size/ |
| Idle and incremental games on Steam (Desktop Heroes, Cookie Clicker style) | Electron / NW.js | web game in a bundled Chromium | The idle genre ships web tech in a box | S https://phaser.io/news/2026/04/desktop-heroes-phaser-electron-steam ; S-m for the rest |

### 1.1 The patterns

1. **Three stack classes:**
   - A bundled browser engine: CEF or Electron.
   - Their own renderer: Figma, Zed, Blender, Flutter, Compose, Slint, Gio.
   - Native widgets: rare for "identical everywhere" products.

   The system webview (Tauri, Wails) is the newest class. Nobody in the table who cares about identical pixels relies on it.
2. **Identical content comes from shipping one engine.** Steam is identical on every system because it carries its own Chromium. Flutter, Compose and Slint carry their own renderer. A system webview or system text shaping (Zed) gives up exact identity.
3. **The beauty comes from a design system, not from the toolkit.** That means tokens for colour, type and space, a motion vocabulary, custom art and one bundled typeface. d.idle already has the first part (`docs/ui-design-system.md`, `internal/watch/web/tokens.css`). It does not bundle a font: today's tokens say `system-ui` and `Georgia` (V), and that is the main reason today's pages look different per system (section 3).
4. **Testing:** teams that render themselves golden-test the real renderer headless (Figma's native build, egui_kittest, Flutter goldens). Across systems they keep **per-system baselines or a tolerance**, or they test on one system only (S: https://github.com/flutter/flutter/issues/67034 , https://github.com/emilk/egui/blob/main/crates/egui_kittest/README.md ). Nobody claims byte-identical cross-OS goldens with a GPU renderer. Slint's CPU renderer is the exception found today (V).
5. **Small teams without the web pick Flutter or Compose.** Canonical and JetBrains did. Only teams with deep pockets and a performance reason pick their own renderer (Zed and Warp say it is hard).
6. **Accessibility follows the stack:**
   - Chromium-based and Qt: complete.
   - Flutter and Avalonia: good on Windows and macOS (S-m, S).
   - Compose: macOS only, with Windows via the Java Access Bridge (S https://kotlinlang.org/docs/multiplatform/compose-desktop-accessibility.html).
   - egui and Slint: AccessKit, for Windows and macOS.
   - iced, Gio desktop, Ebitengine, ImGui, RmlUi: none (S).

## 2. Evidence spikes run today (V)

All on the worker host at nice 19 under load 12 to 17. The Mac runs used the lab Mac over the lab runner; its scratch was removed afterwards. Full table: [data/uitk-results.tsv](data/uitk-results.tsv).

| | Gio v0.10.3 (Gio plan) | Flutter 3.50 | Slint 1.19.1 software renderer | Qt Quick 6.12.1 software | Web, one bundled font |
|---|---|---|---|---|---|
| Golden PNG with no display at all | yes, 0.1 s | yes (`flutter test`), 0.6 s render; 10.1 s wall from cold incl. compile | yes, 0.11 s incl. start | yes (offscreen QPA), about 0.2 s | needs a browser; Chromium headless 0.55 s; WebKitGTK needs a virtual display |
| Same run twice | identical | identical | identical | identical | (not repeated) |
| **Linux against the lab Mac** | 3.41% of pixels, max delta 13 | 5.76%, max 225; layout equal | **0 pixels: byte-identical, same sha256** | not run | Chromium against WebKit (the Windows against macOS/Linux webview pair, approximated on Linux): 7.94%, max 255; layout equal, text 1 px lower in WebKit |
| Binary or bundle (Linux) | 9.95 MB | 22 MB bundle (17 MB engine) | 8.2 MB headless; 21.4 MB windowed with default features | system Qt; a shipped app carries Qt libraries (tens of MB, U) | 0 (system webview) |
| Window on a virtual display, software GL | 204 MB, 28 fps scroll | 277 to 334 MB, idle CPU 0% | 224 MB (20,000 cells not virtualised), idle CPU 0% | not measured | - |
| Toolchain to add | Go + cgo on Mac and Linux | Dart/Flutter SDK 2.6 GB; per-OS builds only | Rust (cargo cross-builds; Mac on a Mac) | Qt SDK per OS, C++ or QML | none new |
| First try for an agent (me) | compiled first or second try (Gio plan) | compiled and ran first try | 4 errors from the inline DSL macro, fixed in one edit | ran first try in the `qml` runtime | first try |

Pictures to compare by eye: `data/nativeui-gio-linux.png`, `data/uitk-flutter-linux.png`, `data/uitk-flutter-mac.png`, `data/uitk-slint-sw.png` (Linux and Mac are the same file), `data/uitk-qtquick-sw-linux.png`, `data/uitk-web-chromium.png`, `data/uitk-web-webkitgtk.png`. Today's real Vault page in both web engines, with no bundled font: `data/uitk-today-vault-chromium.png`, `data/uitk-today-vault-webkitgtk.png`. Today's real pages differ by 6.4% (Vault), 8.5% (cockpit) and 11.5% (Gear), with different typefaces and line breaks (V).

What the spikes did not cover:
- Compose: the host has a Java runtime but no compiler.
- egui: no software Vulkan driver for its snapshot renderer.
- Real Windows for any new candidate. Flutter cannot be cross-built for Windows. Slint needs a Windows target that is not installed here.
- Qt across systems.
- Frame times on a real GPU.

What the spikes say:

1. **Strict identity is achievable, but only with a CPU renderer that rasterises its own glyphs.** Slint's software renderer showed it (V). A Chromium in software mode probably can too, since uishots already depends on that for its goldens (U across systems). Every GPU path measured (Gio, Flutter, Ebitengine under Wine) differs in anti-aliasing.
2. **Flutter's cross-system difference is larger in kind than Gio's.** Gio's largest per-pixel difference was 13 of 255; Flutter's was 225, because glyphs sit at different sub-pixel offsets on the Mac (V, visible on zoom only). At 1x both look the same to the eye.
3. **The web route's visible problem is fonts, not engines.** With one bundled font the remaining difference is a 1 px baseline shift. A design rule (line boxes set from font metrics) or a per-engine offset in the stylesheet could probably remove it (U).
4. **Every toolkit tried can golden-test with no display on Linux** (V). Agents can verify panels without a GUI session whatever is chosen. Window behaviour still needs a desktop session on each system (the Gio plan's 4.3 still applies).

## 3. "Identical" under the owner's definition

The owner excludes window chrome, menus, tray and dialogs. The content must look the same. Graded:

| Grade | Meaning | Who meets it (evidence) |
|---|---|---|
| A, byte-identical | the same PNG on every system | Slint software renderer (V, Linux and Mac); one bundled engine in software mode (U) |
| B, same layout, anti-aliasing differs | layout boxes equal, glyph edges differ, invisible at 1x | Gio (3.4%/13 V), Ebitengine (0.12%/1 under Wine V), Flutter (5.8%/225 V), Chromium against WebKit with a bundled font (7.9%/255 plus a 1 px shift V) |
| C, same design, different typefaces | what the web UI is today | today's pages in Chromium against WebKit (V) |

Grade B is what Zed, Flutter apps and every GPU-drawn product ship. Grade A needs a CPU renderer, which costs CPU (a full 1280x800 frame in well under 0.1 s, V, but continuous video at 12.5 fps is U).

## 4. Is "Go core + any-language UI client" sound?

Yes, with three server-side conditions that apply to every candidate, Gio included.

| Fact today | Tag | What a non-Go client needs |
|---|---|---|
| About 220 `/api/...` paths and one SSE stream `/api/events`. Panels poll per manifest | V (Gio plan 3.2) | Nothing new for reading |
| Paths carry no version and there is no JSON schema; the manifests are versioned (`watch.layout/1`, `watch.panel/1`) | V (grep: no `/api/vN` in `internal/watch`) | **1. A versioned contract:** generate a JSON Schema (or OpenAPI) from the Go response types, keep the uishots JSON fixtures as contract goldens, and have the UI client's tests decode every fixture. Dart, Rust, Kotlin and TS types are then generated, not hand-written |
| Viewer GET is token-free on loopback; off loopback a token sets a SameSite cookie; writes go to a separate answer listener that checks origin, content type, body size and the optional token | V `docs/watch.md`, `docs/watch-screen.md` | **2. A client credential:** a native client sends no browser Origin. The launcher hands the client a per-launch token (the Gio plan's 3.1 handoff), and the answer listener accepts a header token as an alternative to the origin check. This is server code inside the ship digest |
| Logic for tooltips, vault sort and filter, quest states lives in page JS | V (Gio plan 3.3) | **3. View models on the server** (Gio plan 3.3), so every client draws the same lines with the same colour roles |

Does a Go client gain anything by being Go? Less than it seems. The Gio plan's own rule 1 says the UI module must not import bot packages, and the response types live in `internal/watch`, which another module cannot import. A Go client hand-writes or generates its types just like a Dart client. What Go does buy: one language for agents and reviewers, no new SDK on the lab hosts, and Windows cross-builds.

Version skew: the UI binary ships inside the same bundle and updates with it, so skew only arises during development; the contract fixtures catch it (U).

## 5. Toolchain, licence and repo rules per candidate

| Candidate | Lab and CI burden | Licence against a GPL-3.0-or-later bundle | Repo rule change |
|---|---|---|---|
| Gio | Go only; cgo on Mac and Linux; Mac build on a Mac | Unlicense OR MIT: fine | nested Go module + ADR (Gio plan section 5) |
| Flutter | Dart SDK 2.6 GB on each build host; Xcode on the Mac (present); Visual Studio on a Windows build host or CI runner; no cross-builds | BSD-3: fine | a top-level `ui/` directory in another language + ADR amending AGENTS.md ("standard library only" scoped to the Go core) and ADR 0032 D1/D5; ownscheck, leakcheck and preflight taught the new tree (U effort, about 1 agent-week) |
| Slint | Rust toolchain; cross-builds work for Windows with the right target; Mac on a Mac | GPL-3.0 option (the GPL version wording on Slint's terms page names "version 3"; whether "or later" is granted is U) or the Royalty-free licence 2.0 for desktop apps, which requires an "About Slint" widget or a public attribution badge | as Flutter |
| Qt Quick | Qt SDK per OS, deploy tools per OS | LGPL-3 or GPL-3: fine for a GPL app if libraries stay replaceable | as Flutter, plus C++ |
| Compose | JDK + Gradle; ships a trimmed JRE | Apache-2.0: fine | as Flutter |
| Webview with pinned fonts | none new (Wails is Go with cgo; or the existing Swift helper with WKWebView) | n/a | small: a font file and a stylesheet rule |
| CEF | Chromium binaries per OS, a renderer update every few weeks | BSD + Chromium notices | large bundle; the owner's "not Electron" may rule it out (D3) |

The repo checks look only at the Go module today (V: `go.mod` has no requirements). Any non-Go client sits outside the ship digest exactly as a nested Go module would (Gio plan 9.3), because the digest roots are Go commands. Its build and tests run in their own CI job.

Maintenance health (S, `gh api` on 2026-12-10; commits on the default branch in the last 12 months; top author's share of the last 52 weeks, which counts bot and agent accounts):
- Flutter: 5,990 commits, wide base.
- Slint: 5,752, five authors above 5%.
- Avalonia: 1,049.
- Fyne: 1,565.
- Ebitengine: 1,567, the main author 47%.
- egui: 610, the main author 51%.
- iced: 779, the main author 92%.
- Gio: 130 commits (the Gio plan counted 73% from one author all-time). v0.10.3, pre-1.0, with "breaking changes increment the minor version".
- Compose Multiplatform: 1.13.0 (2026-12-01).
- Qt: 6.12 LTS, supported to 2031.

## 6. Scoring matrix

**Weights, and why:**
- Agent-buildability (20): the team is AI agents; this covers training-data presence, hot reload and deterministic golden tests without a GUI.
- Identical content across systems (15): the owner's headline requirement.
- Effort to parity (15): it sets the calendar.
- Visual quality ceiling (10): "beautiful".
- Toolchain burden (10): lab hosts, CI, cgo, cross-builds, signing.
- Maintenance health and bus factor (10).
- Accessibility (5): the web UI stays the accessible route.
- Runtime on integrated GPUs, VMs and remote desktop (5).
- Licence (5): a gate more than a score.
- Fallback cost (5): how much survives if it stalls.

Each criterion is scored 1 to 5, and the total is scaled to 100. The second total ("identical-first") doubles the identical weight to 30 and drops fallback, for an owner to whom pixel identity matters most.

| Candidate | identical | visual | agent | effort | toolchain | health | a11y | runtime | licence | fallback | **Score /100** | Identical-first /100 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Webview, pinned fonts + diff test | 3 | 5 | 5 | 5 | 3 | 4 | 5 | 3 | 5 | 5 | **86** | 80 |
| CEF (Electron class) | 5 | 5 | 5 | 4 | 3 | 3 | 5 | 2 | 4 | 5 | **85** | 86 |
| Tauri/Wails, today's CSS | 1 | 5 | 5 | 5 | 3 | 4 | 5 | 3 | 5 | 5 | **80** | 68 |
| **Flutter** | 4 | 5 | 4 | 3 | 2 | 5 | 4 | 4 | 5 | 3 | **77** | 79 |
| **Slint** | 5 | 4 | 3 | 3 | 3 | 4 | 3 | 5 | 4 | 3 | **73** | 79 |
| Qt Quick / QML | 3 | 4 | 3 | 3 | 2 | 5 | 5 | 4 | 4 | 3 | **68** | 68 |
| egui | 3 | 2 | 4 | 3 | 3 | 3 | 3 | 3 | 5 | 3 | **64** | 63 |
| Compose Multiplatform | 3 | 4 | 3 | 3 | 2 | 4 | 2 | 2 | 5 | 3 | **62** | 62 |
| Ebitengine as UI | 5 | 4 | 2 | 1 | 5 | 3 | 1 | 2 | 5 | 3 | **61** | 70 |
| **Gio** | 4 | 4 | 3 | 2 | 3 | 2 | 1 | 3 | 5 | 3 | **60** | 64 |
| Dear ImGui | 4 | 2 | 4 | 2 | 2 | 3 | 1 | 3 | 5 | 3 | **60** | 63 |
| Fyne | 3 | 2 | 3 | 2 | 2 | 3 | 2 | 3 | 5 | 3 | **54** | 55 |
| iced | 3 | 3 | 2 | 2 | 3 | 2 | 1 | 3 | 5 | 3 | **51** | 53 |
| RmlUi / HTML in a renderer | 4 | 3 | 2 | 1 | 2 | 2 | 1 | 4 | 5 | 2 | **49** | 56 |

The scoring script is reproducible from this table (sum of score x weight / 5). Scores are my judgement from the evidence above (U). The ones I am least sure of:
- Qt's identical score: not measured across systems.
- Compose's identical score: not run.
- Agent-buildability for Dart against Go: no direct benchmark. One paper puts Dart behind TypeScript on MBPP-style tasks (S https://arxiv.org/pdf/2509.19918).

Reasons behind the scores that decide the ranking:
- **Gio loses on effort, health and accessibility.** It has no widget set beyond Material basics, a small project, and no desktop screen reader. Its strengths are the Go language and a small binary.
- **Flutter loses only on toolchain.** No cross-builds and a large SDK. It wins on visuals, maintenance, accessibility, hot reload and headless goldens.
- **Slint is the strict-identity winner** and the best for no-GPU machines. Its markup language (`.slint`) is niche in training data: my first compile failed on macro syntax. It has a live preview, and its licence choice is clean but either GPL-3.0 or an attribution rule.
- **Ebitengine jumps in the identical-first total.** It was nearly pixel-equal under Wine. As a widget-less game loop it still has the worst effort.
- **The web routes top the table on cost and agent-buildability.** The pages and the uishots golden rig exist today, and TS/JS is the best-represented language. Their weak spot is identical rendering (system webview) or the owner's Electron objection (CEF).

If the owner rules out web technology in the window (D3 plus the earlier choice), the native ranking is **Flutter 77, Slint 73, Qt 68, egui 64, Compose 62, Ebitengine 61, Gio 60**.

## 7. Effort to parity (U)

Using the Gio plan's screen inventory (section 4.1 there: widget kit L, shell L, 17 simple panels, 5 complex panels, maps, video, Gear L, Vault L, skills, characters, four Go-rendered pages, settings, loot rules, layout editor, setup wizard). Differences from the Gio estimate come mainly from the widget kit (text input with IME, focus, scrolling, drag and drop, tooltips, animation, accessibility) and hot reload.

| Candidate | N1 Live window | Total to parity | Main reason it differs from Gio |
|---|---|---|---|
| Webview, pinned fonts (first plan W) | - | 5.5 to 8.5 | reuses today's pages |
| CEF | - | 6 to 10 | reuses pages; packaging and engine updates |
| **Flutter** | 2.5 to 4 | **13 to 21** | complete widget set, IME, drag and drop, animation, hot reload; plus about 1 agent-week for the API schema, generated Dart types and a 3-OS build pipeline |
| Qt Quick | 3 to 4.5 | 15 to 24 | rich controls; C++/QML deployment per OS |
| Compose | 3 to 4.5 | 15 to 24 | as Flutter, minus the Linux accessibility, plus the JVM |
| Slint | 3 to 4.5 | 16 to 26 | std widgets cover the basics; complex custom panels in a niche DSL |
| egui | 3 to 4 | 15 to 24 | fast to write, but an immediate-mode look needs work to reach the D2 style |
| **Gio** (Gio plan) | 3 to 5 | **19 to 30** | widget kit built by us |
| Fyne / Ebitengine / iced / ImGui / RmlUi | 4 to 6 | 22 to 36 | fighting a theme, or building widgets from nothing |

The "two UIs" cost after parity (1.6 to 1.8 times per feature, Gio plan 4.2) applies to every native candidate equally. Only Flutter and Compose have a credible route to replace the web UI too, through a web build of the same code (S-m; Compose for web is newer). Gio also compiles to WebAssembly, but its web target is less proven (S-m). That route would end the double cost, but it is a migration in its own right (U, not estimated here).

## 8. What this means for the repo if Flutter wins

- **Layout:** a top-level `ui/` (or `didle-ui/`) Flutter project; the Go module stays stdlib-only and untouched. An ADR amends AGENTS.md "standard library ONLY" to "the Go core is standard library only; the UI client in `ui/` follows its own pinned toolchain and allowlist", and ADR 0032 D1/D5.
- **Lab:** the Flutter SDK on the worker host (2.6 GB, present in scratch today) and on the lab Mac (4.2 GB with caches, V; it was removed after the spike). Windows builds run in CI on a Windows runner, the same way the release job already uses a macOS runner (V: `.github/workflows/didle-release.yml`).
- **Verification without a person:** `flutter test` goldens on Linux headless (V) as the gate, plus a per-system golden set on the Mac (V possible). The tolerance check across systems uses `nativeui-pngdiff`.
- **Reviews:** agents write and review Dart. The d2-reviewer brief needs a Dart section. The owner reviews pictures, not code.
- **Cost against Gio:** Flutter has the larger setup cost (toolchain, CI jobs, schema, ADR: about 1.5 agent-weeks, U) but saves 4 to 9 agent-weeks on widgets (U). The break-even comes before N2.
- **If it stalls:** the web UI is still there, and the API schema, the client token and the server view models carry over to any route.

If Slint wins instead: the same layout with a Rust crate, the GPL-3.0 option, and a strict byte-identical golden test across Linux and Mac as a CI gate (V that it holds for the spike scene).

## 9. Recommended next step: a one-week bake-off (N0 for every route)

| # | Spike | Pass | Decides |
|---|---|---|---|
| B1 | The N1 slice (hero status card, orders strip, Vault grid with the real tooltip lines) from recorded `/api/uptime`, `/api/orders`, `/api/inventory` JSON, in **Flutter, Slint and Gio**, one agent-day each plus a day for fixtures | Owner picks by picture; lines of code and agent fix-rounds recorded per toolkit; goldens headless on Linux and Mac | D2 toolkit |
| B2 | The same slice as a web page with one bundled font in Chromium and WebKitGTK (the Gio plan's S3, already half done here) | difference figure on real panels; whether a stylesheet rule removes the 1 px shift | whether the webview route is "identical enough" (D1) |
| B3 | Windows: run each B1 build in an interactive Windows session and over remote desktop | window opens; Slint software and Flutter (ANGLE) work without a GPU driver | the no-GPU risk |
| B4 | API contract: generate a JSON Schema from three response types and decode the uishots fixtures in Dart | round trip clean | cost of condition 1 in section 4 |

Kill criteria from the Gio plan (K1 to K6) apply to whichever toolkit wins, with "Gio" read as "the chosen toolkit".

## 10. Decisions for the owner

| # | Question | My recommendation |
|---|---|---|
| D1 | Is "identical" grade B (same layout, invisible anti-aliasing differences, checked with a tolerance) or grade A (byte-identical)? | B. If A, choose Slint's software renderer; nothing else measured gives it |
| D2 | May the UI client be written in a language other than Go? | Yes. The API boundary makes it safe, and Go buys little on the client side (section 4) |
| D3 | Does "not Electron" also exclude a bundled Chromium (CEF)? And a system webview? | Owner's call. CEF is what the best-looking launchers ship; if it is allowed, it ties for first |
| D4 | Should the native client eventually also replace the web UI (phone, overlay), ending the double cost? | Decide after N1. It is a reason to prefer Flutter |
| D5 | May the repo gain a second toolchain (Flutter or Rust) for `ui/`, with an ADR amending AGENTS.md and ADR 0032 D1/D5? | Yes, if D2 is yes |
| D6 | Run the bake-off B1 to B4 (about one agent-week) before any UI code merges? | Yes |
| D7 | Bundle one open-licence typeface for every route, the web UI included, now? | Yes. It is cheap and is the largest single step toward identical on any route (section 2, point 3) |

## 11. Not verified, and dead ends

- No real Windows for any new candidate. The Flutter Windows build cannot be made from Linux.
- Compose and egui were not run (no JDK compiler; no software Vulkan driver). Their scores rest on documentation.
- Qt Quick was only run on Linux. The OpenGL scene graph on the offscreen platform crashed and was not pursued.
- Playwright's WebKit build does not start on this Linux distribution (it needs an older ICU). The system WebKitGTK, which Tauri and Wails use on Linux, stood in for "WebKit". That is not macOS WKWebView, and Chromium on Linux is not WebView2 on Windows (U how close).
- The Flutter Linux golden was made with 3.50.2 and the Mac one with 3.50.3, the stable release each platform's feed listed today. A patch-level engine difference may account for part of the 5.8% (U).
- Window memory figures are under software GL on a loaded host, not product numbers. Slint's figure includes 20,000 non-virtualised cells (a real build would use `ListView`).
- Many product rows are secondary sources (S) or general knowledge (S-m), not first-party statements.
- Side effects: the lab runner synced this repo's mirror on the lab Mac once (its normal behaviour). The Flutter SDK and the spike mirrors on the lab Mac were deleted afterwards. Scratch on the worker host is under the scratch directory outside the repo.
