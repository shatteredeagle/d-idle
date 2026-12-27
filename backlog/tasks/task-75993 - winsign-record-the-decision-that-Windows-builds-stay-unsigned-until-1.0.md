---
id: TASK-75993
title: 'winsign: record the decision that Windows builds stay unsigned until 1.0'
status: Done
assignee:
  - user
created_date: '2026-12-27T19:24:00Z'
labels:
  - lane-ops
  - docs
  - chore
dependencies: []
priority: low
ordinal: 69446000
card: "winsign"
no_milestone: "owner decision record"
branch: agent/winsign
lane: next
verified: U
result: "decision line added to docs/decisions.md; docs only, not verified live"
evidence: "git diff of docs/decisions.md on this branch (one line added); tools/preflight-local.sh clean"
allow-adr: true
owns:
  - "docs/decisions.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 19:30'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-27 (relayed by the coordinator): Windows builds are not Authenticode-signed until 1.0. Amends ADR 0032 D7 (signing deferred until the Windows build exists): now deferred until 1.0. Done when the one-line index entry is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md carries the one-line entry (owner decision 2026-12-27, amends ADR 0032 D7)
<!-- AC:END -->
