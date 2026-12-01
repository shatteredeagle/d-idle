---
id: TASK-1472
title: 'skpround3: Necromancer summoner CHEATED row with the minion census and spare mana'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T16:36:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 687000
card: "skpround3"
no_milestone: "follow-up of skpround2"
branch: agent/skpround3
lane: next
verify: live
owns:
  - "tools/provingground/scenarios/"
  - "tools/provingground/golden/"
  - "docs/probes/skill-proof-round3-2026-12-01.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Round 3 after the necrosummons diagnosis.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Necromancer row needs read.minions, asserts the army, has spare mana
- [ ] #2 one seed 11 run, per-skill result in the doc
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
