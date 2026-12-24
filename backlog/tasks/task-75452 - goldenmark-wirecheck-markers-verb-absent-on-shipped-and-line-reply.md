---
id: TASK-75452
title: 'goldenmark: wirecheck markers verb-absent-on-shipped and line-reply'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T21:39:00Z'
labels:
  - d2d
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69245000
card: "goldenmark"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/goldenmark
lane: next
verify: live
verified: offline
result: "done: wirecheck markers [verb-absent-on-shipped] and [line-reply], 6 raw items fixtures; tools/d2ddet/wirecheck.sh exit 0 on the shipped default and on d2d.cmdfeed-ff1c0d9c-clean-linuxbuild (worker host, nice 19, 2026-12-22); boundary check unticked"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "tools/d2ddet/wirecheck.sh exit 0 on the shipped default and on d2d.cmdfeed-ff1c0d9c-clean-linuxbuild at the boundary"
controls: "1 claim: wirecheck exits 0 on the shipped default and on the runner line candidate (label: mechanics, no gameplay claim). 2 event: wirecheck prints 'every checked block passes'; no engine start is VOID. 3 hero: fresh Sorceress, --no-save, seed 1, no writes. 4 gear: the class start kit, no drops. 5 seeds: seed 1, one run per engine. 6 engines: shipped = d2d.current (sha in the wirecheck.sh header), candidate = d2d.cmdfeed-ff1c0d9c-clean-linuxbuild; cmd/d2ddet at the branch tip. 7 host: worker host, nice 19, one engine at a time, load1 checked first. 8 judge: the d2ddet exit code. 9 can fail: a unit test removes the marker and a header key and sees the compare fail. 10 rule: exit 0 on both is a pass; a nonzero exit is listed block by block, not waved through."
owns:
  - "cmd/d2ddet"
  - "internal/d2dctl/testdata/wire"
exclusive: []
contracts: []
evidence: "go test -p 1 ./cmd/d2ddet ./internal/d2dctl; tools/d2ddet/wirecheck.sh twice, exit code 0 each; merge a4a89faf26 of agent/goldenmark on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wirecheck handles [verb-absent-on-shipped] (pass if refused or ok) and [line-reply] (items headers by grammar and count), tests with six raw replies
- [x] #2 golden blocks hash, events-since-0 and items-recorded carry the new markers
- [ ] #3 Live check: tools/d2ddet/wirecheck.sh exit 0 on the shipped default and on d2d.cmdfeed-ff1c0d9c-clean-linuxbuild at the boundary (live check)
<!-- AC:END -->
