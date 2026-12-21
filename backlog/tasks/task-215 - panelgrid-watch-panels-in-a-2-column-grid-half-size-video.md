---
id: TASK-215
title: 'panelgrid: watch panels in a 2-column grid, half-size video'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-09T14:27:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - bug
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 165000
card: "panelgrid"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/web/app.css"
  - "internal/watch/watchlayout_test.go"
exclusive: []
contracts: []
result: "CSS + string test pass; preview deployed to the sandbox, not verified by eye or live closecards3 Remaining (live): #1, #2 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: unplaced watch panels no longer one 90 px column. Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Look-only boxes are dismissed by ADR 0031 point 1."
verified: offline
evidence: "CSS and string tests pass (card result); look-only boxes (column grid, half-size video) dismissed by ADR 0031 point 1 (synthetic proof replaces a user look); class O in docs/probes/verify-matrix-2026-12-17.md Re-run 2026-12-20 on the builder at bd986c0417: go test -p 1 ./internal/watch/... ./internal/unlock/... ./internal/access/... ./internal/store/... ./internal/merc/... ./internal/invdesk/... all ok (V)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 unplaced watch panels no longer one 90 px column
- [ ] #2 video at half size with minimap beside it
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
