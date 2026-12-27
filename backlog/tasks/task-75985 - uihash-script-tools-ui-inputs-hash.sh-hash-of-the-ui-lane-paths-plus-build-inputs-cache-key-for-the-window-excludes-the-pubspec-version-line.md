---
id: TASK-75985
title: 'uihash-script: tools/ui-inputs-hash.sh, hash of the ui-lane paths plus build inputs (cache key for the window; excludes the pubspec version line)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-27T18:55:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69442000
card: "uihash"
no_milestone: "one-package follow-up of TASK-75982 (docs/process/one-package-scope-2026-12-27.md section 6); owner approved filing 2026-12-27"
branch: agent/uihash
lane: next
verified: U
owns:
  - "tools/ui-inputs-hash.sh"
  - "tools/ui-inputs-hash_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Section 6 card A. Safe any time (unused until the cache card). Does not touch the 0.1.11 tag path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/ui-inputs-hash.sh prints one hash of the ui-lane paths from tools/lanes/lanes.tsv plus .flutter-version, pubspec.lock, ui-pins.json (pubspec version line excluded); shell test next to it; preflight clean
<!-- AC:END -->
