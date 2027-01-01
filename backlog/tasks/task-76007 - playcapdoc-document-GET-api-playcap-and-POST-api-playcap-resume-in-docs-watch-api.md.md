---
id: TASK-76007
title: 'playcapdoc: document GET /api/playcap and POST /api/playcap/resume in docs/watch-api.md'
status: Done
assignee:
  - live-agent
created_date: '2026-12-27T21:00:00Z'
labels:
  - docs
  - feature
  - lane-api
dependencies: []
priority: high
ordinal: 69449000
card: "playcapdoc"
no_milestone: "owner order 2026-12-27 player-facing ready queue"
branch: agent/playcapdoc
lane: next
verified: offline
result: "DONE: GET /api/playcap and POST /api/playcap/resume are documented in docs/watch-api.md (Play-time cap section and the shape-golden list); goldens app-playcap and app-playcap-resume exist (wiregoldens, merged 2026-12-29); not verified live"
evidence: "docs/watch-api.md lines 211-213 and the golden list; internal/watch/wiregoldens_contract_test.go; lane-api report 2026-12-29"
owns:
  - "docs/watch-api.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/watch-api.md names playcap only as a needs-row kind. Document both routes (V internal/watch/funwire.go:171-173) and the resume reply body, add the shape golden. Player outcome: native clients can read and resume the idle cap. Safe before the cut (docs only), the golden may follow. MERGE AFTER THE 0.1.11 CUT (touches the window or data inputs of the release). Source: coordinator audit and ready-queue draft 2026-12-27 (player-facing work was about 3% of open cards).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/watch-api.md has route entries for both playcap routes with the reply shapes; a shape golden covers them
<!-- AC:END -->
