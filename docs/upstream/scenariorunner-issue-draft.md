# ScenarioRunner: PR body material (determinism evidence, smallest honest claim)

> status: partly superseded 2027-01-02 (card srbook, TASK-76320): the runner itself is merged upstream as #1238, #1239, #1245 and #1309 (#855 closed); this text is now evidence material for the next PRs, not a first PR body, see the section "After the merges" below; never posted, owner approves each post. Earlier status: DRAFT, PR body material, NOT posted, owner approves first. Rewritten 2026-12-20 (card srclaims, TASK-75176) after the Fable review [../probes/sr-fable-review-2026-12-20.md](../probes/sr-fable-review-2026-12-20.md) (sections 0 to 3 and "The smallest honest claim"). Owner decision 2026-12-20: no upstream issue, "we will just PR when ready". Nothing is posted to GitHub; the PR text below is for the day a PR is opened. The first review is [../probes/sr-p5-opus-review.md](../probes/sr-p5-opus-review.md). The previous issue draft is replaced by this file.

## After the merges (2027-01-02)

Owner decision 2026-12-20 ("no upstream issue, we will just PR when ready") was carried out as PRs: #1238, #1239, #1245, #1309 are merged (V, upstream GET); #855 is closed. The PR body below was never used as written. Keep it as the source of the claims and the not-covered list for the follow-up PRs of the program (hash coverage, events, session tier); each gets its own body, claim and owner go. Whether an upstream issue or discussion for the session-tier design is posted is the owner's call (program question Q1). The bar is now the maintainer's whole runner section, see [../epics/epic-scenariorunner.md](../epics/epic-scenariorunner.md). The not-covered table below is the input of the srhash cards; its "Internal only" note on #1142 stays open (owner decision pending; not edited here).

Tags: V = checked, record named. S = read in a record or in code, not re-checked. U = not checked.

## PR body (proposed text)

We took `tests/game/test_world_determinism.cpp` (same `state_hash`, same command chooser) and ran it on upstream main at `d4533c915` as five separate processes at once, 1,000 ticks, arriving in three other levels on the way. All five per-tick hash streams were byte-equal, in four rounds; another seed gave another stream. So the in-process result of that test also held across processes and level changes, for the fields that hash covers, on one Linux host and one build. (V: [sr-p1a-kill-test-2026-12-17.md](../probes/sr-p1a-kill-test-2026-12-17.md))

On a fork (upstream main of that date merged with our own changes, so not your engine as it is), a file-driven runner with a wider hash and an event log gave the same result for two Act 1 scenarios of 3,300 ticks, again on a second day. (V: [sr-p5-proof.md](../probes/sr-p5-proof.md) T2, [sr-p5-t4-day2.md](../probes/sr-p5-t4-day2.md); the second day was one boot of the same host and the same binaries.)

What the runner is, stated without more than is true: the runner library includes no clock, thread or socket header, and a test checks that. In the headless app the frame clock is replaced by a stepping source; audio, camera and frame timing still read the wall clock, and the state journal masks the tokens that depend on it. The game library itself uses threads for level builds.

The wider hash does not cover everything. The members it leaves out are listed below as gaps, not as choices. The list is documented in the private fork only; it is pasted here so a reader can see it.

Not shown: other hosts or compilers, other acts or classes, a memory checker, the windowed app, anything driven by a client or a bot, the engine of your main as it is beyond the 1,000-tick test above.

### Hash not-covered list (GAPS, not choices)

Known members outside the state hash on the fork's wider hash. V = the list is in [sr-p3b-hashfix.md](../probes/sr-p3b-hashfix.md) "Left (honest list)"; S for the `lay` fields, from [sr-r3-levels.md](../probes/sr-r3-levels.md) (the file names them, none is on the "Left" list).

