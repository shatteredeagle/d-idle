---
id: TASK-1287
title: 'autoallocgrad: graduate agency.autoAlloc with a per-hero Auto-spend toggle'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T18:33:00Z'
labels:
  - bot
  - feature
milestone: m-9
dependencies: []
priority: medium
ordinal: 594000
card: "autoallocgrad"
branch: agent/autoallocgrad
lane: next
ship: on
evidence: five points.autoalloc scenarios green on the sandbox trial (necro + pal2, 27 h, no revert; docs/probes/gradwave-2026-11-29.md); TestAutoSpendToggleTwoClasses
owns:
  - "internal/points/"
  - "internal/watch/"
  - "internal/env/"
  - "cmd/d2bot/"
  - "tools/uishots/"
  - "tools/provingground/scenarios/"
  - "data/darklaunch/"
  - "docs/autoalloc.md"
  - "docs/knobs.md"
  - "docs/points.md"
  - "backlog/tasks/task-1252 - dark-agency.autoAlloc-ledger-mirror.md"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: M
User decision 2026-11-29: agency.autoAlloc graduates to on, with a per-hero player switch instead of a knob. Done when: the knob is gone, a locked build spends by default, and the player can pause and resume spending on the Points page.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Auto-spend toggle stored per hero in <hero>.points.json; GET/POST /api/hero/build/autospend, rev-checked, typed refusals
- [ ] #2 Allocator skips with 'paused by the player' while paused; locking turns it on
- [ ] #3 Knob agency.autoAlloc deleted (retired file, ledger default-on, knobs.md, scenarios, golden)
- [ ] #4 Tests on two classes (Paladin, Sorceress) and a stub-DOM test of the toggle; docs/autoalloc.md updated
- [ ] #5 Live check on a sandbox: pause, level up, points bank; resume spends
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
