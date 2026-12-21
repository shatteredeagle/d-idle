---
id: TASK-74501
title: 'areadec-07: after the vault pilot: which area next, and do areas get their own card label'
status: Proposed
assignee:
  - user
created_date: '2026-12-14T20:24:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68801000
card: "areadec-07"
branch: agent/board-1220l
lane: waiting-owner
lane_note: "(b) decided no area label; (a) next area deferred until the architecture review is with the owner"
verified: U
partial: true
partial_reason: "owner answered (b) only; (a) the next area is deferred on purpose until the architecture review (R1-R3) is with the owner, so the boxes stay open"
result: "PARTLY DECIDED. (b) Cards do NOT carry an area label; the area is read from owns: through tools/areas/area.py of (owner, 2026-12-20, chat, on the coordinator recommendation). (a) The next area to close is DEFERRED until the architecture review documents are with the owner, because that review covers the same module-surface question and the new hero lane moves area boundaries; no decisions.md entry yet (written when (a) is decided)."
owns:
  - "docs/research/areas-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: OPEN, waits for the owner; not needed before the pilot record exists. Questions: (a) the next area to close. Recommendation: bot/plan (8,441 lines, compiles against 25 packages, the tables every build card edits), then bot/nav; bot/quests only after the board types the run loop uses are behind a narrower surface (2,011 references today). (b) Should cards carry an area label (area-vault ...) beside the lane label? Recommendation: not yet; the closed label set would grow by seven or more, and the area is already readable from owns: through tools/areas/area.py of. Decide with the pilot record. Evidence: proposal sections 7 and 8. Done when: the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
