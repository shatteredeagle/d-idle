---
id: TASK-76290
title: 'barbpoints: the Barbarian auto-alloc spends the last 7 skill points off the table (Axe Mastery, Bash, Double Swing) and Frenzy ends at 0 points at clvl 30'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T18:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69562000
card: "barbpoints"
serves: "bot-pilot"
no_milestone: "lab finding, barbarian G1 prep"
branch: agent/barbpoints
lane: next
verified: U
result: "merged, not verified live: cause was a race, not the table: at clvl 30 the leveler planned all 29 banked points (log 'leveler: plan') and 0.6 s later the allocator adopted the class default plan and spent 7 of the same table rows (Bash, Axe Mastery x3, Double Swing x2, Iron Skin), so rows were bought twice and the leveler's tail (Frenzy, Battle Orders) was refused for lack of points. Fix: Desk.OwnsPoints closes the leveler gate for a hero the allocator is about to adopt. Offline test fails before, passes after (two classes); the scenario is not run."
partial: true
partial_reason: "bug card filed by the lab lane; the bot lane fixes it, the box stays open until the same command passes on main"
owns:
  - "internal/points/autoalloc.go"
  - "internal/points/autoalloc_test.go"
  - "internal/points/store.go"
  - "cmd/d2bot/pointswire.go"
exclusive: []
contracts: []
evidence: "go test -p 1 -count=1 -run TestOwnsPointsBeforeFirstTick ./internal/points (FAIL with OwnsPoints reduced to Locked, PASS after); lab command: tools/provingground/run.sh -id points.barbarian-frenzy-lands-at-30 -class Barbarian -seed 11 -parallel 1"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Check: tools/provingground/run.sh -id points.barbarian-frenzy-lands-at-30 -class Barbarian -seed 11 -parallel 1 on main 7d9407d0eb (table mode with game tables). Expected: Frenzy (skill 147) >= 2 points at clvl 30, the first 29 table points spent in table order. Got: 'skill 147 has 0 points'; bot.log 'skills: allocated Bash+1 Axe Mastery+3 Double Swing+11 Howl+1 Shout+1 Double Throw+1 Increased Stamina+2 Iron Skin+2' (22 points, the leveler plan), then 'auto-alloc: clvl 30 -> skill Axe Mastery (build barbarian_frenzy_guide)' x2, final 'skill block Bash=2,Axe Mastery=6,Howl=1,Double Swing=13,Shout=1,Double Throw=1,Increased Stamina=2,Iron Skin=3' and 'invariant build-drift: skills off the first 29 table points: Axe Mastery 6 (table 3), Bash 2 (table 1), Battle Orders 0 (table 1), Double Swing 13 (table 11), Frenzy 0 (table 5); next table point clvl 31 Frenzy'. Result dir ~/.cache/andyrecert/exp-classa-2027-01-01/points.barbarian-frenzy-lands-at-30-Barbarian-11. Frequency: 1 of 1 run. Other asserts pass (skillsspent 29, Double Swing 13, Axe Mastery 6, writes 0). Suspected: internal/points/autoalloc.go (lane bot): after the leveler plan the remaining 7 points go through auto-alloc, which picks already-planted skills instead of the next table rows; could be an artifact of the banked level-30 jump (all points at once) rather than per-level play, U. Does not affect a clvl 18 Andariel arm (Frenzy starts at table clvl 25). Acceptance: the same command passes on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 points.barbarian-frenzy-lands-at-30 passes on main (Frenzy >= 2 points at clvl 30) with the build-drift invariant silent
<!-- AC:END -->
