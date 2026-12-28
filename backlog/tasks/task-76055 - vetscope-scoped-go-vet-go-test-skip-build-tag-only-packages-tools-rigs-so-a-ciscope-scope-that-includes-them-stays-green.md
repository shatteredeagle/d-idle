---
id: TASK-76055
title: 'vetscope: scoped go vet / go test skip build-tag-only packages (tools/rigs/*) so a ciscope scope that includes them stays green'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T04:02:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 69466000
card: "vetscope"
serves: "infra"
no_milestone: "main CI test-vet failed twice since the rollout (runs 52217504381, 52219494835), relayed by coordinator 2026-12-27"
branch: agent/vetscope
lane: next
verified: U
owns:
  - "tools/ci/ciscope.py"
  - "tools/ci/test_ciscope.py"
  - "tools/ci/check.sh"
  - "tools/ci/test.sh"
  - "tools/ci/test_testsh_scope.sh"
exclusive: []
contracts: []
result: "offline: ciscope.py --filter (filter_pkgs, go list -e) drops build-tag-only packages from the scoped list in check.sh go_gate and test.sh (before shard.py --only); empty scope exits 0; PKGS unset/./... unchanged. A changed file in a tag-only package selects nothing (cannot be vetted by default tags). Not verified live."
evidence: "bash tools/ci/test_testsh_scope.sh; python3 -I tools/ci/test_ciscope.py; bash tools/ci/check_goonly_test.sh; PKGS=\"./tools/rigs/classsmoke ./internal/mem\" tools/ci/check.sh --go-only -> go gate ok"
updated_date: '2026-12-28 04:13'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Scoped go vet gets packages that only exist under a build tag (tools/rigs/classsmoke, combatclass, druidlive, friendlive, levelerlive, necrolive, sandboxlive carry //go:build rigs): 'build constraints exclude all Go files' then FAIL: go vet. The old go vet ./... skipped them silently. Fix in tools/ci (no workflow edit): keep such packages out of the scoped vet/test list (in ciscope.py's go_pkgs, or filter PKGS in check.sh and test.sh via go list -e -f '{{if .GoFiles}}...'), and prove with a test that a scope containing tools/rigs/* does not fail. Note: a Go file under a tagged package still changes the rigs; decide whether such a change should select anything (say so).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A scope containing tools/rigs/classsmoke (and the other tag-only packages) yields a vet and test list without them and go vet on the list does not print 'build constraints exclude all Go files'; test in tools/ci proves it; existing ciscope, shard and testsh scope tests still pass; preflight clean
<!-- AC:END -->
