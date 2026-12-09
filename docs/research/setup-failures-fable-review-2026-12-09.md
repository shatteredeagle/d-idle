# Setup-caused run failures: register, causes and what to change (Fable review, 2026-12-09)

> status: current (card setupfail, TASK-25738). Read-only review: nothing was run on the lab, no Go changed. Author: Claude (Fable), reviewer agent setupfail-review. Consumer: the coordinator and the three cards in section 6.
> Trigger: the owner on 2026-12-09: runs "keep failing due to simple reasons (missing flags, bad/no loadouts, performance, etc...) ... failing due to poor setup is inexcusable".
> Tags: **V** = I read it in the named file, log or command output today; **S** = taken from another doc or from the sweep agent's read (quote and path given, not re-read by me unless marked V); **U** = unverified or my estimate. Opinion is marked "Opinion". Times are EST. "Recent" = 2026-12-06 to 12-09, "older" = before that.

## 0. Summary

1. The register has 77 setup-caused failures: 31 recent (V, section 1) and 46 older (S, section 2). By class: harness or tooling 23, host capacity or time limits 18, process gap 14, flag or knob 8, loadout or kit 8, assumption 4, test flake 2 (count of the rows below, V for the count, the class is my judgment).
2. By cost the order is different. The flag and knob class is small in count but owns the worst recent losses: three 8 h bundle soaks in 27 hours (12-08 00:14 to 12-09 02:56) that could not show progression, on top of three 8 h soaks on 12-03 that showed the same symptom and passed (V, rows R04 to R08). The time-limit class owns the largest fully lost compute: 24.0 run-hours in one afternoon (V, R01), two days after the same lesson was written on a card (V, R03).
3. Lost run time with both ends recorded: 29.8 run-hours fully void in the recent window (V: R01 24.0, R03 2.0, R12 1.9, R14 0.4, R15 1.5) plus about 17.5 h in older records (S: O01, O02, O13, O15, O17), plus 48 soak-hours that proved plumbing only (V, R04 to R06 and R08). Everything else has no recorded cost (U). The real cost is higher: most rows record none.
4. Five root causes explain almost all rows (section 3): no resolved "effective configuration"; the expensive run is the first test of its own setup; harness verdicts fail open; the drivers of the most expensive runs live outside the repo with guessed constants; experiment identity (row, table, build, host) is not bound to the result.
5. Almost every class was already forbidden by a written rule (section 4). The rules are prose that an agent must remember at launch time; none of the failed rules is checked by a machine at the moment a run starts. That is the gap to close, not more rules.
6. Recommendation (section 5): three cards (section 6). One resolved-config dump with assertions, used by releases and lab runs. Tripwires inside every long run plus an accelerated app-preset row, so a bad setup dies in minutes. The lab driver and its judge moved into the repo with tests. The coordinator's proposal is right in direction; I change the shape of points 1, 2, 3 and 5.

## 1. Register, recent (2026-12-06 to 12-09), all V unless marked

