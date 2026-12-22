---
id: TASK-75357
title: 'silentsorc-bot: a build file with no class is an error, not a Sorceress'
status: Proposed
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
branch: agent/silentsorcb
lane: next
verified: U
owns:
  - "internal/leveler/build.go"
  - "internal/leveler/build_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review Q2-3 and AGENTS.md Build flexibility (never fall back silently to the Sorceress). Sister cards for the lab and ship lanes: silentsorcl, silentsorcs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/leveler/build.go no longer sets class sorceress for an empty class: LoadBuild returns an error that names the build
- [ ] #2 Test: empty class errors for the default Sorceress file and a Paladin file; every build file in the repo still loads
<!-- AC:END -->
