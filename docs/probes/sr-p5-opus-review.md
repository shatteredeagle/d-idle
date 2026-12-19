# sr-p5 Opus review: does the evidence support the determinism claim?

> status: current, 2026-12-19. Review notes (read-mostly, no run started, no fork change). Reviewed: sr-p1b-clock, sr-p2-loader, sr-p3-hash, sr-p3-hash-review, sr-p3b-hashfix, sr-p4-driver, sr-p5-proof, sr-p5-t6-divergence, sr-p5-t6-rerun, sr-p5-t6-rerun2, the plan (docs/research/scenario-runner-build-plan.md), the epic card TASK-74968, `internal/d2dctl/journal.go` at origin/main `70e123878`, fork commit `5051ddd36` (`apps/d2d/scenario_devctl.cpp`, `scenario_app.cpp`, `components/scenario/driver.hpp`), and the saved journals and bot logs of the lab run dirs det-p6 (run1, run2, p6i) and det-p7.

Tags: V = checked here (method named), S = inferred, U = not checked.

## Claim under review

"T1 to T7 hold, N=5 same-seed full-bot headless runs are identical on journal digests and the engine hash to 12,000 ticks, one host, one build, one seed."

Verdict: the second half holds (with the qualifiers below); the first half does not. T4 is green for load only (the second day was not run) and T7 is partial (MemorySanitizer never gave a clean result; only heap and stack fill substitutes are green). "T1 to T7 hold" must not be said.

## Is the engine hash really in each T6 checkpoint (V for 17 of 49, S for the rest)

The checkpoint sends `hash` through `c.exchange`, not through `note`, so the reply is never a journal line; on main an `err` reply is skipped silently (`optionalVerb`, journal.go:81, :258). The header `verbs=...;hash` only prints the variable. Confirmation from the journals:

