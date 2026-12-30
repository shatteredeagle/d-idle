---
id: TASK-76185
title: 'brokerow: Amazon forced-broke twin row for town.ammoMeleeExit'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T09:35:00Z'
labels:
  - bot
  - probe
  - lane-hero
dependencies: []
priority: medium
ordinal: 69529000
card: "brokerow"
serves: "evidence"
controls: "scenario data only, no run; CHEATED setup (level 8, gold 5, worn short bow, no quiver), mechanics not balance; seeds 6240 6241; knob town.ammoMeleeExit 1 on; label Unverified; lab runs it later"
no_milestone: "scenario data row, lab runs it later"
branch: agent/brokerow
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/amazonassassin.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "data/seeds/heldout.d/amazonassassin.json"
exclusive: []
contracts: []
result: "Data only, scenario row for mechanics evidence; not run; label Unverified (setup writes pre-start, writes after start must be 0)."
evidence: "d2scenario setup-golden -write; go test ./internal/scenario ./cmd/d2scenario; tools/preflight-local.sh"
updated_date: '2026-12-30 10:07'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: mechanics evidence for the dark knob town.ammoMeleeExit. Done when the row exists, is registered and checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 row level.fresh-andariel-amazon-broke added with tiers entry and registered seeds
- [x] #2 goldens regenerated, scenario tests and preflight clean
<!-- AC:END -->
