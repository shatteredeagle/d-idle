# Fable review gap table, 2026-12-22

> status: current, 2026-12-22. Card `fablegaps` (TASK-75367). Owner order 2026-12-22: every recommendation of the Fable reviews is implemented, none half done. Read-only apart from this table and the 14 cards filed in the same branch (TASK-75352 to 75364 and 75366). Tracker: TASK-75278 (fabletrack).

Tags: V = read in the file or command named, S = relayed from a card result or review text, U = not checked. Statuses: **merged** (on origin/main, V by `git log origin/main --grep "Merge agent/<branch>"` unless noted; "live pending" = the card result says "merged, not verified live"), **in flight** (branch exists, not merged), **Proposed** (card exists, work not done), **no card**, **NEW** (card filed in this branch, so now Proposed), **decision** (an owner or coordinator answer is missing), **ops repo** (private ops checkout, no card in this repo).

Limits (U): the five 2026-12-18 reviews and the project review were read by their ranked-findings headings and their "Proposed cards" lists; findings that no proposed card names are listed once per review as "lower findings", not one by one. R3 annex A and the 12 evidence files of the architecture review (E1 to E12) were not itemised: they feed R3, whose recommendations are rows below. E1 to E4 of the process review are evidence for R1 and carry no recommendations of their own.

Model column: H = Haiku, S = Sonnet, O = Opus singly, lab = lab lead reads, own = owner.

## 1. Architecture review R3 (docs/research/architecture-review-2026-12-20/R3-final.md)

