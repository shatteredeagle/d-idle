---
id: TASK-25705
title: 'palearned: Paladin earned-save Andariel row'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T00:41:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 25604000
card: "palearned"
no_milestone: "twin of merged earnedsave"
branch: agent/palearned
lane: next
verified: U
result: "Paladin earned 2628 before_andariel promoted as pal-earned-before-andariel-2628; row arena.andariel.paladin.from-earned-save validates Earned, seeds 3610-3617 registered. Not run live; run command and load check in the probe doc."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/provingground/scenarios/earnedsave.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/earned18.json"
  - "docs/probes/earned-save-row-2026-12-08.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Paladin save promoted, row validates Earned, seeds registered
<!-- AC:END -->
