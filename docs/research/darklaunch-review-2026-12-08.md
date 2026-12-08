# Dark-launch ledger review, 2026-12-08 (proposal, nothing changed)

> status: current proposal for the user's one-go approval. Read-only review: no `data/darklaunch/*` file, knob or default was touched. Tags: V = read this run (how in the cell), S = read in a doc, U = not shown. Sources: the 57 files of `data/darklaunch/` on main, `internal/env` defaults, the runtime ledger on the head box (`~/.cache/d2flip/ledger/ledger-state.json`), docs/probes and docs/research, the phase-2 summary of `~/.cache/earnedrun/compare.py` (run 2026-12-08).

## 0. Counts and findings
- 57 rows (V: script count of `status`): 35 closed (`default-on` 25, `retired` 10, incl. the three retired 2026-12-07): no action. 22 open: `dark` 1, `enabled` 9, `by_design` 12. `python3 -I tools/darklaunch/check.py` prints `darklaunch ok`, so nothing is formally overdue (`by_design` is never overdue; the one `dark` row is due today, 2026-12-08).
- Cap (`data/darklaunch-cap.json`): cap 5, ratchet 2026-12-11. Coordinator-owned rows counting: only `combat.dangerScore` (V).
- GAP: the knobs named in the brief `route.roadFloorsOff`, `campaign.denNoKitMinLevel` (and the hardknobs set) and `respec.planSwitch` are partly in code (`campaign.denNoKitMinLevel`, `route.roadFloorsOff`: V grep `internal/env/tuning_route.go`; `respec.planSwitch` not found) but have NO `data/darklaunch/` row on main and no `[dark-launch]` marker, which is why the check passes. If they are meant as default-0 treatment arms they need rows (by_design, like `town.beltTrigger`). Rows of those cards may still sit on unmerged branches (U).
- GAP: nine `enabled` rows are `enabled` only in the runtime ledger (a 45 min window with no breach). Several of those windows saw the code path never fire (0 `checkpoint`, 0 `sidestepping missile` lines in 6.5 h: S docs/probes/graduations-2026-11-28.md). "Enabled" there means "no breach", not "criteria met".
- Phase-2 earned rows (V, compare.py): control `level.fresh-andariel-b` 8 of 8 kills, 0 deaths, clvl 18; every treatment row (`-nofloor`, `-potion`, `-chicken`, `-dmgfix`, `-den1`, `-den8`, both classes) has "no finished runs". So no gate or treatment knob can be judged from phase 2 yet.

## 1. One-go table (open rows, recommended action first)
Review-by passed? "past" means before 2026-12-08. Defaults are the code defaults (V grep in `internal/env`) unless marked U.

