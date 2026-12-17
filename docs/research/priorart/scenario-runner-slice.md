# Scenario runner: scoping a first slice we could contribute

> status: 2026-12-17, card scenariorunner (TASK-74965). Scoping only: nothing posted, nothing sent to the maintainer; the owner decides what to send and replies himself. Tags: V = read (file or line named), U = unverified or cannot tell. Upstream state read: main at `d4533c915e9a479e9f92439d6ced138357d9a859` (still the tip on 2026-12-17; file list through the GitHub tree API, GET only; contents of a few files were NOT opened, those claims say U).

## 1. What the maintainer specified

Source: upstream `docs/design/modding.md` (V read in full), draft of 2026-12-02, put in his order of work on 2026-12-03. Its goals name "d2d's own tests run as deterministic scenarios" and say devctl "stays a development tool until this replaces it, then goes". Order of work puts stage 1 (d2d near 1:1 with game.exe) first; "Dev tooling, any time".

- Section "Scenario runner": "Headless; it owns a GameSession and its tick. Deterministic by construction: no socket, no wall clock." Scenarios are "C++ tests at first; many tests already build a World directly, and this is the same for a whole session."
- Same section: "Setup operations (spawn, give, set a stat, go to a level, quest state) exist only here, never in play. Today's `debug` setters move here."
- Same section: input "at two levels": `Command`s for rules tests; key, click and pad input for input and UI tests. "Screenshots to a fixed folder." "Once it covers them, the `tests/*_d2d.py` scripts move off devctl."
- Section 1.5 Determinism: every game-visible time comes from the World's tick; each `SDL_GetTicks` / `steady_clock` read moves to the tick or is noted as presentation only; "server-owned seeds per unit and per room, as game.exe has them"; "Done when: two runs of one scenario (same seed, same commands, with monsters, missiles and drops in it) give the same event log and state hash at fixed ticks."
- Section "devctl until then": development only, "New verbs only for d2d's own tests", a CMake option leaves it out of release builds.
- Section "#849's items" (his table): row 1 lockstep -> "1.5, the scenario runner"; row 5 lab verbs -> "the scenario runner, scenario only"; row 7 frame feed -> "the scenario runner's screenshots"; row 4 combat journal -> 1.4 (world events); rows 2, 3 JSON dumps and debug reads -> read calls in the engine's API (stage 2.3); rows 8, 9 item and input verbs -> `Command`s; row 13 vault -> "their fork".
- Open question 2 (his words): "#855 (lockstep): the scenario runner's clock, or a stopgap until the runner exists?" Already answered on #855 by his comment (docs/research/priorart/upstream-design-direction.md, line 6, V).

Consequence (V, same direction doc, rules 1 and 4): anything that touches 1.5 waits for his own work or a PR that does 1.5 as the plan describes. A runner PR is therefore exactly the kind of PR he has said he wants, but only if it follows his shape: C++ tests first, no socket, setup only in the runner.

## 2. What our drills, scenarios and differentials need

Today everything below rides on the private fork's control channel (a socket) and the lab binary. The runner as specified has no socket, so the first question is which of these needs survive that.

