# Dark-launch readiness test: town.plan, quests.stepExec, loot.vaultTabs, items.advisor (card readytown, 2026-12-03/04)

> status: current (TASK-1602). Test and report only: no default, knob row or data file was changed. Owner approved the test 2026-12-03; a follow-up card decides. Tags: V = read this run (command, log or result named), S = derived from V lines, U = not shown. Evidence labels per [labels-and-claims](../process/labels-and-claims.md): the earned A/B runs are EARNED (fresh hero, no setup verb, `no_writes` GREEN where a result was written); every scenario row below is CHEATED SETUP (mechanics only, never evidence about play or balance). All seeds 310 to 312 are exploratory (not the held-out register).

## 0. Verdicts

| switch | verdict | action | one line |
|---|---|---|---|
| `town.plan` stage 1 | NOT TESTED | none | shadow logging only, no behaviour; its log line is visible in every stage 2+ run (V: `town plan` lines in the bot logs) |
| `town.plan` stage 2 | FAIL on its own criterion | keep dark (stage 2 stays at the flip it has), new review date 2026-12-10 | scenario set not green (guard-blocked-restock RED both classes); earned A/B shows no regression on one seed |
| `town.plan` stage 3 | PASS (earned A/B) with a caveat | keep dark until the scenario faults are fixed, then graduate 3 | Paladin: fewer thrash hits, level 15 earlier; Sorceress: no worse |
| `town.plan` stage 4 | PASS (earned A/B), same caveat | same | no hard invariant; Paladin town-thrash 9 against 5 (soft) |
| `town.plan` stage 5 | FAIL | keep dark, do not enable | Paladin: 1 hard `potion-not-drunk`, 2 deaths, town-thrash 29, field-entry-no-kit 42; scenario `one-visit` RED |
| `quests.stepExec` | FAIL as the row words it (Duriel drill never green), PASS for the three ported steps | keep dark with date 2026-12-10, fix the Duriel drill first | cain.scroll and assemble 10/10 GREEN; duriel 0/4 RED but the same drill is RED with the knob off |
| `loot.vaultTabs` | FAIL as the row words it (scenarios RED), no breach seen | keep dark with date 2026-12-10, fix the scenario data | go test green, tab placement works in the lab, `ops vault check` clean; the three scenarios are RED on count assertions that the field drops break |
| `items.advisor` | NOT TESTABLE (review step) | keep dark until the d2-sme review | the stock gatherer IS wired on main (the row text is stale); only the SME review of the lines (section 5) is open |

Common risks: one seed per arm (noise not measured), the A/B horizon is game minute 440 (clvl 14 to 15), not clvl 20 (section 1.2), and the scenario sets contain pending/never-run rows whose assertions were written without a run.

## 1. town.plan (ADR 0028, row `data/darklaunch/town.plan.json`, status in git `enabled`, review_by 2026-12-09)

### 1.1 Stage 2 scenario set (the row's first criterion)
Command (builder long lane, lab d2d `rebase-20261130-d7e6d776`, bot of this branch, seed 310, nice 19, hidden slots):
`labrun <builder> --lane long --detach -- sh -c 'PG_D2D_BIN=<lab d2d> nice -n 19 tools/provingground/run.sh -dir <scratch copy of tools/provingground/scenarios> -tier full -id town.plan. -seed 310 -parallel 2'`.
The set is `tools/provingground/scenarios/townplan.json`; each row sets its own stage (3, 4 or 5), none sets stage 2 alone, so "stage 2 green" can only be read as the set (V).

| scenario | Paladin 310 | Sorceress 310 |
|---|---|---|
| belt-refill-from-pack, broke-after-bank, determinism, mana-kit-satisfiable, no-cast-in-town, scroll-hoard, sell-keeps-need, short-gold-handover | GREEN | GREEN |
| guard-blocked-restock | RED: a `ran but is still needed` task-step line (quest.tools_of_the_trade/talk-charsi, 2 lines, wanted 0) and `hp1` in pack 1, wanted 4 | RED, same two |
| malus-errand-gold | RED: stash 4023, wanted at least 5000 | RED: quest record 3 bit 0x0001 not set |
| one-visit (stage 5) | RED: no `town plan: ... stops=` line (0, wanted 1) | RED, same |
| gold-short-priorities | PENDING (waits for card town7) | PENDING |

