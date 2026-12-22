---
id: TASK-75430
title: 'necrodamage: Necromancer Bone Spear points earlier (damage lever), design and test arm'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T19:46:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69239000
card: "necrodamage"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/necrodamage
lane: next
verify: live
verified: U
result: "design only, no table edited: Bone Spear one level earlier (CE at 13, BS at 18, rank 3 at clvl 20 vs 2), CFG yes, held until the CFG chain merged; not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a necro Andariel arm shows bossLife at the stage retreat below the control"
owns:
  - "internal/plandata/build-sololeveling_necromancer_start.json"
exclusive: []
contracts: []
evidence: read build-sololeveling_necromancer_start.json, capabilities.json, effcfg.go tablesHash, necrogate and row-by-row probes; tools/preflight-local.sh clean
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the necrogate probe (docs/probes/necrogate-2026-12-22.md, blocker 1, V seeds 2860 and 2863) shows the hero at the stage line (50 percent life) with Andariel still at 71 to 100 percent life; it attacks with Teeth rank 12 and one or two Bone Spear points (planner shadow plan=Bone Spear/1, agree=false). Row-by-row doc docs/probes/sololeveling-rowbyrow-necromancer-2026-12-21.md names the levers: TOP DEVIATIONS 1 (the necromancer should play Teeth then Bone Spear) and 8 (boss curse Amplify Damage before Iron Maiden).

**CFG: YES.** The only file edited is internal/plandata/build-sololeveling_necromancer_start.json; every plandata file feeds `tables_hash` (internal/effcfg/effcfg.go:89,407-430, V read), which is part of the config hash, so the release/gates.json config_hash bump is the ship lane's job at merge. This card must NOT start code until the CFG chain (manasupply TASK-1792, slsmall-town TASK-75319, census3h TASK-75352, drustartband-hero TASK-75307) has merged. Not a data-only-safe change for the default Necromancer: the table is opt-in (build selector sololeveling_necromancer_start, used by the necro-b arm and any run that selects it); the default table necromancer_summoner_normal30 is untouched.

Where the order lives (V, read): internal/plandata/build-sololeveling_necromancer_start.json (per-clvl rows, leveler.ParseBuild); catalog line internal/plandata/build-catalog.json; the attack band that uses the points is `bonespear` in internal/combat/classdata/profiles.json (band minLevel 18 requires Bone Spear: Bone Spear, Teeth, Attack).

Hard limit (V, internal/combat/classdata via data/capabilities/capabilities.json: Bone Spear reqLevel 18, reqSkills Corpse Explosion; Corpse Explosion reqLevel 6): the first Bone Spear point is possible at clvl 18 only if Corpse Explosion is already learned. Today (V, table rows read) CE is the clvl 18 point and Bone Spear starts at 19, so the hero enters Andariel at clvl 20 with Bone Spear rank 2. The most this lever can give at clvl 20 is rank 3 (points at 18, 19, 20). Expected effect: +1 rank at the stage line, i.e. small. Whether rank 3 Bone Spear out-damages Teeth rank 11 or 12 at all is U (the Bone Spear row of internal/power/skilldamage.json prints zeros in the fields I read; not resolved). Say so on the result: if the arm shows no change, the damage lever is exhausted inside this table and the next step is the attack choice (band order, or a hero gear and Teeth-synergy question), not more points.

SoloLeveling (S, from the row-by-row doc; the SL list spends Teeth to 12 first and Bone Spear only after Iron Maiden, Golem Mastery, Amplify Damage and Corpse Explosion, so SL itself reaches Bone Spear at clvl 19 to 20, row A4). The change below deliberately departs from SL in spending order, justified by the measured blocker; Teeth rank 12 total is kept.

Proposed row changes (current rows V from the table, clvl: skill):
- 13: Teeth -> Corpse Explosion (CE learned 5 levels earlier, prerequisite met).
- 17: Iron Maiden -> Teeth (Teeth back to rank 12 by clvl 17; Teeth is 11 after row 13 moves).
- 18: Corpse Explosion -> Bone Spear (first Bone Spear point one level earlier).
- 19, 20, 21 unchanged (Bone Spear): ranks 3 at clvl 20 (was 2), 6 at clvl 22 incl. the Izual point (was 5 at 22 before this change).
- 25: Bone Wall -> Iron Maiden (the boss curse is first-learned-affordable in the profile, necro.go:375-398 per the row-by-row doc, so with Iron Maiden learned only at 25 the boss curse becomes Amplify Damage, which is TOP DEVIATION 8 done as data; effect on the kill U).
- Stats, quest rows (den_of_evil clvl 5, radament 15, izual 21) unchanged. Update the table note with the provenance of the departure. Check leveler tests for the table (none pins it by name in internal/leveler; V grep) and plandata skillpoints tests.

Test arm for lane-lab (after the edit has merged): row level.fresh-andariel-necro-b (tools/provingground/scenarios/levelfresh.json, trigger.build sololeveling_necromancer_start), registered seeds 2860 to 2863 (data/seeds/heldout.d/necroearned.json; 2864 and 2865 are spares in the same registration), zero writes after start. Control = the same seeds on the same host with main before this change; treatment = main with this change, in one batch. Read per seed: the `boss decision` lines with kind retreat and reason stage line 50% and their bossLife value (control reference: 71 to 100 percent, probe above), clvl and Bone Spear rank at zone entry, deaths, and whether boss_killed occurs. Pass for the live check: median bossLife at the stage retreat in the treatment below the control; no pass is claimed from a single seed. Order against the necrogate kit card (TASK-75389, pullMinPotions): run after it merged so the kit is not the limit, otherwise bossLife is confounded by empty-kit retreats.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Design recorded on the card: row changes, SoloLeveling cite, CFG note, test arm
- [ ] #2 After the CFG chain has merged: edit the SL-start table rows below, table tests green, cfgpin and tables_hash note
- [ ] #3 Live check: a necro Andariel arm shows bossLife at the stage retreat below the control (live check)
<!-- AC:END -->
