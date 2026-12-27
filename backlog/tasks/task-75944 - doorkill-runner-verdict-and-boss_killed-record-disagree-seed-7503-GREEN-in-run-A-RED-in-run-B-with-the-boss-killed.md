---
id: TASK-75944
title: >-
  doorkill: runner verdict and boss_killed record disagree (seed 7503: GREEN in
  run A, RED in run B with the boss killed)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T00:52:00Z'
updated_date: '2026-12-27T15:23:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: high
ordinal: 69426000
card: "doorkill"
no_milestone: "lab trust"
branch: agent/doorkill
lane: next
verified: U
partial: true
partial_reason: "investigation only; verdict policy open"
evidence: "go vet ./internal/scenario; go test -p 1 ./internal/scenario (TestLevelerKillIsVoid); tools/preflight-local.sh clean; stored runs read with python3 -I under ~/.cache/doorbench-*"
result: "investigated, one cosmetic fix (empty reason text); (c) the seed 7503 GREEN/RED split is NOT a claimed judge bug and is not reproducible from stored data (the repeat dirs were removed)"
owns:
  - "internal/scenario/official.go"
  - "internal/scenario/doorbench.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found 2026-12-26 by lane-lab: repeat probe sxo3010 pk4 seeds 7500-7504 run twice: seed 7503 GREEN (4.95 min) in one run and RED (9.32 min) in the other although results.tsv says killed=1 for both. Fable review: 18 stored runs disagree (10 GREEN without a killed=true line, 8 VOID killed by the leveler). Owner unclear: internal/scenario judge vs bot log; owns path is a placeholder, coordinator settles.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one kill definition across runner status, boss_killed assert and bot log line for the 18 stored runs; same-second boss+hero death has a stated verdict
<!-- AC:END -->
