---
id: TASK-26203
title: 'denarm: paired Den of Evil arm (SoloLeveling vs SoloPlay vs ours)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T13:05:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - bot
  - feature
milestone: m-14
dependencies: []
priority: medium
ordinal: 25640000
card: "denarm"
branch: agent/denarm
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "data/seeds/heldout.d/denarm.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
result: "six paired Den arms (SoloLeveling clvl 1, SoloPlay clvl 8, ours 3/5) on shared seeds 13000-13007; the SoloPlay 1000 gold test is not expressible (no knob); offline only, not verified live."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 six rows level.fresh-andariel-{b,sorc-b}-denarm-{sl,sp,ours} on shared seeds, registered
<!-- AC:END -->
