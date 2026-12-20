# Backlog cleanup, shard deferred-dark (2026-12-20)

> status: record of card bcleandeferreddark (TASK-75223), branch `agent/bclean-deferred-dark`. Reader: the coordinator (queue and owner questions). Rules: the coordinator's backlog cleanup rules of 2026-12-20; freeze list in AGENTS.md.

Shard: 56 Deferred cards and 22 Dark ledger mirror cards (78). Every card was opened; the outcome and its reason are written in the card itself (`result:` for Done, `lane_note:` for parked or waiting-owner). Tags: V = read in a named file, commit or command output in this run; U = not checked.

## Cards

TASK id | old status | new status | lane | reason + evidence | open question
---|---|---|---|---|---
TASK-1 | Deferred | Done (obsolete) | - | Act 1 unattended run is gate G1 (release/gates.json) under epic TASK-936 (V) | -
TASK-2 | Deferred | Done (obsolete) | - | Andariel fight carried by the SoloLeveling-aligned setup; earned kill docs/probes/earned-andariel-f6140-2026-12-18.md (V) | -
TASK-3 | Deferred | Done (obsolete) | - | free Rogue auto-claim ADR 0039 merged; merc work is TASK-51800 (V) | -
TASK-4 | Deferred | Done (obsolete) | - | ADR 0023 ends game.exe play planning (V) | -
TASK-9 | Deferred | Done (obsolete) | - | M1 exit history; tier order ADR 0016, Proving Ground ADR 0020 (V) | -
TASK-13 | Deferred | Done (obsolete) | - | container soak was the game.exe exit gate; ADR 0023 and ADR 0032 (V) | -
TASK-16 | Deferred | Done (obsolete) | - | emptyAreaLeave and roam coverage on main (internal/bot/goal.go, 07b6247284) (V) | -
TASK-17 | Deferred | Done (obsolete) | - | waypoint trip out of town and portal back on main (08c923a9dd, d42e559f56) (V) | -
TASK-19 | Deferred | Done (obsolete) | - | learned-from-answers withdrawn, ADR 0034 and ADR 0036 (V) | -
TASK-21 | Deferred | Done (obsolete) | - | T0 decision points withdrawn (ADR 0034); ladder.enabled by_design (V) | -
TASK-22 | Deferred | Deferred | lane-ops, parked | user 2026-11-05 "do later"; no reader | -
TASK-26 | Deferred | Done (duplicate) | - | duplicate of TASK-29 (Done) (V) | -
TASK-28 | Deferred | Done (obsolete) | - | licence work done for the app bundle: TASK-1408, TASK-1479, TASK-1482 (V) | -
TASK-34 | Deferred | Deferred | lane-api, parked | paused 2026-11-07; unfreeze when the ui lane takes orders UX into Flutter | -
TASK-35 | Deferred | Done (obsolete) | - | decision-point model withdrawn, ADR 0034 (V) | -
TASK-36 | Deferred | Done (obsolete) | - | same (V) | -
TASK-37 | Deferred | Done (obsolete) | - | same; automation earned per ADR 0036 (V) | -
TASK-38 | Deferred | Done (obsolete) | - | same (V) | -
TASK-47 | Deferred | Deferred | lane-api, parked | behind TASK-34; Acts 3-5 part frozen | -
TASK-49 | Deferred | Done (duplicate) | - | duplicate of TASK-27; pause/reset came via ADR 0030 and botreset e092892cef (V) | -
TASK-59 | Deferred | Deferred | lane-bot, parked | metacurrency item side deferred (ADR 0018); unfreeze on owner reopening it | -
TASK-60 | Deferred | Deferred | lane-bot (added), parked | same | -
TASK-63 | Deferred | Deferred | lane-bot, parked | same; overlay fragments offline only | -
TASK-64 | Deferred | Deferred | lane-bot, parked | same; nothing built | -
TASK-72 | Deferred | Done (obsolete) | - | live same-save A:B probe retired by ADR 0023 (V) | -
TASK-73 | Deferred | Done (obsolete) | - | ADR 0023; identify answered in docs/probes/fid/fid-identify.md; equip-requirement check unanswered (noted) (V) | -
TASK-74 | Deferred | Done (obsolete) | - | fid-potions.md and fid-stamina.md cover it; life/mana regen not run (noted) (V) | -
TASK-81 | Deferred | Done (obsolete) | - | covered by fid-warp-arrival.md, TASK-350 (V) | -
TASK-84 | Deferred | Deferred | lane-decomp, parked | partial; block gate and 371 rows open | -
TASK-86 | Deferred | Deferred | lane-decomp, parked | partial; dep TASK-85 Done removed | -
TASK-88 | Deferred | Deferred | lane-decomp, parked | d2d upstream PRs need an owner go; dep TASK-92 removed | -
TASK-90 | Deferred | Deferred | lane-decomp, parked | partial (AC2 proven); dep TASK-92 removed | -
TASK-92 | Deferred | Done (obsolete) | - | lab binary rebuilt by each fork rebase (docs/fork-rebase-2026-11-13.md, 2026-12-17 go) (V) | -
TASK-93 | Deferred | Done (obsolete) | - | ADR 0023; Act 1 triggers exercised by earned runs (V) | -
TASK-94 | Deferred | Done (obsolete) | - | A:B replaced (ADR 0023); Andariel kill measured for G1 (V) | -
TASK-96 | Deferred | Deferred | lane-decomp, parked | death rules still matter; TASK-74987 covers the player-kill case | -
TASK-97 | Deferred | Done (obsolete) | - | Gate A A:B replaced by per-rule differentials, ADR 0023 (V) | -
TASK-98 | Deferred | Done (obsolete) | - | card states no fidelity question (V) | -
TASK-99 | Deferred | Done (obsolete) | - | low-value row notes moot under ADR 0023 (V) | -
TASK-100 | Deferred | Done (obsolete) | - | matrix updated by row cards, last 242317c3db (V) | -
TASK-120 | Deferred | Deferred | lane-ship, parked | owner dropped 2026-12-16; deps Done removed; priority high -> low | -
TASK-136 | Deferred | Deferred | lane-bot (added), parked | metacurrency (ADR 0018); dep TASK-135 Done removed | -
TASK-150 | Deferred | Deferred | lane-ui (added), parked | video freeze 2026-12-14; dep Done removed | -
TASK-163 | Deferred | Deferred | lane-api, parked | replay clip is video work (frozen); after G1; deps Done removed | -
TASK-171 | Deferred | Deferred | lane-api, parked | waits for legacy charms TASK-136; deps Done removed | -
TASK-172 | Deferred | Deferred | lane-bot (added), parked | Pacts research after G1 | -
TASK-173 | Deferred | Deferred | lane-bot, parked | Baal in Normal: Act 3-5 freeze; deps Done/obsolete removed | -
TASK-204 | Deferred | Deferred | lane-bot, parked | Amazon: no-third-class freeze | -
TASK-219 | Deferred | Deferred | lane-bot, parked | SoloLeveling kit gates are the default (owner rule a); dep TASK-214 Done removed | -
TASK-221 | Deferred | Deferred | lane-bot, parked | follows TASK-219; why-line panels after the RC | -
TASK-222 | Deferred | Deferred | lane-bot, parked | as TASK-219 | -
TASK-223 | Deferred | Deferred | lane-api, parked | strictness row is an owner policy-sheet pick (ADR 0034) | -
TASK-224 | Deferred | Deferred | lane-lab (added), parked | only matters once gates call the evaluator | -
TASK-251 | Deferred | Done (duplicate) | - | superseded by TASK-254 (Done) (V) | -
TASK-764 | Deferred | Deferred | lane-bot, parked (was next) | blocked until town.plan graduates; dep TASK-715 -> TASK-1276; Why line written | -
TASK-765 | Deferred | Done | - | SME advice recorded, merge db2f6c04fd (agent/smetown) (V); box ticked | -
TASK-1253 | Dark | Dark | lane-ops, next | bot.arbiterControl enabled; review_by 2026-12-17 past (see below) | -
TASK-1254 | Dark | Dark | lane-ops, next | bot.arbiterFamilies enabled; review_by 2026-12-17 past | -
TASK-1255 | Dark | Dark | lane-ops, next | bot.checkpointEnable enabled; review_by 2026-12-17 past | -
TASK-1260 | Dark | Done | - | row default-on since dlgrad1 8091dab4a4 (V) | -
TASK-1261 | Dark | Dark | lane-ops, next | combat.missileDodge enabled since 2026-10-30; review_by 2026-12-17 past | -
TASK-1262 | Dark | Dark | lane-ops, next | combat.standOK enabled; review_by 2026-12-26 | -
TASK-1264 | Dark | Dark | lane-ops, next | items.advisor enabled; review_by 2026-12-28 | -
TASK-1265 | Deferred | Done | - | row default-on, owner go 2026-12-16, ladderrw c6861182b6 (V) | -
TASK-1266 | Deferred | Deferred | lane-ops (added), parked | ladder.enabled by_design mode switch | -
TASK-1267 | Dark | Done | - | row default-on (stage 1), dlapply f23ae29185 (V) | -
TASK-1268 | Dark | Done | - | row default-on, vaultgrad 2a70459a0d (V) | -
TASK-1272 | Dark | Dark | lane-ops, next | quests.stepExec enabled; review_by 2026-12-14 past | -
TASK-1273 | Deferred | Deferred | lane-ops (added), parked | resource.gearDecisions by_design | -
TASK-1274 | Deferred | Deferred | lane-ops (added), parked | resource.pointsDecisions by_design | -
TASK-1275 | Deferred | Deferred | lane-ops (added), parked | town.identifyTome by_design | -
TASK-1276 | Dark | Dark | lane-ops, next | town.plan enabled; review_by 2026-12-29; TASK-764 waits on it | -
TASK-1448 | Dark | Done | - | row default-on, dlgrad2 1f74fd6aca (V) | -
TASK-1496 | Dark | Done | - | row retired, 414eb535f8 (V) | -
TASK-1560 | Dark | Deferred | lane-ops, parked | boss.retreat by_design (mirror was out of step) | -
TASK-1598 | Dark | Deferred | lane-ops, waiting-owner | bot.savePointCapMin by_design, owner decision pending | adaptive save on or off? (card lane_note)
TASK-1599 | Dark | Deferred | lane-ops, waiting-owner | bot.savePointInPlace by_design | same question
TASK-1600 | Dark | Deferred | lane-ops, waiting-owner | bot.savePointRiskPct by_design | same question

