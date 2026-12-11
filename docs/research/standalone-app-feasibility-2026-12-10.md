# d.idle as one self-contained app: feasibility plan (2026-12-10)

> status: research for an owner decision (card standaloneplan, TASK-46100). Docs only: no Go, Swift or workflow change, no game run, nothing built, nothing pushed or posted. Builds on [standalone-app-2026-11-30.md](standalone-app-2026-11-30.md) and ADR 0032; where this doc and those disagree, those stand until the owner decides. Classic 1.14d only. Not legal advice where it reads licences.

Tags: **V** = read in this tree or the fork checkout today (path named) or run today (command named); **S** = one of our docs, or an outside page (URL given, fetched or searched 2026-12-10); **U** = unverified, from memory, or my estimate. Every effort figure is an estimate (U).

Units: one **agent-day** is one agent working one day on cards; an **agent-week** is 5 agent-days. The project merges many cards a day (V: `git log --merges --since=2026-12-02 | wc -l`), so agent time is not the scarce thing here. Calendar time below is set by three other things: night-window soaks, signing and notarization runs that need the owner, and looks at a real desktop.

## 0. Executive summary (one page)

**Verdict.** Feasible, and most of it is already built. "One self-contained app" is not one project; it is two very different ones, and the owner should pick the first and refuse the second:

- **A window around what exists (recommended, called B-native below).** The app gets its own window, a Dock or taskbar icon, no browser tab and no token link. The launcher, the bot, the engine and the web UI stay exactly as they are. On macOS this is a small addition to the Swift menu bar helper that already ships inside `d.idle.app`. About 1 agent-week for the Mac, 4 to 6 agent-weeks for Mac plus Windows at friend quality, Linux partly.
- **Literally one process (architecture C).** The engine linked into the Go program. 4 to 8 agent-weeks at least, a permanent tax on every upstream rebase, and it removes the crash and memory recovery the product depends on today. It buys nothing the player can see. I recommend refusing it.

**Where 0.1.6 already is.** On a Mac, a double-click on the notarized `d.idle.app` starts everything, puts an icon in the menu bar and opens the dashboard in the default browser with a token link (V: `docs/research/mac-installer-2026-12-04.md`, `docs/probes/mac-app-build5-2026-12-05.md`). The gap to "an app" is narrow and specific: the UI lives in a browser tab, there is no Dock icon, the first-run questions are a browser page, Windows is an unsigned zip nobody has looked at on a real desktop, and Linux is a tarball. My estimate is that 0.1.6 is 65 to 75 percent of the recommended end state on macOS, about 50 percent on Windows and about 40 percent on Linux (U).

**Three points where I disagree with the framing.**

1. "Instead of a service plus a web page" cannot be taken literally. d.idle is an idle game: the hero plays while nobody watches (60 minute check-in cap, ADR 0036). Something must keep running when the window is closed. The honest shape is a resident background app with a window, like a sync client or a VPN client. The "service" stays; it stops being visible.
2. The web UI cannot go away. It is 1.6 MB of hand-written JS, CSS and HTML (V: `find internal/watch/web web -name '*.js' -o -name '*.css' -o -name '*.html' | xargs cat | wc -c`), it is the phone and LAN view (ADR 0032 D6) and the stream overlay (`/watch?mode=overlay`). A native window shows the same pages. Rewriting them natively (architecture D) is months of work for a worse result.
3. The window is not what stands between friends and a good first evening. The 0.1.6 notes say the hero's progress through the acts is not proven by the release, Windows has never been run by a person at the desk, and the real update between two published releases has never run (V: `docs/releases/0.1.6.md`, Known issues). Shell work is worth doing, but as a side lane that never delays a gate.

**Top three risks.**

1. **Nobody can see the result.** Every shell feature is about look and behaviour on a real desktop, and the lab has no eyes there: the Mac drill had no screen recording permission, the Windows check ran in a session without a desktop, the Linux tray has never run on a real desktop, and the laptop checklist for 0.1.6 has not been run (V: `docs/probes/tray-quit-2026-12-05.md` "Not proven", `docs/probes/windows-hands-on-2026-12-05.md` section 1, `cmd/didlebundle/tray_linux.go` header, `docs/releases/0.1.6-neo-checklist.md` status line). Without a GUI drill rig, the work is either unverified or costs the owner a look per change.
2. **The web UI has only been proven in Chromium-family and Gecko browsers.** The Mac and Linux system webviews are WebKit. One WebKit-only login bug is already on record (V: `docs/watch-origin.md`, `Origin: null`). The size of the rest is unknown until a sweep (spike S2).
3. **Windows.** It is probably where most friends are (U, ask), and it is the least proven platform: unsigned (SmartScreen warning), no installer, tray never seen, and the only zero-dependency window there (Edge in app mode) may look like Edge rather than d.idle (U, spike S3).

**Timeline, honest odds (U).** Counting from an owner go, with the spikes run first:

| What | When | Odds |
|---|---|---|
| Mac: double-click, own window, Dock icon, no browser, no token link, beta quality | 2 weeks | 75% |
| Windows: signed, installer or portable, own window, seen on a real desktop | 5 to 6 weeks | 55% |
| Both at "hand it to a friend and say nothing" quality, first-run inside the window | 7 to 9 weeks | 45% |
| Linux beyond "tarball, tray, browser or Chromium app window" | not planned | - |

