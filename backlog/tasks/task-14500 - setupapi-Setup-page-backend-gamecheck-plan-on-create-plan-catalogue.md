---
id: TASK-14500
title: 'setupapi: Setup page backend (gamecheck, plan on create, plan catalogue for any class)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T23:10:00Z'
updated_date: '2026-12-07T23:10:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 14500000
card: "setupapi"
no_milestone: "closes the three backend gaps of card uisetup (TASK-14300)"
branch: agent/setupapi
verified: offline
owns:
  - "internal/gamecheck/"
  - "internal/charsel/"
  - "internal/watch/setupapi.go"
  - "internal/watch/setupapi_test.go"
  - "internal/watch/charactersapi.go"
  - "internal/watch/funwire.go"
  - "internal/watch/web/characters.json"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/charwire.go"
  - "docs/charselect.md"
evidence: "go vet and go test -p 1 on the worker host at nice 19: internal/charsel, internal/gamecheck, internal/watch, cmd/d2bot ok | tools/uishots/pagechecks.sh run 2026-12-20 on origin/main bd986c0417 (headless Playwright Chromium against the frozen fixture viewer, Sorceress and Paladin fixtures, 390 and 1280 px; ADR 0031 allows scripted screenshots as the proof): setupcheck.py ok (game check, plan step and create flow on the fixture viewer). The gamecheck endpoint also answered on a packaged Mac bundle (docs/probes/mac-bundle-smoke-2026-12-08.md: 200, ready true)."
result: "GET /api/setup/gamecheck, GET /api/plans?class=X (any class, unknown class named in a 400), optional plan on POST /api/characters (validated against the class, hero starts locked to the build default table). Offline only, not verified live. playStyle is empty until heroplan14001 (#2424) merges: then use Build.PlayStyle in setupapi.go. Setup page swaps (uisetup #2427 not merged, so not done here): its gamecheck call, plan list from /api/plans?class=, and plan in the create body. | Cleanup 2026-12-20 (bclean-verify4): Setup backend serves the rendered Setup page end to end."
wireframe: "n/a"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Setup page was built on existing endpoints and listed three backend gaps. Done when: the three endpoints answer with tests for Paladin, Sorceress, Necromancer and an unknown class.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/setup/gamecheck in plain words, no path in the reply
- [x] #2 POST /api/characters plan, validated per class, recorded for the new hero
- [x] #3 GET /api/plans?class= for any class, unknown class named
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
