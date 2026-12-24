---
id: TASK-75372
title: 'drinkevents: potion: drank log line per drink and drinks per life bin in rowmetrics'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T14:54:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69227000
card: "drinkevents"
no_milestone: "small log-only card for the goalpatch live check"
branch: agent/drinkevents
lane: next
verify: live
verified: offline
result: "merged-ready offline: combat logs 'potion: drank' (kind hp|mp|rv, life_pct, mana_pct, rule, source, from) per drink; rowmetrics --panel bins drinks by life 5 percent steps and per vh; not verified live"
live_check: "On a Sorceress group: no hp drink below the 75 line reported by rule runner (rowmetrics --panel), first hp drink life pct >= 70, potions bought per vh versus K3011"
owns:
  - "internal/combat/drinklog.go"
  - "internal/combat/drinklog_test.go"
  - "internal/combat/fighter.go"
  - "internal/combat/packdrink.go"
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
exclusive: []
contracts: []
evidence: "go test -p 1 ./internal/combat; python3 -I tools/provingground/rowmetrics_test.py; bash tools/provingground/rowmetrics_test.sh; merge eae5a90bbc of agent/drinkevents on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the goalpatch live check (TASK-75336) needs proof the Runner drink lines are 75/65; a drink was logged only as 'potion: not drinking because'. Done when each drink logs one line and rowmetrics --panel bins them. Spans hero (combat) and lab (rowmetrics) by owner brief.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 each drink logs potion: drank (kind hp|mp|rv, life_pct, mana_pct, rule, source runner|crowd|danger|boss), two-build test
- [x] #2 rowmetrics --panel prints drinks per kind binned by life 5 percent steps and per game hour, with test
- [ ] #3 Live check: On a Sorceress group: no hp drink below the 75 line reported by rule runner (rowmetrics --panel), first hp drink life pct >= 70, potions bought per vh versus K3011 (live check)
<!-- AC:END -->
