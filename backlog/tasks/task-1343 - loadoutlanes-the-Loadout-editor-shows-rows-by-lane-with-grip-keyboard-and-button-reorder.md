---
id: TASK-1343
title: >-
  loadoutlanes: the Loadout editor shows rows by lane with grip, keyboard and
  button reorder
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T04:18:00Z'
updated_date: '2026-11-30T04:49:00Z'
labels:
  - watch
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 636000
card: "loadoutlanes"
branch: agent/loadoutlanes
lane: next
ship: on
evidence: go test ./internal/watch -run TestLoadoutLanesJS; click flows lanes, lanessorc
result: "Built and tested offline (Paladin and Sorceress), not live. Lane layout in web/loadoutlanes.js: grip with pointer events, Alt+Up/Down, buttons, remove, only within a lane; stub-DOM TestLoadoutLanesJS; headless click flows lanes, lanesopen, lanessorc and the older modes PASS at 1200 and 390 px light and dark; pictures in docs/ui/loadout-lanes."
wireframe: https://claude.ai/artifact/BECvToDMweHEnQjWoyGFuW
owns:
  - "internal/watch/web/"
  - "internal/watch/loadoutui.go"
  - "internal/watch/loadoutapi.go"
  - "internal/watch/loadoutlanesjs_test.go"
  - "cmd/d2bot/loadoutwire.go"
  - "tools/uishots/"
  - "docs/loadout.md"
  - "docs/ui/loadout-lanes/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows grouped by lane (Casts, Aura, Move) with grip drag, Alt+Up/Down, up/down buttons and remove; reorder only within a lane; panels follow
- [x] #2 Stub-DOM tests (Paladin and Sorceress) and click flows lanes, lanessorc PASS at 1200 and 390 px, light and dark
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
