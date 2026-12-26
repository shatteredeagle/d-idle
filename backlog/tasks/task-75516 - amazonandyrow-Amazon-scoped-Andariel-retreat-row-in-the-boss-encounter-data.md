---
id: TASK-75516
title: 'amazonandyrow: Amazon-scoped Andariel retreat row in the boss encounter data'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T06:46:00Z'
updated_date: '2026-12-23T08:31:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69283000
card: "amazonandyrow"
no_milestone: "from docs/probes/amazonboss-cause-2026-12-23.md ranked fix 2"
branch: agent/amazonandyrow
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: U
result: "merged, not verified live: Amazon-scoped Andariel row (retreatPct 60, noPotionRetreatPct 70, both U), data only; effcfg config_hash unchanged (f107771bd2a4), no gates.json bump"
evidence: "go test -p 1 ./internal/boss (TestAmazonAndarielRow); go run ./cmd/effcfg --app --check hash f107771bd2a4 before and after"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon 6210 rerun: the Andariel board run no longer retreats at 47% with an empty belt"
started: 2026-12-23
owns:
  - "internal/boss/encounters.json"
  - "internal/boss/amazonandyrow_test.go"
  - "internal/boss/encclass_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/probes/amazonboss-cause-2026-12-23.md (V): the unscoped Andariel row has retreatPct 45 raised to 60 on an empty belt (internal/boss/encounter.go:602); Amazon has no scoped row, so a 17th-level Amazon with no merc retreats at 47% and then dies in the walk. Pick the Amazon row values from the study doc and the SoloLeveling build notes (docs/probes/sololeveling-rowbyrow-amazon-2026-12-21.md); tag U what is not read. Build flexibility: data row only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 an Amazon-scoped Andariel row in internal/boss/encounters.json with its own retreatPct (data, no Go class check); the unscoped row and every other class keep their values (golden or test on two classes)
- [x] #2 effcfg --app --check reported: moves config_hash or not; CFG goes alone after drustartband-hero
- [ ] #3 Live check: an earned Amazon 6210 rerun: the Andariel board run no longer retreats at 47% with an empty belt (live check)
<!-- AC:END -->
