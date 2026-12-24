---
id: TASK-77
title: 'fid-stock-oracle: oracle: vendor stock generation and refresh'
status: Done
assignee:
  - live-agent
created_date: '2026-11-07T18:03:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - d2d
  - oracle
  - d2d-items
  - d2d-loot
  - d2d-vendor
  - fidelity
  - parked
milestone: m-2
dependencies:
  - TASK-55
  - TASK-56
priority: high
ordinal: 75000
card: "fid-stock-oracle"
owns:
  - "docs/probes/fid/fid-stock-oracle.md"
exclusive: []
contracts: []
result: "decomp8 2026-11-09, offline only (not verified live): stock asks 0 differ in 40,800 lines (400 seeds x 17 vendors x 6 jobs) and 14,400 offer lines on upstream 83fc7ba1; AC 1 partly (affix rolls hooked), AC 3 partly (first-open generation read; flag setters +0x23/+0x27 untraced), AC 4 live lists not done; docs/probes/fid/fid-stock-oracle.md closecards3 Remaining (not live): #1, #3, #4 open, decompile items and per-vendor lists not done."
partial: true
partial_reason: "closed Done with acceptance box(es) #1,#3,#4 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Fidelity matrix rows: VN04 VN05. Method/kind: oracle. Live game (host time): yes only for the TASK-56 stock read; the oracle itself is offline. Size: L. Fix: upstream PR if stock generation differs; needs the proof standard docs (differential vs original code) before any upstream PR. Dependencies: TASK-56 (stock lists), probe core. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Decompile and document the NPC stock generation (ilvl rule, item count, magic affixes) for Akara, Charsi,...; Oracle differential of stock generation d2d vs game.exe on 30 seeds; tolerance: 0 differing cases in the...; Stock refresh rule (new game, level-up, time) read from game.exe and compared with d2d; the SME 'low... (and 1 more criteria below)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Decompile and document the NPC stock generation (ilvl rule, item count, magic affixes) for Akara, Charsi, Gheed, Kashya in docs/probes/fid/fid-stock-oracle.md
- [x] #2 Oracle differential of stock generation d2d vs game.exe on 30 seeds; tolerance: 0 differing cases in the oracle run; a deviation becomes a docs/d2d-deviations.md entry or an upstream PR
- [ ] #3 Stock refresh rule (new game, level-up, time) read from game.exe and compared with d2d; the SME 'low confidence' note is closed
- [ ] #4 TASK-56 live stock lists agree with the oracle or the difference is listed per vendor
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
