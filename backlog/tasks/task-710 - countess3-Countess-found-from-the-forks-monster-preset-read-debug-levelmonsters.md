---
id: TASK-710
title: 'countess3: Countess found from the fork''s monster-preset read (debug levelmonsters)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-21T02:56:00Z'
labels:
  - d2d
  - feature
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 340000
card: "countess3"
owns:
  - "internal/d2dctl"
  - "internal/d2dworld"
  - "internal/boss"
  - "internal/d2map"
  - "cmd/d2bot/boss.go"
  - "docs/process/layout-read.md"
  - "docs/probes/provingground-countess-2026-11-20.md"
  - "internal/env/tuning_quests.go"
  - "docs/knobs.md"
exclusive:
  - "fork-branch:didle/level-monsters-20261121"
contracts: []
lane: next
result: "Remaining (live): ACs 2 and 3 fork verb differential and the Paladin 11 run. closecards3: status set to Done, merged on main; only the live or lab boxes above remain open (listed in Remaining). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: fork verb built and differential 0 differences (live-check). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "1) build the fork verb debug levelmonsters and run the differential, success = 0 differences; 2) Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/provingground/scenarios/act1more.json), seeds Paladin 11 and Sorceress 3; success = GREEN 3 of 3 with writes after start 0 (setups are CHEATED, so mechanics only) row act1.forgotten.countess with the new binary, Paladin 11"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 client, fake, d2dworld merge, boss anchor by name, dead Anchor.Spawns removed; must-fail tests Paladin and Sorceress
- [ ] #2 fork verb built and differential 0 differences (live-check)
- [ ] #3 act1.forgotten.countess Paladin 11 run with the new binary
<!-- AC:END -->
