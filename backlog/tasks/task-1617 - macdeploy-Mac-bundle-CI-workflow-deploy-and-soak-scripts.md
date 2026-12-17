---
id: TASK-1617
title: 'macdeploy: Mac bundle CI workflow, deploy and soak scripts'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T13:41:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 732000
card: "macdeploy"
no_milestone: "follows the macrelease line"
branch: agent/macdeploy
lane: next
verified: U
owns:
  - ".github/workflows/didle-mac-bundle.yml"
  - "tools/macdeploy.sh"
  - "tools/macsoak.sh"
  - "tools/macdeploy_test.sh"
  - "docs/standalone-macos.md"
exclusive: []
contracts: []
result: "Workflow, tools/macdeploy.sh, tools/macsoak.sh (dry-run test passes) and the docs section written. CI run NOT done: a new workflow can only be dispatched after it is on main. Fallback bundle assembled on the worker host with the same commands (all 7 Mach-O files arm64, min macOS 15.0, ad hoc signature blob present); codesign --verify and didle --version smoke U (need macOS). Not verified live."
evidence: "worker host: go run ./release/machocheck ok on 7 files; tools/macdeploy_test.sh ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants a Mac build ready for the two Mac minis. Done when: the workflow can be dispatched without a tag, the scripts and docs exist, and a CI run is verified.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 workflow didle-mac-bundle.yml builds the darwin-arm64 bundle as a run artifact, no tag/release
- [x] #2 tools/macdeploy.sh and tools/macsoak.sh with --dry-run and a dry-run test
- [x] #3 docs/standalone-macos.md Deploy to a Mac mini section
- [ ] #4 CI run green and artifact verified (live; needs the workflow on the default branch)
<!-- AC:END -->
