# DRAFT review of psi29a/d2decomped#921 (modding and automation design), NOT POSTED

> status: draft for the user's go (card pr921, TASK-1519). Nothing is posted, commented or reviewed on GitHub. Tags: V = read or measured by us (source named), S = secondary (a PR or issue text we read), U = unverified. Target: classic 1.14d; the doc is about d2d, so D2R does not come up. The comment below is the text to paste; the appendix is evidence and stays in this repo unless asked for.

> update 2026-12-27: PR #855 (lockstep clock) was closed by the owner on 2026-12-27 (V, gh read); the "merge #855" advice below is moot and it no longer counts toward the cap of 5 open PRs.

## Comment text

Thanks for the draft, and for asking us. We are the biggest outside consumer of d2d's automation surface (an idle bot that drives d2d headless), so this is from that side. The shape is right. Our concerns: 1.8 (determinism is more than the wall clock), the 1.7 event model, and a sequencing gap between the runner and removing devctl. Evidence and exact wording are in the appendix of our notes; we can post it on request.

**Right.** Rules 1 and 3 (vanilla stays 1:1; tools sit on `Command`s, `View`, `Event`s) match the line we drew: every verb is a read, an input (the message a click sends) or a setup write a player cannot make. Setup only in the runner, fail at load with a logged hash, and the 1.10 trace are all good.

**1.7 World events**
- Two audiences. Rule 3 gives clients only what they know; a scenario judge also needs exact damage, mana paid, refusal codes, kill credit. Suggested: "Events carry a server-side detail record for a scenario or test observer. The client `Event` is its visible subset."
- The list is outcome-only. We also need `cast` (mana paid, level), `refuse` (mana, weapon, form, delay), `hurt` and `missile_hit`. Refusals are our most useful event.
- "Tick order": add that each event carries its tick, and within a tick the order is unit processing order.
- Emitting must be inert: no RNG draw, no state change, one cheap check when unobserved. We measured no tick-rate change with our journal on.
- A bounded ring needs a drop counter and a cursor read, so a socket client can detect a wrap.

**1.8 Determinism**
- The grep for `SDL_GetTicks` and `steady_clock` will not find work done on another thread and installed when ready. On the base we studied, neighbour levels were built by `std::async` jobs and installed on the first tick the future was ready (S: not re-read on current main). Same-seed full-bot runs matched for about 3000 ticks and split at the first level change. Suggested: "Anything produced off the tick thread is installed at a tick that does not depend on how long it took."
- Say what the seed covers. `--seed` is the map seed; the world RNGs we saw were constants. Suggested: "One run seed derives every stream; `info` and crash reports print it; a scenario sets it."
- Define the state hash. Our own #855 check hashed a scene with no monsters. The "done when" should include a fight, missiles and drops, and exclude presentation values (frame counter, camera smoothing).

**1.9 Runner and #855**
- We need it out of process: our scenarios are data and the system under test is a separate bot. Phase 6 removes devctl but Phase 5 needs a D2GS host. Suggested: "devctl is removed only after the runner exposes a documented out-of-process interface covering its known clients."
- Make "setup only here" concrete: setup ops are ledgered (verb, args, tick); a `start_run` marker ends setup; later setup ops are refused and recorded; the result carries `writes after start: N`. Runs with N above 0 never count for us.
- Stepping: draw only the last frame of a `step`. Our lockstep runs about 120x real time idle and 90x to 370x in fields with no draw, 2.3x drawing every frame.
- #855: merge it as the stopgap; the runner needs `step n` whoever owns it, and it already waits for level builds.

**#849 table**
- Rows 2, 3: "View (phase 5)" is late. Put the read calls and a `caps` list with the runner.
- Row 6: say the merge semantics (append rows, replace by key, replace file).
- Row 12: #876 took the ladder uniques only; Runes.txt `server` runewords stay refused as in game.exe. Say "a declared deviation" rather than "a data mod (#876)".
- Row 7 (frame feed) is streaming, not screenshots. Low priority for us.