Total 16 GREEN, 6 RED, 1 PENDING row of 12 (V: builder job log, `GREEN 16 RED 6 BLOCKED 0 PENDING 1`). A RED here is partly the scenario: the `ran but is still needed` line is a quest-step message the set did not expect on this main (S), and `one-visit` wants a stage-5 log line that no stage-5 run printed (V: grep of the stage 5 earned logs finds `town plan` lines but see 1.2). So: stage 2 criterion NOT met.

### 1.2 Earned A/B, fresh Paladin and Sorceress, seed 310, same tuning except `town.plan`
Row (scratch, not committed): `loadout.paladin-andariel-board` shape: fresh hero, `quests.board` 1, `resource.pointsDecisions` 1, board taps for den_of_evil, sisters_burial_grounds, act1_done only, goals `reach:30`, `town.plan` = stage. Commands: `tools/provingground/run.sh -dir <scratch> -tier nightly -id earned.town.s<N> -seed 310 -parallel 2` with `PG_D2D_BIN=<lab d2d>`, N in 0, 2 (budget 1000 virtual minutes, cut by the 150 minute job cap), then 3, 4 (budget 450), then 5 and a Paladin stage 2 rerun (450).
EARNED, `no_writes` GREEN in every run that wrote a result (V). Why not clvl 20: the builder ran at about 5 game minutes per wall minute under a load of 20 to 36 (shared), a job is capped at 150 minutes, so 1000 minutes could not finish and the first pair was cut at game minute 568 (Paladin) and 780 (Sorceress); the comparison is therefore read at the same game minute, 440 (V: `minute` lines of each bot log; `invH` = invariant hits up to that minute). Time to clvl 20 and gold at clvl 20: NOT MEASURED; time to clvl 15 and gold at minute 440 are given instead.

Paladin (game minute 440):

| stage | clvl | first minute at clvl 10 / 15 | deaths | potions used | gold (purse) | stash | town-thrash | field-entry-no-kit | other invariant hits |
|---|---|---|---|---|---|---|---|---|---|
| 0 (off) | 14 | 141 / 441 | 0 | 199 | 3013 | 22110 | 5 | 2 | aura-off 1, stuck-in-pack 1 |
| 2 | 15 | 142 / 405 | 0 | 228 | 3000 | 13702 | 7 | 2 | aura-off 1, stuck-in-pack 1 |
| 3 | 15 | 133 / 387 | 0 | 216 | 3022 | 18545 | 2 | 0 | aura-off 1, fight-stall 1, stuck-in-pack 1 |
| 4 | 15 | 121 / 407 | 0 | 207 | 3034 | 34171 | 9 | 1 | aura-off 1, stuck-in-pack 2, fight-stall 1, field-entry-hurt 1 |
| 5 | 14 | 258 / none | 2 | 236 | 3051 | 9694 | 29 | 42 | arbiter-starved 4, refusal-storm 1, no-earn 1, stuck-in-pack 3, POTION-NOT-DRUNK 1 (hard) |

Sorceress (game minute 440):

| stage | clvl | first minute at clvl 10 / 15 | deaths | potions used | gold | stash | town-thrash | field-entry-no-kit | other |
|---|---|---|---|---|---|---|---|---|---|
| 0 (off) | 14 | 151 / 449 | 3 | 415 | 327 | 3138 | 20 | 31 | field-entry-hurt 1, fight-stall 4 |
| 2 | 15 | 206 / 438 | 5 | 445 | 30 | 14726 | 19 | 26 | field-entry-hurt 1, arbiter-starved 1 |
| 3 | 15 | 148 / 381 | 2 | 443 | 443 | 0 | 32 | 33 | field-entry-hurt 2, arbiter-starved 1, fight-stall 1, stuck-in-pack 1 |
| 4 | 14 | 168 / none | 3 | 432 | 37 | 0 | 11 | 31 | arbiter-starved 1, fight-stall 1, stuck-in-pack 1 |
| 5 | 15 | 131 / 371 | 1 | 438 | 172 | 0 | 22 | 24 | field-entry-hurt 1, stuck-in-pack 3 |

