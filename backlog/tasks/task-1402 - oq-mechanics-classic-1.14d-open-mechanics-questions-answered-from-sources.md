---
id: TASK-1402
title: 'oq-mechanics: classic 1.14d open mechanics questions answered from sources'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T19:14:00Z'
updated_date: '2026-11-30T19:43:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 655000
card: "oq-mechanics"
no_milestone: "docs-only research, no initiative"
branch: agent/oq-mechanics
lane: next
owns:
  - "docs/research/open-questions-mechanics-2026-11-30.md"
exclusive: []
contracts: []
result: "Docs only, not verified live. 11 questions answered from ARR/DW/FD/MX with tags; Q5 unsettled, Q4 and Q6 partly; data-vs-source table and 10 ranked data changes, none applied."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Docs-only web research for the open mechanics questions (respec, merc, death, quest rewards, runewords, XP, potions). Consumer: the build, merc and quest-points data owners (plandata, docs/sme). Done when the doc is committed and checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc answers questions 1 to 11 with tagged evidence
- [x] #2 Our data vs source table and ranked changes written, no data changed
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
