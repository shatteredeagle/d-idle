---
id: TASK-75385
title: 'wirefix: replace the differing golden wire blocks, wire the wirecheck verb'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T15:23:00Z'
updated_date: '2026-12-22T23:15:00Z'
labels:
  - d2d
  - chore
  - lane-lab
milestone: m-8
dependencies: []
priority: medium
ordinal: 69229000
card: "wirefix"
branch: agent/wirefix
lane: next
verify: live
verified: U
result: "done: wirecheck verb wired, 2 blocks replaced in place, 11 superseded by recorded.txt (19 recorded V blocks), 5 verb-absent marked; tools/d2ddet/wirecheck.sh exit 0 on the worker host against the lab default binary (V, run of 2026-12-22); not merged yet"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "tools/d2ddet/wirecheck.sh on the worker host against the lab default binary, exit code 0 or the remaining blocks listed as classified"
owns:
  - "cmd/d2ddet"
  - "internal/d2dctl/testdata/wire"
  - "docs/probes/dx-wirelive.md"
exclusive: []
evidence: "labrun worker host -- tools/agentrun.sh wirefix --ttl 900 -- tools/d2ddet/wirecheck.sh: exit code 0 (docs/probes/dx-wirelive.md, second run)"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of dxwirelive (TASK-75127). The wirecheck finds 17-18 golden blocks that differ from the real binary (list: docs/probes/dx-wirelive.md, 'Differing blocks'; the hash, events and quest verbs are missing from that binary, so for those the doc may classify instead of replace). Golden files: internal/d2dctl/testdata/wire (cards dxwirepin1 to 4; their tests stay green). Part of the job is wiring the verb: add case wirecheck in cmd/d2ddet/main.go and remove the init() hook. A run needs the worker host, one headless engine, nice 19; no game window. Tags V, S, U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the 18 golden blocks that dx-wirelive.md lists as differing (lockstep.txt, reads.txt, input.txt, vault.txt) are replaced by blocks recorded from the real binary, tags U or S raised to V where recorded; files taken over from cards dxwirepin1 to 4 (TASK-75120, 75123, 75124, 75125)
- [x] #2 write-verb blocks that a prepared state allows carry a '# wirecheck: ... safe-on-fresh-hero' header (the exact header syntax is read from cmd/d2ddet/wirecheck.go)
- [x] #3 cmd/d2ddet/main.go has a case "wirecheck" calling wirecheckMain(os.Args[2:], os.Stdout, os.Stderr) and the init() hook in wirecheck.go is deleted; go vet and go test -p 1 ./cmd/d2ddet ./internal/d2dctl pass, GOOS=windows go vet ./internal/d2dctl clean
- [x] #4 tools/d2ddet/wirecheck.sh exits 0 against the lab default binary (sha256 a176430d25274ac4c25e217487b42dc084632654c10d268bfd80c5e6947d294a, line didle/rebase-20261208, see docs/probes/dx-wirelive.md) or docs/probes/dx-wirelive.md lists each remaining differing block with its class
- [ ] #5 Live check: tools/d2ddet/wirecheck.sh on the worker host against the lab default binary, exit code 0 or the remaining blocks listed as classified (live check)
<!-- AC:END -->