| # | Knob | Default | Owner | review_by | Past? | Proposed action | Why and evidence |
|---|---|---|---|---|---|---|---|
| 1 | combat.dangerScore | 0 | coord | 2026-12-08 | due today | KEEP DARK to 2026-12-22 | User decision 2026-12-08: stays 0. V docs/research/danger-score-fight-decisions-2026-12-08.md: 80 runs, 0 deaths, no gain, pinned time up 15 to 40 percent on the Paladin. Needs a row that kills the hero before it can be judged. |
| 2 | bot.monDmgPct | 0 | owner | 2026-12-11 | no | NEEDS A RUN | Rows `level.fresh-andariel-b-dmgfix` and `level.fresh-andariel-sorc-b-dmgfix` (6 seeds each, Earned): no finished runs (V compare.py). Unit fix is source-verified (S docs/research/monster-damage-units-2026-12-08.md). Do not enable before the paired arm. |
| 3 | town.beltTrigger | 0 | owner | 2026-12-11 | no | NEEDS A RUN | Paired earned rows against the controls, seeds 2780 to 2791: not run (no row result in the repo, V grep). Phase-2 `-potion` and `-chicken` rows are the nearest settle (no finished runs). |
| 4 | bot.arbiterControl | 0 | coord | 2026-12-17 | no | NEEDS A RUN | S docs/probes/darklaunch-ready-arbiter-2026-12-03.md: mask 3 not proven, masks with bits 4/8 FAIL (Sorceress, 2 BUG autopsies). Run: 3 seeds per class to clvl 20 on `tools/provingground/readyarb` rows `ready.off` and `ready.m3`, 0 `none drunk` autopsies. The runtime ledger says `enabled` since 2026-11-26, which this evidence does not support. |
| 5 | bot.arbiterFamilies | 3 | coord | 2026-12-17 | no | NEEDS A RUN | Same rows as #4; takes effect only with #4. Settle both as one bundle. |
| 6 | bot.checkpointEnable | 0 (U) | coord | 2026-12-17 | no | NEEDS A RUN | Criterion is the live drill (card ckptlive, TASK-990): a `checkpoint` cast, retreat at low life, return after death. 0 checkpoint lines on the sandbox (S graduations-2026-11-28). Lab drill, not a user look. |
| 7 | combat.missileDodge | 0 | coord | 2026-12-17 | no | NEEDS A RUN | S: `evid.missile-dodge` RED x4, no meeting with a dodgeable missile in Act 1; card missilekind (TASK-1136). Needs an Act 2+ hero or a lab drill with fire wall, lightning, hydra. |
| 8 | combat.standOK | 0 | coord | 2026-12-17 | no | NEEDS A RUN | S: `evid.stand-ok` RED x2, the case did not arise; the rule writes no log line (U). Add a counter, then one drill with a standing Fallen. |
| 9 | quests.stepExec | 0 (U) | coord | 2026-12-14 | no | NEEDS A RUN | S: 3 of 4 scenarios green; `drill.act2.duriel.stepexec` 0 of 10, blocked by the fork Tyrael door (TASK-1126). Rerun the four rows once TASK-1126 lands. |
| 10 | town.plan | 0 (stage 0) | coord | 2026-12-14 | no | KEEP DARK to 2026-12-22 | Stage 2 scenario set was the criterion; the ledger window (45 min, 2026-11-27) is no breach only. Later stages 4 and 5 unproven (S docs/probes/lab-night-results-2026-11-28.md). Either split per stage or pick the stage to graduate; owner call. |
| 11 | loot.rulesEngine | 1 | coord | 2026-12-19 | no | ENABLE stage 1 (already the default): close the row, split stages 2 and 3 into a new knob | S the row's own note 2026-12-05: stage 1 shipped as default, closed clean 2026-11-28. Stages 2 and 3 need the tidy replay differential first. |
| 12 | items.advisor | 0 | coord | 2026-12-14 | no | KEEP DARK to 2026-12-28 | Criterion needs a d2-sme review of the lines and the bot-side stock gatherer; lines only. No review in the repo (V grep docs/probes: only plan docs). Owner can instead say "ship, lines only". |
| 13 | bot.savePointInPlace | 0 | coord | 2026-12-06 (by_design) | past, not enforced | NEEDS A RUN | Lab soak on a d2d run without `--no-save`, kill -9 test (docs/adaptive-save.md); no result in docs/probes (V grep). |
| 14 | bot.savePointCapMin | 0 | owner | 2026-12-06 (by_design) | past, not enforced | NEEDS A RUN | Soak arm B of docs/research/adaptive-restart-design-2026-12-03.md section 4; no result found. Settle with #13 and #15 as one bundle. |
| 15 | bot.savePointRiskPct | 0 | owner | 2026-12-06 (by_design) | past, not enforced | NEEDS A RUN | Same arm as #14. |
| 16 | respec.driver | 0 (U) | coord | 2026-12-07 (by_design) | past, not enforced | KEEP DARK | Irreversible once-per-difficulty effect, owner go only (row note 2026-12-05). Verb probe exists (S docs/probes/respec-verb-2026-12-04.md); the lab run on a played-clone hero is not shown. Extend the date, ask for the run when the owner wants it. |
| 17 | boss.retreat | per data row | coord | 2026-12-31 | no | KEEP DARK (it is a lab lever, no change) | By design: the Paladin Andariel row is on by data; evidence S docs/probes/paladin-gate-confirm-2026-12-05.md. Row can become status `default-on` for the data default; Sorceress stays off by the arena result. |
| 18 | items.ladderRunewords | 0 | owner | 2026-12-09 | tomorrow | KEEP DARK | Ladder context only; owner go. |
| 19 | resource.pointsDecisions | 0 | owner | 2026-12-09 | tomorrow | KEEP DARK | Product decision: the player decides. |
| 20 | resource.gearDecisions | 0 | owner | 2026-12-09 | tomorrow | KEEP DARK | Same. |
| 21 | town.identifyTome | 0 | owner | 2026-12-09 | tomorrow | KEEP DARK | Permanent player option (owner 2026-11-28). |
| 22 | ladder.enabled | 0 | coord | 2026-12-09 | tomorrow | KEEP DARK | Permanent mode switch, not a launch. |

