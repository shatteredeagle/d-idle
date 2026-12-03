---
id: TASK-1504
title: 'palboard: Paladin quest-flow Proving Ground row (tap driver, free Rogue)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T13:17:00Z'
updated_date: '2026-12-02T13:34:00Z'
labels:
  - bot
  - drill
milestone: m-14
dependencies: []
priority: medium
ordinal: 700000
card: "palboard"
branch: agent/palboard
lane: next
owns:
  - "tools/provingground/"
exclusive: []
contracts: []
result: "Row loadout.paladin-quests-fresh (T4 nightly, seeds 11-13) added; golden regenerated; d2scenario smoke clean. Not verified live."
evidence: "tools/provingground/scenarios/loadout.json"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the paladin proof row has no tap driver, so Blood Raven's free Rogue is never claimed (docs/research/paladin-act-progress-2026-12-02.md fix 1). Done when: row loadout.paladin-quests-fresh exists; not run live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row loadout.paladin-quests-fresh added with board-taps den_of_evil,sisters_burial_grounds, tier and golden updated
- [x] #2 d2scenario smoke and ci check pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
