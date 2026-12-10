# Phone-home audit: what can leave the machine (d2d engine and Go side)

> status: research note, 2026-12-10, read-only audit by reading source and `strings` on one engine binary. No game, no network, no builds. Follow-up to docs/research/standalone-app-feasibility-2026-12-10.md. Not legal advice (docs/research/legal-note.md).

Tags: V = read in the source or measured in a binary here; S = secondary or a doc's claim not re-checked; U = not verified. Targets classic 1.14d, not D2R. No DSN, key or private host is written here, only host classes. Source trees read: the engine fork checkout (a recent worktree of it, the `apps/` and `CMakeLists.txt` files) and this repo at `main` (1767faa24). Line numbers refer to those.

## 1. Verdict

The engine cannot send anything unless BOTH an opt-in flag and a DSN are supplied, and the bundle supplies neither (V). The Go side makes no automatic outbound request by default; every outbound call is either loopback, user-click, or opt-in (V). Three things still need a belt-and-braces guard before the friends beta (section 5): the engine build can embed a DSN through the Qt launcher, our bundle never tests that the flag stays out, and a user environment variable could supply the DSN.

## 2. The d2d engine (C++, fork of upstream)

### 2.1 Facts (all V from source unless noted)

- Sentry Native 0.17.3 with the Crashpad backend is compiled into `d2d` unconditionally: `apps/d2d/CMakeLists.txt:20` sets `SENTRY_BACKEND crashpad`, line 272 `target_compile_definitions(d2d PRIVATE D2D_WITH_SENTRY)`, line 276 links `sentry`. There is no CMake option to build without it. The only related options are `D2D_SENTRY_PREFIX` (use a prebuilt static Sentry, the Flatpak path, line 11) and, in the launcher, `D2D_SENTRY_DSN` (`apps/launcher/CMakeLists.txt:17`). Screenshot capture by Sentry is off (`SENTRY_SCREENSHOT none`, line 26).
- Start-up is opt-in in two places. `apps/d2d/main.cpp` `start_sentry()` (about lines 180-230) runs only when `--send-crash-reports` is on the command line (`SentrySession(requested, ...)`, line 1762; flag declared line 1710; default false, line 1681). It then reads the DSN from the environment variable `SENTRY_DSN` (line 182); if unset it logs a warning and stays off (line 184). Sentry never initialises otherwise, so a crash only produces the normal OS behaviour.
- When enabled it sends, per `apps/README.md` (S: documentation, consistent with main.cpp lines 215-227 which set cpu model, arch, logical CPUs, memory, OS): minidumps (may contain game memory), hardware and OS details, GPU model, warning/error log breadcrumbs, optional notes from `D2D_CRASH_NOTES`, and about once a second the latest 800x600 game framebuffer (`SentryFrameAttachment`, main.cpp about line 250). Destination class: a third-party SaaS crash-ingest host (EU region), set by the DSN.
- Who supplies the DSN: only the upstream Qt launcher. `apps/launcher/CMakeLists.txt:17-19` has a non-empty default `D2D_SENTRY_DSN` cache value (a public client DSN; not repeated here). `apps/launcher/main.cpp:1059-1062` passes `--send-crash-reports` and `SENTRY_DSN` to the child only if the user ticked the crash-report box, which is stored as `privacy/sendCrashReports`, default false (line 728). The checkbox is greyed out when the DSN is empty (line 567).
- Upstream statements agree: "Nothing sends telemetry. d2d's crash reports are off unless they turn them on in the launcher" (engine `AGENTS.md`, rule 4; S, a doc).
- The bundle does not start the engine through that launcher. `internal/apppreset/apppreset.go:11` `D2DArgs = "--item-verbs --vault-verbs --vault-pay --read-combat"`, built in `cmd/didlebundle/plan.go:204-210`. No `--send-crash-reports` appears anywhere in Go code (grep, V). The container build path is explicit: `deploy/d2d-container/Dockerfile.d2d:22` passes `-DD2D_SENTRY_DSN=` (empty) and line 77 sets `SENTRY_DSN=` empty; `tester_image_test.go:90-92` asserts both and that `entrypoint.sh` has no `send-crash-reports`. `crashpad_handler` is copied beside d2d (`Dockerfile.d2d:29`) but only started by `sentry_init`, which is never called.
- Binary check (V): `strings -a` on the Linux build `d2d.line20261209-e882f88b-linuxbuild` finds the flag text (`--send-crash-reports`, `--enable-crash-test requires ...`, `SENTRY_DSN`, `D2D_CRASH_NOTES`) so Sentry IS compiled in, and finds NO sentry ingest URL or `https://` DSN (the nine hits of a loose "ingest|sentry.io" pattern are C++ mangled names, checked by eye). That fits the design: the DSN lives in the launcher, not in `d2d`.
- Other engine network use: the Qt launcher (not shipped by us, U whether the friends bundle includes it; the Go bundle starts `d2d` directly) calls the GitHub releases API at start (`apps/launcher/main.cpp:675,1158-1165`, an update check with a `d2d-launcher` user agent, no auth) and downloads the Blizzard patch on a button (line 1105). The `d2d` binary itself links no HTTP client of its own that I found (U: not a full grep of `components/`, which turned up no `http` URL in `apps/d2d/main.cpp` or the launcher beyond the above). The `ffmpeg` in the tree is built Bink-only (`deploy/d2d-container/context.sh:94-95`, S), so no network protocols.

