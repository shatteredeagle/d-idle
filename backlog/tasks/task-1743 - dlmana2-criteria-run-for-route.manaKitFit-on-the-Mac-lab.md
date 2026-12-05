---
id: TASK-1743
title: 'dlmana2: criteria run for route.manaKitFit on the Mac lab'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-05T00:37:00Z'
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
result: "IN PROGRESS: criteria run on the Mac lab, see docs/probes/mana-kit-fit-2026-12-04.md. Not verified live yet."
verified: U
controls: "knob 0 arm is the control: it must show the route guard block line (flat count 2 with 1 potion); a knob 0 arm without it means the setup does not reach the guard and the run proves nothing"
owns:
  - "docs/probes/mana-kit-fit-2026-12-04.md"
  - "tools/provingground/scenarios/manakitfit.json"
  - "data/seeds/heldout.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: enable criteria of dark-launch row route.manaKitFit. Done when: both arms read and the criteria judged; the knob is not flipped.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 knob 0 and knob 1 arms run on 8 seeds each on the Mac lab, numbers in the probe doc
<!-- AC:END -->