| Need | Where our repo shows it (V read) | Fork patch that provides it today | In his spec? |
|---|---|---|---|
| Virtual clock, step N ticks, run faster than wall time | `internal/d2dctl/verbs.go:519` (`Step`), `:529` (`StepRender`), `:538` (`Clock`); draft `docs/upstream/drafts/fork-lockstep-clock.md` | lockstep clock (`--lockstep`, `--time-scale`, verbs `step`, `clock`) | yes: 1.5 and #849 row 1 |
| Same seed + same commands = same state | `docs/d2d-determinism.md` (scripted walks and fights deterministic; full-bot runs not, causes listed there) | lockstep clock waits for level-builder jobs while stepping | yes: 1.5 "done when" |
| State hash at fixed ticks, first-divergence finder | `internal/d2dctl/journal.go:37` (journal with tick, reply digest, checkpoint hash of the `dump` replies every N ticks); `cmd/d2ddet` compare | dump verbs (`dump player,stats,items,quests,ui,merc`, `monsters`, `ground`) | partly: he asks for "event log and state hash"; the hash is ours today, built from replies |
| Setup operations (spawn, level, stat, give, goto, quest) | `docs/forkcheats.md`, `docs/forkdbg.md` (table of `debug` verbs: states, cast, unit, goto, points, mana); `docs/cheats.md` ledger and CRUTCH RULE; scenario `pre` block `internal/scenario/scenario.go:70` | lab verbs (draft `fork-lab-verbs.md`), item verbs (`fork-item-verbs.md`), direct equip (`fork-direct-equip.md`, never upstream), vault gold (`fork-vault-gold.md`, never upstream) | yes: "setup operations exist only here"; direct equip and vault gold are outside it |
| Read the world (monsters, ground, stats, items) | dump verbs; `internal/d2dctl/combat_reads.go` | dump verbs, debug reads (drafts `fork-dump-verbs.md`, `fork-debug-reads.md`) | his 2.3 and 3.3 (later), as read calls |
| Combat event log | draft `fork-combat-journal.md` | combat journal | yes: his 1.4 world events (#849 row 4) |
| Input (click, key, pad, item moves) | `fork-input-verbs.md`, `fork-item-verbs.md`; bot acts only through real input (AGENTS.md, CRUTCH RULE) | input verbs, item verbs | yes: `Command`s and key/click/pad level |
| Screenshots / frame feed | `fork-framefeed.md`; `StepRender` | frame feed | yes: "screenshots to a fixed folder" |
| Differential against game.exe (same inputs to both, compare byte for byte) | `tools/emu/README.md` (about 1200 files; helpers run game.exe code under the emulator against a scratch build of d2d, e.g. the `*_d2d_test.cpp` and `*_build.sh` pairs) | none: the emulator side is ours, the d2d side is a small C++ test built against upstream libraries | no |
| Seeds | `docs/d2d-determinism.md`; item seed is 0 on every d2d item (`internal/d2dctl/vault_verbs.go:176`) | seed arrives with the fork's game start; no named RNG-seed verb is cited in the files read (U) | yes: 1.5 server-owned seeds |
| Scenario data format (non-C++ tools generate scenarios) | `internal/scenario/*.go` (JSON `pre`, steps, assertions), `docs/scenarios.md` | none: format is ours | no: his scenarios are C++ tests |

Findings: (a) V: our offline scenarios (`docs/scenarios.md`, `internal/*/scenario_test.go`) run in Go with virtual clocks and need nothing from d2d; they are not what a runner replaces. (b) V: what a runner replaces is the fork socket for deterministic d2d runs and the `tests/*_d2d.py` style. (c) U: whether our bot-in-the-loop runs (full bot, fresh character, journal) could ever use a no-socket runner; a Go client cannot link a C++ session, so a driving channel of some kind is needed, which is why the design question in 4.2 matters.

## 3. What exists on upstream main today

Read from the file tree of `d4533c915` (names only; contents of most files not opened, so behaviour is U unless said).

- `apps/d2d/session.hpp` and `apps/d2d/session/*.cpp` (V names: `update.cpp`, `setup.cpp`, `input.cpp`, `walk.cpp`, `net.cpp`, `lan.cpp`, ...). A session class exists; whether it can run without a window and an SDL loop is U.
- `components/game/world.hpp` and `components/game/world/tick.cpp`, `components/game/fight/tick.cpp`, `components/rules/world/game_clock.hpp`, `components/rules/quests/quest_clock.hpp` (V names): a World with a tick and a game clock in the rules component. Whether the tick takes time only from the World (his 1.5) is U; his own text says that is still to do.
- `tests/game/test_*_world.cpp` (V names: `test_golden_world`, `test_quest_clock_world`, `test_pvp_world`, `test_replenish_world`, `test_hostility_world`, ...): tests that build a World directly, as his text says. Dozens of `tests/*_cases.inc` files and `tests/case_input.hpp` carry rule cases. A World-level test harness therefore exists; a Session-level one is U.
- `tests/*_d2d.py` (for example `coop_d2d.py`, `coop_lobby_d2d.py`) and `tools/d2d_smoke.py` (V names): the devctl-driven scripts he wants to move.
- `components/devctl/` and `apps/d2d/devctl/debug*.cpp` (`debug_fight`, `debug_hero`, `debug_level`, `debug_net`): the `debug` setters his text says move into the runner (V names).
- `tools/drlg-dump`, `tools/drop-dump`, `tools/dcc-dump` (V names): headless command-line tools that already dump level layouts and drops; useful as the pattern for a no-window entry.
- State hashing: no upstream equivalent of `d2ddet` seen in the tree (V: no such name in the file list). Event log (his 1.4 world events): not seen (U).
- No file named scenario, runner or lockstep in the tree (V, name search). The docs/research/priorart direction doc rule 5 asks to check this before any pack that wants scenarios: answer as of this tip is "no runner on main".

## 4. Smallest first slice we could contribute

### 4.1 The slice

A headless scenario harness for one World-plus-session fixture, in C++, under `tests/`, plus one scenario. It is his first step restated small: he says scenarios are "C++ tests at first".

- Harness: a small header that builds the smallest session or World he accepts, owns the tick (a loop that calls the existing tick N times and nothing else), and exposes: advance N ticks, setup operations (spawn a monster, drop an item, place the hero), submit a `Command`, read a state digest, read an event list.
- One scenario: a hero, one monster, one missile in flight and one drop, run for a fixed number of ticks (his 1.5 text names exactly "monsters, missiles and drops").
- Output: an event log (ordered text lines of what the tick did) and a state hash over the units' fields at fixed ticks.
- Files touched (U on exact names until we read the build): one new header and one new test file under `tests/`, one line in `tests/CMakeLists.txt`; no change to play code if the tick is already pure. If a wall-clock read sits in the path (his 1.5 list), each such read is a separate, tiny PR he asked for ("moves to the tick or is noted as presentation only").
- Size: about 300 to 500 lines of C++ for harness plus scenario (I, from the size of the fork's lockstep patch, about 300 lines, `fork-lockstep-clock.md`); the wall-clock cleanup is unknown until `git grep -n "SDL_GetTicks\|steady_clock::now" apps components` is run (U).
- Determinism proof, his own criterion: the test runs the scenario twice in one process with the same seed and commands and requires the same event log and the same state hash at fixed ticks (say ticks 50, 100, 200); a second test changes the seed and requires a different hash (so the hash is not constant). Optionally also compare across two processes.
- Not in the slice: sockets, devctl verbs, screenshots, key/click/pad input, data-file scenarios, vault, direct equip, anything from the fork other than the idea.

### 4.2 Draft ask list for the maintainer (ranked; owner's list; nothing sent)

Each item says whether our repo shows we depend on it today (V, file:line) or it is a guess (U).

1. A supported way for an outside program to drive and read a headless session; ask the DESIGN question (what replaces devctl for a client, given "no socket" is deliberate), not for a socket. V dependency: our whole bot-in-the-loop path is a client of the fork's channel (`internal/d2dctl/client.go`, `internal/d2dctl/verbs.go:519`); AGENTS.md CRUTCH RULE requires the bot to act through real input.
2. Tick stepping with no wall clock, as fast as the CPU allows. V dependency: `internal/d2dctl/verbs.go:519` (`Step`), `:538` (`Clock`); `docs/upstream/drafts/fork-lockstep-clock.md` (measured runs built on it).
3. A data-file scenario format (JSON-like) so non-C++ tooling can generate scenarios. U: our own scenario JSON (`internal/scenario/scenario.go:70`) is for the bot's runner, not for d2d; no d2d-side use is read today.
4. A defined setup-operation list: spawn, give item, set stat or level, go to area, quest state, RNG seed. V dependency: `docs/forkdbg.md` (verb table), `docs/forkcheats.md`, `docs/cheats.md` (setup writes before the run start; ledger). The RNG-seed verb itself is U (not cited in the files read).
5. Event log and state hash at fixed ticks, and a hook to feed identical inputs to game.exe and d2d for differentials. V dependency for log and hash: `internal/d2dctl/journal.go:37`, `cmd/d2ddet`, `docs/d2d-determinism.md`; V for differentials: `tools/emu/README.md` (emulator side is ours). The "hook for both" is U: no design exists; our current method is a small C++ test per question.

Later, also tagged:
- Snapshot and restore. U (a guess; useful for replaying from a fixed state, no file here depends on it).
- Several sessions in parallel in one process. U.
- Machine-readable event stream (his 1.4 world events). V partial: `docs/upstream/drafts/fork-combat-journal.md` is our version; the live drills read journals today.
- Stable headless click, key and pad input. V partial: `fork-input-verbs.md`; his spec already lists it.

### 4.3 Short code-side questions, if the owner wants them in the same message

1. Is a Session-level fixture acceptable as the first slice, or does he want World-level first?
2. Where should the harness live (`tests/` next to the World tests, or a `components/` library)?
3. Does the tick already read only World time, or are the wall-clock reads in his 1.5 list the first PRs?
4. What counts as the state hash: which fields, and is a hash helper welcome in `components`?
5. May the scenario's event log use the existing combat-event structures, or does his 1.4 define new ones?
6. Are tests that need game data allowed (data files in CI), or must the scenario be self-contained?

## 5. Risks

- Fork conflicts (U): our fork's lockstep, lab verbs and dump verbs touch `apps/d2d/main.cpp`, `components/devctl` and `gamedata` (`fork-lockstep-clock.md`, files touched). A runner on upstream main may overlap the same areas; the fork would need a rebase, and the lockstep clock may become a thin shell over the runner clock (his open question 2). A runner contribution should avoid devctl files so it does not collide.
- GPL and patches (V, AGENTS.md "The private d2d fork", docs/decisions.md): patches never enter this repo; the runner would be written in the fork checkout against upstream, and only a doc and drafts live here. The slice must not copy fork code that goes beyond game.exe into the PR (direct equip, vault gold stay fork-only).
- Same-day private-remote push (V, AGENTS.md): any fork-checkout work for the slice is committed and pushed to the private remote the same day, and a doc may only cite a commit that is there. Nothing here has touched the fork yet.
- Lane time (I): the slice is code work in C++ against the upstream tree: a few days of agent time (read the session and tick, find clock reads, write the harness, run the two-run proof on the worker host). The same lane/worker capacity feeds the earned-run work for the SoloLeveling campaign; the decomp lane runs outside the coordinator's queue (lanes/decomp/CLAUDE.md, AGENTS.md Freeze last line), but the worker host and the live-game rules are shared. Writing the C++ slice itself is not a decomp-lane docs-only job (lanes/decomp/CLAUDE.md "NOT this lane"), so it would need a card to the lab lane.
- Freeze (V, AGENTS.md "Freeze"): touches no frozen item (no Act 3 to 5 quest chains, no third class, no cheated Act 2 drill as progress, no video or codec work, no verification-of-verification doc). It adds tooling, not play. Borderline: a runner that sets up state is setup under the CRUTCH RULE only if kept out of measured runs; it never counts as earned evidence.
- Maintainer risk (V, direction doc rule 4): working on 1.5 without his word could be waste; asking first costs a message.
- Coverage risk (U): his no-socket stance means our Go bot cannot be a client of the runner; the runner would serve upstream tests and our C++ differential tests, not the soak path.

## Recommendation

Ask the questions first (4.2 items 1, 2 and 4, plus 4.3 questions 1 to 3), since the slice's shape and the 1.5 wall-clock cleanup are his to steer.
If he agrees to a World-level fixture, do the small slice (4.1) as a card to the lab lane after the earned-run work; do not start it on our own guess.

## Shared-file lines for the merger

None: the task card carries title, result and evidence.
