---
id: TASK-216
title: 'ready-audit: live read of Player.Resist on Nightmare and Hell characters'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-09T14:27:00Z'
labels:
  - docs
  - probe
  - fidelity
  - lane-lab
milestone: m-25
dependencies: []
priority: medium
ordinal: 165000
card: "ready-audit"
owns:
  - "docs/probes/ready-audit.md"
exclusive: []
contracts: []
lane: parked
lane_note: "Nightmare and Hell reads: no Nightmare or Hell hero is played (docs/nightmare-campaign.md OFFLINE ONLY) and epic-nightmare TASK-949 waits for Normal. Unpark when Normal is complete (TASK-948) or a Nightmare hero is played; the TODO in internal/combat/hard.go stays."
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Source: docs/research/player-power.md Part 3.4 (TASK-214 follow-up). Does Player.Resist include the difficulty penalty? Done when the live read is recorded and the TODO in internal/combat/hard.go is resolved.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live read of Player.Resist on a Nightmare and a Hell character (zero setup writes) settles whether it includes the penalty; result in docs/probes/; resolves the TODO in internal/combat/hard.go
- [ ] #2 Build flexibility: checks, floors and boss rows are data (per class and difficulty), no class or skill literal in Go; tests run with Paladin and Sorceress; an unknown class or table is an error naming it
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: parked: Nightmare and Hell reads: no Nightmare or Hell hero is played (docs/nightmare-campaign.md OFFLINE ONLY) and epic-nightmare TASK-949 waits for Normal. Unpark when Normal is complete (TASK-948) or a Nightmare hero is played; the TODO in internal/combat/hard.go stays.
<!-- SECTION:NOTES:END -->
