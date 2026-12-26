---
id: TASK-75433
title: 'act2row2: Act 2 entry row act2b asserts the landing from the log and the saved word, deaths only in Act 2'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T19:47:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 69239000
card: "act2row2"
no_milestone: "worker card: follow-up of TASK-75380"
branch: agent/act2row2
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: U
result: "merged offline, not verified live: new row level.fresh-andariel-b-recert-act2b (seeds 6210, 6211) reads word 7 as saved bit 0 plus the logged in-memory 0x2001 and counts only deaths in Act 2 areas; old row untouched. Dry-run, scenario tests and validate green."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Paladin run of level.fresh-andariel-b-recert-act2b (seeds 6210, 6211) is GREEN with writes after start: 0"
evidence: "go run ./cmd/d2scenario validate (422 scenarios ok); go test -p 1 ./internal/scenario ./cmd/d2scenario; both patterns replayed over the 6168 and 6169 bot logs: milestone 1 hit each, Act 2 death 0 hits each"
controls: "1 claim: the Andariel to Act 2 hop is earned (saved word 7 bit 0, logged in-memory word 0x2001, Entered Lut Gholein, no Act 2 death), label Earned. 2 event: boss_killed, a cut run is VOID. 3 entry: fresh level 1 Paladin, sololeveling_paladin_start, banked town start, no setup writes. 4 gear: earned by play, leveler.gearScore 1. 5 seeds: 6210 6211 (new, registered in data/seeds/heldout.d/act2row2.json before any run), fresh, n=2 independent. 6 code: bot commit on main at run time, the pinned d2d line of release/fork-pins.json. 7 clock: virtual_min 4000, wall_min 600 as VOID only, stop kill + 600 s, parallel 1. 8 judge: runner results.json asserts, ledger run_label. 9 can fail: the old row asserts of the same facts were RED on 6168 and 6169. 10 rule: both seeds GREEN and Earned with writes after start 0 closes the live box; a RED names the assert and spends the seeds."
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/act2row2.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: first run of level.fresh-andariel-b-recert-act2 (6168, 6169) was RED on word 7 (saved 0x0001, in-memory 0x2001 at landing) and on a death assert that counted pre-kill deaths. Done when an earned run of the new row is GREEN.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 row level.fresh-andariel-b-recert-act2b added (old row untouched), seeds 6210 6211 registered, tiers and setup golden rows
- [x] #2 dry-run, scenario tests and validate green
- [ ] #3 Live check: an earned Paladin run of level.fresh-andariel-b-recert-act2b (seeds 6210, 6211) is GREEN with writes after start: 0 (live check)
<!-- AC:END -->