Reading (S): hard invariants (potion-not-drunk, life-zero-alive, refusal-as-failure, xp-frozen, mode-no-exit, corpse-unresolved) fired only in the Paladin stage 5 run. Stages 2 to 4 are within the noise of one seed on every column; stage 3 is the best Paladin row, and no stage worsens deaths beyond one more death on the Sorceress at stage 2 (5 against 3, one seed). Stage 5 on the Paladin is worse on thrash (29 against 5), field-entry-no-kit (42 against 2), deaths and time to clvl 10, and the one hard hit: `life=1% line=50% beltHP=2 drank=142 for=10s hostiles=9 step="Quest: Sisters' Burial Grounds"` (V). The Sorceress stage 5 run is clean on hard rows. The `town plan` log line count (tp_lines) is 91 (stage 2), 182 to 266 (3, 4), 1373 to 1779 (5): stage 5 logs about 8 times more.
Noise is NOT measured (one seed, no repeat of stage 0), so a 10 to 20 percent difference in any single column is not evidence.

### 1.3 Recommendation
- Stage 2: keep dark (it is already on in the sandbox trial). Needs the stage 2 scenario set fixed or re-worded first (guard-blocked-restock, malus-errand-gold are scenario/data suspects, not shown to be bot faults), then re-run with at least 3 seeds per class.
- Stages 3 and 4: earned evidence is clean; graduate after the scenario set is green and a second seed pair. Risk: Sorceress `field-entry-no-kit` is 24 to 33 of every arm including stage 0 (a baseline defect, not the planner).
- Stage 5: do not enable; the hard breach and the thrash count need a fix first (open: why `field-entry-no-kit` is 42 on the Paladin, U).
- No delete. New review date 2026-12-10.

## 2. quests.stepExec (row `quests.stepExec`, status `enabled`)
Commands (builder long lane, lab d2d `rebase-20261130-d7e6d776` (the first attempt on the default d2d of 2026-11-17 was BLOCKED: `debug merc level` is missing there), `-parallel 2`, seeds 310 to 312):
`PG_D2D_BIN=<lab d2d> nice -n 19 tools/provingground/run.sh -id cain.scroll.stepexec,cain.read.stepexec,drill.act2.assemble.stepexec,drill.act2.duriel.stepexec -class <C> -seed <S> -parallel 2`.

| scenario | Paladin | Sorceress | 2 of 3? |
|---|---|---|---|
| cain.scroll.stepexec | GREEN 310, 311, 312 | GREEN 310, 311 (312 cut by the job cap) | yes |
| cain.read.stepexec | GREEN 310, 312; 311 BLOCKED twice (slot wrapper timeout, exit 124, no result: a hang, cause U) | GREEN 310, 311, 312 | yes (Paladin 2 of 3, Sorceress 3 of 3), with the Paladin 311 hang open |
| drill.act2.assemble.stepexec | GREEN 310, 311, 312 | GREEN 310, 311 | yes |
| drill.act2.duriel.stepexec | RED 310, 311 | RED 310, 311 | NO (0 of 4) |

`drill.act2.duriel.stepexec` RED reason: record 14 bit 0x0020 (Duriel dead) not set. The log (V) shows the executor part works: `step executor seven_tombs/place_staff outcome=done` after one interrupted and one failed try (the Nov 27 drill stalled here), then `Enter Duriel's Lair` fails with `object class 100 not found (the whole level was walked)` and the chunk is parked. Control: the sibling `drill.act2.duriel` (knob OFF), Paladin 310 and Sorceress 310, is RED too (V), so the failure is not caused by the knob; it also starts with `no route from Ancient Tunnels (65) to Canyon of the Magi (46)` that is not an executor step. Verdict for the row text: FAIL (the criterion asks the Duriel scenario green), but the cause is a drill/unported step, not the executor.