| id | date | run or artifact | what failed | class | cost | caught by | source |
|---|---|---|---|---|---|---|---|
| R01 | 12-08 | phase-2 driver, 4 Sorceress earned runs on the worker host | every job started with `--ttl 14400` (4 h); the runs need 5 to 8 h there. Four killed at 17:06, logged `INFRA FAIL` and counted as a try; two of the three restarts were adopted with the old limit and killed again at 21:08 and 21:15 | capacity/time limit | 24.0 run-hours (4 x 4 h + 14,449 s + 14,434 s); row 2746 finished 07:07 next day, 18 h after its first start | coordinator reading the log, 20:11 | `~/.cache/earnedrun/phase2/CHANGES.md`, `driver.log` |
| R02 | 12-08 | same driver, M4 job 2826 | a job missing from `labrun jobs \| grep running` was treated as finished: partial folder fetched, `INFRA FAIL` at 15:22. The job finished GREEN at 16:12; result fetched by hand. The driver started no further M4 job until 20:20 | harness | about 4 h of an idle M4 slot (S from the timestamps) | coordinator | CHANGES.md, driver.log |
| R03 | 12-06 | levelfresh, first live run, Sorceress seed 1900 | cut by the 7200 s default limit at clvl 17 after 1296 game minutes | capacity/time limit | 2.0 run-hours | agent | card TASK-2464 `result:` |
| R04 | 12-08 | Mac soak 1 of 0.1.5 (00:14 to 08:14) | `macsoak.sh` recorded only `didle status --json` and `ps`: no xp, kills, deaths, clvl, no bot log. Criteria 2 and 4 of its own plan could not be judged. The bundle (ebda1f185) also predated the save-folder fix | harness | 8 soak-hours, plumbing only | the read after the run | `docs/probes/mac-soak-0.1.5-2026-12-08.md`, `docs/process/soak-mac-2026-12-08.md` |
| R05 | 12-08 | Mac soak 2, signed 0.1.5 (09:15 to 17:15) | no plan chosen, so no point was ever spent: max life 49 at clvl 10, no level in the last 119 min. Script verdict UNKNOWN for 4 of 6 checks (it could not find the packaged `bot.log`) | flag/knob (config) | 8 soak-hours | a side sampler the agent ran by hand | `docs/probes/mac-soak-0.1.5-final-2026-12-08.md`, `docs/research/soak-stall-analysis-2026-12-08.md` |
| R06 | 12-08/09 | Linux soak of `0.1.6-soak` (18:52 to 02:56) | app defaults: `resource.gearDecisions` (0) and `quests.board` (1, needs taps). No gear (def 6 all night), no merc, no Blood Raven; clvl 13 plateau. Harness: `relaunch total=0` (phrase mismatch, real 111), clean-stop FAIL (artifact), `plan unavailable` (token read bug) | flag/knob | 8 soak-hours | the read after the run | `docs/probes/linux-soak-0.1.6-2026-12-09.md` |
| R07 | 12-08 | same Linux soak | the soaked bundle is commit 02ab38568 (18:37). It does not contain bundlepay (20:56), vaultgold (23:41) or the 0.1.6 preparation (21:33): the 8 h soak tested a configuration that was never the 0.1.6 draft | process gap | same 8 h | this review (`git merge-base --is-ancestor`) | git |
| R08 | 12-03 | three 8 h soaks of 0.1.4 (Linux twice, Windows) | clvl 1 to 10 (9 on Windows) in 8 h; "combat no bound attack skill, swinging the basic attack" 15,285 times; attention items "not inspected". All passed: no progression criterion existed. The same plateau returned on 12-08 | process gap | 24 soak-hours whose signal was not acted on | nobody until 12-08 | `docs/probes/bundle-linux-soak-2026-12-03.md:27`, `bundle-linux-soak-0.1.4-2026-12-03.md:16-18`, `bundle-windows-soak-0.1.4-2026-12-03.md:19` |
| R09 | 12-08 | packaged app, gold Reveal | the app started d2d without `--vault-pay` (found by a flags audit). The flag was added 20:56; the bot knob `loot.vaultRevealGold` (0) stayed off in the app preset. Notes written 21:33 say Reveal and Identify all are on; first 0.1.6 draft built 22:34; the knob fix was committed 23:41 and merged 00:48 | flag/knob | one draft with a claimed feature off | the owner (S, brief) | `docs/research/engine-flags-audit-2026-12-08.md`, cards TASK-25707, TASK-25714, `gh run list` |
| R10 | 12-08/09 | 0.1.6 draft | release workflow dispatched three times: 22:34, 01:45, 09:34. Second after the preset fixes, third after `quests.autoAll` went on in the preset ("Yes, both on, re-cut") | process gap | 3 builds, 11 h from first to last | owner and soak | `gh run list`, `data/darklaunch/quests.autoAll.json` |
| R11 | 12-07/08 | 0.1.5 draft | release workflow dispatched five times in 4 h (one failure, one cancelled). The owner's first test of the draft showed "No saves yet"; the 0.1.5 notes carried a wrong update-feed cause; the 0.1.4 client rejected a manifest with a Mac asset | process gap | 5 builds; cause of the failed build U | the owner | `gh run list`, `docs/probes/mac-bundle-smoke-2026-12-08.md`, commits 72f4271e8, 0f5c9598b |
| R12 | 12-08 | earned chain, Sorceress seeds 2720 and 2721 | started on row `-sorc-a`, which does not set `leveler.gearScore`, so no run on it can read Earned. The seeds had been registered for that row at 02:25 | flag/knob | 1.9 M4 run-hours (02:33 and 03:50 to 04:09) | coordinator, 04:1x | `~/.cache/earnedrun/jobs14.txt`, card TASK-19701 |
| R13 | 12-08 | seed 2722 (05:13) | ran on `-sorc-b` before the gearScore change merged (08:29): Unverified, listed apart from the control | harness (stale build) | one Sorceress run, duration U | compare.py output | `docs/research/phase2-interim-results-2026-12-09.md` section 2 |
| R14 | 12-08 | seed 2723 (08:13) | started on old code; cancelled 08:35 | harness (stale build) | 0.4 run-hours | coordinator | jobs14.txt |
| R15 | 12-08 | seed 2720 rerun (09:37 to 11:07) | ran OUR vitality-first variant table under the control row id `-sorc-b`: "informal point, not the faithful arm". The table under a row id changed between runs | loadout/table | 1.5 run-hours; seed 2720 used three times | coordinator, at the next merge | jobs14.txt |
| R16 | 12-08 | earned chain against the M4 | 76 refused starts ("m4 busy ... slots running 4 + 1 > cap 4") between 12:55 and 16:05: the chain and the phase-2 driver competed for the same four slots with no shared queue | capacity | 3 h of polling, seeds 2722, 2731, 2723 delayed | log only | jobs14.txt (`grep -c FAILED` = 76) |
| R17 | 12-09 | `compare.py` and the driver's summary line | a kill was counted only from a bot-log line `boss run ... killed:true`. Two GREEN runs with the `boss_killed` assert true (2780, 2749) were reported NO KILL (boss run interrupted for "unspent points", or retreat cycles) | harness | two wrong rows in the interim table | the interim-results agent | phase2-interim-results section 1 |
| R18 | 12-08/09 | phase 2, every treatment arm | controls and treatments ran on different builds (tree ids) and hosts (controls 13 of 13 on the M4; Sorceress treatments mostly Linux). "No default is recommended for a flip" | process gap (design) | 17 treatment runs carry a confound | the interim-results agent | phase2-interim-results section 3 |
| R19 | 12-07/08 | official Andariel rows | all cells GREEN and all print `Unverified, OFFICIAL [CHEATED setup]`: the rows write level, merc, waypoints and purse, which the label definition excludes. Two process docs disagree on what the kit may contain | loadout/kit | 36 cells that cannot carry the label they were run for | a diagnosis card | `docs/probes/official-rows-label-2026-12-08.md`, `earned-snapshots-2026-12-08.md` |
| R20 | 12-06 | Mac and Windows lab runs | mirrors without `.git` gave no label basis: every such run read Unverified | harness | count U | card mirrorfacts | card TASK-3700 |
| R21 | 12-07 | Sorceress earned, arm A | the M1 host was blocked all night by an orphan lab d2d left by a timed-out Paladin job (rc 124); the M4 was full. 4 seeds, two attempts each, 0 kills; first attempts built before a fix that merged at 02:03; a tapper "stop budget" in the scenario driver parked Andariel for good | capacity (+ harness) | 8 attempts, hours U | agent | `docs/probes/sorc-earned-2026-12-07.md` |
| R22 | 12-06 | earned Paladin A/B | the run needed the Act 1 quest chain tapped to reach Andariel, and the rows needed to let the bot equip: the same two settings the Linux soak lacked three days later | flag/knob | U | agent | commits 5f17fa39a, 7238f5346 |
| R23 | 12-08 | main CI | the 0.1.6 preparation merged and the release dry run failed (`RELEASE_NOTES.md lacks the Unreleased section`): that check is in CI only, not in `tools/preflight-local.sh` or the queue preflight. The fix went in by direct push and turned CI red again (STATUS generated block stale) | process gap | CI red 21:44 to 22:33; no queue merge from 21:44 to 00:33 (cause of the last 2 h U) | CI | `gh run view 48215484660`, `48220149301`; queue file |
| R24 | 12-08 | nightly (23:10) | red: a 20 s wall-clock ceiling (d2soak), a pre-exec read (didleboot), a data race in a test (invdesk); `internal/bot` and `internal/nav` hit the 10 min package timeout. Three earned runs and the Linux soak were on the same host (load 40, S brief) | test flake (+ capacity) | one nightly; 1200 s | nightly | nightly log of 20261208, card TASK-25716 |
| R25 | 12-06 to 12-08 | card ids and shared files | four id clashes on 12-08 (S, private rules), a card renamed because its id was taken (12-06), a seed file renamed to avoid add/add | process gap | U | merge queue | commits 55090a0ce, 22d1d2ffa, 7beff9b3c |
| R26 | 12-08 | fork rebase check | 7 of 25 verb tests `TimeoutError` at host load 35 to 125 | capacity | round "partly verified" | agent | ops repo `docs/audits/fork-rebase-20261208.md:16` |
| R27 | 12-04 | seed-determinism study | 4 of 15 attempts voided by the slot-wait limit, load 38 to 83 | capacity | 4 attempts | runner | `docs/research/seed-determinism-and-twin-2026-12-04.md:18` |
| R28 | 12-03 | nav sweep | 11 of 40 seeds never started (time cap, shared host) | capacity | 11 seeds unmeasured | agent | `docs/probes/nav-sweep-2026-12-03.md:24` |
| R29 | 12-04 | respec live test | admission to the slot pool refused all session (load 40 to 80) | capacity | one session | agent | `docs/probes/respec-verb-2026-12-04.md:8` |
| R30 | 11-28 to 12-05 | merge queue | 50 failed of 536 items in 7 days: whole-repo gate 13, ownscheck after "done" 11, shared-file conflict 9, preflight over its 300 s budget 7. A bad card stopped every unrelated add "for hours" | process gap | 50 items | card ciflow | `docs/process/ci-failures-2026-12-05.md` |
| R31 | 12-05 | main CI | red on the date a dark-launch `review_by` passed | process gap | U | CI | commit 414eb535f |

