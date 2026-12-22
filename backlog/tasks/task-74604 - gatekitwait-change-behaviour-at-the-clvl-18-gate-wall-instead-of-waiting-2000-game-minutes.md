---
id: TASK-74604
title: >-
  gatekitwait: change behaviour at the clvl 18 gate wall instead of waiting 2000
  game minutes
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T15:27:00Z'
updated_date: '2026-12-16T16:21:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-16
dependencies: []
priority: medium
ordinal: 68858000
card: "gatekitwait"
branch: agent/gatekitwait
lane: next
verified: live
owns:
  - "internal/bot/actgate.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates_test.go"
  - "internal/bot/actgate_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. After wall.minutes (120, data) at the level gate with gold under 100 the board's Andariel gate drops the potion floor to 3 and the body-armour item; the level never relaxes. Gold farming not added (the gate is relaxed instead). Thresholds are U guesses (120 game min, gold <=100, potion floor 3); not measured. | Cleanup 2026-12-20 (bclean-verify7): `act gate wall` fired 5 times in each of seeds 6108 and 6109 (potion floor lowered at the clvl wall); effect on the outcome is not read | Cleanup 2026-12-20 (bclean-verify7): `act gate wall` fired 5 times in each of seeds 6108 and 6109 (potion floor lowered at the clvl wall); effect on the outcome is not read"
evidence: "earned Paladin 6108 and 6109, night-2026-12-16 (Earned, writes 0, pin 0a1ffffab); docs/probes/earned-andariel-fixes-2026-12-17.md section 3 ; earlier: earned Paladin 6108 and 6109, night-2026-12-16 (Earned, writes 0, pin 0a1ffffab); docs/probes/earned-andariel-fixes-2026-12-17.md section 3 ; earlier: go test -p 1 ./internal/plandata; go test -run ActGateWall ./internal/bot (Paladin and Sorceress); owns: widened by the bot lane lead with coordinator approval 2026-12-16 (three lane-bot paths)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md (ranked proposals; all U until tried). Proposal 5: seed 6100 sat at clvl 18 with gate_potions 6 and gold 0 and went VOID (2.7 wall hours). The owner kept the Act 1 gate definition: change the behaviour at the wall, not the gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 after N game minutes at the gate with gold 0 the bot farms gold in a safe field or lowers the potion floor, N in data
- [x] #2 test on two builds; result says merged, not verified live unless an earned run exists
<!-- AC:END -->