**Open questions.** Add ids only by default; a replacement is a declared deviation shown in `info`. Several mods: fixed load order, and two claims on one id fail at load naming both. game.exe clients: refuse by default.

**We would not want:** setup writes that work after the run starts or are not recorded; events or hooks that draw RNG or reorder units; wall-clock values in a state hash; devctl removed before a replacement exists.

Happy to run our scenario set against any build and report the first divergent tick.

---

## Appendix B: detailed notes per section (longer form of the comment)

Thanks for the draft, and for asking us. We are the biggest outside consumer of d2d's automation surface (an idle bot that drives d2d headless), so this is written from that side. Short version: the shape is right. The risks are in 1.8 (determinism is more than the wall clock), in the 1.7 event model, and in a sequencing gap between the scenario runner and removing devctl.

### What the doc gets right

- Rule 1 and rule 3. A vanilla run stays 1:1, and mods and tools sit on `Command`s, the `View` and `Event`s. That is the line we ended up drawing ourselves: every verb is a read, an input (the same message a click sends) or a setup write a player cannot make.
- Setup operations exist only in the runner (1.9). We keep the same split: setup before the run starts, none after.
- Rule 4, fail at load. Our overlay stops startup on a bad fragment and logs a hash of what it loaded. That hash pays off in every later bug report.
- 1.10 is a good catch. We would not have found the 0x1449 / 0x1450 exit without the trace.

### 1.7 World events

1. **Two audiences, one list.** Rule 3 says client-side code sees only what the client knows. A scenario judge needs more: exact damage, mana paid, the engine's refusal code, whose kill it was. Our journal marks each field visible or hidden: a bot rule may decide on visible fields only, an assertion may read hidden ones. Suggested wording for 1.7: "Events carry a server-side detail record that a scenario or test observer can read. The client-facing `Event` is its visible subset."
2. **The list is outcome-only.** hit, miss, block, kill is what happened. Our fight measurements also need what was attempted: `cast` (mana paid, skill level), `refuse` (why: mana, weapon, form, delay), `hurt` (the hero took n in k blows) and `missile_hit` (Missiles.txt id and level). A refusal is the most useful event we have; the log has no other trace of it. Suggested: add `cast`, `refuse`, `hurt`, `missile_hit` to the list.
3. **"Tick order" needs a second key.** Say: every event carries the tick, and within a tick the order is the order the engine processes units. A run that reorders unit processing changes the log; the determinism test (1.8) should say that this is a failure.
4. **Emitting must be inert.** No RNG draw, no state read that changes anything, one cheap check per site when nobody listens. Our seams are one `note` call each in the pay, land, start-swing and hurt paths. With the flag on we measured no tick-rate difference (V, ring of 1024).
5. **Bounded ring needs a drop counter.** A pull consumer reads by cursor (`Total` before, `Since` after) and must know when the ring wrapped. Push is fine on top of that, but the pull form is what a socket client can use.
6. **State reads are not events.** Minions (owner, skill, life, timer), skill state (usable, cooldown, mana) are reads. Keep them in the read calls of 1.6.

### 1.8 Determinism

1. **Wall-clock `grep` is not enough.** The grep in 1.8 finds `SDL_GetTicks` and `steady_clock`. It does not find work done on another thread and installed when ready. On the base we studied (`e36922e`), neighbour levels were built by `std::async` jobs and installed by `poll_levels()` on the first tick where the future was ready (S: fork source read, we have not re-read current main). Which tick a neighbour level appears on then depends on build time in wall time. Two identical runs matched for about 3000 ticks and split at the first level change. Suggested wording: "Any result produced off the tick thread (level builds, loading, audio) is installed at a tick that does not depend on how long it took, or the runner waits for it at a fixed point."
2. **Name the seed, and say what it covers.** `--seed` is the map seed today. World and town RNGs were constants in the version we read, so the number of draws depends on how many ticks land in which frame (S, same source). 1.8 says "server-owned seeds per unit and per room". Add: "one run seed derives every stream; `info` and crash reports print it; the scenario sets it". Otherwise a scenario cannot vary the world on purpose, and two runs cannot be said to differ only by seed.
3. **Define the state hash.** "Same event log and state hash at fixed ticks" can pass on a weak hash. In #855 our own check hashed a scene with no monsters, so it covered the player position and NPCs. Suggested "Done when": the scenario has monsters that fight, missiles and drops, and the hash covers units, items on the ground, quests and inventory. Exclude presentation values on purpose: the frame counter (counts wall-driven idle frames) and the camera follow smoothing (U, inferred from a hash difference at tick 8).
4. **Say which clock the menus use.** Under our lockstep, character select, menu screens and level loading ran on real time. The runner should own them, or start past them.
5. **Audio and the per-draw path.** Skipping draws must not change logic. We re-checked this with a draw-every-frame run against a no-draw run (same hash, V). Keep that as a test.

