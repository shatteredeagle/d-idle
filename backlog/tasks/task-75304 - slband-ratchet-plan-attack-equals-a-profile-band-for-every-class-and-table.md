---
id: TASK-75304
title: 'slband-ratchet: plan attack equals a profile band for every class and table'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
size: S
ordinal: 69176000
card: "slband-ratchet"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/slband-ratchet
lane: next
verified: U
result: "test merged, not verified live: TestBandRatchet walks the 19 main_attack builds (7 classes); 14 plan/profile gaps listed in knownGaps with reasons; barbband and drustartband-hero pairs do not appear in main_attack builds (they live in sololeveling tables)"
partial: true
partial_reason: 'live box open: lane-lab metric read after the closing cards merge'
live_check: "lane-lab: metric of the card read on the next arm group"
evidence: "merge 2ceaf76f3e of agent/slband-ratchet on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
owns:
  - "internal/combat/bandratchet_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 10; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Plan and profile disagree: Barbarian 6 points in Double Swing at clvl 11 never cast before clvl 18 (BARB 3), Necromancer `summoner` has Corpse Explosion in the plan but one Teeth band in the profile (NEC a, planner shadow `agree=false`), Druid Firestorm vs Molten Boulder (DRU 8). The Sorceress `novaband_test.go` already ratchets one pair. One test iterating all `build-*.json` `main_attack` against profile bands for the five classes (synthesis card 10).

Metric: the test fails on today's `summoner`, Barbarian and Druid pairs (list them in the test as known gaps with the card that closes each) and passes after barbband, necroband and drustartband-hero.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: New file `internal/combat/bandratchet_test.go`; copy the helper pattern of `internal/combat/novaband_test.go` (`tableBought`, `LookupProfile`, `pr.AttackNames`). Test only: no data or code change.

Done when: the test is committed, `go vet ./internal/combat` is clean, the live box is a lane-lab read after the closing cards merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `go test -count=1 -p 1 ./internal/combat -run TestBandRatchet` passes: for every `internal/plandata/build-*.json` with a `main_attack`, the plan attack at each clvl (`gear.MainAttackAt`) is a band of the class profile (`LookupProfile`) or the pair is in a `knownGaps` map; covers all five classes (the two-build rule is met by the five classes).
- [x] #2 The test FAILS when a known gap is removed from `knownGaps` while it still disagrees (summoner Corpse Explosion vs one Teeth band, Barbarian Double Swing, Druid Firestorm vs Molten Boulder) and FAILS when a gap in the map now agrees, so each fix must delete its line; each map entry names the closing card (necroband TASK-75217, barbband TASK-75208, drustartband-hero TASK-75307).
- [ ] #3 Live check (lane-lab): metric of the card read on the next arm group
<!-- AC:END -->
