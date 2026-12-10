---
id: TASK-1499
title: >-
  palpace2: why the default Paladin reaches only clvl 17-19 in 1200 minutes,
  with 3 data candidates
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T11:45:00Z'
updated_date: '2026-12-02T11:54:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 697000
card: "palpace2"
no_milestone: "one-off research card"
branch: agent/palpace
lane: next
owns:
  - "docs/research/"
exclusive: []
contracts: []
result: "Docs only. Paladin stall is route: no merc ever, Act 1 and Minor potions only, 36-63 percent of clvl 15+ minutes in 60-165 xp/min fields vs Catacombs 800-1,100; seed 12 stuck 263 min in the Cloister walk. 3 data candidates; the 3 paldiffs diffs do not touch pace. Read from palproof1 logs; not verified live."
evidence: "docs/research/paladin-pace-diagnosis-2026-12-02.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs only. Read the three palproof1 bot logs read-only; where the minutes go at clvl 15-20, what the paldiffs diffs do and do not fix.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Diagnosis doc written from the palproof1 logs with tagged claims
- [x] #2 2-3 ranked data diffs with one-seed test and the 1200-minute budget answer
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
