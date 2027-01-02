---
id: TASK-76404
title: 'deadcodeexp: deadcode and staticcheck experiment on the bot, adopt or skip'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-02T03:40:00Z'
labels:
  - ops
  - probe
  - lane-ops
dependencies: []
priority: medium
ordinal: 69607000
card: "deadcodeexp"
serves: "infra"
no_milestone: "owner 2027-01-05 lifted stdlib-only; decision-tree deletion plan"
branch: agent/deadcodeexp
lane: next
ship: on
evidence: probe doc with measured counts and the exact command line
verified: U
result: "adopt both as advisory: deadcode found 9 of 25 VETTED-DEAD (7 full, 2 partial), 0 wrongly dead; staticcheck 0 of 25 but 25 new U1000; cost seconds and under 4 GB; licences BSD-3 and MIT; offline probe, not verified live"
controls: "free: static analysis of source, no game, no seeds; tools pinned to exact versions, same two commits and same flags for every count; host load 7 to 11 at nice 19; counts are exact, cost numbers are single runs"
owns:
  - "docs/probes/dt-deadcode-experiment.md"
exclusive: []
contracts: []
updated_date: '2027-01-02 06:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2027-01-05 (relayed by coordinator): stdlib-only rule lifted; I am the go.mod/go.sum integrator. First card: experiment only. Step 2 (tools/ci script and register rows in docs/process/dependencies.md) only if adopted and the moddec branch is on main. the worker host only, nice 19, no whole-repo run above load 30.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/dt-deadcode-experiment.md: golang.org/x/tools/cmd/deadcode (pinned, go run pkg@version, no go.mod change) on ./cmd/d2bot and staticcheck (pinned) on ./internal/bot ./internal/combat ./internal/town; compared with the audit candidates in ~/.cache/tick/decision-deadstock-2027-01-03.md: how many of the 25 VETTED-DEAD found, how many LIVE ones wrongly marked dead, anything new
- [x] #2 what staticcheck finds that matters (unused, ineffassign, SA*); cost in wall minutes and GB; recommendation adopt or skip with the exact command line for a repo script; each tool vetted: SPDX licence, maintainer, exact version, go mod verify/sumdb result; non-permissive licence reported
- [x] #3 tools/preflight-local.sh clean; no go.mod/go.sum change
<!-- AC:END -->
