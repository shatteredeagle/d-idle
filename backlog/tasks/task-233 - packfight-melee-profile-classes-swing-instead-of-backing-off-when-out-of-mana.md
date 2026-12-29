---
id: TASK-233
title: 'packfight: melee-profile classes swing instead of backing off when out of mana'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-09T20:09:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-21
dependencies: []
priority: medium
ordinal: 178000
card: "packfight"
verified: offline
result: "merged, not verified live: offline: melee swap-instead-of-back-off rule tested offline, the live remainder was never run. Earlier result: closecards3 Remaining (live): #1 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Paladin swings in a big pack without mana; Sorceress unchanged. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
evidence: "2026-12-24 verifybatch1, tip 8c98abb7e5: not evaluated from stored logs in this batch: P2 and S2 have about 1000 / 6700 fight.tick lines but filtering mana 0 with a pack of 6 or more needs a field join not done here; stays Verify"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/resource/"
exclusive: []
contracts: []
lane: "next"
live_check: "Paladin with 0 mana in a pack of 6 or more: success = fight.tick lines show action attack (melee swing) and no back-off; Sorceress unchanged; run as an earned Paladin drain night with a mana-drained opening or a Proving Ground combat row; earned drain night (tools/night.sh, andyrecert row, writes after start 0), close rule section 4 of docs/probes/verify-matrix-2026-12-17.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paladin swings in a big pack without mana; Sorceress unchanged
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): not evaluated from stored logs in this batch: P2 and S2 have about 1000 / 6700 fight.tick lines but filtering mana 0 with a pack of 6 or more needs a field join not done here; stays Verify
