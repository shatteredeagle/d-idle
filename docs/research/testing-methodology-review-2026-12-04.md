# Testing methodology review: where results rest on variables nobody controlled (2026-12-04)

> status: current. Independent review asked for by the owner on 2026-12-04 (card testreview, TASK-1626). Docs only; nothing was run on a game or a lab slot. Consumer: the coordinator (the checklist in section C and the decisions in section F) and the staged-tier gate track.
>
> Tags: **V** = read in this repo at origin/main 2e893c09e, or computed here (the command or file:line is given); **S** = derived from V lines; **U** = not checked. Line numbers are of that commit. Statistics in section E are exact binomial values computed for this review.

## Summary

The project's rules are better than its practice. The labels (EARNED, SETUP-EQUIPPED, CHEATED), `writes after start`, lockstep, the ledger and the provenance rule are sound and are kept (V, every recent record carries them). What is missing is control of everything the labels do not name: the state of the clone, the wealth of the hero, the code and engine build, the budget clock, the number of independent samples, and who judges. Six of the top findings below changed or could have changed an owner decision this week.

The single most important sentence: **a run's label says what was written to the hero; it says nothing about whether the run measured the thing the claim is about.** Every incident of this week is a run with a correct label and a wrong measurement.

## A. Matrix: test class by variable

C = controlled and recorded, P = partly (controlled but not recorded, or recorded but not held equal), **N** = not controlled. Evidence for each N and P is in the finding named in the last column.

| variable | unit tests, smoke | Proving Ground rows (T2/T3) | official held-out boss check | boss arena | earned long runs | A/B and sweeps | packaged soaks | finding |
|---|---|---|---|---|---|---|---|---|
| writes after start | n/a | C | C | C | C | C | n/a | (kept) |
| gear | C (fake) | C (setup) | P: tier written, bot may sell it, no kit revision | C (tier), CHEATED | **N** (drops, no equip) | P | **N** | 8, 13 |
| hero prior state (quests, boss already dead, waypoints) | C | C (setup builder) | **N** (clone as found) | C (written) | C (fresh) | P | **N** | 4 |
| wealth, potions, shop supply | C | P | **N** (294 k gold clone; belt 4 to 5 of 6) | C (written) | **N** | **N** | **N** | 2, 8 |
| level relative to the gate under test | n/a | C | **N** (clvl 20 against a gate of 15) | C | **N** | P | n/a | 2 |
| class build table and its default | C | P (default resolved at run time) | P | P (default changed 12-04) | P | P | P | 13 |
| seed: held-out discipline | n/a | **N** (11, 12, 13 everywhere) | P (register exists, no state, re-rolled once) | **N** | **N** (13) | P | n/a | 5, 10 |
| independent samples per arm | n/a | **N** (165 of 340 rows have 1 seed) | 3 | 3 (reported as 5 and 20) | 1 | 1 to 3, one arm 36 | 1 | 5, 11 |
| bot commit equal across arms, on main | C | C (ledger `bot_sha256`) | **N** (agent branch tip; two sets on two commits) | **N** (merged agent branches) | P | **N** | C (tag) | 3, 7 |
| engine build equals what ships | n/a | P (lab build recorded) | **N** (lab `rebase-20261130`, release ships `didle-line-20261203`) | **N** | **N** | **N** | C | 3 |
| budget clock | fake clock rule | P (virtual budget, wall cap can cut) | **N** (stopped by hand) | P | **N** (stopped by hand) | **N** (6 wall minutes) | wall (correct there) | 6 |
| host load and speed-up ratio | n/a | P (load recorded) | P (50 percent idle, 3 slots) | P (load 7 to 17) | P (4x to 25x) | P | P | 6 |
| who judges | test | runner | **N** (the agent, from logs; runner said BLOCKED or nothing) | runner + report tool | **N** (agent) | **N** (agent) | agent | 3 |
| assert can fail | P | **N** for 103 of 337 rows (log lines only) | n/a (never evaluated) | P | n/a | n/a | P | 9 |

How the row counts were made (V): a script over `tools/provingground/scenarios/*.json` at this commit: 340 rows, seeds per row 1: 165, 2: 139, 3: 31; 1,240 asserts of which 598 are `log_line` and 242 `no_writes`; 103 of 337 rows with asserts have only `log_line` and `no_writes`; 13 rows assert only the absence of a log line.

