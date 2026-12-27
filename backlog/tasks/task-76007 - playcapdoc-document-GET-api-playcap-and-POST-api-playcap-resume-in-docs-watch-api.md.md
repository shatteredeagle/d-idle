---
id: TASK-76007
title: 'playcapdoc: document GET /api/playcap and POST /api/playcap/resume in docs/watch-api.md'
status: Proposed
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
verified: U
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
- [ ] #1 docs/watch-api.md has route entries for both playcap routes with the reply shapes; a shape golden covers them
<!-- AC:END -->
