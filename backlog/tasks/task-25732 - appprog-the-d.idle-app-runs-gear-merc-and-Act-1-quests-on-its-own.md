---
id: TASK-25732
title: 'appprog: the d.idle app runs gear, merc and Act 1 quests on its own'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T14:03:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-16
dependencies: []
priority: medium
ordinal: 25615000
card: "appprog"
branch: agent/appprog
lane: next
verified: U
result: "App preset now sets resource.gearDecisions, resource.pointsDecisions, leveler.gearScore, quests.autoAll (new, lab default 0), quests.autoGapMin 10, quests.autoDayCap 24; offline tested for two classes, lab defaults golden-tested; NOT verified live (8 h Linux soak needed)."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/playertuning_test.go"
  - "internal/env/tuning_quests.go"
  - "internal/questboard/auto.go"
  - "internal/questboard/desk.go"
  - "internal/questboard/auto_test.go"
  - "internal/bot/questauto.go"
  - "docs/knobs.md"
  - "data/darklaunch/"
  - "docs/releases/0.1.6.md"
  - "CHANGELOG.md"
exclusive: []
contracts: []
knob:
  - "quests.autoAll"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 0.1.6 Linux soak stalled at clvl 13 (def 6, no merc, no quests) because resource.gearDecisions and the quest board need the player. Done when: the d.idle app preset (dIdleTuning) turns on gear decisions, points, gear score and quests.autoAll, lab defaults unchanged. Not verified live: needs an 8 h Linux soak with the new bundle (expect clvl above 13 by hour 4, Blood Raven done).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 App preset turns on gear decisions, points, gear score and quest auto-start (two classes, test)
- [x] #2 Lab and Proving Ground defaults unchanged (golden test)
- [x] #3 Release notes, CHANGELOG and ledger rows updated
<!-- AC:END -->