### 1.9 Scenario runner and #855

1. **Out of process is a requirement for us.** "C++ tests at first" is right for d2d. Our scenarios are data (JSON rows) and the system under test is a separate bot process, so we need the runner reachable over a socket with a versioned, machine-readable protocol until Phase 5 exists. Phase 6 removes devctl, and Phase 5 depends on a D2GS host. Suggested: "devctl is removed only after the runner exposes a documented out-of-process interface that covers what its tests and known clients use."
2. **Make "setup only here" mean something.** Suggested semantics: a run has phases. In the setup phase the setup operations work and each is appended to a ledger (verb, arguments, tick). A `start_run` marker ends the phase. After it a setup operation is refused and the refusal is recorded. The run result carries `writes after start: N`. Our measured runs count only if N is 0.
3. **Stepping.** Our lockstep: `step n` replies after the n-th frame and each stepped frame is one 40 ms tick (V: tick 4 to 254 gives game_ms +10000). Measured with no draw: about 120x real time in an idle town, 90x to 370x in a field with monsters, one core each (V). With draw on every frame: 2.3x. So "draw only the last frame of a step, draw all on request" should be the default. A blocking reply deadlocks a single-client driver unless start and status are separate (we hit it with a held skill).
4. **#855.** Our view: merge it as the stopgap now and let the runner reuse its clock. It is off by default, about 300 lines, and the runner will need `step n` regardless of who owns it. The cost of reshaping later is lower than the cost of two more months of unrepeatable runs. It already includes the level-build wait that fixes point 1.8.1 for lockstep runs. Known limit in the PR text: timers that read `SDL_GetTicks` themselves stay on the wall clock.
5. **Snapshot and restore.** We do not have it. We replay from the start with checkpoint hashes and say where two builds first diverge. A snapshot would make A/B runs cheaper. Wish, not requirement.

### The #849 table

- Row 2, 3: "the View (phase 5)" is late. We read state as one JSON snapshot plus a few reads. Suggested: the read calls and a `caps` list arrive with the runner (1.9), not at Phase 5. Without `caps` a client cannot tell a missing verb from a broken one.
- Row 5: lab verbs "1.9, scenario only" is right. Add "refused after the run starts" (see 1.9.2).
- Row 6: our overlay appends rows from fragments. 1.1 describes a file-level slot above `patch_d2.mpq`. Say which merge semantics a mod gets (append rows, replace by key, replace file), and keep the "hash of what was loaded" from 1.2.
- Row 7: a frame feed is a streaming use (watching a headless game). Screenshots to a folder do not cover it. Low priority for us.
- Row 12: #876 is merged and takes the 29 ladder uniques in single player. It does not touch Runes.txt `server` runewords: game.exe reads the ladder field alone there, so they stay refused. Suggested: "ladder uniques: #876 (merged). Ladder runewords: a data mod only; game.exe refuses them, so this is a declared deviation."
- Row 8, 9: the table drops `caps` and the version number. Both are in #849's proposal.

### Open questions

