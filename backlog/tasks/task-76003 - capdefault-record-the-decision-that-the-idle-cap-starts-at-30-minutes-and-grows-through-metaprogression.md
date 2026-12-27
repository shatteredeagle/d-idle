---
id: TASK-76003
title: 'capdefault: record the decision that the idle cap starts at 30 minutes and grows through metaprogression'
status: Done
assignee:
  - user
created_date: '2026-12-27T20:46:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69447000
card: "capdefault"
no_milestone: "owner decision record"
branch: agent/capdefault
lane: next
verified: U
result: "decision line added to docs/decisions.md; docs only, not verified live"
evidence: "git diff of docs/decisions.md on this branch (one line added); tools/preflight-local.sh clean"
allow-adr: true
owns:
  - "docs/decisions.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 20:52'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-27 (relayed by the coordinator): the play-time (idle) cap starts at 30 minutes and is raised through metaprogression (unlocks). Supersedes the 60 minute default of ADR 0036 item 6 and the tester default of ADR 0041 (A/B 60 min vs 8-12 h); the cap stays a data knob. What raises it and by how much is the parked unlock ladder, not decided here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md carries the one-line entry (owner decision 2026-12-27)
<!-- AC:END -->