Earned Act 1 A/B (fresh, seed 310, board taps den, sisters, `search_for_cain`, act1_done, 450 virtual minutes, EARNED; row `earned.step0/step1` in the scratch dir): Paladin ON GREEN 447 min, clvl 13 at minute 400, deaths 0, potions 125, no-earn 15 (soft); OFF reached clvl 14 at minute 400, deaths 4, potions 197, no-earn 0. ON ran `step executor search_for_cain/take_scroll outcome=done` (V). Sorceress ON and OFF both stopped identically at game minute 220 (ON) and 273 (OFF) with `campaign stalled, no progress for 60 virtual min` right after `search_for_cain/report is ready to hand in to Akara`, because the harness tap list has no hand-in tap (V: both logs end on that line); a harness stall, not the knob.
Read: no sign of harm from the knob in one earned Paladin run; the Sorceress pair is not comparable.

Recommendation: keep dark with date 2026-12-10. Graduate the three ported steps once `drill.act2.duriel(.stepexec)` has its door/route faults fixed or the criterion is re-worded to `place_staff` only (that part is 5 of 5 GREEN in the assemble and log evidence). Risk: the executor outcome `interrupted` then `failed` then `done` in the Duriel run shows retry cost; U whether it is slower than the old handler.

## 3. loot.vaultTabs (row `loot.vaultTabs`, tabstore TASK-1204)
- Cards: `tabwire` (TASK-1211) and `tabapi` (TASK-1210) are merged on main (V: `git log origin/main` shows both merge commits and their `Done` sync lines); tabplace, tabui too.
- `go test -count=1 -p 1 ./internal/vault ./internal/vaultplace ./internal/advisor`: ok (V; replay, torn lines, occupancy tests are in `internal/vault`).
- Scenarios: `vault.tabs-place` exists; `vault.tabs-nowhere` does NOT exist as an id: the design name lives in the `notes` of `loot.filter-reveal` (nowhere miss opens the shop and filter rows); the closest rows are `loot.filter-reveal`, `loot.copy-and-sell`. All five rows in `tools/provingground/scenarios/vaulttabs.json` are marked `pending` (never run). I ran them from a scratch copy with the `pending` keys removed, on a lab d2d with the vault verbs (`qdbin/d2d-forkcaps-bd214085`); the `rebase-20261130` d2d answered `item full` with a `#-1` unit that `d2dctl.ParseVaultLine` rejects (BLOCKED at seeding, 6 of 6; U which side is wrong), and `vault.tabs-place` needs a `quality` on its ground gem `gcb` (set to 2 in the scratch copy: a one-line data fault of the pending row).
- Result (seed 310, CHEATED setup, V):

| scenario | Paladin | Sorceress |
|---|---|---|
| vault.tabs-place | RED: `recorded` journal lines 7, wanted 3; Main used 20, wanted 9; missed.count absent | RED: 8 recorded, Main used 21 |
| loot.filter-reveal | RED: no `missed.count` (the shop and filter were locked before, as asserted); no `missed nowhere` line | RED same |
| loot.copy-and-sell | RED: 38 live records, wanted 10 to 11 | RED: 14 |

  The assertions that the knob owns held: nothing spilled into plain tabs (`tabs.tabs.1.used` 0), the seeded filler stays on the shelf, items carry positions (`at {tab: main, x, y, w, h}` in the vault API dump). The REDs are count assertions: in a field start the hero kills and picks up more than the 3 seeded drops, so the scenario's exact counts (3 recorded, 9 cells) cannot hold; `missed.count` is absent when nothing is missed (the pgvault note already says so). They are scenario faults of never-run rows (S), not shown breaches.
- Lab run with tabs on and drops: the six runs above ARE the drop runs (field start, ground items, kills): no hard invariant hit in any (soft: field-entry-no-kit 1 to 2, portal-not-cast 1, stuck-in-pack 2; V bot logs); `d2bot ops vault check --dir <vault dir>` on the three lab vaults (vault.tabs-place Paladin and Sorceress, loot.filter-reveal Sorceress): `0 finding(s)` each (V).
- Recommendation: keep dark with date 2026-12-10; fix the five scenario rows (counts, gem quality, `missed.count` rule, `vault.tabs-nowhere` as a real id), rerun on the vault-verbs d2d, then graduate (the owner wants the tabs visible ASAP: the functional evidence is clean). Risk: the vault-verbs/`item full` compatibility with the current fork build (U) blocks any rerun on the image fork line. A 2 h sandbox window (flip_plan) is the next step the row already has.