## 2. Register, older (before 2026-12-06), S unless marked

Read by one sweep agent with a quote per row; I re-read O03, O04, O09, O11 and the variable-control rules (V). Cost is only what the source states.

| id | date | run or artifact | what failed | class | recorded cost | source |
|---|---|---|---|---|---|---|
| O01 | 11-29 | late Paladin clone run | wall cap too short, relaunch stopped at 30 to 66 wall s per virtual minute | capacity | 5 h 50 min, no result | `docs/probes/paladin-late-proof-2026-11-29.md:27` |
| O02 | 12-04 | earned Paladin seeds 411 to 413 | pace collapsed at load 28 to 35; also unkitted | capacity | about 5 h, 3 runs | `docs/probes/earned-paladin-andariel-2-2026-12-04.md:3` |
| O03 | 12-03/04 | no-kit "earned" gate runs 401 to 403, 411 to 413 | launched without the fixed kit; a stall on a missing torso item was read as a finding | assumption | none recorded | user memory note d2-gates-never-depend-on-drops (V) |
| O04 | 12-03 | official Sorceress held-out 101 to 103 | the clone had already killed Andariel: "the check measured nothing" | loadout/kit | 3 held-out seeds | `docs/probes/andariel-heldout-sorceress-2026-12-03.md:4` (V) |
| O05 | 12-03 | same chain | kit without a torso item against a gate that needs one | loadout/kit | none | same doc, 1b |
| O06 | 12-03 | same check | a harness split ended three official seeds at game minute 1 | harness | 3 runs | `docs/research/testing-methodology-review-2026-12-04.md` finding 14 |
| O07 | 12-03 | Paladin held-out PASS | hand-judged on a clvl 20 clone with 294k gold against a clvl 15 gate | assumption | none | same review, findings 2 and 3 |
| O08 | 12-03 | Sorceress strength A/B | a read verb counted as a write made three runs RED; arms on different commits | harness | 3 runs | same review, findings 7 and 14 |
| O09 | 11-26 | feature soak pass 1 | the row script did not set `resource.pointsDecisions` or `D2BOT_RUN`: every hero fought with plain Attack | flag/knob | the whole pass | `docs/probes/feature-soak-2026-11-26.md:4` (V) |
| O10 | 11-26/27 | feature soak pass 2 | ran on an old binary | harness (stale build) | arms rerun | ops repo archive, coordinator handoff 11-27 |
| O11 | 11-21/24 | Tools of the Trade lab rounds | lab fixtures did not match the live hero (belt, life, kit) | loadout/kit | about 40 rounds | `docs/process/pipeline-audit-2026-11-24.md` row 12 (V) |
| O12 | 11-21/24 | nightly race run, status publish | the race run skipped every night on a capacity check and reported success; publish failed 244 of about 290 cycles on a stale lock | harness (false green) | 3 nights | pipeline audit row 1 |
| O13 | 11-23/24 | zone-dial trials | n=1 trials read as "no gain" | assumption | 105 to 107 min each | pipeline audit row 13 |
| O14 | 11-21 | builder container | memory cap, host hung until reboot | capacity | about 45 min | ops repo `docs/process/worker-capacity.md:11` |
| O15 | 11-29 | Sorceress early row 11 to 13 | a 44 min wall bound cut all three before their budget | capacity | 3 x 2647 s | `docs/probes/sorceress-proof-2026-11-29.md:44` |
| O17 | 11-22 | Necromancer Act 1 drill | a 60 min hard limit cut a run with a 140 min budget | capacity | 3604 s | `docs/probes/necromancer-act1-drill-2026-11-22.md:9` |
| O18 | 11-29 | Paladin rerun | stopped by hand at 239 to 275 virtual min, not judged | process gap | 1 set | card TASK-1240 |
| O19 | 10-29 | G1 run before attempt 1 | wrong limits (min XP 15000, gate 0) on a binary built before the fixes it judged | flag/knob | none | `docs/review-strategy.md:28` |
| O20 | 10-29 | G1 attempts 2 and 3 | NAS reboot, hung mount, Wine stalled | capacity | 2 attempts | `docs/g1-log.md:20` |
| O21 | 10-29 | G1 attempts 8 and 14 | judged on the old build, or by an old judge binary | harness (stale build) | none | g1-log.md:71, :105 |
| O22 | 10-29 | G1 attempt 11 | kill injection hit a game already restarting | process gap | 1 | g1-log.md:91 |
| O23 | 10-30 | G1 attempt 15 | the kill needed by criteria 6 and 7 was denied by the permission system | process gap | none | g1-log.md:112 |
| O24 | 10-30 | G1 attempt 16 | false FAIL of a new judge rule | harness | none | g1-log.md:122 |
| O25 | 10-30 | second soak start | the soak tool uploaded the bot to one shared path | harness | 1.5 h delay | g1-log.md:147 |
| O26 | 10-31 | stream soak | binary probably predated a fix (hint only) | harness (stale build) | none | user memory note d2-overnight-queue |
| O27 | 11-01 | gate run 1625 | an unquoted `plan.env` field ran as a command; the judge printed a bogus FAIL on empty data | harness | 4 min and a false record | ops repo `docs/gate-run.md:58` |
| O28 | 11-01 | gate run 1644 | instance id 19 characters, limit 16 | flag/knob | 1 run | ops repo `docs/gate-run.md:64` |
| O29 | 11-01 | ops preflight | stale local ops checkout | harness (stale tooling) | 2 false failures | ops repo archive, handoff 11-01 |
| O30 | 11-03 | Gate 1, five seeds | two judge bugs gave NOT PASSED on all five | harness | re-judged, nothing rerun | `docs/soaks/gate1-multiseed-20261103-1226-ms1.md:75` |
| O31 | 11-16 | survival A/B, 8 seeds | old d2d build could not read weapons; the win "belonged to the old d2d build" | harness (stale build) | 16 runs per arm redone | `docs/probes/survival-ab-8seed-rerun-2026-11-16.md:6` |
| O32 | 11-27 | cain.chain "flake" | rows called flaky had run on different bot builds | harness (wrong build) | none | `docs/probes/cain-chain-flake-2026-11-27.md:33` |
| O33 | 11-21 | Cain scroll row | cut by the wall limit at host load 25 | capacity | 1 run | same doc :19 |
| O34 | 11-27 | Duriel drill | a setup write stored a different quest record than written; board lock 3 of 3 | assumption | 3 runs | `docs/probes/act2-stepexec-drill-2026-11-27.md:68` |
| O35 | 12-01 | Paladin hammer late row | BLOCKED at setup in 3 s: the runner passes no quest skill points | loadout/kit | 1 run | `docs/probes/paladin-hammer-rerun3-2026-12-01.md:37` |
| O36 | 12-02 | Paladin proof seed 11 | the agent's own `timeout` wrapper killed the launch; `capacity.sh` hung and was skipped | harness | 1 launch | `docs/probes/paladin-uncheated-proof-2026-12-02.md:9` |
| O37 | 12-03 | Andariel T18 runs 3 to 5 | staging `clearinv` wiped the antidotes; the kit gate parked Andariel in under 1 s | loadout/kit | 3 runs | `docs/probes/andariel-setup-equipped-2026-12-03.md:18` |
| O38 | 12-04 | engagement measure, Mac lab | jobs shared a build directory: one arm ran the other arm's binary | harness (wrong build) | 1 run redone | `docs/probes/engagement-measure-2026-12-04.md:145` |
| O39 | 12-04 | engagement rows as shipped | pack emptied, belt of 4 boxes, strength too low for the kit: BLOCKED | loadout/kit | 3 attempts | same doc :146 |
| O40 | 12-04 | same | `-repeat 8` replayed one seed eight times; about 60 submissions retried under load | harness | about 60 retries | same doc :147 |
| O41 | 12-04 | nav sweep 2 | a 6 min budget at `-parallel 3` failed three seeds that kill at 10 min | capacity | 3 seeds | methodology review finding 6 |
| O42 | 12-04/05 | Barbarian and Necromancer arena cells | void runs, A/A never launched: Mac lab full, Windows watchdog killed jobs | capacity | void runs per cell | `docs/probes/barbarian-andariel-2026-12-05.md:12` |
| O43 | 12-05 | Paladin gate seed 1413 | void twice, control channel dropped (hint only) | harness | 2 runs | `docs/probes/paladin-gate-confirm-2026-12-05.md:22` |
| O44 | 11-29, 12-04 | seed sweep, Act 1 sweep | blocked by load; slot admission refused 90+ min | capacity | 90+ min | cards TASK-1249, TASK-1632 |
| O45 | 12-05 | Mac kit 5 | hand-merged from unmerged branches; rebuilt from main, drill rerun | process gap | 1 kit and drill | commit af383c72d |
| O46 | 12-01 | release candidate 0.1.1 | pin check refused the build: the pinned fork run was a branch run; re-cut as 0.1.2 | process gap | 1 re-cut | card TASK-1485, commit cf6eff59e |
| O47 | 11-23/24 | merge gate | wall-clock tests failed under `-race`, main red | test flake | "45-minute gate re-runs" | `docs/process/flaky-tests.md:3`, pipeline audit row 3 |

