# Issue draft (local, NOT posted): a small, versioned modding and automation API for d2d

> status: draft 2026-11-29 (card modapiissue, TASK-1324). Nothing posted, pushed or commented; it goes out only on the user's go. Upstream state read at upstream main `52b4e211d` (2026-11-29, V `git log -1 upstream/main` in the fork checkout). Fork evidence from the private remote's `didle/integrate-20261129` (tip `1475e4828`) and the F-drafts in this folder. Tags: V verified (how said), S secondary (a doc or log), U unverified. Not verified live (no game used). Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md), row M1.

Notes for the user before posting:

- The maintainer has said upstream stays a clean reimplementation until 1.0 (S: our ADR 0003 amendment of 2026-11-07). The draft therefore asks for a direction and offers a first slice that changes no game behaviour; it does not ask for features.
- Post as an issue (a discussion), not a PR. Do not link the private remote. Commit hashes below are for us; the posted text names features, not hashes.
- Trim to taste: sections 1, 2, 5, 6 and 9 are the core; 3, 4, 7 and 8 can be collapsed under `<details>`.

## Title (proposed)

Proposal: a small, versioned, opt-in API for tools and mods (building on devctl)

Suggested labels: `discussion`, `enhancement`, `devctl` (whichever exist; U which labels the repo has).

## Body (proposed)

### 1. Summary and motivation

d2d already has most of what an automation or modding API needs: a control socket (`devctl`), a headless mode, a fixed seed, and a data stack that reads a patch MPQ first. Today these are documented as local development tools, and each verb's reply format is free text that can change with any commit.

We keep a fork of d2d for an idle-play bot. Over the last month the bot needed about fifteen additions to that surface (listed in section 3). Most of them are general, not bot-specific: a deterministic clock, machine-readable state, a capability list, stable input verbs.

