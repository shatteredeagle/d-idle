---
id: TASK-75031
title: 'portalcopy: refresh the lab copy of the portal verb after portalclick'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T06:38:00Z'
updated_date: '2026-12-18T07:18:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
milestone: m-23
dependencies:
  - TASK-75029
priority: high
ordinal: 69003000
card: "portalcopy"
branch: agent/portalcopy
lane: now
verified: "offline"
result: "merged, not verified live | Closed Done offline 2026-12-20 (bclean-verify8): lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live"
evidence: "on the worker host: go test -count=1 -run TestPortalCopyInStep ./cmd/d2drill ok; go vet ./cmd/d2drill clean | closing basis: lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "cmd/d2drill/portal_copy.go"
  - "cmd/d2drill/portal_copy_test.go"
  - "cmd/d2bot/d2dwire.go"
  - "cmd/d2bot/d2dwire_test.go"
  - "backlog/tasks/task-75029 - portalclick-find-why-the-town-portal-click-is-dropped-portalfix-AC2.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
portalclick (TASK-75029) changes cmd/d2bot/d2dwire.go (errPlayerDead, busyPMode with death modes 0 and 17); the tripwire TestPortalCopyInStep in cmd/d2drill fails by design until the verbatim copy cmd/d2drill/portal_copy.go is refreshed (docs/probes/drills/README.md, section D2). It failed the gate for #3661 (go-whole). Refresh the copy so the test passes; no other change. This branch is stacked on agent/portalclick and merges together with it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 portal_copy.go refreshed verbatim from d2dwire.go, TestPortalCopyInStep passes
<!-- AC:END -->
