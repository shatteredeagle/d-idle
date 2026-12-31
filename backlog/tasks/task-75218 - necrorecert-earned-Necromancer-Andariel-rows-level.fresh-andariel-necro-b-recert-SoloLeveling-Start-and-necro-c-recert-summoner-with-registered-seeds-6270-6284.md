---
id: TASK-75218
title: 'necrorecert: earned Necromancer Andariel rows level.fresh-andariel-necro-b-recert (SoloLeveling Start) and necro-c-recert (summoner) with registered seeds 6270-6284'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-20T23:16:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-14
dependencies:
  - TASK-75216
  - TASK-75217
  - TASK-75200
  - TASK-75180
priority: medium
ordinal: 69131000
card: "necrorecert"
branch: agent/necrorecert2
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
ship: on
evidence: "python3 -I data/seeds/check.py rc 0; go test -count=1 -p 1 ./internal/scenario ./internal/plandata ok (TestNecrorecertRows, TestTiersCoverEveryScenario); setup-golden clean; not verified live"
verify: live
verified: offline
controls: TODO
result: "Rows level.fresh-andariel-necro-b-recert (sololeveling_necromancer_start, seeds 6400-6402) and level.fresh-andariel-necro-c-recert (necromancer_summoner_normal30, seeds 6403-6405) added and registered in data/seeds/heldout.d/necrorecert.json; the first block 6270-6273 was spent (gsseeds.json) so it is not used. Offline only, not verified live: no earned run exists."
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/necrorecert.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "internal/scenario/necrorecert_test.go"
exclusive: []
contracts: []
board_note: "agent/necrorecert2 card merged to origin/main (8db7bc1073, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-necromancer-2026-12-20.md card 5 and card 6 (V: no earned Necromancer run exists; necro-b and necro-c rows are the registered arms in TASK-21500). Copy the -b-recert form; ROWS entry via andyrecertclass. Seeds 6270 to 6279 plus spares 6280 to 6284 (unused, grep verified), registered before any run, one run per seed, each used once. The earned runs (6 + 6) are the live AC. Open unknowns a run answers: army re-summon under mana pressure, curse state read, merc Rogue timing (all U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seed file registered, check.py green
- [x] #2 Both rows load and name distinct builds
- [ ] #3 LIVE (U): earned runs on the registered seeds, 'writes after start: 0'; evidence for necroslstart and necromerc
<!-- AC:END -->
