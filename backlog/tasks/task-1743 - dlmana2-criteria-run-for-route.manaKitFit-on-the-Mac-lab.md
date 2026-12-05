---
id: TASK-1743
title: 'dlmana2: criteria run for route.manaKitFit on the Mac lab'
status: Done
assignee:
  - live-agent
created_date: '2026-12-05T00:37:00Z'
updated_date: '2026-12-05T04:20:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: high
ordinal: 751000
card: "dlmana2"
no_milestone: "dark-launch criteria run"
branch: agent/dlmana
lane: now
evidence: docs/probes/mana-kit-fit-2026-12-04.md
result: "Wiring fixed (fillManaKit helper shared by fillRoute and guardWorld, test TestFillRouteManaKitFit fails first) and the 8-seed run repeated on the Mac lab (M4), writes after start 0: flat-floor blocks gone (290 lines at knob 0 vs 50 at knob 1, all `0 mana potions < 1`), 4 deaths vs 3 at the Monastery Gate, invariants about equal (no-earn 1 at knob 1 only). Criteria NOT met as written (remaining blocks, deaths in both arms). Equipment readback not captured. Verified live on the lab (CHEATED fixture, mechanics only). Not flipped, not graduated."
verified: 2026-12-04 Mac lab run, docs/probes/mana-kit-fit-2026-12-04.md
controls: "knob 0 arm is the control: it must show the route guard block line (flat count 2 with 1 potion); a knob 0 arm without it means the setup does not reach the guard and the run proves nothing"
owns:
  - "docs/probes/mana-kit-fit-2026-12-04.md"
  - "tools/provingground/scenarios/manakitfit.json"
  - "data/seeds/heldout.json"
  - "tools/provingground/scenarios/tiers.json"
  - "internal/bot/routeguard.go"
  - "internal/bot/manakitfit_test.go"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: enable criteria of dark-launch row route.manaKitFit. Done when: both arms read and the criteria judged; the knob is not flipped.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob 0 and knob 1 arms run on 8 seeds each on the Mac lab, numbers in the probe doc
<!-- AC:END -->
