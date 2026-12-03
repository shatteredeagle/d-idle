---
id: TASK-1495
title: 'rehire: bare dead merc rehire rule, knob merc.rehireRatio (dark)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T06:04:00Z'
updated_date: '2026-12-02T06:41:00Z'
labels:
  - bot
  - feature
  - dark
dependencies: []
priority: medium
ordinal: 696000
card: "rehire"
no_milestone: "follow-up of the mercecon research"
branch: agent/rehire
lane: next
ship: dark
owns:
  - "internal/merc/"
  - "internal/env/"
  - "data/darklaunch/"
  - "docs/knobs.md"
  - "backlog/tasks/task-1496 - dark-merc.rehireRatio-ledger-mirror.md"
exclusive: []
contracts: []
knob:
  - "merc.rehireRatio"
result: "ShouldHire rehires a bare dead merc when the revive quote is at least merc.rehireRatio x the hire quote (new knob, default 0, DARK: no hire-window reader is wired in production and town.Hire picks the menu line by fixed index, so with a dead merc it could click Resurrect). Policy only; actor and wiring are a follow-up. Tests: go test -p 1 ./internal/merc ./internal/env ./tools/knobdump. Not verified live."
evidence: "TestShouldHireRehire (Sorceress and Paladin)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ShouldHire rehires a bare dead merc at ratio x hire quote, tests on Sorceress and Paladin
- [x] #2 knob merc.rehireRatio default 0 with [dark-launch] and data/darklaunch row
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why) (docs/knobs.md regenerated with knobdump -write)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
