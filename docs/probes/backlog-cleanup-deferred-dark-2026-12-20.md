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
