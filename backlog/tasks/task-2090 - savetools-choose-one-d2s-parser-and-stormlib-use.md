---
id: TASK-2090
title: 'savetools: choose one d2s parser and StormLib use'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - docs
  - research
  - lane-core
dependencies: []
priority: medium
ordinal: 2090000
no_milestone: "research side card"
card: "savetools"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/priorart/save-and-mpq-tools.md"
exclusive: []
contracts: []
verified: U
result: "obsolete: no outside parser can be adopted (the Go module is standard library only, AGENTS.md 'Where you work'); save reading is our own (internal/saves, internal/charsel/header.go) and game archives are read by the d2d fork, so there is nothing to choose. Closed by bclean-todo1 2026-12-20, no doc written."
evidence: "AGENTS.md stdlib rule; internal/saves/saves.go; internal/charsel/header.go"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: recommendation with licence.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 choose one d2s parser and StormLib use (obsolete: no outside parser can be adopted (the Go module is standard library only, AGENTS.md 'Where you work'); save reading is our own (internal/saves, internal/charsel/header.go) and game archives are read by the d2d fork, so there is ...)
- [x] #2 recommendation with licence (obsolete: no outside parser can be adopted (the Go module is standard library only, AGENTS.md 'Where you work'); save reading is our own (internal/saves, internal/charsel/header.go) and game archives are read by the d2d fork, so there is ...)
<!-- AC:END -->