## B. Top 15 findings, ranked by how far they can mislead a decision

**1. Shipped readiness numbers and the Sorceress default table were decided on CHEATED arena results. Blocker for trusting the gates.**
V: `docs/process/boss-arena.md:11` "Every arena run is CHEATED/IMPOSSIBLE-setup and MECHANICS ONLY ... never balance, pace or tuning evidence". V: `internal/plandata/actgates.json:25` sets `requiresRetreat` and `noRetreatLevel 21` from "bossarena-sweep ... 5 of 5 ... CHEATED arena kit, mechanics only", and `:26` sets the Sorceress gate to 18 from "clean kills 3 of 3 at clvl 18 ... CHEATED arena kit". The tag admits the label and uses the number anyway. The default build swap to Fire Ball rests on "11 of 12 seed-cells against 3 of 12" (`docs/probes/sorceress-atk-arena-2026-12-03.md:23`). The standing rule that a strategy change needs a paired A/B of at least 8 seeds (`docs/backlog-howto.md:108`) was not applied: each cell has 3 independent seeds.
What is actually sound (S): the arena A/B is the best-controlled comparison in the repo (same kit, same seeds, one factor). The direction "Fire Ball beats the cold table against Andariel" and "retreat helps the Paladin" is believable. The absolute level (18, 15, 21) is not: a played hero at clvl 18 does not have T10 gear with 20 strength, a full belt, a living merc at her level and a cleared level.
Control: split the evidence class in two. Change: in `boss-arena.md` and `labels-and-claims.md` add "ARENA results may choose between two arms of the same cell (direction only, at least 8 independent seeds). They never set a number in `actgates.json`, `boss_levels.go` or a tier." Add `internal/plandata/actgates.json` to `governed_files` of `tools/ci/knobbudget-baseline.json` (V `docs/process/threshold-governance.md:18`: only admission and povertyfarm are governed) and make `knobbudget.py` refuse an `evidence_ref` whose doc header says CHEATED. Re-derive the two gate rows from kitted staged-tier runs at the gate level (finding 2).

**2. The Paladin "PASS" tests a hero no player has at that gate. High.**
V `docs/probes/andariel-heldout-paladin-2026-12-03.md:15,25`: clone `pal-canary-clvl20` (a copy of the canary hero), clvl 20, T18 kit, four quests pre-done, gold 294,578, kill 73 to 95 s of wall time after the start. The gate it certifies is clvl 15, or 14 with a merc (`actgates.json`). The earned Paladin on the same day had 3,231 gold at clvl 20 (`earned-paladin-andariel-accel-2026-12-03.md:26`). So level (+5 over the gate), kit (T18, which the tool refuses below clvl 18), and purse (90 times the earned one, which buys every potion and merc revive) all sit far on the easy side, and merc state is not recorded at all. All three seeds use the same clone, so the check has 3 maps and 1 hero.
Control: the staged-tier runner must enter the boss segment at the gate's own level with the tier for that level and a purse the leveling curve predicts. Change: `data/gearTiers/<class>.json` gains per tier `entry: {clvl, gold_max, merc: on|off, potions}`; the runner writes gold down to `gold_max` as part of the tier (ledgered, inside the SETUP-EQUIPPED label by definition) and BLOCKS when the clone's level is above `entry.clvl`. Claim wording gains the level: "kills Andariel at clvl 15 wearing the fixed T10 kit".

**3. Official verdicts are judged by hand, from rows and code that are not in the repo, on an engine that does not ship. High.**
V paladin doc `:15` "Scratch row ... repo rows unchanged", `:16` "branch `agent/pallheld` = tip of `agent/andyfix2` ... not on origin/main yet", `:30` "I stopped them ... no `results.json`"; recert doc `:15` other commit (origin/main 7adaaf04d), `:26` "`d2splits compare` was NOT run". V: `grep -rl "pallheld\|recert-t18\|sorcheld" tools/provingground/scenarios` finds nothing. V `docs/releases/0.1.4.md:3`: the release ships fork tag `didle-line-20261203` (cbd04ef7bb9b); every Andariel record names lab build `rebase-20261130-d7e6d776`. The `boss_killed` assert exists (4 uses) and was never evaluated in an official run; where the runner did speak it said BLOCKED (`andariel-heldout-sorceress-2026-12-03.md:46`).
Control: a certification is a runner verdict on a committed row at a commit on main. Change: (a) commit `tools/provingground/scenarios/official.json` with the certification rows; `d2scenario` refuses `-dir` outside the repo when the row id starts with `official.`; (b) add `budget.stop_on: boss_killed` so the run ends itself and writes GREEN or RED; (c) `data/seeds/check.py` requires on every non-pending result: `bot_commit` reachable from main, `bot_sha256`, `d2d_sha256`, `kit_sha256`, `clone_sha256`, `row_sha256`, `results_json` path, and status from the runner; (d) certify on the engine build that ships, or state the difference in the claim.

