---
id: TASK-74540
title: >-
  necrocaps2: replace the U summon caps in the Necromancer profile with
  skills.txt values
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-15T05:13:00Z'
updated_date: '2026-12-15T22:40:00Z'
labels:
  - bot
  - chore
  - lane-hero
milestone: m-6
dependencies: []
priority: medium
ordinal: 68815000
card: "necrocaps2"
branch: agent/necrocaps2
lane: parked
verified: U
evidence: "offline plandata/combat tests per the card; no earned run exists for this class ; earlier: offline plandata/combat tests per the card; no earned run exists for this class ; earlier: merged via queue #3335 (commit 09a16e4, 2026-12-15); not verified live"
lane_note: "Live check waits for the class to open: the first class green in Act 1 opens the freeze for the other classes (Paladin first; Barbarian/third class frozen, AGENTS.md Freeze). Offline: plandata/combat tests pass."
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/"
exclusive: []
contracts: []
result: "merged, not verified live. Caps now Raise Skeleton 12, Raise Skeletal Mage 12, Revive 30 = petmax at skill level 30 (hard 20 + 10 gear, owner decision) (skills.txt lines 72, 82, 97), tagged V in profiles.json; was 12/4/8 U. Build-specific: necromancer necro blocks only (data in profiles.json). | Cleanup 2026-12-20 (bclean-verify7): Necromancer summon caps: merged data change, tests pass; live check parked, only Paladin and Sorceress are supported classes (docs/releases/0.1.10.md) | Cleanup 2026-12-20 (bclean-verify7): Necromancer summon caps: merged data change, tests pass; live check parked, only Paladin and Sorceress are supported classes (docs/releases/0.1.10.md)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: summon caps (12/4/8) are tagged U (default-tables-five-classes-2026-12.md T1b, review gap 10). Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each necromancer summons max value is read once from Skills.txt and tagged V with the file and row
- [x] #2 go test -count=1 -p 1 ./internal/combat passes
<!-- AC:END -->
