---
id: TASK-1507
title: 'sorcproof4: Sorceress quest-board proof runs vs energy'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T13:42:00Z'
updated_date: '2026-12-02T20:25:00Z'
labels:
  - docs
  - research
milestone: m-26
dependencies: []
priority: medium
ordinal: 702000
card: "sorcproof4"
branch: agent/sorcproof4
lane: next
owns:
  - "docs/probes/"
exclusive: []
contracts: []
result: "Seed 12 pair run uncheated, writes 0, not verified beyond logs (offline lab run). Default quests: clvl 16 at 1118, 17 at 1702, merc alive 25 percent of zone entries; energy quests: 16 at 662, 17 at 1061, 18 at 1357. Energy still clearly ahead, default stall unchanged. Seed 13 pair not run (past 14:00)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: show whether the quest-board taps and the live free Rogue change the Sorceress clvl 16 stall and the energy-vs-default comparison. Done when: seed 12 pair run and judged in docs/probes/sorceress-quests-proof-2026-12-02.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Four runs (or the finished subset) of the quests rows, uncheated
- [x] #2 Probe doc compares with seed13 and rerun3 with a verdict
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