People who would use a stable surface: bot and automation developers, mod authors (table changes without repacking an MPQ), test harness authors (upstream's own `tests/*_d2d.py` scripts are clients of devctl), and accessibility tools (screen readers, alternative input, overlays that need state, not pixels).

The proposal keeps d2d a clean reimplementation: everything is off by default, nothing changes game rules, and the first steps are documentation and a version number on what already exists.

### 2. What d2d offers today (upstream main `52b4e211d`)

| Surface | What it does | Tag |
|---|---|---|
| `--devctl <path>` | AF_UNIX stream socket, one client, LF-terminated text lines, replies end `ok` or `err <why>`; pumped once per main-loop tick, zero cost when not listening | V read `components/devctl/devctl.hpp`, `docs/control_channel.md` |
| Platforms | Same socket on POSIX and Windows 10 1803+ (Winsock AF_UNIX); no channel on PS Vita and Switch (no Unix sockets, `listen()` logs and d2d runs without it) | V read `devctl.hpp` header comment, `docs/control_channel.md` "Windows", "PS Vita and Switch" |
| Build gating | devctl is always linked into `apps/d2d` (no CMake option); gated only at run time by the flag | V read `apps/d2d/CMakeLists.txt` (link list), `CMakeLists.txt` options |
| Verbs | 17 top-level verbs registered in `apps/d2d/devctl/verbs.hpp` (`screenshot`, `info`, `quit`, `click`, `rclick`, `key`, `text`, `move`, `wheel`, `touch`, `pad`, `save`, `cmd`, `npcs`, `monsters`, `ground`, `menu`, `state`, `items`, ...) plus 53 documented `debug` sub-verbs in `debug_*.cpp` | V `grep -c` on `verbs.hpp` and on the doc's `debug` rows |
| `cmd <what>` | Sends a command straight to the World as a remote client would (`move`, `skill`, `interact`, `pickup`, `select`, `belt`, ...) | V read `docs/control_channel.md` |
| State reads | `state` (one line of `key=value`), `monsters`, `ground`, `npcs`, `menu`, `items` (hover text), `debug view / players / level / grid / warps / objects / ...` | V read `docs/control_channel.md` |
| Setup writes | `debug stat`, `debug statpts`, `debug points`, `debug equip`, `debug quest`, `debug goto`, `debug kill`, `debug difficulty`, ... (always available when the socket is on) | V read `docs/control_channel.md` |
| Headless | `--headless` (SDL dummy driver, software renderer); exits at once without `--devctl` | V read `apps/d2d/main.cpp` flag help and the exit log line |
| Repeatability | `--seed` fixes the map seed; `--no-save`; `--start-screen / --start-class / --start-name` | V read `main.cpp` flags |
| Deviations | `--toggle name=on|off` switches d2d's own deviations from game.exe (autoloot, trans_roof, light_grid, ...) | V read `main.cpp` |
| Data | The MPQ stack is first-match-wins with the patch archive first, so a modded `patch_d2.mpq` loads; the table loader warns when row counts differ from 1.14d ("a mod, or another version") | V read `components/mpq/mpq.hpp`, `components/game/gamedata/gamedata_load.cpp` |
| Tests as clients | `tests/devctl_client.py` (also Windows via ctypes), `tests/smoke_d2d.py` and friends drive d2d over the socket | V file list; S for which tests run on Windows (`docs/control_channel.md`) |
| Not there | No virtual clock or frame stepping, no machine-readable (JSON) replies, no capability or version handshake, no event stream, no loose-file data overrides, no scripting | V `git grep` for `lockstep`, `time.scale`, `"dump"`, `"caps"` on upstream main: no hits; others U by absence |

The doc says devctl must never be enabled in shipped builds (no auth; any local process can drive input and write files through `screenshot`) (V read). Any API proposal has to keep that property or replace it with something equally safe.

### 3. What our fork needed (the real-world evidence)

Each line: what we added, and why the bot needed it. All are off by default or read-only; sizes and test names are in our per-feature notes, which we can share.

| # | Addition | What it is | Why we needed it |
|---|---|---|---|
| 1 | Lockstep clock, time scale | `--lockstep` (time moves only by `step <n>`, reply after the n-th frame), `--time-scale <x>`, `clock` verb; level builds are waited for while stepping | The same seed and the same steps give the same state hash; scenarios run many times faster than real time |
| 2 | `dump <section>` | Read-only JSON of player, stats (derived by the game's own setup), skills, items, quests, UI, merc, time | The bot reads the game only through this; no screen scraping, no parsing of free-text lines |
| 3 | More read-only `debug` reads | Missiles, level map, monsters and objects, warp triggers, position, raw grid | Navigation and combat decisions from state |
| 4 | Combat journal | A bounded ring of combat events (cast, refuse, hit, miss, block, kill), behind `--read-combat`; one relaxed atomic load per call site when off | Fight measurement without reading the screen; balance and regression checks |
| 5 | `--lab-verbs` | Test setup verbs (spawn, give, merc, quest, mana, states, cast, objects); refused in a measured run | Put a scenario in its start state, then measure with no further writes |
| 6 | `--overlay-dir` | Appends table rows from `<dir>/excel/*.txt`; a hash of the fragments is logged and shown in `info`; a bad fragment stops startup | Our own extra content on the same binary as vanilla; small mods without repacking an MPQ |
| 7 | `framefeed`, `cursor` | A two-slot shared frame file with a lease, and the hardware cursor on or off | Watching and streaming a headless game |
| 8 | Item verbs and `caps` | The client's own item messages as verbs (equip, move, identify, drop, stash gold), refusals named; `caps` lists what this build supports | Inventory work without pixel clicks; the client asks `caps` once and falls back to clicks when a verb is missing |
| 9 | Input verbs, `skillhold` | select, repair, menu choose, buy, sell, waypoint, portal, pickup, and a skill held for n frames; each sends exactly the client message a click or key would | Reliable input; each verb checked against the click path (differential, 0 differences for most) |
| 10 | Atomic save | Temp file, checked writes, fsync, rename, `.bak` only of a whole save | A full disk left a 0-byte hero; this one is a bug fix for every player |
| 11 | `cube make` | A dry transmute: recipe, consumed inputs, outputs, `det=0|1`; nothing is created | Planning cube recipes |
| 12 | `--ladder-runewords` | Accepts the ladder-only runeword rows offline | A deliberate deviation for our game mode; off everywhere |
| 13 | Vault verbs | Whole item records out of and into the game | Specific to our product; we keep these in the fork and do not propose them |

Lessons from building these:

- Free-text replies broke clients more often than the game did. JSON and a capability list fixed most of it.
- A reply that blocks until n frames have run deadlocks a single-client driver unless "start" and "status" are separate verbs (we learned this on `skillhold`).
- Reads and writes need a clear line. We tag every verb as read, input (the same message a player's click sends), or setup (a write a player cannot make). Only the last one needs a flag.
- Determinism needs the clock inside d2d. Wall-clock sleeps in test scripts were our largest source of flaky runs.

### 4. Design options

Six shapes we considered (some we rejected for our own fork, but they may fit upstream differently).

#### A) A stable, versioned out-of-process protocol (devctl as the API)

Keep the socket; add a version, a `caps` handshake, JSON replies and a written compatibility rule. Tools stay separate programs in any language.

- Enables: bots, test harnesses, accessibility clients, remote viewers, replay tools; everything in section 3 except data mods.
- Determinism: good, if the clock is in d2d (lockstep); commands are applied at tick boundaries already.
- Safety: unchanged from today (local socket, off by default); no code from outside runs in the process.
- Maintenance: a reply schema to keep stable; verbs grow with the engine. Mitigated by versioning only a small core and leaving `debug *` unversioned.
- Compatibility surface: the protocol only, not C++ types; internal refactors stay free.
- Testability: high (golden transcripts, section 8).
- Performance: one syscall round trip per command; fine for 25 frames a second, too slow for per-frame bulk data (use a shared buffer for frames, as `framefeed` does).
- Platforms: Linux, macOS, Windows today; no Vita or Switch (could use a TCP loopback or nothing there).
- 1:1 goal: no effect; the game code does not know the API exists.

#### B) Embedded scripting (Lua or WASM) with a sandboxed host API

A script runs inside d2d and calls a host API (read state, send input, hook events).

- Enables: in-process mods with logic (new UI, rules, event reactions), low-latency bots.
- Determinism: possible but fragile: a script that reads wall time, iterates a hash map or allocates differently changes the outcome; the sandbox must hide all of that.
- Safety: a sandbox to maintain; Lua needs care (no `io`, no `os`); WASM is safer but heavier.
- Maintenance: high. A new dependency (Lua or a WASM runtime), a binding layer that follows every engine change, and a second language in the repo.
- Compatibility surface: the host API, which tends to grow toward the engine's internals.
- Testability: medium; scripts need their own harness.
- Performance: best for frequent small reads.
- Platforms: Lua runs everywhere including consoles; a WASM runtime is heavier on Vita and Switch (U).
- 1:1 goal: risk. Hooks inside game logic invite behaviour changes and make "is this game.exe's behaviour" harder to answer.
- For us: rejected for the fork; we did not want our bot logic inside the GPL process or the engine's update cycle.

#### C) Native plugins (shared libraries) with event callbacks

d2d loads `.so` / `.dll` files that register callbacks.

- Enables: anything, at full speed.
- Determinism: none guaranteed; a plugin can do anything.
- Safety: a plugin is arbitrary native code in the process; the same trust problem as DLL injection into game.exe, which is how the classic 1.14d bots work (d2bs, kolbot).
- Maintenance: very high. It needs a stable C ABI, or every C++ change breaks every plugin; plugins compiled against a GPL program also raise licence questions for their authors.
- Compatibility surface: the largest of all options.
- Testability: low from upstream's side.
- Platforms: no dynamic loading on some console targets (U); different loaders per OS.
- 1:1 goal: same risk as B, stronger.
- For us: rejected. Our bot started on game.exe under Wine (memory reads plus an input helper); moving to d2d's socket removed any need for code inside the game process, and we did not want to bring that back (S, our backend decision records).

#### D) Data-only moddability (overlay folder, tables)

Mods change data, not code: a folder of table fragments or loose files layered over the MPQs.

- Enables: the bulk of classic D2 modding (items, monsters, recipes, runewords, levels), which is table work.
- Determinism: fully deterministic; the data is fixed at startup. A hash in the log says which data a run used.
- Safety: high; no code runs. Bad data must fail at load, not mid-game.
- Maintenance: low to medium. The loader already reads a patch MPQ first and warns on changed row counts; an overlay adds one lookup and a merge rule.
- Compatibility surface: the table formats, which are game.exe's and do not change.
- Testability: high (load a fragment, check the merged table).
- Platforms: all.
- 1:1 goal: none with no overlay given; with one, the run is a mod by definition and says so.

#### E) Event stream (read-only telemetry) plus a command channel

A second, push-style channel: the client subscribes to events (combat, level change, item drop, quest step, death) instead of polling.

- Enables: overlays, stats tools, accessibility (announce events), loggers, cheaper bots.
- Determinism: events are emitted at ticks; with lockstep the same run gives the same event log, which is itself a good regression artefact.
- Safety: read-only; no new risk beyond A.
- Maintenance: medium. Call sites in game code (as our combat journal has); each needs to cost nothing when no one listens.
- Compatibility surface: an event schema; can start with a handful of kinds.
- Testability: high (event logs compare as text).
- Performance: better than polling for sparse events; needs a bounded buffer and a drop rule for slow clients.
- Platforms: as A.
- 1:1 goal: no effect if emitting never changes state (one relaxed load when off, as in our fork).

#### F) Do nothing; extensions live in forks

- Enables: whatever each fork builds; upstream carries nothing.
- Maintenance for upstream: zero. For forks: a rebase each time the main loop or devctl changes (we have rebased about weekly so far, S from our rebase notes; the timing seams and the verb file are the usual conflicts, U as a count).
- Compatibility: none between forks; every tool is tied to one fork.
- 1:1 goal: no effect.
- This is a fair answer, and we are fine with it (section 9).

#### Comparison

| | A protocol | B scripting | C native plugins | D data overlay | E event stream | F nothing |
|---|---|---|---|---|---|---|
| Who it serves | tools, bots, tests, a11y | in-process mods | anything | table mods | overlays, a11y, logs | forks |
| Determinism | good with lockstep | fragile | none | full | good with lockstep | n/a |
| Safety | as today | sandbox needed | arbitrary code | high | read-only | n/a |
| Upstream upkeep | low to medium | high | very high | low to medium | medium | none |
| New dependencies | none | Lua or WASM | ABI rules | none | none | none |
| Consoles | no socket today | Lua yes, WASM U | U | yes | no socket today | n/a |
| Effect on 1:1 | none | risk | risk | none unless used | none | none |
| Already half there | yes (devctl) | no | no | partly (patch MPQ) | no | yes |

### 5. Recommended shape

Recommendation: A first, with E and D later; B only if there is demand once A exists; not C.

Small first slice that changes no game behaviour:

- Off by default, as today (`--devctl`), and optionally a CMake option (`D2D_DEVCTL`, default ON for development builds) so a release build can leave the socket out entirely.
- A protocol version and `caps`: `hello` (or `caps`) answers the protocol version and a comma-separated list of capability names. Clients check names, not version numbers, for optional features.
- A small versioned core: read-only state in JSON, input verbs that send exactly what a click or key would, `clock` / `step` for lockstep. Everything else (`debug *`) stays as it is, explicitly unversioned.
- Three classes of verb, named in `caps` and in the doc: read, input (what a player could do), setup (writes a player cannot make). Setup verbs need their own flag and are never on by default.

Explicitly not in scope: anything that changes game rules or behaviour; cheats or setup writes on by default; any networking beyond the local socket (no Battle.net, no remote control over the internet); authentication schemes.

Staged plan (each stage is useful alone and can stop there):

| Stage | What | Size (U) | Who |
|---|---|---|---|
| 0 | Document the existing surface: mark each verb read, input or setup; mark the replies that are stable today; add a short "for tool authors" page | S, docs only | we write it, the maintainer reviews |
| 1 | Version and `caps` handshake, JSON replies for the core reads (`state`, `dump`-like sections), `clock` / `step` / `--lockstep` | M | we port it from our fork onto current main, with tests |
| 2 | Event stream: a subscribe verb and a bounded ring, starting with level change, death, combat events and item drops | M | we port our combat journal's shape |
| 3 | Data overlays: `--overlay-dir` with append-only table fragments and a logged hash | S to M | we port it |
| 4 | Optional scripting on top of stages 1 to 3, if wanted | L | open; we would not start it without a clear yes |

What we would contribute and maintain: stages 0 to 3, in upstream's style, one PR per stage on current main, with tests; the golden transcripts (section 8) kept green by us for at least as long as our fork exists; answering issues filed against the protocol. We would not ask upstream to carry our product-specific verbs (vault, ladder mode).

### 6. Open questions for the maintainer

1. Is an automation and modding API something you want in d2d at all, before or after 1.0? A "not before 1.0" is a useful answer.
2. If yes, is devctl the place for it, or would you rather keep devctl as an internal development tool and add a separate, smaller channel?
3. Should a release build be able to compile the socket out (a CMake option), or is the run-time flag enough?
4. JSON replies: acceptable as a dependency-free hand-written emitter, or do you prefer the current `key=value` line format with a written grammar?
5. A virtual clock (`--lockstep`, `step <n>`) touches the main loop's timing seams. Would you take that in the main loop, or prefer it behind a CMake option?
6. Setup writes: should the existing `debug` setters (`debug stat`, `debug equip`, `debug quest`, ...) move behind a flag of their own, or stay as they are?
7. Data mods: is a loose-file or overlay-folder layer welcome, given a patch MPQ already works, or should mods stay MPQ-only?
8. Consoles: should the API exist on Vita and Switch at all (e.g. over loopback TCP), or is desktop-only fine?
9. Versioning: a protocol version per release, or capability names only?

### 7. Non-goals and risks

Non-goals:

- No change to game rules or game.exe parity; the API observes and sends player-equivalent input.
- No online play, no Battle.net, no anti-cheat evasion. LAN and `--join` stay as they are and are not part of the API.
- No cheats by default. Setup verbs exist for tests and are opt-in.
- No promise of stability for `debug *` verbs.

Risks:

- Upkeep: a stable surface slows refactors of the parts it exposes. Mitigation: keep the versioned core small; the engine's types are never exposed.
- Scope creep: every tool wants one more verb. Mitigation: the three verb classes and a rule that only read and input verbs join the versioned core.
- Misuse: an API makes bots easier. d2d is offline and single-player or LAN; game.exe bots exist already by injection. We think a documented, local-only API is the safer of the two.
- Security: the socket has no auth. It stays local-only and off by default; the doc keeps its warning.
- Fidelity reports: a mod or overlay run may be reported as a d2d bug. Mitigation: the overlay hash in the log, `info` and crash reports.

### 8. How we would test it

- Golden protocol transcripts: a scripted session (`--headless --seed N --lockstep`, fixed character) sends a fixed list of commands; the replies are compared with a checked-in transcript. A reply format change shows up as a diff and needs a version or capability bump.
- Lockstep determinism: two runs with the same seed and the same commands must give identical replies and identical state hashes at fixed ticks (our fork's checker does this today: a journal of commands with a hash of the state every 250 ticks, compared line by line).
- Clock unit test: `step 5` advances exactly 5 frames; a time scale of 4 runs 4 virtual ms per real ms.
- Input differentials: each input verb compared with the click or key it replaces on the same start state (our fork has these for select, cast, hold, town portal, buy and sell).
- Zero cost when off: the same tests run with the socket off and give the same game results; the existing `smoke_d2d.py` keeps passing.
- Overlay: load a fragment, check the merged table and the logged hash; a malformed fragment fails startup.

All of it would run in upstream's existing test setup (`tests/*_d2d.py` over `devctl_client.py`, ctest), on Linux and Windows.

### 9. An offer, not a request

This is an offer. We keep a fork for our bot and are happy to keep carrying everything in it; nothing in our project depends on the answer. If any part of this fits your plans, say which part and when, and we will prepare it in your style on your current main, one small PR at a time. If the answer is "not now" or "not in d2d", that is fine too, and we will close this issue.
