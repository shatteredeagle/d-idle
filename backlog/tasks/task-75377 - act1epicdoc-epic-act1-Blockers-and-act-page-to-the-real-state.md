---
id: TASK-75377
title: 'act1epicdoc: epic-act1 Blockers and act page to the real state'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T14:58:00Z'
labels:
  - docs
  - chore
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69228000
card: "act1epicdoc"
branch: agent/act1docs
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
epic: epic-act1
verify: live
verified: offline
result: Epic Blockers, Status and act page rewritten to the real state. Docs only, not verified live.
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none beyond the lab re-run of card act1rowrefresh"
owns:
  - "docs/epics/epic-act1.md"
  - "docs/act1check.md"
exclusive: []
contracts: []
evidence: "data/questboard/act1.json read; docs/epics/epic-act1.md diff; merge c240b9d5c8 of agent/act1docs on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 epic-act1 Blockers and Status match data/questboard/act1.json and the stale 12-11 REDs are named CHEATED stand-ins
- [x] #2 docs/act1check.md says which quests are optional and where Act 2 entry is recorded
- [ ] #3 Live check: none beyond the lab re-run of card act1rowrefresh (live check)
<!-- AC:END -->
