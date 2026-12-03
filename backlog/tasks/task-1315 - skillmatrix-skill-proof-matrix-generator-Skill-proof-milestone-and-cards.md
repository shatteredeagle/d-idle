---
id: TASK-1315
title: 'skillmatrix: skill proof matrix, generator, Skill proof milestone and cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:49:00Z'
updated_date: '2026-11-29T19:45:00Z'
labels:
  - docs
  - chore
milestone: m-26
dependencies: []
priority: high
ordinal: 620000
card: "skillmatrix"
branch: agent/skillmatrix
lane: next
ship: on
evidence: tools/skillmatrix/test_gen.py (TestPageIsCurrent via MatrixTest.test_page_is_current) and gen.py --check
owns:
  - "docs/skill-proof-matrix.md"
  - "tools/skillmatrix/"
  - "docs/probes/"
  - "backlog/tasks/"
  - "backlog/milestones/"
exclusive: []
contracts: []
result: "Matrix of 21 profiles generated (docs/skill-proof-matrix.md); milestone m-26; 20 proof cards (skp-*, TASK-1291 to 1313) and 3 block cards (skb-*); not verified live (docs and cards only)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user direction 2026-11-29, make skills actually work per class and build and block the broken ones. Done when the matrix, its generator and test, the milestone and the cards are merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/skill-proof-matrix.md generated for every profile; python3 -I tools/skillmatrix/test_gen.py passes
- [x] #2 milestone m-26 Skill proof, proof cards skp-* and block cards skb-* created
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
