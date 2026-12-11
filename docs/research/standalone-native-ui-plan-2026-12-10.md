# d.idle with a Go-native GPU-drawn UI: second feasibility plan (2026-12-10)

> status: research for an owner decision (card nativeuiplan, TASK-46500). Docs and scratch spikes only: no repo code changed, nothing pushed or posted. Follows [standalone-app-feasibility-2026-12-10.md](standalone-app-feasibility-2026-12-10.md) (the "first plan"), which refused a native UI. The owner has since chosen a Go-native GPU-drawn UI (Gio or Fyne style); this doc takes that choice as the primary analysis. ADR 0032 stands until the owner decides. Not legal advice where it reads licences.

Tags: **V** = read in this tree today (path named) or run today (command or data file named); **S** = a secondary source: an outside page, or the toolkit survey a research subagent fetched today (URLs given; I did not re-read every page myself); **U** = unverified or my estimate. Every effort figure is U.

Units: an **agent-week** is 5 agent-days of one agent working on cards.

Spike data: [data/nativeui-results.tsv](data/nativeui-results.tsv) (all measurements), [data/nativeui-surfaces.tsv](data/nativeui-surfaces.tsv) (web UI inventory), the three spike programs (`data/nativeui-spike-*.go.txt`), and screenshots (`data/nativeui-gio-linux.png`, `data/nativeui-gio-mac.png`, `data/nativeui-gio-macdiff.png`, `data/nativeui-eb-linux.png`, `data/nativeui-fyne-sw.png`).

## 0. Executive summary (one page)

**Verdict.** A Go-native GPU-drawn UI is technically feasible. The spikes passed: a 2000-row item grid with a coloured item tooltip builds, renders headless and scrolls in Gio, Fyne and Ebitengine (V). It is also the most expensive way to get what the owner asked for: about **19 to 30 agent-weeks to parity** (U, 50% confidence; 30% chance it runs to 45), against 5 to 8 for the same web UI in a window. And it never finishes, because the web UI has to stay for the phone and the stream overlay, so every later UI feature is built twice.

**What "identical" really buys.** No GPU toolkit gave byte-identical pixels across systems. Gio on Linux against Gio on the Mac: 3.4% of pixels differ, by at most 13 of 255 per channel (V). That is invisible to a person and is the honest ceiling. Layout, fonts and colours are the same; anti-aliasing is not.

**The owner's clarification changes my recommendation.** With window chrome, menus, tray and file dialogs excluded from "identical", the same web UI in each system webview, with bundled fonts and a pinned stylesheet, probably meets the definition to the eye at about a quarter of the cost. It is not Electron: nothing is bundled. What it cannot do is pass a strict pixel test, because WebKit and Chromium draw glyphs differently. Nobody has measured how far apart they are for our pages. One spike (S3) does, with the same metric as the Gio numbers above.

**Recommended path: staged, with a measured choice first.**

1. Run four spikes in the week of the 0.1.7 cut (section 8), scratch only. S3 puts the webview difference next to Gio's 3.4%. S2 builds one real panel and the Vault tooltip from live data in Gio and in Ebitengine.
2. If the owner still wants Go-native after seeing S3: build **milestone N1 only**, a native Live window (status, hero, video, orders, needs-you), 3 to 5 agent-weeks, in **Gio**, as a separate program in its own Go module. Deep pages open in the browser until N2.
3. Decide N2 (Gear and Vault) only after N1 has been used for two weeks. Stop rules are in section 9.

**Three biggest risks.**

1. **Two UIs forever.** 21,247 lines of JS, 53 stylesheets, 29 panels and about 220 API paths exist today (V). The phone view and stream overlay keep them alive. The compatibility promise ("new features ship as new panels") then means each new panel is written twice, or the native app falls behind.
2. **The toolkit.** Gio is pre-1.0 and says a minor version may break the API; one person wrote about 73% of it; it has no desktop screen reader support, no tray and no software renderer (S). It needs cgo on macOS and Linux (V), so the Mac build cannot come from the Linux release job.
3. **Seeing the result.** A Gio window cannot open over ssh on the lab Mac (V). Headless rendering does work there (V), so panels can be golden-tested without a person, but window behaviour, input and scaling still need a GUI session on each system.

**Decisions needed** (section 9): accept "identical to the eye, within a stated tolerance" as the definition; pick webview, Go-native, or staged; allow a second Go module with dependencies and cgo; accept the loss of screen reader support in the native window; keep the web UI as phone and stream view; which system first; who looks at real desktops.

**Cost to current work.** None to 0.1.7 if the spikes stay in scratch. A UI in its own module and binary sits outside the config hash and the ship digest (V, section 9.3), so it does not invalidate soak evidence. The server changes it needs do.

## 1. Toolkit survey

### 1.1 What I ran (V)

Scene: 2000 rows of 10 item cells scrolled to row 700, a 9-line tooltip in the game's quality colours, 1280x800, an embedded font, no system fonts. Linux worker host under load, everything at nice 19, a private virtual display. Full table: [data/nativeui-results.tsv](data/nativeui-results.tsv).

