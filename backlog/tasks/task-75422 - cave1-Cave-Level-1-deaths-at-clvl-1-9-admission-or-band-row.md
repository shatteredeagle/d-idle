---
id: TASK-75422
title: 'cave1: Cave Level 1 deaths at clvl 1-9, admission or band row'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-22T18:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69233000
card: "cave1"
no_milestone: "scoped from the lab death-by-area read (act1floors family)"
branch: agent/deathcards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned Sorceress arm, zero writes after start: deaths in areas 9 and 13 at clvl 1-9 per 100 game minutes fall against the lab base (48 of 60)"
owns:
  - "internal/plandata/admission.json"
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "internal/admit/admit_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why the Fire Ball Sorceress dies in Cave Level 1 at clvl 1-9 (48 of 60 Cave 1 deaths) and what data can stop it. CFG (admission.json and farmband.json are plandata, tables_hash feeds the effcfg config hash, internal/effcfg/effcfg.go:89,410; the release/gates.json config_hash bump is ship lane, done at merge).

Evidence (V, re-run 2026-12-22 with `python3 -I ~/.cache/tick/deaths_by_area.py` over the 25 arms of ~/.cache/andyrecert/night-2026-12-18-L/): Cave 1 = 60 of 510 Sorceress deaths (12%), 59 of them in the Fire Ball arms, 48 of 60 at clvl 1-9 and 12 at 10-14. Cave 1 monsters are weak (monster level 2, Levels.txt trace, internal/bot/recoveryxp.go:18 V), so these are kit-less or low-life deaths, not a hard area. U: the lab table has no per-death kit or life field.

Which rules send a clvl 1-9 hero there (V by file read, origin/main 94cb6b28f4):
1. Plan: Normal sorceress band caves, areas [9,13], clvl 6-9 (internal/plandata/farmband.json:681, tag S, "filler when Cold Plains is cleared", Cave 1 385 XP/min vs Stony Field 627); the shipped row progression-normal.json:42 (Cave Level 1, enter 6, leave 9); levelplan-normal.json:16 (v3, not active for the Sorceress). Covers clvl 6-9 only.
2. Broke or recovering hero at ANY clvl (this is the only path to clvl 1-5): safeTier {2,3,4,Den,9,13} (internal/bot/broke.go:37) and recoveryXPTier {2,3,4,5,6,9,13} (internal/bot/recoveryxp.go:14) are code maps, not data; recovery picks by XP, and Cave 1 pays well for its monster level. kitgate narrows this: kitSafeTier {2,3} (internal/bot/kitgate.go:18) when `resource.recoveryKitGate` (default 1) holds a hero with no healing potion or no portal in Blood Moor and Cold Plains below `resource.kitGateLevel` 8 (docs/knobs.md:575-576); from clvl 8 only a hero with neither portal nor potion is held. So a clvl 1-7 hero WITH a portal and one potion passes the gate and may enter Cave 1; a clvl 8-9 hero with a partial kit goes on a town trip instead (kitGate is not a life test).
3. Admission: no road row covers areas 9 and 13 (admission.json roads list: underground_passage [10,5], act2_*, act1_cathedral_catacombs [32-37] only); poverty (admission.json:31) starts at clvl 8 (recovery from 1 only with no potion and a gold gap) and kitFloor is inert under `town.beltTrigger` 1 (admit.go !v.BeltTrigger). So nothing in data asks a life or level for Cave 1.

Available mitigation, data only (U numbers, to be set from the lab arm; Sorceress Andariel gate stays NONE, slgate-none; no antidote field):
- A: a new admission road row act1_caves, areas [9,13], minLevel {melee 6, caster 8}, minMaxLife {caster ~60 to 80}, kit {healing 2, portal 1}: admit.MayEnter (internal/admit/admit.go:137-175) applies roads to every non-exempt purpose including recovery and farm picks, so it closes the clvl 1-5 recovery path without code. Life floor value is U (a clvl 6 Sorceress has about 70 to 80 life, U: read from the 2026-12-18 arms).
- B: raise the sorceress caves band minLevel 6 to 8 (farmband.json:681) so Stony Field (8-12, :692) and Cold Plains cover 5-8; costs 385 vs 627 XP/min only at clvl 6-7.
- C (needs a code card, not this one): drop 9 and 13 from safeTier/recoveryXPTier (broke.go:37, recoveryxp.go:14).
Recommendation: A then verify with an earned arm on the Fire Ball Sorceress seeds that died here; if recovery deaths persist (admit may be exempt on Try/Trip/CorpseRun, admit.go:103), open C.

Test arm (for lane-lab, after the fix merged): Fire Ball Sorceress, default Normal start, registered seeds `sorc-b-recert` 6110 to 6119 in data/seeds/heldout.d/andyrecert.json (base arms SXQD6110-6112 and the K-O group ran on registered or sibling seeds; spares in the same file), treatment and control (same seeds, same host, current main) in one batch. Read: deaths in Cave Level 1 and Cave Level 2 (areas 9 and 13) at clvl 1-9 per arm vs the control arm, by the clvl band of the death summary line (script ~/.cache/tick/deaths_by_area.py), plus time to clvl 10 so the XP cost of the floor shows, and writes after start 0. Gate on start: this card must NOT start code until the CFG chain (manasupply TASK-1792, slsmall-town TASK-75319, census3h TASK-75352, drustartband-hero TASK-75307) has merged.

Verify live: an earned arm (zero writes after start), deaths in areas 9 and 13 at clvl 1-9 per 100 game minutes; until then result says merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Admission row (or band change) for areas 9 and 13 in data, tested for the Sorceress (caster) and Paladin (melee) archetypes via internal/admit tests; evidence and evidence_ref filled per docs/process/threshold-governance.md
- [ ] #2 data only: no code, knob, Andariel gate, andarielGateFromPlan or antidote field; go test -p 1 ./internal/admit ./internal/plandata pass
- [ ] #3 Live check: earned Sorceress arm, zero writes after start: deaths in areas 9 and 13 at clvl 1-9 per 100 game minutes fall against the lab base (48 of 60) (live check)
<!-- AC:END -->
