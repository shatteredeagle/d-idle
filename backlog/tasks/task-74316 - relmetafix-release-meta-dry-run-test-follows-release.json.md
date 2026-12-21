---
id: TASK-74316
title: 'relmetafix: release-meta dry-run test follows release.json'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T14:43:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68720000
card: "relmetafix"
no_milestone: "CI hotfix"
branch: agent/relmetafix
lane: next
verified: offline
result: "test derives tag from release.json, mismatch negative kept; red on old main test, green here; verified locally, not live Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
evidence: "merge commit 1eebb74bd6. Closed 2026-12-20 (backlog cleanup verify6): tooling or shell change proven by its own offline test; no game involved"
owns:
  - "tools/didle-release-meta_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: main CI red, test hard-coded didle-v0.1.6. Done when: test follows release.json.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle-release-meta_test.sh derives the tag from release/release.json and keeps a mismatched-tag negative case
<!-- AC:END -->
