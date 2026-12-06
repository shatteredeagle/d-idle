---
id: TASK-2655
title: 'officialtown: official.* Andariel rows from town, Paladin and Sorceress, n = 10'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-06T15:30:00Z'
updated_date: '2026-12-06T15:30:00Z'
labels:
  - d2d
  - chore
dependencies: []
priority: medium
ordinal: 740000
card: "officialtown"
no_milestone: "follow-up of officialrows (TASK-1630) and solidstatus (TASK-2641)"
branch: agent/officialtown
lane: next
verified: U
owns:
  - "internal/scenario/official.go"
  - "cmd/d2scenario/official.go"
  - "internal/scenario/official_test.go"
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.d/officialtown.json"
  - "docs/probes/official-town-2026-12-06.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the two official rows of officialrows stage a corpus clone (official-<class>-andariel) that is not in the lab corpus, so no `official.*` row could ever run; solidstatus (TASK-2641) listed that as the first gap against the release gate. Done when: from-town official rows exist for Paladin and Sorceress at clvl 18 / T18, 10 fresh registered seeds each were run on the Mac lab, and the kills, ledgers and label are written down.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 official rows accept the from-town played-hero form (validation + test), two rows added, seeds registered before any run
- [ ] #2 n = 10 per class run on the Mac lab; kills, writes after start and kit read-back recorded
<!-- AC:END -->
