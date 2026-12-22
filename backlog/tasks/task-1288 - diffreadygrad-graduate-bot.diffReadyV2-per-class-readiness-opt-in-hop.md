---
id: TASK-1288
title: 'diffreadygrad: graduate bot.diffReadyV2 (per-class readiness, opt-in hop)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:40:00Z'
updated_date: '2026-11-29T20:09:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 594000
card: "diffreadygrad"
branch: agent/diffreadygrad
lane: next
ship: on
evidence: docs/probes/gradwave-2026-11-29.md (bot.diffReadyV2 evidence; user decision 2026-11-29)
result: "bot.diffReadyV2 graduated: predicate replaces the clvl-only check, hop is opt-in only (operator verb go-difficulty and the Return screen button already exist); knob retired, auto-advance documented as a future account meta unlock. Offline only, not verified live."
owns:
  - "internal/bot/"
  - "internal/env/"
  - "internal/watch/"
  - "cmd/d2bot/"
  - "docs/diffready.md"
  - "docs/knobs.md"
  - "data/darklaunch/"
  - "data/heroes/"
  - "data/scenarios/"
  - "docs/probes/"
  - "backlog/tasks/task-1256 - dark-bot.diffReadyV2-ledger-mirror.md"
exclusive: []
contracts: []
knob:
  - "bot.diffReadyV2"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Graduate bot.diffReadyV2 by user decision 2026-11-29. Done when the knob is gone and the ledger row is default-on.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob and clvl-only path deleted; retired file added
- [x] #2 No hop without the owner's go (test, two classes)
- [x] #3 docs/diffready.md future-auto-advance section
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
