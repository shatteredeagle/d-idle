---
id: TASK-75760
title: 'act2r1enter: R1 means Entered Lut Gholein (earned); drop the Radament kill and quest-bit asserts from the Act 2 R1 rows'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T21:00:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: high
ordinal: 69369000
card: "act2r1enter"
no_milestone: "board work, plan act2-verification-plan-2026-12-23"
branch: agent/act2r1enter
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: offline
result: "R1 rows changed: 6 fresh rows keep Andariel boss_killed (now the stop key, grace 1800) plus the Entered Lut Gholein assert; 2 save rows keep only no_writes (no stop rule possible). Radament and quest_bits asserts removed. Not verified live."
live_check: "lane-lab starts one R1 arm per class under the new rule and reads it at the Entered Lut Gholein log line"
started: 2026-12-24
controls: TODO
owns:
  - "tools/provingground/scenarios/act2verify.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/act2verify.json"
exclusive: []
contracts: []
evidence: d2scenario validate ok, setup-golden ok, go test ./cmd/d2scenario ./internal/scenario ok
board_note: "agent/act2r1enter card merged to origin/main (f2a4046593, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-24: the R1 rung (Act 1 done overall = every class moved into Act 2) means ENTERED LUT GHOLEIN, earned, not Radament killed. Change the rows in tools/provingground/scenarios/act2verify.json (act2v.paladin.r1.from-earned-save, act2v.sorceress.r1.fresh, from-vitfirst-save control, necromancer, barbarian, amazon, assassin, druid .r1.fresh): keep expect_label Earned, the Act 1 chain asserts and the 'Entered Lut Gholein' log assert; remove the boss_killed Radament assert and the quest_bits set_any 0x8001 assert; if the scenario format has a stop rule (stop when a log line appears, or a vmin cap) end the run at the Act 2 entry, otherwise keep the budget and say so. Seeds stay as registered (6700-6735). Do not relabel past results. Data only: say if the config hash changes. First read the existing rows (act2rows1 TASK-75582, act2rows2 TASK-75716) and docs/research/act2-verification-plan-2026-12-23.md section 3 (rungs).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every act2v.*.r1.* row asserts the Act 1 chain and the Entered Lut Gholein log line, earned, writes 0; the Radament boss_killed and quest_bits asserts are removed; the budget or stop rule ends the run at the Act 2 entry (or states why not); validate and the setup golden pass
- [ ] #2 Live check: lane-lab starts one R1 arm per class under the new rule and reads it at the Entered Lut Gholein log line (live check)
<!-- AC:END -->
