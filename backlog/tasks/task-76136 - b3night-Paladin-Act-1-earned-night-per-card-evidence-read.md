---
id: TASK-76136
title: 'b3night: Paladin Act 1 earned night, per-card evidence read'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T05:44:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69489000
card: "b3night"
serves: "evidence"
lane: next
verified: U
controls: "free: offline read of kept logs of an earlier measured run; nothing started or measured here, no claim of a gate reading"
owns:
  - "docs/probes/b3-paladin-act1-night-2026-12-29.md"
exclusive: []
contracts: []
branch: agent/b3night
result: "Offline read of the kept logs of the three earned Paladin arms (seeds 129448-50, pin f7fafdfd41, all GREEN Earned, writes after start 0). 35 B3 cards: 13 HIT, 9 NO HIT, 13 NOT TRIGGERED, 0 NEEDS ARENA as primary result; second-night events listed in the doc. Verified live: not applicable, read of existing logs. No card is closed by this task."
evidence: "docs/probes/b3-paladin-act1-night-2026-12-29.md; zstd -dc of the kept bot.log.zst and jnl.zst files plus python3 -I joins, read-only."
updated_date: '2026-12-29 14:01'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc lists for each B3 card of docs/research/drift-live-owner-triage-2026-12-28.md the grep result from the kept logs of seeds 129448-50 (hit, no hit, event not triggered) with the path and line
- [x] #2 Doc names which cards still need a second night and what event they need
<!-- AC:END -->
