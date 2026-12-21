---
id: TASK-1575
title: 'stagefix: clearinv before staged gear tier, act gate stall log'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T20:54:00Z'
updated_date: '2026-12-03T21:33:00Z'
labels:
  - bot
  - bug
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 721000
card: "stagefix"
no_milestone: "follow-up of earnedandy"
branch: agent/stagefix
result: "Offline: gear tier seeds now start with a ledgered debug clearinv (SETUP-EQUIPPED kept); the bot logs every change of unmet act gate items. NOT verified live (no staged Proving Ground seed run)."
evidence: "internal/bot/actgate_test.go TestActGateLogsEachChange; cmd/d2scenario TestApplySeedsGearTierClearsThePackFirst"
owns:
  - "internal/scenario/setup.go"
  - "internal/scenario/geartier_test.go"
  - "cmd/d2scenario/seed.go"
  - "cmd/d2scenario/seed_test.go"
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "internal/bot/questboard.go"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
lane: "later"
live_check: "lab: SETUP-EQUIPPED held-out row Paladin T18 seed 101 (tools/provingground/run.sh); success: ledgered 'debug clearinv' before the tier gives, the give succeeds, act gate 'unmet' line logs each change (the log half is seen: 'act gate unmet: the board holds the boss back' in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN))."
lane_note: "kept in Verify: live check still wanted: staged gear-tier seed not run since the fix; only the act-gate log half is seen in earned runs."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 BuildSetup emits a ledgered clearinv seed before the tier gives (SETUP-EQUIPPED kept)
- [x] #2 act gate logs each change of unmet gate items
- [ ] #3 live staged seed proves give succeeds after clearinv (live)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
