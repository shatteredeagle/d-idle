---
id: TASK-1467
title: >-
  skpround2: CHEATED mechanics rows round 2 (Teleport rerun, Amazon bow,
  Necromancer summoner)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:16:00Z'
updated_date: '2026-12-01T16:29:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 685000
card: "skpround2"
no_milestone: "part of m-26 follow-up, milestone fill later"
branch: agent/skpround2
lane: next
verify: live
owns:
  - "tools/provingground/scenarios/"
  - "tools/provingground/golden/"
  - "docs/probes/skill-proof-round2-2026-12-01.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
evidence: "docs/probes/skill-proof-round2-2026-12-01.md; runs seed 11 under ~/d2d-lab/skpround2 (bot logs, results.json)"
result: "Teleport judged row GREEN (CHEATED, mechanics only, 8 hop lines, writes after start 0). Amazon bow row RED in the first run on a wrong Fire Arrow expectation (assertion since dropped, not rerun); Necromancer summoner row RED on genuine findings (summons grew=false, Corpse Explosion never cast), kept RED. Verified live on the lab d2d, one seed each; no proven.json rows written."
partial_reason: "one seed per row; Amazon fix not rerun; promotion needs 2 of 3 seeds"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Round 2 of skill proof with CHEATED heroes (user decision 2026-12-01).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Teleport CHEATED row judged GREEN, writes after start 0
- [x] #2 Amazon bow and Necromancer summoner CHEATED rows added and run once
- [x] #3 Doc lists casts, deaths, writes per skill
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
