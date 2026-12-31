---
id: TASK-75357
title: 'silentsorc-bot: a build file with no class is an error, not a Sorceress'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T13:57:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69216000
card: "silentsorcb"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
lane: next
verified: offline
verify: live
live_check: "d2bot starts with each shipped build file and reaches the build table without a class error"
branch: agent/silentsorc-bot
owns:
  - "internal/leveler/build.go"
  - "internal/leveler/build_test.go"
exclusive: []
contracts: []
result: ParseBuild errors naming the build when class is empty (no Sorceress default); merged, not verified live
evidence: "go test -p 1 ./internal/leveler; short tests of bot agency reach plandata points buildfile pass; TestParseBuildNeedsClass, TestEveryBuildFileHasClass; merge 2c1c245876 of agent/silentsorc-bot on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): go test -count=1 -run 'TestEveryBuildFileHasClass|TestParseBuildNeedsClass' ./internal/leveler ok (table test over every shipped build file); merge 2c1c245876"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-3 and AGENTS.md Build flexibility (never fall back silently to the Sorceress). Sister cards for the lab and ship lanes: silentsorcl, silentsorcs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/leveler/build.go no longer sets class sorceress for an empty class: LoadBuild returns an error that names the build
- [x] #2 Test: empty class errors for the default Sorceress file and a Paladin file; every build file in the repo still loads
- [x] #3 Live: an earned run loads every shipped build file (checked offline by TestEveryBuildFileHasClass; live proof left to the lab)
<!-- AC:END -->
