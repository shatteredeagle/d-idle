---
id: TASK-76231
title: 'corpseretry2: Sorceress 12 corpse retrieval attempts still fail in under 2 ms after the corpseretry fix and the body is abandoned'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T16:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69547000
card: "corpseretry2"
serves: "player:the hero fetches its body after dying in Stony Field"
no_milestone: "bug card from lab lane run, no initiative fits"
branch: agent/corpsepal12
lane: next
verified: U
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
  - "internal/bot/geargate.go"
  - "internal/bot/loop.go"
  - "internal/bot/runner.go"
  - "internal/bot/corpsegate_test.go"
  - "internal/bot/corpseretryheal_test.go"
  - "backlog/tasks/task-76213*"
  - "backlog/tasks/task-76260*"
exclusive: []
contracts: []
result: "merged, not verified live: retrieveCorpse sets Runner.corpseWalk and areaRulesWhyFrom waives the destitute gear gate while it is set (bans and route guard stay); owns widened to geargate.go, loop.go, runner.go, corpsegate_test.go. corpseretry3: death.go healBeforeRetry heals a hurt hero in town before try 2+ and skips the remaining tries if life stays below the resume line (corpseretryheal_test.go, 2 classes). corpseretry4: healBeforeRetry now runs before every try (the first included); a hurt hero in the field (the attached backend chicken does not reach town) walks to its act town via travelTo, heals, then tries, else skips the remaining tries with a log line (death.go, corpseretryheal_test.go; no new files beyond the owned ones). Lab rerun on main a3e973c0b7 (lane-lab, CHEATED setup, mechanics only): Sorceress 12 still RED, Paladin 12 GREEN. The new log lines fire (hurt in the field, going to town; later tries skipped, hurt in the field and town not reachable), tries no longer burn; the remaining red is the row setup (clvl 7 Sorceress at 4/40 with no potion, no TP scroll, no tome, six hostiles at the body, town unreachable), a row-design issue handed to TASK-76213 rowdesign. Code fix merged; honest outcome: retrieval given up, logged. Evidence: lab run dir exp-e3-corpse76231c-2026-12-31, Sorceress 12 out bot.log. Live evidence 2027-01-01 (lane-lab, main f2bac435d6, startdead + corpsebody2): corpse.stonyfield.death-retrieve Sorceress 12 GREEN and Paladin 11 GREEN (Pal12 still running when written). Sor12 log: character died (seeded, x0 y0), corpse: started dead, using the older record (area 4 value 1000), corpse attempt ok=true retrieved=true equipBefore=0 equipAfter=3 ownedBefore=2 ownedAfter=5 try=1. Lab run dir name exp-e3-startdead-2027-01-01. Verified live = MECHANICS ONLY: CHEATED setup (setup body death, seeded record, given items), Unverified label, never evidence for play. Pal12 GREEN too on the same run (equipBefore 0, equipAfter 4, ownedBefore 2, ownedAfter 6; mechanics only, CHEATED setup, Unverified)."
evidence: "go test -p 1 ./internal/bot ./internal/resource ok; TestCorpseWalkWaivesTheDestituteGate (2 classes); TestHealBeforeRetry, TestHealBeforeRetryHurtInTheField (Sorceress, Paladin)"
updated_date: '2027-01-01 09:15'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Check: ~/.cache/tick/e3chain10.sh 'corpse.stonyfield.death-retrieve Sorceress 12' on 1b89a0689b (includes TASK-76215 and TASK-76207; CHEATED setup, mechanics only). Expected: corpse attempt retrieved=true. Got: died to Carver in Stony Field (area 4), corpse decision retrieve=true gearFirst=true lost=body armour, 'corpse: waypoint and walk instead of the town portal', then 'corpse attempt ok=false retrieved=false' within 1 ms on try 1 and 2 of 3, death line 'retrieval failed, abandoned'. Paladin 12 same row GREEN; Pal11 and Sor11 never died (void). Results: ~/.cache/andyrecert/exp-e3-rerun9-2026-12-31/corpse.stonyfield.death-retrieve-Sorceress-12 (bot.log lines 1094-1135). Frequency 1 of 1 on this commit. Suspected internal/bot/death.go (lane bot). Acceptance: same command passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 corpse.stonyfield.death-retrieve Sorceress 12 logs 'corpse attempt ... retrieved=true' on main
<!-- AC:END -->
