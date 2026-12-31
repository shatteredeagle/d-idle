---
id: TASK-76226
title: 'barbstats: default Barbarian table stat order follows SoloLeveling'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T15:05:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 69547000
card: "barbstats"
serves: "player:barbarian reaches andariel"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/barbstats
lane: next
verify: live
verified: offline
result: "merged, not verified live: default Barbarian table stats follow SL (Str to 61 by clvl 17, then Vit); data only. Audit A2 compared SL with this default table while the G1 sololeveling_barbarian_start table already matched.; setup-played.tsv hash rows regenerated"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Barbarian run on the default table logs auto-alloc +str at clvl 14-17 and +vit at 22-24"
started: 2026-12-31
owns:
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "release/gates.json"
exclusive: []
contracts: []
evidence: "python3 -I stat-column compare of the two tables identical; go test -p 1 -count=1 plandata leveler agency power loot resource bot buildlint buildfile town gear gearscore all ok; prequeue: only setup golden differs (7 hash rows)"
updated_date: '2026-12-31 16:02'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-31 (lanedec-barbalign TASK-76223; owner rule 2026-12-23 SoloLeveling for every class, weights AND builds). SL barbarian.StartBuild.js:15-17 (commit e938a70) stats: vitality 55, dexterity 35, strength 61, vitality all. Our default table goes Str 11-13 then Vit 14-21 and Str 22-24 (audit A2, docs/probes/sololeveling-rowbyrow-barbarian-2026-12-21.md:65); A2 compared SL with this default table, while the G1 row runs sololeveling_barbarian_start, which already matches SL (auto-alloc lines of 129527/129529, pin 6ce4538170). Change: rows 14-16 str 5, row 17 str 1 vit 4, rows 22-24 vit 5 (same totals). CFG alone in the queue. Done when the stats match and tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Stat columns of build-barbarian_melee_normal30.json rows 14-17 and 22-24 follow SL barbarian.StartBuild.js:15-17 (Vit 55, Dex 35, Str 61, then Vit), same totals per clvl 30
- [x] #2 Card cites the SL lines and the audit A2 mix-up (A2 compared SL with this default table, the G1 SL table already matched)
- [x] #3 go test -p 1 of plandata, leveler, agency, power and every package whose test reads this table pass
- [ ] #4 Live check: an earned Barbarian run on the default table logs auto-alloc +str at clvl 14-17 and +vit at 22-24 (live check)
<!-- AC:END -->
