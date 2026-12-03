---
id: TASK-1390
title: >-
  guidefix-pal-bar: guide-consensus Paladin Concentration and Barbarian Singer
  order
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T18:00:00Z'
updated_date: '2026-11-30T18:50:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 653000
card: "guidefix-pal-bar"
no_milestone: "small data fix on the guides research"
branch: agent/guidefix-pal-bar
lane: next
result: "Applied: Paladin v2 Blessed Aim 19 and Concentration 20 (was 22, 23; Hammer points unchanged, hotkey from 20). Barbarian melee: Bash 2, Axe Mastery 3 to 5 plus Den, Double Swing 6 to 11, Bash 12 to 17, Double Swing after; Howl, Shout, Double Throw, Increased Stamina, Iron Skin, Frenzy, Battle Orders removed, hotkeys emptied, main attack Double Swing to 30; agreement fixture rows 33 and 34 now Bash. Skipped (DISAGREE, single source or not data): respec of either class, Mace Mastery and two scepters, Paladin Resist Fire and Holy Fire at 4 to 9 (HAMMERORDER dropped Holy Fire on purpose), Smite-as-main-attack profile change, Vigor and Energy, Blessed Aim x7, Leap Attack, Strangling Gas, mercenary. sources: Icy Veins, Maxroll, Arreat Summit (D2R tables, classic differences U); not verified live."
owns:
  - "internal/plandata/build-paladin-normal30-v2.json"
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "docs/plan/data/build-paladin-normal30-v2.json"
  - "docs/plan/data/build-barbarian_melee_normal30.json"
  - "internal/plandata/guidefix_palbar_test.go"
  - "internal/agency/testdata/agreement.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user decision 2026-11-30 (Option A), docs/research/guides-paladin-barbarian-2026-11-30.md. Done when: consensus rows applied, plan tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Paladin v2 buys Blessed Aim at 19 and Concentration at 20, same Hammer points
- [x] #2 Barbarian melee table drops filler and Frenzy, no respec
- [x] #3 plan tests and gates pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
