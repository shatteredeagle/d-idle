# ScenarioRunner determinism proof: second independent review (Fable, 2026-12-20)

> status: current, 2026-12-20. Owner-requested second review, read-only on code, one doc, no run started, nothing posted. It reviews the issue draft [../upstream/scenariorunner-issue-draft.md](../upstream/scenariorunner-issue-draft.md) against the records and the maintainer's outline. The first review is [sr-p5-opus-review.md](sr-p5-opus-review.md). An earlier Fable review of 2026-12-19 exists only on branch `agent/fbsr` (commit `4fcd66832`, not on main); where this file repeats it, it says so.

Tags: V = checked here, in the record or file named. S = read in a record or in code, not re-checked. U = not checked.

## 0. What was read and checked

- Records on main at `58da71a73`: sr-p5-proof, sr-p5-t4-day2, sr-p3b-hashfix, sr-p5-opus-review, sr-p5-t6-stretch, -stretch2, -stretch3, sr-r3-levels, sr-state-tokens, sr-sessiontick, sr-p1a-kill-test, sr-p1b-clock, sr-p2-loader (operations), sr-p4-driver, sr-p0-merge (tips), the plan (sections 0 to 2, risks), docs/d2d-determinism.md (headings and status), docs/epics/epic-scenariorunner.md.
- Cards: TASK-74968, 75083, 75109, 75171 on main; TASK-75172 only on branch `agent/t6stretch4` (`4e069aaf7`, the card file and nothing else).
- The maintainer's outline: `docs/design/modding.md` (sections 1.4, 1.5, 2.3, 3.3, "devctl until then", "Scenario runner") and `docs/design/determinism.md`, read-only GET of upstream main (file last changed 2026-12-05). Upstream main was at `e803e663a2` on 2026-12-20; its `components/` and `tools/` have no scenario directory (V, directory listing).
- Code on main: `internal/d2dsrc/tooltips.go`, `internal/d2dworld/world.go`, `internal/d2denv/env.go`, `linkguard.go`, `proc.go` (`WaitInGame`), `internal/d2dctl/journal.go` (`ReplyHash`), `cmd/d2bot/d2dbackend.go` (stop rule), `cmd/d2ddet/main.go` (exit codes).
- Saved outputs in the lab work area (read only): the P5 `H`, event, exit-code and stderr files of T2, T4, T4 day two, T5 and T7; the stretch 3 `run.out` and bot logs. sha256 recomputed here.
- Not read (U): the fork's source. The fork directory available to this run is not a git checkout, so every fork fact below comes from a record, and is S at best. The 548 mutation cases were not re-audited. The compressed stretch journals were not re-compared; only the saved compare output was read.

Recomputed here (V): T2, T4, T4 day two and the stack-fill T7 give five equal `H` files and five equal event files per scenario with the recorded values (`b94887dabe61`, `d07e266dbb72`; events `6e638655aa93`, `e49b1e9ea411`). T5 and the socket-free rerun give five equal (`f33053285f43`, `bcf6ba26d33f`, seed 4 `bca5adbffff1`); day two of the session tier gives three equal. All saved exit-code files hold 0. The numbers in the proof are the numbers on disk.

## 1. Does each line of the draft follow from the record

