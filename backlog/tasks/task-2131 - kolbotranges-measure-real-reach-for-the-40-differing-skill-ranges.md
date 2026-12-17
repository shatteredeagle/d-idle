---
id: TASK-2131
title: 'kolbotranges: measure real reach for the 40 differing skill ranges'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-6
dependencies: []
priority: medium
ordinal: 755000
card: "kolbotranges"
branch: agent/kolbotranges
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "docs/probes/kolbot-range-diff-2026-12.md"
exclusive: []
controls: "TODO"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Section 5 of docs/research/kolbot-skill-matrix-2026-12-05.md lists 40 skills whose range differs between Kolbot and our capability table. Most are different meanings (stop distance against swing reach). Measure the reach that lands a hit for the ranged picks (bows, Teeth, Poison Nova, Firestorm, Molten Boulder, Tornado) before any number moves. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 controls: filled before the first run
- [ ] #2 Reach measured for each ranged pick with n at least 8
- [ ] #3 Capability table change requested through skb-unsupported with the numbers
<!-- AC:END -->
