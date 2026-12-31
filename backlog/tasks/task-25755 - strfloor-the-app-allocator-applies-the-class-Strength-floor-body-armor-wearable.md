---
id: TASK-25755
title: 'strfloor: the app allocator applies the class Strength floor (body armor wearable)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-09T20:34:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 25627000
card: "strfloor"
no_milestone: "bug fix from the 2026-12-09 soak"
branch: agent/strfloor
lane: next
verified: U
live_check: "earned Sorceress fresh run (level.fresh-andariel-sorc-b-recert): by clvl 4 Str 12 and by clvl 8 a worn body armor in the snapshot; success = both in bot.log or the result snapshot"
board_note: "2026-12-29 Earned run 129467 (Sorc): Str +2 at clvl 2 and Quilted Armor worn at clvl 3, before clvl 8 (J on Str total). Box #3 asks an 8 h soak with hour-1 Str 12 by clvl 4 and gear shop spent > 0: not run, so the card stays Verify."
owns:
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "internal/leveler/leveler.go"
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
result: "Fixed offline, NOT verified live. allocWire.next now sets Have.Floor from leveler.ClassFloor (Sorceress Str 12): 2 table stat points shift behind the floor points; Necromancer unchanged. Tripwire gear: torso worn by clvl 8 added to macsoak. No release/features.json row: that file asserts knobs/flags only. gate_torso untouched. Live recheck: new 8 h soak, hour-1 Str 12 by clvl 4, body armor by clvl 8, gear shop spent > 0."
evidence: "merged to main, merge commit 799717d60 (board-close sweep 2026-12-17: status from the card and git, no new run) | 2026-12-24 verifybatch1, tip 8c98abb7e5: S1 night-2026-12-23-R/SXND6112 Sorceress (Earned): body armor worn at 04:25:04 ('equip: found gear worn' body armor Quilted Armor) and S2 equips body armor at 11:4x, but the final snapshot only shows str 48 at clvl 20; no log line ties Str 12 to clvl 4 or the body armor to clvl 8, so the clvl timing is not shown; stays Verify"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Root cause: the Points desk allocator (allocWire.next) built its planner input without Have.Floor, so the class Str floor only the leveler path applied never reached the app hero (pointsDecisions 1). Fix: pass leveler.ClassFloor. Done when the tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sorceress at the app preset has Str 12 after the first 2 stat points (test, 2 classes, clvl 2-6)
- [x] #2 macsoak tripwire: slot 3 worn by clvl 8, fail closed
- [ ] #3 live recheck: 8 h soak, hour-1 Str 12 by clvl 4, body armor by clvl 8, gear shop spent > 0 (not run)
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane next. Live check: earned Sorceress fresh run (level.fresh-andariel-sorc-b-recert): by clvl 4 Str 12 and by clvl 8 a worn body armor in the snapshot; success = both in bot.log or the result snapshot

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): S1 night-2026-12-23-R/SXND6112 Sorceress (Earned): body armor worn at 04:25:04 ('equip: found gear worn' body armor Quilted Armor) and S2 equips body armor at 11:4x, but the final snapshot only shows str 48 at clvl 20; no log line ties Str 12 to clvl 4 or the body armor to clvl 8, so the clvl timing is not shown; stays Verify
