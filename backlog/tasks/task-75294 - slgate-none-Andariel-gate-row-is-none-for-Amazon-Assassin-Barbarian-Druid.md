---
id: TASK-75294
title: 'slgate-none: Andariel gate row is none for Amazon, Assassin, Barbarian, Druid,'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T18:08:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69167000
card: "slgate-none"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/slgate-none
lane: next
ship: on
evidence: "go test -p 1 -count=1 -short ./internal/plandata (TestActGateRowsAreNoneForAllClasses, TestActGateClvl11OnePotionReadyFiveClasses, TestActGateAndarielLevelNone); effcfg --app hash 63982604183e set in release/gates.json; merge 2c8b0dfd1d of agent/slgate-none on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
verified: U
result: "merged, not verified live: Andariel gate row is none (level 1, kitLevel 18, 1 potion, no torso, no life/antidote/weapon floor, not provisional) for Amazon, Assassin, Barbarian, Druid and Necromancer, each its own class row; plandata tests cover all seven classes and a clvl 11 hero with one potion reads ready for the five"
live_check: "lane-lab: the first earned recert run per class shows the gate reading ready at clvl 11 (card slclassrecert-data)."
owns:
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/bot/andplan_test.go"
  - "release/gates.json"
  - "internal/watch/herostrip_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 3; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling tests no level and no door kit (`Globals.js:255-259`, `!me.andariel` only; BARB E6, DRU E5/E6, NEC c, ASS E7). Ours: Necromancer 18 provisional, Barbarian 16/15 with life 260, 6 potions, torso, 3 antidotes and two weapons (`internal/plandata/actgates.json:14-17,32`); Amazon, Assassin, Druid read the archetype row (AMA 7, ASS 6, DRU 6). Paladin and Sorceress are already none (owner 2026-12-17/18). Shape for all five: level 1, `kitLevel` 18, potions 1, torso false, no life floor, no antidote count, `provisional` removed; board knob `quests.andarielGateLevel` (11) stays as the floor (synthesis conflict 5, 6: Assassin gets its own row, `data/questboard/families.json` is not touched).

Metric: `actgates` golden test on two classes; a clvl 11 hero with one potion reads ready for each of the five classes; first-attempt clvl in the recert runs.

Owner decision D1: docs/decisions.md line of 2026-12-21 (owner popup, card sldec).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): the first earned recert run per class shows the gate reading ready at clvl 11 (card slclassrecert-data).
<!-- AC:END -->
