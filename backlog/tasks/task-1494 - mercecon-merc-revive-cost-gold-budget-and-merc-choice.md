---
id: TASK-1494
title: 'mercecon: merc revive cost, gold budget and merc choice'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T05:59:00Z'
updated_date: '2026-12-02T06:07:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 696000
card: "mercecon"
no_milestone: "follow-up research of the Sorceress stall diagnosis"
branch: agent/mercecon
lane: next
owns:
  - "docs/research/"
exclusive: []
contracts: []
result: "docs only, not verified live (no game, no log pass): revive price (L^2/2)x15 V; rehire 3x cheaper than revive at merc level 12 (I); no rehire rule in ShouldHire; 3 ranked candidates, none applied; no change to the Act 2 Desert default"
evidence: "docs/research/merc-revive-economics-2026-12-02.md sections 2, 4, 5, 6"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the Sorceress stall (docs/research/sorceress-stall-diagnosis-2026-12-02.md) has the free Rogue dead on 693 of 898 zone entries because a revive costs 1080. Done when: the research doc names the formula, the human practice, the bot rule and ranked candidate diffs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/merc-revive-economics-2026-12-02.md written: formula, human practice, bot rule, ranked candidates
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
