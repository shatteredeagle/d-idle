---
id: TASK-1377
title: 'hammerunlock: Blessed Hammer not gated behind Andariel (Gate A)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:11:00Z'
updated_date: '2026-11-30T17:58:00Z'
labels:
  - bot
  - bot-fix
milestone: m-26
dependencies: []
priority: medium
ordinal: 651000
card: "hammerunlock"
branch: agent/hammerunlock
lane: next
result: "user decision Gate A, source Arreat Summit; not verified live; verify: Hammer cast in a Paladin clone run at clvl 20. Build-specific: paladin unlock data only (unlocks-paladin.json, copy under docs/plan/data)."
evidence: TestBlessedHammerNotGatedBehindAndariel
owns:
  - "internal/plandata/unlocks-paladin.json"
  - "docs/plan/data/unlocks-paladin.json"
  - "internal/plandata/hammerunlock_test.go"
  - "docs/skill-unlocks.md"
  - "docs/research/class-early-game.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: user decision Gate A 2026-11-30, Hammer is clvl 18 in the game. Done when: the Andariel row is gone, Fist of the Heavens untouched.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Blessed Hammer has no unlock row for Paladin
- [x] #2 test: Hammer unlocked and plannable at clvl 18 for two builds, Playable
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
