---
id: TASK-75166
title: >-
  shipwire: the launcher creates the control-socket directory with
  EnsureSocketDir and an owner check
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-19T23:07:00Z'
updated_date: '2026-12-29T20:14:00Z'
labels:
  - bot
  - bot-fix
  - lane-ship
milestone: m-12
dependencies: []
priority: high
ordinal: 69086000
card: "shipwire"
branch: agent/shipwire
lane: next
verified: U
owns:
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/main_test.go"
  - "cmd/didlebundle/enginecheck_owner_unix.go"
  - "cmd/didlebundle/enginecheck_owner_windows.go"
exclusive: []
contracts: []
result: "merged, not verified live: launcher calls EnsureSocketDir plus an owner check (Stat_t.Uid) before the shots mkdir; refusal exits exitSetup"
evidence: "go test -p 1 ./cmd/didlebundle (TestPrepareRunDir: fresh 0700, group bits refused, symlink refused); GOOS=windows go vet clean"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
dxshipcheck audit (docs/probes/dx-shipcheck.md, on main after the batch): the launcher makes the run dir 0700 only when it creates it; an existing wider dir (shared /tmp) is reused as is. EnsureSocketDir and CheckSocketDir exist in cmd/didlebundle/enginecheck.go but are not called. Owner decision D1: the product keeps shipping the control channel, this audit is its condition.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 main.go (line ~444) replaces os.MkdirAll of the run dir with EnsureSocketDir(runDir) then the shots mkdir; a refusal exits with exitSetup and the message of CheckSocketDir
- [x] #2 an owner check (Stat_t.Uid equals os.Getuid()) in a !windows file; GOOS=windows vet clean
- [x] #3 tests: a pre-existing run dir with group or other bits is refused; a symlink is refused
<!-- AC:END -->