Not in the count (single mentions, no cost): 1,069 of 2,569 lab jobs were workaround peeks for a wrong `labrun watch` path; an agent polled 60 min without learning its merge had failed; comparisons across days used different d2d binaries (pipeline audit rows 4, 9, 20); sandbox evidence "contaminated by deploys: 18 release swaps in 11.7 h" (project review 11-10); the nightly alarm "failed 8 times in a row" since 12-06 (ops repo needs-you, cause not recorded). All S.

## 3. Analysis

### 3.1 Counts (V: counted from the two tables)

| class | recent | older | total | worst recorded case |
|---|---|---|---|---|
| harness or tooling bug (9 of them a stale or wrong build) | 6 | 17 | 23 | R04: 8 h with nothing to judge |
| host capacity, time limits | 8 | 10 | 18 | R01: 24.0 run-hours |
| process gap | 9 | 5 | 14 | R08: 24 soak-hours with an ignored signal |
| flag or knob not set | 5 | 3 | 8 | R05 + R06: 16 soak-hours; R09: a release claim |
| wrong loadout, kit or table | 2 | 6 | 8 | R19: 36 cells without their label |
| assumption | 0 | 4 | 4 | O03 |
| test flake | 1 | 1 | 2 | R24 |

Two readings. First, harness bugs are the most frequent class in both windows: the tools that launch and judge runs are the least tested code in the project. Second, the knob class repeats exactly: O09 (11-26, "did not set `resource.pointsDecisions` or `D2BOT_RUN` ... plain Attack"), R08 (12-03, basic attack 15,285 times), R22 (12-06, tap the chain, let the bot equip), R05 and R06 (12-08). Five occurrences of one fact in two weeks: a hero started without the "bot decides" settings does not progress. Each was diagnosed as new.

