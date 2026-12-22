---
id: TASK-75373
title: 'doorbench: Andariel door bench rows and batch driver'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T14:54:00Z'
updated_date: '2026-12-22T17:41:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69227000
card: "doorbench"
branch: agent/doorbench-rows
lane: next
verify: live
verified: offline
result: "merged: door bench template rows (Sorceress, Paladin), registered seeds 7500-7539, variants.json (baseline), doorbench.sh batch driver with fake-runner test; not run live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "run doorbench.sh on the worker host for one doorbench-* key x baseline x 2 seeds at nice 19 and read the summary"
controls: |
  1 claim: variant X changes the Andariel kill rate of a hero saved at the door (direction evidence, n=10 per cell); label Earned. This card builds rows and driver only, no claim yet.
  2 event: boss_killed (runner assert, stop_on); a run without it is VOID.
  3 hero: from_save key (doorbench-* promoted by lane-lab, or the control keys sorc-earned-before-andariel-2730, pal-earned-before-andariel-2628), clvl 18, source clone sha in the corpus manifest.
  4 gear: whatever the saved hero wears; no setup write, nothing from the bot after start beyond play.
  5 seeds: 7500-7539 (doorbench.json, 10 per variant block, registered before any run); same block for every key; replays count once.
  6 code and engine: PG_D2D_BIN the shipping pin, bot commit recorded per run line; equal across variants except the named variant.
  7 clock: budget 600 virtual min, wall cap 360 min VOID only, 4-6 parallel at nice 19.
  8 judge: runner verdict of the committed row; summary by doorbench.sh is a count, not a verdict.
  9 can fail: free: rows copy the earnedsave row whose assert was seen RED; no new assert.
  10 decision rule: set by the variants card before its run; this card sets none.
owns:
  - "tools/provingground/doorbench.sh"
  - "tools/provingground/doorbench_test.sh"
  - "tools/provingground/scenarios/doorbench.json"
  - "data/seeds/heldout.d/doorbench.json"
  - "data/doorbench/"
  - "internal/scenario/scenario.go"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/doorbench.py"
  - "docs/probes/doorbench-2026-12-22.md"
exclusive: []
contracts: []
evidence: tools/provingground/doorbench_test.sh all ok; go test -p 1 ./internal/scenario ./cmd/d2scenario; d2scenario run -dry-run on a generated row
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner idea, a door bench so a variant is tested on hero saves taken at the Andariel door instead of re-running whole levelling arms. Done when: the template rows, the registered seeds, variants.json (baseline only) and the batch driver with its fake-runner test are merged; the variants themselves are card doorbench-variants.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario rows arena.andariel.<class>.doorbench (field variant) with 10 registered seeds per variant
- [x] #2 tools/provingground/doorbench.sh: keys x variants x seeds, 4-6 parallel, result line per run, summary per variant
- [x] #3 driver test with a fake runner passes
- [x] #4 data/doorbench/variants.json schema with the baseline variant only
- [ ] #5 Live check: run doorbench.sh on the worker host for one doorbench-* key x baseline x 2 seeds at nice 19 and read the summary (live check)
<!-- AC:END -->
