---
id: TASK-75127
title: 'dxwirelive: the golden files against a real binary'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75120
  - TASK-75123
  - TASK-75124
  - TASK-75125
priority: medium
ordinal: 69054000
card: "dxwirelive"
branch: agent/dxwirelive
lane: next
verified: U
controls: TODO
owns:
  - "tools/d2ddet/wirecheck.sh"
  - "cmd/d2ddet/wirecheck.go"
  - "cmd/d2ddet/wirecheck_test.go"
  - "docs/probes/dx-wirelive.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 10, NOW, 4 h. A private headless d2d on a private socket and data dir; no instance, no game window. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2ddet wirecheck -bin <d2d> -golden internal/d2dctl/testdata/wire starts a headless engine with the flags each file names, sends every read or clock request (writes only for files marked safe-on-fresh-hero) and compares replies by the grammar the Go tests assert, not byte for byte
- [ ] #2 it records the binary's caps and info and marks every verb of the verb map the binary answers with unknown verb
- [ ] #3 run on the pinned lab binary and recorded in docs/probes/dx-wirelive.md (binary hash, per-file pass or first differing block); golden blocks tagged U in cards dxwirepin1,2,3,4 are replaced by recorded ones in a follow-up by those files' owner (a patch in the report, no core edit from this card)
- [ ] #4 exit code 0 only when every checked block passes; real exit code read (no pipe to grep)
<!-- AC:END -->
