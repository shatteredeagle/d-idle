---
id: TASK-1288
title: 'diffreadygrad: graduate bot.diffReadyV2 (per-class readiness, opt-in hop)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T18:40:00Z'
labels:
  - bot
  - feature
milestone: m-9
dependencies: []
priority: medium
ordinal: 594000
card: "diffreadygrad"
branch: agent/diffreadygrad
lane: next
ship: on
evidence: docs/probes/gradwave-2026-11-29.md (bot.diffReadyV2 evidence; user decision 2026-11-29)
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
exclusive: []
contracts: []
knob:
  - "bot.diffReadyV2"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Graduate bot.diffReadyV2 by user decision 2026-11-29. Done when the knob is gone and the ledger row is default-on.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Knob and clvl-only path deleted; retired file added
- [ ] #2 No hop without the owner's go (test, two classes)
- [ ] #3 docs/diffready.md future-auto-advance section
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
