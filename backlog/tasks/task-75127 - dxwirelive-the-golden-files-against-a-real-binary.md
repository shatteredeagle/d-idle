---
id: TASK-75127
title: 'dxwirelive: the golden files against a real binary'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
updated_date: '2026-12-22T04:05:00Z'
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
controls: "claim: golden wire blocks answered in the same grammar by the pinned lab binary, V for blocks sent, nothing about write verbs; event: engine reaches screen=ingame, no start is exit 2 VOID; hero: fresh Sorceress seed 1 --no-save no writes; gear: free (starting kit); seeds: free (one engine start per file, n=1, no statistics); engine: d2d line didle/rebase-20261208 build e882f88b sha256 a176430d25274ac4c25e217487b42dc084632654c10d268bfd80c5e6947d294a; clock: free (3 min start cap only), nice 19, one engine; judge: d2ddet wirecheck exit code; can fail: seen RED on hash, events, quest and step-free-running blocks, fake-engine test expects exit 1; rule: exit 0 needed, each failing block listed in docs/probes/dx-wirelive.md"

owns:
  - "tools/d2ddet/wirecheck.sh"
  - "cmd/d2ddet/wirecheck.go"
  - "cmd/d2ddet/wirecheck_test.go"
  - "docs/probes/dx-wirelive.md"
exclusive: []
contracts: []
result: "d2ddet wirecheck built and run once, verified live on the pinned lab binary a176430d (headless, one engine): 61 blocks pass, 18 differ (no hash, events or quest verb, lockstep on payload, several row shapes), 108 write blocks and 8 other-configuration blocks not sent. Exit 1. Golden-block replacement is a patch for the files' owners."
evidence: "labrun (worker host) -- tools/agentrun.sh dxwirelive --ttl 900 -- tools/d2ddet/wirecheck.sh -> exit 1 (docs/probes/dx-wirelive.md); go test -count=1 -p 1 ./cmd/d2ddet ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 10, NOW, 4 h. A private headless d2d on a private socket and data dir; no instance, no game window. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2ddet wirecheck -bin <d2d> -golden internal/d2dctl/testdata/wire starts a headless engine with the flags each file names, sends every read or clock request (writes only for files marked safe-on-fresh-hero) and compares replies by the grammar the Go tests assert, not byte for byte
- [x] #2 it records the binary's caps and info and marks every verb of the verb map the binary answers with unknown verb
- [x] #3 run on the pinned lab binary and recorded in docs/probes/dx-wirelive.md (binary hash, per-file pass or first differing block); golden blocks tagged U in cards dxwirepin1,2,3,4 are replaced by recorded ones in a follow-up by those files' owner (a patch in the report, no core edit from this card)
- [x] #4 exit code 0 only when every checked block passes; real exit code read (no pipe to grep)
<!-- AC:END -->
