---
id: TASK-1141
title: 'navdodge: Barracks return opens the door toward the unproven strip; missile-dodge evidence says why nothing fired'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T11:58:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-16
dependencies: []
priority: high
ordinal: 540000
card: "navdodge"
owns:
  - "internal/nav/"
  - "internal/combat/"
  - "tools/provingground/scenarios/navexit.json"
  - "tools/provingground/scenarios/evidence.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
result: "NOT verified live. Barracks (TASK-1102): no door was ever looked for toward an UNPROVEN strip (openGateDoor needs a proven gate), so a hero shut in by a door had cands 0; ExitTo now opens it (TestExitToOpensTheDoorTowardAnUnprovenStrip, fails before); S that doors are the lab cause, the no-gate line now says pos, reach, closedDoors, scan. The warp 38 64 lay outside the lab grid (30 or 35 tiles wide, V) and is removed. Missile dodge (TASK-1136): Gloam rows are willowisplightningbolt and chainlightning (V tables), the kind match holds; U which gate drops them, new outcomes seen-far, seen-no-cast, seen-other-kind say it. Nothing build-specific; no new knob. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: LIVE nav.barracks-return and evid.missile-dodge GREEN on the lab (Paladin and Sorceress)."
partial: true
partial_reason: "merged on origin/main (3b9260e75 Merge agent/navdodge: navdodge: ExitTo door toward); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #4 LIVE: nav.barracks-return and evid.missile-dodge GREEN on the lab (Pal"
merge_hash: "3b9260e75"
lane: "later"
live_check: "lab: tools/provingground/run.sh -id nav.barracks-return,evid.missile-dodge -class Paladin -seed 11, then Sorceress; success: both GREEN, the no-gate line prints pos, reach, closedDoors, scan."
lane_note: "kept in Verify: live check still wanted: nav.barracks-return and evid.missile-dodge not rerun on the fix; the earned Paladin run reaches and kills the Smith (Barracks) but does not exercise the unproven-strip door case."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Follow-up of TASK-1102 and TASK-1136 (lab-night-results-2026-11-28c). Done when the offline criteria hold; the lab rerun decides the two S causes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A must-fail unit test covers a hero shut off from the unproven strip by a door (two classes)
- [x] #2 nav.barracks-return no longer warps outside the lab grid; the no-gate line carries pos, reach, closedDoors, scan
- [x] #3 missileDodge writes an evidence line when listed missiles do not trigger it, tested on two builds
- [ ] #4 LIVE: nav.barracks-return and evid.missile-dodge GREEN on the lab (Paladin and Sorceress)
<!-- AC:END -->
