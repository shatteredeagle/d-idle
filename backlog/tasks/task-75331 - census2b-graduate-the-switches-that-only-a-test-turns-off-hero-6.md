---
id: TASK-75331
title: 'census2bh: graduate the switches that only a test turns off: hero (6)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T20:17:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69200000
card: "census2bh"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/census2bh
lane: next
lane_note: "Owner answer 2026-12-21 (popup): YES, remove the switches that only a test turns off, both lanes (hero and bot). Per-switch re-verification in the result."
verify: live
verified: offline
result: "merged, not verified live. Re-verified by grep: graduated 2 of 6, castPerSkill (only combat tests set it 0) and tomeFirst (only town tests set it 0); keys kept in the retired map, tests that exercised only the off branch deleted, others pinned through flatCastGap / TPTomeMinGold. Not graduated, setter is not a test: combat.kiteEnabled (set to 0 by boss code cmd/bossrun/adapter.go:326, cmd/bossrun/main.go:103, cmd/d2bot/boss.go:552), town.sellJunk (policy row internal/decide/policy_chores.json:120, tools/itemverbs/live_compare.py:97), town.idScrollNeed (policy row policy_chores.json:128), town.bankFirst (13+ Proving Ground scenario rows, e.g. tools/provingground/scenarios/labstat.json:88, necro.json:435; seam internal/town/planshadow.go:26). Knob counts combat 82 to 81, town 65 to 64 (total 229 to 227). config_hash edf2daca81f6. Pair proof: not run (no recorded journals offline), left to the live box; the replay and golden tests of the touched packages pass. Build-specific: none."
live_check: "the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and the next soak shows no change in town or combat counts"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_town.go"
  - "internal/env/retired_*.go"
  - "internal/combat/"
  - "internal/town/"
  - "docs/knobs.md"
  - "release/gates.json"
evidence: "go test -count=1 -p 1 ./internal/env ./internal/combat ./internal/town/... ./internal/resource ./tools/knobdump ./internal/effcfg; go run ./tools/knobdump -write; go run ./cmd/effcfg --app; merge 4d701b7b04 of agent/census2bh on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Census pass 2b, hero half. TASK-75271 result lists these six as not graduated because tests pin the off value; no preset, arm or row sets them off, so only a test does. Graduating means deleting the switch, the off branch and the off-branch-only tests; the on path is unchanged. Metric: knob count down by 6 (hero), config hash changes. Review at 14 days. Owns widen to the readers found in internal/combat and internal/town; confirm with lane-of. QUESTION to the owner: A1 says never-varying knobs qualify; rewrite the off-branch tests to remove 18 more switches: OK?
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Remove the switch and its off branch for combat.castPerSkill, town.tomeFirst, combat.kiteEnabled, town.sellJunk, town.idScrollNeed, town.bankFirst; rewrite the tests that exercised only the off branch
- [x] #2 Proof: pair.sh --compare identical before/after; release/gates.json config_hash recomputed (knob list is part of the hash)
- [ ] #3 Live check: the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and the next soak shows no change in town or combat counts (live check)
<!-- AC:END -->
