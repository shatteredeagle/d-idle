---
id: TASK-75342
title: 'slband-sltables: bandratchet covers the sololeveling tables'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T03:06:00Z'
updated_date: '2026-12-22T05:50:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-75304
priority: low
ordinal: 69207000
card: "slband-sltables"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/slband-sltables
lane: next
verify: live
verified: U
result: "merged, not verified live: bandratchet_test.go TestBandRatchetSL walks the 32 build-sololeveling_*.json tables (card said 34, the directory holds 32), derives the plan attack from rows (most points among attack-kind skills) plus one audit override (druid_start Molten Boulder 6-12), 17 gaps listed in slKnownGaps; Barbarian Double Swing TASK-75208 and Druid Molten Boulder TASK-75307 named; no data change"
evidence: "go test -p 1 -count=1 ./internal/combat; go vet ./internal/combat"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: metric of the card read on the next arm group"
owns:
  - "internal/combat/bandratchet_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Extends TASK-75304 (bandratchet_test.go, merged or about to) to the sololeveling tables. Problem: the 34 build-sololeveling_*.json files carry no main_attack key (gear.MainAttackAt in internal/gear/gear.go:434 reads that key). Plan-attack source to read and decide: the per-clvl skill allocation in each file's rows (first attack skill with points at that clvl), the file's combat key (names the profile in internal/combat/classdata/profiles.json) and the audit docs docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md (BARB 3, DRU 8). This card derives the attack from rows inside the test; adding a main_attack key to the plan files is a separate card that owns them. TASK-75208 and TASK-75307 close the Barbarian and Druid entries. Test only, no data change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bandratchet_test.go also walks every internal/plandata/build-sololeveling_*.json (none has main_attack), takes the plan attack per clvl from the source named in the description, and compares it to the profile bands named by the file's combat key; unmatched pairs sit in knownGaps with the closing card
- [x] #2 knownGaps has entries for Barbarian Double Swing (TASK-75208) and Druid Firestorm vs Molten Boulder (TASK-75307); the test fails when a gap now agrees or a new gap appears; two builds of different classes run (AGENTS.md Build flexibility)
- [ ] #3 Live check: lane-lab: metric of the card read on the next arm group (live check)
<!-- AC:END -->
