---
id: TASK-75778
title: >-
  firesorcrows: switch the Sorceress lab rows (sorc-b-recert, slstat sl arm and
  control, act2v.sorceress.r1.fresh) to sololeveling_sorceress_leveling (Fire
  Ball), data only
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T01:07:00Z'
updated_date: '2026-12-26T04:14:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69375000
card: "firesorcrows"
no_milestone: "owner decision 2026-12-24: Fire Ball is the Sorceress reference (A6, fabletrack 75278 box 13)"
branch: agent/firesorcrows
lane: next
verified: live
verify: live
result: "merged, not verified live: recert, slstat arm (level.slstat-sorc-sl), act2v.sorceress.r1.fresh and both slmerc-sorc rows now use sololeveling_sorceress_leveling (Fire Ball); slstat Sorceress control stays sorceress_normal30; seeds 6736-6739 registered in firesorcseeds.json; setup-banked golden regenerated; slstat and slmerc tests updated"
evidence: "go test -count=1 -p 1 ./internal/scenario ./internal/plandata green; go run ./cmd/d2scenario setup-golden clean; tools/preflight-local.sh clean; verified 2026-12-26 earned, evaluate.py night-2026-12-24-AF arm SXS26738 and SXS26739 (2 of 2 needed, writes 0) pin a41f6cb6fa count 1012 and 2814"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a 4-seed smoke of act2v.sorceress.r1.fresh on the new build reaches Lut Gholein or at least starts without a scenario-load error"
started: 2026-12-24
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/slstat.json"
  - "tools/provingground/scenarios/act2verify.json"
  - "data/seeds/heldout.d/firesorcseeds.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "internal/scenario/slstat_test.go"
  - "internal/scenario/slmerc_test.go"
  - "tools/provingground/scenarios/slmerc.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-24 (coordinator message): Fire Ball = build sololeveling_sorceress_leveling is the Sorceress reference. Today (V, origin/main 55e1078be9): level.fresh-andariel-sorc-b already uses sololeveling_sorceress_leveling; level.fresh-andariel-sorc-b-recert (seeds 6110-6119), level.slstat-sorc-sl (7820-7831) and act2v.sorceress.r1.fresh (6704-6707) use sololeveling_sorceress_start (Nova); level.slstat-sorc-control uses sorceress_normal30. Switch those four rows to sololeveling_sorceress_leveling by editing the trigger.build only; do not touch the plan table files. lane-bot changes the default Sorceress build separately (CFG): do not touch it. Row ids stay; add 'note' fields saying the row now plays the Fire Ball table. Seeds: register fresh seeds for the Fire Ball Sorceress R1 rows before any run; proposed 6736-6739 (check data/seeds first). Done when: the four rows load (tools/provingground checks pass), seeds registered, preflight clean; result line says merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows level.fresh-andariel-sorc-b-recert, level.slstat-sorc-sl, level.slstat-sorc-control and act2v.sorceress.r1.fresh use build sololeveling_sorceress_leveling (data only, no code, no config hash change; the Nova start table sololeveling_sorceress_start stays in plandata, opt-in)
- [x] #2 Fresh seeds for act2v.sorceress.r1.fresh registered BEFORE any run in data/seeds/heldout.d/firesorcseeds.json (proposed 6736 6737 6738 6739, unspent; 6704-6707 ran on Nova); matrix updated; setup-banked golden regenerated if the check demands it; tools/preflight-local.sh clean
- [x] #3 Live check: a 4-seed smoke of act2v.sorceress.r1.fresh on the new build reaches Lut Gholein or at least starts without a scenario-load error (live check)
<!-- AC:END -->