Mirror status changes were made with `python3 -I tools/backlog/darkcards.py sync` (the ledger is the source of truth) and kept only for this shard's cards; `sync --dry-run` now lists no change for them (V).

## Dark-launch rows: overdue and near (read 2026-12-20, `tools/darklaunch/check.py --today D`)

Only rows of status dark or trial fail the ledger check; enabled rows with a past review_by are stale but do not fail (V, tools/darklaunch/check.py docstring and runs below). `check.py --today 2026-12-24` FAILS on respec.planSwitch; `--today 2026-12-27` also on loot.rulesEngineLate (V). The data/darklaunch files are outside this card's owns and were not edited.

Row | status | owner | review_by | fails from | recommendation
---|---|---|---|---|---
respec.planSwitch | dark | coordinator | 2026-12-23 | 2026-12-24 | decide before 12-24: it is ON in the app preset with the free Akara token only and waited for the 12-17 night earned runs; graduate the free-token half or extend with a new date and reason (U: whether those runs read it)
loot.rulesEngineLate | dark | coordinator | 2026-12-25 | 2026-12-26 | value 1 is the code default since 2026-12-12; only the sell stage (2) is dark: extend with a dated reason or retire value 2
route.catacombsMinHealing | dark | owner | 2026-12-23 | no (owner row, default_if_silent keep, monthly batch 2027-01-01) | owner batch
boss.andarielGateFromPlan, town.tripMaxPerHour | dark | owner | 2026-12-30 | no (owner rows, monthly batch) | owner batch
quests.stepExec | enabled | coordinator | 2026-12-14 | no | run the four stepexec scenarios and the sandbox watch, or extend
bot.arbiterControl, bot.arbiterFamilies | enabled | coordinator | 2026-12-17 | no | extend with reason or retire; graduation needs per-family verdicts and an owner go
bot.checkpointEnable | enabled | coordinator | 2026-12-17 | no | extend until the live drill runs in an earned window, or retire
combat.missileDodge | enabled | coordinator | 2026-12-17 | no | enabled since 2026-10-30, no drill on record (U): run it or retire
combat.standOK | enabled | coordinator | 2026-12-26 | no | standing-Fallen drill, then graduate or extend
items.advisor | enabled | coordinator | 2026-12-28 | no | d2-sme review of advice lines, then graduate or extend
town.plan | enabled | coordinator | 2026-12-29 | no | pick the stage to graduate (dlapply note), unblocks TASK-764