| | Gio v0.10.3 | Fyne v2.8.4 | Ebitengine v2.10.7 |
|---|---|---|---|
| Binary, Linux, stripped | 9.95 MB | 24.98 MB | 12.33 MB |
| First build | 11 s | 2 min | 4 s |
| `CGO_ENABLED=0` cross build from Linux | Windows only; macOS and Linux fail | fails on all three | works for Windows, macOS, Linux |
| Modules pulled in | 8 | about 35 | 9 |
| Render to PNG with no display at all | yes (`gpu/headless`), 0.1 s | yes (software canvas), 0.15 s | no; needs a display (virtual is fine) |
| Same run twice, same machine | identical bytes | identical bytes | identical bytes |
| Hardware GPU against software GL (llvmpipe), Linux | identical bytes | n/a (software only) | identical on the virtual display |
| Linux against the Windows build under Wine | 3.17% of pixels differ, max 13 | not run | 0.12% differ, max 1 |
| Linux against the lab Mac (Metal) | 3.41% differ, max 13 | not run | not run (no monitor over ssh) |
| Window, software GL: first frame | 0.44 s | 1.1 s | 0.83 s |
| Window, software GL: memory | 204 MB | 266 MB | 175 MB |
| Scrolling, software GL, loaded host | 28 fps | not measured | 58 fps |

Notes. Memory includes the software GL library and is not a product figure. The Wine run is Direct3D translated to OpenGL, not a real Windows driver: real Windows is U. The spike code is about 190 lines per toolkit and all three compiled on the first or second try, which says the APIs are learnable by agents.

### 1.2 Survey table

Sources for this table are S (subagent fetch, 2026-12-10) unless a cell says V. Key pages: https://gioui.org/doc/install, https://github.com/gioui/gio, https://docs.fyne.io/started/quick/, https://github.com/fyne-io/fyne/issues/1285, https://ebitengine.org/en/documents/install.html, https://github.com/hajimehoshi/guigui, https://github.com/richardwilkes/unison, https://github.com/AllenDang/cimgui-go, https://github.com/gen2brain/raylib-go, https://www.cogentcore.org/core/install.

| Toolkit | cgo | Licence | Health | GPU and fallback | Text | Screen reader | Tray, menus | Verdict |
|---|---|---|---|---|---|---|---|---|
| **Gio** | none on Windows; cgo on macOS and Linux (V) | Unlicense OR MIT | v0.10.3 (2026-09); 130 commits in a year; one author has about 73% of all commits; pre-1.0, "breaking changes increment the minor version" | D3D11, Metal, GL ES, Vulkan. CPU renderer removed in 2024 | HarfBuzz port (go-text), bidi, vector glyphs, no LCD subpixel, custom fonts; colour emoji U | Android only; none on desktop | none; no native menu bar | **First choice** |
| **Fyne** | cgo on all three (V) | BSD-3 | v2.8.4 (2026-12); 1,565 commits in a year; three main authors | OpenGL only; software canvas for tests | go-text; RTL still open | opt-in since 2.8, macOS wired, others partial, open crashes | tray built in | No: cgo everywhere, largest, its own widget look fights a bespoke one |
| **Ebitengine** | none on desktop since 2.10 (V) | Apache-2.0 | v2.10.7 (2026-12); 1,567 commits in a year, about 97% from two people | GL, Metal, D3D11/12; WARP software mode on Windows; no CPU renderer | go-text via `text/v2` | none | none; one window only (U) | **Second choice**; a game loop, no widgets |
| guigui, ebitenui (on Ebitengine) | none | Apache-2.0, MIT | guigui v0.1.0 alpha, "everything may change"; ebitenui 18 commits in a year | as Ebitengine | as Ebitengine | none | none | Too young to depend on |
| Dear ImGui (cimgui-go, giu) | C++ through cgo | MIT | active | per backend | no shaping | none | none | No: C++ toolchain, debug-tool look |
| raylib-go, Nuklear | raylib has a no-cgo mode with embedded shared libraries; Nuklear is cgo | Zlib, MIT | raylib active; Nuklear stale | OpenGL | no shaping | none | none | No: no widgets, no text shaping |
| Cogent Core | cgo (WebGPU) | BSD-3 | 98% one author | Vulkan, Metal, D3D12 | own | U | U | No |
| Unison | none | MPL-2.0 marked "Incompatible With Secondary Licenses" | one author, renderer created 2026-07 | OpenGL with a CPU fallback | own Skia port | yes, all three systems | menus yes, tray no | **Blocked by licence** for a GPL app; the only one with pure Go, screen readers, headless capture and a CPU path together |
| Flutter, Slint, egui, iced | another language; a sidecar process | BSD; Slint GPL-3.0-only (not "or later"); MIT/Apache | active | own renderers, same on each system | good | Flutter good | plugins | No: a second language and toolchain, which is what the first plan rejected in Tauri |
| Qt bindings (miqt) | cgo plus a Qt toolchain | MIT plus Qt's LGPL | active | per-platform style | good | good | yes | No |
| Skia from Go | no maintained binding found | - | - | - | - | - | - | Not available |

