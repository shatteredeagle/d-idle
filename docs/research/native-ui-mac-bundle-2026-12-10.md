# Native UI inside the Mac app: bundle, signing, update, tests, milestones (2026-12-10)

> status: research (card macbundle). Inputs: the three bake-off entries (docs/research/bake-off-flutter-2026-12-10.md, bake-off-gio-2026-12-10.md, bake-off-slint-2026-12-10.md), the plan docs/research/standalone-native-ui-plan-2026-12-10.md. Tags: V = read in this tree (file:line given) or measured in a bake-off, S = secondary or recalled from the bake-off docs, U = unverified, from memory or not run. Target: macOS 15+, Apple silicon, the 0.1.6 rc. No Mac was touched for this doc.

## 1. How the .app is built and signed today

Layout (V tools/macapp.sh:63-100, release/macos/Info.plist.in):

```
d.idle.app/Contents/
  Info.plist                 id app.didle.app, LSUIElement=true, min macOS 15.0, utilities category
  MacOS/d.idle               Go launcher (cmd/didleapp), arm64, CGO off  (CFBundleExecutable)
  MacOS/d.idle-menubar       Swift menu bar helper (release/macos/menubar/main.swift), swiftc -O
  Resources/AppIcon.icns
  Resources/bundle/          a whole d.idle bundle folder: didle, bin/d2bot, bin/d2dview, d2d/d2d + d2d/lib/*.dylib,
                             licenses/, VERSION, BUILD (never data/: macapp.sh dies if data/ exists)
```

Signing (V tools/macapp.sh:121-135, tools/macsign.sh:78-96), inside-out:
1. `macsign.sh --sign-only` over `Resources/bundle`: finds every Mach-O with `file`, signs dylibs first, then executables, each `codesign --force --options runtime --timestamp --sign <Developer ID Application>`. Entitlements are passed only if the plist has an active key.
2. `d.idle-menubar` signed with `--identifier app.didle.app.menubar`; then `MacOS/d.idle`; then the app itself. Then `codesign --verify --deep --strict`.
3. Notarize (V macapp.sh:150-156): `ditto` zip of the app, `notarytool submit --wait`, `stapler staple`, `spctl -a -vvv -t exec`. The dmg is built from the stapled app (+ `/Applications` link + README), signed, notarized and stapled separately (macapp.sh:160-190).

Hardened runtime entitlements: NONE active, on purpose (V release/macos/entitlements.plist:5-19). Go programs need none, d2d's dylibs are signed with the same identity so library validation passes. The file lists, in order, what to add if a binary dies at start (disable-library-validation, allow-dyld-environment-variables, JIT keys). Whether the signed d2d runs without any was U when written; 0.1.5 soaked signed on the Mac (V docs/releases/0.1.6.md:70), so the empty set works for the current five binaries.

Who launches whom (V):
- Double-click runs `Contents/MacOS/d.idle` (cmd/didleapp/main.go:2,55-70). On first run it copies `Resources/bundle` to `~/Library/Application Support/d.idle/bundle` (the "working copy"), refreshes it when the app carries a newer VERSION or, on equal VERSION, a different `BUILD` stamp (cmd/didleapp/install.go:36,135-146), records the helper path in `<support>/menubar-path` and starts `d.idle-menubar --didle <working didle>` (cmd/didleapp/menubar.go:30,46), then `syscall.Exec`s the working copy's `didle` or runs `didle --background --open` (main.go:84,115). The launcher stub exits within a second; LSUIElement keeps it out of the Dock.
- The helper is a renderer of `didle tray model --json`; every row runs a `didle` subcommand (main.swift:5,43-60,423-440). "Open d.idle" runs `didle open` (main.swift:266 for the notice click), which waits for `watch.token` and the dashboard, then opens `http://<dashboard>/?token=...` in the default browser (cmd/didlebundle/background.go:97-122). Quit of the icon does not stop the hero. One helper per user via `flock` on `<support>/menubar.lock` (main.swift:37-39).
- Login item: a LaunchAgent `app.didle.launcher` in `~/Library/LaunchAgents` (cmd/didlebundle/autostart_launchagent.go:12-15), written by `didle autostart on` or the "Start at login" menu row.
- DATA: `~/Library/Application Support/d.idle/bundle/data` (saves, settings, `watch.token`) (V docs/releases/0.1.6.md:13; layout.go relData). It sits inside the working copy, outside the signed app, so an update never replaces it.