| Group | Members |
|---|---|
| Quest records | the 22 other quest records of `World` (radament .. eve, tainted .. tombs) |
| Monster and missile | `Missile::src`, `Monster::stats`, `Monster::npc`, `Monster::props`, the `HitRecords` blows (only their keys are hashed) |
| Pets, hooks | `hook_filing`, `Pet::seq`, `merc_seq` (pointers) |
| `World::Player` | `talking`, `hostile_at`, `relations`, `body`, `raising`, `right_before`, `kept_left`, `kept_right`, `portal_pair`, `had_gidbinn`, `greeted`, `returning`, `store`, `tomes` |
| `World` and others | `World::day`, `doors_laid`, `wanted_near`, `objects_inited`, `greeted_with`, `group_last`, `announced`, `Fight::area_seen`, `pending`, `Spawning::marker_records` |
| Level layout (`lay` fields, by level id) | `lays`, `laid_up`, `tile_walk`, `laid`, `room1_seeds`, `unit_rooms`; only a debug `lay=` digest covers them, not the state hash |
| Config | the switches (`autoloot_gold`, `direct_casts`, ...) are not written once in the hash header |

Consequence: "identical" here means identical on the hashed fields. Whether each uncovered member is empty, recomputed between ticks, or carries state is U. A scenario that leaves Act 1 needs the quest records in the hash first.

## Evidence behind each line (kept out of the PR body)

| Line | Tag | Record |
|---|---|---|
| upstream `d4533c915`, five processes, 1,000 ticks, three `arrive()` calls, four rounds, equal streams | V | sr-p1a-kill-test-2026-12-17.md (one round plus three repeats on upstream) |
| another seed differs | V | same record (seeds 4661 and 4662; an early control that did not reach the hash was caught and fixed) |
| address randomisation setting for that run | U | not recorded for P1a; 2 on the same host a day later (Fable review F1) |
| fork run, two Act 1 scenarios of 3,300 ticks, five processes equal | V | sr-p5-proof.md T2 (recomputed in the Fable review section 0) |
| second day | V | sr-p5-t4-day2.md (green; the session tier ran 3 processes, not 5; same boot of the host) |
| runner library has no clock, thread or socket header, a test checks it | S | include check over nine runner files (Fable review D1; sr-p2-loader) |
| headless app: stepping source for the frame clock; audio, camera, frame timing on the wall | S | sr-p1b-clock; `internal/d2dctl/journal.go` masks `sfx=`, `music_old=`, `cam=`; T5 stderr holds wall-timed `slow frame` lines (V in the Fable review) |
| level builds use threads | S | sr-p2-loader |
| not-covered list | V / S | sr-p3b-hashfix.md "Left"; sr-r3-levels.md (`lay` fields) |
| scenarios hold about 1,000 ticks of activity inside 3,300 | V | Fable review D9: 61 of 70 p5b and 42 of 51 p5a events fall before tick 1000; every p5b hit kills |
| fork branches not joined (`scenario-runner`, `sr-sessiontick`, `sr-r3-levels`) | V | Fable review section 2 |

## Left out on purpose

- "No wall-clock read" and "the same in the headless app": both over-claimed (Fable review F2); replaced by the true sentence above.
- Case "twice in one process, heap shifted, clock origin moved" as our result: it is the method of the maintainer's own test (`docs/design/determinism.md`). Ours is only the length, the level change and the wider hash.
- The stretched T6 and the bot: not green on any commit, one seed, no run on main (Fable review F5).
- Memory-checker cleanliness (T7 is partial), cross-host or cross-compiler, session hash equal to world hash (it is not), fork commit ids, the lab, `-ignore state`, the word "deterministic" without the scope.
- The offer of a JSON scenario file as the PR: the maintainer's outline asks for C++ tests first (Fable review section 2); decide the shape when the PR is cut.

## Internal only (do not put in the PR body)

- Merged pull requests #1142 and #1143 (2026-12-18, both used the runner as a gate) say "Nothing else moved" was checked with the scenario runner, and one says "per-section state hashes of the whole game". The hash does not cover the whole game (the list above). S: read-only GET in the Fable review F4. The PR body must not repeat "whole game". The owner decides whether to correct those two texts; a comment on them needs the owner's go. This card does not edit or comment on them.
- Upstream main has moved since the base (`d4533c915` of 2026-12-17 against `e803e663a2` of 2026-12-20, Fable review). Re-run the five-process test on current main before opening a PR (U: not done).
- Before posting: owner reads and approves; choose the target repository; `go run ./cmd/leakcheck -mode fail` clean (no hostnames, paths or names).
