---
id: TASK-2043
title: 'tracekinds: log analyzers for potions wasted, boss not attacked, attacks hitting nothing, loot left, phase cause'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - ops
  - feature
dependencies: []
priority: medium
ordinal: 802043
card: "tracekinds"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/tracedetect
lane: next
verified: U
owns:
  - "internal/tracedetect/"
  - "cmd/d2why/"
  - "docs/probes/trace-detectors-2026-12-05.md"
  - "backlog/tasks/task-224*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the jcageman Trace tool names detectors that find waste in recorded games (prior art doc 3.6); combat review gap G6 says our fights are not measurable. Done when: a stdlib script reads d2bot.log and reports potions wasted (healing under 1.5 s apart, mana under 5 s, at full life or mana), boss alive within 30 with no attack for 8 s, attack rounds with no hit, loot dropped and never picked up, and time per phase with a cause line for the slowest games. Ideas only, no code from the GPL tool.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Detectors with one positive and one clean golden excerpt each
- [ ] #2 Report over one real log, numbers pasted in the result
- [ ] #3 No private hostnames or home paths in output
<!-- AC:END -->