1. Run 1 of re-run 1 (no `hash` in the checkpoint) and run 2 (`hash` added, no optional skip, so an `err` would have written a `C ... fail:` line) have equal command streams and equal reply digests (state ignored) to tick 4200, yet every one of their 16 common checkpoint digests differs (V, a pairwise walk of the journals, script in the reviewer's scratch area). Only the extra `hash` reply can make that difference: run 2 got an `ok` hash at each.
2. The p7 (re-run 2, main) checkpoint digests equal the run 2 and p6i digests at 17 ticks (250 to 4251) and equal none of run 1's 23 common ticks (V). So p7 carried an answered `hash` at those 17 checkpoints.
3. Ticks 4501 to 12252 (32 checkpoints): no cross-build match is possible (the bots diverge after 4251). S: p6i (same d2d binary, same seed, no silent skip) wrote 48 checkpoints to tick 12000 with zero `fail` lines (V), the verb errs only on "no game" (`!app.ready()`, V in the fork), and p7 leaves the game only at `save`/`quit` after the last checkpoint (V, grep). The five p7 runs agree with each other on all 49 (V), so presence or absence is the same in all five.

## Findings, ranked

| Rank | Finding | Evidence | Recommendation |
|---|---|---|---|
| Blocker (for the wording) | "T1 to T7 hold" overstates: T4 second day not run, T7 MSan not clean | sr-p5-proof T4 and T7 sections (V read) | say "T1, T2, T3, T5 green; T4 green under load, one day; T7 perturbation checks only" |
| High | The green T6 ran 15 s of wall time per run (V, bot-log first and last time stamps: 11:00:33 to 11:00:49 for A, B, C; D, E 15 s) on a host at load about 3.5. Every remaining wall threshold above 15 s could not fire by construction: `tipMaxAge` 30 s (`internal/d2dsrc/tooltips.go:48`), `LinkWait` (`internal/d2dworld/world.go:282` to 292), and `linkCheckEvery` 1 s in `internal/d2denv/linkguard.go:49` is a further unlisted wall throttle that issues a `Snapshot` (U whether it ran). The first T6 that ran under load used the old bot | V times; S for the thresholds | a stretched re-run (one core, load, aim at 60 s or more of wall per run) after moving `tipMaxAge` to the env clock; until then T6 is "green on an unloaded fast host" |
| High | Hash absence is silent on main | journal.go:81, :258 (V) | a small bot-lane card: write `hash=absent` into the checkpoint input (or a journal line) when the optional verb errs, so the next compare can show it |
| Medium | Re-run 2's run-end range is wrong: `save` lands at 12300 (C), 12312 (B), 12318 (A), 12342 (E), 12363 (D), not "12300 to 12321", and D and E differ from each other there | V, grep of `save` in the five journals | correct the record; the run-end race fix (re-run 2 section 3) stays optional for the gate |
| Medium | `-ignore state`: the tick-15 field is still unnamed (S: audio tail fields) | sr-p5-t6-divergence section c | one short run with `D2DCTL_JOURNAL_RAW=state` names it; keep the mask out of anything sent upstream |
| Medium | Stale contradictions: sr-p5-proof's banner still says T6 RED and blames camera smoothing; the divergence record shows `cam=` is the player position and the cause was the allocator ticker | V, both files | banner pointer to re-run 2 |
| Medium | "Identical" means identical on the hashed fields: 22 World quest records and the members listed in sr-p3b-hashfix "Left" are outside the hash | V read | keep the qualifier in every claim |
| Low | T6 ran three then two at a time (PAR=3), not five at once; one seed, one class, Act 1 only; the p5a "class 4 = Barbarian (U)" and the T6 "`--d2d-class 4` = Sorceress" use different numberings (V: the bot log says sorceress) | V | do not write "parallel" for T6 |

## The five asks

| Ask | Verdict | Why |
|---|---|---|
| 1 Driver interface, socket only in a fork adapter | partly | `Driver`, `ScriptDriver`, `PolicyDriver` exist in the runner (V, driver.hpp); the socket side is a verb set over the app's pump, not a `Driver` subclass (V: no `DevctlDriver` class at `5051ddd36`); `PolicyDriver` is untested (P4) |
| 2 Tick stepping, no wall clock | met, with limits | include check on the runner (P2), clock-origin moves (T1), P1b stepping source; held pad or touch timers not exercised |
| 3 Scenario file `d2d.scenario/1` | met | strict reader and its tests (P2); positions are whole cells; `hero.seed` is inert (T3 finding) |
| 4 Setup operations, sealed at tick 0 | met | seal test, reachability test R6 (P2, P4) |
| 5 Event log and state hash at fixed ticks | met, with named gaps | 548 mutation cases (P3b); the hash gap list; the session-tier log has no level-change lines; session hash is not the world hash |

## What a one-page upstream issue may claim, and what to leave out

May claim (engine only): in a fork, a headless tick-stepped runner with no wall-clock read gave byte-identical event logs and state hashes (field by field, FNV-1a 64 plus sha256, with a named exclusion list and a rounded column equal to his test's function) for (a) one scenario run twice in one process with the heap shifted and the clock origin moved, (b) five separate processes at once with address randomisation, different priorities, one pinned to a core, and (c) the same in the headless app; controls (map seed, rng seed, one setup value) differ from the first tick and a command moved by one tick differs exactly at that tick. Two Act 1 scenarios of 3,300 ticks, one host, one compiler build, one day.

Leave out: T6 and the bot (our client, our wall-clock fixes, fork-only verbs); "deterministic" without the scope; "identical world state" (say "identical on the hashed fields"); memory-checker cleanliness; cross-host or cross-compiler; repeatability across days until T4 runs; session hash equal to world hash; fork commit ids, the lab, `-ignore state`.

## Minimum before posting (ranked, effort)

1. T4 second day: rerun the T2 and T5 scripts on the same binaries and compare with the recorded sha256 (about 15 min, no build). Required for any "repeatable" wording.
2. Correct the wording on our side: banner of sr-p5-proof and the re-run 2 run-end range (docs, 10 min). Not a blocker for the issue text.
3. Either drop T7 from the claim (zero effort) or run T1 under valgrind on a host that has it (2 to 4 h).
4. Only if T6 is ever mentioned: the `tipMaxAge` env-clock fix and the hash-absence marker (one bot-lane card, about 1 h), then a stretched, loaded five-run T6 (about 1 h).
5. Optional strength: a second map seed and a 10,000-tick world-tier scenario through T2 (about 30 min).
