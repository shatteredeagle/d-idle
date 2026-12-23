---
id: TASK-75523
title: 'amazonbuildnames: sololeveling_amazon_* tables in gear.go buildNames and the weapon-kind and ammo rules'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T07:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69286000
card: "amazonbuildnames"
no_milestone: "hero half of fix 2"
branch: agent/amazonherocards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon rerun: ammo and weapon-kind rules apply (quiver ammo bought, bow kept)"
started: 2026-12-23
owns:
  - "internal/gear/gear.go"
  - "internal/gear/amazonbuildnames_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
from docs/probes/amazoncast-cause-2026-12-23.md (agent/amazoncastbug 80cecfcdb0; cause V: the Amazon never wielded a bow, so every bow skill was dropped by gearFilter and she cast plain Attack: 155400 hits in run R). Coordinator order 2026-12-23: bot lead cuts the hero-lane cards, the coordinator briefs hero workers. The bot half is TASK-75521 amazonlauncher (leveler slotsFor + main_attack rows). Depends on TASK-75521 for the main_attack rows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/gear/gear.go buildNames (lines ~21-28) lists the four sololeveling Amazon tables so the weapon-kind and ammo rules are no longer skipped; data-driven where possible (no class literal); test on Amazon and one other class
- [ ] #2 effcfg --app --check reported
- [ ] #3 Live check: an earned Amazon rerun: ammo and weapon-kind rules apply (quiver ammo bought, bow kept) (live check)
<!-- AC:END -->
