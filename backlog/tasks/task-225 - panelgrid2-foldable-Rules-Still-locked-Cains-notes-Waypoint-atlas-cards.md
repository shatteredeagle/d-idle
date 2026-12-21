---
id: TASK-225
title: 'panelgrid2: foldable Rules, Still locked, Cain''s notes, Waypoint atlas cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-09T14:43:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-16
dependencies: []
priority: medium
ordinal: 174000
card: "panelgrid2"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/web/unlockui.js"
  - "internal/watch/web/app.css"
  - "internal/watch/watchlayout_test.go"
exclusive: []
contracts: []
result: "string tests pass; preview deployed, not verified by eye closecards3 Remaining (live): #1 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: four cards fold by title click. Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Look-only box dismissed by ADR 0031 point 1."
verified: offline
evidence: "string tests pass (card result); fold-by-click is a look-only box dismissed by ADR 0031 point 1 (synthetic proof replaces a user look); class O in docs/probes/verify-matrix-2026-12-17.md Re-run 2026-12-20 on the builder at bd986c0417: go test -p 1 ./internal/watch/... ./internal/unlock/... ./internal/access/... ./internal/store/... ./internal/merc/... ./internal/invdesk/... all ok (V)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 four cards fold by title click
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
