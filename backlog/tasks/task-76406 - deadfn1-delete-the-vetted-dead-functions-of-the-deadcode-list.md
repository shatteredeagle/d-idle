---
id: TASK-76406
title: 'deadfn1: delete the vetted-dead functions of the deadcode list'
status: In Progress
assignee:
  - credit-runner
created_date: '2027-01-02T04:03:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 69607000
card: "deadfn1"
serves: "infra"
no_milestone: "epic-decisiontree phase 1"
branch: agent/deadfn1
lane: next
epic: epic-decisiontree
verified: U
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
live_check: "the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after this deletion; build, vet and short tests already pass"
evidence: "go build ./cmd/... ./internal/...; per-package gofmt+go vet; labrun worker-host go vet ./... and go test -short -count=1 -p 4 ./... exit 0; decisionbudget --strict ok before and after"
result: "Deleted 61 vetted-dead functions plus libFile and the emptied internal/launch/oog_wire.go from the deadcode list, net -520 Go lines. Kept: Town.clvl (internal/town/rebuy.go, hot file of agent/dtdead-m5), gamePIDs (StartInstance still uses it). decisionbudget K 552 D 2231 L 562 before and after. Not verified live; proof = build + vet + per-package tests; neutral pair is lab's."
owns:
  - "cmd/d2bot/"
  - "cmd/d2cheat/"
  - "cmd/d2dview/"
  - "cmd/d2soak/"
  - "cmd/didlebundle/"
  - "internal/agency/"
  - "internal/api/"
  - "internal/bot/"
  - "internal/campaign/"
  - "internal/charsel/"
  - "internal/combat/"
  - "internal/d2dctl/"
  - "internal/d2dsoakstat/"
  - "internal/d2dtown/"
  - "internal/data/"
  - "internal/dbusmini/"
  - "internal/dbusmini/sni/"
  - "internal/decide/"
  - "internal/delivery/"
  - "internal/gclock/"
  - "internal/gear/"
  - "internal/launch/"
  - "internal/legit/"
  - "internal/lootrules/"
  - "internal/nav/"
  - "internal/questboard/"
  - "internal/resource/"
  - "internal/saves/"
  - "internal/scenario/"
  - "internal/task/"
  - "internal/town/"
  - "internal/town/sim/"
  - "internal/vaultkeep/"
  - "internal/watch/"
  - "internal/watch/palfeed/"
  - "docs/oog.md"
  - "docs/d2d-backend.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the deadcode list of 2027-01-05 (all three lenses) found these functions unused. Done when: they are deleted with their orphaned imports and helpers, build, vet and tests pass, decision budget does not rise.
<!-- SECTION:DESCRIPTION:END -->