- #855: merge as stopgap (above).
- Replace or add ids: add only by default. A replacement is a declared deviation, listed in `info` beside the mod hash.
- Several mods: fixed load order from a manifest, and two claims on one id is a load-time error naming both (rule 4).
- game.exe clients: refuse by default; allow data-only mods only behind a flag that says it is unchecked.

### What we would not want

- A setup or debug write that works after the run starts, or one that is not recorded.
- Events or hooks that draw RNG, or change unit order, when a listener is attached.
- A replay or state hash that includes wall-clock values.
- Removing devctl before an out-of-process replacement exists.
- Hidden mod defaults. A modded run must say so in `info`.

Happy to test any of this against our scenario set; we can report a first-divergence tick for any build you point us at.

---

## Appendix: evidence

All paths are in the d2lod-bot public checkout.

| # | Claim | Source | Tag |
|---|---|---|---|
| A1 | Lockstep: `step n` replies after the n-th frame; 1 tick = 40 ms; tick 4 to 254, game_ms +10000 for `step 250` | `docs/d2d-tick-rate.md`, `docs/d2d-fork.md` section 3 | V (our fork, headless) |
| A2 | Speed: idle town about 120x, field 90x to 370x, render every frame 2.3x, one core | `docs/d2d-fork.md` section 4 | V |
| A3 | Same seed and inputs give identical `monsters` hash across 3 runs, also with draw on | `docs/d2d-fork.md` section 5 | V (passive and walking monsters; player at full life; not a full fight) |
| A4 | Rolls differed between runs without lockstep; RNGs were fixed constants at the studied base, draw count tracked frame jitter | `docs/d2d-fork.md` section 2 | S (source read at `e36922e`) |
| A5 | Full bot runs, same seed: identical for about 3000 ticks, split at the first level change (neighbour-level install time); a 5-pair gate was not met at that time | `docs/d2d-determinism.md` sections 3.4, 4.1 | V (journal comparer), cause S |
| A6 | Frame counter and camera smoothing differ between runs and are masked in our hash | `docs/d2d-determinism.md` sections 2 (source 5), 3.4 (source 6) | frame V, camera U |
| A7 | Menus, char select and level loading rely on real time under lockstep | `docs/d2d-fork.md` section 3 | V |
| A8 | Combat events: cast (mana, level), refuse (status code), hit, miss, block, kill (hero credit), hurt, missile_hit; ring of 1024; visible/hidden field marks; read by cursor | `docs/process/combat-reads.md` | V (fork test, headless) |
| A9 | Journal seams: one `note` call in pay, land, start-swing and hurt paths; off by default | `docs/upstream/drafts/fork-combat-journal.md` | S (our draft; not posted) |
| A10 | No tick-rate difference with the journal on | `docs/process/combat-reads.md` | V (builder, headless) |
| A11 | Setup writes vs measured run: run-start marker, ledger of setup entries, one failed entry per refused write, `writes after start: N`, N>0 never counts | `docs/cheats.md`; `cmd/d2scenario/cheatledger.go`; `AGENTS.md` | V (code and docs read) |
| A12 | The runner starts d2d with `--lockstep --lab-verbs`; upstream main cannot run those rows because neither flag exists there | `docs/probes/fight-row-rebase-2026-11-29.md` | V |
| A13 | Replay format: header (seed, class or save sha256, binary hash, args), mutating verbs only, checkpoint hashes | `docs/d2d-replay.md` | V (offline tests) |
| A14 | #876 changed ladder uniques only; Runes.txt `server` runewords stay refused | PR #876 body | S |
| A15 | #855 text: 11 files, +310 / -10, off by default, weak hash caveat, SDL_GetTicks timers stay wall | PR #855 body | S |
| A16 | #921 CodeRabbit notes: "never mid-game" is stronger than load-time validation can promise; LAN `FrameReader::feed` rejects unknown kinds and `Host::poll` drops the connection, contrary to 1.10 | PR #921 review thread | S (not checked by us; worth a look before 1.10 relies on it) |

Not checked: current upstream main for the level-build path (A5 cause) and for atomic save on main (#849 row 10). Both are U until someone re-reads them.
