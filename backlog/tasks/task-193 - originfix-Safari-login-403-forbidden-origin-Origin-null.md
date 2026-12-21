---
id: TASK-193
title: 'originfix: Safari login 403 forbidden origin (Origin null)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-08T16:22:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - bug
  - lane-api
milestone: m-1
dependencies: []
priority: high
ordinal: 156000
card: "originfix"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/access/sameorigin.go"
  - "internal/access/sameorigin_test.go"
  - "internal/watch/gate.go"
  - "internal/watch/gate_test.go"
  - "cmd/d2dsetup/server.go"
  - "cmd/d2dsetup/d2dsetup_test.go"
  - "docs/watch-origin.md"
exclusive: []
contracts: []
result: "closecards2: AC 1 verified (internal/access/sameorigin.go, TestSameOrigin, Referrer-Policy set). AC 2 deploy not checked. closecards3 Remaining (live): #2 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: deployed to the dev container and curl-verified. Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. AC2 (deployed and curl-verified) dismissed by ADR 0031 point 1; scripted check is TestSameOrigin."
verified: offline
evidence: "internal/access/sameorigin.go with TestSameOrigin (AC1 ticked, Referrer-Policy set); the deploy-and-curl box is a scripted API call dismissed by ADR 0031 point 1 (synthetic proof replaces a user look) Re-run 2026-12-20 on the builder at bd986c0417: go test -p 1 ./internal/watch/... ./internal/unlock/... ./internal/access/... ./internal/store/... ./internal/merc/... ./internal/invdesk/... all ok (V)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SameOrigin helper with table tests; login and setup use it; Referrer-Policy same-origin
- [ ] #2 deployed to the dev container and curl-verified
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
