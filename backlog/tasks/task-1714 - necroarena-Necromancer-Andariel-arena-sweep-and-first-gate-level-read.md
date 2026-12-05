---
id: TASK-1714
title: 'necroarena: Necromancer Andariel arena sweep and first gate-level read'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T22:00:00Z'
labels:
  - bot
  - probe
milestone: m-6
dependencies: []
priority: medium
ordinal: 750000
card: "necroarena"
branch: agent/necroready
lane: later
verified: U
owns:
  - "docs/probes/necromancer-arena-2026-12.md"
evidence: docs/research/necromancer-readiness-2026-12.md
controls: TODO
exclusive: []
contracts: []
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
