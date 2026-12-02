# Tray icon and monitoring for the stand-alone app: state, prior art, options, plan

> status: research and plan (card trayplan, TASK-1510, 2026-12-02). Docs only: no Go change, no game, no Windows or Linux desktop was looked at. Target: classic 1.14d bundle (`didle` + `d2bot` + `d2dview` + the fork's `d2d`), not D2R. Consumer: the coordinator and the user (decisions in section 8); slices in section 7 become cards when approved.
>
> Tags: **V** = read in this repo (path named) or run in this session (command named); **SRC** = a page fetched in this run, URL given, accessed 2026-12-02; **S** = search-result snippet only (not opened); **U** = unverified or from memory.

## 0. Short answer

- **Is there a tray today? No.** The stand-alone launcher `didle` is a console program with no tray, no notification-area icon, no `status` command and no background mode. The only things that exist are the console window it runs in, the dashboard, per-process logs, a small `data/state.json`, and exit codes (section 1).
- A tray exists in two other places, neither of which is the stand-alone app: the Electron app `apps/desktop-electron` (tray, hide-to-tray, autostart; it only reaches a server by address, never starts `didle`, and has never run on a real desktop) and the Go launcher `apps/desktop` (a browser-window opener, no tray).
- The Windows hazard that makes this worth doing: the console window IS the app today. Closing it with the X kills the bot after about 5 s and loses everything since the last save (V drill 2, section 1.3). A user who does not know that will lose progress.
- **Recommendation:** ship the monitoring that does not need a tray first (a `didle status` command, a stop command, a background start with no console, a crash record, autostart, crash and needs-you notifications), made on one state contract (state.json schema 2 + a local control socket). Then add a small OPTIONAL separate tray companion `didle-tray` as its own nested Go module that only polls `didle status --json` and shells out to `didle`; it needs a user decision on the one external dependency (`fyne.io/systray`, section 5). Do not build a tray into the launcher (it would force the Windows GUI subsystem and break the console-based graceful stop) and do not reuse Electron for this (about 100 MB, a second updater, ADR 0032 D5 says a window shell is "later, maybe not Electron").

## 1. What exists today (V)

### 1.1 The launcher and what it writes

| Fact | Source |
|---|---|
| `didle` is one Go launcher in a portable folder; it starts `d2dview` (the tap), then `d2bot --backend d2d --managed`, which starts `d2d` headless as its own child; stop order is the bot (saves and quits d2d), then the tap, kill after a 45 s grace | V `docs/standalone-bundle.md` (Parts table, Supervisor row), `cmd/didlebundle/supervise.go` |
| Flags: `--check`, `--dry-run [--json]`, `--open`, `--version`, `--setup`, `--update [--check]`, `--rollback`, `--clean-update`, `--grace`, `--d2d-rss-mb`, `--access`; **no** `--status`, `--stop`, `--background`, `--autostart` | V `cmd/didlebundle/main.go` lines 111-135 |
| Exit codes of `didle`: 0 ok, 64 setup wrong, 1 a run failed (logs under `data/logs/`) | V `docs/standalone-bundle.md` |
| Exit codes of `d2bot`: 3 fatal, 4 storm, 5 stalled, 6 startup (d2d died before answering); the launcher's supervisor gives up after 3 startup exits in a row and says why | V `cmd/d2bot/supervise.go`, `docs/standalone-windows.md` section 8 |
| `data/state.json` is written after the plan is built and removed on a clean stop (`defer os.Remove`). Content: `{pid, dashboard, ports, started}` only. The comment in the code says it is "what a viewer or tray of a later slice reads to find the running launcher". It holds NO token and NO health | V `cmd/didlebundle/main.go` lines 355-357 and 426-445 |
| So after `kill -9` or a power cut `state.json` is stale (pid dead); a reader must test the pid, or take the lock (`data/didle.lock`: flock on Linux, share-mode-0 `CreateFile` on Windows, released by the kernel) | V `lock_unix.go`, `lock_windows.go`, `docs/standalone-bundle.md` |
| Logs: each child writes `data/logs/<name>.log` (mode 0600); the launcher itself prints to its console | V `docs/standalone-bundle.md` (Real processes row) |
| The dashboard URL `http://127.0.0.1:<port>/watch?t=<token>` is printed to the console once `d2bot` has created `data/watch.token`; the token is never in a log or state.json; `--open` opens it in the default browser (`xdg-open` / `rundll32 url.dll,FileProtocolHandler`) | V `main.go` `announce`, `docs/standalone-bundle.md` |
| Dashboard routes that a monitor could use: `/api/uptime` (state progress / stall / recovery / death), `/api/notices`, `/api/update/status` (banner, token and origin checks on POSTs), `/api/readiness`. No `/healthz` on the watch server. Whether GET `/api/uptime` demands the token is U (it is in `ViewRoutes`; the auth wrapper was not read) | V `internal/watch/http_view.go` line 109, `notices.go`, `update.go`; U auth |
| Loopback is the default; `lan` and `tailscale` are opt-in and require a token of 32+ characters; the tap, control API and sockets stay on 127.0.0.1 in every mode | V `docs/standalone-bundle.md` (Dashboard access) |
| The bot restarts a killed `d2d` by itself (about 5 s) and bounds a crash loop (give up after 3 startup exits); the RSS watchdog stops a `d2d` above 3 GB for 3 samples and the bot restarts it | V `docs/probes/bundle-windows-drill-2026-12-01.md` (restart row), `bundle-windows-drill3-2026-12-01.md` item 4, `docs/standalone-quickstart.md` |

### 1.2 What the user sees when they double-click `didle` today

- **Windows:** `didle.exe` is a console-subsystem program (the wizard reads stdin; the release workflow builds with `-trimpath` and `-X` flags only, no `-H windowsgui`). Double-click opens a console window that prints the dashboard line and the token link, then sits there. Every child is detached from the console (`DETACHED_PROCESS`), so the console shows only the launcher. V `docs/standalone-windows.md` section 2 ("Subsystem" row) and section 7, `.github/workflows/didle-release.yml` line 120, `cmd/didlebundle/proc_windows.go`.
- **How to stop:** press Ctrl+C in that window. Closing the window: Go turns CTRL_CLOSE into SIGTERM, the bot skips its 10 s walk home and runs Save and Exit at once, but Windows gives about 5 s: V drill 2 simulated a window close, the bot logged "finishing in town", everything exited, **the save time did not change** (progress since the last save lost, no orphan). Task Manager kill of `didle.exe` or a Task Scheduler `/End`: a Job Object kills all four processes within 8 s, no save. V `docs/probes/bundle-windows-drill2-2026-12-01.md` items 2, 3, 6b; `bundle-windows-drill-2026-12-01.md` item 9.
- **Task Scheduler start** (a user-level autostart route that nothing in the bundle sets up yet): works, but a console window exists unless the action is `conhost.exe --headless didle.exe ...` (V drill 2 item 2: "same, but no window").
- **Linux:** a terminal program; run it from a terminal (or a desktop entry with Terminal=true). No autostart, no desktop entry, no unit file ships. U: nothing in the bundle docs mentions systemd or XDG autostart (grep of `docs/standalone*.md` for `systemd`, `autostart` found nothing relevant).
- **Seeing that it is healthy:** the console text, the dashboard page, `data/logs/*.log`, and whether `state.json` exists. **Seeing a crash:** the launcher prints `didle: <reason> (logs in <dir>)` and exits 1, then the console window (Windows) stays or vanishes depending on how it was started. Nothing records the last exit reason in a file, and nothing notifies.

### 1.3 Plain list: what monitoring exists

| Need | Exists today? |
|---|---|
| Tray or notification-area icon | No (V: `grep -i tray docs/standalone*.md` finds only "for a tray or viewer" in standalone-bundle.md and "console-less launcher mode (GUI subsystem with a tray)" under Not done in standalone-windows.md) |
| Is it running / healthy from outside the console | Only: open the dashboard, or read `state.json` and test the pid |
| `didle status`, `didle stop`, `didle logs` | No |
| Stop without the console (Task Manager aside) | No clean way; Windows needs a console to deliver CTRL_BREAK/CTRL_C (V `standalone-windows.md` section 2) |
| Background start without a console window | No (U: possible with `conhost.exe --headless`, V drill 2, or a hidden console, section 4) |
| Autostart at login | No |
| Crash or "needs you" notification | No (the dashboard shows needs-you questions; nothing leaves the browser tab) |
| Hung engine | The RSS watchdog and the bot's stall exit (5) handle d2d; a hung `didle` or `d2bot` is detected by nobody |
| Update available | The dashboard banner (watch.Updater) and `didle --update --check`; no icon badge |

### 1.4 The two existing "desktop apps" (V)

- **`apps/desktop-electron`** (TASK-289/290/291, `docs/desktop-electron.md`, `docs/research/desktop-electron.md`): tray with Open, Pages, a disabled status line (Online / Warming up / Offline plus the address), Check for updates, Start with the system, hide-to-tray toggle, Quit; autostart (Linux `~/.config/autostart/*.desktop` with `--hidden`, Windows and macOS `setLoginItemSettings`); a check-only update feed with Ed25519 verification; single instance. Status is "reachability only": the watch pages need the login and the watch server has no token-less endpoint. It was built for the Docker line: the user types a `host:port`, it never starts `didle`, and `didle`'s `state.json` is not read. "Built, not yet run on real desktops" (Xvfb smoke with no tray host; U for an actual tray icon on KDE or Windows). About 100 MB download accepted in 2026-11-10. The research doc's phase 6 ("Electron local mode, tray, quit-saves") was never built.
- **`apps/desktop`** (Go launcher around `chrome --app`): no tray; marked FALLBACK; opens the watch page. V `docs/desktop-app.md`.
- **ADR 0032 D5 (user, 2026-11-30):** "A local web dashboard now; a native-looking window shell later (maybe not Electron), not scheduled." This overrides the research doc's recommendation D8 (Electron in phase 6). V `docs/adr/0032-standalone-app.md`. Other decisions that bear on this: D1 child process, no cgo, no embedding; D2 Linux first, then Windows, macOS last; D6 loopback default, token to expose; D7 signing deferred.
- `docs/decisions.md` "Current truth" carries the same bullet (V line 20). There is no ADR or decision about a tray, autostart, a background mode or notifications for the stand-alone app: those are open (section 8).

## 2. Prior art

Method: I fetched the pages named SRC and read their text (a small model summarised each page for me, so quotes are paraphrases); rows marked S rest on search snippets only. Minecraft launchers, Emby, Home Assistant desktop launchers and Transmission's tray were not established: **U, left out of the table on purpose** (Transmission: S only that both its GUIs run without the daemon and the daemon is driven over RPC and a web UI, https://wiki.archlinux.org/title/Transmission).

| App | Tray architecture | How tray and engine talk | Autostart and platform notes | Source |
|---|---|---|---|---|
| **Syncthing** (engine + web UI) | No tray in the engine. Windows flags `--no-console` (hide the console) and `--no-browser`; a monitor process handles crashes and logfile; exit code 3 = restarting, 4 = upgrading | Third-party trays use the local REST API with the API key | Windows: Task Scheduler ("whether user is logged on or not", action `syncthing.exe --no-console --no-browser`; ending the task stops only the monitor, use Shutdown in the GUI), Startup-folder shortcut, or a service (NSSM) for servers; Linux: systemd user unit (`loginctl enable-linger` to start at boot), system unit, `~/.config/autostart/*.desktop`; macOS: LaunchAgent plist | SRC https://docs.syncthing.net/users/autostart.html , https://docs.syncthing.net/users/syncthing.html |
| **Syncthing Tray** (Martchus, GPL-2+, Qt) | A separate app: tray icon of overall status, folder and device views, rescan, pause/resume, notifications (disconnects, updates), its own launcher, systemd unit control, monitor of a Windows service (experimental), Plasma widget; Windows, Linux (KDE, LXQt, GTK desktops, Sway/Waybar), macOS; plus a CLI `syncthingctl` | Connects to the Syncthing URL with the API key (REST); can run on another machine; can start the engine itself | Autostart configured from the tray's own wizard | SRC https://github.com/Martchus/syncthingtray |
| **SyncTrayzor** (Windows, WPF) | A wrapper that HOSTS Syncthing: it starts it, embeds the web UI, overrides the listen address and API key so it fully controls them | REST with its own generated key passed on the command line | Autostart and minimised start options; forum reports a lower memory use when started minimised | S https://github.com/canton7/SyncTrayzor , https://forum.syncthing.net/t/synctrayzor-windows-host-for-syncthing-installer-auto-start-built-in-browser-tray-icon-folder-watcher-and-more/2011 |
| **Tailscale** (Windows) | Engine `tailscaled` is a Windows service ("Tailscale") that keeps running when the user logs out only if "Run unattended" is on; the tray client is the user-facing part, started per user | Local API (the older TCP localhost transport was a security advisory, fixed in 1.32.3; the current transport was NOT confirmed by me) | Service start/stop with `net start Tailscale`; logs in `C:\ProgramData\Tailscale\Logs` | SRC https://tailscale.com/kb/1278/tailscaled ; S https://tailscale.com/kb/1088/run-unattended , https://github.com/advisories/GHSA-vqp6-rc3h-83cp |
| **Jellyfin** (Windows) | `Jellyfin.Windows.Tray` is a separate small app in its own repo that works with either a Windows service (`JellyfinServer`) or a plain process: on start it starts the service if present, else reads install and data folder from the registry and launches `jellyfin.exe`; menu: Start/Stop, open Web UI (reads the network config from the data folder), open log folder | The tray starts and stops the engine itself; opens the UI from a config file; no HTTP control found | Autostart not stated on the page | SRC https://github.com/jellyfin/jellyfin-server-windows |
| **Plex Media Server** (Windows) | The server runs as a user process with a notification-area icon; right-click menu with open web app, a "start media server at login" checkbox, and quit/exit. A service is a long-standing user request, not built-in | In-process | Forum reports: icon hidden under the overflow arrow; autostart sometimes fails and users toggle the checkbox | S https://forums.plex.tv/t/getting-plex-media-server-to-run-when-windows-starts/898480 , https://forums.plex.tv/t/feature-request-plex-server-runs-as-a-windows-service/24100 (user reports, not Plex documentation) |
| **Sunshine** (LizardByte; streaming host) | Windows: runs as a service by default from the installer; a tray icon with a driver submenu exists; config option `system_tray` ("Show icon in system tray and display desktop notifications", default enabled) and `notify_pre_releases`. Linux: a systemd user unit (`systemctl --user --now enable app-dev.lizardbyte.app.Sunshine`), alias `sunshine.service` | In-process tray inside the engine | Standalone zip ships `install-service.bat` / `autostart-service.bat` scripts | SRC https://docs.lizardbyte.dev/projects/sunshine/latest/md_docs_2getting__started.html , https://github.com/LizardByte/Sunshine/blob/master/docs/configuration.md |
| **qBittorrent** | Two builds: the GUI client and `qbittorrent-nox`, a headless build driven by WebUI/WebAPI, `-d` to daemonise, stop with SIGINT/SIGTERM; systemd service documented elsewhere | n/a (separate binaries) | Linux headless is the server route | SRC https://github.com/qbittorrent/qBittorrent/wiki/Running-qBittorrent-without-X-server-(WebUI-only) |
| **Ollama** (Windows) | A tray app is installed and runs the server in the background; menu item to quit; logs `app.log` (GUI), `server.log`, `upgrade.log` in `%LOCALAPPDATA%\Ollama`; to run as a real service use `ollama serve` under NSSM; the standalone zip is CLI + libs only (no tray) | The tray app owns the server process (U: how it supervises it; not read) | The tray's autostart link lives in the user's Startup folder (S, a GitHub issue report, which also says it once needed admin rights and stopped working) | SRC https://docs.ollama.com/windows ; S https://github.com/ollama/ollama/issues/13295 |
| **LM Studio** | Desktop app has "run the LLM server on login"; with it on, exiting the app minimises it to the tray and the server keeps running; a separate headless daemon `llmster` (`lms daemon up`) for servers, with a documented systemd unit; on macOS the minimised app hides the Dock icon | `lms` CLI talks to either | The docs do not say whether both can run at once | S https://lmstudio.ai/docs/developer/core/headless , https://lmstudio.ai/blog/lmstudio-v0.3.5 |
| **Docker Desktop** | A whale menu with Dashboard, Restart, Quit and others; a steady icon means running, an animated or "starting" state while the engine boots; many forum reports of being stuck on "Starting the Docker Engine" | In-process GUI/engine pair | Official page does not describe the animation or sign-in states; the 2020 Avaya guide is the only source for the steady-icon rule | S https://docs.docker.com/desktop/use-desktop/ (fetched: no tray text), https://documentation.avaya.com/en-us/home/bundle/oceanalytics/deployingAvayaAnalyticsR43/deploying-avaya-analyticsofflineusingdockerdesktopforwindows/Starting_Docker_Destop_for_Windows.html |
| **Nextcloud client** | Tray (Windows, KDE), menu bar (macOS), notification area (Linux) with five states: blue syncing, yellow paused, grey disconnected, red x config error, yellow ! info | In-process sync engine | n/a | S https://docs.nextcloud.com/server/stable/user_manual/en/desktop/usage.html |
| **Steam** | `-silent` starts the client minimised to the tray; users complain the behaviour changed with client updates | In-process | Run-key arguments `-minimized` reported on forums | S https://steamcommunity.com/discussions/forum/1/4739473745787797770 (forum posts, not Valve documentation) |

Pattern, in one paragraph (my synthesis, not a source claim): engines that run for days (Syncthing, Jellyfin, Tailscale, qBittorrent, LM Studio, Sunshine on Linux) have a headless mode and a SEPARATE tray or wrapper that either owns the engine (SyncTrayzor, Jellyfin tray) or watches it over a local API (Syncthing Tray). Consumer apps that ship a tray inside the engine (Plex, Sunshine, Ollama's app, Docker Desktop, Steam) accept that quitting the tray means quitting the engine, and they put "start at login" and "open the web UI" in the same menu. Nobody in the table relies on the tray alone: each has a log folder, a web UI or CLI, and at least a documented headless route.

### 2.1 Go tray libraries (what I built, V)

I built a one-menu-item program against each library in a scratch module outside the repo (Go 1.27.3, `go build` with `CGO_ENABLED=0`). Results:

| Library | License (SRC) | linux/amd64, CGO off | windows/amd64, CGO off | darwin, CGO off | Dependencies pulled | Notes |
|---|---|---|---|---|---|---|
| `fyne.io/systray` v1.12.2 | Apache-2.0 | builds, 4.3 MB stripped | builds, 2.8 MB stripped; with `-H=windowsgui` the same size, PE "GUI" subsystem | fails (cgo needed) | `github.com/godbus/dbus/v5` v5.1.0, `golang.org/x/sys` v0.15.0 | README says "requires cgo", which is wrong for Linux and Windows in this build (V). Linux uses DBus StatusNotifierItem; GNOME needs the extension or `snixembed` (SRC README). V (this session's build) |
| `github.com/energye/systray` v1.0.3 | Apache-2.0 (README link; SRC) | builds | builds | fails (cgo) | godbus only | Same API lineage; smaller community (U) |
| `github.com/getlantern/systray` v1.2.2 | Apache-2.0 (SRC) | FAILS without cgo (needs gtk3 and libayatana-appindicator3 headers) | builds | needs cgo | getlantern helper packages, bpool, x/sys | Not suitable for a cgo-free Linux build. V (build), SRC https://github.com/getlantern/systray |
| Tauri 2 tray | n/a | Rust toolchain; "tray events are not supported" on Linux though the icon shows | | | | SRC https://v2.tauri.app/learn/system-tray/ ; a second language in the repo, already rejected for the viewer (V `docs/desktop-app.md`) |
| Wails v3 | n/a | needs cgo, GTK4/WebKitGTK 6.0 per a third-party build guide; alpha or beta, tray fixes still landing mid-2026 | | | | S https://v3.wails.io/reference/overview (status pages disagree) |
| Electron `Tray` | n/a | already in `apps/desktop-electron` | | | | V `docs/desktop-electron.md` |
| Hand-written stdlib Win32 tray (`syscall.NewLazyDLL("shell32.dll")`, `Shell_NotifyIconW`, a hidden window and message loop) | none | n/a | possible with the standard library alone (about 300 lines, hard to test on Linux) | n/a | none | **U**: I did not write or run it; it is the only way to keep a stdlib-only tray on Windows. Linux has no stdlib D-Bus, so there is no stdlib Linux tray (U) |

For notifications the libraries are `github.com/gen2brain/beeep` (BSD-2-Clause; D-Bus by default, `nodbus` tag falls back to the `notify-send` command; SRC https://github.com/gen2brain/beeep) or no library at all: Linux `notify-send` through `os/exec`, macOS `osascript -e 'display notification ...'` (U), Windows has no stdlib toast path (a balloon tip needs the tray's own message window; a toast from an unpackaged exe needs an app id and COM: U).

## 3. Platform facts that decide the design

### 3.1 Windows

| Topic | Fact | Tag |
|---|---|---|
| No console window | `go build -ldflags "-H=windowsgui"` writes a GUI binary instead of a console binary; the fyne and getlantern README say the same to avoid the console | SRC https://pkg.go.dev/cmd/link , https://github.com/fyne-io/systray |
| ... but our graceful stop needs a console | The launcher sends CTRL_BREAK with `GenerateConsoleCtrlEvent` and "needs the launcher to own a console; without one the child is killed instead and the hero is not saved" | V `docs/standalone-windows.md` section 2 |
| So the GUI subsystem is the wrong switch for `didle.exe` | A `didle` built `windowsgui` would lose its console and so its clean stop; the safe forms are (a) keep the console subsystem and give the process a hidden console (`CREATE_NEW_CONSOLE` + hidden, or `conhost.exe --headless`, V: no window in drill 2 item 2) or (b) a second tiny GUI-subsystem launcher that starts `didle` with a hidden console | V (drill) + my inference |
| Stopping a console-less or hidden-console `didle` | needs a control channel that does not depend on a visible console: a control socket (AF_UNIX works on Windows 10 1803+, V `standalone-windows.md` section 2) or a helper that attaches to the console (V: the drill did exactly this, 2026-12-01, section 7) | V + inference |
| Autostart: Run key | `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, value is a command line of at most 260 characters, runs each logon, the system may delay it, no admin needed for HKCU | SRC https://learn.microsoft.com/en-us/windows/win32/setupapi/run-and-runonce-registry-keys |
| Autostart: user disable | Task Manager's Startup tab records enabled/disabled in `HKCU\...\Explorer\StartupApproved\Run` and leaves the Run value in place; a good app does not re-enable what the user disabled | S https://learn.microsoft.com/en-us/answers/a/4712947 (and others) |
| Autostart: Startup folder | `shell:startup` shortcut: what Syncthing documents and Ollama uses; needs a `.lnk` (COM; no stdlib writer) or a `.cmd`/`.bat` | SRC Syncthing autostart; S Ollama issue |
| Autostart: Task Scheduler | "At log on": what Syncthing documents; works with `/IT` in the user session (V drill 2 item 2) but shows a console unless wrapped | SRC + V |
| Service vs per-user process | Services run in session 0 without the user's desktop, profile folders or mapped drives; Tailscale and Syncthing use a service for unattended servers, Jellyfin supports both. The bundle's engine saves into the user's data folder and the game folder is the user's own; a per-user process is the natural fit (U: session-0 specifics not tested for `d2d`) | SRC Tailscale, Syncthing; U |
| Single instance | Already done: `didle.lock` (share-mode-0 `CreateFile`), "another didle is already running" | V |
| Notification area | New icons are hidden under the overflow arrow by default (Plex users report this); a tray icon is not guaranteed to be visible | S Plex forum thread above |
| SmartScreen and antivirus | Unsigned (D7); a second exe that watches a first adds to the false-positive risk; each `.exe` carries the Mark of the Web when downloaded by a browser | V `docs/standalone-windows.md` section 4 |

### 3.2 Linux

| Topic | Fact | Tag |
|---|---|---|
| Tray protocol | StatusNotifierItem replaces the old XEmbed tray; the fyne library's Linux backend speaks it over D-Bus | SRC https://github.com/fyne-io/systray ; SRC https://specifications.freedesktop.org/status-notifier-item/latest/ (page loads, property list not extracted) |
| GNOME | GNOME Shell shows no such icon by itself: the AppIndicator/KStatusNotifierItem extension adds support (enable with `gnome-extensions enable appindicatorsupport@rgcjonas.gmail.com`; Wayland needs a re-login); the fyne README recommends `snixembed` for GNOME-based trays | SRC https://github.com/ubuntu/gnome-shell-extension-appindicator , https://github.com/fyne-io/systray |
| KDE, others | KDE Plasma, Xfce, Cinnamon, LXQt and sway bars with a SNI host show it; the Syncthing Tray project lists these desktops as working | SRC https://github.com/Martchus/syncthingtray (their list; not per-desktop tested by me) |
| Headless servers | no tray host at all: fall back to the CLI and the dashboard | inference |
| Autostart: XDG | `~/.config/autostart/<name>.desktop`; keys `Hidden`, `OnlyShowIn`, `NotShowIn`, `TryExec`; files run at desktop start after login; a user file of the same name overrides a system one (`Hidden=true` disables) | SRC http://specifications.freedesktop.org/autostart/latest/ |
| Autostart: systemd user unit | `systemctl --user enable`, `loginctl enable-linger` to start at boot; Sunshine ships one; Syncthing documents it | SRC Syncthing, Sunshine pages |
| Hung-process policy | systemd: `Restart=on-failure` (recommended for long-running services), `RestartSec=`, `StartLimitBurst=`, and `Type=notify` with `WatchdogSec=` (the service must send `WATCHDOG=1`; otherwise it is killed with SIGABRT and restarted when `Restart=` allows). The notify protocol is a datagram on `$NOTIFY_SOCKET`, so a stdlib-only launcher can send it (U: not written) | SRC https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html |
| Desktop notifications | `notify-send` (libnotify) or the `org.freedesktop.Notifications` D-Bus interface | SRC beeep README (notify-send fallback) |

### 3.3 macOS (later, D2)

Menu-bar items need cgo with `fyne.io/systray` (V: darwin build failed with CGO off), an `.app` bundle with `LSUIElement` to hide the Dock icon (SRC fyne README), and a LaunchAgent plist in `~/Library/LaunchAgents` for autostart (SRC Syncthing autostart page). The Electron app already has a universal macOS build with a template menu-bar image (V `docs/desktop-electron.md`), never seen on a real menu bar. Not planned beyond a note here.

## 4. How the monitor should learn the state (design constraints)

All options share one contract; define it once, in the launcher.

1. **`data/state.json` schema 2** (additive; today's four keys stay): `schema`, `state` (`starting`, `running`, `stopping`), `version`, `data` (absolute), `bot_pid`, `engine_pid` when known, `updated` (a heartbeat the launcher rewrites about every 5 s), `ctl` (path of the control socket), `exit_hint` empty while running. Atomic write (temp + rename) as today. Still NO token. A reader treats it as "running" only if the lock is held or the pid is alive AND `updated` is fresh; a stale file with a dead pid means "crashed".
2. **`data/last-exit.json`** written by the launcher on every exit, clean or not: time, exit code, one-sentence reason (the same sentence it prints), which child died. This is what a tray (or `didle status`) shows after a crash, and what a crash notification quotes.
3. **A control socket** (AF_UNIX, in the existing run folder, owner-only directory) answering `status`, `stop`, `open`. `didle stop` connects and the running launcher performs the normal ordered stop (bot saves first). This is the clean-stop route when there is no visible console (Windows), and the only part of the contract that needs new server code beyond state files.
4. **`didle status [--json]`** reads 1 and 2, never needs the token, prints one line (human) or the JSON, exit 0 running, 3 starting or stopping, 4 not running (clean), 5 crashed (stale or `last-exit.json` with a non-zero code), 64 setup.
5. **Hero-level health** (progress / stall / recovery / death, a needs-you count, an update banner) comes from the dashboard API with the token, read by the launcher itself from `data/watch.token` (same user, same folder) and folded into the heartbeat as `hero` and `attention` fields. Whether `/api/uptime` and `/api/notices` answer a token-bearing GET from loopback is U and a slice-1 test. The monitor never speaks to the dashboard.
6. **Status levels** (what any front end shows), derived only from the above:

| Level | Condition | Tray icon | Menu emphasis |
|---|---|---|---|
| Not running | no state file, lock free, last exit clean | grey | Start, Open data folder |
| Starting | `state=starting` | grey with a dot | Open logs |
| Running | `state=running`, heartbeat fresh, `hero` = progress | normal | Open dashboard |
| Game running, quiet | `hero` = stall or recovery (informational) | normal + small dot | Open dashboard |
| Needs attention | `attention` > 0 (a question for the player), or `hero` = death | amber (SNI `NeedsAttention`) | Open dashboard first |
| Update ready | update state `ready` | normal + badge | Apply on next start / Check for updates |
| Unresponsive | process alive but heartbeat older than 30 s | amber | Restart (control socket, then kill after grace), Open logs |
| Stopping | `state=stopping` | grey | (no actions) |
| Crashed | stale state file and dead pid, or `last-exit.json` with code != 0 | red | Open logs, Start, show the reason |

The SNI spec defines the three Status values Passive, Active, NeedsAttention (U: I could not extract the text from the spec page; the names are from memory). Nextcloud's five icon states are the nearest shipped analogue (S, table above).

Hung engine, in order of who handles it: `d2d` hang or growth: the RSS watchdog and the bot's own stall exit (V, existing). Hung `d2bot`: the launcher's dashboard probe (item 5) fails for 3 samples, `attention` says so, and the monitor offers Restart (which kills after the grace). Hung `didle`: the heartbeat stops, the monitor shows Unresponsive; on Linux a systemd user unit with `WatchdogSec=` restarts it (section 3.2); on Windows only the user can act (Restart in the tray, or Task Manager, whose kill ends everything through the Job Object, V).

**Security rules for every front end (and a test list for slice 1):**
- The loopback binding stays the default (D6, V). `state.json`, `last-exit.json` and the socket carry no token and sit in `data/` (0600 files; on Windows the launcher already secures `data` by SID, V `standalone-windows.md` section 7) and the run folder (0700).
- A monitor never opens a listening port. It reads files and talks to the control socket, so it adds no network surface.
- A monitor never prints, copies or tooltips the token. "Open dashboard" runs `didle --open` (the launcher reads `data/watch.token` and opens the same URL `--open` opens today; the link in the browser history holds the token, an existing property, V `main.go` announce).
- In `lan` / `tailscale` mode `state.json.dashboard` holds the exposed address; the monitor displays it but does not change access. "Stop" and "Restart" work only through the control socket, which is not exposed in any mode.
- The control socket is the one new privileged interface: owner-only directory (the existing launcher run-folder check is U for pre-existing directories, V `standalone-bundle.md` last bullet of "Not proven"), a one-line request protocol, no arbitrary commands.

## 5. Constraints from the repo rules

- **Go standard library only, no `go.mod` edits** (AGENTS.md). `fyne.io/systray` (Apache-2.0) brings `godbus/dbus/v5` and `golang.org/x/sys` (V: scratch `go.mod`). So a tray cannot live in the main module. The repo already has the pattern for code outside it: `apps/desktop-electron/go.mod` is a stub "so `go list ./...` of the main module ignores the folder" (V `docs/desktop-electron.md`). A nested module `apps/didle-tray/` with its own `go.mod` leaves the root `go.mod` untouched and is built by its own CI step. Caveat: the earlier `apps/desktop` note says a nested `go.mod` made the merge gate's `go test -race ./apps/desktop` fail, so the gate and ownership files need an explicit entry (V `docs/desktop-app.md`; the coordinator edits `docs/OWNERS`). **User decision needed** (section 8, item 2): accept a third-party dependency in a separate, optional binary.
- The tray stays dumb: it shells out to `didle` for every action (`status --json` poll, `--open`, `stop`, `--update --check`). That keeps all contract logic in the stdlib launcher, makes the tray replaceable, and means the dependency never touches the bot or the engine.
- **GPL and shipping an extra binary** (U on counsel; S from the repo's own docs): the bundle's duties are exact source for every binary and notices for every third-party component, enforced by the launcher refusing a folder without `licenses/` and `SOURCE.txt` (V `docs/standalone-bundle.md`), and an owner review of the licence checklist (ADR 0032 D8, V `docs/standalone-licences.md`). A tray binary adds: its source (our own module) plus the three libraries' license texts (Apache-2.0 for fyne.io/systray, and godbus and x/sys under BSD-style licenses: I did not fetch those two texts, U) into `release/licenses/`, a line in `SOURCE.txt`, and a line in the manifest part that carries it. Apache-2.0 into a GPL-3.0 whole is the usual compatible direction (U: not checked against the checklist). Extra file means extra `didlepack` input (`--didle-tray`), a place in the signed manifest `bin` part, and the Windows update rule (a running exe cannot be overwritten, V `standalone-windows.md` section 6): the tray must exit before the swap, or sit in a part replaced at next start. Slice 3 owns that.
- No signing (D7): a second unsigned `.exe` doubles the SmartScreen prompts a user clicks through on the first run (U count of prompts; one per exe downloaded separately, none inside one zip extracted by Explorer except the Mark of the Web on each file, V standalone-windows section 4).
- Build flexibility rules in AGENTS.md do not apply (no class or skill logic here); no live game is needed for any code slice except the final drill.

## 6. Options

| | **A. No tray: status, stop, background, autostart, notifications** | **B. Separate Go tray companion `didle-tray`** | **C. Reuse the Electron app** | **D. Tray built into the launcher** |
|---|---|---|---|---|
| What | The section 4 contract plus `didle status/stop`, `--background` (hidden console or setsid), `--autostart on/off/status`, crash and needs-you notifications via `notify-send` / a Windows message box | A on top, plus a nested module `apps/didle-tray` (fyne.io/systray): icon, status levels, menu, polls `didle status --json`, shells out to `didle` | Add a "local mode" to `apps/desktop-electron`: it starts `didle`, reads `state.json`, shows status, tray menu already built | `didle` itself becomes the tray process; engine stays its child |
| Cost (my estimate, U) | S: about 3 slices of 400 lines of Go each, stdlib only | A + 1 slice (about 400 lines + icons + CI) + packaging | M: a local-mode design (research doc phase 6, never built), real-desktop verification of the existing tray, a second update path | M-L: GUI subsystem split, event loop, cgo-free libs still needed (deps in the main module) |
| Size | 0 | +2.8 MB (Windows) / +4.3 MB (Linux) per V build (stripped, one menu item; a real menu with icons is U, likely 3 to 6 MB) | about 100 MB (accepted 2026-11-10 for the Docker viewer; V doc) | same as B but inside `didle` |
| Risk | Windows hidden-console stop path (U until a real Windows run); `Notifications` on Windows are weak | Linux: no tray on stock GNOME; Windows: icon hidden under the overflow arrow; an unsigned second exe; the dependency decision; a nested-module gate | Two updaters (Electron feed `desktop-v*` vs `didle`'s manifest), Linux AppImage sandbox and tray host unknowns, D5 says "maybe not Electron", never run on a real desktop | The Windows console is lost (V: graceful stop needs it), forces the stdlib-only rule to break for the supervisor itself, cross-platform event loops in the process that holds the engine |
| Platforms | Linux, Windows now; macOS: `launchd` + `osascript` later | Windows, KDE/Xfce/Cinnamon (with a SNI host), GNOME with the extension; macOS needs cgo and an `.app`; headless: nothing (falls back to A) | Windows, macOS (built), Linux with a tray host | same as B, tied to one process |
| Fit with D1-D10 (ADR 0032) | D1 yes (no new process model), D2 yes (Linux and Windows both), D5 yes (dashboard stays the UI), D6 yes (no new port), D7 neutral | D1 yes (child model unchanged, a sibling process), D5 yes (not a window shell; a status icon), D6 yes if the security rules hold, D7 mild negative (one more unsigned exe) | D5 conflicts with "maybe not Electron" and "not scheduled"; D1 stays | D1 conflicts (supervisor and UI in one process); D7 neutral |
| Verified on a real desktop? | No (nothing is) | No | The Electron tray: no | No |

Verdict: A is needed whatever else is chosen (a tray without a status contract is guesswork, and headless Linux, GNOME-without-extension and a user who hides the icon all need A). B is the smallest tray that respects the repo rules. C duplicates a second update system and a 100 MB runtime for an icon. D is the worst fit with Windows (section 3.1).

## 7. Recommended plan (A now, B after a decision), sliced

All slices are docs + Go in their own paths; none starts a live game except the drills in 7.4. Models: Sonnet worker for 1, 2, 3; Sonnet live agent only where noted.

### 7.1 Slice `didlestate`: contract and `didle status`/`stop` (stdlib, Linux + Windows code)

- **Owns:** `cmd/didlebundle/` (state, control socket, status command), `docs/standalone-bundle.md` (a section), a new `docs/contracts/` row only if the coordinator names it.
- **Does:** state.json schema 2 with heartbeat; `last-exit.json`; control socket + `didle stop` / `didle status [--json]` with the exit codes of section 4; the launcher folds `hero` and `attention` from the dashboard API using the token it can read; a table of exit codes in `docs/standalone-quickstart.md`.
- **Tests (V offline):** fake runner and clock: heartbeat freshness, crash classification (stale pid, dead pid, non-zero last-exit), `stop` runs the ordered stop (bot first) against a fake supervisor, `status` never prints a token (grep of its output), socket directory mode check, `GOOS=windows go vet`.
- **Real machine, by whom:** Linux: any agent on a Linux box (`didle` against the fake game folder, `kill -9` the launcher, see `status` say crashed). Windows 11: the Windows drill agent over ssh can verify `didle stop` via the socket against a launcher started without a console (the drill already did this with WMI and a helper), V-able without anyone looking at a screen.

### 7.2 Slice `didlebg`: background start, autostart, notifications (stdlib)

- **Owns:** `cmd/didlebundle/` (background + autostart + notify files), `docs/standalone-quickstart.md`.
- **Does:** `didle --background` (Windows: re-launch self with a hidden console, `CREATE_NEW_CONSOLE` hidden or `conhost.exe --headless` as proven in drill 2; Linux: `setsid`, stdout to the log; prints the dashboard link and exits); `didle --autostart on|off|status` (Windows: HKCU Run via `reg.exe`, command line within 260 characters, never touches `StartupApproved`, `status` reports a user-disabled entry honestly; Linux: `~/.config/autostart/didle.desktop` with `TryExec`, plus an optional `--systemd-user` that writes a unit with `Restart=on-failure` and `WatchdogSec=`; macOS stubbed to "not yet"); notifications from the launcher on crash and on "needs you" (Linux `notify-send` when present; Windows a `MessageBoxW` only for a crash, because a balloon needs a tray; both off by `--no-notify` and a setting); a one-sentence explanation in the wizard whether autostart is wanted (default no).
- **Tests (V offline):** the written `.desktop` file and unit text, the `reg.exe` argument list and the 260-character check against a long bundle path, argv for the hidden re-launch (fake exec), notification command lines with a fake exec, nothing written when `--dry-run`.
- **Must be verified on real desktops (U until then):** Windows 11 interactive session: after a logon the process runs with no window, `didle status` says running, the dashboard link works, Task Manager's Startup tab lists it and disabling it there is respected; the crash message box appears and does not hide behind other windows. Linux KDE and GNOME sessions: autostart at login, `notify-send` toast visible. By: the user, or an agent driving a real interactive Windows session (ssh cannot see the notification area or a message box); screenshots only of the game window or the Windows PC the drills already use, never the user's own desktop.

### 7.3 Slice `didletray`: the optional companion (needs decisions 2 and 3)

- **Owns:** `apps/didle-tray/` (own `go.mod`, `fyne.io/systray`), `docs/didle-tray.md`; coordinator for `didlepack`, workflow and `release/licenses/` (a second small card owns those: `didlepack` and `.github/workflows/didle-release.yml`).
- **Does:** reads `didle status --json` every 2 s (no files of its own, no sockets); sets the icon and tooltip from the level table; menu: Open dashboard, Pause/Resume (only if a control verb exists, otherwise omitted), Restart, Stop and quit app, Open data folder, Open logs, Check for updates, Start at login (calls `didle --autostart`), Quit tray only. No menu item can change `access`. Linux without a SNI host: the program notices (D-Bus registration fails) and exits 0 after logging one line, so autostarting it is harmless. Windows built `-H=windowsgui` (its own binary, so no console problem), Linux CGO off; macOS later with cgo on the Mac runner.
- **Tests (V offline):** a fake `didle` script returning each status JSON; a pure function from status to (icon, tooltip, items) tested for every level in section 4; on Linux an automated D-Bus check under Xvfb with a fake StatusNotifierWatcher that the item registers (V-able, pixels not).
- **Must be verified on real desktops:** Windows 11 (icon visible or pinned out of the overflow, tooltip, right-click menu, Open dashboard, Stop saves the hero: `.d2s` time changes) by the user or an interactive-session agent; Linux KDE Plasma (icon and menu), GNOME with and without the AppIndicator extension (documented behaviour: no icon without it), Xfce or Cinnamon if available. macOS: out of scope.

### 7.4 Slice `traydrill`: one real-desktop verification run (after 7.2 and 7.3)

A checklist doc like `docs/probes/bundle-windows-drill3-*.md`: Windows 11 (double-click, `--background`, autostart, crash by killing `d2bot`, window X behaviour, hidden-console stop), Linux KDE and GNOME. Owner of the machines: the user; an agent may script what ssh can reach (process lists, registry, `status` output) and records the rest as the user's answers.

### 7.5 Not now

macOS menu bar (needs cgo and a `.app`), a Windows service, a native window shell (ADR 0032 D5), tray notifications richer than crash and needs-you, any change to `apps/desktop-electron` beyond a banner pointing here, `energye/systray` (no advantage found, V builds the same).

## 8. Decisions the user must make

1. **Go for slices 1 and 2 (no tray, stdlib only)?** Recommended yes: they remove the "close the window and lose progress" hazard, give `didle status` and a clean stop, and are needed by any tray.
2. **May a tray be a separate optional binary with an external dependency** (`fyne.io/systray` Apache-2.0, plus `godbus/dbus` and `x/sys`), in a nested module outside the stdlib-only main module? If no: the only stdlib-only choice is a hand-written Win32 tray for Windows (U, about 300 lines) and no Linux tray. Recommended yes, optional, never started by `didle` itself.
3. **What does double-clicking `didle.exe` do on Windows?** (a) keep today's visible console (honest and simple, but closing it loses progress); (b) run in the background with no window and print/offer the dashboard link (needs slice 2 and ideally the tray, else the user has no icon to quit from); (c) background only when started by autostart. Recommended (c), with a wizard question, and a first-run note that explains the console.
4. **Autostart default:** off, offered in the wizard (recommended), or on after the first successful run? And the Windows route: HKCU Run (recommended: no `.lnk` writer needed, one `reg.exe` call) vs Startup folder vs Task Scheduler.
5. **Is the Windows service route out?** Recommended: per-user process only (the engine uses the user's folders), revisit for a future always-on server profile; Tailscale and Syncthing show the service model works for servers (SRC).
6. **May "Open dashboard" use the token** the way `--open` does (the link, with the token, in the browser history)? Recommended yes; the alternative is a login-less local route in the dashboard, which would be a new design.
7. **Notifications:** on by default for crash and for a needs-you question, off for everything else, with a setting? (Windows crash notice is a modal message box until a tray exists.)
8. **Electron:** freeze `apps/desktop-electron` as the Docker-line viewer and stop treating it as the stand-alone window (recommended), or schedule the research doc's "local mode"? ADR 0032 D5 already says "later, maybe not Electron"; a one-line update of that wording would be the coordinator's.
9. **Linux GNOME:** document the AppIndicator extension and ship nothing for it (recommended), or also ship a systemd user unit by default?

## 9. Not verified, dead ends, and open questions

- **No tray icon was ever shown by any code of ours on a real desktop.** The Electron tray ran only under Xvfb with no tray host (V `docs/desktop-electron.md`). This doc's tray design is untested everywhere; slice 3 and the drill exist for that.
- U: whether `/api/uptime`, `/api/notices` and `/api/update/status` accept a token-bearing GET from loopback (the launcher reading them itself); the auth wrapper was not read.
- U: the Tailscale GUI-to-service transport today (I found the old TCP design and its fix, not the current one); Ollama's tray-to-server supervision; Plex's internals; the Minecraft, Emby, Home Assistant and Transmission tray designs (not researched).
- U: license texts of godbus/dbus and golang.org/x/sys were not fetched; the Apache-2.0 / GPL-3.0 compatibility claim is the usual rule, not checked against our checklist (owner review per ADR 0032 D8).
- U: size of a real tray (icons, menu); I measured a one-item program only.
- U: that `CREATE_NEW_CONSOLE` with `SW_HIDE` keeps CTRL_BREAK delivery for our stop path, and that a `MessageBoxW` from a hidden-console process is visible. The drill proved `conhost.exe --headless` and a WMI-started hidden console, not these two forms.
- Dead ends considered: `windowsgui` for `didle.exe` (loses the console that the graceful stop needs, section 3.1); `getlantern/systray` (needs cgo and GTK headers on Linux, V build failure); trusting the fyne README's "requires cgo" (V: Linux and Windows build without it, so the README is stale for those); Tauri and Wails trays (second language or cgo/GTK4 stack, alpha-to-beta status); an in-launcher tray (section 6, D).
- Scratch build for the library table: a throwaway module outside the repo (no file of it is committed); command was `CGO_ENABLED=0 GOOS=<os> go build` of a program that calls `systray.Run` with one menu item, Go 1.27.3, 2026-12-02.
