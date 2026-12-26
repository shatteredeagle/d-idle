---
id: TASK-75735
title: 'act2seeds2: register Assassin R1 seeds 6728-6731 and Druid R1 seeds 6732-6735 on the new tree'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-24T13:12:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: high
ordinal: 69359000
card: "act2seeds2"
no_milestone: "board work, plan act2-verification-plan-2026-12-23"
branch: agent/act2seeds2
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (next lab arm group or worker card) shows the line in its log"
verify: live
verified: offline
result: Seeds 6728-6731 (Assassin) and 6732-6735 (Druid) registered before any run and added to the rows act2v.assassin.r1.fresh and act2v.druid.r1.fresh; data only, setup golden unchanged. Not verified live.
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab starts one Assassin and one Druid arm on the new seeds"
started: 2026-12-24
controls: TODO
owns:
  - "tools/provingground/scenarios/act2verify.json"
  - "data/seeds/heldout.d/act2verify.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
evidence: "go run ./cmd/d2scenario validate (ok: 446 scenarios); go run ./cmd/d2scenario setup-golden (ok); go test -short -p 1 ./cmd/d2scenario ./internal/scenario ok; merge 4645115206 of agent/act2seeds2 on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Assassin 6722/6723 and Druid 6725 ran on the old tree and died to the missing-NPC bug (fixed by townnpcretry, merged 06:07); 6720 was the only fresh-class R1 GREEN (1 sample). Druids 6726/6727 on the new tree are far past Lut Gholein. We need repeat samples on the NEW tree. Seeds 6720-6727 are used; 6728+ is free (check data/seeds/heldout.d for any 673x use first). Copy the shape of the existing act2v.assassin.r1.fresh and act2v.druid.r1.fresh rows (same budget 6000 vmin / 900 wall min / grace 1800); register seeds in the seed file BEFORE any run (registered_before_any_run). Data only, no config_hash change expected. Done when: validate ok, setup golden ok, seeds registered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Assassin R1 seeds 6728-6731 and Druid R1 seeds 6732-6735 registered ahead of any run, rows extended, validate and setup golden ok
- [ ] #2 Live check: lane-lab starts one Assassin and one Druid arm on the new seeds (live check)
<!-- AC:END -->
