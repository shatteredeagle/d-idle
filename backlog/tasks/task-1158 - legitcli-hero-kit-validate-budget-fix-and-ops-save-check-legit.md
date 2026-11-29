---
id: TASK-1158
title: 'legitcli: hero-kit validate budget fix and ops save check --legit'
status: Done
assignee:
  - live-agent
created_date: '2026-11-28T18:37:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
milestone: m-11
dependencies: []
priority: medium
ordinal: 548000
card: "legitcli"
lane: next
owns:
  - "tools/hero-kit/"
  - "data/heroes/"
  - "cmd/d2bot/savesafewire.go"
  - "cmd/d2bot/savelegit_test.go"
exclusive: []
contracts: []
result: "herokit validate counts quest points per quest taken and per difficulty from data/legit/facts.json (hero.quests_taken, else the generous bound): no false IMPOSSIBLE for Act 2 or Nightmare heroes; K2 prose now Charged Bolt x7 (plan table spends 24). d2bot ops save check --legit [--tables] prints the internal/legit audit after the validity line, read only, exit code unchanged. Golden tests (lab corpus via D2LEGIT_CORPUS; .d2s files are forbidden in the tree by tools/ci/check.sh, so not committed): three real sandbox saves clean, mutants (level, skill, stat, prerequisite, purse) caught; Python tests on Sorceress and Paladin. Build-specific: none. Offline, not verified live (ops save check --legit not yet run inside a sandbox container)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Phase 1 card 3 of docs/design/legit-hero-generator-2026-11-28.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 herokit validate counts quest points per quest taken and per difficulty (no false IMPOSSIBLE), K2 prose 25-vs-24 fixed
- [x] #2 d2bot ops save check --legit prints the audit read-only after the validity line
- [x] #3 golden tests on real sandbox saves of two classes; mutants caught
<!-- AC:END -->
