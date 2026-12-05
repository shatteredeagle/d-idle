---
id: TASK-1660
title: 'necroready2: Necromancer readiness, research and gap list'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T19:59:00Z'
updated_date: '2026-12-05T01:47:00Z'
labels:
  - docs
  - research
milestone: m-6
dependencies: []
priority: high
ordinal: 745000
card: "necroready2"
branch: agent/necroready
lane: next
evidence: docs/research/necromancer-readiness-2026-12.md (offline read of data, code and install tables; public pages fetched), docs/classes/necromancer-gap-2026-11-27.md, docs/research/skill-usage-review-2026-12-04.md
verified: offline
owns:
  - "docs/research/necromancer-readiness-2026-12.md"
result: "docs/research/necromancer-readiness-2026-12.md: layer table (22 rows), bot support with tests and proof state, Andariel facts from the install (poison 80 not immune, magic and physical 0, fire -50), Bone-line build recommendation, gate-level hypothesis (U, not data), 5 new cards TASK-1710 to TASK-1714 (To Do, not pulled) plus the 4 known ones ranked. Offline only: no lab run, no game; verified offline."
controls: "free: research card, no measuring run, no hero written"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-04: the Necromancer is the next class. Research and gap card only, no implementation. Reads docs/classes/necromancer*.md, internal/combat/necro.go, mark.go, minions.go, plandata tables, gear tiers, quest board gates.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Class plan data present? list plan tables, skill table, both default tables and the summon caps (max tagged U)
- [x] #2 Combat profile rows present: bands, buffs, necro block (golems, summons, curses, corpse aims), marks, minions, stance, upkeep; what is missing
- [x] #3 Gear tiers and quest-board class gates for the Necromancer: what exists, what is missing
- [x] #4 Bot support for curses, summons, corpses (Corpse Explosion), raise and golems: V/S/U tagged, with the offline tests that cover it and the proof state in docs/skill-proof-matrix.md
- [x] #5 Ranked missing list as follow-up cards (castlen, slotwhen, immuneanswer, tables5 are the known ones); nothing implemented in this card
<!-- AC:END -->
