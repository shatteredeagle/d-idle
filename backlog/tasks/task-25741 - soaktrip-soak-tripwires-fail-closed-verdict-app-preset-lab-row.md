---
id: TASK-25741
title: 'soaktrip: soak tripwires, fail-closed verdict, app-preset lab row'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T17:06:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 25619000
card: "soaktrip"
no_milestone: "soak hardening from the setup-failures review"
branch: agent/soaktrip
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
  - "tools/provingground/scenarios/apppreset.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden"
  - "data/seeds/heldout.d/soaktrip.json"
  - "cmd/d2bot/apppreset_row_test.go"
  - "docs/process/soak-gates.md"
  - "backlog/tasks"
exclusive: []
contracts: []
result: "macsoak.sh tripwires (m10, h1, h2, h4, h8) fail closed and abort the soak, tested offline with synthetic samples and a fake bundle; row app.preset-fresh-andariel (Paladin and Sorceress, seeds 5300-5303) validates and its knobs equal dIdleTuning; docs/process/soak-gates.md. Not verified live: the row and the tripwires against a real bundle were not run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macsoak tripwires at minute 10, hour 1, hour 4 fail closed and stop the bundle
- [x] #2 shell tests cover each tripwire pass and fail
- [x] #3 app preset lab row validates and its knobs equal dIdleTuning
- [x] #4 docs/process/soak-gates.md order effcfg, row, soak
<!-- AC:END -->