**4. Clone prior state is not part of the recipe. High (it burned the Sorceress seeds).**
V `andariel-heldout-sorceress-2026-12-03.md:49`: "The clone had already killed Andariel ... the held-out boss was never alive as a quest boss". Also V `:50`: seed 101 logged `gate_torso` 16 times, "the hero lost or sold the Greyform (U which)". The gate probes before the official start used a different clone (clvl 20, seed 330) than the official one (clvl 21), so the dry run did not cover the final recipe.
Control: target-reachable preflight. Change: `cmd/d2scenario` exec-one: for every `boss_killed` or `quest_bits` assert, read the quest word of the staged hero before `runstart`; if the target is already met, exit BLOCKED "target already done in the clone" and do not mark the seed spent. Corpus `set.json` gains `quest_words`, `clvl`, `gold`, `stats`, `merc`, `waypoints`, `source_run`, and the rule "a clone for boss X is saved before X's area is entered". One mandatory dry run of the exact official row on an exploratory seed, by the runner, before any held-out seed.

**5. The 2-of-3 rule cannot tell a coin flip from a solid build, and it was re-rolled. High.**
Numbers in section E: a build that kills the boss half the time passes 2-of-3 in 50 percent of checks, and passes for both classes 25 percent of the time. The Paladin was run on 101 to 103, then on 104 to 106 after a fix (`data/seeds/heldout.json`, `paladin_recert`); with a second set allowed, a 50 percent build passes at least once 75 percent of the time. The observed 4 kills in 6 has a 95 percent interval of 22 to 96 percent. The nav sweep shows what was hidden: 3 of 36 seeds failed at the first budget and 9 of 12 baseline seeds logged the defect (`nav-sweep-2-2026-12-04.md:20,22`).
Control and change: section E (10 fresh seeds, at least 8 kills, one attempt per code version).

**6. Budgets and several decisions run on the wall clock while the game runs 4 to 25 times faster depending on load. High.**
V: acceleration 4x to 20x within one run (`earned-paladin-andariel-accel-2026-12-03.md:6`), 17 to 25x (`andariel-setup-equipped-2026-12-03.md:11`). V `nav-sweep-2-2026-12-04.md:18,20`: budget "6 wall minutes each ... `-parallel 3`"; three seeds failed at 6 and killed at 10. V: quests parked after "3 tries" inside 0.3 s and 2 s of wall time (`andariel-setup-equipped:46`, heldout paladin section 4). V `docs/d2d-determinism.md:105`: neighbour levels are built on a wall-time thread pool, so the tick at which an exit appears depends on host speed; the fork request to fix it is open. V `docs/process/proving-ground.md:34`: `log_line` windows are a linear map of the wall span, "a coarse bound". V: the official Sorceress runs ended at the 240 minute wall cap as BLOCKED. S: any try counter, cooldown (`bot.noExitCoolSec`) or settle wait that is short in virtual time behaves differently at 25x under load than at 1x for a player.
Control: virtual time is the only budget; wall time is a safety net whose firing voids the run. Change: `budget.wall_min` cut gives status `VOID-INFRA` (rerun the same seed, same code; not a fail, not dropped); sweeps state budgets in virtual minutes; every result records `accel_ratio` and load, and an official batch refuses to start above a load limit and runs `-parallel 1`; the lockstep `poll_levels` fork change becomes a precondition of certification; one real-time (1x) run per class on a spent seed is compared with its accelerated twin before the first release claim.