### 1.3 The points that matter for d.idle

- **Bespoke look.** Gio and Ebitengine draw everything themselves, so the dark Diablo look, item grids and tooltips with a colour per line are plain drawing code (V: the spikes). Fyne applies its own theme and widget shapes; fighting it is extra work.
- **Fonts.** Any font file can be embedded. The game's own typeface is not ours to ship; an open-licence serif has to stand in (U which one). Today the web UI ships no font at all and uses each system's own (V: `--d-font-body: system-ui, ...`, `--d-font-display: Georgia, ...` in `internal/watch/web/tokens.css`), so today's UI is not identical across systems either.
- **Idle cost.** Gio redraws on events. Ebitengine runs a game loop at the display rate (S). d.idle's window is meant to sit open for hours, and an idle CPU burn from an open viewer is already a known hazard (V `docs/digest/watch-ui.md`). This is the main reason I rank Gio first.
- **Long lists.** Gio's `layout.List` only lays out visible rows (V: 2000 rows cost nothing in the spike). There is no grid or table widget; the spike built the grid from rows. In Ebitengine the spike drew visible rows by hand.
- **Text input and IME.** The UI has few text fields (passcode, names, filters). Gio has an editor widget with IME code for Windows and Linux (S; macOS behaviour U). Ebitengine's text input is an experimental package (S).
- **Golden tests.** Gio renders to an image with no display, on Linux and on the Mac over ssh (V). This is the best news in the spikes: agents can golden-test native panels on two systems without a GUI session.
- **What nobody offers.** Tray icons and the macOS menu bar item (keep the three helpers that exist), native file dialogs (Gio has an "unstable" companion package, S), and desktop screen readers outside Fyne and Unison.
- **One public precedent.** Tailscale built its Android app in Gio and replaced it in 2024: "we found that we were able to get more native-feeling results and better performance" with the platform toolkit (S, https://tailscale.com/blog/android). That was mobile and about native feel, which is not our goal, but it is the best-known team to leave.

## 2. What "identical" can mean, and the test

Owner clarification, 2026-12-10: window chrome (title bar, minimise, maximise, close), native menus, the tray, and file dialogs may differ per system. "Identical" is about the content inside the window: layout, fonts, colours, tooltips, grids, panels.

| Thing | Go-native (Gio) | Same web UI in each system webview |
|---|---|---|
| Layout rectangles | identical (one layout engine, one font, same numbers) | near-identical once fonts are bundled; line breaks can differ by a pixel of glyph advance (U) |
| Font and glyph shapes | identical outlines | same font file; each engine rasterises differently (weight, hinting) |
| Colours | identical values | identical values; colour management can differ (U) |
| Anti-aliasing | differs slightly: 3.4% of pixels, max 13 of 255 (V) | differs more (U; spike S3 measures it) |
| Scrollbars, focus rings, form controls | ours, identical | per engine unless every control is custom-styled |
| Display scale | same layout in points; pixels differ between a 2x Mac screen and a 125% Windows screen | same |
| Chrome, menus, tray, dialogs | differ (excluded) | differ (excluded) |

So the honest statement for the owner: **no option gives the same bytes on every system; Go-native gives the same layout and shapes with invisible anti-aliasing differences; the webview route gives the same design with visible-on-zoom glyph differences.**

**Proposed test (the definition made checkable).**

1. A fixed set of scenes (start with 12: each cockpit panel state, the Vault with a tooltip, the Gear doll, a sheet, a toast), fed from recorded JSON fixtures.
2. Each scene is rendered to a PNG of the **client area only**, at scale 1.0 and 2.0, with the bundled fonts, on each system. For Gio this is the headless renderer, so no window and no chrome are involved.
3. Same system, same commit: bytes equal to the stored golden (V that Gio is stable run to run, and equal between a hardware GPU and software GL on Linux).
4. Across systems: at most 5% of pixels differ, no channel differs by more than 16, and the list of layout rectangles (exported by the layout pass as JSON) is exactly equal. The spike's numbers (3.4%, 13) pass with little room; the thresholds are to be fixed after S2 on real panels.
5. The same metric is applied to the webview route in S3, so the two paths are compared by number and by picture.

Tool: [data/nativeui-pngdiff.go.txt](data/nativeui-pngdiff.go.txt) is the 40-line comparer used today.

## 3. Architecture

### 3.1 A client of the local API, in its own process

The native UI should be a separate program (working name `didle-ui`) that talks to the running bot over the same loopback HTTP API the web pages use. Not linked into the launcher or the bot.

| Reason | Evidence |
|---|---|
| The hero plays with the window closed; the resident chain (launcher, tap, bot, engine) must not depend on a window | first plan section 0, ADR 0036 |
| cgo and third-party modules stay out of `cmd/d2bot`, `cmd/didlebundle`, `cmd/d2dview`, which are the roots of the ship digest | V `docs/process/ship-digest.md` |
| A UI crash or a GPU driver fault cannot take the bot down | follows |
| The web UI keeps working unchanged for the phone, LAN and stream overlay | ADR 0032 D6 |
| The Mac menu bar helper and the two tray front ends stay; "Open" starts or raises `didle-ui` | V `docs/tray-model.md` |

Login: the same handoff the first plan needs for a webview (the launcher passes the address and token to a trusted child without printing it). Writes go to the separate answer listener, which checks origin and content type (V `docs/digest/watch-ui.md` Invariants); the native client has to send what that check expects or get its own loopback credential. Small, but it is server code inside the digest.

### 3.2 Is the data there? Mostly yes

The web UI is client-rendered: pages fetch JSON and build the DOM in script. A native client can fetch the same JSON.

| Fact | Tag |
|---|---|
| About 220 distinct `/api/...` paths appear in non-test Go (288 strings, less the versioned and per-quest variants); the web UI's scripts reference 116 | V: grep of `internal/watch/*.go` and `internal/watch/web` (lists in the card evidence) |
| Push: one server-sent event stream, `/api/events`; everything else is polled per panel from the manifest's `endpoint` and `poll` | V `internal/watch/web/shell.js:293`, `panels/*/panel.json` |
| There is no single "whole state" document; a client reimplements the fetch scheduler (design system 4.5) | V |
| The four Go-rendered pages (Return, Policy, Hall of Fame, Pacts) each have a JSON route beside the HTML | V `returnscreen.go:1063`, `policysheet.go:30`, `hall.go:30`, `pactapi.go:17` |
| Item pictures are served as PNG by the server from the user's game files (`/watch/art/`) | V |
| The game picture is a JPEG stream; decoding 12.5 fps in Go is cheap (U) | V `mjpeg.js`; U cost |

### 3.3 What is not available as an API: logic that lives in JavaScript

This is the real gap. These would be rewritten in Go and then kept in step with the JS, unless the logic moves into the server first.

| Logic in script today | Where | Lines |
|---|---|---|
| Item tooltip text: which lines, which colour class, grey for ethereal or socketed, fallback when the backend has no tooltip | `inventory-tip.js` | 345 |
| Vault filtering, sorting, grouping, tidy preview | `vault-logic.js`, `vault-filter.js` | about 900 |
| Vault page itself (tabs, sell, identify, cube, shop, recipes) | `vault.js`, `vault-cube.js`, `vault-shop.js`, `vault-recipes.js` | about 2,980 |
| Gear page: doll, grid, drag and drop, gear sets, merc | `inventory*.js`, `gear.js` | 2,533 |
| Quest board states and the choice flow | `panels/quest-board/panel.js`, `choice.js` | 626 |
| Maps drawn on a canvas | `panels/map`, `zone-map`, `area-map` | 1,368 |
| Shell: placement, breakpoints, sheets, fetch scheduler | `shell.js`, `layout.js` | 1,414 |
| Layout editor (drag to rearrange) | `layoutedit.js` | 453 |
| Video panel: stream recovery, reveal animations | `panels/video/*` | 1,063 |
| Characters, skills tree, plan and points, fighting, loot rules | several | about 2,630 |
| First-run setup wizard | `web/setup.js` | 533 |

**Recommendation inside the architecture:** before porting a page, move its decision logic into Go on the server and send a ready-to-draw view model (tooltip lines with colour roles, sorted vault rows). Both UIs then draw the same data, the Go logic gets ordinary unit tests, and the native client stays thin. This costs 3 to 5 agent-weeks (U) spread over the pages, and it improves the web UI too. It does change `internal/watch`, which is inside the ship digest.

### 3.4 The compatibility promise on a native UI

| Contract (design system section 0 and 6) | Maps to native? |
|---|---|
| Layout manifest `watch.layout/1` (slots, bands, columns) | Yes. It is JSON with no web terms; the native shell loads the same file |
| Panel manifest `watch.panel/1` (id, band, size, endpoint, poll, unlock) | Yes for the data. The implied `panel.js` and `panel.css` are web only: native needs a registry from panel id to a Go renderer. An id with no renderer shows a placeholder with "open in browser", which keeps "old manifests keep loading" true |
| Token names (colours, type, space, motion) | Only if the tokens move to one shared data file that generates both the CSS and the Go theme. Otherwise the two UIs drift |
| Stable data attributes (6.3) | No native meaning. Tests that use them do not transfer |
| Endpoints | Unchanged and shared |
| "New features ship as new panels" | Each new panel now needs two renderers, or the native window shows the placeholder |
| The layout editor | Rebuilt natively (M-size), or it stays a web page |
| Tests | `internal/watch` has 202 test files, 57 of which run page scripts under node (V). None of them test a native renderer. Native panels need their own golden image tests (section 2) |

## 4. Scope and effort

### 4.1 Inventory (V for counts, from [data/nativeui-surfaces.tsv](data/nativeui-surfaces.tsv); sizes and risk are my judgement)

| Surface | Script lines | Size | Data as JSON today | Risk |
|---|---|---|---|---|
| Widget kit: theme from tokens, text styles, buttons, sheets, confirms, toasts, tooltips, scroll, focus and keyboard order, drag and drop | new | L | n/a | High: everything else stands on it |
| Shell: bands, placement, breakpoints, nav, fetch scheduler, event stream | 1,873 | L | yes | Medium |
| Cockpit panels, simple (17 of the 29: status line, meters, counters, log, tally, health and so on) | about 1,100 | S each | yes | Low |
| Cockpit panels, complex: orders, needs-you, quest board, journey, onboarding | about 1,580 | M each | yes | Medium |
| Maps (three canvas panels) | 1,368 | M | yes | Medium |
| Video panel with reveal animations | 1,063 | M | JPEG stream | Medium: window left open all day |
| Gear page with tooltips, drag and drop, sets, merc | 2,533 | L | yes; tooltip logic in JS | High |
| Vault: tabs, filter, sell, identify, tidy, cube, shop, recipes | 3,844 | L | yes; logic in JS | High |
| Skills tree, plan and points, fighting (loadout lanes, words) | 1,527 | M, M, M | yes | Medium |
| Characters | 783 | M | yes | Low |
| Return screen, Policy, Hall of Fame, Pacts | Go templates, about 3,300 Go lines | M each | yes | Low to medium |
| Settings, update, support bundle, pause and reset | 846 | S to M | yes | Low |
| Loot rules editor | 321 | M | yes | Medium: text editing |
| Layout editor | 453 | M | yes | Medium |
| Setup wizard and login | 533 plus templates | M | yes | Medium: folder picking |
| Stream overlay, phone view | stay web | - | - | - |

### 4.2 Milestones

Velocity assumption: the repo merges about 10 reviewed cards a day across all lanes, each through preflight and a merge queue slot of about 12 minutes. A UI lane of two agents realistically lands 3 to 4 UI cards a day, and native UI cards need a golden image each. I count 110 to 160 cards to parity (U).

| Milestone | Ships | Agent-weeks (U) | Odds of landing in range |
|---|---|---|---|
| N0 | Spikes S1 to S4; decisions | 1 | 90% |
| N1 | `didle-ui` for one system: widget kit v1, shell, Live cockpit with the 17 simple panels, video, orders, needs-you, quest strip. Read-mostly. Everything else opens the browser | 3 to 5 | 70% |
| N2 | Gear and Vault with tooltips and actions, after their logic moves server-side | 5 to 8 | 55% |
| N3 | Parity: skills, plan, fighting, characters, quest board, maps, return, policy, hall, pacts, settings, update, support, onboarding, layout editor, setup wizard | 7 to 11 | 45% |
| N4 | Three systems packaged and signed, golden tests on each, keyboard pass, native window becomes the default "Open" | 3 to 5 | 50% |
| **Total to parity** | | **19 to 30** | 50%; 30% that it runs to 45; 20% abandoned before N3 |

Calendar: 3 to 5 months with two UI agents, set by owner looks, night soaks and signing runs rather than by typing speed.

**After parity:** every UI feature costs roughly 1.6 to 1.8 times what it costs now (U), for as long as both UIs exist.

### 4.3 What an agent can and cannot verify

| Check | Without a person? |
|---|---|
| Panel renders correctly from a fixture (golden PNG), Linux | Yes (V: headless, no display, 0.1 s) |
| Same on the Mac | Yes over ssh (V) |
| Same on Windows | U. The Wine run works (V) but is not Windows |
| A real window: opens, resizes, scrolls, takes clicks and keys, Linux | Yes on a private virtual display (V) |
| A real window on the Mac | No over ssh (V: both Gio and Ebitengine fail). Needs a logged-in GUI session, a display or a dummy plug, and a screen recording grant |
| A real window on Windows | Not attempted today. The first plan found the lab's Windows session has no desktop |
| Feel: scroll smoothness, font weight on a real screen, HiDPI | Owner look |

## 5. The standard-library-only rule and go.mod

Today: `go.mod` has no `require` block (V), AGENTS.md says standard library only and no cgo, and `go.mod` and `go.sum` are inside the ship digest (V `docs/process/ship-digest.md`).

| Structure | Effect | Verdict |
|---|---|---|
| Add the toolkit to the root `go.mod` | Ends the rule for the whole repo; moves the ship digest for every binary; every agent's builds fetch GUI modules | No |
| **A nested module**, for example `ui/` with its own `go.mod` and `go.sum`, same repository | The root module's `./...` does not include a nested module (standard Go behaviour; U for this repo's own scanners), so bot builds, vet, tests and the digest are untouched. One merge queue, shared fixtures | **Recommended** |
| A separate repository | Cleanest wall; loses the one-queue flow and same-commit fixtures | Second choice |

