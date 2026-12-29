---
id: TASK-74865
title: 'pointtrap: combat.point-spell-hits and combat.traps-stand RED, expected log lines absent (mechanics-only, Unverified)'
status: Done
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
branch: agent/pointtrap
partial: true
partial_reason: "investigation card, no code change in this branch"
lane: next
verified: offline
result: "Investigation done, fix is TASK-76158 (merged pointrow, scenario rows; the traps half was fixed by fb86e1e851). Fix not verified live: lane-lab runs the rows. Earlier result: PARTIAL, offline, no play change, not verified live. (2) combat.traps-stand: cause named (V git): at the run commit 4d4e0ca5b assassinTick gated every trap on sp.Key != '' || RightSkill == ID; a sentry learned mid-game by the setup has no pseudo key on d2d, so planTrap saw no usable skill and laid nothing; fixed on main by fb86e1e851 (skillkey, 2026-12-17 19:06, Fighter.skillUsable), which post-dates the run: re-run the row on current main, owner lab lane (no hero code change). (1) combat.point-spell-hits: the aim code is NOT the cause (V pin test: with mana and one Blizzard point the fight loop aims 16 casts at the pack, TestPointSpellRowAimsOnlyWithMana). Zero aimed AND zero refused means aimFor never saw Blizzard: it was never the picked spell in 26 fights. Best-supported mechanism (V, docs/probes/fight-row-rebase-2026-11-29.md): the row is a one-cast mana coin, GREEN iff the opening big spell is Blizzard (35 max mana, no mana potions); but setup has granted level mana since 2026-12-04 (grantLevelMana), so for the 12-17 run this is U. Not nameable offline: needs the run journal (cmd skill ids, zone entry mana). Fix owner: lab scenario row combat.point-spell-hits in tools/provingground/scenarios/combatdrills.json (mana potions in pre.belt or pre.pack, assert aim hits over several fights), not hero code."
evidence: "go test -p 1 ./internal/combat -run TestPointSpellRowAimsOnlyWithMana|TestTrapNotLaidGates; git show fb86e1e851 (assassin.go ready gate); git merge-base --is-ancestor fb86e1e851 4d4e0ca5b is false"
owns:
  - "internal/combat/telem.go"
  - "internal/combat/assassin.go"
  - "internal/combat/pointtrap_test.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do; fresh lab finding of 2026-12-17 with a concrete ask (investigate before any play change)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Lab prep run 2026-12-17 09:22 on labprep@4d4e0ca5b (run records labprep/provingground-out/20261217-092229/ and labprep/provingground-out/20261217-092253/, written by lane-lab), both Unverified, setup CHEATED, one cell each. (1) combat.point-spell-hits Sorceress/11: assertion log_line /^combat aim summary .*hits=[1-9]/ got 0 lines. The line IS emitted (26 'combat aim summary' lines in the bot.log, internal/combat/telem.go:136) but every one has hits:0 refused:0 by_row:'-', so the matcher is not the cause: the bot never aimed a point spell at the pack (code or scenario setup, U; the trigger sets combat.deliveryUpkeep 2 and build sorceress_blizzard_endgame90, skill 59 one point). (2) combat.traps-stand Assassin/11: assertion /^combat trap .*\bskill=/ got 0 lines; the bot.log has no 'combat trap' line at all (the emitter is internal/combat/assassin.go:95), so no trap was laid (U: build assassin_sentry_endgame90 or skills 261/276 not applied, or the knob). Ask: investigate which, no play change before a pin. Confirms deliveryUpkeep rows stay dark. Done when each cause is named with the log lines read.
<!-- SECTION:DESCRIPTION:END -->