### 2.2 Residual risk

1. Anyone who runs `d2d --send-crash-reports` with `SENTRY_DSN` already in the environment turns reporting on, with game-memory dumps going to a third party. Our code never does, but nothing blocks it (nothing scrubs the env, no test pins the flags).
2. A friends build that bundles the upstream Qt launcher, built with the default `D2D_SENTRY_DSN`, would show a (default off) opt-in box that names the third party. That is a consent flow, acceptable, but "nothing talks to ..." statements must then say "unless you tick the crash-report box" (the upstream wording).
3. The legal note's "crashpad" third-party row stays valid: the code ships and is linked even when dormant.

## 3. The Go side: every outbound call

Found with `grep -rn 'http.Get|http.Client|NewRequest|Dial(' internal cmd` (non-test). Many `net/http` imports are servers (`internal/watch/*`, `internal/access`, `internal/danger`, `internal/viewport`, `internal/metrics`) and are loopback by default (`D2BOT_ADDR` 127.0.0.1:8420, `cmd/d2bot/main.go:73`; access "loopback" default, `cmd/didlebundle/settings.go:22`).

| Component | Outbound call | Destination class | Default | Opt-out | Data sent | Tag |
|---|---|---|---|---|---|---|
| `cmd/didlebundle/update.go:406` startupCheck (`internal/didleupdate/fetch.go:249`) | GET releases list, then a signed MANIFEST and signature | public code-host releases API (the bot repo), or the host in `D2BOT_UPDATE_FEED` | OFF (`update_check` absent = off, `settings.go:25`); at most once a day when on (`update.go:409`) | leave setting off; `D2BOT_UPDATE` = `off` blocks even the manual path (`update.go:71`) | URL path, `Accept`, `If-None-Match` etag, user agent `didle-updater/<installed version>`; the host sees the client IP. No OS or hardware fields in the request. | V |
| `cmd/d2bot/update.go:44` and `didleupdate` (dashboard "update") | same API plus asset download, signature verified before use | same | click only ("Nothing downloads without a dashboard click", `update.go:141`) | do not click | as above, user agent `didle-updater/<version>` | V |
| `internal/selfupdate/feed.go` | the same client, pointed at a self-chosen https feed | the friend-pack sender's own static host; host allow-list is exactly that host | only when `D2BOT_UPDATE_FEED` is set; the friends pack writes it from its `UPDATE_FEED` file (`tools/friendpack/install.sh:140`) | empty `UPDATE_FEED` file | as above | V |
| `internal/launch/download.go:18`, `cmd/didlebundle/patchdl.go`, `wizard.go:543` | GET the 1.14d patch installer | a Blizzard-hosted plain-http FTP-path URL (not Battle.net), SHA-256 and size pinned | only when the first-run wizard offers it and the user accepts (`OfferPatch`) | decline; supply the patch file by hand | a plain GET (client IP, standard Go user agent) | V for the call, U for the wizard prompt text |
| `internal/support/send.go:68` via `cmd/d2bot/supportwire.go` | POST of a support-bundle zip | the URL in `D2BOT_SUPPORT_URL`, written by the friends pack from `SUPPORT_URL` (`install.sh:142`); never follows redirects | user action (a code-checked "send" in the dashboard) and only if the URL is set | empty `SUPPORT_URL` | the zip the user created, bearer token from the pack | V for the code, S for the user-action claim (docs/support-bundle.md not re-read) |
| `internal/watch/unlockalerts.go:286-303` | POST of alert text to a webhook or ntfy topic | whatever URL the owner configures | OFF (`Enabled` false; `NewSender` returns nil, nil; the consent line says "Nothing leaves this machine") | leave off | the alert text at or above a severity | V |
| `internal/d2dmesh/node.go:127,298`, `cmd/d2dnode` | POST gossip to peer nodes over https | peers listed as seeds; listens on loopback by default (`main.go:42`) | not part of the bundle (lab tool, separate binary) | do not run `d2dnode` | job and node tables | V (not shipped, U that the pack excludes it) |
| `cmd/didleboot/real.go:90-94`, `internal/server/remote.go:39,160`, `cmd/d2bot/supportwire.go:235`, `cmd/d2dview/feed.go:284`, `internal/watch/tapcapture.go`, `cmd/d2watch/registry.go:216` | GETs to the bot, watch, tap or remote dashboard | loopback or the owner's own configured address | on, local | n/a | status JSON, frames | V |
| `cmd/d2dnode`, `cmd/d2fleet`, `cmd/d2scenario`, `cmd/d2soak`, `cmd/d2feed`, `cmd/didlebundle/monitor.go` | lab and release tooling HTTP | lab hosts or the owner's feed | not run by a friend | n/a | lab data | S (not read in detail; excluded from the pack by design, U) |