| id | recommendation | card(s) | status on origin/main | evidence | blocked by | model |
|---|---|---|---|---|---|---|
| R3-1a | stall: merge `crowdtrip` breaker | 75242 | merged, live pending (Verify); live box: breaker behaviour with dead hero and empty tome | `git log --grep "agent/crowdtrip"` ef7de7441 | lab read | lab |
| R3-1b | stall: two goroutine dumps 30 s apart on a 1216 s episode | 75244 stalldump | Proposed; criterion 1 not fully met (second dump missed; top frames are on the card) | card result, V | next stall episode (lab) | H collects, lab reads |
| R3-1c | stall: fix the loop the dump names, rig test, zero `mode-no-exit` over 1216 s in 6 lightning arms | 75279 stallroot, 75338 stallroot2 merged; stallroot3 | merged (75279, 75338, live pending); stallroot3 in flight (branch agent/stallroot3, V `git branch`); live read of the gate not done, 3 route-guard stalls seen after age 2400 (S tracker) | card results | stallroot3 merge, then lab group | S, lab reads |
| R3-1d | stall: three journal invariants | 75245 stallinv | merged, live pending | `git log` 499088e2e | none (offline done) | S |
| R3-2 | `leavefall`: a leave that cannot run falls to the next rung | 75265 | merged, live pending; gate in 6.3 not read | card result | lab group, ONE card per group | lab |
| R3-3 | `threatobs`: portal guard estimate from observed damage | 75267 | merged, live pending; gate "refused casts per vh under 2" not read | card result | lab group | lab |
| R3-4 | `manatripgate`: SoloLeveling mana-trip rule, delete the 60 gold gate | 75268 | merged (3e86da90e), card still Proposed (status fix is the coordinator's), live pending | `git log`, card status V | coordinator closes card; lab group | lab |
| R3-5 | one drink-threshold source: offline golden first | 75269 linesgold; 75296/75297/75298 sldrink; 75336 goalpatch | merged (golden `testdata/drinksource.golden.txt`); the sldrink and goalpatch cards are merged per their results (S, statuses Proposed) | card results | none | S |
| R3-5b | rejuvenation line 40 vs 50 folded into the per-class drink row as a value | 75298 sldrink-rows (S that it covers it) | merged (S); the value itself U (not read) | not checked | none | H checks |
| R3-6 | `emitter` and `cause` on every potion, safety, trip and town-entry line | 75266 hero, 75246 bot, 75328 portal note, 75334 portalwire | merged, live pending | `git log` 281a4c504, 38e76c8eb | none | S |
| R3-7 | panel2: fixed-age pre-boss panel in one command | 75247 | merged (`rowmetrics.py --panel`); first use for a gate reading not done | card result | the first gate read | lab |
| R3-8a | lever freeze in force | 75254 lanedec-freeze | decided (owner 2026-12-20), text docs/research/lever-freeze-2026-12-20.md V; card status still Proposed | card result | coordinator closes card | H |
| R3-8b | census P1 (dead knobs) | 75270 hero, 75280 bot | merged (0 hero, 4 bot knobs deleted) | card results | none | S |
| R3-8c | census P2 (never-varying switches become code) | 75271, 75281, 75331, 75332, 75335 | merged (hero 8, bot 0 then 10 of 12, docs) | card results | none | S |
| R3-8d | census P3 (held-twice quantities) after linesgold | none before | **NEW** 75352 census3h (hero first), 75353 census3b (bot) | this branch | linesgold merged (V), offline work | S |
| R3-9 | `shadowout`: arbiter shadow out of the tick, CPU-frame proof read | 75248 | merged (ffc8c7c22), live pending; CPU frames gone is a live profile read, no card carries it | card result "CPU profile gain not measured" | lab profile read | lab (H collects) |
| R3-10a | `cfg3way` three-way knob table | 75249 | merged | card result | none | S |
| R3-10b | `cfg3waychk` CI check, wired into check.sh and the arm launcher | 75250, 75329 cfg3wire, 75330 cfg3arm | merged (75329 wired, 75330 launcher) | card results | none | S |
| R3-10c | `detpair` repo pair, commands-only compare | 75251 | merged (afcaddb0c), live pending (six runs on seed 23 identical not re-run) | card result | lab run | lab |
| R3-16 | `ctlsite`: resolve the journal call-site label once per pc | 75252 | Proposed, "planned, not done" (V) | card result | none: offline core work | S |
| R3-5.1x | pack buffer NOT approved, `cancelaudit` dropped | none by design | closed (4.3) | R3 text | none | none |
| R3-5.4 | lab budget: at most 4 slots for the plan, one behaviour card per lightning group | none | no card (lab lead's schedule) | R3 5.4 | lab schedule | lab |
| R3-5.5 | freeze rule 2: `bot.crowdTripBreakMin` becomes a constant or reverts 14 days after merge (2027-01-05) | none | **NEW** as an acceptance box of 75360 trigcheck (AC 4) | this branch | the date | S |
| R3-6.3a | four behaviour gates fixed before the arms | in R3 6.3 | fixed (V text); no card read against its gate yet (tracker box 12) | tracker | lab groups of R3-1c to R3-4 | lab |
| R3-6.3b | Paladin control: 4 arms on the tip, then 4 after every second behaviour card | none | no card; lab schedule | R3 6.3 | lab capacity | lab |
| R3-7a | Sorceress experiment (11 arms) | 75253 sorcexp, 75276 sxdec | closed unclear by the fixed rule (owner 2026-12-21) | card results V | done | none |
| R3-7b | A6 reference build decision after the arms read | none in repo | decision: owner answered 2026-12-22 "run both arms first" (S tracker); not recorded in a lanedec card or `docs/decisions.md` (V grep found none) | tracker text | the lab data (~/.cache/tick/sx-after-floor-*.txt exist, V) and a lanedec card | own, coordinator records |
| R3-7c | read-only probe of why lightning degrades at clvl 11 to 15 (4 saved logs) | none | no card; only if the owner keeps lightning (A6) | R3 7.2 | A6 | S |
| R3-A1 | census deletes only no-reader, never-varies, held-twice | 75259 | decided (owner 2026-12-20) | card | none | none |
| R3-A2 | neutral = identical commands | 75259 | decided | card | none | none |
| R3-A3 | drop the four arm baseline knobs from new arms (R: a) | `cfg3way` depends on it | decision: no answer found in decisions.md or a lanedec card (V grep) | grep | owner | own |
| R3-A4 | handicap profiles in or out of scope (R: decide later) | none | decision: open, recommended "later" | tracker box 15 | owner | own |
| R3-A5 | retire the arbiter shadow (R: a), ADR 0020 status line | 75248 | merged (so implicitly yes); the ADR 0020 status line is the coordinator's and not found (U) | card | coordinator writes ADR line | own/coordinator |
| R3-4.2a | one survival decider (S4) | none | postponed; trigger query = 75360 | R3 4.2 | trigger | O when it fires |
| R3-4.2b | the Frame (S2 first half) | none | postponed; trigger = 75360 | | | O |
| R3-4.2c | trip gateway (S3) | none | postponed; trigger "more than 15 percent of town entries carry no cause" is measurable now that 75246 merged | | | S |
| R3-4.2d | one admission (S6) | none | postponed | | | S |
| R3-4.2e | deep determinism pair | none | postponed; needs fork remote work | | fork lead | lab |
| R3-4.2f | coverage arms, knob-hit census, P4, P5 | none | postponed until A1 settles and P3 done | | 75352, 75353 | S |
| R3-4.2g | per-class tunable sheet (about 60 values) | none | postponed until P3 and drink card | | 75352 | S |
| R3-4.2h | farm gold when poor | none | postponed on the Sorceress experiment (unclear) | | | S |
| R3-4.2i | d2d process reuse, fewer savepoints | TASK-1598 to 1600 (S) | postponed | | lab arm pair | lab |
| R3-4.2x | every postponed trigger checked weekly, card filed the day it fires (tracker box 14) | none; `IMPLEMENTATION.md` does not exist | **NEW** 75360 trigcheck | this branch | none | S |

## 2. Process review R1 (~/.cache/tick/procreview/R1-process-review.md) and merge-queue-process-changes.md

Worker env on 2026-12-22 (V, `grep` of the worker settings file): `HYGIENE_CLOCK=1`, `MERGE_FOLD_DONE=0`, `AUTO_DONE_HYGIENE=0`, `MERGEQ_AUTODONE_ALLTICKED_VERIFY=1`, no gate fallback host; `events.jsonl` exists (V `ls`), so procq-ops is deployed with its two biggest features OFF.

| id | recommendation | card(s) | status | evidence | blocked by | model |
|---|---|---|---|---|---|---|
| P-1a | `MERGE_FOLD_DONE=1`: card flip rides in the merge commit | 75323 procq | ops repo merged and deployed, switch OFF (V env) | ops `31551dddf`; env V | policy of P-X1 (all-ticked play cards land Done with no live row), then one switch per step with 3 merges watched | own, S |
| P-1b | auto_done runs the hygiene delta before its push | 75323 | ops repo, deployed, switch OFF (`AUTO_DONE_HYGIENE=0`) | env V | same | S |
| P-1c | no committed Proposed to Queued moves | 75323 | ops repo merged (events and board read queue.jsonl) | card result S | none | none |
| P-2 | ratchet as hermetic delta against main, committed baseline in a warn-only workflow | 75321 prochyg | merged (72671c2c7), live pending; review blocker (merge-base) and scope fix merged (b86d6ac1be, V grep merge-base in hygiene.py) | V | 20 clean merges | S |
| P-2x | stopgap +2 ratchet headroom | none | moot after delta (U); no owner go needed | | | none |
| P-3 | lab stops at the decision read at game minute 600, one sentinel arm; group start checklist | none before | **NEW** 75354 stopread | this branch | lab lead answers "is read 1 the decision point" | S, lab |
| P-4a | `mergeq add` runs diff-scoped checks only | 75323 | ops repo merged (ownscheck now enforced at add) | card S | none | none |
| P-4b | check.sh runs self-tests only when the diff touches their inputs | 75321 | merged (checkscope.py, prefixes widened, V) | V | none | none |
| P-4c | preflight-local uses incremental gamecode and leakcheck | 75322 procpre | merged (e4e77fd36), live pending | card | none | none |
| P-5 | standing go for filed waves at night; stamp `started:` at launch | none | decision: owner popup never answered (S); `started:` stamp not found in `new_task.py` (V grep) | R1 | owner | own |
| P-6a | machine event log | 75323 | ops repo merged and writing (V file) | | none | none |
| P-6b | direct merge notices to lane leads, handoff generated from events | none | not done by design ("no messaging code", queue-changes doc V); coordinator still relays | | coordinator accepts or files an ops card | own |
| P-7 | card by construction: `new_task.py --worker`, `finish.py` | 75320 procard | merged (51e98e00e); used by this branch | V | none | none |
| P-8a | second gate host (`MERGEQ_GATE_FALLBACK`) | 75323 (code) | decision: owner names the host; unset today (V env) | env | owner | own |
| P-8b | merge lock carries its owner pid, self-clears; age cap and needs-you line for an unjudgeable lock | 75323; 75326 lockcap | lock self-clear merged in ops; 75326 is a design note and patch spec, "not applied" in the ops repo (S card result) | | an ops worktree worker to apply `mergeq.py` patch | S |
| P-9 | sentinel cross-package tests in preflight-local | 75322 | merged | | none | none |
| P-10 | leakcheck false positives: phrase entries, retry on corrupt cache | 75322 | merged (retry, safety proof test; no new phrases found) | card result | none | none |
| P-M | re-measure E1 and E4 on days 8 to 14; answer R1 section 5 unknowns | none | **NEW** 75366 procmeasure (due 2026-12-29) | this branch | the week to pass | H collects, S |
| P-U | R1 unknowns: preflight attempts logged, per-gate seconds, batch outcomes, quiet ticks | partly 75323 events | `queued/merged/failed/red/cleared/fallback` events exist; per-gate seconds and quiet ticks not (U) | | 75366 reads | S |
| P-O | one Opus merge-risk read before the workflow move is switched | 75321 reviewed (REVIEW-prochyg) | done for prochyg | | none | O singly |

### 2a. Merge-risk reviews (REVIEW-prochyg, REVIEW-procq, REVIEW-procq-2)

| id | finding | card(s) | status | evidence | blocked by | model |
|---|---|---|---|---|---|---|
| PH-1 | BLOCKER: delta base must be the merge-base | 75321 | merged fix (b86d6ac1be) | V | none | none |
| PH-2 | SHOULD: checkscope misses self-test inputs outside tools/ | 75321 | merged fix (prefixes include data/heroes, internal/plandata, lanes/) V | | none | none |
| PH-3 | SHOULD: baseline workflow skips clock metrics; auto commits bypass the delta; red warn-only workflow needs a needs-you line or the doc claim dropped | 75321 (i), 75323 (ii) | (i) merged (V `CLOCK_METRICS`); (ii) ops, switch OFF; (iii) no card: needs-you wiring in `mergeq.py` not found | grep | ops worker | S |
| PH-4 | SHOULD: export `HYGIENE_CLOCK=1` explicitly | env only | set in the worker env (V); not in merge.sh (U) | | none | none |
| PH-5 to 7 | NITs: fallback print, stale runbook prose, tree cache | 75327 agentsptr (runbook line) | runbook line merged (S); nits 5 and 7 no card (cosmetic) | | none | H |
| PQ-1 | BLOCKER: fold refuses all-ticked Verify cards | procq-2 | fixed by the new closing rule (all-ticked goes Done) | REVIEW-procq-2 | policy P-X1 | own |
| PQ-2 | BLOCKER: auto_done `--json` parse | procq-2 | fixed (parser gone) | | none | none |
| PQ-3 to 5 | two lock clearers race, pid dead is not group dead, namespace | procq-2 | fixed (flock, pgid, ns) per REVIEW-procq-2 | | none | none |
| PQ-6 | add-time ownscheck is new enforcement | procq-2 | fixed (switch `MERGEQ_ADD_OWNSCHECK`, doc line) | | none | none |
| PQ-7 | merging procq-ops IS the deploy; env first | deploy | done: env present (V) | | none | none |
| PQ-8, 9 | events no rotation; other checks | none | LOW; no card | | | H |
| PX-1 | HIGH policy: all-ticked "merged, not verified live" play cards close Done with no live-check row (279 in a week, 63 under play packages) | 75325 livepolicy | Proposed, "not started"; owner decision 2026-12-21 recorded in its lane_note (play-change merged cards stay Verify with a live-checks row); policy doc and `auto_done.py` change not written | card result V | an ops worker plus a policy doc | S |
| PX-2 | rollback switches are not independent; document it | queue-changes doc | not found in the doc (V grep "independent" empty); the env file today uses the safe combination | | docs worker | H |
| PX-3 | new card rule live under the old worker | deploy | moot (env set first, V) | | | none |
| PX-4 | unjudgeable lock: 2 h age cap and needs-you line | 75326 lockcap | spec only (see P-8b) | | ops worker | S |
| PX-5, 6 | guard failure message; sync raising a clock metric | none | LOW; no card | | | H |
| PX-8 | turn features on one at a time with 3 merges watched | deploy checklist step 8 | not started: `MERGE_FOLD_DONE`, `AUTO_DONE_HYGIENE` still 0 | env V | PX-1 | own, coordinator |

## 3. The five 2026-12-18 Fable reviews (docs/probes/fable-review-*.md, "Proposed cards" lists)

| id | recommendation | card(s) | status | evidence | blocked by | model |
|---|---|---|---|---|---|---|
| L-A | fblab A: compress journals and bot logs after the judge | 75062 andyzst | Done | card status V | none | none |
| L-B | fblab B: stall watchdog cannot miss a pace line | 75061 stallwin | Done | V | none | none |
| L-C | fblab C: lean command journal, core half and lab half | none | **NEW** 75363 jnllean (core half, live box for the pair); the lab half (`cmd/d2scenario`) waits on it | this branch | 75363 | S |
| L-D | fblab D: remove per-run slot folders | 75078 slotclean | Done | V | none | none |
| L-E | fblab E: measure the slot knee, fix the cost table | none | no card; needs one night run of 2, 4, 6, 8 slots | | lab night window | lab |
| L-low | fblab lower findings (retention, nav.trace left on) | none | not proposed by the reviewer | | | none |
| B-P1 | fbloops P1 CPU per game hour on the pace line | 75053 pacecpu | Done | V | none | none |
| B-P2 | fbloops P2 one re-plan per level on the board path | 75052 replanboard | merged (dad648a4c), live pending (Verify) | V | lab read | lab |
| B-P3 | fbloops P3 GC settings of a slot, measured | 75055 slotgc; 75043, 75079 | slotgc Proposed; gc knob (75043) and default 200 (75079) Done | V | a lab A/B run | lab |
| B-P4a | fbloops P4a sell count once per snapshot | 75054 sellonce | Done | V | none | none |
| B-P4c | fbloops P4c do not diff a snapshot against itself (low) | none | **NEW** 75364 observeonce | this branch | none | S |
| P-1 | fbpipe 1 gcfacts | 75058 | Done | V | none | none |
| P-2 | fbpipe 2 memprofrate | 75059 | Done | V | none | none |
| P-3 | fbpipe 3 readlean | 75060, 75071 readlean2 | readlean merged (895786fb8) but its card is still In Progress; readlean2 Done | V | coordinator fixes status | H |
| P-4 | fbpipe 4 itemsmemo | none | no card by design: "only if the re-profile still shows the line"; the re-profile 75045 d2botreprof is Proposed | R-pipe order text | 75045 (lab re-profile) | S after |
| P-5 | fbpipe 5 mercread | none | same as P-4 | | 75045 | S after |
| P-6 | fbpipe 6 sellonce | 75054 | Done | | none | none |
| P-7 | fbpipe 7 friendshare | 75037 d2botgc2, 75044 d2botgc3 | Done (per-snapshot friendlies) | V | none | none |
| S-0 | fbsafety safereplay | 75056 | Done | V | none | none |
| S-1 | fbsafety leavetime (leave on time left) | 75096 | merged (151170fc8), live pending (Verify) | V | lab read | lab |
| S-2 | fbsafety guardone | 75087 | Done | V | none | none |
| S-3 | fbsafety nopotion | 75057 | Done | V | none | none |
| S-4 | fbsafety potionrate (drink only when the potion covers the loss) | none | no card. Overlaps R3-5 (one drink source) and the sldrink cards; R3 postponed "one survival decider". decision: still wanted? | | owner or coordinator | own |
| S-5 | fbsafety softleave | 75065, 75077, owner card 75066 | Done | V | none | none |
| S-6 | fbsafety safetybands (move literals to data, wire BandedTuning) | none | no card. decision: freeze rule 3 says SoloLeveling values go to profile data; the card is allowed but not filed; same question as S-4 | | owner | own |
| S-low | fbsafety "what to measure next" | 75056 | partly (replay done) | | | none |
| R-1 | fbrecover corpsebook | 75063 | Done | V | none | none |
| R-2 | fbrecover corpseorder | 75075 | Done | V | none | none |
| R-3 | fbrecover guardexitloop | 75064 | Done | V | none | none |
| R-4 | fbrecover corpseolder | 75076 | Done | V | none | none |
| R-5 | fbrecover deathholdfarm (decision first) | 75067, owner card 75068 | merged, live pending (Verify); decision Done | V | lab read | lab |
| R-low | fbrecover lower findings (section 5) | none | not proposed as cards; U whether any is covered by 75069 nestedclear, 75070 kitbuy-gold | | | none |

## 4. Project review 2026-12-18 (docs/probes/project-review-2026-12-18.md, card 75027)

| id | recommendation | card(s) | status | evidence | blocked by | model |
|---|---|---|---|---|---|---|
| PR-1 | `racebusy`: go-race refused by a busy gate host is a hold, not a failure | none in this repo | ops repo merged (`racebusy` commits 7da8c513a, edbc5476b, V `git log`) | ops log | none | none |
| PR-2 | `gatelogs`: keep failure text of every failed attempt | none | ops repo merged (323d7eeea) | V | none | none |
| PR-3 | `stdmissing`: classify "is not in std" as environment | 75033 | Proposed | V | an ops-lane worker | S |
| PR-4 | `apparm`: one report-only Andariel arm with the app preset | none | no card; needs a scripted player and lab slots (not offline work) | | lab capacity, card 5 of this table (runswitch Done) | lab |
| PR-5 | `runswitch`: D2BOT_RUN play choices become named knobs | 75038 | Done | V | none | none |
| PR-6 | `verifiedwords`: one shared closing classifier | none in this repo | ops repo merged (6127322c1) | V | none | none |
| PR-6b | fix the nine contradicted evidence lines; label the 263 merged-not-verified play cards | none | **NEW** 75362 evfix (V the three sampled lines still say "verified live") | this branch | none | H |
| PR-7 | `dldate`: past review_by is a WARN per branch, FAIL in a daily job | none | **NEW** 75355 dldate (the two rows themselves were retired by 75260 and extended by 75046, so the 12-24 date is moot) | this branch | none | S |
| PR-8 | `cfgpin`: pins bumped, hygiene line compares them | 75080, 75081, 75086 | Done | V | none | none |
| PR-9a | `litwide`: extend the literal ratchet to bot, town, loot, merc, resource | none | **NEW** 75356 litwide | this branch | none | S |
| PR-9b | five silent Sorceress defaults become errors | none | **NEW** 75357 (bot), 75358 (lab), 75359 (ship); V the leveler and effcfg defaults still exist | this branch | none | S |
| PR-10 | `wallclock`: nine wall-clock ceilings in tests | 75039 | Done | V | none | none |
| PR-11 | `retryany`: no any-test retry in changed packages, entries expire | none in this repo | ops repo merged (b9512ea78) | V | none | none |
| PR-12 | `planmerged`: plan.py MERGED, OPEN BOXES stops listing box-less cards | none | **NEW** 75361 planmerged | this branch | none | S |
| PR-G1 | Q1-2: say "bot-equipped, measured-run paths" in the G1 title and labels doc | none | not done: release/gates.json G1 title says "shipping engine" (V grep) | | owner (G1 wording is a gate) | own |
| PR-low | Q3-5 gate passes for the wrong reason (G6, G8 marker null, silent skips), Q3-6, Q3-7 load, Q2-6 dark rows without marker, Q2-7 | none | no card proposed by the reviewer (U whether later cards cover them) | | | none |

## 5. ScenarioRunner second review (docs/probes/sr-fable-review-2026-12-20.md, card 75175)

| id | recommendation | card(s) | status | evidence | blocked by | model |
|---|---|---|---|---|---|---|
| SR-1 | rewrite the issue draft to the smallest honest claim (F1 to F4, F10, section 4 and 5) | 75176 srclaims | Done (draft text only; nothing posted) | V | none | none |
| SR-2 | F4: text already public (two merged upstream PRs) says more than the hash covers | none | decision: correcting a public PR body needs the user's go (AGENTS.md) | | owner | own |
| SR-3 | F5: stretched T6 green on a commit, with a second seed and a death | 75177 t6stretch5 | merged; result "RED only at the run end" (shutdown poll count at frozen tick 7263, cause S); no stretched run is green on any commit | card result V | a fork fix (fork work, pushed the same day) and a rerun; no card in this repo | lab |
| SR-4 | F6 to F9: four stale comments, state mask, five levels, scenario activity | none | no card; fork or record edits (U which) | | fork lead | S |
| SR-5 | cheap steps: rerun P1a on today's upstream main, paste the not-covered list | none | no card; part of the issue-post decision | | owner decides whether the issue is posted at all | own |

## 6. Counts

V by a keyword script over the status column of the 133 rows above (rows with two statuses are counted under "mixed"):

| status | rows |
|---|---|
| merged, Done, closed or decided: nothing left | 61 |
| merged, live read pending (lab) | 13 |
| mixed (part merged, part open) | 16 |
| no card: blocked on a lab run, a trigger, a fork fix or "not proposed" | 18 |
| Proposed (card exists, work not done) | 4 |
| in flight (branch) | 1 (stallroot3) |
| NEW card filed in this branch | 12 rows, 14 cards (75352 to 75364, 75366) |
| owner or coordinator decision missing | 8 rows, 11 questions below |

## 7. Owner questions (one list, each answerable in a popup)

1. A3: drop the four baseline knobs (`bot.castGuardMode`, `route.brokeWaiveMin`, `bot.deathPauseResumeMin`, `quests.autoRetryNoCap`) from new arms? R3 recommends yes. No answer recorded.
2. A4: handicap profiles in scope, out, or later? R3 recommends later.
3. A5: confirm the arbiter shadow is retired and who writes the ADR 0020 status line (shadowout is merged).
4. A6: record the 2026-12-22 answer ("run both arms first") in a lanedec card, and decide after the lab data.
5. P-X1 (`livepolicy` 75325): confirm all-ticked play-change cards stay Verify with a live-checks row, so `MERGE_FOLD_DONE=1` and `AUTO_DONE_HYGIENE=1` can be switched on one at a time.
6. R1-5: standing go for filed waves at night (R1 recommendation 5)?
7. R1-8a: name the second gate host (`MERGEQ_GATE_FALLBACK`), or leave the single host.
8. R1-6b: accept that merge notices stay a coordinator relay (no messaging code)?
9. `potionrate` and `safetybands` (fbsafety): file them, or close them as covered by the drink-source and sldrink cards and the postponed survival decider?
10. PR-G1: reword the G1 gate title to "bot-equipped, measured-run paths"?
11. SR-2 and SR-5: is the ScenarioRunner issue still to be posted, and may the two public PR bodies be corrected?
