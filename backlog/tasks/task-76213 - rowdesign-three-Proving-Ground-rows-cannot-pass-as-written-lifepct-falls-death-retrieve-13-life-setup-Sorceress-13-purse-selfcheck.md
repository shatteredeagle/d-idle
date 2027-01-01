---
id: TASK-76213
title: 'rowdesign: three Proving Ground rows cannot pass as written (lifepct falls, death-retrieve 13 life setup, Sorceress 13 purse selfcheck)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T05:12:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69541000
card: "rowdesign"
serves: "evidence"
no_milestone: "lab row data, no milestone"
branch: agent/rowdesign3
lane: next
verify: live
verified: U
result: "data fix, merged not verified live: lifepct rows spawn 4 champion Fallen and need a fall of 10; death-retrieve uses 30% life and 4 Fallen so the setup survives its settle; follow-up rowdesign2: the corpse row starts with one hp1 in the belt and one tsc in the pack (clear_kit then the gives) so the retrieval is possible, same shape for Sorceress and Paladin, seeds 11 and 12, trigger and asserts unchanged; U: the hero may now survive (void setup, park the row then). Reruns open: corpse.stonyfield.death-retrieve Sorceress 12 and 13, Paladin 12 and 13 Round 3 (rowdesign3): no data fix possible; pre.corpse writes only the bot's deaths.json (no body in the game) and no schema field or runner step kills the hero at a chosen cell, so corpse.stonyfield.death-retrieve stays parked and the Go work is card TASK-76260 (lane lab, cmd/d2scenario/run.go). Files changed: this card and the TASK-76260 card file. Not verified live. Live evidence 2027-01-01 (lane-lab, main f2bac435d6, startdead + corpsebody2): corpse.stonyfield.death-retrieve Sorceress 12 GREEN and Paladin 11 GREEN (Pal12 still running when written). Sor12 log: character died (seeded, x0 y0), corpse: started dead, using the older record (area 4 value 1000), corpse attempt ok=true retrieved=true equipBefore=0 equipAfter=3 ownedBefore=2 ownedAfter=5 try=1. Dirs ~/.cache/andyrecert/exp-e3-startdead-2027-01-01/. Scope: the corpse death-retrieve rows Sor12/Pal11 (seed 13 was dropped from the matrix earlier; lifepct rows not rerun here). Verified live = MECHANICS ONLY: CHEATED setup (setup body death, seeded record, given items), Unverified label, never evidence for play."
partial: true
partial_reason: "corpse death-retrieve Sor12 and Pal11 are GREEN (mechanics only); AC #4 also names the lifepct rows 820-822 and seed 13, which were not rerun: lane-lab reruns them"
live_check: "lab reruns: senses.target.lifepct.paladin/.sorceress 820-822 and corpse.stonyfield.death-retrieve Paladin 13, Sorceress 13 end GREEN (python3 -I tools/provingground/... run.sh -id ROW -class C -seed S -parallel 1)"
started: 2026-12-31
owns:
  - "tools/provingground/scenarios/senses.json"
  - "tools/provingground/scenarios/corpse.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "backlog/tasks/task-76260*.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
owner unclear: tools/provingground/scenarios/senses.json, corpse.json (commons per lanes.tsv; coordinator settles). Check: lab rerun on main 41b6e57b0e, results ~/.cache/andyrecert/exp-e3-rerun-2026-12-30/<row>-<class>-<seed>/out/results.json. Expected/got: senses.target.lifepct.*: api_falls wants units[target=true].lifePct to fall over replies 0..11, got [100 100 100] or 1 of 12 replies with a number (6 of 6 RED); lane-bot confirmed the API is fine and the target never loses life in the 12 s window, so the row needs a damaging fight or a setup hit. death-retrieve Paladin 13: BLOCKED setup, asked 15% life, read 2% (3 of 109) after 'debug hit 81 -> life=16 mode=4'. death-retrieve Sorceress 13: BLOCKED selfcheck: purse rows in setup-ledger. Frequency 1 of 1 each, 2026-12-30 on 41b6e57b0e, never passed. Suspected: the two scenario files only, no bot code; no fix proposed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 senses.target.lifepct.paladin/.sorceress 820-822 can pass: the row damages the target (fight or setup hit) or api_falls is loosened
- [x] #2 corpse.stonyfield.death-retrieve Paladin 13: setup reaches 15% life (read 2% after debug hit 81 -> life=16)
- [x] #3 corpse.stonyfield.death-retrieve Sorceress 13: setup-ledger purse selfcheck passes
- [ ] #4 Live check: lab reruns: senses.target.lifepct.paladin/.sorceress 820-822 and corpse.stonyfield.death-retrieve Paladin 13, Sorceress 13 end GREEN (python3 -I tools/provingground/... run.sh -id ROW -class C -seed S -parallel 1) (live check)
<!-- AC:END -->