No third-party telemetry, analytics, license check, Discord or Kick call exists in the Go code (grep of `https?://` literals in non-test Go found only the code-host API base in `selfupdate` and `didleupdate`, the Blizzard patch URL and error-message text, V). The metrics package is a local Prometheus text endpoint, not a push (`internal/metrics/registry.go`, V).

### 3.1 The environment the bundle gives d2d

`cmd/didleboot/real.go:43-51` and `internal/launch/lifecycle.go:48,87` pass `os.Environ()` through to children and add only `PATH`, `DIDLE_*` and `D2D_BIN`. Nothing sets or clears `SENTRY_*` or `D2D_CRASH_NOTES` (grep, V). The bundle plan (`cmd/didlebundle/plan.go:185`) builds its own env list, which I did not trace for pass-through of the parent environment (U).

## 4. Statement check

- "Offline tool / nothing talks to Battle.net": true as worded. Caveats to reword: the wizard may fetch the patch from a Blizzard-hosted URL over plain http (hash-pinned), and the optional update check and support send talk to a code host or the sender's host.
- "Nothing sends telemetry" (upstream): true for the shipped d2d defaults; crash reporting is a consent feature of the upstream launcher, not the bundle.

## 5. Recommendations before the friends beta

1. Pin the engine flags with a test (bot-only, small). Add a test next to `internal/apppreset` asserting `D2DArgs` and the plan's d2d arguments never contain `--send-crash-reports` or `--enable-crash-test`, and that the plan env never sets `SENTRY_DSN` (mirror of `deploy/d2d-container/tester_image_test.go:90-92`, which covers only the container). Owner file: `internal/apppreset` and `cmd/didlebundle/plan.go:185-212` tests.
2. Scrub the child env (bot-only, 3 lines). In `cmd/didleboot/real.go:44` (and the equivalent of `plan.go:185`) drop `SENTRY_DSN`, `SENTRY_*` and `D2D_CRASH_NOTES` from the environment given to d2d. This removes residual risk 1 for a friend who has a Sentry DSN exported in a shell.
3. Build the shipped engine with an empty launcher DSN: `-DD2D_SENTRY_DSN=` on the engine configure, as the container already does (`Dockerfile.d2d:22`). Verify the standalone-bundle build recipe does the same (U: I did not find it; docs/standalone-bundle.md not re-read). If the Qt launcher is ever shipped to friends, empty DSN greys out the crash box (`main.cpp:567`).
4. Optional hard guarantee (fork-only, private/GPL fork): there is no existing CMake flag that compiles Sentry out. Add a fork option, for example `D2D_ENABLE_SENTRY` (default ON upstream, OFF in our builds), guarding `apps/d2d/CMakeLists.txt:272-276` and the `D2D_WITH_SENTRY` code paths in `apps/d2d/main.cpp`. Tradeoff: a fork patch to carry and push the same day (AGENTS.md); `--send-crash-reports` would then error "not built". Recommendation: do 1 to 3 first; take 4 only if a friend will run unattended on a network we do not control, because the binary check already shows no DSN is present. Not done here (docs only).
5. Docs and wording: put the table in section 3 into the friend pack README (what is off, what is opt-in), and add to the legal note that crashpad is linked but dormant. Keep the update check as it is (default off) for the beta; if the beta wants it on, say plainly that it sends the client IP and version string to the code host or feed host and nothing else (V, user agent only).

## 6. Open questions

- Does the friends bundle ship the Qt launcher, or only `d2d`? (Changes 2.1 "other engine network use" and recommendation 3.)
- Which CMake invocation builds the bundle's `d2d`; is `D2D_SENTRY_DSN` explicitly empty there?
- Does `cmd/didlebundle/plan.go:185` start children with the parent environment? (Decides if recommendation 2 needs two edit sites.)
- `components/` of the engine was not grepped for raw sockets; run `strings` for `curl`, `getaddrinfo` use only if a network sandbox test is wanted. A real proof is a run in a no-network namespace logging connect attempts (not done: no game runs allowed here).