The gameplay gates (Andariel table, Act 3 to 5 validation, 8 h soaks) are more likely to decide the hand-over date than the shell is.

**Decisions needed** (details and recommendations in section 8): what "self-contained" means (window or one process); whether the hero keeps playing with the window closed; that the web UI stays as the remote view; which OS gets the window first; Windows code signing now; which helper technology is allowed on Windows; what Linux is for; whether a GUI drill rig may be set up on the lab machines; and in which release the first window ships.

**What I would do first.** Five spikes of at most one agent-day each (section 7), none of which touches shipped code or any gate evidence. Then the Mac window, after the 0.1.7 cut.

## 1. What exists today

### 1.1 The shipped shape (0.1.6 rc)

| Fact | Tag |
|---|---|
| One portable folder per OS: `didle` (launcher, `cmd/didlebundle`), `bin/d2bot`, `bin/d2dview`, `d2d/d2d` (the fork's engine, C++), `licenses/`, `SOURCE.txt`, `data/` created on first run | V `docs/standalone-bundle.md` "What it is" |
| Process chain: the launcher starts `d2dview` (the tap: video and the one control socket), then `d2bot --backend d2d --managed`, which starts `d2d` as its own child, saves and quits it. Stop order is bot, then tap. The bot runs as a supervisor plus a worker (two `d2bot` processes) | V `docs/standalone-bundle.md` Parts table; `docs/probes/mac-soak-0.1.5-final-2026-12-08.md` row 3 ("second d2bot process") |
| The engine runs headless: `SDL_VIDEODRIVER=dummy`, `SDL_AUDIODRIVER=dummy`. There is no game window. The picture the player sees is the video panel of the dashboard, fed from the fork's frame ring through the tap | V `cmd/didlebundle/plan.go` lines 175 to 193 |
| The product plays in real time; `--lockstep` is added only for the lab clock | V `cmd/didlebundle/plan.go` lines 98 and 207 |
| Four loopback ports, all listeners on 127.0.0.1; only the dashboard may move to a LAN or Tailscale address, and then a token is required | V `docs/standalone-bundle.md` Plan row and "Dashboard access"; ADR 0032 D6 |
| The UI is the dashboard: `http://127.0.0.1:<port>/watch?t=<token>`, opened in the default browser by `didle open`; the token becomes a session cookie | V `cmd/didlebundle/background.go` `cmdOpen`, `internal/access/access.go` |
| Tray: one Go model (`didle tray model --json`) drawn by three front ends: Windows (Go, syscalls), Linux (Go, a hand-written D-Bus StatusNotifierItem), macOS (a 502-line Swift helper, AppKit only, compiled with `swiftc` in the release job) | V `docs/tray-model.md`, `cmd/didlebundle/tray_*.go`, `release/macos/menubar/main.swift`, `tools/macapp.sh` line 75 |
| macOS: `d.idle.app` in a signed, notarized, stapled dmg (about 50 MB). `Contents/MacOS/d.idle` is a small Go stub (`cmd/didleapp`) that copies the bundle to a working copy under Application Support and hands over; it exits at once. `LSUIElement` is true: no Dock icon, no window | V `docs/research/mac-installer-2026-12-04.md`, `docs/probes/mac-app-2026-12-04.md` row "Build" |
| Windows: an unsigned zip (93 MB), hidden start, tray helper, autostart in the Run key; no installer | V `docs/probes/windows-hands-on-2026-12-05.md` rows 1a, 2d, 3, 5b; `docs/releases/0.1.6.md` |
| Linux: a tarball; needs glibc 2.38 or newer and libcurl4; XDG autostart entry; tray on the session bus | V `docs/releases/0.1.6.md`, `cmd/didlebundle/autostart.go` |
| Update: on request only, one signed `MANIFEST.json` for all platforms, staged in `.upd/`, journalled swap, self-test, rollback, anti-rollback floor. On macOS it updates the working copy, never the signed app in Applications | V `docs/standalone-update.md`, `docs/research/mac-installer-2026-12-04.md` "Working copy" |
| Game data: the user supplies a 1.14d folder; it is read in place and never copied. Nothing Blizzard-owned ships | V `docs/standalone-bundle.md`; `docs/research/legal-note.md` section 4 |
| Licence: this repo and the fork are both GPL-3.0-or-later; every release carries `SOURCE.txt` and the third-party notices | V `docs/decisions.md` (ADR 0010 line), `docs/standalone-licences.md` |
| Standard library only, no cgo: the Go programs cross-compile for all three systems with one `go build` each | V `go.mod` (no require block), AGENTS.md |

### 1.2 What the player sees today

- **macOS.** Drag the app to Applications, double-click. An icon appears in the menu bar; the default browser opens the dashboard (or, the first time, a setup page). Closing the tab changes nothing; the hero keeps playing. Quit is in the menu bar. V for the drill on the lab Mac mini (`docs/probes/mac-app-build5-2026-12-05.md`); the look on the owner's laptop is U.
- **Windows.** Unpack the zip, double-click `didle.exe`, pass the SmartScreen warning. A hidden launcher, a tray icon (never seen by a person, U) and the browser.
- **Linux.** Unpack, run `./didle` from a terminal.

So the owner's phrase "a service plus a web page" is accurate. The parts that make it feel that way are, in order: the browser tab, the token link, no Dock or taskbar presence, a first run in the browser, and on Windows and Linux no install step that looks like an app.

### 1.3 Earlier attempts at a window, and why they ended

| Attempt | State | Why it ended |
|---|---|---|
| Electron viewer (`docs/archive/desktop-electron/`, about 5,500 lines with tests) | Built 2026-11-10, never run on a real desktop, retired 2026-12-02 | About 100 MB, a second updater, and it only reached a server by address; it never started `didle` (V `docs/archive/desktop-electron.md`, `docs/research/tray-monitoring-plan-2026-12-02.md` section 0) |
| Go launcher around a Chromium `--app` window (`apps/desktop`) | In the tree, retired the same day | Needs a Chromium-family browser on the machine; a real app window was never seen (V `docs/desktop-app.md`) |
| ADR 0032 D5 | Standing decision | "A local web dashboard now; a native-looking window shell later (maybe not Electron), not scheduled" |

This doc is the scheduling of D5. The earlier comparison in `docs/desktop-app.md` already rejected a Go webview binding (cgo), Tauri (Rust) and kept the no-cgo rule; nothing found today overturns those reasons.

## 2. What "self-contained app" can mean: the architectures

### 2.1 Overview

| | Name | Player experience | Work (U) | Verdict |
|---|---|---|---|---|
| A | Hardened bundle (status quo plus polish) | Double-click, tray or menu bar icon, browser tab with token link | 0.5 to 1 agent-week of open items | The fallback, and the base of everything else |
| B-native | Small native window helper per OS around the local dashboard | Own window, Dock or taskbar icon, no tab, no link | Mac 1 agent-week; Windows 1.5 to 2.5; Linux 1 to 2 | **Recommended** |
| B-chromium | The browser's own app mode (`--app=URL`) | Own window without tabs or address bar; identity may be the browser's | 2 to 3 agent-days per OS | Recommended as the first Windows slice and the Linux answer |
| B-electron | Revive the archived Electron app as the shell | Own window, everything consistent across OS | 2 to 3 agent-weeks, then permanent upkeep | No |
| B-tauri / B-wails | Framework shell | Same as B-native | 2 to 4 agent-weeks | No |
| C | One process: engine linked into the Go program | Same as B (process count is invisible) | 4 to 8 agent-weeks plus a standing tax | **Refuse** |
| D | Fully native UI per platform | Native controls | Months per platform | Refuse |
| E1 | Go-native GUI toolkit | One toolkit, non-native look | Months (rewrite of the UI) plus a dependency | No |
| E2 | Console or TUI mode | Terminal | Exists (`didle --console`, `didle status`) | Keep for servers |
| E3 | Container image | Server | Exists as the second packaging (ADR 0032) | Keep for servers and the lab |

### 2.2 A: the hardened bundle

Nothing changes in shape. Open items already known: the Windows swap helper leaves its temp copy and fails silently (V `docs/probes/windows-hands-on-2026-12-05.md` findings 1 and 2), the Windows unit run is red for fixture reasons (finding 3), the Linux tray is unproven on a desktop, the support bundle button is unverified in the portable bundle (V `docs/standalone-quickstart.md` line 105), the real update between two published releases is unrun (gate G5).

These are needed under every other architecture too. A is not an alternative to B; it is B's foundation, and B's fallback when a window cannot be created.

### 2.3 B-native: a dumb window around the dashboard

**The rule that makes it cheap.** The helper is a window and a URL, nothing else. The repo already works this way for the tray: "Never decide a label, a flag or an action yourself" (V `docs/tray-model.md`, Rules for a front end). All UI stays in the web pages the bot serves; all policy stays in Go where it is unit tested. A version skew between helper and bundle then cannot break anything that matters, which is important on macOS, where the helper lives in the notarized app and the bundle updates itself in the working copy.

**What changes in the codebase.**

| Piece | Change | In the ship digest? |
|---|---|---|
| `release/macos/menubar/main.swift` | Add a window with a `WKWebView` (my estimate 150 to 300 lines of Swift, U), an "Open d.idle" row that shows it, switch the activation policy so a Dock icon exists while the window is open | No (the digest roots are `cmd/d2bot`, `cmd/didlebundle`, `cmd/d2dview`: V `docs/process/ship-digest.md`) |
| `cmd/didlebundle` | One new way to hand the dashboard address with its token to a trusted helper without printing or logging it (today `didle open` only calls the system opener: V `background.go`). For example the helper passes a pipe and `didle` writes the address to it | Yes, a few dozen lines |
| `cmd/didlebundle/tray_model.go` | The `open` action gains a "window" variant the helper understands; old helpers ignore unknown ids by contract | Yes, small |
| `cmd/didleapp` | A double-click with an instance running tells the helper to show the window instead of `didle open` | No |
| Windows | A new small helper (section 2.4) | No, if it is a separate program |
| First run | `webwizard.html` is shown in the window instead of the browser; a native folder picker for the game folder is a later nicety | Yes if the wizard changes |
| Web pages | Fixes for whatever WebKit breaks (spike S2 sizes it) | Yes (`internal/watch/web` is embedded) |

**What stays.** The process chain, the ports, the token, the tray model, the updater, the data folder, the container packaging, every gate and every lab path.

**Platform notes.**

- macOS. No new language and no new toolchain: Swift and `swiftc` are already in the release job. S (from Apple's documentation as I know it, not fetched): `WKWebView` runs web content in Apple's own helper processes, so the app itself should need no JIT entitlement under the hardened runtime. S: App Transport Security does not apply to connections to IP addresses (Apple forum thread quoting the documentation, https://developer.apple.com/forums/thread/66417), so `http://127.0.0.1` should load without an exception; one old report says the opposite for iOS 9. Both are U until spike S1 runs them through notarization. Size impact: none worth measuring (the webview is part of the system).
- Windows. The system webview is WebView2. S: "The Evergreen WebView2 Runtime will be included as part of the Windows 11 operating system"; the vast majority of Windows 10 devices have it, a small number do not, and an app should check and fall back (https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution). Bundling a fixed runtime is out: "The Fixed Version binaries are over 250 MB" (same page). The host program is the open question (section 2.4).
- Linux. The system webview is WebKitGTK 4.1, which is a distro package the tarball cannot assume, and a helper for it would be C with a new CI toolchain. I do not recommend building it now.

**Auto-update.** Unchanged for the bundle. On macOS the helper is replaced only when the owner ships a new dmg (it sits inside the sealed app); that already holds for the menu bar helper today (V `docs/research/mac-installer-2026-12-04.md`, "A Swift or launcher change needs a new notarization run"). A dumb helper rarely needs to change. A self-updating app in Applications (Sparkle style) is a separate project that I would not start.

**Cost in dependencies and licence.** None. Everything stays GPL-3.0-or-later code of ours plus system components.

### 2.4 B-chromium, and the Windows choice

Three ways to get a window on Windows, cheapest first:

| Option | What | Cost | Catch |
|---|---|---|---|
| Edge app mode | The tray's Open action runs Edge with `--app=<address>` and its own profile folder under `data/` | 2 to 3 agent-days; standard library only; the browser-finding code exists in `apps/desktop` | U: taskbar icon, title and grouping may read as Edge; cookie and profile behaviour never seen (V `docs/desktop-app.md` "Status of the claims"). Edge can be removed or policy-locked on some machines: fall back to the default browser |
| WebView2 host in Go, standard library only | Call the WebView2 COM interfaces through `syscall` | 1 to 1.5 agent-weeks; my guess is 800 to 1,500 lines of hand-written COM plumbing (U) | Fragile to write and to review; the repo did the same kind of thing for the tray and D-Bus, so it is in character, but this is the largest such piece yet |
| WebView2 host as a small native program (C++ or C#) | About 200 to 300 lines against Microsoft's SDK | 3 to 5 agent-days plus a Windows build job | A third language in the release build; the fork's CI already has MSVC, this repo's does not |
| One Go dependency (a no-cgo WebView2 binding) | A `require` line in `go.mod` | 2 to 3 agent-days | Ends "standard library only"; needs the owner's explicit go and a licence check |

Recommendation: Edge app mode first, because it is nearly free and immediately tells us whether a window changes how the product feels on Windows. Decide on a real WebView2 host only after spike S3 shows what app mode looks like on a real taskbar.

The same app-mode route is the Linux answer where a Chromium-family browser exists; otherwise Linux keeps the default browser.

### 2.5 B-electron, B-tauri, B-wails: why not

- **Electron.** S: "Electron's cadence between major version releases is 8 weeks" and "the latest three stable major versions are supported" (https://www.electronjs.org/docs/latest/tutorial/electron-timelines). A shipped Electron shell therefore needs a new major version roughly every six months just to stay on a supported Chromium, for as long as the product exists. It adds about 100 MB (S `docs/archive/desktop-electron.md`) to a 50 MB dmg, brings Node, npm and a second signing and update story, and was already retired once for these reasons. The archived code is still a view by address only; it would need the launcher integration written anyway.
- **Tauri.** S: "Tauri is built with Rust and requires it for development"; Linux needs WebKitGTK 4.1 (https://v2.tauri.app/start/prerequisites/). A third language and toolchain to get the same three system webviews B-native uses directly.
- **Wails.** S (search results, the installation page refused the fetch): cgo on macOS and Linux, no cgo on Windows, Linux needs the WebKitGTK development package; version 3 was still published as alpha builds. It is a Go dependency and it ends the cgo-free cross-compile on two of three systems.

All three solve a problem the project does not have (writing a UI for three webviews from scratch) and take away things it values (no dependencies, one-line cross-compile, small downloads).

### 2.6 C: one process

What it would take: turn `apps/d2d/main.cpp` into a library. That file is 2,456 lines in the fork today (V: `wc -l` in the fork checkout) and owns SDL, the clock and the socket pump (S `standalone-app-2026-11-30.md` section 2). Then link it into the Go program with cgo on three systems.

Why I recommend refusing it:

| Reason | Evidence |
|---|---|
| The product relies on restarting the engine. The engine's memory grows with every first-visited level; the bot restarts it, and a watchdog stops an engine above 3 GB. On the Mac soak the engine sat at 462 to 870 MiB per game and reset with each new engine process | S `standalone-app-2026-11-30.md` "Why not C"; V `docs/probes/mac-soak-0.1.5-final-2026-12-08.md` row 3 |
| In one process an engine crash is an app crash, and the only cure for the growth is restarting the whole app, window included | follows from the row above |
| cgo ends the one-line cross-compile and puts a C++ toolchain (C++23 or newer) into this repo's build on three systems | S same doc; V AGENTS.md "standard library ONLY" |
| The fork is rebased onto upstream often (two engine lines in one week: V `docs/standalone-licences.md`, `docs/releases/0.1.6.md` "Engine"). Restructuring the main loop turns every rebase into a conflict in the most-edited file | U for the size, V for the cadence |
| Lockstep, the frame stepper and the lab verbs all assume a separate engine process on a socket; the Proving Ground and every gate run that way. One process would mean two engine shapes, lab and product, and gate evidence gathered on a shape that does not ship | V AGENTS.md (instrumentation), `docs/standalone-bundle.md` "Engine flags" |
| The rule "no d2d code in this repo" holds for free with a separate program | ADR 0003, ADR 0032 D1 |
| The player cannot see the difference. Process count shows only in a task manager, where a browser shows dozens | - |

Licence is not the obstacle: both sides are GPL-3.0-or-later, so linking is allowed and the bundle is already distributed with full source either way (S `standalone-app-2026-11-30.md` section 3.1, `docs/research/legal-note.md` section 1). The reasons are engineering only. ADR 0032 D1 already says "No embedding, no cgo"; I found nothing that weakens it.

A smaller idea in this family that is harmless: build the three Go programs as one multi-call binary to cut the download and the number of files to sign. It changes no behaviour, but it moves the ship digest and saves perhaps 20 to 30 MB (U). Not worth doing during gate collection.

### 2.7 D and E

- **D, native UI per platform.** Three rewrites of a 1.6 MB web UI in three toolkits, each then kept in step with a product whose pages change daily. The web UI must still exist for the phone and stream views. Refuse.
- **E1, a Go GUI toolkit.** A dependency, in most cases cgo, a non-native look, and the same rewrite. No.
- **E2 and E3.** `didle --console`, `didle --background`, `didle status` and the container stay as the server shapes. They cost nothing to keep.

## 3. The hard parts, costed

| # | Topic | Reality | Tag |
|---|---|---|---|
| i | Where the game renders | Nowhere visible. The engine runs with dummy video; the picture is the dashboard's video panel. A visible game window is not part of the product and should not become one: a second window nobody may click (the player never controls the hero, ADR 0016) is confusing. The cost moves to the webview: the video panel must hold at least 12.5 fps there (`cmd/didlebundle/plan.go` comment) and must stop drawing when the window is hidden | V; webview performance U (spike S5) |
| i | A window left open all day | Known hazards with a browser left open: a hung video and an idle CPU burn (V `docs/digest/watch-ui.md` Gotchas). A window invites exactly that. Whether any soak so far ran with a viewer attached for the whole run was not checked | V for the history, U for today |
| ii | Data folder, saves, backups | Unchanged by a shell. The hero-folder switch failure on the Mac was fixed offline and has not been re-run on the machine that failed (V `docs/releases/0.1.6.md` Fixes). On macOS the hero lives inside the working copy; deleting Application Support deletes the hero. There is no automatic backup of saves outside the updater's small-state copy | V |
| iii | The tray helper persists by design | Correct for an idle game, and it becomes the natural home of the window on macOS. It must stay obvious that closing the window does not stop the hero (first-close notice) | V `docs/tray-model.md` |
| iv | Lockstep and lab hooks | The fork source is public and ships with every release, so there is no secrecy problem; lab and cheat verbs are flag-gated and the launcher never passes `--lab-verbs`. The shipped app passes `--item-verbs --vault-verbs --vault-pay --read-combat` (owner decision 2026-12-08). A shell changes none of this | V `docs/standalone-bundle.md` "Engine flags" |
| iv | Can the shipped engine phone home? | Open. The licence table says Sentry Native is linked into the engine on both systems; the founding research said to ship with an empty DSN or a game-only build. Which is true for the current tag was not checked today | S `docs/standalone-licences.md` row "sentry-native", `standalone-app-2026-11-30.md` section 3.1; U. Check before a wider hand-over |
| v | Windows | Built, signed manifest, 30 minute smoke met over ssh. Never run by a person at a desktop: tray icon, toast, SmartScreen wording, login autostart all U. Unsigned. No installer | V `docs/probes/windows-hands-on-2026-12-05.md`; `docs/process/didle-0.1.8-plan.md` (winpsfix) |
| vi | Update and rollback of a notarized app | Solved by design: the signed app is never modified; the working copy updates and rolls back. The real update between two published releases has never run (gate G5). With a dumb helper, the app and the working copy may differ in version without harm | V `docs/research/mac-installer-2026-12-04.md`; G5 U |
| vii | Bug reports from friends | A redacted support bundle with a preview exists, unverified in the portable bundle; logs are in `data/instances/main/logs`; the checklist tells a person what to paste. No telemetry, by choice. A window can add "Send support bundle" and "Open logs" as menu items for almost nothing | V `docs/standalone-quickstart.md` line 105, `docs/releases/0.1.6-neo-checklist.md` |
| - | Crash recovery without a service manager | The bot restarts a dead engine and bounds crash loops; the launcher stops everything when a child dies. Nobody restarts a dead launcher: the macOS login item runs at login only. Either the menu bar helper restarts it (policy in the Go model) or the launch agent gets a keep-alive, which is a service in all but name | V `docs/standalone-macos.md` (autostart row), `docs/research/tray-monitoring-plan-2026-12-02.md` 1.1 |
| - | Several heroes at once | One instance per data folder (lock). Heroes are switched, not run side by side. Each engine costs roughly 0.5 to 0.9 GB. A multi-hero window is a later product decision, not a shell problem | V `docs/probes/mac-soak-0.1.5-final-2026-12-08.md`, `docs/releases/0.1.6-neo-checklist.md` paths |
| - | Resource cost at idle | Mac soak: launcher 20 MiB, tap 22 to 25 MiB, bot up to 188 MiB, engine 462 to 870 MiB. A webview adds its own content process (U, typically a few hundred MiB with a live canvas) | V same probe; webview U |
| - | Accessibility | Unknown for the web UI; a system webview exposes the page to the platform's screen reader as a browser does, so B neither helps nor hurts. D would be the only option that improves it | U |
| - | Mac App Store | Not feasible and not worth trying: store apps must be sandboxed, and this app starts bundled executables and reads a game folder the user picks; the product is a bot for a third party's game; the store terms have a history of conflict with the GPL (S, 2011 coverage only). Developer ID distribution, which works today, is the route | S/U |
| - | Linux desktops | GNOME has no built-in StatusNotifierItem support; an extension is needed (S: https://github.com/Finii/gnome-shell-extension-appindicator and search results). KDE has it. AppImage and Flatpak are not started | S |

## 4. How far 0.1.6 is from the goal

| Element of "a self-contained app" | macOS | Windows | Linux |
|---|---|---|---|
| One download, double-click, no terminal | done (dmg, V) | zip, unsigned (V) | tarball, terminal (V) |
| Signed, opens without a warning | done (V) | no | n/a |
| Runs without a console window | done | done (V over ssh) | background mode exists |
| Presence: menu bar or tray icon with Start, Stop, Quit | done (V drill) | built, never seen (U) | built, never on a desktop (U) |
| Own window, no browser tab, no token link | **missing** | **missing** | **missing** |
| Dock or taskbar icon while open | **missing** (by choice, `LSUIElement`) | **missing** | **missing** |
| First run inside the app | browser page | browser page | terminal or browser page |
| Update and rollback | built, real drill U | built, real drill U | built, real drill U |
| Crash notice and recovery | notice yes, relaunch no | same | same |
| Uninstall story | delete app and Application Support | delete folder, Run key via `autostart off` | delete folder |

The visible gap on macOS is three rows. On Windows it is those three plus everything nobody has seen yet.

## 5. Staged plan

Each milestone ships something a player can use, and each ends with a decision whether to go on.

### M0: this week (alongside the 0.1.7 cut; no shipped code)

- Run spikes S1 to S5 (section 7) on scratch copies and throwaway branches. Nothing merges into shipped paths, so the config hash, the ship digest and all evidence bound to the rc stay as they are.
- The owner answers Q1 to Q4 and Q8 (section 8).
- Exit: a one-page spike report with the U items of this doc turned into V or into a no.
- Effort: 4 to 5 agent-days, about 1 hour of the owner (one notarization run, one permission grant, one look).

### M1: the Mac window (after the 0.1.7 cut; ships in 0.1.8 if its soak passes, else 0.1.9)

- The Swift helper gains the window; the launcher gains the token handoff; the tray model gains the window action; a double-click on the app shows the window; closing the window hides it and says once that the hero keeps playing; the Dock icon exists while the window is open; the browser link remains available from the menu ("Open in browser").
- Exit criteria: (1) notarized dmg opens the window from a double-click on a clean user account; (2) login survives quit and relaunch; (3) an 8 h soak with the window open shows no climb in the webview's memory and no hung video, and the same build passes the normal 8 h soak with it closed; (4) with the helper removed, the app behaves exactly as 0.1.6 (fallback proven); (5) every WebKit defect found in S2 on the pages a new player reaches is fixed or listed in the notes.
- Effort: 1 agent-week, 1 to 2 calendar weeks (two soak nights, one notarization run by the owner).
- Decision after M1: does the owner use the window or still the browser and the phone? If the window is not what gets used, stop here (kill criterion K5).

### M2: Windows a friend can install

- Code signing (owner decision Q5), an installer or a signed portable exe with a Start menu entry, Edge app mode behind the tray's Open action with the default browser as the fallback, the two update-helper findings fixed, the Windows test run made green so real regressions show.
- Needs the GUI drill rig from spike S4 or a person at a Windows desktop.
- Exit: a first run on a Windows machine that has never had d.idle, recorded step by step with screenshots: download, warning text if any, install, setup, first fight, close window, reopen, quit, update from the previous version.
- Effort: 1.5 to 2.5 agent-weeks, 2 to 3 calendar weeks; certificate cost U.
- Decision after M2: is app mode good enough, or build a real WebView2 host (Q6)?

### M3: first run inside the window (both systems)

- The setup page runs in the window; game-folder choice through the system's folder dialog; errors in plain words in the window; no terminal and no browser at any point of a first run; "Send support bundle" and "Open logs" in the menu.
- Exit: the first-run script of M2 repeated with zero browser windows.
- Effort: 1 agent-week.

### M4: Linux, only as far as it is cheap

- A desktop entry and an AppImage or a `.desktop` installer, app mode when a Chromium-family browser exists, tray on KDE verified in a real session. No WebKitGTK helper. GNOME without the tray extension gets the window or browser only.
- Effort: 1 agent-week. Optional; skip if no friend runs Linux.

### M5: resilience

- Relaunch after a launcher crash, driven by the helper and opt-in; a save backup on a schedule; the engine phone-home question (section 3) closed; an accessibility pass on the main pages.
- Effort: 1 to 1.5 agent-weeks.

Total to the end of M3: 4.5 to 6.5 agent-weeks, 7 to 9 calendar weeks at the odds given in section 0.

### What it costs the current priorities

| Priority | Effect of the plan | Tag |
|---|---|---|
| Stable 0.1.7 = rc contents, evidence bound to commit `1767faa24` and config hash `bfaf8094fdc6` (ADR 0037 item 5) | None, provided no shell change merges before the cut. M0 is scratch only | V rule; my condition |
| Config hash | A shell never touches knobs or plan tables, so the hash does not move | V `docs/process/ship-digest.md` (what the hash covers) |
| Ship digest (report-only in 0.1.8, blocking from 0.1.9) | The helper and `cmd/didleapp` are outside the digest. The token handoff and tray model change in `cmd/didlebundle`, and any web page fix, are inside it. Land them in a release that re-soaks anyway, and before the digest turns blocking | V same doc |
| G1 Andariel table, G7 | Untouched: bot and engine do not change | V `release/gates.json` |
| G2, G3 soaks, G4 Windows smoke | Re-run per release already. New: a window-open soak in addition (M1 exit 3). That is one more night on a lab Mac per release that changes the shell | U cost: 1 night |
| G5 update drill | Unchanged in mechanism; the first real drill is still owed and matters more than any window | V |
| Lab Mac time | GUI drills and window soaks compete with earned runs and soaks on the same machines | U |
| Owner time | Notarization approvals and desktop looks. This is the scarce resource; the drill rig (S4) is what keeps it small | U |
| Act 3 to 5 validation | No code overlap. The risk is attention, not conflicts: keep the shell to one agent | my recommendation |

### Risks, ranked, with kill criteria

| # | Risk | Likelihood (U) | Kill or fallback |
|---|---|---|---|
| R1 | No way to see GUI results without the owner | high | K-rig: if S4 cannot produce scripted screenshots on Mac and Windows, triple the calendar estimates or stop at M1 |
| R2 | WebKit breaks pages (login, canvas video, drag and drop in the vault) | medium | K1: if S2 finds more than about 10 broken pages or the video panel cannot hold 12.5 fps, the Mac window opens only the pages that work and the rest stay in the browser, or stop |
| R3 | Window left open degrades a long run (memory, hung video) | medium | K2: if the window-open soak fails twice after fixes, the window pauses video when not frontmost; if that fails too, ship without the window in that release |
| R4 | Notarization or hardened runtime rejects the helper with a webview | low | K3: stop the Mac window; the browser route is unchanged |
| R5 | Edge app mode reads as Edge, not d.idle | medium | Build the WebView2 host (Q6); bound it at 1.5 agent-weeks, else stay with app mode |
| R6 | Windows signing cost or eligibility | medium | Ship unsigned with exact instructions, as today; say so to friends |
| R7 | Shell work delays a gate | medium | K4: the second time a shell change costs a release night, pause the shell until the stable release is out |
| R8 | The owner does not use the window | unknown | K5: stop after M1 |
| R9 | Scope creep into a second UI (native menus that duplicate pages, settings in the helper) | medium | The dumb-helper rule; reject any helper change that adds a label or a decision |

### What not to do

1. Do not merge any shell change before the 0.1.7 cut.
2. Do not link the engine into the Go program, and do not restructure the fork's main loop for it.
3. Do not revive Electron, and do not add Tauri or Wails.
4. Do not rewrite the UI natively or in a Go toolkit.
5. Do not remove or demote the browser route; it is the fallback, the phone view and the stream overlay.
6. Do not put logic, labels or settings in a helper.
7. Do not show a game window.
8. Do not try the Mac App Store.
9. Do not build a WebKitGTK helper for Linux now.
10. Do not make the app in Applications update itself.

## 6. Recommendation

**Architecture.** B-native on macOS (extend the existing Swift helper), B-chromium on Windows first with a real WebView2 host as a later option, B-chromium or the browser on Linux, all on top of A, which stays as the fallback. The process model of ADR 0032 D1 stands.

**Why.** It is the only option where the visible gap (section 4) closes with small, separate programs that sit outside the gate evidence, in a language and toolchain the release job already has on the Mac, with no new dependency and no change to the bot, the engine, the updater or the lab. Every other option either costs months, adds a permanent maintenance stream, or removes the engine restart the product needs.

**First.** The five spikes, this week, on scratch. Then the Mac window after the cut.

**What I would refuse.** Architecture C, Electron, a native rewrite, and any shell merge that lands inside a gate window.

**What the owner must accept.**

1. A background process keeps running with the window closed. That is the product, not a leftover.
2. The web UI stays, as the content of the window and as the remote and phone view.
3. Linux stays a tray-plus-browser platform for now.
4. Windows quality depends on money (a certificate) and on someone or something looking at a real Windows desktop.
5. Each release that changes the shell costs one extra soak night.
6. The window will not fix the first-evening experience; the gates and the Act 3 to 5 work do that.

## 7. Spikes (each at most one agent-day; none merges into shipped paths)

| # | Spike | Files and tools | Result that decides |
|---|---|---|---|
| S1 | Mac window in the helper. On a scratch copy of the helper, add a window with a `WKWebView` that loads the running instance's dashboard address; build with `tools/macapp.sh --adhoc-test`, then one Developer ID signed and notarized build by the owner | `release/macos/menubar/main.swift` (copy), `tools/macapp.sh`, `tools/macsign.sh`, `release/macos/entitlements.plist`, the lab Mac mini | Loads `http://127.0.0.1` without a transport exception: yes or no. Login cookie survives relaunch. Notarization accepts it with no new entitlement. Lines of Swift added. dmg size change. Decides M1 go, R4 |
| S2 | WebKit sweep of the web UI. Drive every `/watch` page and the setup page in a WebKit engine with the existing screenshot rig, simulated runner | `tools/uishots/`, `internal/watch` simulated runner, the pages under `internal/watch/web` | Count of pages that fail to load, log in, draw the video canvas or complete one order. Decides the size of M1 and R2. Prior: one WebKit login bug on record (`docs/watch-origin.md`) |
| S3 | Windows window options on an interactive desktop session. (a) Edge `--app` with a private profile from the tray's Open action; (b) the smallest WebView2 host that shows the same address | `apps/desktop` (browser lookup and flags), `cmd/didlebundle/tray_windows.go`, the Windows smoke scripts | Screenshots of the taskbar entry, title and icon for (a) and (b); cookie persistence; behaviour on close; whether WebView2 is present; the exact SmartScreen text for the unsigned exe. Decides Q6 and the size of M2 |
| S4 | GUI drill rig. One scripted screenshot of a d.idle surface on each system without a person: the Mac (needs a one-time screen recording grant by the owner), Windows (a task in the interactive session, not session 0), Linux (a nested or virtual session with a tray host) | `tools/shot.sh` pattern, the `.command` drill pattern of `docs/probes/mac-app-build5-2026-12-05.md`, `tools/winsoak.sh` | Works or not per system. Decides whether shell work can meet ADR 0031 (synthetic proof) or needs the owner per change. Decides R1 and the calendar estimates |
| S5 | Cost of an open viewer. Two hours of the current bundle on a lab Mac with the dashboard open in Safari, video on, against two hours with no viewer | `tools/macsoak.sh`, `docs/viewer-fps.md`, `ps` samples of the browser content process, the tap and the engine | Memory slope and CPU of the content process, video fps, any hang. Decides whether the window may keep drawing when hidden, and the M1 soak criterion |

Not proposed: a link test of the engine as a library. Feasibility of linking is not what decides C; the restart-by-design memory behaviour is. Run it only if the owner picks "one process" in Q1.

## 8. Decisions for the owner

| # | Question | Recommendation |
|---|---|---|
| Q1 | By "self-contained", do you mean (a) its own window and icon, no browser and no link, or (b) literally one process? | (a). Refuse (b) |
| Q2 | When the window is closed, does the hero keep playing? | Yes. Close hides; Quit is explicit; say so once |
| Q3 | Does the web UI stay as the phone, LAN and stream view, off by default? | Yes |
| Q4 | Which system gets the window first? How many of the friends are on Windows, Mac, Linux? | Mac first as the cheap proving slice (1 agent-week), Windows straight after. If nearly all friends are on Windows, still do the Mac slice first: it is where the window can be proven quickly |
| Q5 | Pay for Windows code signing now? ADR 0032 D7 deferred it "until the Windows build exists"; it exists | Yes, before the first friend on Windows |
| Q6 | On Windows, which is allowed if app mode is not good enough: hand-written WebView2 calls in Go, a small C++ or C# host, or one Go dependency? | Decide after S3. My order of preference: small native host, then hand-written Go, then a dependency |
| Q7 | Is Linux a desktop target for the window, or the server and tinkerer platform? | The latter for now |
| Q8 | May a GUI drill rig be set up: a screen recording grant on a lab Mac, an interactive session on a Windows machine? | Yes. Without it the plan's calendar triples |
| Q9 | First window in 0.1.8 or 0.1.9? | Whichever release its window-open soak passes for; never 0.1.7 |
| Q10 | After a launcher crash, relaunch automatically? | Opt-in, driven by the helper, in M5 |
| Q11 | Amend ADR 0032 D5 ("not scheduled") with the outcome of Q1 to Q4? | Yes, once the spikes are in |

## 9. Not verified, and dead ends

- Nothing in this doc was run on a Mac, a Windows machine or a Linux desktop today. All platform behaviour of webviews is S or U until the spikes.
- Apple's documentation pages did not return text to the fetch tool; the transport security and hardened runtime statements are from a forum quotation and from memory.
- The Wails installation page refused the fetch (403); its requirements are from search results.
- The Mac App Store position rests on general knowledge and 2011 press coverage; it was not researched further because the recommendation does not depend on it.
- Bundle sizes are from the probes (dmg about 50 MB, Windows zip 93 MB); nothing was built today.
- Whether the shipped engine can contact a crash-report server was not checked (section 3).
- The share of friends per operating system is unknown; the Windows emphasis in M2 assumes it is the majority.
- Line counts for the helper additions and the WebView2 plumbing are guesses.
- Dead end: looking for a way to open a system webview from Go with the standard library only on macOS. There is none without cgo or an assembly bridge; the existing Swift helper is the route.
