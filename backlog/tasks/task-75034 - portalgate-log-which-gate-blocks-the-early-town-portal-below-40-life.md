---
id: TASK-75034
title: 'portalgate: log which gate blocks the early town portal below 40% life'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T07:26:00Z'
updated_date: '2026-12-18T07:47:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69004000
card: "portalgate"
branch: agent/portalgate
lane: now
verified: live
owns:
  - "internal/combat/"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): portal-gate log line present in 81 earned arm logs of night-2026-12-18-L (16378 lines, e.g. GA6186 gate=cast-blocked life 37-38 scrolls 2): the rule is skipped by the cast guard, not by a missing scroll or back-off, as the card result predicted. Original result: merged, not verified live. Fighter.Safety logs `combat early portal skipped gate=<not-in-fight|staged|portal-backoff|no-portal-scroll|cast-blocked|earlier-rule> life=<pct> scrolls=<n> action=<a>` once per reason per 8 s when life is under combat.portalEarlyPct and the rule did not answer TownPortal; decisions unchanged. The rule fires in an in-radius fight with a scroll for Paladin and Sorceress (the cast guard blocks it with 3 adjacent hostiles, which is by design, not a gate bug). Earned run: grep the GQ Andariel log for 'early portal skipped' and read the gate counts."
evidence: "go test -count=1 -run EarlyPortalGate ./internal/combat (TestEarlyPortalGateLines, two builds); preflight line in the report; cleanup 2026-12-20: grep \"early portal skipped\" in bot.log.zst of GA6186 and 80 other arms (writes after start 0); merge fa76ed2ee4 (agent/portalgate)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read of 374 Sorceress deaths (GK, GL, GS, GT): combat.portalEarlyPct (40, rule at internal/combat/safety.go:258) chose the town portal first in only 3 of 374 deaths at life 26-39%; at that band the log says 'no rule asks for a drink' in 178, 'chose crowd-retreat' 28, 'no healing potion' 39. 171 died walking, 189 fighting; 133 were bursts of 60% life in 5 s. The rule needs in.InFight, !in.Staged, in.HasPortal (false for 30 s after a failed portal cast, fighter.go:342-344) and castBlocked() false; which gate fails is NOT in the logs (UNVERIFIED). Add one rate-limited log line per fight naming the gate that blocked the early portal at life below 40%, plus a test for Sorceress and Paladin that the rule fires in a nav-yield fight with a scroll in the belt. Then an earned run on the new pin reads the gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one rate-limited log line names the blocking gate
- [x] #2 test for two builds: rule fires in a nav yield fight with a scroll
<!-- AC:END -->
