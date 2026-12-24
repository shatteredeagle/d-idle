---
id: TASK-1287
title: 'autoallocgrad: graduate agency.autoAlloc with a per-hero Auto-spend toggle'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:33:00Z'
updated_date: '2026-11-29T19:45:00Z'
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
evidence: five points.autoalloc scenarios green on the sandbox trial (necro + pal2, 27 h, no revert; docs/probes/gradwave-2026-11-29.md on agent/gradwave); TestAutoSpendToggleTwoClasses
verify: live
result: "Knob agency.autoAlloc graduated and deleted (internal/env/retired_agency_autoAlloc.go, ledger default-on, knobs.md, 5 scenario triggers, golden rows re-hashed only). A locked build now always spends unless the player pauses the per-hero Auto-spend switch: stored in <hero>.points.json (autoSpendPaused, absent = on; rev bumps on every save), GET /api/hero/build state.autoSpend/state.rev, POST /api/hero/build/autospend {on, rev} on the answer listener (409 no_build, 409 conflict with current rev, 400 body; audited). Paused: allocator skips with 'Paused by the player' on the page, leveler stays closed, points bank. Points page switch (buildcards.js autoSpendNode, hidden when the field is absent). Tests: TestAutoSpendToggleTwoClasses, TestAutoSpendOldFileIsOn (Paladin, Sorceress), TestAutoSpendAPITwoClasses, TestBuildCardsDOM stub DOM. Not build-specific (no class data). Not verified live."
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
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
partial: true
partial_reason: "closed Done with acceptance box(es) #5 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M
User decision 2026-11-29: agency.autoAlloc graduates to on, with a per-hero player switch instead of a knob. Done when: the knob is gone, a locked build spends by default, and the player can pause and resume spending on the Points page.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Auto-spend toggle stored per hero in <hero>.points.json; GET/POST /api/hero/build/autospend, rev-checked, typed refusals
- [x] #2 Allocator skips with 'paused by the player' while paused; locking turns it on
- [x] #3 Knob agency.autoAlloc deleted (retired file, ledger default-on, knobs.md, scenarios, golden)
- [x] #4 Tests on two classes (Paladin, Sorceress) and a stub-DOM test of the toggle; docs/autoalloc.md updated
- [ ] #5 Live check on a sandbox: pause, level up, points bank; resume spends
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
