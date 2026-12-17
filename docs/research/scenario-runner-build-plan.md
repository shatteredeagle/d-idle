# Scenario runner in our d2d fork: build plan for the five asks and the determinism proof

> status: current, 2026-12-17 (card srdesign, TASK-74966). Design only. Owner order 2026-12-17: build the headless scenario runner in our d2d fork, all five asks, and prove it with runs that give identical hashes. Nothing was built, run, pushed or posted; the fork checkout was read with `git show` and `git grep` on two refs and not changed. Consumer: the phase cards of section 4 (to be cut by the coordinator).

Tags: **V** = read this session (file and line named) or measured (command named); **I** = inferred, reason given; **U** = not checked. Refs: **UP** = upstream main `d4533c915` (2026-12-17); **LINE** = the fork's deployed line `didle/line-20261209`, tip `e882f88bd`. A bare path with a line number is on UP unless it says LINE. LINE is 2,390 commits behind UP and 186 ahead of the merge base `4fae3e750` (V `git rev-list --count`, both directions).

Inputs read: the maintainer's public design file `docs/design/modding.md` (GET, sections "Scenario runner", "devctl until then", 1.4, 1.5, 2.3, 3.3), [priorart/upstream-design-direction.md](priorart/upstream-design-direction.md), the fork map and the runner slice note (branches `agent/forkmap` and `agent/scenariorunner`, not on main, so not linked), [../d2d-determinism.md](../d2d-determinism.md), `internal/scenario`, `internal/d2dctl/journal.go`, `tools/provingground`.

## 0. Answers in short

- **Feasible: go**, with one day of proof before any refactor (phase P1a). The World already takes time only as an argument and upstream's own test shows two in-process runs alike for 750 ticks (V, section 1). What is not shown anywhere is identity across separate processes, across a level change, and for a whole client session. Those three are this plan's work.
- **Two tiers, one Driver interface.** A *world tier* (runner owns `World`, no client, no SDL) is small, upstream-shaped, and carries asks 2 to 5. A *session tier* (the headless app loop with the clock taken out of `main.cpp`) is what the bot needs, because the bot plays through client input and panels. Ask 1's Driver interface is the same for both; the socket lives only in a fork-only adapter that implements it.
- **There is no `GameSession` class** on UP: the name is a comment and a plan (`apps/d2d/session.hpp:2`, `docs/design/net-host.md:211`, V). `ClientSession` owns the `World` (`session.hpp:257-259`). We do not do the maintainer's split for him; the session tier wraps what exists.
- **Top three sources of divergence**: (1) level builds on wall-time threads installed inside the tick; (2) the frame clock read in `main.cpp` deciding how many ticks a frame runs and where commands land; (3) containers keyed by `const Level*`, whose order follows addresses, which only a multi-process test can show. Section 3.
- **Size**: seven phases, about 50 to 65 worker hours, 7 to 10 working days of wall time with the worker host as loaded as it is today (section 7).

## 1. What exists today that the runner builds on

### 1.1 Upstream main (UP)