## 2. What a native UI binary changes

Common to all three (the plan's name is `didle-ui`, a separate program talking to the loopback API, V standalone-native-ui-plan-2026-12-10.md:117-127):

| Question | Answer |
|---|---|
| Where does it go | Under `Contents/Resources/bundle/` (the working-copy tree), e.g. `bin/didle-ui`, next to `bin/d2bot` and `bin/d2dview`. NOT in `Contents/MacOS`: the helper and the launcher find their siblings in the working copy, and an update (didle --update) replaces the working copy, not the app (U for update of the .app itself, V that the swap works on the working-copy tree: docs/standalone-update.md:9-11). |
| Is it required | No. `FindLayoutOS` checks only bot, tap and d2d (V cmd/didlebundle/layout.go:55). A missing `didle-ui` must fall back to the browser (design rule, not code yet). |
| Signing | Picked up for free if it is a Mach-O under `Resources/bundle`: macsign.sh signs every Mach-O it finds (V macsign.sh:60-70). Hardened runtime on. Entitlements: none expected for Slint and Gio (Metal and Cocoa need none, S); a Flutter engine may want `allow-jit` only in debug (U). Add a key only after a failing run, one at a time (entitlements.plist order). |
| Notarization | One more file in the same zip; no extra step. A nested `.app` also works if signed inside-out with a `Developer ID` identity and the zip is submitted whole (S: Apple rule; not run here). |
| Signed manifest | `MANIFEST.json` lists one asset per OS/arch: name, sha256, size, unpacked_size of the whole archive (V internal/didleupdate/manifest.go:62-69). It does NOT list files. A new binary inside the tar.gz is covered by the archive hash with no manifest change. Only `unpacked_size` grows (disk-space check uses it, U). |
| Extractor limit | `ExtractTarGz` takes regular files and directories only (V internal/didleupdate/extract.go:232-233): symlinks and hard links are refused. This matters for Flutter (below). |
| BUILD stamp trap | macapp.sh:101-106 hashes only `didle` plus the bot lines of VERSION. A change to `didle-ui` alone, same VERSION, would NOT refresh an installed working copy. Fix: include `bin/didle-ui` (or the whole bundle tree) in the hash. This is the one concrete code change the bundle needs. |
| Process hygiene | `orphans*.go` and the stop chain know bot, tap and engine by path (V orphans_ps_test.go:9-12). `didle-ui` must be added so `didle stop` and orphan sweeps see it, or it must be a process that never outlives the helper (preferred: it exits when its parent connection drops). |

Crash handling, multi-window, close behaviour (design, U until built): the UI is a child started by the helper (or `didle ui`), never by the bot. A crash only ends that process; bot, tap and engine are separate children of the launcher chain (plan line 122). A second "Open window" must raise the first: a lock file `<support>/ui.lock` with `flock` like the helper's (main.swift:37), second instance sends a raise request (or just exits 0 after `open -a`-style activation). Closing the window quits `didle-ui`; the helper stays; the hero keeps playing. If the UI crash loops, the helper falls back to the browser after two quick exits.

Token and URL handoff: today the token lives in `data/watch.token` and travels in the URL query that `didle open` builds (V background.go:108-117). A native client should not parse a printed URL. Options: (a) `didle ui` reads the token file itself and execs `didle-ui` with `DIDLE_UI_ADDR` and `DIDLE_UI_TOKEN` in the environment (not argv: argv shows in `ps`; the plan says "without printing it", V plan line 127); (b) the UI reads `watch.token` directly (same user, 0600; V access.go:137-147 creates it 0600). (a) keeps one code path with the browser. Writes: the answer listener checks origin and content type (V plan line 127), so the native client must send what it expects or get its own loopback credential; that is server code in the ship digest (plan line 330).

### Flutter (V bake-off numbers; Mac build not run, U)
- `flutter build macos` makes `<name>.app` with `Contents/Frameworks/FlutterMacOS.framework` and `App.framework` (S, recalled). Embedding: ship it as a nested `d.idle-ui.app` or as `Resources/bundle/ui/` and have the helper `open -a` or exec its inner binary. A nested app is the natural form.
- Framework bundles use symlinks (`Versions/Current`, `Resources`), S/U. The update extractor refuses symlinks (extract.go:233), so either the extractor learns to accept relative in-tree symlinks (a security-sensitive change in a signed-update path) or the framework is flattened (breaks codesign structure, U). This is the largest Flutter-specific cost.
- Size 23 MB Linux release (V bake-off-flutter:37), Mac similar order (U). Universal: Flutter builds arm64 or universal on a Mac only, no cross-compile (V bake-off-flutter:60). Needs a Mac in CI, which the project already has for signing (`mac-sign` job, V docs/releases/0.1.6.md:89-91).
- Startup: engine start plus first frame, hundreds of ms (U). RSS about 300 MB with software GL (V line 36); on a real GPU lower (U).
- Notarization: nested app plus frameworks, all signed with the same identity; hardened runtime, no entitlements expected for release (U).

### Slint (V Linux and lab Mac builds)
- A Rust binary, 26.4 MB with the window, FemtoVG and AccessKit, 15.3 MB headless (V bake-off-slint:37). Built and rendered on the lab Mac arm64 (V bake-off-slint:22-24), so arm64 works. Universal (arm64 plus x86_64 via `lipo`) is not needed: the app is Apple silicon only (V docs/releases/0.1.6.md:81, Info.plist.in LSMinimumSystemVersion 15). Rust toolchain is a second toolchain in CI (U cost). Cross-build from Linux is not shown (U); build on the Mac runner.
- Plain Mach-O, no symlinks, no frameworks: drops into `bin/` and macsign.sh signs it. Best fit for the bundle and the extractor.
- Window mapped in 0.55 s (software) to 1.0 s (FemtoVG) on the loaded Linux host, RSS 40 MB software (V line 38). Mac window start U.
- Licence: GPL-3.0 option fits (V line 67). Cold start to PNG on Mac 0.05 to 0.07 s (V).

### Gio (V lab Mac build)
- Go with cgo on macOS (needs Xcode command line tools), `CGO_ENABLED=0 GOOS=darwin` fails (V bake-off-gio:72). 7.9 MB stripped macOS arm64 (V line 35). So it cannot come from the Linux release job; it builds on the Mac signing runner. It must live in a nested module: cgo and third-party modules stay out of the three ship-digest roots (V plan line 123), and AGENTS.md allows only the standard library in the root module.
- Universal: Go can build both with cgo on a Mac (`GOARCH=arm64` and `amd64`, then `lipo`, S) but arm64 only is enough. Plain Mach-O, signs like the Go launcher; hardened runtime needs no entitlements (S).
- No screen reader on desktop (V bake-off-gio:64); window not opened over ssh (V line 72). Cold start to PNG 155 ms on the Mac (V).

Summary: Slint and Gio drop into `bin/` as one signed file; Flutter brings a framework tree with symlinks that the updater refuses.

## 3. What the Swift helper needs

Small (V: main.swift is 502 lines and only renders the model, so the decision lives in Go):
1. The model (`didle tray model --json`, docs/tray-model.md) gets one row `open_window` with action `argv: ["ui"]`, shown only when `bin/didle-ui` exists and not on a headless host. The Swift side needs NO new case: `perform` already runs any argv (main.swift:421-440). Row text from the model, so Windows and Linux front ends get it too.
2. `didle ui` (Go, in cmd/didlebundle): wait for token and dashboard as `cmdOpen` does (background.go:107-117), take the UI lock, start `bin/didle-ui` with address and token in the environment, return at once. On a missing binary or two quick exits, call the browser path.
3. The notice click (main.swift:266) keeps opening the browser or switches to `ui` by the same setting. A setting `ui.prefer_native` (default off until the Neo check passes) decides which one the plain "Open d.idle" row uses.
4. Tray model tests in Go cover the row (tray_model_test.go exists, V); no Swift change means no swiftc rebuild of the helper for the first milestone.

## 4. Tests without a GUI session, and the verification gap

Without a display:
- Golden pictures through each toolkit's own headless renderer: Slint software renderer, byte-identical Linux to Mac for two of three views, 20 pixels off by 1 level on the third (V bake-off-slint:22-28); Gio 0.3 s render, identical twice, 37 to 41 percent of pixels differ Linux to Mac by 1 to 2 levels (V bake-off-gio:37-44); Flutter `flutter test` goldens, sha256 identical across runs on one host, 5.8 percent differ Linux to Mac (V bake-off-flutter:32,41). Rule: goldens are per OS, compared on the same OS, with a tolerance for cross-OS.
- Over ssh on the lab Mac (V: the Gio and Slint headless renders ran there; docs/research/standalone-native-ui-plan-2026-12-10.md:220): build, render PNG, compare. This tests the Mac binary, Metal or software path, and fonts. It does not open a window.
- Bundle mechanics without a GUI (existing, V): `tools/macapp_test.sh`, `macsign_test.sh` (ad hoc), `codesign --verify`, `spctl` on the notarized app, extract-and-verify of the tar.gz through `internal/didleupdate` tests. Add: a test that the updater accepts an archive containing `bin/didle-ui` (offline fixture), and a BUILD-stamp test that changes when only `didle-ui` changes.
- API contract: the client against a fake d2bot (httptest), including token rejection and the answer-listener origin rule.

The gap: a real window needs a GUI session (WindowServer), and the Mac mini over ssh has none (V: Gio window cannot open over ssh, plan line 29). What a window adds that headless cannot show: input (click, hover, keyboard, IME), Retina scaling and resize, the Metal swapchain on a real display, Gatekeeper and quarantine on first launch of the notarized app, activation from the menu bar helper, Mission Control spaces. Options:
- A. Auto-login plus VNC or Screen Sharing on the Mac mini, with a screenshot tool run inside that session (`screencapture` from a launchd agent in the user domain). Gives agents a loop; needs the owner to enable auto-login (a security decision, U) and a virtual or dummy display if headless.
- B. The owner's Neo for the final check: the "Open window shows Live" acceptance, recorded as screenshots plus a short checklist. Always needed for notarized-quarantined first launch (download the dmg, as a user would). Cheap, human in the loop.
- Recommendation: B for acceptance, A for the development loop of milestones M3 to M5. Until A exists, treat window behaviour as U in every card result.

## 5. Milestones, "Open window shows the Live view from the real API on the Neo"

Effort in agent-days (1 agent-day of one Sonnet worker plus review; U for all, scaled from the bake-off times and plan lines 205 and 273, which give 3 to 5 agent-weeks for the first useful window including the widget kit). The Live-only slice is smaller.

| M | Content | Slint | Gio | Flutter |
|---|---|---|---|---|
| M0 | Decision, nested module layout, CI job on the Mac runner builds the binary | 1 | 1 | 2 |
| M1 | Go side: `didle ui` handoff (env token), UI lock, tray row, browser fallback, BUILD stamp fix, orphan and stop-chain entry, tests (toolkit independent) | 3 | 3 | 3 |
| M2 | Bundle: macapp.sh puts the binary in `bin/`, signs, notarizes; archive and manifest tests; updater accepts it | 1 | 1 | 4 (symlink rule or flatten, nested app signing) |
| M3 | API client (hero, status, orders, log; read-only) against a fake and the real API on the Mac mini | 2 | 2 | 2 (Dart client, no Go reuse) |
| M4 | Live view from the bake-off, wired to data, resize, theme tokens shared with the web CSS | 4 | 5 | 4 |
| M5 | Mac session rig (option A) and the Neo drill: dmg install, Open window, token handoff, close window, crash the UI on purpose, hero keeps playing, open twice | 2 | 2 | 2 |
| Total | | about 13 | about 14 | about 17 |

Toolkit notes that move the numbers: Gio reuses the Go core client types and needs no second language (V plan), but has no accessibility on desktop; Slint adds Rust and a `.slint` language, with the smallest memory and a measured software-renderer window (V); Flutter adds Dart and the framework-symlink problem. The owner picks on the pictures; this doc only says Slint and Gio fit the existing bundle with one file, and Flutter needs updater and signing work first.

## 6. Open questions

- Does the owner want the first native build to live in the signed app (this doc) or as an optional download? The updater path above assumes in-app.
- Mac session for agents (option A): owner decision on auto-login (U).
- Should the extractor ever accept symlinks? Only if Flutter wins; needs a security review of `extract.go`.
- Two items are code changes in the owner's lanes, not done here: BUILD stamp hash input (tools/macapp.sh) and the tray model row (internal/tray model, docs/tray-model.md).