| # | Draft line | Verdict | Evidence |
|---|---|---|---|
| D1 | "a headless, tick-stepped runner ... (no wall-clock read in the stepping path)" | **Over-claimed for case 3.** True for the runner library and the World's tick. Not true for the headless app | The include check covers nine runner files only, and "the game library itself uses threads for level builds" (S, sr-p2-loader). The app loop still wakes on idle passes and reads the wall through the installed hook (S, sr-p1b-clock). The T5 stderr files hold `slow frame: input=0 ms render=741 ms`, a wall-timed frame report, twice per run in all five p5a runs (V, saved `t5_p5a_err_*`). Audio and the camera run on wall time in the app: the journal masks `sfx=`, `music_old=` and `cam=` for that reason (V, `internal/d2dctl/journal.go:188` to `:218`) |
| D2 | "on a fork of this project ... to check how repeatable the simulation is" | **Unsupported as a statement about his engine.** The engine under test is our deployed line merged with his main, not his main | The proof branch is the line (186 commits ahead of the merge base) merged with upstream `d4533c915` (V, sr-p0-merge tips; plan header). Upstream and the line give different hash streams from tick 0 for one seed (V, sr-p1a table). The only run on his code as it is, P1a, is not cited in the draft |
| D3 | "byte-identical event logs and state hashes, field by field" | Supported, wording loose | What is compared is the `H` lines and the event lines, byte for byte (V, recomputed). "Field by field" describes the mutation test, not the comparison |
| D4 | "a rounded column equal to the test's own function" | Supported, narrow | Equal to a verbatim copy of his function at every tick of a 300-tick in-process test (S, sr-p3b-hashfix controls). For the 3,300-tick runs the column is in the compared lines; it was not compared against his function there (U) |
| D5 | Case 1: twice in one process, heap shifted, clock origin moved | Supported (V record, T1). **Not new**: it is his own test's method with his own two numbers | `docs/design/determinism.md` describes the same second run: heap shifted, clock 123457 ms against 2400. The draft presents it as our first result with no credit. What is ours is the length (3,300 against 750 ticks), the level change and the wider hash |
| D6 | Case 2: five processes, address randomisation, priorities, one pinned | Supported | V, recomputed. `randomize_va_space` 2 is recorded for P5 |
| D7 | Case 3: "The same in the headless app" | **Over-claimed by "the same".** Only the five-process part was run there | No in-process twice and no clock-origin move in the app. The only control is the map seed. The app's event log is a reduced log: p5a has 42 lines against 51, and the nine missing lines are the eight `level_changed` and the one `quest_news` line (V, counted in the saved files). The app's hash is not the world-tier hash (S, sr-p3b-hashfix). Day two ran three processes and none pinned (V, sr-p5-t4-day2) |
| D8 | Controls | Supported for the world tier only | V record, T3. Say "in the runner"; the app has one control |
| D9 | "Two Act 1 scenarios of 3,300 ticks each (one with a level change and a return, one with missiles, kills and drops)" | Supported, but the length flatters | p5b: 16 `cast`, 12 `hit`, 12 `hurt`, 12 `kill`, 12 `death`, 4 `drop` (V, counted). Every hit kills, so no surviving hit, miss or block is in it. 61 of 70 p5b events and 42 of 51 p5a events fall before tick 1000; nine each after (V). The monster count column is 29 at all 132 p5b checkpoints (V). p5a has no hit, kill or death line; the proof's "Hits, hurt and death events" for p5a is wrong (V, agrees with the earlier Fable review) |
| D10 | "One host, one compiler build. The same results were seen again on a second day" | Supported, weak | Same binaries, and the host was not rebooted between the two days (S, day-two limits). It is a repeat on the same boot |
| D11 | "Some members of the world state are outside the hash on purpose (for example the quest records beyond Act 1); the exclusion list is documented" | **Over-claimed three ways** | (a) Not on purpose: the record calls it "Left (honest list)" and it holds gameplay members, among them `Monster::stats`, `Monster::props`, `Missile::src`, the `HitRecords` blows, and a dozen `World::Player` members (V, sr-p3b-hashfix "Left"). The example picked is the mildest. (b) Not complete: sr-r3-levels names `lays`, `laid_up`, `tile_walk`, `laid`, `room1_seeds`, `unit_rooms` as outside the hash (S there), and none is on the "Left" list (V, both files). The config switches are not in the header either. (c) "Documented" means a file in the private fork; the reader cannot see it |
| D12 | "What this does not show: ..." | Supported, incomplete | Add: the windowed app, the engine of his main as it is, and uninitialised reads that do not move a hashed field |
| D13 | "Happy to share ... and to open a PR" | Check against his outline first | Section 2: he asks for C++ tests first, not a JSON file |

Evidence table of the draft: the row "hashed fields only" cites the Opus review as V; the Opus review only read the list.

## 2. Does the proof match what the maintainer's outline asks

His text asks for less, and for a different shape, than the five asks of the epic. The five asks are ours (epic, plan section 2); only parts of them are in his outline.

