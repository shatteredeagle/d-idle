---
id: TASK-75778
title: 'firesorcrows: switch the Sorceress lab rows (sorc-b-recert, slstat sl arm and control, act2v.sorceress.r1.fresh) to sololeveling_sorceress_leveling (Fire Ball), data only'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T01:07:00Z'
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
verify: live
verified: U
result: "merged, not verified live: the four rows now use sololeveling_sorceress_leveling (Fire Ball); seeds 6736-6739 registered in firesorcseeds.json and pointed at by act2v.sorceress.r1.fresh; no golden change needed. OPEN: internal/scenario TestSlstatRows and TestSlmercRows assert the old builds and fail until patched (not in owns), see report"
evidence: "python3 json load of the four files; go test ./internal/plandata ./internal/leveler ./internal/effcfg ./internal/delivery ./internal/questspec ./internal/combat green; internal/scenario slstat/slmerc tests red (see result)"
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
- [ ] #3 Live check: a 4-seed smoke of act2v.sorceress.r1.fresh on the new build reaches Lut Gholein or at least starts without a scenario-load error (live check)
<!-- AC:END -->
