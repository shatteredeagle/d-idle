---
id: TASK-1654
title: 'barbshouts: Barbarian default table buys what its profile names'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T19:49:00Z'
labels:
  - bot
  - bot-fix
milestone: m-6
dependencies: []
priority: low
ordinal: 740000
card: "barbshouts"
branch: agent/skillcards
lane: later
ship: on
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: U
owns:
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/guidefix_palbar_test.go"
  - "docs/classes/barbarian.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Not the next class (owner 2026-12-04: Necromancer first). Review gap 1, drafted Card A in docs/research/skill-usage-review-2026-12-04.md. DRAFT, unmerged: branch agent/barbshouts commit 1f37f3d3c has table and profile edits (Howl 12, Shout 13, Double Throw 14, Battle Orders 24, Frenzy 25 to 30, vital on Battle Orders) and the consistency test; it was never run past the failing-first step, other tests (agency, buildfile, plandata, leveler) may need updating. Do not merge as is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Default table buys Howl and Shout by clvl 21, Double Throw, Battle Orders and Frenzy at 24, legal by buildfile.CheckTable; guidefix_palbar_test (Singer route, no Frenzy/BO) is updated on purpose
- [ ] #2 Profile upkeep.vital names Battle Orders; no setup write of shouts is needed any more
- [ ] #3 Consistency test (card tablecover) passes for the Barbarian and one other class
- [ ] #4 Readiness row with the hero's own points reports buff uptime, vital on against off
<!-- AC:END -->