### 3.2 Root causes

**C1. There is no resolved "effective configuration".** What a hero does is the product of at least six inputs that live in different files and are written by different cards (all V): engine flags (`cmd/didlebundle/plan.go` `D2DArgs` for the app; `tools/play-sandbox/new.sh` in the ops repo for the sandbox; the runner for lab rows); bot knob defaults (`internal/env`, listed in `docs/knobs.md`); an environment variable that silently changes knobs (`D2BOT_RUN` turns on gear and points decisions: `docs/knobs.md:537-539` says "drills, soaks, measured runs set it through D2BOT_RUN", which is false for a bundle soak, and since bundlepay the launcher strips the variable); the app preset (`cmd/d2bot/ladder.go`, `dIdleTuning`); scenario row knobs (`tools/provingground/scenarios`); plan data (`internal/plandata`, where the Sorceress level-plan row is `active: false`) and the hero's plan choice. Nothing prints the product, so nobody can assert on it. R05, R06, R09, R12, R15, R22, O09 are this cause. R09 is the clean example: one feature ("pay gold to Reveal") needed a flag (card bundlepay), a knob (card vaultgold) and a notes line (card rel016), landed by three agents in a 3 h window in the order flag, notes, release build, knob. No card owned "Reveal with gold works in the packaged app".

