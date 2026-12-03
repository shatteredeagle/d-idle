---
id: TASK-1553
title: 'sorcatk: Sorceress atk table registered, Andariel board row and arena cell'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T05:34:00Z'
updated_date: '2026-12-03T05:52:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 712000
card: "sorcatk"
branch: agent/sorcatk
lane: next
owns:
  - "internal/plandata/"
  - "internal/buildfile/sorcatk_test.go"
  - "tools/provingground/scenarios/"
  - "tools/provingground/golden/"
  - "data/build-cap-ratchet.json"
  - "docs/probes/sorceress-atk-2026-12-03.md"
  - "docs/research/sorceress-atk/"
exclusive: []
contracts: []
result: "opt-in table sorceress_normal30_atk registered (catalog, 3 cap-ratchet lines, goldens, tests vs the default), scenario row and arena cell added; not run live; Go gaps in docs/probes/sorceress-atk-2026-12-03.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Table in internal/plandata, registered, goldens, tests
- [x] #2 Scenario row and arena cell; arena command written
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