(by_design rows are never counted against the cap and never fail the check; the review_by dates of 13 to 15 and 16 are stale words only.)

### Counts of the proposal (22 open rows)
ENABLE 1 (row 11, close stage 1 only), KEEP DARK 10 (rows 1, 10, 12, 16 to 22), NEEDS A RUN 11 (rows 2 to 9, 13 to 15), RETIRE 0 (every open knob is still read by code or data).

## 2. Closed rows (no action; `default-on` or `retired`, kept as history)
default-on (25): agency.autoAlloc, agency.planner, bot.admission, bot.arbiterShadow, bot.diffReadyV2, bot.farmReset, bot.portalGuard, bot.tickLogSec, combat.deliveryExpect, combat.deliveryUpkeep, combat.minionRead, combat.threatDodge, input.hotkeyMap, input.planner, loot.vault, loot.vaultTabs, nav.fullGrid, nav.warpRead, quests.boardSM, quests.layoutRead, quests.refusalPark, quests.resumeAfterDeaths, route.manaKitFit, ui.managementFast, watch.paletteFeed 
retired (10): bot.corpseSpiralRun, bot.cubeJobs, bot.mercReviveUnverified, bot.zoneModel, combat.antidoteNormal, invdesk.instant, invdesk.verbs, merc.earlyHireLevel, merc.rehireRatio, resource.skillCapPerLevel.
Checks worth a look, not actions: `loot.vault` and `watch.paletteFeed` say `default-on` but their why_off still reads "not enabled by default" and their criteria are owner go (U whether the code default is on); `nav.fullGrid` and `nav.warpRead` show runtime state `dark` (reverted 2026-11-28 on a refusal-storm) while git says graduated: git wins, but the note should say so.

## 3. Runs that would settle the NEEDS A RUN rows
- Phase-2 earned treatment rows, both classes: `level.fresh-andariel-b-dmgfix` and `-sorc-b-dmgfix` (bot.monDmgPct), `-nofloor` (route.roadFloorsOff), `-potion` and `-chicken` (town.beltTrigger and the chicken threshold, whichever knob each row sets), `-den1` and `-den8` (campaign.denNoKitMinLevel 1 and 8 against the default 5). Control: `level.fresh-andariel-b` 8 of 8 (V). Compare with the same compare.py, one summary per arm.
- Arbiter bundle: `tools/provingground/readyarb` rows `ready.off` and `ready.m3`, 3 seeds per class, goal clvl 20.
- Save-point bundle: lab soak of docs/adaptive-save.md (control, in place, adaptive arm B).
- Lab drills: ckptlive (checkpoint), missilekind (dodge), standOK counter plus a standing-Fallen drill.

## 4. Proposed approval line
"Approve rows 1 to 22 as proposed: close `loot.rulesEngine` as default-on for stage 1, extend the `dark` row, add rows for the three knobs without one, queue the NEEDS A RUN set." Nothing in this doc executes any of it.

## 5. Not verified
No game or flip run was made. Defaults marked U were not read from a built binary. Whether `route.roadFloorsOff`, `campaign.denNoKitMinLevel` and `respec.planSwitch` rows exist on an unmerged branch is not known.