**C2. The expensive run is the first test of its own setup.** An 8 h soak or a 5 to 8 h earned run starts without a check, measured in minutes, of the preconditions for the thing it is meant to prove. R04 needed 8 h to learn that the harness logs no xp. R05 needed 8 h to learn that no plan was locked; the evidence (no `auto-alloc` line, life 49) existed at minute 10. R12 needed 96 min to learn what `d2scenario validate` now says offline in seconds (`expect_label`, built 6 h later). Related: the lab and the app test disjoint configurations. No earned run has used the app preset ("no earned run used the default knobs", V linux soak doc section 4), and no app soak runs the lab knobs. So the lab proves a hero users do not get, and the soak is the only test of the hero they do get, at 1x speed.

**C3. Verdicts fail open.** When the harness cannot read something it prints UNKNOWN, 0 or PASS and carries on (R04, R05 "UNKNOWN for 4 of 6", R06 `relaunch total=0` and `plan unavailable`, R17, R02, O12 "skipped every night and still reports success"); or it prints a FAIL that is its own artifact (R06 check 5, O24, O27, O30). The soak pass criteria never contained progression (R08), so a naked hero stuck at clvl 10 was a PASS three times. Every recent soak record had to be "corrected by hand" from raw logs (V: both soak docs say so in their first lines).

**C4. The drivers of the most expensive runs are scratch files.** `phase2.sh`, `wave13.sh`, `compare.py` live under `~/.cache/earnedrun`: not in a repo, no test, no review, constants by guess (`--ttl 14400`), liveness by `grep running`, a kill by one log phrase. They decide what runs on about five slots for days. R01, R02, R16, R17 and R03 are this cause. The time limit is the sharpest case: card TASK-2464 recorded on 12-06 that a Sorceress run outlives 2 h and set 8 h for the Mac; the next driver, two days later, chose 4 h for a slower host. The lesson was on a card and nowhere a driver reads.

**C5. A result is not bound to what produced it.** A row id names a scenario, but the data table under it (R15), the knobs it implies (R12), the build (R13, R14, R18, O08, O10, O21, O31, O32, O38) and the host (R18) can all change between two runs that are then pooled or compared. Nine harness rows are a stale or wrong build. Chains keep running while main changes under them, and seeds get spent on runs that are discarded (seed 2720 three times).

**C6 (smaller). Host contention has no single owner.** Two drivers polled one four-slot host (R16); the nightly `-race` run started while three earned runs and a soak were on the same host (R24); `capacity.sh` guards "new live work" but not the nightly, the test gates or a second driver (R26 to R29, O01, O02, O33, O44). This is partly real scarcity (U how much): the fix is one queue per host, not more capacity rules.

**C7 (smaller). CI and the queue check different things.** A check that exists only in CI (release dry run) fails after the merge, the red main blocks the queue, the fix goes around the queue and skips its generators (R23). O47 and R31 are the same shape.

### 3.3 Why this bites now (Opinion)

Throughput is high (231 merged queue items since 12-07, V queue file) and a release is cut within an hour of its notes. That is a strength, and it means a configuration lives for hours, not days. Hand checks cannot keep up with that; only checks that run at merge or at launch can. The verification debt shows the same thing from the other side: 333 cards sit in Verify (V, `tools/backlog/milestones.py --all`, column veri), most with "not verified live" in the result.

## 4. Rules that already forbade these failures

