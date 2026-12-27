---
id: TASK-75941
title: >-
  sabvars: door-bench knob known-bad variants slow-cast (K1) and no-pack-drink
  (K2)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T00:51:00Z'
updated_date: '2026-12-27T01:41:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69423000
card: "sabvars"
branch: agent/sabvars
no_milestone: "lab trust"
lane: next
verified: U
owns:
  - "data/doorbench/variants.json"
  - "tools/provingground/doorbench_test.sh"
exclusive: []
contracts: []
result: "merged-ready, not run live: slow-cast, no-pack-drink and pk4-slow-cast, pk4-no-pack-drink (kit-hp4mp4-pk4 stage + knob in one entry) added; door-apply tests pass"
evidence: "bash tools/provingground/doorbench_test.sh (all ok); doorbench.py plan --keys doorbench-sxn3010-fire=Sorceress --variants pk4-slow-cast,pk4-no-pack-drink --seeds 2"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Trust arena design card 7 (~/.cache/tick/trust-arena-design.md section 1.3, section 5). Knob ranges from docs/knobs.md (castGapMs 250..1200, fightRefillN 0..16, packDrinkPct 0..80). Done when the variants apply and the door test passes; the lab lead then runs the 60-per-arm panel on the arena (pk4 baseline) with a mechanism check (cast count, pack drinks).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variants slow-cast (combat.castGapMs 1200) and no-pack-drink (combat.fightRefillN 0 + combat.packDrinkPct 0) exist, apply through effcfg, bench-only, never defaults
- [x] #2 doorbench_test.sh covers both (knob in effcfg, class-agnostic)
<!-- AC:END -->