| His text | What we have | Gap |
|---|---|---|
| "Headless; it owns a GameSession and its tick" | World tier: the runner owns a World and its tick. App tier: the app's loop is the pump | No GameSession exists upstream (S, plan section 0). In the app the runner does not own the loop (S, sr-p4-driver "Left") |
| "Deterministic by construction: no socket, no wall clock" | True of the runner library (include test) | The app tier has both. The proof of the app tier is by running, not by construction (D1) |
| "Scenarios are C++ tests at first" | A JSON format with its own strict reader; scripted commands | Different shape. His plan puts scenario files after the language binding (3.3). `PolicyDriver`, the C++ path, has no test that drives a policy (S, sr-p4-driver) |
| "Setup operations (spawn, give, set a stat, go to a level, quest state) exist only here, never in play. Today's `debug` setters move here" | `rng_seed`, `goto`, `spawn`, `give`, `set_level`, `set_stat`, `set_points`, `quest` (S, sr-p2-loader) | All five kinds exist. The setters did not move: the lab verbs remain and the bot uses them; `merc` and `object` are missing |
| "Input at two levels: Commands; key, click and pad input" | Commands in the file | No key, click or pad input in a scenario. In the app they exist only as socket verbs. Pad and touch hold timers, which read the wall by his own page, were never exercised (S, sr-p1b-clock, sr-p4-driver limits) |
| "Screenshots to a fixed folder" | Nothing in any record | Not built (U whether any code exists) |
| "the `tests/*_d2d.py` scripts move off devctl"; "New verbs only for d2d's own tests" | Two new `*_d2d.py` tests on the socket; new verbs `hash`, `events`, `scenario-setup` | Opposite direction. Fork-only by plan, so it must not be offered |
| 1.4: hit, death, drop, miss, block, kill, quest step, state on and off, in the `Event` variant, in tick order | A log built from the combat journal plus derived births, deaths and drops, plus the player's events in the world tier | Kinds seen in the proof: born, hurt, hit, kill, cast, death, drop, level_changed, quest_news (V, counted). No miss, block or state line was exercised. Whether the `Event` variant changed is U. The app tier has no player events |
| 1.5: every clock read moved to the tick or noted as presentation | The stepping source for the frame clock | His own page already holds the table. Our records add two wall-dependent outputs of the app he lists as presentation: the sound queue and the cross-fade track |
| 1.5: server-owned seeds per unit and per room | Not addressed | The world tier builds the hero's items with seed 0 while the app rolls them, which is why the two tiers hash differently (S, sr-p3b-hashfix). `hero.seed` is inert (S, T3) |
| 1.5 "Done when: two runs of one scenario (monsters, missiles and drops) give the same event log and state hash at fixed ticks" | Met on the fork's engine, across processes | His own test already meets the in-process form. p5b holds monsters, missiles and drops (V). On his engine as it is, only P1a speaks |
| determinism.md: the session's mapping (menu pause, a stall counts as one tick, at most five ticks a frame) | One tick per stepped frame; the menu pause has a reach test (S, sr-sessiontick) | The stall rule and the catch-up rule are bypassed by stepping and not tested |

The five asks since the first review: ask 1 gained a socket-stepped T5 (five socket runs equal to five auto runs, S, sr-sessiontick), but there is still no `Driver` subclass for the socket. The proof now sits on three fork branches and three binaries that were never joined: `scenario-runner` `5051ddd36` (P5), `sr-sessiontick` `63100bb9e`, `sr-r3-levels` `b7887427d` (V, the three records). Asks 2 to 5 as the first review rated them.

## 3. What the first review missed

Ranked. "First review" is the Opus review; items the earlier Fable review already has are marked.

### F1. Blocker for the draft: the claim is about a different engine, and the one run on his engine is not in it

Evidence: D2 above. P1a ran a probe derived from his `test_world_determinism` (same hash, same command chooser) on upstream `d4533c915`: five processes at once, 1,000 ticks, `arrive` into three other levels, four rounds, all streams equal, other seeds differ (V, sr-p1a record; its saved outputs were not reopened here). The Opus review's "may claim" text starts "in a fork" and never says what the fork carries. Limit of P1a: the address-randomisation setting was not recorded for that run (U there; 2 on the same host a day later).

Recommendation: lead with P1a and name the base commit. Say in one clause that the longer runs are on his main of that date merged with our own changes.

### F2. Blocker for the draft: "no wall-clock read" and "the same in the headless app"

Evidence: D1 and D7. The Opus text carried both phrases into the draft. Recommendation: "the runner library includes no clock, thread or socket header (a test checks it); in the headless app the frame clock is replaced by a stepping source and audio, camera and frame timing still read the wall".

### F3. High: the hash-coverage sentence

Evidence: D11. The first review said "keep the qualifier" and stopped. The qualifier in the draft is itself wrong: not on purpose, not complete, not visible to the reader. Recommendation: paste the not-covered list into the issue, or say "the hash covers a listed set of fields; we know of members it does not cover and can send the list". Drop "on purpose".

### F4. High: text already public says more than the hash covers

Evidence (V, read-only GET of the two merged pull requests of 2026-12-18 that used the runner as a gate, the block and the death-corpse changes): both bodies say "Nothing else moved" was checked with the scenario runner; one says "per-section state hashes of the whole game". The hash does not cover the whole game (F3), and "identical" there means identical on the hashed sections. No review covered this, because the reviews looked at the draft only. Recommendation: the issue must not repeat "whole game". If the maintainer asks, correct it. A comment on those pull requests needs the owner's go.

