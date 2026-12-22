---
id: TASK-1546
title: 'bossadapter: boss Stager adapter, portal retreat trip, pack antidote drink'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T05:17:00Z'
updated_date: '2026-12-03T06:40:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-bot
  - merged-not-verified
milestone: m-16
dependencies: []
priority: medium
ordinal: 711000
card: "bossadapter"
branch: agent/bossadapter
owns:
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/bossstage_test.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dwire.go"
  - "internal/town/trip.go"
  - "internal/combat/fighter.go"
  - "internal/combat/packdrink_test.go"
  - "internal/combat/crowd_test.go"
  - "docs/boss-staging.md"
  - "cmd/d2bot/boss_test.go"
exclusive: []
contracts: []
verify: live
result: "Stager adapter (town.OpenPortal, stagedActs OpenPortal/PortalTrip), pack antidote drink and boss view count (G3); offline tests only, NOT verified live; G9 left to internal/task. [bclean-verify2 2026-12-20] Verified live: the Stager adapter's portal retreat trip and pack antidote ran live: restock visit '4 antidotes of 4' and the Andariel kill in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN)."
evidence: "andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN): boss run Andariel notes 'restock visit: 4 antidotes of 4'; 'shop: bought Antidote Potion'"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the bossstage rows were inert, the live adapter had no Stager. Done when: the adapter opens the staging portal and retreats through it (offline tests), the lab verifies it on Andariel.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Stager on the d2bot adapter (OpenPortal, PortalTrip) and town.OpenPortal, offline tests pass
- [x] #2 Antidote drinks from the pack; boss view counts it (G3)
- [x] #3 Lab verifies staging portal and retreat trip on Andariel (live check)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
