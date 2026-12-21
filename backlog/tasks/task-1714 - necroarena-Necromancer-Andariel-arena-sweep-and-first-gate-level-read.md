---
id: TASK-1714
title: 'necroarena: Necromancer Andariel arena sweep and first gate-level read'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-04T22:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
  - parked
milestone: m-6
dependencies: []
priority: low
ordinal: 750000
card: "necroarena"
branch: agent/necroready3
lane: parked
verified: U
owns:
  - "data/seeds/heldout.json"
  - "docs/probes/necromancer-compare-2026-12-05.md"
  - "docs/probes/necromancer-arena-2026-12.md"
evidence: docs/research/necromancer-readiness-2026-12.md
controls: TODO
result: "Partly run on the M4 (CHEATED arena, mechanics and direction only): clvl 18 table B 7 of 7 against table A 0 of 6, clvl 20 table A 0 of 6; clvl 14 void; remaining cells and the A/A not run (hosts full or busy). Recommendation in docs/probes/necromancer-compare-2026-12-05.md: keep B, no data changed. Not a gate."
partial: true
partial_reason: "sweep partly run: clvl 18 and 20 for table A, clvl 18 for table B; the other cells and the A/A wait for a free lab host"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. A CHEATED arena gate-level read for the Necromancer conflicts with the owner rules of 2026-12-17 (align to SoloLeveling, SL tests no Andariel level for the Necromancer; earned runs only count for progress). The current Necromancer Act 1 path is docs/probes/act1-ready-necromancer-2026-12-20.md (earned rows level.fresh-andariel-necro-b/-c). Unpark if earned Necromancer runs fail at Andariel and a level is wanted as direction."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the first Necromancer Andariel gate level is a hypothesis (docs/research/necromancer-readiness-2026-12.md section 5); only the arena measures it. Done when: a sweep over clvl with the staged Teeth and Bone Spear table, merc on, n of at least 8 per cell, judged by the runner, is written up with its controls, as direction or as a faithful read per docs/process/variable-control.md. Needs the lab; runs in the night window. Depends on necrotiers, necroboss, necroandy and necroneeds.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 sweep run and written up: levels, seeds, merc, retreat arm, kill rate per cell, deaths, mana and potion use, and minion count at the pull (read.minions on)
- [ ] #2 the doc says whether the arena hero is faithful (kit, stats and skills as staged runs) or the result is direction only; no gate number is written into data by this card
- [ ] #3 the controls line is filled (checklist of docs/process/variable-control.md) and writes after start is stated
<!-- AC:END -->

remaining: sweep run and written up: levels, seeds, merc, retreat arm, kill rate per cell, deaths, mana and pot; the doc says whether the arena hero is faithful (kit, stats and skills as staged runs) or the result; the controls line is filled (checklist of docs/process/variable-control.md) and writes after start i. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 11 days (limit 3), not in the merge queue; set In Progress when work restarts.)
