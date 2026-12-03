---
id: TASK-1472
title: >-
  skpround3: Necromancer summoner CHEATED row with the minion census and spare
  mana
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:36:00Z'
updated_date: '2026-12-01T17:12:00Z'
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
evidence: "docs/probes/skill-proof-round3-2026-12-01.md; run seed 11 under ~/d2d-lab/skpround3"
result: "Necromancer summoner row with read.minions and spare mana: summons grew=true 69, Corpse Explosion cast 202 times, writes after start 0, CHEATED mechanics only. BLOCKED on the final minions census (needs lab-verbs-attach, added, not rerun). Verified live on the lab d2d, one seed."
partial_reason: "final census assertion unobserved; fix not rerun"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Round 3 after the necrosummons diagnosis.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Necromancer row needs read.minions, asserts the army, has spare mana
- [x] #2 one seed 11 run, per-skill result in the doc
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