| rule (where) | rows it should have stopped | why it did not |
|---|---|---|
| `docs/process/variable-control.md` (12-04, owner decisions): rule 6 "bot commit ... d2d build ... equal across arms except the named factor", rule 3 "build table (name and sha)", rule 7 "wall cap as VOID only", rule 8 "no hand stop", rule 9 "the assert was seen RED once" | R13, R14, R15, R18, R21, R01 | a 10-line checklist an agent fills on a card. The runner does not read it; phase 2 broke rule 6 four days after it was decided |
| AGENTS.md: "every run has a hard time limit" | R01, R03, O15, O17 | it says to set a limit, not how. A short guess satisfies the rule and kills the run |
| ops repo `docs/process/worker-capacity.md`: `capacity.sh --add`, refuse at load 45, soak start refuses at load 28 | R16, R24, R26 to R29 | applies to starts that go through the lab tools; the nightly, the test gates and a second driver do not ask |
| `docs/process/run-labels.md` and `labels-and-claims.md`: what Earned and Verified need | R12, R19, R20 | until 12-08 10:16 (labelpredict) nothing predicted a row's best label offline; the two docs still disagree on the kit (R19) |
| user memory notes d2-gates-never-depend-on-drops (12-04), d2-solid-build-definition (12-02): fixed kits per level, unkitted runs are never gates | O03, O05, R19 | a coordinator memory rule; the launcher does not know it |
| `docs/process/timing-tests.md`, `flaky-tests.md`, AGENTS.md "No wall-clock ceiling in a default unit test" | R24, O47 | no lint. `tools/ci` has no check for it (V grep); the d2soak test had a 20 s ceiling |
| `docs/standalone-bundle.md:72` "Live check: ... `caps` ..." and `:87` "20 minute health run" | R09, R05 | written as a to-do sentence in a doc; no script, no gate |
| `docs/knobs.md:537-539`: soaks set gear and points decisions through `D2BOT_RUN` | R05, R06, O09 | the sentence is an assumption about harnesses, true for none of the three bundle soak scripts |
| AGENTS.md: one preflight command, "the merge queue's own preflight set" | R23 | true, and the queue's set is smaller than CI's |
| private rules, 12-08: unique card ids across worktrees | R25 | became a tool the same day (taskids). The right pattern: this one will not recur |

Pattern (Opinion): rules that became a tool stopped the failure (taskids, labelpredict, the `plan.env` quoting check after O27, the instance-id pattern after O28). Rules that stayed prose did not, however clear. The project does not lack rules.

## 5. Review of the coordinator's proposal, and mine

### 5.1 The five points

| coordinator's point | verdict | change I would make |
|---|---|---|
| 1. Effective-config check on every release candidate: run the bundle 5 min headless, dump caps, preset knobs and plan source, assert against a checklist derived from the release notes | Agree, highest value. Wrong place and wrong source of truth | Do most of it offline at every merge, not per candidate: `didle --dry-run --json` already prints the engine argv (V `docs/standalone-bundle.md:25`); add the resolved knobs and plan source. Keep the checklist as data (`release/features.json`: feature, needed caps, needed knobs with values), not derived by hand from notes: a hand-derived checklist is a seventh place to forget. Check both ways: every feature line in the notes names a features row. The live part (read `caps` from the packaged engine) is 2 min and only proves the pinned engine has the flag (the `--respec-gold` case, V flags audit) |
| 2. A 20 min progression smoke before any 8 h soak | Agree with the goal; 20 real minutes is too short for the listed asserts and a separate step can be skipped | At 1x the Linux soak reached clvl 4 at minute 22 and the Den at minute 46 (V). So: (a) tripwires inside the soak itself: minute 10 (plan locked, a point spent, attack skill bound, bot log found, all verdict inputs readable), hour 1 (clvl 5, Den entered, a gear or merc decision logged), hour 4 (the target the notes state); a missed tripwire stops the soak with the reason. Zero extra time on a good run, and nobody can forget it. (b) An accelerated row that runs the APP PRESET in the lab: a fresh Paladin reaches Andariel in 19 to 41 wall minutes on the M4 (V driver.log, ten runs), so "does the shipped configuration progress" costs half an hour, not 8 h. The 1x soak then tests endurance only |
| 3. Every lab run records its effective knobs and refuses to start when a treatment knob is not applied or the host cannot finish in time; limits from measured durations | Agree on recording and refusing. Disagree on predicting duration | Put it in the runner, not in drivers: the run writes a config hash (row, resolved knobs, plan-table hashes, bot and engine build) and refuses when a row's declared treatment knob does not differ from its control, or anything else does. For time: do not predict. Replace the wall limit by a progress watchdog (no `minute` line for N minutes kills) with a generous cap (12 h). A too-long cap costs a slot for a hung run; a too-short cap costs the whole run (R01). Measured durations are noisy across hosts and load (R18: the same row took 1262 to 2950 virtual minutes) |
| 4. CI-only checks move into local preflight, release dry run first | Agree, small | Add a test that fails when CI runs a script step that `tools/ci/check.sh` does not know, so parity cannot drift again. Add a way for a fix to merge through the queue while main is red (R23), since a direct push skips the generators |
| 5. Every failed run classified setup vs behaviour, with a "why was this not caught" line | Half | A hand-written line per run is process weight that decays within a week. The run classifier already exists (`sweepnight`, commit 23b4673c5: done, nav, quest, park, death loop, timeout, harness). Have the runner write `class: setup` itself when a tripwire or refusal fires, and count those per night. Keep one append-only line per NEW setup failure in this doc's section 1 format, with the guard that now catches it: only that line earns its keep |
| Stop-doing: starting a long run to find out whether it is configured; saying a feature works because a flag is on | Agree | Both are prose. Points 1 and 2 as tools are what makes them true |

### 5.2 My ranked set

