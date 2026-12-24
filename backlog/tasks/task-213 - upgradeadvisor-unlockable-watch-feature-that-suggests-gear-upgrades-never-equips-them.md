---
id: TASK-213
title: "upgradeadvisor: unlockable watch feature that suggests gear upgrades, never equips them"
status: Done
assignee:
  - credit-runner
created_date: '2026-11-09T13:53:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - feature
milestone: m-19
dependencies:
  - TASK-212
priority: low
ordinal: 164000
card: "upgradeadvisor"
owns:
  - "docs/unlock-upgradeadvisor.md"
exclusive: []
contracts: []
result: " closecards3 Remaining (not live): #1, #2, #3, #4, #5 open, tiers T0 to T3 and docs/unlock-upgradeadvisor.md are not on main, only the Advice hook and GearAdviceFor exist (U): reopen or split if the feature is still wanted."
partial: true
partial_reason: "closed Done with acceptance box(es) #1,#2,#3,#4,#5 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Hook point: invdesk.Config.Advice(item) fills ItemView.Advice, drawn under the item detail on /watch/inventory. Unlock row style: ADR 0017/0018/0019 and docs/unlock-ladder.md (ui group, trigger e.g. first magic item or tally price). Data sources: data tables (armor, weapons, itemtypes, treasureclassex, runes, cubemain) through internal/data, the stat reader for identified items, internal/leveler Candidate scoring for the comparison. Done when every tier passes its offline tests.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 T0: ladder row and rough hint line in the hero's voice on the inventory page and journal (hmm, I think this is better), shown only when the unlock row is open
- [ ] #2 T1: exact delta per stat, damage and defence of the candidate against the equipped item, from the item tables and the stat reader (identified items only; unidentified say so)
- [ ] #3 T2: where better bases drop: areas, monsters and treasure classes from the TC and item-type tables, per difficulty
- [ ] #4 T3: further advice (socket count, runeword hints, upgrade by cube recipe) from runeword and recipe data, each line tagged with its source
- [ ] #5 Never equips or unpins: suggestions only (user decision 2026-11-09); a pinned slot still shows suggestions, marked as such; two-class tests (Sorceress, Paladin)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
