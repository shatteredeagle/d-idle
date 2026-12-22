---
id: TASK-1403
title: 'pickitfix: runeword base rows name only usable words'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T19:29:00Z'
updated_date: '2026-11-30T19:43:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-20
dependencies: []
priority: medium
ordinal: 656000
card: "pickitfix"
branch: agent/pickitfix
lane: next
owns:
  - "internal/loot/"
  - "internal/lootrules/"
exclusive: []
contracts: []
result: "Both rule files (internal/loot/pickit_starter.json, internal/lootrules/starter.json): rw2 and rw3 gain type weap (Steel, Zephyr, Malice, King's Grace; Peace was already covered by tors 3), rw4 reason re-pointed to Holy Thunder and Chains of Honor, loot.go comment updated. Tests: loot TestRunewordBasesExactSockets (Sorceress and Barbarian), lootrules TestStarterRunewordBases. Listed for decision: Grief and Voice of Reason ladder status (P1 table says not flagged, A4 says flagged); 4-socket helm and shield rows have no usable word at rlvl 30 or less; plandata ladderRunewords stays knob-gated. Not verified live."
evidence: "go test internal/loot internal/lootrules"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the pickit's 4-socket row named ladder-only words (Spirit, Insight, Fortitude), which are blocked offline in 1.14d (V live: docs/probes/ladder-live-2026-11-29.md), and 2- and 3-socket weapon bases (Steel, Malice, King's Grace) were not kept. Done when: rows name usable words only and weapon bases are covered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ladder-only words removed from the runeword base rows
- [x] #2 2- and 3-socket weapon bases covered, tests for Sorceress and Barbarian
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
