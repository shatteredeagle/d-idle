---
id: TASK-74865
title: 'pointtrap: combat.point-spell-hits and combat.traps-stand RED, expected log lines absent (mechanics-only, Unverified)'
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
ordinal: 68956000
card: "pointtrap"
no_milestone: "combat drill investigation"
branch: agent/lab-cards-2026-12-17d
result: "card only: investigation card from a lab prep run, nothing fixed"
partial: true
partial_reason: "investigation card, no code change in this branch"
lane: next
verified: U
owns:
  - "internal/combat/telem.go"
  - "internal/combat/assassin.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do; fresh lab finding of 2026-12-17 with a concrete ask (investigate before any play change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lab prep run 2026-12-17 09:22 on labprep@4d4e0ca5b (run records labprep/provingground-out/20261217-092229/ and labprep/provingground-out/20261217-092253/, written by lane-lab), both Unverified, setup CHEATED, one cell each. (1) combat.point-spell-hits Sorceress/11: assertion log_line /^combat aim summary .*hits=[1-9]/ got 0 lines. The line IS emitted (26 'combat aim summary' lines in the bot.log, internal/combat/telem.go:136) but every one has hits:0 refused:0 by_row:'-', so the matcher is not the cause: the bot never aimed a point spell at the pack (code or scenario setup, U; the trigger sets combat.deliveryUpkeep 2 and build sorceress_blizzard_endgame90, skill 59 one point). (2) combat.traps-stand Assassin/11: assertion /^combat trap .*\bskill=/ got 0 lines; the bot.log has no 'combat trap' line at all (the emitter is internal/combat/assassin.go:95), so no trap was laid (U: build assassin_sentry_endgame90 or skills 261/276 not applied, or the knob). Ask: investigate which, no play change before a pin. Confirms deliveryUpkeep rows stay dark. Done when each cause is named with the log lines read.
<!-- SECTION:DESCRIPTION:END -->