Rules I would attach:

1. The UI module talks to the bot only through the HTTP API. It does not import the bot's packages. Version skew is then a contract question, not a build question.
2. Dependencies are an allowlist written in the ADR (for Gio: `gioui.org`, `gioui.org/shader`, `go-text/typesetting`, `golang.org/x/{image,sys,text,exp/shiny}`, `godbus/dbus`; V from the spike's `go.mod`). A card may touch `ui/go.mod` only with a key the coordinator sets, like `allow-adr`.
3. Pinned by `go.sum`, built with `-mod=readonly`. Vendoring is optional; it makes review of updates possible but adds a large tree.
4. `THIRD_PARTY.md` and the bundle's `licenses/` gain the new notices. Gio is Unlicense OR MIT, the text shaper Unlicense or BSD, the `x/` modules BSD (S): all can ship in a GPL-3.0-or-later bundle. The UI is a separate process and both sides are GPL anyway, so linking is not a question.
5. `tools/ci/check.sh`, ownscheck and leakcheck must be taught the second module (U how much; S4 finds out). gofmt and vet run per module.
6. cgo is allowed in `ui/` only. The Mac binary is built on a Mac (the release workflow already has a `macos-15` job, V `.github/workflows/didle-release.yml:47`); the Linux binary needs X11, Wayland, xkbcommon and EGL headers at build time and links those libraries at run time (V: `ldd` of the spike). Windows cross-builds with no C compiler (V).

This needs an owner decision and an ADR that amends AGENTS.md "Where you work" and ADR 0032 D1 ("no cgo") and D5.

## 6. Platform reality

| | macOS | Windows | Linux |
|---|---|---|---|
| Gio backend | Metal (V: links Metal, AppKit, QuartzCore) | Direct3D 11 (S) | GL ES or Vulkan over Wayland or X11 (V/S) |
| Build | cgo and Objective-C; on a Mac only (V: cross build fails) | pure Go, cross-built (V) | cgo; system headers |
| Binary | 8.2 MB (V) | 8.6 MB (V) | 10 MB (V) |
| Signing | One more Mach-O inside the notarized app. Gio's own packager supports signing and notarization (S); ours would go through the existing scripts. Hardened runtime with Metal: U until S1 | Unsigned today; SmartScreen as before. A signed exe matters more once there is a window | n/a |
| No-GPU machines | n/a | U. Gio has no software path; Ebitengine can use WARP (S). Remote desktop and VMs are a real risk for Gio | software GL works (V) |
| Tray, menu bar | The Swift helper stays and starts the window. Gio has no menu bar API, so the app menu is minimal | The Go tray helper stays | The D-Bus tray stays; GNOME still needs an extension |
| File dialog | not in Gio core; companion package or the helper | same | same; portals |
| Seen by an agent | headless yes; window no (V) | nothing real yet | yes |
| What the update does | The UI binary lives in the working copy and updates with the bundle, unlike the helper sealed in the app. Whether a self-updated, non-notarized binary may open a window under Gatekeeper is U; today's working-copy binaries already run that way | as the bundle | as the bundle |

"Identical" costs one build path per system and gives no help with tray, menus, dialogs, notifications or signing. Those stay platform code, as they are now.

## 7. Alternatives that are "identical and not Electron", compared honestly

Under the owner's relaxed definition (content only, chrome excluded):

| Option | What the owner gets | Identical? | Effort to friend quality (U) | Odds | If it fails |
|---|---|---|---|---|---|
| **W. Same web UI in each system webview**, with fonts bundled, controls and scrollbars custom-styled, and a rendering-diff test | A window per system around today's UI. Nothing bundled, so not Electron | To the eye, probably. Not to a pixel test: WebKit (macOS, Linux) and Chromium (Windows) rasterise text differently | First plan's 4.5 to 6.5, plus 1 to 2 for fonts, styling and the diff rig: **5.5 to 8.5** | 60% | Little lost: the fonts and styling improve the web UI anyway |
| C. One bundled engine that is not Electron (CEF) | Same engine everywhere, so truly the same pixels | Yes, strictly | 6 to 10, then an engine update every few weeks for ever | 60% | 106 to 262 MB per system (S, CEF build index) and a permanent update duty. This is Electron without Node; I would not call it "not Electron" |
| Servo, Ultralight, Sciter | - | - | - | - | Servo calls itself a prototype (S); Ultralight and Sciter are paid or closed (S). No |
| **G. Go-native GPU UI (the owner's choice)** | A new UI, same on every system within anti-aliasing | Yes within 3.4% / 13 (V) | **19 to 30** to parity; 3 to 5 for the first useful window | 50% to parity; 70% for N1 | N1 lost (3 to 5 agent-weeks), minus what transfers: token handoff, shared tokens, server view models, the GUI rig |
| **H. Staged hybrid** | N1 native Live window; deep pages in the browser or a webview until each is ported | Native part yes; web part as W | 3 to 5, then page by page | 70% for the first step | Stop after any step; nothing is stranded |

**What the relaxed definition does to my recommendation.** Before the clarification, a strict reading of "identical" ruled W out, and the choice was between C (heavy) and G (long). With chrome excluded and "identical" meaning what a person sees inside the window, W moves from "does not qualify" to "probably qualifies", at roughly a quarter of G's cost and without a second UI to maintain. I therefore no longer think G is the cheapest way to meet the stated requirement. I think W is, and G is justified only by reasons other than "identical":

- the owner wants no web technology in the product at all;
- a game-like feel (custom drawing, animation, instant input) that a web page in a webview will not give;
- a strict pixel-level guarantee that can be tested in CI;
- memory: a webview content process is typically a few hundred MB (U); the Gio spike window's own share is far smaller (U, to measure in S2).

Those are legitimate, and they are the owner's to weigh. What I would not do is commit to G's 19 to 30 agent-weeks before S3 has shown the owner two pictures side by side: our Vault in WebKit against Chromium with bundled fonts, and the same scene in Gio on two systems, each with its difference figure.

Honest weaknesses of W, so it is not oversold: the first plan's risks all remain (WebKit defects in our pages, a window left open all day, Windows unseen); Linux has no dependable system webview, so Linux stays browser-based and is "identical" only by using a Chromium-family browser; and text will never be the same bytes.

## 8. Spikes (each at most one agent-day, scratch only, outside the repo)

Done today (S-A, part of S-B): the three hello programs, the grid and tooltip, sizes, start times, headless PNG, determinism, cross builds, the Mac headless render. Results in section 1.1.

| # | Spike | Commands (sketch) | Pass or fail | Decides |
|---|---|---|---|---|
| S1 | Gio window on a real Mac session, signed and notarized. Build the spike on the lab Mac, wrap it in a minimal app bundle, sign with the existing identity, notarize once (owner approval), launch it from the logged-in session with the `.command` drill pattern, capture the window | `go build` in a scratch module on the lab Mac; `tools/macsign.sh` on a scratch copy; `screencapture -l <window id>` | Window opens from a double-click; notarization accepts a Metal Go binary with no new entitlement; capture matches the headless PNG within the section 2 tolerance at scale 2 | Go or no-go for Gio on macOS; whether window drills are possible without the owner |
| S2 | One real slice in Gio and in Ebitengine: the hero status panel, the orders panel and the Gear tooltip, drawn from JSON recorded off the simulated runner (`/api/uptime`, `/api/orders`, `/api/inventory`) | scratch module per toolkit; fixtures saved with `curl` from a simulated instance; headless PNG; `pngdiff` across Linux, Mac, Wine | Looks like the web version side by side; cross-system difference inside tolerance; idle CPU with a static scene under 1% of a core for Gio (measure Ebitengine too); lines of Go per panel recorded | Toolkit choice; the per-panel cost that section 4 guesses |
| S3 | The webview number. Render 6 web fixtures (Vault with tooltip, Gear, cockpit) in a WebKit engine and a Chromium engine with one bundled font and the scrollbar styled, same window size, and run `pngdiff` | the existing screenshot rig (`tools/uishots`) with both engines on the worker host; a scratch copy of the pages with an `@font-face` added | A figure and a picture pair to put beside Gio's 3.4% / 13. My guess: 10 to 25% of pixels in text-heavy scenes, layout equal (U) | Whether W satisfies the owner's eye; the main input to decision D2 |
| S4 | Second module dry run. In a scratch clone, add `ui/go.mod` with the Gio requirement and a hello program; run the repo's own checks | `tools/preflight-local.sh`, `go vet ./...`, `go run ./cmd/leakcheck -mode fail`, `go run ./cmd/effcfg --digest --short` before and after | Root checks and the ship digest are unchanged; list every script that needs to learn about the module | The size of section 5's rule change |
| S5 | Windows, real. Run the cross-built Gio and Ebitengine spikes in an interactive Windows session, including one over remote desktop | read the lab notes for the Windows machine first; a scheduled task in the interactive session | Window opens; headless PNG produced; works over remote desktop or fails cleanly | Gio's no-software-path risk on Windows; whether Ebitengine's WARP mode is needed |
| S6 | Server view model for the tooltip. Port `inventory-tip.js` `build()` to Go in a scratch branch and have the JS draw the server's lines | scratch worktree, node tests of the page | Web tooltip unchanged for the fixture set | Cost and safety of moving logic server-side (section 3.3) |

Run S2, S3, S4 and S6 first; they need no owner time. S1 and S5 each need one approval or one session.

## 9. Recommendation and decisions

### 9.1 Recommendation

1. **Go-native: yes, but staged, and only after S3.** I disagree with committing to the full rewrite now. The evidence: 19 to 30 agent-weeks against 5.5 to 8.5; a permanent second UI; a pre-1.0 toolkit with one main author; no screen reader support, where the web UI has tested contrast, names, focus and keyboard order (V `docs/ui-design-system.md` section 17). Under the relaxed definition the webview route probably meets the requirement.
2. **If Go-native, use Gio.** Event-driven, real layout and text input, headless rendering proven on two systems, permissive licence, small. Accept cgo on two systems, confined to the UI module. Keep Ebitengine as the fallback if S5 shows Gio cannot run on GPU-less Windows sessions or if the cgo Mac build becomes a release burden: it is pure Go on all three and was the most pixel-stable (0.12%, max 1), at the price of a game loop and no widgets. Not Fyne.
3. **First milestone N1:** a native Live window on the Mac (the owner's stated first system), read-mostly, in a nested module, started by the menu bar helper, with the browser one click away for everything else. Ships no earlier than the release after 0.1.7 and never blocks a gate.
4. **Move logic server-side as pages are touched** (section 3.3), whichever path wins. It pays for itself in both.

### 9.2 Kill criteria

| # | Stop and fall back to the webview window (first plan) if |
|---|---|
| K1 | S1 fails: the Gio binary cannot be notarized or cannot open a window from the app bundle |
| K2 | S2 shows the cross-system difference outside tolerance on real panels, or a static Gio window costs more than 2% of a core |
| K3 | N1 overruns 8 agent-weeks |
| K4 | After two weeks with N1 the owner still opens the browser more than the window |
| K5 | A Gio minor release breaks the build twice within N1 to N2 and each costs more than 2 agent-days |
| K6 | UI work costs a release night twice (same rule as the first plan's K4) |

Cost of failure at K3 or K4: 3 to 8 agent-weeks, of which the token handoff, shared tokens, server view models and the GUI drill rig carry over to the webview route.

### 9.3 Cost to current priorities

| Priority | Effect | Tag |
|---|---|---|
| 0.1.7 cut | None; spikes are scratch only and nothing merges before the cut | condition |
| Config hash | Unchanged: no knob or plan table is involved | V `docs/process/ship-digest.md` |
| Ship digest (report-only in 0.1.8, blocking from 0.1.9) | A nested `ui/` module is outside the three digest roots and outside the root `go.mod`, so the UI binary does not move it. The token handoff (`cmd/didlebundle`), any view-model endpoint and any shared-token change in `internal/watch` do. Land those in releases that re-soak anyway | V for the rule; U until S4 |
| Soak and gate evidence | Not invalidated by the UI binary: the bot, tap and engine are the same bytes. New: a window-open soak per release that changes the native UI (memory slope, video) | U cost: one night |
| 0.1.8, 0.1.9 | N1 competes for the lab Mac's time and for owner looks, not for code. Keep the UI lane to two agents | recommendation |
| Release job | One more build per system; the Mac one needs cgo on the Mac runner; Linux needs GUI headers in CI | V/S |

### 9.4 Decisions for the owner

| # | Question | My recommendation |
|---|---|---|
| D1 | Is "identical" this: same layout, fonts and colours inside the window, checked by golden screenshots of the client area, with a stated tolerance for anti-aliasing (5% of pixels, 16 of 255), chrome excluded? | Yes. No option can promise equal bytes |
| D2 | After seeing S3's pictures: webview window (W), Go-native (G), or staged hybrid (H)? | H if the owner wants native for feel or for no web tech; W if "identical to the eye" was the whole goal |
| D3 | May the repo gain a second Go module (`ui/`) with an allowlisted set of dependencies and cgo, the root module staying standard-library-only? Needs an ADR amending AGENTS.md and ADR 0032 D1 and D5 | Yes, only if D2 is G or H |
| D4 | Toolkit | Gio; Ebitengine as the named fallback; decide finally after S2 and S5 |
| D5 | The native window will have no screen reader support for the foreseeable future. Acceptable? | Owner's call. The web UI stays available as the accessible route |
| D6 | Does the web UI stay as the phone, LAN and stream view, and therefore does every new panel get two renderers? | Yes to the first. For the second: allow the native window to show an "open in browser" placeholder for panels it has not got yet |
| D7 | First system | The Mac, as the owner said. Note that the Mac is where a window is hardest for agents to see |
| D8 | May a GUI session be prepared on the lab Mac (logged in, a display or dummy plug, screen recording grant) and an interactive session on the lab Windows machine? | Yes. Without them, window behaviour is verified by the owner per change |
| D9 | Which open-licence typeface stands in for the game's? | Pick two candidates in S2 and let the owner choose by picture |
| D10 | Should the UI's decision logic move into the server as view models (section 3.3)? | Yes, page by page, in re-soaking releases |
| D11 | Unison is the one toolkit that has everything (pure Go, screen readers, CPU fallback) but its licence forbids GPL combination. Ask its author about relicensing? | No for now: months old, one author. Revisit in six months |

## 10. Not verified, and dead ends

- Real Windows was not touched. The Wine figures are Direct3D translated to OpenGL on Linux.
- No real window was seen on the Mac: both toolkits fail to open one over ssh (Gio panics in `app.Main`; Ebitengine reports "no monitor was found"). Headless rendering there is V.
- Idle CPU, real-GPU memory and frame times were not measured; the window figures are software GL on a loaded host.
- The toolkit survey rows are S: fetched by a research subagent today, spot-checked only where the spikes overlap (cgo per system, licences in `go.mod` trees, versions).
- The webview pixel difference is a guess until S3.
- That a nested module leaves this repo's scanners and digest untouched is standard Go behaviour but U here until S4.
- Whether a nested module may import the root module's `internal` packages was not tested; the plan does not rely on it.
- Effort figures are estimates from line counts and this repo's card rhythm, not from a measured native panel. S2 replaces the guess with one number.
- Side effect to report: building on the lab Mac made its Go download the 1.27.3 toolchain into its module cache. The scratch directory there was removed.
- Dead end: Ebitengine cannot render with no display at all on Linux (it needs at least a virtual one).
- Dead end: Fyne without cgo.
