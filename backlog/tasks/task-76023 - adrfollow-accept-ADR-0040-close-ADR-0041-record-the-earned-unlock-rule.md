---
id: TASK-76023
title: 'adrfollow: accept ADR 0040, close ADR 0041, record the earned-unlock rule'
status: Done
assignee:
  - user
created_date: '2026-12-27T21:19:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69448000
card: "adrfollow"
no_milestone: "owner decision record"
branch: agent/adrfollow
lane: next
verified: U
result: "ADR 0040 accepted, ADR 0041 superseded, two decisions lines added; docs only, not verified live"
evidence: "git diff of docs/adr/0040, docs/adr/0041 and docs/decisions.md on this branch; tools/preflight-local.sh clean"
allow-adr: true
owns:
  - "docs/decisions.md"
  - "docs/adr/0040-quest-auto-start-at-andariel.md"
  - "docs/adr/0041-play-time-cap-ab.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:28'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-27 (popups, relayed by the coordinator): ADR 0040 accepted; ADR 0041 (cap A/B) closed, superseded by the 30 minute default of card capdefault; earned-unlock rule ratified except respec.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ADR 0040 status accepted, ADR 0041 status superseded, decisions.md carries the lines
<!-- AC:END -->