**7. Arms of a comparison differ in more than the factor. High.**
V `sorceress-strength-2026-12-03.md:25`: the energy arm is "other bot commits, so U for the effect", and seed 11 has no control arm. V `nav-sweep-2-2026-12-04.md:18,23`: the "before" arm was run only on the 12 seeds where the new rule fired (selected by the outcome), "Full set before: not measured". V `bossarena-sweep-2026-12-03.md:7`: the bot was a private merge of three agent branches. V `docs/process/boss-arena.md:52`: the default Sorceress table changed between arena cells and the earned runs on seeds 401 to 403.
Control: an A/B is one invocation. Change: `tools/ab/` (or `d2scenario pairs`) is the only accepted source for a doc line that says "better", "worse" or "fixed N of M"; it runs both arms interleaved on the same seeds in one job and prints both `bot_sha256` values, which must be equal unless the factor is the code, in which case the diff is one commit.

**8. The gate still depends on shop stock and on the bot keeping its kit. High (the owner's rule).**
V `andariel-heldout-sorceress:50`: `gate_potions: carry N ... of the 6` flapped for whole runs because the kit's 6 potions are drunk and the shop keeps the belt at 4 to 5. V `andariel-setup-equipped:6`: staging `clearinv` removed the antidotes and the kit gate parked the boss. V seed 101 lost its body armour. V `labels-and-claims.md:17`: a worn-set mismatch only changes the wording to "having started in the fixed kit"; it does not void the run.
Control: nothing the gate reads may be consumable or sellable during a kit run. Change: kit runs set a knob `test.kitLock` that excludes tier items from sale and drop; `worn_end_ok false` makes the run VOID; the act gate latches once met (hysteresis) or reads "can restock in town" instead of "carries now"; tier kits supply gate count plus a margin and say so in the tier data.

**9. A third of the rows assert only on the bot's own log, and several cannot fail. High.**
V counts in section A. V `proving-ground.md:53` still says "No log line is read" and that the trace is "never asserted", while 598 asserts are `log_line`. Rows that assert only an absent line pass when the code path never ran: `evid.stand-ok.control`, `rc.stand-ok.fallen`, `rc.missile.lightning`, `firewall`, `hydra`, `council`, `vampire`, `rc.checkpoint.cast`, `town.plan.sell-keeps-need` and four stepgrounds rows. V `proving-ground.md` section 14: "the eval must-fail arm" is listed as not done.
Control: every row proves once that it can go RED. Change: `d2scenario validate` refuses a row whose asserts are all `max: 0` unless it also carries an `exercised` assert (a positive line or state proving the case occurred); add `d2scenario mustfail` (run each assert against a recorded opposite state) to the smoke tier; the coverage report lists rows with no state assert and the status page shows that count.

**10. There is no seed register, and the tuning seeds are also the regression seeds. Medium.**
V: 11, 12 and 13 are the matrix of the nightly Andariel rows and of every tuning probe. V `data/seeds/heldout.json`: `seeds` still lists 101 to 103 although the file's own notes call them retired for the Paladin and spent for the Sorceress; `check.py` knows no "spent" state and no build. The Sorceress row records "0 of 3" for a check that measured nothing, which reads as a failed gate.
Change: `data/seeds/register.json`: ranges with a purpose (exploratory 1 to 99 and 200 to 999, held-out 1000 upward, drawn in order), per seed and build a state `fresh | spent(<record>) | void(<reason>)`; `check.py` fails when a record cites a seed that was not fresh at its commit. Mark the Sorceress 101 to 103 entry `void`, not `0 of 3`.

**11. Replays are counted as samples. Medium.**
V `bossarena-sweep-2026-12-03.md:25`: "seed 11 is ONE sample per cell, not three", yet the pooled figures "19 of 20", "5 of 5", "4 of 5" are the ones copied into `actgates.json:25` and `act1-leveling-curve-2026-12-04.md` section 5. Change: under lockstep `-repeat N` on one seed is a determinism check, and `bossarena report` prints independent n only.

**12. The label doc and the release rule disagree, and the label is stretching. Medium.**
V `labels-and-claims.md:20`: "A SETUP-EQUIPPED result never speaks for a release." V `heldout.json` and `decisions.md:171` treat the kit-solid 2 of 3 as the first official result of the release rule (S: the owner's decision of 2026-12-03 that kit-solid counts is not written in the repo, U). V the Sorceress check added a stat write and a kit edit to the label in the same card that ran the check (`andariel-heldout-sorceress:22-26`). V the same doc counts three Andariel deaths as `combat kill` lines that "do not count" (`:54`): "boss killed" has two meanings. Change: one sentence in `labels-and-claims.md` section 2 for what kit-solid may claim in a release; "boss kill" defined as the quest boss run ending `killed=true` with the quest word changing; kit and label definitions frozen (by hash) before a certification card starts.

**13. "Default" is not a recorded value. Medium.**
V `boss-arena.md:52` and `sorceress-atk-arena:5`: runs that say "default table" mean different tables before and after 2026-12-04. V `data/gearTiers/*.json` carry a schema version but no revision; Sorceress T18 is rev 3 while T10, T24 and T30 are rev 1 (`andariel-heldout-sorceress:24`). Change: every result and every claim names the resolved build table and the kit by name and sha256; the word "default" is not accepted in a record.

**14. The harness changes the thing measured, and nobody runs a null test first. Medium.**
V: `D2SCEN_STOP_AFTER_SPLIT=andariel` ended three official seeds at game minute 1 because the split fires on a quest-word change (`andariel-heldout-sorceress:31`); a read verb counted as a write made three runs RED (`sorceress-strength:27`); split times read from snapshots are "+-20 min" (`earned-paladin:12`); arena `full_life` and `clear_spare` make the fight a duel; `boss run elapsed` is "U that it is the virtual clock" and hits taken count every attacker (`boss-arena.md:21`). Change: each official batch starts with the same row on one exploratory seed judged by the runner (finding 4); each metric column in a report carries its clock and resolution; a split fires only on the done bit, not on any word change.

**15. Older gates show the same three habits: enable before the criterion, re-run until green, move the line after the data. Medium (history, but the knobs are still on).** Second-reader sweep, lines spot-checked by me (V).
- Knobs on without a test that can see them: `docs/probes/dark-queue-final-2026-11-27.md:13` kept `combat.standOK`, `combat.missileDodge`, `bot.checkpointEnable` and three more on because "They have no drill (U), the clean window is the evidence" (45 minutes without a hard breach). Later: standOK "did not arise in 12 runs; knob on and off are identical", checkpointEnable "cancelled before the click in 9 of 9 runs" (`darklaunch-ready-combat-2026-12-03.md:13,14`). `town.plan` stage 2 is "FAIL on its own criterion" (`darklaunch-ready-town-quests-vault-2026-12-03.md:10`) while `data/darklaunch/town.plan.json` says enabled since 2026-11-27. Arbiter mask 255 "is byte-identical to m15" and the 8 rows' "only assert is no_writes" (`darklaunch-ready-arbiter-2026-12-03.md` sections 1 and 4). `boss.retreat` ships on for the Paladin (`docs/releases/0.1.4.md:36`) although no earned run ever exercised it (`andariel-earned-retreat-2026-12-03.md:3`).
- Criteria written after the run: "The thresholds above are this card's reading ... the owner may set another" (`darklaunch-ready-combat:43`); the darklaunch rows say only "Live drill".
- Re-run until green: Gate 1 took 18 attempts and passed "except the kill injection (criteria 6/7 not exercised)" (`docs/g1-log.md:134`); the Gate 2 waves read NOT PASSED until a 3-seed "PASSED (indicative ... a real claim needs 5)" (`docs/soaks/gate2-multiseed-20261107-1811-g2h.md:1`) on seeds already used for diagnosis, while the only five-seed run is "3 of 5" (`docs/research/g2g-five-seed.md:35`).
- Tuning seeds as test seeds: "Both changes were chosen after looking at 3 to 5 of these same eight seeds" (`survival-ab-8seed-rerun-2026-11-16.md:24`); later holdout rounds reuse seeds of earlier rounds after fixes (S, second reader; rounds 2 to 4 not re-read by me).
- Packaged soaks: one run per OS, Windows 5 h 18 min in pieces against the 8 hour rule (`bundle-windows-soak-0.1.4-2026-12-03.md:3`), host load not recorded, and the engine restarts every 5 to 15 minutes so a leak cannot be seen (S, second reader). The release note says so honestly.
Control: a knob is enabled only by a row that was seen RED with the knob off. Change: `data/darklaunch/*.json` gains `criterion_metric`, `criterion_threshold`, `criterion_written` (date before the evidence run) and `exercised_by` (row id); `tools/ci/check.sh` fails `status: enabled` without them. Gate records list every attempt of that gate, not the passing one. The soak contract states the unit (continuous wall hours of one process, restarts counted) and a soak short of it is recorded as "partial", which the release checklist treats as not met.

### Coordinator habits (S, from the records above)
- A stall was read as a result three times (earned runs, the first kit run, the Sorceress check) before the recipe had been dry-run. Rule: a run that never reaches the measured event is VOID, and the fix is to the recipe.
- The agent that tunes on seed 13 also runs the official seeds from its own branch (pallheld is the tip of andyfix2). Rule: certification is run by a mechanical agent from a frozen recipe on main, not by the fixer.
- Briefs do not control variables: `docs/agents/brief-template.md` has no line for seed, label, commit, engine build or budget (V). Section C adds one.
- Runs are stopped "once the outcome was read". Every hand stop removes the runner's verdict and the provenance line.

## C. Variable control checklist (proposed card field `controls:` and `docs/process/variable-control.md`)

A test, probe or gate card is not started until each line has a value or the word "free" with a reason.

1. **Claim**: the one sentence the result may support, and the label it needs.
2. **Measured event**: what must happen for the run to count (boss run ends, quest word changes); a run without it is VOID, not a fail.
3. **Hero entry state**: class, build table (name + sha), clvl, stats, gold, merc, quests done, waypoints; source (fresh, clone sha, setup).
4. **Gear and supply**: tier + kit sha; nothing the gate reads comes from drops, shop stock, quest rewards or the bot equipping.
5. **Seeds**: which, from which register range, state fresh; independent n per arm (replays count once).
6. **Code and engine**: bot commit on main + `bot_sha256`, d2d build + sha, game data version; equal across arms except the named factor.
7. **Clock and host**: budget in virtual minutes, wall cap as VOID only, parallelism, load limit, speed-up recorded.
8. **Judge**: runner verdict from a committed row; stop condition built into the row; no hand stop.
9. **Can fail**: the assert was seen RED once (must-fail arm or a known-bad commit).
10. **Decision rule written before the run**: pass threshold, what a fail changes, what happens to the seeds afterwards.

Brief template: add line 9b "Controls: `controls:` of the task filled (docs/process/variable-control.md)". `tools/backlog/check.py` fails a card of kind `probe`, `drill`, `model-check` or `d2d-measure` without the key.

## D. Docs and claims that need a banner or a retraction

| doc or data | action | why |
|---|---|---|
| `internal/plandata/actgates.json` tags `requiresRetreat`, `sorceress` | banner in the tag: "provisional, arena-derived, to be re-derived from staged-tier runs" | finding 1 |
| `docs/research/act1-leveling-curve-2026-12-04.md` section 5 | `> status:` line: the table mixes replays and seeds and is CHEATED; not a source for gate levels | findings 1, 11 |
| `docs/probes/andariel-heldout-paladin-2026-12-03.md`, `andariel-recert-paladin-2026-12-03.md` | banner: "hand-judged, clvl 20 clone with 294 k gold, agent-branch code, lab engine; supports only that the board and fight work from that state" | findings 2, 3 |
| `data/seeds/heldout.json` Sorceress result | change `0 of 3` to `void` | finding 10 |
| `docs/process/labels-and-claims.md:20` | resolve against the release rule | finding 12 |
| `docs/process/proving-ground.md:53` | correct "No log line is read" | finding 9 |
| `docs/probes/sorceress-strength-2026-12-03.md` | banner: no same-commit control arm; no conclusion on pace or deaths | finding 7 |
| `docs/probes/nav-sweep-2-2026-12-04.md` "36 of 36" | banner: wall-minute budget, rerun of failures only with a longer budget | finding 6 |
| `docs/probes/bossarena-sweep-2026-12-03.md` 4.1 pooled table | banner: use 4.2 only | finding 11 |
| `data/darklaunch/town.plan.json`, and the rows of standOK, missileDodge, checkpointEnable | note: enabled without a met criterion; review against the 2026-12-03 readiness reports | finding 15 |
| `docs/probes/dark-queue-final-2026-11-27.md` | banner: a clean window is not evidence for a knob whose case never arose | finding 15 |
| `docs/soaks/gate2-multiseed-20261107-1811-g2h.md` | banner: 3 diagnosed seeds; the five-seed result is 3 of 5 | finding 15 |

`docs/releases/0.1.4.md` needs no retraction: it says the act progress is not proven and that the Windows soak was 5.3 h (V `:40,43`).

## E. Statistical guidance

Probability that a build with true per-seed kill rate p passes (exact binomial, computed here):

| true p | 2 of 3 | 2 of 3 for both classes | 2 of 3 with one re-roll allowed | 3 of 3 | 8 of 10 | 9 of 10 | 17 of 20 |
|---|---|---|---|---|---|---|---|
| 0.30 | 0.22 | 0.05 | 0.39 | 0.03 | 0.00 | 0.00 | 0.00 |
| 0.50 | 0.50 | 0.25 | 0.75 | 0.13 | 0.05 | 0.01 | 0.00 |
| 0.70 | 0.78 | 0.62 | 0.95 | 0.34 | 0.38 | 0.15 | 0.11 |
| 0.80 | 0.90 | 0.80 | 0.99 | 0.51 | 0.68 | 0.38 | 0.41 |
| 0.90 | 0.97 | 0.95 | 1.00 | 0.73 | 0.93 | 0.74 | 0.87 |
| 0.95 | 0.99 | 0.99 | 1.00 | 0.86 | 0.99 | 0.91 | 0.98 |

- 2 of 3 is a smoke bar: it rejects only builds below about 30 percent. It cannot support the word "solid". 3 of 3 is no better: it fails a 90 percent build one time in four.
- 95 percent intervals (Clopper-Pearson): 2 of 3: 9 to 99 percent; 4 of 6: 22 to 96; 8 of 10: 44 to 97; 10 of 10: at least 69; 33 of 36: 78 to 98; 36 of 36: at least 90. To say "at least 90 percent" with no failure needs about 30 seeds (rule of three: 0 failures in n bounds the failure rate by 3/n).
- A/B: to see 60 against 80 percent with unpaired runs needs about 80 seeds per arm. Pair the arms on the same seeds and report the count of discordant seeds (a sign test): 8 seeds decide only when at least 7 discordant seeds point the same way, so 8 is a floor for large effects, not a general licence. Three seeds decide nothing; 11 of 12 against 3 of 12 looks strong only because 4 levels of the same 3 seeds were pooled.
- Cost makes this cheap (V): a staged kit run reaches the kill in under 2 wall minutes and the nav sweep ran 36 seeds at 6 wall minutes each, three at a time.

**Recommended pass rule for the first release** (per class, per act boss): 10 fresh held-out seeds drawn in order from the register, one runner-judged attempt each on one bot commit on main and the shipping engine build, virtual-minute budget, entry state per finding 2; **pass at 8 kills of 10 with zero deaths-then-quit and zero VOID left unresolved**. This accepts a 90 percent build 93 percent of the time and a coin-flip build 5 percent of the time. A fail spends the seeds; after a fix the next 10 are drawn; the record lists every set ever drawn for that claim, not only the passing one. Every failed seed gets a named cause before the next set.

## F. Five owner decisions

1. **Pass rule**: replace 2 of 3 by 8 of 10 fresh seeds for the first release (section E), or keep 2 of 3 and rename the result "smoke pass", never "solid".
2. **Arena evidence**: may arena (CHEATED) results choose between two arms (direction, 8 seeds), and must the two gate rows now in `actgates.json` be re-derived from staged-tier runs before the release? (finding 1)
3. **What the kit-solid claim certifies**: the hero at the gate's own level with the tier for that level and a capped purse (finding 2), or "any state the canary clone happens to have"; and whether kit-solid may speak for a release at all (`labels-and-claims.md:20`).
4. **Certification is separate from fixing**: official runs only from a committed `official.*` row at a commit on main, judged by the runner, launched by a mechanical agent; hand-judged results are exploratory by definition (finding 3).
5. **Engine and clock**: certify on the engine build that ships, with the lockstep `poll_levels` fork change as a precondition, and require one real-time twin run per class before a release claim (finding 6); or accept accelerated lab-engine evidence and say so in the claim.

## What was not checked (U)
The lab output directories on the worker host (every V above is the committed record, not the raw logs); `tools/ab/`; the unit test suite (no test was run); the private fork; whether `knobbudget.py` can read `actgates.json` as it stands.
