---
id: TASK-1446
title: 'sorcstall2: why the fresh Sorceress stalls at clvl 16 to 17 (diagnosis)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T07:47:00Z'
updated_date: '2026-12-01T07:55:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 676000
card: "sorcstall2"
no_milestone: "docs-only diagnosis of two proof runs"
branch: agent/sorcstall
lane: next
result: "Diagnosis doc written from the sorcnew seed 12 log (read-only), not verified live; top causes pace/life, mana-gold economy with the caster kit guard, Catacombs transit; fixes F1-F8 proposed, plan-data ones NEEDS USER APPROVAL, none applied."
evidence: "sorcnew fresh seed 12 bot.log area summary, town budget, farm picker lines"
owns:
  - "docs/research/sorceress-stall-clvl16-2026-12-01.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ranked root causes with evidence lines
- [x] #2 fixes with owner file, size, risk; plan-data fixes flagged NEEDS USER APPROVAL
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
