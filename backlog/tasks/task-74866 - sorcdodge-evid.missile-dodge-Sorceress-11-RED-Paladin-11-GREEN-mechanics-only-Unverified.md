---
id: TASK-74866
title: 'sorcdodge: evid.missile-dodge Sorceress/11 RED, Paladin/11 GREEN (mechanics-only, Unverified)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-17T14:42:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 68957000
card: "sorcdodge"
no_milestone: "missile dodge evidence"
branch: agent/lab-cards-2026-12-17d
result: "card only: investigation card from a lab prep run, nothing fixed"
partial: true
partial_reason: "investigation card, no code change in this branch"
lane: next
verified: U
owns:
  - "internal/combat/dodge.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do; fresh lab finding of 2026-12-17 with a concrete ask (investigate before any play change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lab prep run 2026-12-17 09:23 on labprep@4d4e0ca5b (run record labprep/provingground-out/20261217-092319/, written by lane-lab), Unverified, setup CHEATED. evid.missile-dodge Pala/11 GREEN; Sorc/11 RED: assertion needs a 'combat evidence' line with rule=missileDodge and outcome sidestep|held|no-room, got 0 lines. The matcher is fine (the Paladin run matches). The Sorc bot.log has only rule missileDodge outcome seen-other-kind class 7 (missiles 1; internal/combat/dodge.go:148 noteMissilesUnmet: the missile's kind is MissileOther, so the rule never sees a dangerous one) plus threatDodge kill-shooter; the Paladin log shows seen-far nearest 43 class 320 and passes. Whether the Sorc fixture spawns a monster whose missile class is not in the dangerous kinds, or the kind table lacks class 7, is U. Ask: investigate first; no play change before a pin. Confirms combat.missileDodge stays dark in dlgradbot. Done when the cause is named.
<!-- SECTION:DESCRIPTION:END -->