## 4. items.advisor (row `items.advisor`)
The row text is stale: the bot-side stock gatherer and the `FunConfig.Advice` pass exist on main. V by reading: `cmd/d2bot/funwire.go:129-130` sets `cfg.Advice = newAdviceSource(l, hub).Lines` when `l.adviceSnap` and `l.knobValue` exist; `cmd/d2bot/advisewire.go` `heroStock` gathers pack, cube and stash from the snapshot and `AddVault` the vault; `cmd/d2bot/d2dbackend.go:464` and `live.go:191` set `adviceSnap` to `runner.LastSnapshot`. Tests (V, `go test -count=1 -p 1 -run 'Advice|Advis' ./cmd/d2bot ./internal/watch`): ok, six advice tests incl. knob-off shows nothing, cache by inventory, unknown class is no advice, equipped and belt items are never counted. Not driven live on the Return screen (U).
Missing piece: only the criterion "d2-sme reviews the advice lines for each class on a real stock". I did not launch the reviewer. Lines below are the real output of `advisor.Lines` (V, a throwaway program run from the repo module) on a sample stock: runes codes r03 r04 r06 to r13 one each and r14 two, gems gcv 3 and gcb 2, bases: Broad Sword (4 sockets, normal, stash), Quilted Armor (3 sockets, pack), Buckler (4 sockets, pack). Each class is shown with `items.ladderRunewords` off and on, max 3 lines.
Questions for the reviewer (S): are Spirit and Insight rightly ladder-gated (they only appear with the ladder knob on); is "Insight (best on the mercenary)" fine for every class; is `Strength (Amn Tir)` on any melee base wanted; do the "one rune short" lines for Smoke/Stealth/Zephyr rank above a real runeword the hero can make.
Empty stock gives no lines for all 7 classes; a stock of only two runes gives the same two "one rune short" lines for all 7 classes (Smoke, Stealth), so a class-blind line can appear for a build it does not help (S).

Sample stock advice (ladder off, then on):

`amazon ladder=false`
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).
- One rune short for Zephyr (Ort Eth): Eth.
- One rune short for Smoke (Nef Lum): Lum.

`amazon ladder=true`
- You have the runes for Insight (best on the mercenary) (Ral Tir Tal Sol); you need a plain 4-socket pole/staf base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).
- One rune short for Harmony (Tir Ith Sol Ko): Ko.

`sorceress ladder=false`
- You have the runes for Lore (Ort Sol); you need a plain 2-socket helm base (Larzuk can socket a plain one).
- You have the runes for Leaf (Tir Ral); you need a plain 2-socket staf base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).

`sorceress ladder=true`
- You have the runes for Spirit (Tal Thul Ort Amn); socket base: Broad Sword, 4 sockets, in the stash.
- You have the runes for Lore (Ort Sol); you need a plain 2-socket helm base (Larzuk can socket a plain one).
- You have the runes for Leaf (Tir Ral); you need a plain 2-socket staf base (Larzuk can socket a plain one).

`necromancer ladder=false`
- You have the runes for Lore (Ort Sol); you need a plain 2-socket helm base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).
- One rune short for Smoke (Nef Lum): Lum.

`necromancer ladder=true`
- You have the runes for Spirit (Tal Thul Ort Amn); socket base: Broad Sword, 4 sockets, in the stash.
- You have the runes for Lore (Ort Sol); you need a plain 2-socket helm base (Larzuk can socket a plain one).
- You have the runes for Insight (best on the mercenary) (Ral Tir Tal Sol); you need a plain 4-socket pole/staf base (Larzuk can socket a plain one).

