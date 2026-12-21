---
id: TASK-49801
title: 'buildstamp: BUILD stamp hashes every file and symlink'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T01:17:00Z'
updated_date: '2026-12-15T20:50:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 47002000
card: "buildstamp"
branch: agent/w-buildstamp
lane: next
verified: offline
evidence: "tools/buildstamp_test.sh ok"
result: "offline-verified: tools/buildstamp_test.sh ok 2026-12-20 (hashes path, mode and content of every file and symlink); the Mac check is the next bundle build, no separate live run needed."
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

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/buildstamp_test.sh ok 2026-12-20 (hashes path, mode and content of every file and symlink); the Mac check is the next bundle build, no separate live run needed.
