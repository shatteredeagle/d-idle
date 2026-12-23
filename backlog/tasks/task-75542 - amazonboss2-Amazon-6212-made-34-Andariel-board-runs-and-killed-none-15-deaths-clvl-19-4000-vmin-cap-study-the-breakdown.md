---
id: TASK-75542
title: >-
  amazonboss2: Amazon 6212 made 34 Andariel board runs and killed none (15
  deaths, clvl 19, 4000 vmin cap); study the breakdown
status: Done
assignee:
  - live-agent
created_date: '2026-12-23T12:40:00Z'
updated_date: '2026-12-23T13:01:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69295000
card: "amazonboss2"
no_milestone: "study of an earned lab run after amazonlauncher, sibling of amazonboss and druidlev"
branch: agent/amazonstudy2
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (lab lane files bug cards only)"
result: "study doc written (docs/probes/amazonboss2-cause-2026-12-23.md): per-run table of 34 board runs, cause ranked damage gap (Short Bow dmg 1-4) then retreat ping-pong then supply drain; offline log study, not verified live"
evidence: "zstdcat of SXAM6212 bot.log.zst plus python pass over boss run, boss decision, boss view, character died, minute and shop lines; code reads in internal/boss; tools/preflight-local.sh last line in the report"
owns:
  - "docs/probes/amazonboss2-cause-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Amazon earned row level.fresh-andariel-amazon-b seed 6212 (main 0b72b9007c, config hash 91c76e41246d, engine e882f88b, writes after start 0, build sololeveling_amazon_start) hit the 4000 vmin cap with no Andariel kill. The launcher fix works: combat kill last_skill counts Attack 7363, Magic Arrow 5991, Exploding Arrow 3555, Fire Arrow 910 (bow skills ~60%); Short Bow worn before the first Andariel board run (from the 'sell: worn' log line, not a first-boss-decision stamp). Facts from the bot log (~/.cache/andyrecert/night-2026-12-23-R/SXAM6212/level*/out/*bot.log.zst): 34 Andariel board runs (3 Blood Raven runs aside), outcome class per attempt: 27 behaviour/misfire/retreat ('the hero own safety exit'), 6 void/harness ('cancelled from outside the run'), 1 behaviour/left_route ('boss: left the route or arena'); 0 kills. bossMaxLife 1024 in 29 runs, 0 in 5 (Andariel not located). Elapsed per run 1 s to 7 m 45 s, median ~2.5 min. Run notes show retreats at 51-67% life back to the staging portal ('retreat 1/5 at 58% life', 'staging portal skipped (one cast left)', 'restock visit: potions 9 of 1'). 13 'death' lines (killers: Dark One 7, Andariel 2, Tainted 1, Doom Rend the Unclean 1), at clvl 16-19; the report says 15 deaths. Kills by path: leveler 330 (bow skills in use), board 2 (Exploding Arrow); no Andariel kill on any path. Merc: log lines merc=alive 63, merc=dead 30, merc=none 6, merc=unknown 5. Final minute line: gold 11, stashGold 0, potions 0, potionsUsed 2762, tp 0, hastp false (the hero ended broke with no potions or town portals). NOT in the record (U, left to the study): Andariel hp% at the end of each board run, our life and potions at the end of each run, per-run damage by skill during board runs vs the leveler, Andariel resists vs the Amazon skills (poison/cold?), per-run reason for the retreat (potion supply vs crowd vs damage). Context: act gate recommends clvl 11; the hero was clvl 17-19, so level is not the gap. Related cards: TASK-75511 amazonboss (Amazon 6210), druidlev TASK-75527, andyhold. Done when: docs/probes/amazonboss2-cause-2026-12-23.md answers the open questions with file reads and proposes cards (retreat rule vs potion supply vs damage output vs a resist/gear gap); no code change. Follow-up tooling card (later, lab): add a weapon-type stamp at the first boss decision to the run record.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 study doc gives the per-run table for the 34 board runs (outcome, Andariel hp% end, our life end, potions left) with log evidence
- [x] #2 study doc names the cause of 0 kills (retreat rule, potion supply, damage, resist) and proposes cards
<!-- AC:END -->