Also found (V): `data/darklaunch-cap.json` ratchet_by 2026-12-11 is past (WARN: lower the cap by one, move ratchet_by 7 days); and 19 open ledger rows have no mirror card (`check.py` WARN; `darkcards.py sync --dry-run` would create TASK ids for boss.andarielGateFromPlan, bot.castGuardMode, bot.deathPauseResumeMin, bot.monDmgPct, campaign.denNoKitMinLevel, combat.dangerHitClass, combat.dangerScore, combat.leaveTime, combat.packDangerNormal, loot.rulesEngineLate, loot.vaultTidyAuto, quests.autoAll, quests.autoRetryNoCap, respec.driver, respec.planSwitch, route.brokeWaiveMin, route.catacombsMinHealing, route.roadFloorsOff, town.tripMaxPerHour). Not done here: it creates cards outside this shard and relabels about 18 other cards; one `darkcards.py sync` on its own branch does it.

## Counts

78 cards examined. Deferred cards (56): 26 Done obsolete, 3 Done duplicate, 1 Done (work was merged: TASK-765), 26 kept Deferred with a lane_note naming the unfreeze condition. Dark ledger mirrors (22): 6 Done (row default-on or retired), 8 kept Dark (row enabled), 5 Deferred by_design (parked), 3 Deferred waiting-owner (one owner question). Lane labels added on 14 cards (lane-bot 3, lane-ui 1, lane-lab 1, lane-decomp 5, lane-ops 4) and TASK-764 moved from lane next to parked; dependencies on Done or closed cards removed or replaced on 24 cards. needs-triage: 0. No card of this shard is In Progress, Queued or on an unmerged live branch.
