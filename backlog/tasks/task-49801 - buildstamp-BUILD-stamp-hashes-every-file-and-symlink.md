---
id: TASK-49801
title: 'buildstamp: BUILD stamp hashes every file and symlink'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T01:17:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 47002000
card: "buildstamp"
branch: agent/w-buildstamp
lane: next
verified: U
owns:
  - "tools/buildstamp.sh"
  - "tools/buildstamp_test.sh"
  - "tools/macapp.sh"
  - "tools/macapp_test.sh"
  - "cmd/didleapp/install.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/buildstamp.sh hashes all files and symlinks (path, mode, content, link target) in sorted order
- [x] #2 buildstamp_test.sh covers repeat, bin-only change, symlink target, order independence
<!-- AC:END -->
