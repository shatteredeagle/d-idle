---
id: TASK-25755
title: 'strfloor: the app allocator applies the class Strength floor (body armor wearable)'
status: Done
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
verified: "live"
live_check: "earned Sorceress fresh run (level.fresh-andariel-sorc-b-recert): by clvl 4 Str 12 and by clvl 8 a worn body armor in the snapshot; success = both in bot.log or the result snapshot"
owns:
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "internal/leveler/leveler.go"
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
exclusive: []
contracts: []
result: "VERIFIED LIVE 2026-12-29 (E1 level.fresh-act2-sorc Sorceress seed 129467, pin 5abf9befd2, Earned, direct run, out ~/.cache/andyrecert/exp-e1-fresh-2026-12-29): Str +2 at clvl 2 and Quilted Armor worn at clvl 3, well before clvl 8 (lane-bot read the log; Str total counted from +1 str lines, tag J)."
evidence: "bot log of run 129467, read by lane-bot with a Sonnet worker"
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
