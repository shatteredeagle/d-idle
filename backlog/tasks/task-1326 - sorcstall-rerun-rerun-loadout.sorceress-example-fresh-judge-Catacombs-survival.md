---
id: TASK-1326
title: 'sorcstall-rerun: rerun loadout.sorceress-example-fresh, judge Catacombs survival'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T22:28:00Z'
labels:
  - bot
  - drill
milestone: m-26
dependencies: []
priority: medium
ordinal: 622000
card: "sorcstall-rerun"
branch: agent/sorccards
lane: next
ship: on
evidence: "sorcstall rerun: 3 zero-write seeds, writes after start 0, clvl and Catacombs 4 death and XP-rate lines"
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "data/capabilities/proven.json"
  - "docs/probes/"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: TASK-1325 (sorcstall, route-guard mid-route verdict for field hops) is not on main yet, so this card has no --after; add the dependency when it lands. Lab window 23:00 to 07:00 EST, hidden slots.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 (a) 3 seeds on a quiet worker host, writes after start 0 in every run
- [ ] #2 (b) report whether the heroes reach clvl 18 (Teleport) and whether the 63-mana cold Sorceress survives Catacombs 4 (deaths per hour, XP rate before 44k per 700 min)
- [ ] #3 (c) promotion rows for Teleport if proven
- [ ] #4 (d) if it dies, a follow-up card with the numbers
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
