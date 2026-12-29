---
id: TASK-21300
title: 'chickenprior: opt-in prior-art potion and chicken lines, chicken range to 10, paired earned rows'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T18:00:00Z'
updated_date: '2026-12-08T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 735600
card: "chickenprior"
no_milestone: "user go 2026-12-08: phase 2 of the progression-gate review, item 3"
branch: agent/chickenprior
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
live_check: "Paired Earned rows level.fresh-andariel-b-chicken (seeds 2820-2825) and level.fresh-andariel-sorc-b-chicken against their -b controls (chickenPct 10, drinkLifePct 75, drinkManaPct 55): compare deaths and time to the Andariel kill, writes after start 0."
verified: offline
result: "merged, not verified live: dark: non-default knob combat.chickenPct 10, no arm runs it; default behaviour unchanged. Earlier result: combat.chickenPct range 15..45 now 10..45 (default 25 unchanged). Treatment (chickenPct 10, drinkLifePct 75, drinkManaPct 55 from SoloLeveling/SoloPlay softcore, synthesis C01/C04/C05/C10/C11) exists only as scenario knobs on two new rows level.fresh-andariel-b-chicken (Paladin, seeds 2820-2825) and level.fresh-andariel-sorc-b-chicken (Sorceress, 2826-2831), expect_label Earned, seeds registered in data/seeds/heldout.d/chickenprior.json. Hardcore overlay untouched (45 already present, S, design note). Not run: no lab run launched, nothing verified live."
evidence: "offline: d2scenario validate, go test internal/env internal/scenario internal/bot (zero-diff test, two classes, both modes); no run launched"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/bot/chickenprior_test.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/chickenprior.json"
exclusive: []
contracts: []
board_note: "agent/chickenprior card merged to origin/main (c1e87d19be, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: gates synthesis item 3, trust prior art until a measured failure in our lab. Done when: the treatment is opt-in, defaults are zero-diff, and paired earned rows with registered seeds exist. Risk: lower chicken means fewer escapes but fewer wasted fights; proof metric is deaths and game minutes to Andariel.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 combat.chickenPct range allows 10; defaults and hardcore overlay unchanged (zero-diff test, two classes, both modes)
- [x] #2 Paired -b-chicken earned rows for Paladin and Sorceress with 6 registered seeds each from 2820
- [ ] #3 Live: run both arms and compare deaths and time to Andariel (not done, no lab run)
<!-- AC:END -->