| Piece | Where | What it gives | Tag |
|---|---|---|---|
| The World's tick takes time as arguments | `components/game/world.hpp:1159`, `components/game/world/tick.cpp:432` (`tick(orders, now_ms, last_ms)`) | ask 2 at the world tier is a loop around this call | V |
| Commands in | `components/game/protocol.hpp:161` (`Command` variant), `world.hpp:298` (`Order` = player id + command) | the Driver's input type | V |
| State and events out | `world.hpp:133` (`Event` variant), `world.hpp:352` (a player's `events`), `world.hpp:825` (`view()`) | the Driver's output; the event log's first source | V |
| Building a World without the app | `world.hpp:820` (constructor from `GameData`), `:928` (`enter`), `:993` (`arrive`); used by `tests/game/test_world_determinism.cpp:119-123` | the runner's start sequence | V |
| The determinism test | `tests/game/test_world_determinism.cpp` (204 lines): FNV-1a hash `:45-51`, `state_hash` `:61-97`, command chooser `:102-117`, tick loop `:119-150`, heap shift and clock-origin shift `:176-180` | the seed of the hash, the log and the proof; one level, one process | V |
| The maintainer's own page on clocks | `docs/design/determinism.md` (table "Every clock read, and what it times") | his classification of each read; we reuse it, not redo it | V |
| Session clock mapping | `components/rules/world/game_clock.hpp:23-29` (`GameClock::advance(wall, paused)`), called at `apps/d2d/session/update.cpp:93` | the one seam through which wall time reaches the game | V |
| Where the session ticks the World | `apps/d2d/session/walk.cpp:529-546`: up to five ticks a frame while `frame_ms - world_ms >= kTickMs` | the session tier must make this exactly one tick per step | V |
| Headless app | `apps/d2d/main.cpp:2461-2470` (`--headless`: SDL dummy video; "needs `--devctl`") | the session tier's start; it is the same loop as the windowed one | V |
| Test wiring | `tests/CMakeLists.txt:47-70` (`// test-links:` line, skip code when game data is absent) | where runner tests plug in | V |
| Command-line tools without a window | `tools/drlg-dump`, `tools/drop-dump` (names) | the pattern for a runner binary | V names, U contents |
| No scenario runner, no JSON library, no CMake switch for devctl | `git grep -l -i 'nlohmann\|rapidjson\|simdjson\|yyjson'` on UP is empty; runner and switch: forkmap section 2 | everything in asks 1, 3, 4 is new | V |

### 1.2 Our fork line (LINE)

| Piece | Where (LINE) | Reuse | Tag |
|---|---|---|---|
| Lockstep clock | `apps/d2d/lockstep.hpp`, `lockstep.cpp` (virtual `virt_ms`, `step n`, skip-draw, no pacing while stepping) | becomes the socket adapter of ask 1; its `advance` seam goes away | V |
| Its hooks in the app | `apps/d2d/main.cpp:1400` (the clock read wrapped), `:1401`, `:2072-2089` (skip draw, deferred screenshot), `:2138-2146` (pacing, `channel.wait(5)`, deferred reply), `:2313-2315` (options) | the call sites P1 reduces to one | V |
| Level builds waited for under lockstep | `components/game/gamedata/gamedata.hpp:53` (`wait_for_level_builds`), `gamedata.cpp:2118`, set at `lockstep.cpp:84` and `main.cpp:2314` | the fix for source 1 exists in the fork; UP has no such switch (`git grep -c` empty) | V |
| Control channel | `components/devctl/devctl.hpp` (`Channel`: `on(verb, handler)`, `pump`, `defer`, `reply`, `wait`); handlers are plain functions from words to a text reply | already an in-process dispatcher with a socket bolted on: the adapter keeps the wire, the runner never sees it | V |
| Verb registration | `apps/d2d/devctl/verbs.hpp:65` (`register_game_verbs(channel, Window, Screen, CharSelectUI, CharCreateUI, ...)`), 28 verbs there, 4 in `lockstep.cpp`, 6 in `main.cpp`, 1 in `devctl_dump.hpp` | verbs are bound to the app's UI objects, so they are session tier only | V count by `git grep -c` |
| Setup verbs | `apps/d2d/devctl/debug_lab.cpp` and siblings behind `--lab-verbs` (list: `docs/upstream/drafts/fork-lab-verbs.md`) | the bodies of ask 4's setup operations | V draft, U per verb |
| State reads | `apps/d2d/devctl_dump.hpp:68-70` (`dump` sections player, stats, skills, items, quests, ui, merc, time, vendor) | stays as the bot's read path; the hash no longer depends on it | V |
| The determinism test is on LINE too | `tests/game/test_world_determinism.cpp`, `docs/design/determinism.md` (V `git ls-tree`) | P1a can start on either ref | V |

### 1.3 Our repo (bot side)

| Piece | Where | Reuse | Tag |
|---|---|---|---|
| Scenario data with a `pre` block | `internal/scenario/scenario.go:70`, 60 files under `tools/provingground/scenarios/` (`"version": "didle.scenario/1"`) | the generator's input for ask 3; the bot's format is not the engine's and stays | V |
| How scenarios start d2d | `internal/scenario/d2dargs.go:23` and `:40` (`--lockstep`, `--lab-verbs`) | the single place that changes at cutover | V |
| Journal and checkpoint hash | `internal/d2dctl/journal.go:37-55` (sha256 over `dump` replies every N ticks), `cmd/d2ddet` compare | second oracle next to the engine's hash; first-divergence finder | V |
| What already diverged in full-bot runs | [../d2d-determinism.md](../d2d-determinism.md) section 3.4: same-seed pairs alike to tick 3002, apart at the first level change; the gate "N=5 pairs of 10000+ ticks identical at every checkpoint" not met as of that doc | the session tier's acceptance test already has a name | V read; whether it was rerun after the fork's wait switch: U |

## 2. Design of the five asks

### 2.1 Ask 1: Driver interface in the runner, socket only in a fork adapter

- **Runner** (new library, proposed `components/scenario/`, new files only): owns the session and the tick. It has no socket, no thread, no clock and no SDL include. A check in the fork's test set greps the directory for those includes and fails on a hit, so "no socket in the runner" is enforced, not promised.
- **Session** (abstract, two implementations): `WorldSession` (runner constructs `GameData` and `World` itself: world tier) and `AppSession` (wraps one frame of the headless app: session tier, lives under `apps/d2d`). Both offer: step one tick, submit orders for the next tick, read state (const access to the World and the last `View`), take events since the last call, state hash now, apply a setup operation (refused once sealed, 2.4).
- **Driver** (abstract, what an outside program is to the runner): called on the simulation thread, in this fixed order per tick: `orders(tick, read access)` returns the commands for that tick, or stop; then the runner ticks; then `observe(tick, events, hash-if-checkpoint)`. A driver may block as long as it likes inside a call: the simulation reads no time, so waiting cannot change the result. That is the whole lockstep rule, by construction.
- **Drivers shipped**: `ScriptDriver` (commands from the scenario file at fixed ticks: the proof runs), `PolicyDriver` (a C++ function of the state, as upstream's test chooses commands: C++ tests), and **`DevctlDriver`, fork only**: it owns the existing `devctl::Channel`; inside `orders` it pumps the socket until the client has asked for a step; `step n`, `clock`, the dump, input and item verbs keep today's wire text. The Go client (`internal/d2dctl`) does not change. Two fork-only verbs are added there: `hash` (the engine's state hash, 2.5) and `events [since n]`.
- **What never goes upstream**: `DevctlDriver`, anything under `apps/d2d/devctl`, the frame feed, vault and direct-equip verbs. What is upstream-shaped: the runner library, `WorldSession`, `ScriptDriver` and `PolicyDriver`, the hash and log, the tests (P6).
- Honest limit (I, from `verbs.hpp:65`): the bot's play needs the session tier, because its verbs act on the client (clicks, panels, the cursor). The world tier serves proofs, C++ differentials and setup-heavy drills that issue `Command`s directly.

### 2.2 Ask 2: tick stepping with no wall clock

- World tier: a loop calling `World::tick(orders, t + 40, t)` (`tick.cpp:432`); `t` starts at a fixed value from the scenario (default 2400, as the upstream test's `60 * kTickMs`), and the hash uses times relative to the start, as upstream does (`test_world_determinism.cpp:85-86`).
- Session tier: `main.cpp` gets one injected time source in place of the read at `main.cpp:1390` (UP) / `:1400` (LINE). The default source is today's `SDL_GetTicks() - start_ticks`. The stepping source hands out exactly +40 ms per frame the Driver asks for and runs **no frame at all** otherwise. This removes the idle frames LINE still runs under lockstep (`main.cpp:2141` LINE, `channel.wait(5)`), which is where the differing `frame` counter of [../d2d-determinism.md](../d2d-determinism.md) source 5 comes from. One frame = one `GameClock::advance` of 40 ms = one pass of the loop at `walk.cpp:529` = one tick (V the arithmetic: `game_clock.hpp:28` adds `min(passed, 200)`; with 40 it adds 40).
- Speed: no draw, no present, no pacing sleep while stepping (LINE already does this: `lockstep.cpp:31-43`, `:56-60`). Level builds are waited for, not polled, whenever the source is the stepping one (LINE `gamedata.cpp:2118`).

### 2.3 Ask 3: scenario data file (JSON)

- Format id `d2d.scenario/1`. Keys: `seed` (map seed, as `--seed`), `difficulty`, `hero` (either `class`, `name`, `expansion`, `hardcore` for a new one, or `save` with its sha256), `setup` (ordered list of setup operations, 2.4), `start` (level id and cell), `ticks` (run length), `commands` (list of tick, player, command name and integer fields, mapping one to one onto the `Command` variant, `protocol.hpp:161`) or `driver: "external"`, `checkpoints` (`every` and/or explicit ticks), `outputs` (paths of the event log and the hash file), optional `expect` (hash per tick, for regression rows).
- **Integers and strings only, no floating point in the file**: positions are fixed-point raw values or cells. That removes float parsing as a difference between generators.
- Reader: a small strict reader written in the runner (objects, arrays, strings, integers, booleans; unknown key = error naming the path). Reason: UP has no JSON library (V, 1.1) and the maintainer's plan requires a security review for any new dependency (`modding.md` 3.2 "Should", last item). An error names the file and the key, his rule 5.
- Generators: `cmd/d2scenario` gains an emitter from a row's `pre` block to this format (bot repo, its own card, later). The two formats stay separate: ours describes a bot run and its verdict, this one describes an engine run.

### 2.4 Ask 4: setup operations, only in the runner

| Operation | Fields | Body today | Tag |
|---|---|---|---|
| `rng_seed` | world rng, optional per-player seed | none: the World's rng is a constant initialiser (`world.hpp:535`); no seed verb found in the files read | V constant, U verb |
| `goto` | level id, cell | `World::arrive` (`world.hpp:993`); verb `debug goto` (upstream, per the lab-verbs draft) | V function, S verb |
| `spawn` | monster row or superunique, cell, count | LINE `debug spawn`, `debug spawn super` | S draft |
| `give` | item code, place, quality, identified | LINE `debug give` | S draft |
| `set_level`, `set_stat`, `set_points`, `gold` | values | upstream `debug stat`, `debug points`; LINE resist ids | S draft |
| `quest` | quest, state or bit | upstream `debug quest`; LINE `debug quest set|bit` | S draft |
| `merc` | hire type, level | LINE `debug merc hire` | S draft |
| `object` | add, state | LINE `debug object add|state` | S draft |

- **Seal**: setup is legal only before the first tick. The runner seals at tick 0; a later setup call is an error and writes an `E <tick> refused-setup` line. In our terms the seal is `runstart`; `writes after start: 0` becomes a property the engine enforces, not only the ledger.
- **Not in play**: the operations live in the runner library, which the plain `d2d` target does not link at the world tier. At the session tier they are reachable only through `DevctlDriver` and only when the process was started with a scenario; today's `--lab-verbs` path stays until cutover (section 5).
- Not setup operations, on purpose: vault pay, direct equip, credit gold. They are player-ordered writes in play (ADR 0029) and stay fork verbs.

### 2.5 Ask 5: event log and state hash at fixed ticks

**State hash `d2d.statehash/1`.** FNV-1a 64 over 64-bit little-endian words, the function upstream's test uses (`test_world_determinism.cpp:45-51`), so his "done when" is met in his own terms; a sha256 of the canonical byte stream is written next to it for our records. Canonical stream, in this order, every list prefixed by its length and every section by a tag word:

1. header: format version, tick number (relative), world time minus start time.
2. `World::rng` (`low`, `high`).
3. players in `world.players` vector order: id, seed, position raw, mode, life, mana, stamina, level, experience, gold, the stat list in stat-id order, items in the character's list order (id, code, place, position, quality, the item's own seed where it has one), quest words, skill delay, states; the mercenary the same way.
4. monsters in `fight.monsters` vector order (the order is simulation state: later rules walk the vector): id, type, seed, position raw, mode, fine life, alignment, target id, states.
5. missiles in vector order: row id, position, owner id, born and dies minus start time.
6. ground items in `loot.ground` order: id, code, gold, position.
7. NPC and object states in `npc_states` order.
8. per-level kept sets (`fight.kept`, `fight.kept_missiles`, `loot.kept`, `other_npcs`): **sorted by level id**, never by iterating the container (they are keyed by pointer, section 3 item 3).
9. the set of installed level ids, sorted.

Rules: (a) never hash a pointer, an address, a container capacity or padding; write field by field, never `memcpy` of a struct (padding is uninitialised). (b) Floating-point fields (`missile.x/y`, `target_x/y`, `prate`: `world.hpp:147`, `:163`, `:208`) are hashed by bit pattern. Upstream rounds to 1/1024 (`test_world_determinism.cpp:83-84`), which hides sub-unit drift that later becomes a real difference; the bit pattern catches it at the tick it happens. A second, rounded hash is kept only as the "upstream-compatible" column. (c) Times are relative to the run's start. (d) Not in the hash: the View, camera, cues, the client's own rng (`session.hpp:262`), the frame counter, anything under audio or drawing, the save header's `last_played` (`components/game/world/view.cpp:335`).

**Event log.** One line per event: `E <tick> <seq> <kind> <integer fields>`; `seq` restarts each tick; no floats, no times but ticks, no addresses. Sources in order: players' `events` by variant (as `test_world_determinism.cpp:144-146`), then derived deaths and drops (as `:133-143`). When the fork's combat journal is re-homed (forkmap A2) its records join the same log. Checkpoint lines `H <tick> <fnv hex> <sha256 hex>` go to a second file at the scenario's fixed ticks and at the last tick.

**Floating point and RNG pitfalls.** Same binary on one host: IEEE operations are reproducible; the build sets no fast-math or `-march=native` flag (V `git grep` for `ffast-math|march=native|ffp-contract|fp:fast` on UP: empty). Across compilers or CPU families fused multiply-add and library `hypot`/`sin` may differ: **cross-host identity is not a goal of this proof** (U, not tested). RNG: every roll must come from `World::rng` or a unit's seed; hashing all of them each checkpoint shows a draw-count difference within one checkpoint interval. The only seeding from entropy is the map seed when `--seed` is absent (`apps/d2d/main.cpp:2225`); a scenario always carries a seed.

## 3. Sources of divergence, with what the proof needs

Ranked by how likely they are to break the N=5 proof. "Fix" is what the phase does; "Kind" follows the maintainer's page where he classified it.

| # | Source | Where (UP unless said) | Tier | Fix | Tag |
|---|---|---|---|---|---|
| 1 | **Level builds run on `std::async` threads and are installed by a poll inside the tick**: the tick at which a neighbour level appears depends on wall time; the install order also sets the order of each level's `nearby` list | `components/game/gamedata/gamedata.cpp:2574` (launch), `:2577-2583` (`poll_levels`, `wait_for(0)`), `:2555-2559` (`nearby` pushed in install order), called at `components/game/world/tick.cpp:534`; wants raised at `tick.cpp:581` | both | wait for every wanted build before the tick goes on, in level-id order (`jobs` is a `std::map<int, ...>`, `level.hpp:389`); LINE has the switch (`gamedata.cpp:2118`), UP does not | V; matches source 4 of [../d2d-determinism.md](../d2d-determinism.md) |
| 2 | **The frame clock**: wall time decides how many ticks a frame runs (0 to 5) and therefore between which ticks a command lands | `apps/d2d/main.cpp:839` (`start_ticks`), `:1390` (`now_ms`), `apps/d2d/session/update.cpp:88-94`, `components/rules/world/game_clock.hpp:23-29`, `apps/d2d/session/walk.cpp:529` | session | one injected time source; stepping source = one tick per frame, no idle frames (2.2) | V |
| 3 | **Containers keyed by `const Level*`**: `std::map` iterates in address order, `unordered_map` in hash-of-address order; addresses differ per process (ASLR) | `components/game/fight.hpp:486-487`, `components/game/items/loot.hpp:83`, `components/game/world.hpp:533`, `:668`, `components/game/gamedata/spawning.hpp:93`, `:111`, `components/game/gamedata/gamedata.cpp:1247-1249`, `components/game/roof_pops.hpp:42` | both | audit each for iteration that changes state or output; where iterated, key by level id or iterate a sorted list. Whether any is iterated that way: **U**. Upstream's test shifts the heap but uses one level and one process (`test_world_determinism.cpp:176-180`), so it cannot show this | V sites, U effect |
| 4 | Start-up runs on wall time: the scene loads on an async task while the loop draws a loading screen; asset loading uses a thread pool | `apps/d2d/main.cpp:2335` (`std::async` `finish_scene`), `:628` (loading loop), `apps/d2d/load.cpp:383-388` | session | the runner starts counting ticks only when the game is in; the hash covers no start-up counter. Whether the pool writes results by index (order-free): U | V sites |
| 5 | Client timers on the wall clock | `apps/d2d/session/update.cpp:91` (`wall_ms`), `:216`, `:450` (menus), `:620-621` (pad and touch hold), `:1244` (screenshot spacing); `apps/d2d/session.hpp:382` | session | presentation by the maintainer's page; headless runs use no pad or touch. Kept out of the hash; a held-input timer reaching a command is the case to check (U) | V sites |
| 6 | Camera smoothing in wall time shows in the `state` reply | inferred in [../d2d-determinism.md](../d2d-determinism.md) source 6; site not found this session | session | not in the hash; the journal already masks it | U |
| 7 | Map seed from `std::random_device` | `apps/d2d/main.cpp:2225` | session | scenario always sets the seed | V |
| 8 | Save header time | `components/game/world/view.cpp:335` (`std::time`) | both | not in the hash; if save bytes are ever compared, the runner supplies the value | V |
| 9 | Files and environment shared between runs: user directory, save folder, saved automap read back by name and seed, config file, the control socket path, the frame-feed file, `getenv` switches | `apps/d2d/session/setup.cpp:260`, `:266` (automap), `:99-101` (`D2D_PORTAL_*`) | both | each run gets a private data directory and socket path (the bot's pair runner already does, [../d2d-determinism.md](../d2d-determinism.md) section 1); the runner records the environment switches it saw in the log header | V sites |
| 10 | `unordered_map` with integer keys | `components/game/world.hpp:1038-1039`, `components/game/fight.hpp:258`, `components/game/ai/units.hpp:132`, `components/game/fight/summons.cpp:436` | both | same insert sequence gives the same order within one binary; low risk, checked by the proof itself | V sites, I risk |
| 11 | Uninitialised memory read by a rule | none known | both | one run of the world-tier proof under a memory checker in P5 | U |
| 12 | Audio and music threads, stars seed, watchdog, log stamps, net and proxy clocks | `apps/d2d/audio/audio.hpp:595`, `:620`, `:763`, `:796`, `:804`; `apps/d2d/render/world_view.cpp:295`; `apps/d2d/main.cpp:911-919`; `components/log/log.cpp:29`, `:48`, `:64`; `apps/d2d/netgame.cpp:72-73`; `apps/d2d/session/lan.cpp:44`; `apps/d2proxy/main.cpp:102-204` | session | presentation or transport per the maintainer's page; none is in the hash; log files are not compared | V sites |

Full list of clock reads: `git grep -n -E "SDL_GetTicks|steady_clock::now|system_clock::now|std::time\(" <ref> -- apps components` gives 33 lines on UP and 35 on LINE (V run; the two extra are the frame feed's lease, `components/screenshot/framefeed.cpp:53`, `:106`; a line can hold two reads). Only items 2, 5 and 8 above can reach game state; the rest is the maintainer's "presentation" list. `components/game` and `components/rules` contain exactly one clock read (item 8), which is why the world tier is cheap (V the grep).

## 4. Phases and cards

All fork phases: owner type **Sonnet worker in the fork checkout** (agent type for fork work), one at a time, exclusive `fork-branch:scenario-runner`; `d2d-lab-binary` only where said. Each card in this repo owns one doc under `docs/probes/` for its record, since fork code never enters this repo. Every fork commit is pushed to the private remote the same day; nothing goes to GitHub.

| Phase | Card | Size | What | Files (fork) | Tests / done when |
|---|---|---|---|---|---|
| **P0** | `sr-p0-merge` | M | Merge UP into the line (forkmap order: merge, do not replay; drop the fidelity commits main already has). New line branch; `scenario-runner` branches from it | the 6 conflict files of forkmap section 5 (`strike.cpp`, `world.hpp`, `debug_level.cpp`, `quests/act2.cpp`, `ci.yml`, `control_channel.md`) | builds; the fork's C++ tests and `tests/*_d2d.py` pass; `test_world_determinism` passes. The Tyrael door drill is a live check and stays an open box |
| **P1a** | `sr-p1a-probe` | S | **Kill test, one day, before any refactor**: a fork-only copy of the upstream test that (a) prints every tick's hash, (b) crosses into a second level so builds and the per-level containers are exercised, (c) is run as 5 separate processes at once | one new file under `tests/game/` | 5 hash files byte-equal, or the first differing tick and the site are named. Decides go/stop (section 6, K1) |
| **P1b** | `sr-p1b-clock` | M | Tick stepping and the clock source: one injected time source in `main.cpp`; the stepping source runs one tick per requested frame and no idle frames; builds waited in id order; `lockstep.cpp` shrinks to verbs over that source | `apps/d2d/main.cpp` (the reads at LINE `:1400`, `:2138-2146`), new `apps/d2d/time_source.hpp`, `lockstep.cpp`, `gamedata.cpp:2118` | existing lockstep tests pass unchanged; a new test: N steps give N ticks and `frame == tick`; the Go client's `Step`/`Clock` work unchanged against the binary |
| **P2** | `sr-p2-loader` | L | Runner library, `WorldSession`, the JSON reader, the scenario format, the setup operations and the seal; a command-line binary | new `components/scenario/` (runner, session, reader, setup), new `tools/scenario-run/`, one line each in two `CMakeLists.txt` | reader tests (bad key names the path); each setup operation has a test that reads the state back; a sealed setup call is refused; the include check of 2.1 |
| **P3** | `sr-p3-hash` | M | Event log and `d2d.statehash/1`; checkpoints at fixed ticks; the upstream-compatible rounded hash as a second column | `components/scenario/` (hash, log) | changing any one hashed field changes the hash (a table-driven test, one case per section of 2.5); two in-process runs alike (upstream's pattern, heap and clock origin shifted) |
| **P4** | `sr-p4-driver` | M to L | Driver interface, `ScriptDriver`, `PolicyDriver`; `AppSession` over the headless loop; fork-only `DevctlDriver` with `hash` and `events`; `--scenario <file>` on the app | `components/scenario/driver.hpp`, new `apps/d2d/scenario_app.cpp`, `apps/d2d/scenario_devctl.cpp`, `apps/d2d/options.cpp` | the Go client drives a session-tier run with today's verbs; `hash` equals the world-tier hash for the same scenario when no client-only input is used (U whether that equality is reachable: the client adds its own orders; if not, the test is session against session) |
| **P5** | `sr-p5-proof` | M | The proof (below), on a branch-private binary; record in `docs/probes/` | none or small fixes | all rows of the proof table green, with the commands and the sha256 of the outputs in the record |
| **P6** | `sr-p6-split` | S | Only after P5: a doc that cuts the work into upstream-shaped PRs (runner library and world tier; hash and log; scenario file reader as a separate offer; the build-wait change as a 1.5 item) and lists what stays ours. The owner decides whether anything is offered | docs only | owner decision recorded on the card |

Review: one Opus review, singly, after P3 (is the hash complete) and one after P5 (does the proof show what it claims). No fan-out.

### The proof (P5)

| Row | What runs | Pass |
|---|---|---|
| T1 | one scenario twice in one process, heap shifted, clock origin moved (the maintainer's "done when") | same event log and same hash at every checkpoint |
| T2 | **N=5 separate processes of the same scenario at once on one host**, each with a private data directory, address randomisation on, at different priorities and one pinned to a single core | 5 event logs byte-equal, 5 hash files byte-equal (`sha256sum`, one value) |
| T3 | controls: seed plus one; one command moved by one tick; one setup value changed | each differs from T2, and `d2ddet`-style compare names the first tick |
| T4 | T2 again on a second day, while the host is busy with other work (it is, see section 7) | same values as T2 |
| T5 | session tier: 5 headless app runs at once, scripted commands through `DevctlDriver` | same as T2 |
| T6 | session tier with the bot: the existing gate, 5 same-seed full-bot runs of 10,000+ ticks, compared at every checkpoint by both the engine hash and the journal hash | identical, or the first divergence is classified bot or engine by `cmd/d2ddet` |
| T7 | T1 once under a memory checker | no uninitialised read reported in `components/game` or `components/rules` |

Scenario for T1 to T5: the maintainer's content (monsters, missiles, drops in it) plus a level change and a return, at least 3,000 ticks, checkpoints every 25 ticks. T6 is an acceptance test of the whole loop and may stay red for bot-side reasons without failing the engine's proof; the record says which.

## 5. How the lab migrates

1. **Nothing moves until P5 is green.** Arm X earned runs, `andyrecert` and the nightly keep running on the deployed pinned binary (`tools/provingground/andyrecert.sh` refuses any engine that is not the pin). The runner is built and proven on a branch-private binary beside it.
2. **First: C++ differentials** (`tools/emu`, the `*_d2d_test.cpp` helpers). They already build a World directly and use no socket; they may take the runner's setup operations where it shortens them. No forced change.
3. **Second: the determinism pair runs** (`tools/d2ddet/pair.sh`). They gain the engine `hash` as a second checkpoint column next to the journal's sha256 of dump replies. Both are kept for one overlap period so a disagreement between them is itself a finding.
4. **Third: Proving Ground rows with a `pre` block** (the CHEATED set-ups). The set-up moves from lab verbs sent after the start to a scenario file given at the start; the seal replaces the `runstart` mark as the engine-side boundary, the ledger line stays. Needs the emitter in `cmd/d2scenario` (bot lane card) and one change at `internal/scenario/d2dargs.go:23`.
5. **Cutover of measured and earned runs is an owner decision**, taken on evidence: the same held-out seeds on the pinned binary and the new one, compared by journal. A new engine is a new shipping engine for the earned-evidence rule; whether recertification is needed is the owner's call, not this plan's.
6. **Stays on devctl** (through `DevctlDriver`, wire unchanged): all reads (`dump`, debug reads), input and item verbs, the frame feed and cursor, vault and direct equip, the overlay folder. The maintainer's plan gives those other homes later (2.3, 3.3, "their fork"); none exists yet.

## 6. Risks and kill criteria

| Id | Risk | How it shows, and when | Action |
|---|---|---|---|
| K1 | The engine is not deterministic across processes without a large refactor | P1a, day one: the 5 hash files differ and the first differing tick cannot be tied to at most three sites of section 3 within that day, or a site needs changes in more than about ten play files | stop after P1a; report the sites; keep the lockstep stopgap; no P2 |
| K2 | The session tier needs more than one time seam | P1b: a wall read outside `main.cpp:1390` turns out to feed a command or a World field (candidates: section 3 item 5) | finish the world tier (P2, P3, world rows of P5) and hold P4 for an owner decision |
| K3 | The merge does not come up | P0: no green build and fork tests within one worker day | stop; building a runner on a base 2,390 commits old would make P6 worthless |
| K4 | The maintainer lands his own runner or clock work meanwhile | `git grep -i scenario` on upstream at every merge; his 1.5 work is in flight (forkmap) | pause after the current phase; re-base the plan on his shape |
| K5 | The Tyrael door drill goes red on the merged line | live check after P0 | runner work continues on its branch; cutover (section 5 step 5) is blocked until it is green |
| R1 | The hash says "identical" because it covers too little | P3 field table test; T3 controls | every section of 2.5 has a mutation case; a field added to the World without a hash entry is found by the Opus review, not by a test (I: no automatic guard exists) |
| R2 | The hash says "different" for presentation state | P4, first session rows | the exclusion list of 2.5 (d); anything added there is written down with its reason |
| R3 | Pointer-keyed order (section 3 item 3) only shows in long runs or many levels | T2 with a level change; T6 | the audit in P1a is by reading, the proof by running; both are needed |
| R4 | Cross-host or cross-compiler identity is assumed later | not tested here | stated as a non-goal in the record; a separate card if ever wanted |
| R5 | Same-day push and GPL rules | every fork phase | the card's evidence line names the private-remote commit; no fork code or patch text in this repo |
| R6 | Setup operations leak into play | P2 include check; the seal test | the plain app target must not reach a setup operation without `--scenario`; test it |
| R7 | Worker-host capacity | section 7 | builds and world-tier tests at nice 19 at any hour; session-tier proof rows (T5, T6) only in the night window through the slot pool, after `tools/capacity.sh` |

## 7. Time

Measured inputs: a full fork build and its test targets took about 15 minutes on the worker host on 2026-12-08 (V: `build-didle-rebase-20261208.cmake.log` written 14:03:04, the build log's last line `[510/511]` at 14:17:42, `ninja -j6` at nice 19 per the build script beside it); an earlier one about 7 minutes (V, same method, `build-lineci-g++`). The host has 16 cores and showed a load average of 29.9 at 12:07 on 2026-12-17 (V `uptime`), so the same build today is 25 to 45 minutes (I). The fork builds as upstream: CMake 3.28+, Ninja, a C++26 compiler, SDL3, OpenAL (V `README-DIDLE.md:21-28` LINE); `ccache` is on by default (`CMakeLists.txt:20`), so later builds are minutes (I). How many targets UP has today versus 511 then: U.

| Phase | Worker hours | Wall time, serial, host as loaded as today | Basis |
|---|---|---|---|
| P0 merge | 6 to 10 | 1 to 2 days | 9 hunks (V forkmap); one full rebuild certain; unknown test fallout from 2,390 commits (U) |
| P1a probe | 3 to 4 | half a day | one test file; runs take seconds to a minute each (I: upstream's 2 x 750 ticks runs inside ctest; not timed) |
| P1b clock | 6 to 8 | 1 day | about 13 call sites reduced to one (V forkmap A1) |
| P2 loader, setup | 12 to 16 | 2 days | new library, reader, eight setup operations with tests |
| P3 hash, log | 6 to 8 | 1 day | field walk of the World; mutation tests |
| P4 driver, adapter | 8 to 12 | 1.5 to 2 days | touches the app loop; needs the Go client against a real binary |
| P5 proof | 4 to 6 plus run time | 1 day and one night window | T6 runs are 6 to 8 minutes each (V the pair commands in [../d2d-determinism.md](../d2d-determinism.md)) |
| P6 split | 3 | half a day | docs |
| Total | about 50 to 65 | 7 to 10 working days | serial on one exclusive branch; the two Opus reviews add about half a day |

All numbers are estimates (I) except the measured build times. The first hard information arrives after P1a, about two days in; re-estimate then.

## 8. Not settled here

- U: whether P1a passes. Nothing was run; the go in section 0 rests on the read of sections 1 and 3.
- U: which lane owns the fork phase cards (the lab lead has no workers; decomp and upstream run outside the coordinator's queue). The coordinator decides.
- U: whether upstream's `Event` emission is enough for the log without a second hook in `Fight` (same open point as the forkmap's A2).
- U: whether a session-tier hash can equal the world-tier hash for one scenario (P4).
- U: whether headless runs need an audio device on Linux (the upstream doc says so for Windows, `docs/control_channel.md:193`).
- No glossary term is proposed and no ADR text; the owner's order of 2026-12-17 is cited from the brief, not from `docs/decisions.md`.
