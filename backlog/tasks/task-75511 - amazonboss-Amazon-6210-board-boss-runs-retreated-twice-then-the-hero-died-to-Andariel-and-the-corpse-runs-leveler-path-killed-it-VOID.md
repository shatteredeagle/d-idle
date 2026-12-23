---
id: TASK-75511
title: 'amazonboss: Amazon 6210 board boss runs retreated twice, then the hero died to Andariel and the corpse run''s leveler path killed it (VOID)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-23T06:25:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69283000
card: "amazonboss"
no_milestone: "found by an earned lab run"
branch: agent/labbugs2
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (lab lane files bug cards only)"
result: "not started: card only"
owns:
  - "internal/bot/bossguard.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Amazon earned row level.fresh-andariel-amazon-b seed 6210 rerun (main tip 22d681bca7, engine e882f88b, writes after start 0, 2314.4 vmin, build sololeveling_amazon_start) ended VOID: 'Andariel was killed by the leveler plain clear (path=leveler), not a board boss run'. The boss goal was NOT missing: the bot log (~/.cache/andyrecert/night-2026-12-23-R/SXAM6210/level*/out/*bot.log.zst) has repeated 'act gate met over the margin wall: the boss may start' (no merc, 4-10 levels under the recommended 11, short of potions), two board boss runs on Andariel that both ended class=behaviour cause=misfire detail=retreat ('the hero own safety exit ended the run'), then a death to Andariel at clvl 17 (area Catacombs Level 4, gap -5, boss=true), and after the corpse was retrieved the kill was logged 'combat kill monster=Andariel boss=true path=leveler last_skill=Attack' (killtime total 47.4 s, hostiles 8-9). So the measured kill came from the corpse-retrieval fight, not a board run. The first run of the same seed on the older pin 69570a79bf killed Andariel by the board (RED only on potion-not-drunk, now fixed). Open (U): why both board runs retreated (hero 17 vs mlvl 12, no merc, short on potions) and whether a kill on the corpse path should count or the run should fail the row. Done when: the cause of the two retreats is named and either the board run completes or the row judge treats a corpse-path kill as intended (decision by the owning lane).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cause of the two board-run retreats named from the log (U today)
- [ ] #2 decision recorded: corpse-path kill counts or not; row and judge consistent
<!-- AC:END -->
