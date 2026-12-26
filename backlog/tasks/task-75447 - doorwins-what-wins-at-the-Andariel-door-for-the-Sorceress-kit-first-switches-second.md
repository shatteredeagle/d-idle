---
id: TASK-75447
title: 'doorwins: what wins at the Andariel door for the Sorceress (kit first, switches second)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T21:03:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 69242000
card: "doorwins"
no_milestone: "bot lane scoping card from the door grid"
branch: agent/doorwins
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: offline
result: scoping card and one-page note written; no code, no live run; not verified live
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab runs the doorbench arms on 30 registered seeds; potion-kit arm earned (zero writes) beats baseline in matched pairs"
controls:
  - "1 claim: direction at n=10, effect size at n=30, for whether the kit at the door is the lever; no gate reading"
  - "2 measured event: first Andariel fight ends (boss_killed_or_death); else VOID"
  - "3 hero: earned before_andariel Sorceress 2730 clone, Paladin 2628 control; no stage writes except the CHEATED ceiling arm"
  - "4 kit: earned-kit arm buys through the real supply path; potions-high arm is CHEATED bench-only"
  - "5 seeds: 7500-7509 matched, plus 30 new seeds 7700-7729 in data/seeds/heldout.d/doorwins.json, registered first"
  - "6 code: one main commit and bot_sha256 for all arms, engine e882f88b or newer, equal across arms"
  - "7 clock: virtual budget of the doorbench row, wall cap VOID only"
  - "8 judge: runner verdict from the committed doorbench row, stop_on boss_killed_or_death"
  - "9 can fail: the nova arm (0/10) and the Paladin control show the bench separates arms"
  - "10 rule: earned-kit wins >= 8 more pairs than it loses at n=30 and >= 12 first-fight wins; else drink-early and retreat get 30 seeds each"
owns:
  - "docs/probes/doorwins-2026-12-22.md"
  - "data/seeds/heldout.d/doorwins.json"
exclusive: []
contracts: []
evidence: "docs/probes/doorwins-2026-12-22.md from the lane-lab partial door grid; tools/preflight-local.sh clean; merge f51939ea72 of agent/doorwins on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proposal, test arm and decision rule: docs/probes/doorwins-2026-12-22.md. CFG: yes if the fix lands (moves a knob default, plandata or the gates hash). No code before the CFG chain (manasupply, slsmall-town, census3h, drustartband-hero) has merged. slgate-none stays: no Sorceress gate level, antidote field or andarielGateFromPlan flip.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 bench arms registered in data/seeds/heldout.d before any run
- [x] #2 earned kit arm vs baseline, matched pairs, n=30
- [ ] #3 Live check: lane-lab runs the doorbench arms on 30 registered seeds; potion-kit arm earned (zero writes) beats baseline in matched pairs (live check)
<!-- AC:END -->