### F5. High: the stretched T6 is not green on any commit, and the last red place is unverified

History (V, the three stretch records):

| Run | Tree | Result |
|---|---|---|
| re-run 2, 12,000 ticks, autoloot off, 13 to 15 s wall | main | green, later shown to prove little |
| stretch 1, 60,000 ticks, autoloot on | `agent/sctail` plus main | red in two places (key applied on wall time; a one-core read), a third with cause U (two runs pinned to one core at once) |
| stretch 2 | scratch merge of main, journalfix, keytick | the first two gone; red in three new places (boundary poll, yield hold, quest dump) |
| stretch 3 | scratch merge of main and five branches, plus an uncommitted staged diff of a sixth | every pair equal for 381,962 to 383,184 records and 243 or 244 checkpoints, then the run-end race (V, saved `run.out`: all five compares say DIVERGE, exit 1) |
| stretch 4 (TASK-75172) | not run | card file only; no run directory, no record (V) |

Points the first review could not see or did not draw:

1. The only green-apart-from-the-end result is on a tree that was never a commit. All six fixes are merged since (V, merge commits of journalfix, keytick, guardreg, yieldclock, featsread, waitpoll, runendfreeze on main). No stretched run exists on main. runendfreeze changed `Sleep`, `Pause` and `Poll`, the path of every step, after the last run. By our own run-label rule an off-main tree carries no weight.
2. Each stretch found new wall reads (two, then three). The two perturbations of stretch 3, an 8 ms delay and one pinned core, are the ones the fixes were written against. One seed (23) in every T6 ever run. Zero deaths in every run (V, `death report total 0` in the stretch 3 logs). A character of level 1 to 4, four Act 1 areas.
3. The stretch 1 case "two runs pinned to the same core at once" diverged with cause U. Stretch 3 ran one d2d at a time, so that condition was never repeated.
4. The link wait never ran under lockstep: 26 arrivals per run, every one "0 levels not linked" (V, stretch 3 logs). So `LinkWait`, `LinkIdle` and the link guard are untested in any determinism run.
5. The compare is not on everything sent. `WaitInGame` polls are now left out of the journal on purpose (V, `internal/d2denv/proc.go:284`). `ReplyHash` masks five things, not two: the dump `frame`, `cam=`, `clock=`, `sfx=`, `music_old=` (V, `journal.go:191` to `:193`). A reply digest is 12 hex digits.
6. runendfreeze AC 4 is open (V, card). `Freeze` stops steps; a goroutine past the `frozen.Load()` check still steps once (the gap the stretch 4 card names, V `env.go:278` to `:288`). The unit test counts steps. Whether a loop that sleeps and then reads sends a wall-dependent number of reads between the save and the quit is U.

Recommendation: keep T6 out of the issue, as the draft does. Run stretch 4 on main, with a second seed, two runs pinned to one core at once, and a seed or setup that produces a link wait and a death. Until then the card line is "stretched T6: green to the last checkpoint on an unmerged tree, one seed; main not run".

### F6. Medium: the wall-clock reads the brief names

| Read | State on main | Tag |
|---|---|---|
| `tipMaxAge` 30 s (`internal/d2dsrc/tooltips.go:48`) | compares on `b.s.now()`, which is the env clock (`internal/d2denv/env.go:94`, `Now: clk.Now`); under lockstep that is the Pacer's virtual time (`env.go:235`). The first review's High finding is closed in code | V code; no run on main shows it |
| `LinkWait`, `LinkIdle` (`internal/d2dworld/world.go:283`, `:292`) | both on `w.o.Now`, wired to `clk.Now` (`env.go:109`). The comments at `world.go:65` and `:74` and `linkguard.go:17` and `:24` still say "wall time" | V code; path never executed (F5 item 4) |
| link guard throttle (`internal/d2denv/linkguard.go:49`) | on the passed clock, `clk.Now` (`env.go:110`) | V code |
| `Poll` (`env.go:337`) | steps 80 ms of game time, then sleeps 10 ms of wall time; the wall sleep sends nothing | V code |
| `LateClock` before `Detect` | `Now` is the wall clock until the Pacer is set (`env.go:235` to `:239`). A cache stamped before and compared after would mix the two clocks | U whether any read happens before |
| the run end | F5 item 6 | S |
| `cmd/d2bot` | 63 lines with a ticker, timer or wall read outside tests, in 11 files with a ticker (V, grep count). The earlier Fable review checked eight loops | U for the rest |

Recommendation: a comment-only fix of the four stale comments; they sent this review looking for reads that are gone.

### F7. Medium: the state mask