| rank | change | effort | would have caught | run-time cost |
|---|---|---|---|---|
| 1 | Resolved-config dump and assertions: one function that prints knobs after defaults, environment, preset and row, the engine argv, the plan source and table hashes, the builds; asserted against `release/features.json` in CI and preflight; written into every run's results as a hash | M | R05, R06, R09, R10, R12, R15, R22, O09, O19; makes R13, R14, R18 visible | seconds per merge; 2 min live per candidate |
| 2 | Tripwires and fail-closed verdicts in the soak and lab harness (minute 10, hour 1, hour 4; a missing input is a FAIL at minute 10, never UNKNOWN at hour 8), plus the app-preset accelerated row, nightly on one class | M | R04, R05, R06, R07 (hash mismatch at start), R08, R11 ("No saves yet"), O09 | none on a good soak; about 30 min a night for the row |
| 3 | Lab driver and judge into the repo with tests against a fake `labrun`: one queue per host for all chains, progress watchdog instead of a guessed limit, finished = result file or exit code, kill = the `boss_killed` assert, pooling only within one config hash, control and treatment interleaved on the same build and host | M | R01, R02, R03, R13 to R18, R21 (orphan check before start), O10, O31, O32, O38 | none |
| 4 | Preflight parity with CI (release dry run), parity test, fix lane for a red main | S | R23, R31, part of R30 | about 20 s per preflight (U) |
| 5 | Nightly waits (up to 2 h) for load under a threshold instead of failing on it; a lint for wall-clock ceilings in tests | S | R24, O47, O12 | none |
| 6 | Reconcile `run-labels.md` and `labels-and-claims.md` on the kit (owner decision, option A of the labelrows doc) so the official rows can carry a label | S, needs the owner | R19 | none |

Ranks 1 to 5 address 24 of the 31 recent rows. Not addressed: R19 (rank 6, owner decision), R25 (already fixed by a tool), R26 to R29 (real load; one queue per host helps, U how much) and R30 (covered by the 12-05 work). Ranks 4 and 5 fit inside cards 1 and 3 or are one small card each.

### 5.3 What not to build (Opinion)

- No unification of the knob layers into one config system. It is the "right" design and a multi-week refactor across every package; the dump (rank 1) gets the benefit by observing the layers instead of merging them.
- No sign-off step, checklist page or review agent before a run. The owner is intermittently available and agents run unattended: any gate that needs a person or a remembered step will be skipped or will stall work. Every guard above is code that runs by itself and prints its reason.
- No per-run post-mortem documents. Six soak records and analyses were committed in two days (V `git log`: soakmac1208, macsoakread, macsoakfinal, soakstall, soakamend, soak016), each careful, each after the fact. A tripwire line replaces most of them.
- No tighter time limits and no per-row duration model.
- No new label tiers or run classes. The label scheme is already hard to satisfy (R19).
- No extra soak before the soak as a separate manual stage: it doubles the launch steps and is the first thing dropped at 01:00.
- No more capacity rules. One queue per host; the rest is real scarcity.

## 6. First three cards

| card | title | owns | size |
|---|---|---|---|
| effcfg | Resolved config dump and release feature assertions: `d2bot --effective-config --json` and the same block in `didle --dry-run --json`; `release/features.json` with a CI and preflight test that the app preset and engine argv satisfy every row and that every notes feature line names a row; release dry run added to `tools/preflight-local.sh` with a CI parity test | `cmd/d2bot/effconfig*.go`, `cmd/didlebundle/`, `internal/env/effective*.go`, `release/features.json`, `packaging/release_test.sh`, `tools/preflight-local.sh`, `tools/ci/` | M |
| soaktrip | Soak tripwires and fail-closed verdict: checkpoint table (minute 10, hour 1, hour 4) in the soak scripts, stop with reason on a miss, missing verdict input = FAIL, bundle commit and config hash printed and compared with the candidate at start; one accelerated row `app.preset-fresh-andariel` (Paladin and Sorceress) that runs the app preset in the lab | `tools/macsoak.sh`, the Linux and Windows soak scripts (ops repo `tools/`), `tools/macdeploy_test.sh`, `tools/provingground/scenarios/apppreset.json`, `cmd/d2scenario/` (preset flag, config hash in results) | M |
| labdriver | Earned-run driver and compare in the repo: queue per host, progress watchdog (no fixed 4 h limit), finished = result file or exit code, kill from the `boss_killed` assert, orphan check before a start, refuse pooling across config hashes, interleave control and treatment on one build and host; tests with a fake `labrun` replaying the 12-08 `driver.log` cases | ops repo `tools/earnedrun/` (driver, compare, tests), `docs/process/earned-runs.md` | M |

Order: effcfg first (soaktrip and labdriver both read its hash). Until effcfg merges, the cheapest stopgap is one line in each launch script that prints the knobs it relies on from the bot's first log lines and exits when one is missing (Opinion; S effort, inside soaktrip).

## 7. Limits of this review

- Older rows are one agent's read with quotes (S); I re-read five. Costs are only what a source states; most rows state none, so the totals in section 0 are a floor.
- "Load 40" at the nightly and "found by the user" for R09 come from the brief (S). The classification into seven classes is mine; a row with two causes is counted once under the cause that started it.
- I did not read the fork, the Windows soak script or the ops-repo soak scripts line by line, so the owns lists in section 6 name directories where I did not confirm file names (U).
- The 78 queue items "dropped by hand" since 12-07 (V queue file) have no recorded reason and are not in the register.
