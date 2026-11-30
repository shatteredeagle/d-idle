---
id: TASK-1338
title: >-
  loadoutpreview: the Loadout tab previews which row each lane would pick in six
  sample situations
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T03:25:00Z'
updated_date: '2026-11-30T04:26:00Z'
labels:
  - watch
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 633000
card: "loadoutpreview"
branch: agent/loadoutui
lane: next
ship: on
evidence: go test ./internal/loadout -run TestPreview; stub-DOM test TestLoadoutPanelsJS; uishots /__loadout?lo=panels
wireframe: https://claude.ai/artifact/BECvToDMweHEnQjWoyGFuW
result: "Built and tested offline (Paladin and Sorceress), not live. loadout.Preview runs Compile plus the Fighter word test (FirstFailing, now shared with Eligible) and the first-usable rule per lane; six data presets and six word dropdowns (data/loadout/preview.json). POST/GET /api/loadout/preview on the viewer, 503 off on an older bot; the Preview card updates live with a saved-versus-edited line and the exact intro line. Proof: go test ./internal/loadout -run TestPreview, ./cmd/d2bot -run TestLoadoutPreviewDesk, ./internal/watch -run TestLoadoutPanels (API and stub-DOM); headless click flows /__loadout?lo=panels, panelsapply, panelssorc RESULT PASS (older modes PASS); screenshots light and dark at 1200 and 390 px (not committed). Build-specific: nothing in Go; situations and texts are data, skills from the capability table."
owns:
  - "internal/loadout/preview.go"
  - "internal/loadout/preview_test.go"
  - "internal/loadout/caps.go"
  - "internal/loadout/exec.go"
  - "data/loadout/preview.json"
  - "data/loadout/loadout.go"
  - "internal/watch/loadoutpanels.go"
  - "internal/watch/loadoutpanels_test.go"
  - "internal/watch/loadoutpanelsjs_test.go"
  - "internal/watch/loadoutui.go"
  - "internal/watch/loadoutapi.go"
  - "internal/watch/web/loadout.js"
  - "internal/watch/web/loadout.css"
  - "internal/watch/web/loadoutpanels.js"
  - "cmd/d2bot/loadoutpanelswire.go"
  - "cmd/d2bot/loadoutpanelswire_test.go"
  - "cmd/d2bot/ladder.go"
  - "tools/uishots/fixtures_loadout.go"
  - "tools/uishots/fixtures_loadoutpanels.go"
  - "docs/loadout.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Wireframe v2 approved 2026-11-29 (user). Preview of which skill the loadout would pick; it does not predict the fight. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 loadout.Preview: a pure function over the edited list and a synthetic situation, through Compile and the executor's word test (Eligible), per lane the picked row and a plain reason for each skipped row; table tests per preset on Paladin and Sorceress
- [x] #2 POST /api/loadout/preview (viewer, read-only, typed errors) and GET for the presets; the page panel updates live with a saved-versus-edited line and the exact intro line
- [x] #3 uishots fixtures for the panel at 1200 and 390 px, light and dark; stub-DOM test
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