"Only `sfx=` and `music_old=` differ" holds beyond two tokens already masked. The token list came from a 3,000-tick pair and a 6,500-tick set (S, sr-state-tokens); the stretch 3 compares without `-ignore` then agree on `state` for 380,000 records, seed 23 only (V, `run.out`). The cause "audio runs on real time" is S: one line of a fork doc, the fork's audio path was not traced. The `cam=` cause is contradicted: the Opus review says `cam=` is the player position, the comment at `journal.go:202` says camera smoothing in wall time. U which. Neither token is read by the bot (S). For the issue this is one honest sentence (F2), not a problem.

### F8. Medium: the five levels (srr3levels)

The verdict "no split" is supported for what was run (S, record). Limits the record states or implies:

- The rehash mutation changes the walk of `Spawning::levels` only. The pointer-keyed `std::map`s (`doors`, `operated`) cannot be reordered by it; they rest on a code read (S) and outdoor Act 1 levels may hold few entries (U).
- Natural variation moved the walk order in 2 of 24 plain runs, so plain address randomisation alone tests little here; this also weakens what T2's five processes say about order.
- The five-level window is the setup window, about 130 ticks; no long walk kept several levels live.
- The six loops were not sorted; acceptance criterion 2 is open on purpose.
- The `lay` fields are outside the state hash (F3).

### F9. Medium: scenario activity

D9. Recommendation: say "about 1,000 ticks of activity inside 3,300-tick runs", or build one scenario with casts spread over the run and monsters that survive a hit, before calling the content "missiles, kills and drops".

### F10. Low

- A real engine observation is missing from the draft: `deaths_started` is a process-wide counter that is not reset between worlds, found when the wider hash first failed the in-process test (S, sr-p3b-hashfix "What the controls found"). His test reuses `GameData` to catch exactly that kind of state. U whether it is still so on his main today.
- Upstream main moved since the base (`d4533c915` of 2026-12-17 against `e803e663a2`).
- The recorded "exit codes 0 0 0 0 0" were the pipe's (earlier Fable review); the saved files hold 0 and that review measured real ones.
- T7: no memory checker ran clean. The draft leaves it out; correct.

## 4. The smallest honest claim we can post now

Every sentence is V in a record named above; nothing needs a new run. Proposed text:

> We took `tests/game/test_world_determinism.cpp` (same `state_hash`, same command chooser) and ran it on main at `d4533c915` as five separate processes at once, 1,000 ticks, arriving in three other levels on the way. All five per-tick hash streams were byte-equal, in four rounds; another seed gave another stream. So your in-process result also held across processes and level changes, for the fields that hash covers, on one Linux host and one build.
>
> On a fork (main of that date merged with our own changes, so not your engine as it is) a file-driven runner with a wider hash and an event log gave the same result for two Act 1 scenarios of 3,300 ticks, again on the next day. The wider hash still leaves members out; we can send the list. Not shown: other hosts or compilers, other acts, a memory checker, the windowed app, anything driven by a client.

What the smallest claim drops from the draft: "no wall-clock read", case 1 as a result of ours, case 3 (keep it only with the D1 and D7 wording), "on purpose", "documented", the title's "byte-identical event logs" (P1a has no event log; say "hash streams"), and the offer of the scenario format until the owner decides whether a JSON file is something he wants (section 2).

Cheap steps that would widen it, none needed for the text above:

1. Rerun the P1a probe on today's upstream main with the address-randomisation setting written down (one build, about 15 minutes of runs). The claim then speaks about current code.
2. Paste the not-covered list, with the `lay` fields added, into the evidence appendix.
3. One line on `deaths_started` after checking it on his main.

## 5. Proposed changes to the draft (for the owner; the draft was not edited)

1. Title: "Determinism across processes: `test_world_determinism` as five processes, and a longer file-driven run on a fork".
2. First paragraph: the P1a sentence, with the base commit.
3. Replace "(no wall-clock read in the stepping path)" as in F2.
4. Credit his test for case 1; state what ours adds.
5. Case 3: "five processes of the headless app, with a shorter event log and a different hash than the runner's".
6. Replace the hash sentence as in F3.
7. Scope: add "his main merged with our changes", "about 1,000 active ticks", "same boot on both days".
8. Evidence table: add P1a; mark the hash row S for the Opus review.

## 6. Limits of this review (U)

No run was started. The fork's source was not read. The mutation table, the P1a outputs and the compressed stretch journals were not reopened. The link-wait and run-end statements in F5 and F6 are code reads of the named lines, not traces of every caller. The maintainer was not contacted and nothing was posted.