`paladin ladder=false`
- You have the runes for Strength (Amn Tir); you need a plain 2-socket mele base (Larzuk can socket a plain one).
- You have the runes for King's Grace (Amn Ral Thul); you need a plain 3-socket swor/scep base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).

`paladin ladder=true`
- You have the runes for Spirit (Tal Thul Ort Amn); socket base: Broad Sword, 4 sockets, in the stash.
- You have the runes for Strength (Amn Tir); you need a plain 2-socket mele base (Larzuk can socket a plain one).
- You have the runes for King's Grace (Amn Ral Thul); you need a plain 3-socket swor/scep base (Larzuk can socket a plain one).

`barbarian ladder=false`
- You have the runes for Strength (Amn Tir); you need a plain 2-socket mele base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).
- One rune short for Duress (Shael Um Thul): Um.

`barbarian ladder=true`
- You have the runes for Strength (Amn Tir); you need a plain 2-socket mele base (Larzuk can socket a plain one).
- You have the runes for Insight (best on the mercenary) (Ral Tir Tal Sol); you need a plain 4-socket pole/staf base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).

`druid ladder=false`
- You have the runes for Lore (Ort Sol); you need a plain 2-socket helm base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).
- One rune short for Smoke (Nef Lum): Lum.

`druid ladder=true`
- You have the runes for Spirit (Tal Thul Ort Amn); socket base: Broad Sword, 4 sockets, in the stash.
- You have the runes for Lore (Ort Sol); you need a plain 2-socket helm base (Larzuk can socket a plain one).
- You have the runes for Insight (best on the mercenary) (Ral Tir Tal Sol); you need a plain 4-socket pole/staf base (Larzuk can socket a plain one).

`assassin ladder=false`
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).
- One rune short for Treachery (Shael Thul Lem): Lem.
- One rune short for Duress (Shael Um Thul): Um.

`assassin ladder=true`
- You have the runes for Insight (best on the mercenary) (Ral Tir Tal Sol); you need a plain 4-socket pole/staf base (Larzuk can socket a plain one).
- You have the runes for Ancient's Pledge (Ral Ort Tal); you need a plain 3-socket shld base (Larzuk can socket a plain one).
- One rune short for Treachery (Shael Thul Lem): Lem.

Recommendation: keep dark; next step is the d2-sme review of the lines above, then a flip window on the sandbox. No change to the knob row is proposed.

## 5. What exists and what did not (inventory)
- Existing: cain.scroll.stepexec, cain.read.stepexec, drill.act2.assemble.stepexec, drill.act2.duriel.stepexec; vault.tabs-place and four more pending vault rows; townplan.json (12 rows).
- Missing: `vault.tabs-nowhere` as an id; a town.plan stage-2-only scenario; earned rows for the A/B (scratch rows were used, not committed); a split emitter (time to clvl 20).
- Not done: stage 1 alone; a seed repeat for noise; clvl 20; a 24 h or 2 h sandbox window (not mine to flip); the live Return-screen check of the advisor.

## 6. Reproduce
Scratch rows: copy `tools/provingground/scenarios/*.json` to a scratch dir, add `earned.town.s0..s5` (the shape of `loadout.paladin-andariel-board`, `matrix` classes Paladin and Sorceress, `trigger.knobs.town.plan` = N, `assert` no_writes) and `earned.step0/1`; run `tools/provingground/run.sh -dir <scratch> -tier nightly -id <row> -seed 310 -parallel 2`. Measures come from the bot log: `minute` lines (clvl, deaths, potionsUsed, gold, stashGold) and `invariant <name>` lines. Test heroes made by the runs (fresh, EARNED, zero setup writes, runner named): `Pgearnedtop310`, `Pgearnedtos310` and the s2 to s5, step0/1 siblings; scenario heroes `Pgcainscrop310`, `Pgvaulttabp310` and the like are CHEATED setup. The registry `docs/probes/test-characters.md` is not edited by this card (not owned); coordinator: add the line.
Process hygiene: all lab jobs ended or were cancelled by the 150 minute cap; `tools/agentreap.sh readytown` found nothing left. writes after start: 0 for every earned run (V: result lines `writes after start: 0`).
