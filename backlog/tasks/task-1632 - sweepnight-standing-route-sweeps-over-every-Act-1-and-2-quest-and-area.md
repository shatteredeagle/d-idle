---
id: TASK-1632
title: 'sweepnight: standing route sweeps over every Act 1 and 2 quest and area'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T18:21:00Z'
updated_date: '2026-12-18T20:43:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 737000
card: "sweepnight"
branch: agent/sweepnight
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (first Act 1 sweep (seeds 700-799 range registered as sweeps in data/seeds/heldout.json before the run) and fir); closed by board-drift-1229d after a git check of the merge. Earlier result: Tooling built and tested offline (go test -p 1 ./internal/sweep ./cmd/d2scenario green; sweep check ok; coverage page generated; sweep gen rows validate and BuildSetup for both classes). NOT verified live: the first Act 1 sweep (Paladin, seeds 700-719) is queued but the lab refused slot admission for 90+ minutes (host load); no failure catalogue yet."
evidence: "merge 474ff70ba6 on origin/main changed files under the card owns (git diff --name-only 474ff70ba6^1 474ff70ba6); drift.py code D before; board-drift-1229d"
controls: "1 claim: ROUTE evidence only (a segment reaches its goal on a seed, or fails with a class); EXPLORATORY, SETUP before the run, never a claim about a solid build or a release | 2 measured event: the goal log line (Quest done, Entered, boss run killed=true) or the final assertion; no result or wall cap = harness VOID | 3 hero: Paladin (Sorceress via -class all), level per segment from the campaign levels, gold capped, quest and waypoint words written before the start, fresh hero (no clone), source data/sweeps/segments.json | 4 gear: fixed gear tier of the level (data/gearTiers), nothing from drops or shops | 5 seeds: 700-799 registered as sweeps in data/seeds/heldout.json before the first run, a window of 20 per night, state fresh per run | 6 code: bot commit of the branch (recorded per night in trend.jsonl), lab d2d rebase-20261130-d7e6d776, game data of the lab | 7 clock: virtual minutes (segments.json), wall minutes VOID cap only, parallel 2, nice 19, slot admission of the lab host | 8 judge: d2scenario sweep classify (the runner), no hand stop | 9 can fail: Classify tests build every failure class from real log shapes (TestClassifyTable) and the first run shows real RED rows | 10 decision rule: no pass threshold; a regression of 15 points or more against the last night alarms; every failure class becomes a card, seeds are reusable"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "data/sweeps/coverage.json"
  - "data/sweeps/segments.json"
  - "data/sweeps/embed.go"
  - "data/sweeps/trend.jsonl"
  - "internal/sweep/data.go"
  - "internal/sweep/gen.go"
  - "internal/sweep/classify.go"
  - "internal/sweep/report.go"
  - "internal/sweep/sweep_test.go"
  - "internal/sweep/classify_test.go"
  - "cmd/d2scenario/sweep.go"
  - "cmd/d2scenario/sweep_test.go"
  - "cmd/d2scenario/main.go"
  - "internal/splits/splits.json"
  - "data/seeds/heldout.json"
  - "docs/research/route-coverage-2026-12-04.md"
  - "docs/probes/route-sweep-first-2026-12-04.md"
  - "docs/process/route-sweeps.md"
  - "tools/sweeps/nightly.sh"
  - "tools/sweeps/com.didle.sweepnight.plist"
  - "tools/sweeps/README.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
lane: parked
live_check: "lab: tools/sweeps/nightly.sh -act 1 -n 20 -window 0 -parallel 2 (seeds 700-719 registered in data/seeds/heldout.json); success: trend.jsonl gets a row per segment and the failure catalogue is written to docs/probes."
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-04: standing route sweeps (nightly, many seeds, trend) to prove out every Act 1 and Act 2 quest and area before the long soaks. Fix nothing except one-line harness bugs; the catalogue becomes cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 coverage matrix data/sweeps/coverage.json (Act 1 and 2 Normal quests, areas, waypoints, evidence V/S/U) checked by a test against questboard/campaign/plan data, rendered to docs/research/route-coverage-2026-12-04.md
- [x] #2 segment definitions data/sweeps/segments.json (start state, goal, virtual-minute budget, failure classes; unsupported segments with reason) for Act 1 end to end and Act 2
- [x] #3 d2scenario sweep runner: check, gen, run (resume, N seeds), classify, trend, report; unit tests green
- [ ] #4 first Act 1 sweep (seeds 700-799 range registered as sweeps in data/seeds/heldout.json before the run) and first Act 2 segments run, failure catalogue in docs/probes/route-sweep-first-2026-12-04.md
- [x] #5 nightly command, launchd plist proposal and alarm line documented (docs/process/route-sweeps.md, tools/sweeps/)
<!-- AC:END -->

remaining: first Act 1 sweep (seeds 700-799 range registered as sweeps in data/seeds/heldout.json before the ru. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 4 days (limit 3), not in the merge queue; set In Progress when work restarts.)
