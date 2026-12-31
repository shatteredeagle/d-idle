---
id: TASK-75513
title: >-
  sorcdoor1study: STUDY, why Sorceress ND6110 never fought Andariel (door loops,
  kit gate, death loop in Catacombs Level 1)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T06:29:00Z'
updated_date: '2026-12-23T08:31:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69283000
card: "sorcdoor1study"
no_milestone: "study first for lab card 75512 sorcdoor1 (agent/labbugs2)"
branch: agent/sorcdoor1study
lane: next
verify: live
verified: offline
result: "OWNER DECISION NOTE in the card body (floor vs vit-first table). doc only; not verified live. Cause named V from the run log: the caster life-100 underground_passage road floor held the hero out of the Catacombs road for 1901 of 3972 minutes (max life 97 at clvl 16), and the stand-in tapper hit its 40-Stop cap at minute 940 so Andariel was never tapped again; doors (97% opened, ~1%), kit gate and deaths are not the loop. Offline repro possible per cause; ranked fixes in the doc."
evidence: "docs/probes/sorcdoor1-cause-2026-12-23.md; zstdcat of the ND6110 bot.log and taps.log with grep and python counters; go run ./cmd/reachcheck (FAIL underground_passage caster first met clvl 17); git show 1c2f70fda2:cmd/d2scenario/tap.go; verified offline 2026-12-25 (verifysprint): docs-only study; docs/probes/sorcdoor1-cause-2026-12-23.md present, merge ee629c84c8"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a: doc only; the fix card follows once the cause is V"
started: 2026-12-23
owns:
  - "docs/probes/sorcdoor1-cause-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23: sorcdoor1 (TASK-75512, lab card on agent/labbugs2) is the Sorceress Act 1 blocker, priority. Study first, no fix until the cause is V. Logs: ~/.cache/andyrecert/night-2026-12-18-L/SXND6110/level*/out/*bot.log.zst (stream with zstdcat | grep, no big copies in /tmp).
<!-- SECTION:DESCRIPTION:END -->

## Owner decision note (for the morning round; nothing changed meanwhile)
Question: the Sorceress on the faithful SoloLeveling table (sololeveling_sorceress_leveling) is refused the Underground Passage road by the caster life-100 floor until clvl 17 (road opens at clvl 8, life at clvl 8 is 47). Evidence (V, docs/probes/sorcdoor1-cause-2026-12-23.md): 1901 of 3972 game minutes (48%) behind the floor, 685 minutes at clvl 16 with max life 97; `go run ./cmd/reachcheck` FAIL for the faithful table, OK (first met clvl 7) for sorceress_leveling_vitfirst; the Andariel tapper then burned its 40 Stops (minutes 290 to 940) and never asked again.
Options:
- (a) Vit-first table for the Sorceress Andariel arm (sorceress_leveling_vitfirst, already in the catalog and clean in reachcheck). Fast, no gate change. Cost: it is OUR build, not SoloLeveling's, so it cuts against the 2026-12-22 'emulate SoloLeveling for every class, weights AND builds' decision for the Sorceress.
- (b) Lower or relieve the caster life floor on the underground_passage road (admission data). Keeps the faithful SoloLeveling build. Cost: a Sorceress with 47 to 97 max life walks a road the floor refuses on purpose; expect more early deaths in Jail/Catacombs 1 (9 of 16 deaths there already). Not the slgate-none question (that is the Sorceress gate level, unchanged).
- (c) Both: faithful table with a relieved floor only until clvl 17, vit-first points as the fallback if deaths rise.
Effect on the SoloLeveling decision: (a) is an exception, (b) and (c) keep it. Recommendation (U, mine): (b) with a lab arm of the faithful table to see deaths per hour; fall back to (a) for the Andariel arm if deaths dominate. Independent of this choice, fixes 2 (Andariel start is a hold), 3 (tapper cap), 4 (forgetGame after savepoint) and 5 (re-scope lab card 75512, gatedoor.go is not the cause) go ahead.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc names which loop dominates the 4000 vmin of ND6110 (door, kit gate, death loop), each claim tagged V/U with log line counts and file:line of the code that emits it
- [x] #2 doc says whether an offline repro with mem.Fake is possible and gives the ranked fix candidates; no code edited
- [x] #3 Live check: n/a: doc only; the fix card follows once the cause is V (live check)
<!-- AC:END -->
